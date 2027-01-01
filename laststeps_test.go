package grammar

import (
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// What a repeat of something that can match nothing takes to fail, in steps,
// against v0.10.2's count of them. It's counted there with StepLimit: the
// fewest that Parse needs. The others compare countEmpties on and off, where
// anything it leaves alone is as slow on both sides.
//
// most is what's allowed now. Where it's above v0.10.2's, following Raku gave
// the repeat more ways to match, and the reference's gaps say so: raise one
// only with a reason, and change the gap with it.
func TestStepsSinceTheLastRelease(t *testing.T) {
	defer func(limit int) { StepLimit = limit }(StepLimit)
	const words, long = "Go Raku and Perl", "Go, Raku and Perl, please"
	for _, c := range []struct {
		body, text string
		v0102      int
		most       int
	}{
		// Far fewer, as each count's failures are kept.
		{"<w> ** 0..12 '!'", words, 47_638, 1_500},
		{"<w> ** 0..20 '!'", long, 3_165_467, 4_000},
		{"<w> ** 1..12 '!'", words, 89_267, 1_500},
		{"<w> ** 3..12 '!'", words, 292_465, 1_700},
		{"<a> ** 0..12 b", "aaaaaaaaaaaa", 16_382, 1_500},
		{"<w>+ % <a> '!'", "Go Raku and", 24_771, 200},
		{"[ <w> ** 0..12 ] ** 0..12 '!'", "Go, Raku and", 879_289, 85_000},
		{"[ <w>? %% ',' ] ** 1..4 '!'", "ab,ab,ab", 698, 300},
		// Much the same.
		{"<w> ** 0..3 '!'", words, 134, 160},
		// More: an empty match kept, in one limited repeat inside another.
		{"[ <o> ** 0..12 ] ** 0..12 '!'", "aaaaaaaa", 2_045, 20_000},
		{"[ [ <o> ** 0..5 ] ** 0..5 ] ** 0..5 '!'", "aaaa", 526, 12_000},
		// More: a separator alone, in a repeat without a limit.
		{"[ a? %% a ]+ '!'", "aaaaaaaa", 461, 9_000},
		{"[ [ a? %% a ]+ ]+ '!'", "aaaaaa", 34_667, 850_000},
		// More: something reads what the repeat captures.
		{"<w> ** 0..4 '!' $<w>", "Go, Raku and", 152, 450},
		{"<w> ** 0..6 '!' $<w>", "Go, Raku and", 822, 5_000},
	} {
		g := MustCompile("grammar G { regex TOP { "+c.body+" }; regex w { \\w* \\W? }; regex a { a* }; regex o { a? }; "+
			"token q { $<w>=a $<w> <?{ no($/) }> } }", Assertion("no", func(*scalar.SV) bool { return false }))
		func() {
			defer func() {
				if e := recover(); e != nil {
					t.Errorf("%s on %q takes over %d steps, where v0.10.2 took %d: %v", c.body, c.text, c.most, c.v0102, e)
				}
			}()
			StepLimit = c.most
			if g.Parse(c.text).Defined() {
				t.Errorf("%s matches %q", c.body, c.text)
			}
		}()
	}
}

// A repeat that can go back into its items, as one with a ? or a ! can in a token and a
// pattern list can in a regex, fails in few steps on a text that its items can divide in
// many ways. Each of these took over four million before its failures were kept. In
// v0.16.0 an item never went back, so there was one way to divide it.
func TestStepsOfRepeatsThatGoBack(t *testing.T) {
	defer func(limit int) { StepLimit = limit }(StepLimit)
	StepLimit = 5_000 // with 40 letters, of which each place may be tried from each
	pl := MustPatternList("pl", "a b?", "a+", "a")
	for _, top := range []string{
		"token TOP { [ a | aa ]+? c }", "token TOP { [ a | aa ]+! c }", "token TOP { <r>+? c }",
		"token TOP { <r>+! c }", "token TOP { <r>*? c }", "token TOP { <r> **? 1..30 c }",
		"token TOP { <r> **! 1..30 c }", "token TOP { <r>+? % [ ',' | '' ] c }",
		"token TOP { [ <r> ]+? c }", "regex TOP { <@pl>+ c }", "regex TOP { [ <@pl> ]+ c }", "token TOP { <@pl>+? c }",
		// With a minimum, below which it can't end.
		"token TOP { [ a || aa ] **? 20 c }", "token TOP { [ a || aa ] **! 20..* c }", "token TOP { [ a || aa ] **? 15..30 % [ ',' | '' ] c }",
		"token TOP { [ :my $v = ''; a || aa ] **! 20..* c }", "regex TOP { [ a || <@pl> ] ** 2 c }",
		// With a :my in the repeat, or a list that's in a rule it calls, or is its separator.
		"token TOP { [ :my $v = 'x'; a || aa ]+? c }", "token TOP { [ :my $v = 'x'; a || aa ]+! c }",
		"token TOP { [ a :my $*D = 'x'; || aa :my $*D = 'y'; ]+? c }", "regex TOP { [ :my $v = 'x'; <@pl> ]+ c }",
		"regex TOP { <s>+ c }", "regex TOP { <t>+ c }", "regex TOP { <p>+ c }", "regex TOP { <p::q>+ c }", "regex TOP { a+ % <@pl> c }", "regex TOP { \\w+ %% <@pl> c }",
	} {
		g := MustCompile("grammar G { "+top+"; regex r { a+ }; regex s { <@pl> }; regex t { <s> }; proto regex p {*}; regex p:sym<x> { <@pl> }; proto regex p::q {*}; regex p::q:sym<x> { <@pl> } }", pl)
		func() {
			defer func() {
				if e := recover(); e != nil {
					t.Errorf("%s: %v", top, e)
				}
			}()
			if g.Parse(strings.Repeat("a", 40)).Defined() {
				t.Errorf("%s matches", top)
			}
			if !g.Parse(strings.Repeat("a", 40) + "c").Defined() {
				t.Errorf("%s doesn't match with a c", top)
			}
		}()
	}
}

// A repeat's failures aren't kept where another way to the same place matters: for
// Exhaustive, which wants them all, and where it leaves a variable with another value.
func TestFailuresThatMatter(t *testing.T) {
	g := MustCompile(`grammar G { regex TOP { <@pl>+ b? } }`, MustPatternList("pl", "a+", "a"))
	n := 0
	for range g.FindAll("aaaab", Exhaustive()).All() {
		n++
	}
	if n != 41 {
		t.Errorf("Exhaustive gives %d matches, not 41", n)
	}
	g = MustCompile(`grammar G {
	token TOP { :my $a = ''; [ a :my $*D = 'x'; || aa :my $*D = 'y'; ] **? 2 <dy> }
	token dy { $*D }
}`)
	for text, want := range map[string]bool{"aaax": true, "aaay": true, "aay": false, "aaaay": true, "aaaax": false} {
		if g.Parse(text).Defined() != want {
			t.Errorf("%q: not %v", text, want)
		}
	}
}

// Where the items have few ways to match, the steps a repeat with no maximum takes to fail
// grow with the length of the text, and not with its square, however many items come before.
func TestStepsGrowWithTheLength(t *testing.T) {
	defer func(limit int) { StepLimit = limit }(StepLimit)
	StepLimit = 20_000
	for _, body := range []string{"[ a || aa ]+? c", "[ a | aa ]+! c", "[ :my $v = 'x'; a || aa ]+? c", "[ a :my $v = 'x'; || aa :my $v = 'y'; ]*? c"} {
		if _, err := MustCompile("grammar G { token TOP { " + body + " } }").ParseErr(strings.Repeat("a", 1000)); err == nil || strings.Contains(err.Error(), "Limit") {
			t.Errorf("%s: %v", body, err)
		}
	}
}
