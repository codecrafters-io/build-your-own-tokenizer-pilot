package main

import (
	// TODO: Uncomment the code below to pass the first stage
	// "encoding/base64"
	// "errors"
	// "strconv"
	// "strings"

	"fmt"
	"os"
)

// TODO: Uncomment the code below to pass the first stage
// // loadRanks reads <name>.tiktoken: one `<base64 token> <rank>` pair per line.
// // Tokens are byte strings, so they're kept as Go strings, which hold any bytes.
// func loadRanks(name string) (map[string]int, error) {
// 	data, err := os.ReadFile(name + ".tiktoken")
// 	if err != nil {
// 		return nil, err
// 	}
// 	ranks := map[string]int{}
// 	for line := range strings.Lines(string(data)) {
// 		fields := strings.Fields(line)
// 		if len(fields) == 0 {
// 			continue
// 		}
// 		if len(fields) != 2 {
// 			return nil, fmt.Errorf("malformed line in %s.tiktoken: %q", name, line)
// 		}
// 		token, err := base64.StdEncoding.DecodeString(fields[0])
// 		if err != nil {
// 			return nil, err
// 		}
// 		rank, err := strconv.Atoi(fields[1])
// 		if err != nil {
// 			return nil, err
// 		}
// 		ranks[string(token)] = rank
// 	}
// 	return ranks, nil
// }
//
// func run(args []string) error {
// 	if len(args) < 2 {
// 		return errors.New("usage: ./your_program.sh <encoding> <command> [args...]")
// 	}
// 	name, command := args[0], args[1]
// 	ranks, err := loadRanks(name)
// 	if err != nil {
// 		return err
// 	}
//
// 	switch command {
// 	case "n_vocab":
// 		maxRank := -1
// 		for _, rank := range ranks {
// 			maxRank = max(maxRank, rank)
// 		}
// 		fmt.Println(maxRank + 1)
// 	default:
// 		return fmt.Errorf("unknown command: %s", command)
// 	}
// 	return nil
// }

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	// TODO: Uncomment the code below to pass the first stage
	// if err := run(os.Args[1:]); err != nil {
	// 	fmt.Fprintln(os.Stderr, err)
	// 	os.Exit(1)
	// }
}
