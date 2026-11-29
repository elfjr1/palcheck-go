package main

import (
	"strings"
	"unicode"
)

// Normalize reduces a candidate string to the sequence of letters and
// digits that the palindrome check operates on.
//
// The rules are deliberately small so the behaviour can be reasoned
// about from the command line:
//
//   - letters are folded with unicode.ToLower
//   - digits are kept as written
//   - everything else (spaces, punctuation, symbols) is dropped
//
// The cleaned runes are returned directly so callers can compare them
// without building a second copy of the input.
func Normalize(input string) []rune {
	out := make([]rune, 0, len(input))
	for _, r := range input {
		switch {
		case unicode.IsLetter(r):
			out = append(out, unicode.ToLower(r))
		case unicode.IsDigit(r):
			out = append(out, r)
		}
	}
	return out
}

// NormalizeString is the string-shaped wrapper around Normalize. It is
// used by the CLI when it prints the cleaned candidate and by the tests
// that want a single comparable value.
func NormalizeString(input string) string {
	return string(Normalize(input))
}

// IsBlank reports whether the candidate carries no comparable runes. A
// blank candidate is not a palindrome; callers surface it as a usage
// error rather than a yes.
func IsBlank(input string) bool {
	return len(Normalize(input)) == 0
}

// FoldCollapse trims surrounding whitespace before normalisation so a
// quoted argument behaves the same as a bare one.
func FoldCollapse(input string) string {
	return strings.TrimSpace(input)
}
