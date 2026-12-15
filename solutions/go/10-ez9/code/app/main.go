package main

import (
	"encoding/base64"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"fmt"
	"os"

	"github.com/dlclark/regexp2"
)

// The split patterns from tiktoken's openai_public.py. Go's regexp has no
// lookahead, so these use regexp2, which has no possessive quantifiers
// instead: each one, like \p{L}++, is written as the atomic group it stands
// for, like (?>\p{L}+).
var patterns = map[string]*regexp2.Regexp{
	"r50k_base":   regexp2.MustCompile(`'(?:[sdmt]|ll|ve|re)| ?(?>\p{L}+)| ?(?>\p{N}+)| ?(?>[^\s\p{L}\p{N}]+)|(?>\s+)$|\s+(?!\S)|\s`, regexp2.None),
	"cl100k_base": regexp2.MustCompile(`'(?i:[sdmt]|ll|ve|re)|(?>[^\r\n\p{L}\p{N}]?)(?>\p{L}+)|(?>\p{N}{1,3})| ?(?>[^\s\p{L}\p{N}]+)(?>[\r\n]*)|(?>\s+)$|\s*[\r\n]|\s+(?!\S)|\s`, regexp2.None),
}

var specialTokens = map[string]map[string]int{
	"r50k_base": {"<|endoftext|>": 50256},
	"cl100k_base": {
		"<|endoftext|>":   100257,
		"<|fim_prefix|>":  100258,
		"<|fim_middle|>":  100259,
		"<|fim_suffix|>":  100260,
		"<|endofprompt|>": 100276,
	},
}

// loadRanks reads <name>.tiktoken: one `<base64 token> <rank>` pair per line.
// Tokens are byte strings, so they're kept as Go strings, which hold any bytes.
func loadRanks(name string) (map[string]int, error) {
	data, err := os.ReadFile(name + ".tiktoken")
	if err != nil {
		return nil, err
	}
	ranks := map[string]int{}
	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("malformed line in %s.tiktoken: %q", name, line)
		}
		token, err := base64.StdEncoding.DecodeString(fields[0])
		if err != nil {
			return nil, err
		}
		rank, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, err
		}
		ranks[string(token)] = rank
	}
	return ranks, nil
}

// decodeToken returns the bytes of the token whose rank is the id in arg.
func decodeToken(decoder map[int]string, arg string) (string, error) {
	id, err := strconv.Atoi(arg)
	if err != nil {
		return "", err
	}
	token, ok := decoder[id]
	if !ok {
		return "", fmt.Errorf("%d is not a token", id)
	}
	return token, nil
}

// decodeReplace decodes UTF-8 the way Python's errors="replace" does: each
// maximal run of bytes that starts a character but doesn't finish it becomes
// one U+FFFD, and so does each byte that can't start a character at all.
func decodeReplace(data string) string {
	var sb strings.Builder
	for len(data) > 0 {
		r, size := utf8.DecodeRuneInString(data)
		if r == utf8.RuneError && size == 1 {
			// FullRuneInString is false while the bytes so far could still
			// grow into a valid character.
			for size < len(data) && !utf8.FullRuneInString(data[:size+1]) {
				size++
			}
		}
		sb.WriteRune(r)
		data = data[size:]
	}
	return sb.String()
}

// encodeSinglePiece is byte-pair merging, as tiktoken's _encode_single_piece does.
func encodeSinglePiece(ranks map[string]int, piece string) ([]int, error) {
	if rank, ok := ranks[piece]; ok {
		return []int{rank}, nil
	}
	parts := make([]string, len(piece))
	for i := range len(piece) {
		parts[i] = piece[i : i+1]
	}
	for {
		// Find the adjacent pair with the lowest rank, the leftmost on a tie.
		best, bestRank := -1, 0
		for i := range len(parts) - 1 {
			rank, ok := ranks[parts[i]+parts[i+1]]
			if ok && (best < 0 || rank < bestRank) {
				best, bestRank = i, rank
			}
		}
		if best < 0 {
			break
		}
		parts[best] += parts[best+1]
		parts = slices.Delete(parts, best+1, best+2)
	}
	ids := make([]int, len(parts))
	for i, part := range parts {
		rank, ok := ranks[part]
		if !ok {
			return nil, fmt.Errorf("%q is not a token", part)
		}
		ids[i] = rank
	}
	return ids, nil
}

// findAll returns every match of pattern in text, like Python's regex.findall.
func findAll(pattern *regexp2.Regexp, text string) ([]string, error) {
	matches := []string{}
	match, err := pattern.FindStringMatch(text)
	for match != nil && err == nil {
		matches = append(matches, match.String())
		match, err = pattern.FindNextMatch(match)
	}
	return matches, err
}

func encodeOrdinary(ranks map[string]int, name, text string) ([]int, error) {
	pattern, ok := patterns[name]
	if !ok {
		return nil, fmt.Errorf("no split pattern for %s", name)
	}
	pieces, err := findAll(pattern, text)
	if err != nil {
		return nil, err
	}
	ids := []int{}
	for _, piece := range pieces {
		pieceIDs, err := encodeSinglePiece(ranks, piece)
		if err != nil {
			return nil, err
		}
		ids = append(ids, pieceIDs...)
	}
	return ids, nil
}

// specialPattern matches any of the given special tokens.
func specialPattern(tokens map[string]bool) *regexp.Regexp {
	alternatives := []string{}
	for token := range tokens {
		alternatives = append(alternatives, regexp.QuoteMeta(token))
	}
	return regexp.MustCompile(strings.Join(alternatives, "|"))
}

func encode(ranks map[string]int, name, text string, allowedSpecial, disallowedSpecial map[string]bool) ([]int, error) {
	if len(disallowedSpecial) > 0 {
		if token := specialPattern(disallowedSpecial).FindString(text); token != "" {
			return nil, fmt.Errorf("Encountered text corresponding to disallowed special token '%s'.", token)
		}
	}
	if len(allowedSpecial) == 0 {
		return encodeOrdinary(ranks, name, text)
	}
	ids := []int{}
	start := 0
	for _, loc := range specialPattern(allowedSpecial).FindAllStringIndex(text, -1) {
		ordinary, err := encodeOrdinary(ranks, name, text[start:loc[0]])
		if err != nil {
			return nil, err
		}
		token := text[loc[0]:loc[1]]
		special, ok := specialTokens[name][token]
		if !ok {
			return nil, fmt.Errorf("%s is not a special token of %s", token, name)
		}
		ids = append(append(ids, ordinary...), special)
		start = loc[1]
	}
	rest, err := encodeOrdinary(ranks, name, text[start:])
	if err != nil {
		return nil, err
	}
	return append(ids, rest...), nil
}

// specialSet reads a flag's value: "all", or special tokens separated by commas.
func specialSet(value string, allSpecial map[string]bool) map[string]bool {
	if value == "all" {
		return allSpecial
	}
	set := map[string]bool{}
	for _, token := range strings.Split(value, ",") {
		if token != "" {
			set[token] = true
		}
	}
	return set
}

func printIDs(ids []int) {
	fields := make([]string, len(ids))
	for i, id := range ids {
		fields[i] = strconv.Itoa(id)
	}
	fmt.Println(strings.Join(fields, " "))
}

func run(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: ./your_program.sh <encoding> <command> [args...]")
	}
	name, command, args := args[0], args[1], args[2:]
	ranks, err := loadRanks(name)
	if err != nil {
		return err
	}
	decoder := map[int]string{}
	for token, rank := range ranks {
		decoder[rank] = token
	}

	switch command {
	case "n_vocab":
		maxRank := -1
		for _, rank := range ranks {
			maxRank = max(maxRank, rank)
		}
		fmt.Println(maxRank + 1)
	case "decode_single_token_bytes":
		token, err := decodeToken(decoder, args[0])
		if err != nil {
			return err
		}
		os.Stdout.WriteString(token)
	case "decode":
		var data strings.Builder
		for _, arg := range args {
			token, err := decodeToken(decoder, arg)
			if err != nil {
				return err
			}
			data.WriteString(token)
		}
		os.Stdout.WriteString(decodeReplace(data.String()))
	case "encode_single_token":
		rank, ok := ranks[args[0]]
		if !ok {
			return fmt.Errorf("%q is not a token", args[0])
		}
		printIDs([]int{rank})
	case "_encode_single_piece":
		ids, err := encodeSinglePiece(ranks, args[0])
		if err != nil {
			return err
		}
		printIDs(ids)
	case "encode_ordinary":
		ids, err := encodeOrdinary(ranks, name, args[0])
		if err != nil {
			return err
		}
		printIDs(ids)
	case "encode":
		text, flags := args[0], args[1:]
		allSpecial := map[string]bool{}
		for token := range specialTokens[name] {
			allSpecial[token] = true
		}
		allowedSpecial := map[string]bool{}
		disallowed := "all"
		for _, flag := range flags {
			if value, ok := strings.CutPrefix(flag, "--allowed_special="); ok {
				allowedSpecial = specialSet(value, allSpecial)
			} else if value, ok := strings.CutPrefix(flag, "--disallowed_special="); ok {
				disallowed = value
			}
		}
		// "all" disallows every special token that isn't allowed.
		disallowedSpecial := map[string]bool{}
		if disallowed == "all" {
			for token := range allSpecial {
				if !allowedSpecial[token] {
					disallowedSpecial[token] = true
				}
			}
		} else {
			disallowedSpecial = specialSet(disallowed, allSpecial)
		}
		ids, err := encode(ranks, name, text, allowedSpecial, disallowedSpecial)
		if err != nil {
			return err
		}
		printIDs(ids)
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
