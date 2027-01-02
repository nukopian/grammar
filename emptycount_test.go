package grammar

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// Repeats with a maximum, of items that match no text before, after or
// between their other ways of matching, as Raku has them. A frugal one isn't
// here, as Rakudo loses count: see Differences from Raku.
func init() {
	for i, body := range []string{
		"<a> ** 0..3 b?", "<d> ** 0..3 b", "<d> ** 0..3", "<e> ** 0..3 b", "<e> ** 1..3",
		"[ <d> ** 0..2 ] ** 0..2 b", "<d> ** 0..3 % <c> b", "<d> ** 0..2 %% <c> b", "<e>? b", "<d>? <d>? b", "<d>* % ',' b",
		"[ <d> | <c> ] ** 0..3 b", "$<x>=[ a?? ] ** 0..3 b",
		// These match a text that v0.10.2 didn't, or no longer match one it did.
		"<f> ** 0..3 % ','", "[ [ b ] ** 0..40 ] ** 0..5 % <a>", "<t>", "[ <t> | b ]",
	} {
		rakuCases = append(rakuCases, rakuCase{
			Src: fmt.Sprintf("grammar Count%c { regex TOP { %s }; regex a { a* }; regex c { ','? }; "+
				"regex d { a?? }; regex e { '' || ab || a }; regex f { b? }; token t { [ \\w?? ]? } }", 'A'+i, body),
			Inputs: []string{"", "b", "ab", "aab", "aaab", "abab", "aaaab", "a,ab", ",b", "aa"},
		})
	}
}

var emptySeed, emptyTries uint64 = 2, 800

// Counting the empty items changes nothing: not what matches, how much of
// the text, its captures or a report, over made-up patterns and short texts.
func TestCountEmptiesChangesNothing(t *testing.T) {
	defer func(limit int) { countEmpties, StepLimit = true, limit }(StepLimit)
	StepLimit = 30_000
	rnd := rand.New(rand.NewPCG(1, emptySeed))
	pick := func(from ...string) string { return from[rnd.IntN(len(from))] }
	var node func(depth int) string
	node = func(depth int) string {
		if depth == 0 {
			return pick("a", "b", "<a>", "<d>", "<e>", "<f>", "<x=d>", "''", "','", "<@pl>", "SETS")
		}
		in := node(depth - 1)
		switch rnd.IntN(6) {
		case 0:
			return "[ " + in + " " + pick("|", "||", "") + " " + node(depth-1) + " ]"
		case 1:
			return "( " + in + " )"
		}
		s := "[ " + in + " ]" + pick("?", "??", " ** 0..2", " ** 1..3", " **? 0..3", " ** 2..3", "*", " **? 1..2", " **? 3", " **! 2..*", "+?", "*?", "+!", "*!", "?!", " **! 1..3")
		if rnd.IntN(4) == 0 {
			s += pick(" % ", " %% ") + "[ " + node(0) + " ]"
		}
		return s
	}
	texts := []string{"", "a", "b", "ab", "aab", "aba", "a,b", ",ab", "aabb"}
	even := Assertion("even", func(m *scalar.SV) bool { return strings.Count(m.Dump(), "from")%2 == 0 })
	pats := MustPatternList("pl", "a b?", "a+", "<e>")
	kept, compared, saved, refused := 0, 0, 0, 0
	for i := range emptyTries {
		body := node(1+rnd.IntN(3)) + " " + pick("", "b", "a", "$<a>", "<d>?", "READS")
		src := fmt.Sprintf("grammar G { %s TOP { %s }; regex a { a* }; regex d { a?? }; regex e { '' || ab || a }; regex f { '' || aa || a || ',' } }", pick("regex", "regex", "token"), body)
		if i%7 == 0 {
			src = strings.Replace(src, "$<a>", "", 1)
		}
		// What reads captures, in the repeat's rule, in one that calls it, in
		// one it calls, and in one that has nothing to do with it.
		top := body
		switch rnd.IntN(10) {
		case 0:
			top = body + " <?{ even($/) }>"
		case 1:
			top = "<in> <?{ even($/) }>"
		case 2:
			top = "<in> $<in>"
		case 3:
			top = body + " {} <u($<a>)>"
		case 4:
			top = body + " {} :my $v = $<d>; $v"
		case 5:
			top = "<x=a> <in> $<x>"
		case 6:
			top = "[ " + body + " <e> ] ** 0..2 b? <?{ even($/) }>"
		case 8:
			top = body + " b? $<x>"
		case 7:
			top = "( " + body + " ) $<d>? $0"
		}
		src = strings.Replace(src, "TOP { "+body+" }", "TOP { "+top+" }", 1)
		src = strings.TrimSuffix(src, " }") + "; " + pick("regex", "token") + " in { " + body + " }; token u($t) { $t }; " +
			pick("", "token q { $<a>=a $<a> }", "token q { a <?{ even($/) }> }") + " }"
		// In some, a repeat's items leave a variable with one value or another, which
		// what follows can read.
		sets, reads, declares := "a", "b", ""
		if i%3 == 0 {
			sets, reads, declares = "[ a :my $v = 'a'; || aa :my $v = 'b'; || b :my $v = ''; ]", "$v", ":my $v = 'b'; "
		}
		src = strings.NewReplacer("SETS", sets, "READS", reads, " TOP { ", " TOP { "+declares, " in { ", " in { "+declares).Replace(src)
		g, err := Compile(src, even, pats)
		if err != nil {
			refused++
			continue
		}
		for _, text := range texts {
			got := func() (out []string) {
				defer func() {
					if e, ok := recover().(*StepLimitError); ok {
						// Counting saves steps, so where the limit is reached can differ.
						out = []string{fmt.Sprintf("%T: %d", e, e.Limit)}
					}
				}()
				m, err := g.ParseErr(text)
				return append(out, g.Parse(text).Dump(), g.Subparse(text).Dump(), m.Dump(), fmt.Sprint(err), g.Find(text+"b").Dump())
			}
			countEmpties = true
			with := got()
			countEmpties = false
			without := got()
			if len(without) == 1 && len(with) > 1 {
				saved++ // it took too long without
				continue
			}
			if !slices.Equal(with, without) {
				t.Fatalf("%s on %q:\n with: %s\n without: %s", src, text, with, without)
			}
			if strings.Contains(with[0], `"~" => ""`) {
				kept++
			}
			compared++
		}
	}
	if compared < 3000 || kept < 100 || saved == 0 || refused > int(emptyTries)/4 {
		t.Errorf("%d comparisons, %d with something empty, %d too slow without, %d refused", compared, kept, saved, refused)
	}
}

// A repeat of something that can match nothing answers at once, however
// high its maximum, whether it matches or not, and so for a report.
func TestEmptiesAreCounted(t *testing.T) {
	defer func(limit int) { StepLimit = limit }(StepLimit)
	StepLimit = 2_500_000 // rather than a time, which a busy machine can miss
	many := strings.Repeat("a", 12)
	for _, c := range []struct {
		body, text string
		matches    bool
	}{
		{"[ a* ] ** 0..100000", "", true}, {"[ a* ] ** 0..100000", "aaa", true}, {"[ a* ] ** 0..1000000", "aaa", true},
		{"<a> ** 0..100000", "aaa", true}, {"[ a? ] ** 0..30 b", many, false}, {"<a> ** 0..4 b", many, false},
		{"[ [ a? ] ** 0..8 ] ** 0..8 c", "", false}, {"[ a?? ] ** 0..30 b", many, false},
		{strings.Repeat("[ a* ]? ", 40) + "b", "", false}, {strings.Repeat("[ ", 30) + "a*" + strings.Repeat(" ]?", 30) + " b", "", false},
		{strings.Repeat("[ a* ]* % ',' ", 30) + "b", "", false},
		{"<d> ** 0..3000 b", many, false}, {"<d> ** 0..3000", many, true}, {"<d> **? 0..3000 b", many, false},
		{"<w> ** 0..12 '!'", "Go, Raku and Perl, please", false}, {"[ <w> ** 0..12 ] ** 0..12 '!'", "Go, Raku", false},
		{"[ <w> ** 0..12 ] ** 0..12 '!'", "Go, Raku and Perl", false}, {"[ <w> ** 1..12 ] ** 0..12 '!'", "Go, Raku and Perl", false},
		{"[ <w> ** 2..12 % '' ] ** 1..12 '!'", "Go, Raku and Perl", false},
		{`$<k>=<[a"]> <a> ** 0..100000 $<k>`, "aaa", true},
	} {
		for _, kind := range []string{"regex", "token"} {
			if kind == "token" && c.matches && (strings.HasPrefix(c.body, "<d>") || strings.HasPrefix(c.body, "$")) {
				continue // it needs to go back
			}
			// Some of the grammar's other rules read captures, but not these.
			g := MustCompile("grammar G { "+kind+" TOP { "+c.body+" }; regex a { a* }; regex d { a?? }; regex w { \\w* \\W? }; "+
				"token q { $<a>=a $<a> {} <u($<a>)> <?{ no($/) }> }; token u($t) { $t } }", Assertion("no", func(*scalar.SV) bool { return false }))
			if got := g.Parse(c.text).Defined(); got != c.matches {
				t.Errorf("%s %s on %q: %v", kind, c.body, c.text, got)
			}
			if m, err := g.ParseErr(c.text); m.Defined() != c.matches || err != nil && strings.Contains(err.Error(), "Limit") {
				t.Errorf("%s %s on %q: %v", kind, c.body, c.text, err)
			}
		}
	}
}
