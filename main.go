package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

const usageText = `palcheck - case and punctuation insensitive palindrome check

usage:
  palcheck [flags] <candidate> [<candidate> ...]
  palcheck [flags] -stdin < candidates.txt

flags:
  -explain   print the cleaned form, its length, and the first disagreeing pair
  -quiet     print nothing and rely on the exit code
  -stdin     read one candidate per line from standard input

exit codes:
  0  every candidate is a palindrome
  1  at least one candidate is not a palindrome
  2  usage error, no candidates, or an unreadable stdin
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin, stdout, stderr *os.File) int {
	fs := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	explain := fs.Bool("explain", false, "print the cleaned form and mismatch pair")
	quiet := fs.Bool("quiet", false, "suppress output")
	fromStdin := fs.Bool("stdin", false, "read candidates from stdin")
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }

	if err := fs.Parse(args); err != nil {
		return 2
	}

	candidates, code := collect(fs.Args(), *fromStdin, stdin, stderr)
	if code != 0 {
		return code
	}
	if len(candidates) == 0 {
		fs.Usage()
		return 2
	}

	all := true
	for _, candidate := range candidates {
		res := Check(candidate)
		if !res.Palindrome {
			all = false
		}
		if *quiet {
			continue
		}
		printResult(stdout, res, *explain)
	}
	if !all {
		return 1
	}
	return 0
}

// collect picks the candidate list from argv or stdin. A non-zero status
// means the caller should stop and return that status unchanged.
func collect(args []string, fromStdin bool, stdin, stderr *os.File) ([]string, int) {
	if fromStdin {
		return scanLines(stdin, stderr)
	}
	return args, 0
}

// scanLines reads one candidate per line and skips blank lines, which
// keeps heredocs and hand-edited files usable without cleanup.
func scanLines(stdin, stderr *os.File) ([]string, int) {
	out := make([]string, 0, 4)
	scanner := bufio.NewScanner(stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(stderr, "palcheck: read stdin: %v\n", err)
		return nil, 2
	}
	return out, 0
}

func printResult(w *os.File, res Result, explain bool) {
	verdict := "no"
	if res.Palindrome {
		verdict = "yes"
	}
	fmt.Fprintf(w, "%s\t%s\n", verdict, res.Input)
	if !explain {
		return
	}
	fmt.Fprintf(w, "  cleaned: %q\n", res.Cleaned)
	fmt.Fprintf(w, "  length:  %d\n", res.Length)
	fmt.Fprintf(w, "  note:    %s\n", res.Reason)
}
