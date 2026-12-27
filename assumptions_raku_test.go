package grammar_test

// The rows of "What you might assume" in docs/REFERENCE.md, which says
// that each behaves the same in grammar and in Raku: assumptions has what
// each row claims, and TestAssumptionsMatchRaku checks it in both.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// claim is what one grammar does with one text.
type claim struct {
	// Rules is the grammar's body. In it, @names is a list of the one
	// phrase Ab, and small($/) checks that the match is at most 100.
	Rules string `json:"rules"`
	// How is parse, subparse or find, which gives every match's text; or
	// captures, which parses and gives the captures, sorted by name, an
	// array's in brackets.
	How  string `json:"how"`
	Text string `json:"text"`
	Want string `json:"want"` // what it gives, or no match
}

const noMatch = "no match"

var assumptions = []struct {
	row    string // how the row starts
	claims []claim
}{
	{"`token TOP { \\d+ 5 }` matches \"125\"", []claim{
		{`token TOP { \d+ 5 }`, "parse", "125", noMatch},
		{`regex TOP { \d+ 5 }`, "parse", "125", "125"},
		{`token TOP { \d ** 2 5 }`, "parse", "125", "125"},
	}},
	{"In a `rule`, `\\|` compares whole phrases", []claim{
		{`rule TOP { sales assistant | sales assistant manager }`, "subparse", "sales assistant manager", "sales assistant "},
		{`rule TOP { 'sales assistant' | 'sales assistant manager' }`, "subparse", "sales assistant manager", "sales assistant manager"},
		{`rule TOP { sales assistant manager | sales assistant }`, "subparse", "sales assistant manager", "sales assistant manager"},
	}},
	{"`a \\| ab` tries `a` first", []claim{
		{`token TOP { a | ab }`, "subparse", "ab", "ab"},
		{`token TOP { a || ab }`, "subparse", "ab", "a"},
	}},
	{"A space in a pattern matches a space", []claim{
		{`token TOP { a b }`, "parse", "ab", "ab"},
		{`token TOP { a b }`, "parse", "a b", noMatch},
		{`regex TOP { a b }`, "parse", "a b", noMatch},
		{`rule TOP { a b }`, "parse", "a \n b", "a \n b"},
		{`token TOP { a \s b }`, "parse", "a b", "a b"},
		{`token TOP { a ' ' b }`, "parse", "a b", "a b"},
		{`token TOP { 'a b' }`, "parse", "a b", "a b"},
	}},
	{"`Parse` finds the pattern in the text", []claim{
		{`token TOP { '£' \d+ }`, "parse", "£45 pa", noMatch},
		{`token TOP { '£' \d+ }`, "subparse", "£45 pa", "£45"},
		{`token TOP { '£' \d+ }`, "subparse", "Salary £45 pa", noMatch},
		{`token TOP { '£' \d+ }`, "find", "Salary £45 pa", "£45"},
	}},
	{"A capture is one match", []claim{
		{`token TOP { <x>+ }; token x { x }`, "captures", "x", "x=[x]"},
		{`token TOP { a <x>* }; token x { x }`, "captures", "a", "x=[]"},
		{`token TOP { <x> <x> }; token x { x }`, "captures", "xx", "x=[x x]"},
		{`token TOP { a <x>? }; token x { x }`, "captures", "ax", "x=x"},
		{`token TOP { a <x>? }; token x { x }`, "captures", "a", ""},
	}},
	{"`<alias=name>` captures only as `alias`", []claim{
		{`token TOP { <min=num> }; token num { \d }`, "captures", "1", "min=1 num=1"},
		{`token TOP { <min=.num> }; token num { \d }`, "captures", "1", "min=1"},
	}},
	{"`'e'` matches the e of", []claim{
		{`token TOP { caf 'e' }`, "subparse", "cafe\u0301", noMatch},
		{`token TOP { café }`, "parse", "cafe\u0301", "café"},
		{"token TOP { cafe\u0301 }", "parse", "café", "café"},
	}},
	{"A check that rejects \"224 hours\"", []claim{
		{`token TOP { <n> ' hours' }; token n { \d+ <?{ small($/) }> }`, "find", "224 hours", "24 hours"},
		{`token TOP { <!after \d> <n> ' hours' }; token n { \d+ <?{ small($/) }> }`, "find", "224 hours", ""},
	}},
	{"`.` stops at the end of a line", []claim{
		{`token TOP { a . b }`, "parse", "a\nb", "a\nb"},
		{`token TOP { a \N b }`, "parse", "a\nb", noMatch},
	}},
	{"A literal ignores case", []claim{
		{`token TOP { 'Ab' }`, "parse", "ab", noMatch},
		{`token TOP { @names }`, "parse", "ab", noMatch},
		{`token TOP { @names }`, "parse", "Ab", "Ab"},
		{`token TOP { :i 'Ab' }`, "parse", "ab", "ab"},
	}},
}

// in is what c's grammar gives in Go.
func (c claim) in() (string, error) {
	g, err := grammar.Compile("grammar G { "+c.Rules+" }",
		grammar.NewWordList("names").Add("Ab"),
		grammar.Assertion("small", func(m *scalar.SV) bool { return m.At("~").Int() <= 100 }))
	if err != nil {
		return "", err
	}
	text := func(m *scalar.SV) string { return m.At("~").Str() }
	var m *scalar.SV
	switch c.How {
	case "find":
		var found []string
		for _, m := range g.FindAll(c.Text).Items() {
			found = append(found, text(m))
		}
		return strings.Join(found, "|"), nil
	case "subparse":
		m = g.Subparse(c.Text)
	default:
		m = g.Parse(c.Text)
	}
	if !m.Defined() {
		return noMatch, nil
	}
	if c.How != "captures" {
		return text(m), nil
	}
	var out []string
	for _, k := range m.HV().KeysSlice() {
		switch v := m.At(k); {
		case k == "from" || k == "to" || k == "~":
		case v.Ref() == "ARRAY":
			var each []string
			for _, x := range v.AV().Items() {
				each = append(each, text(x))
			}
			out = append(out, k+"=["+strings.Join(each, " ")+"]")
		case v.Defined():
			out = append(out, k+"="+text(v))
		}
	}
	slices.Sort(out)
	return strings.Join(out, " "), nil
}

const claimsScript = `
use MONKEY-SEE-NO-EVAL;
my @names = 'Ab';
sub small($/) { +$/ <= 100 }
my @out;
for @(Rakudo::Internals::JSON.from-json($*IN.slurp)) -> $c {
    my $g = EVAL 'no worries; my grammar G { ' ~ $c<rules> ~ ' }';
    my $text = $c<text>;
    if $c<how> eq 'find' {
        my @found;
        my $pos = 0;
        while $pos <= $text.chars {
            my $m = $g.subparse($text, :$pos);
            if $m { @found.push: ~$m; $pos = $m.to max $pos + 1 } else { $pos++ }
        }
        @out.push: @found.join('|');
        next;
    }
    my $m = $c<how> eq 'subparse' ?? $g.subparse($text) !! $g.parse($text);
    @out.push: !$m ?? 'no match' !! $c<how> ne 'captures' ?? ~$m
        !! $m.hash.sort(*.key).map({ .key ~ '=' ~ (.value ~~ Positional ?? '[' ~ .value.map(~*).join(' ') ~ ']' !! ~.value) }).join(' ');
}
print Rakudo::Internals::JSON.to-json(@out);
`

func TestAssumptionsMatchRaku(t *testing.T) {
	_, section, ok := strings.Cut(readReference(t), "\n## What you might assume\n")
	if !ok {
		t.Fatal("the reference has no What you might assume")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	_, table, _ := strings.Cut(section, "|---|---|---|\n")
	rows := strings.Split(strings.TrimSpace(table), "\n")
	for _, row := range rows {
		n := 0
		for _, a := range assumptions {
			if strings.HasPrefix(row, "| "+a.row) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d entries in assumptions, not 1, for the row %.80q", n, row)
		}
	}
	if len(rows) != len(assumptions) {
		t.Errorf("%d rows in the reference, and %d in assumptions", len(rows), len(assumptions))
	}

	var claims []claim
	for _, a := range assumptions {
		claims = append(claims, a.claims...)
	}
	checkClaims(t, claims)
}

// checkClaims checks each claim in grammar and in Raku.
func checkClaims(t *testing.T, claims []claim) {
	t.Helper()
	for _, c := range claims {
		if got, err := c.in(); err != nil || got != c.Want {
			t.Errorf("%s, %s of %q: grammar gives %q (%v), not %q", c.Rules, c.How, c.Text, got, err, c.Want)
		}
	}

	if _, err := exec.LookPath("raku"); err != nil {
		t.Log("Raku not compared: raku isn't installed")
		return
	}
	in, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("raku", "-e", claimsScript)
	cmd.Stdin = bytes.NewReader(in)
	out, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			err = fmt.Errorf("%w: %s", err, e.Stderr)
		}
		t.Fatalf("raku: %v", err)
	}
	var got []string
	if err := json.Unmarshal(out, &got); err != nil || len(got) != len(claims) {
		t.Fatalf("raku's output: %v: %s", err, out)
	}
	for i, c := range claims {
		if got[i] != c.Want {
			t.Errorf("%s, %s of %q: Raku gives %q, not %q", c.Rules, c.How, c.Text, got[i], c.Want)
		}
	}
}
