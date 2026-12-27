package grammar_test

import (
	"fmt"
	"testing"

	"github.com/nukopian/grammar"
)

// lineEnds are the characters that end a line in Raku, and \r\n, which is
// one line ending, not two.
var lineEnds = []string{"\n", "\r\n", "\r", "\v", "\f", "\u0085", "\u2028", "\u2029"}

// Lines end where Raku's do, for \n, \N, ^^ and $$, whichever line ending
// the text has, with \r\n taken whole.
func TestLineEndingsMatchRaku(t *testing.T) {
	var claims []claim
	for _, end := range lineEnds {
		two, three := "ab"+end+"cd", "ab"+end+end+"cd"+end
		claims = append(claims,
			claim{`token TOP { \w+ \n \w+ }`, "parse", two, two},
			claim{`token TOP { \w+ \n \n \w+ \n }`, "parse", three, three},
			claim{`token TOP { \w+ \n \n \w+ }`, "parse", two, noMatch},
			claim{`regex TOP { \w+ \n+ \n \w+ \n }`, "parse", three, three},
			claim{`regex TOP { \w+ \n+ \n \w+ }`, "parse", two, noMatch},
			claim{`token TOP { \w+ \n ** 2 \w+ }`, "parse", two, noMatch},
			claim{`token TOP { \w+ <[\n]> \w+ }`, "parse", two, two},
			claim{`token TOP { \w+ <-[\N]> \w+ }`, "parse", two, two},
			claim{`token TOP { \w+ <[\nx]>+ \w+ \n }`, "parse", three, three},
			claim{`token TOP { \N+ }`, "find", three, "ab|cd"},
			claim{`token TOP { <-[\n]>+ }`, "find", three, "ab|cd"},
			claim{`token TOP { \w+ $$ }`, "find", three, "ab|cd"},
			claim{`token TOP { ^^ \w+ }`, "find", three, "ab|cd"},
			claim{`token TOP { ^^ \N* $$ }`, "find", three, "ab||cd"},
			claim{`regex TOP { ^^ .*? $$ }`, "find", three, "ab||cd"},
			claim{`token TOP { <?after \n> \w+ }`, "find", three, "cd"},
			claim{`token TOP { <?after b \n> \w+ }`, "find", two, "cd"},
			claim{`token TOP { [ ^^ \w* $$ \n ]+ }`, "parse", three, three},
			// After the last line's ending, there's no line to start or end.
			claim{`token TOP { \w+ \n $$ }`, "parse", "ab" + end, noMatch},
			claim{`token TOP { \w+ \n ^^ }`, "parse", "ab" + end, noMatch},
			claim{`token TOP { \w+ $$ }`, "parse", "ab", "ab"},
			claim{`token TOP { ^^ $$ }`, "parse", "", ""},
			claim{`token TOP { ^^ $$ \n }`, "parse", end, end},
		)
	}
	checkClaims(t, claims)
}

// The line and column in a failure report count lines as ^^ does, and what
// was found stops before the line's ending.
func TestLineEndingsInReports(t *testing.T) {
	g := grammar.MustCompile(`grammar G { token TOP { [ \w+ \n ]+ x } }`)
	for _, end := range lineEnds {
		_, err := g.ParseErr("ab" + end + "cd" + end + "!? no" + end + "x")
		if want := `grammar G: line 3, column 1: expected 'x', found "!? no"`; fmt.Sprint(err) != want {
			t.Errorf("%q: %v, want %s", end, err, want)
		}
	}
}
