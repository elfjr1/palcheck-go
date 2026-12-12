# palcheck-go

Small Go CLI that answers one question: does this string read the same
forwards and backwards once case and punctuation are ignored? It is the
kind of utility you reach for when a review asks for a palindrome check
and you would rather not rewrite the boring parts.

Normalisation folds letters with `unicode.ToLower`, keeps digits, and
drops every other rune, so unicode letters behave the same as ASCII.

## Quick start

```
go build -o palcheck .
./palcheck "A man, a plan, a canal: Panama"
```

```
yes     A man, a plan, a canal: Panama
```

## Flags

| flag       | default | meaning                                               |
|------------|---------|-------------------------------------------------------|
| `-explain` | false   | print cleaned form, length, and first mismatched pair |
| `-quiet`   | false   | print nothing; rely on the exit code                  |
| `-stdin`   | false   | read one candidate per line from standard input       |

Candidates passed on the command line are checked in order. With
`-stdin`, blank lines are skipped and each remaining line is checked
separately.

## Exit codes

| code | when                                               |
|------|----------------------------------------------------|
| 0    | every candidate is a palindrome                    |
| 1    | at least one candidate is not a palindrome         |
| 2    | usage error, no candidates, or unreadable stdin    |

The exit code is the contract: `-quiet` only removes the printed lines,
it never changes the status.

## Sample session

```
printf 'racecar\nnot a palindrome\n' | ./palcheck -stdin
```

```
yes     racecar
no      not a palindrome
```

With `-explain` the mismatch note names the first disagreeing pair:

```
./palcheck -explain "a-man-a-plan"
no      a-man-a-plan
  cleaned: "amanaplan"
  length:  9
  note:    pair a vs n
```

## Tests

```
go test ./...
go vet ./...
```

A clone lives at github.com/elfjr1/palcheck-go if you want the
same tree locally.
