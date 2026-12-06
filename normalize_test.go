package main

import "testing"

func TestNormalizeKeepsLettersAndDigits(t *testing.T) {
	got := NormalizeString("A man, a plan, a canal: Panama")
	want := "amanaplanacanalpanama"
	if got != want {
		t.Fatalf("NormalizeString() = %q, want %q", got, want)
	}
}

func TestNormalizeLowercasesUnicode(t *testing.T) {
	got := NormalizeString("Arger, REGRA!")
	want := "argerregra"
	if got != want {
		t.Fatalf("NormalizeString() = %q, want %q", got, want)
	}
}

func TestNormalizeDropsPunctuationAndSpaces(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"   ", ""},
		{"--", ""},
		{"a1b2", "a1b2"},
		{"no.way!", "noway"},
	}
	for _, c := range cases {
		if got := NormalizeString(c.in); got != c.want {
			t.Errorf("NormalizeString(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestIsBlank(t *testing.T) {
	if !IsBlank(" ,.; ") {
		t.Fatal("punctuation-only candidate should be blank")
	}
	if IsBlank("a") {
		t.Fatal("letter candidate should not be blank")
	}
}

func TestFoldCollapseTrims(t *testing.T) {
	if got := FoldCollapse("  racecar  "); got != "racecar" {
		t.Fatalf("FoldCollapse() = %q", got)
	}
}
