package main

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"

	"fmt"
	"os"
)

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
		os.Stdout.WriteString(data.String())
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
