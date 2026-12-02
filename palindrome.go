package main

// Result captures the outcome of a single check together with the
// intermediate values the CLI prints when --explain is set.
type Result struct {
	Input      string
	Cleaned    string
	Length     int
	Palindrome bool
	Reason     string
}

// IsPalindrome reports whether the normalized runes read the same in
// both directions. The two-index walk avoids reversing the slice, so a
// call allocates only the normalization buffer.
func IsPalindrome(input string) bool {
	runes := Normalize(input)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}

// Mismatch returns the first pair of indexes that disagree, or (-1, -1)
// when the candidate is a palindrome or empty. The pair feeds the note
// shown by --explain.
func Mismatch(input string) (int, int) {
	runes := Normalize(input)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return i, j
		}
	}
	return -1, -1
}

// Check bundles the full evaluation for one candidate: the cleaned form,
// the length, the verdict, and a short human-readable note.
func Check(input string) Result {
	cleaned := NormalizeString(input)
	res := Result{
		Input:   input,
		Cleaned: cleaned,
		Length:  len([]rune(cleaned)),
	}
	if res.Length == 0 {
		res.Reason = "no comparable characters"
		return res
	}
	if IsPalindrome(input) {
		res.Palindrome = true
		res.Reason = "reads the same both ways"
		return res
	}
	i, j := Mismatch(input)
	res.Reason = describeMismatch([]rune(cleaned), i, j)
	return res
}

// describeMismatch renders the disagreeing pair, guarding the indexes so
// a future caller cannot trigger a slice panic here.
func describeMismatch(runes []rune, i, j int) string {
	if i < 0 || j < 0 || i >= len(runes) || j >= len(runes) {
		return "mismatch outside bounds"
	}
	return "pair " + string(runes[i]) + " vs " + string(runes[j])
}
