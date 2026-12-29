package grammar

import (
	"fmt"
	"strings"
	"testing"
)

// Three things about repeats, as Raku has them: a list that may be empty
// takes a separator alone, with %%; a count's captures are a list, however
// few it allows; and a count's ?, ! or : comes before it.
func init() {
	for i, body := range []string{
		"a* %% ','", "a? %% ','", "a ** 0..3 %% ','", "<a>* %% ','", "<a>? %% ','", "[ a* %% ',' ] ',' b?", "a* %% <c> b",
		"<a> ** 0..1", "<a> ** 1", "<a> ** 1..1 b?", "(a) ** 0..1 b?", "[ <a> b? ] ** 1", "<a> ** 0..1 % ','", "<a>? b?", "$<x>=[ a ] ** 0..1 b?",
		"a **? 0..2 <a>*", "<a> **?1..3 b?", "<a> **! 0..2 <a>?", "<a> **: 0..2 a?", "<a> ** ? 0..2 a? b", "<a> **? 1..* % ',' ','?", "<a> **? 2 b?",
		"<!after a* %% ','> b", "[ <a>* %% ',' | b ] a?", "[ a? %% ',' b | <c> a ]",
	} {
		for _, kind := range []string{"regex", "token"} {
			if kind == "token" && strings.HasPrefix(body, "[ a* %% ',' ] ','") {
				continue // Rakudo goes back into it: see Differences from Raku
			}
			rakuCases = append(rakuCases, rakuCase{
				Src:    fmt.Sprintf("grammar Rep%s%c { %s TOP { %s }; %s a { a }; %s c { ',' } }", kind, 'A'+i, kind, body, kind, kind),
				Inputs: []string{"", ",", "a", "a,", "a,a", "aa", "ab", "b", ",b", "aab", "aaa", ",,", ",a"},
			})
		}
	}
}

// A search skips no place where a list can start with its separator, and a
// lookbehind finds one as wide as it can be.
func TestSeparatorAlone(t *testing.T) {
	for _, body := range []string{"a* %% ',' b", "a? %% ',' b", "<!before b> a* %% ',' b", "a ** 0..2 %% ',' b"} {
		g := MustCompile("grammar G { regex TOP { " + body + " } }")
		if got := g.Find("xx,b").At("~").Str(); got != ",b" {
			t.Errorf("%s finds %q, want \",b\"", body, got)
		}
	}
	g := MustCompile("grammar G { regex TOP { <?after x a? %% [ ','+ ]> b } }")
	if !g.Find("xa,,,b").Defined() {
		t.Error("a lookbehind misses a separator of any length after one item")
	}
	if _, err := Compile("grammar G { token TOP { a* %% <TOP> } }"); err == nil || !strings.Contains(err.Error(), "left-recursive") {
		t.Errorf("a rule that can start with itself, as a separator: %v", err)
	}
}

func TestCountModeComesFirst(t *testing.T) {
	for _, c := range [][2]string{{"a ** 0..2?", "**? 0..2"}, {"a ** 2!", "**! 0..2"}, {"a ** 0..*:", "**: 0..2"}} {
		if _, err := Compile("grammar G { token TOP { " + c[0] + " } }"); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: %v", c[0], err)
		}
	}
}
