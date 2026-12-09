package main

import (
	"strings"
	"testing"
)

func TestIsPalindrome(t *testing.T) {
	cases := []string{
		"A man, a plan, a canal: Panama",
		"racecar",
		"Never odd or even",
		"1221",
	}
	for _, c := range cases {
		if !IsPalindrome(c) {
			t.Errorf("IsPalindrome(%q) = false, want true", c)
		}
	}
}

func TestIsNotPalindrome(t *testing.T) {
	cases := []string{
		"a-man-a-plan",
		"palcheck",
		"1234",
	}
	for _, c := range cases {
		if IsPalindrome(c) {
			t.Errorf("IsPalindrome(%q) = true, want false", c)
		}
	}
}

func TestMismatchPair(t *testing.T) {
	i, j := Mismatch("abcd")
	if i != 0 || j != 3 {
		t.Fatalf("Mismatch() = (%d, %d), want (0, 3)", i, j)
	}
	if i, j := Mismatch("aba"); i != -1 || j != -1 {
		t.Fatalf("Mismatch() on palindrome = (%d, %d), want (-1, -1)", i, j)
	}
}

func TestCheckBlankCandidate(t *testing.T) {
	res := Check(" ... ")
	if res.Palindrome {
		t.Fatal("blank candidate must not report palindrome")
	}
	if !strings.Contains(res.Reason, "no comparable") {
		t.Fatalf("Reason = %q", res.Reason)
	}
}

func TestCheckRecordsCleanedForm(t *testing.T) {
	res := Check("Top spot!")
	if res.Cleaned != "topspot" {
		t.Fatalf("Cleaned = %q", res.Cleaned)
	}
	if !res.Palindrome {
		t.Fatal("Top spot should be a palindrome")
	}
}
