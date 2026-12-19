package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/arildboyo/vanity-address-generator/internal/core"
)

const usage = `vanity-address - vanity address generator

Usage:
  vanity-address generate -chain <bitcoin|ethereum> [-prefix P] [-suffix S] [-threads N] [-limit N] [-seed S] [-out FILE]
  vanity-address verify -file FILE
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "generate":
		os.Exit(runGenerate(os.Args[2:]))
	case "verify":
		os.Exit(runVerify(os.Args[2:]))
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}

func runGenerate(args []string) int {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	chain := fs.String("chain", "ethereum", "address family: bitcoin or ethereum")
	prefix := fs.String("prefix", "", "address prefix to match")
	suffix := fs.String("suffix", "", "address suffix to match")
	threads := fs.Int("threads", 1, "number of search workers")
	limit := fs.Int("limit", 1, "number of matches to collect")
	seed := fs.String("seed", "vanity", "deterministic seed for key derivation")
	out := fs.String("out", "", "write the JSON key export to this file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	parsedChain, err := core.ParseChain(*chain)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	spec, err := core.ParseSpec(parsedChain, *prefix, *suffix, *threads, *limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	result, err := core.Run(spec, *seed)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	for _, m := range result.Matches {
		if err := core.Verify(m); err != nil {
			fmt.Fprintf(os.Stderr, "verification failed: %v\n", err)
			return 1
		}
	}
	payload, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	payload = append(payload, '\n')
	if *out != "" {
		if err := os.WriteFile(*out, payload, 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("wrote %d match(es) to %s after %d attempts\n", len(result.Matches), *out, result.Scanned)
		return 0
	}
	os.Stdout.Write(payload)
	return 0
}

func runVerify(args []string) int {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	file := fs.String("file", "", "JSON key export produced by generate")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *file == "" {
		fmt.Fprintln(os.Stderr, "verify requires -file")
		return 2
	}
	data, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var result core.Result
	if err := json.Unmarshal(data, &result); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	for _, m := range result.Matches {
		if err := core.Verify(m); err != nil {
			fmt.Fprintf(os.Stderr, "invalid match: %v\n", err)
			return 1
		}
	}
	fmt.Printf("verified %d match(es)\n", len(result.Matches))
	return 0
}
