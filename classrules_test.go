package grammar

import (
	"fmt"
	"testing"
)

// A rule in a character class is called, so an extension's version of it
// is used, one that doesn't exist is an error, and a failure report names
// it. That it matches as Raku's does is in rakuCases.
func TestRulesInClasses(t *testing.T) {
	const vowels = `grammar V { token TOP { <+vowel +[0..9]>+ }; token vowel { <[aeiou]> } }`
	base := MustCompile(vowels)
	if m := base.Parse("a1e"); !m.Defined() || m.At("vowel").Defined() {
		t.Errorf("Parse = %s, want a match with no captures", m.Dump())
	}
	welsh := MustCompile(`grammar W is V { token vowel { <[aeiouwy]> } }`, base)
	if base.Parse("cwm").Defined() || base.Parse("y1").Defined() || !welsh.Parse("y1").Defined() {
		t.Error("an extension's vowel isn't used")
	}
	if _, err := Compile(`grammar G { token TOP { <-vowl> } }`); fmt.Sprint(err) != "grammar G: rule TOP calls <vowl>, which doesn't exist" {
		t.Errorf("missing rule: %v", err)
	}
	for _, c := range []struct{ src, text, want string }{
		{vowels, "x", `grammar V: line 1, column 1: expected <vowel> or <[0..9]>, found "x"`},
		{`grammar V { token TOP { x <-vowel> }; token vowel { <[aeiou]> } }`, "xa", `grammar V: line 1, column 2: expected not <vowel>, found "a"`},
		{`grammar V { token TOP { x <[a..z] - vowel> }; token vowel { <[aeiou]> } }`, "x1", `grammar V: line 1, column 2: expected <[a..z]>, found "1"`},
	} {
		if _, err := MustCompile(c.src).ParseErr(c.text); fmt.Sprint(err) != c.want {
			t.Errorf("%s on %q:\n got %v\nwant %s", c.src, c.text, err, c.want)
		}
	}
	// A grammar's own version of a built-in name is what the name means, in
	// its own source or a parent's.
	own := MustCompile(`grammar O { token TOP { <+alpha>+ }; token alpha { x } }`)
	child := MustCompile(`grammar C is O { token TOP { <+alpha +[0]>+ } }`, own)
	for _, g := range []*Grammar{own, child} {
		if !g.Parse("xx").Defined() || g.Parse("ab").Defined() {
			t.Errorf("%s: its own alpha isn't used in a class", g.Name())
		}
	}
}
