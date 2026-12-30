package grammar

import (
	"slices"
	"testing"

	"github.com/nukopian/scalar"
)

// withoutBounds runs f with lookbehinds trying every start, as before.
func withoutBounds(f func()) {
	defer func() { boundLookbehind = true }()
	boundLookbehind = false
	f()
}

// matchAll is what a grammar makes of text, to compare: its parse,
// subparse and every match FindAll finds.
func matchAll(g *Grammar, text string) *scalar.SV {
	return scalar.Value([]any{g.Parse(text), g.Subparse(text), scalar.Value(g.FindAll(text))})
}

// Narrowing a lookbehind's starts changes no match, over every Raku case
// and lookbehinds of every shape of width.
func TestLookbehindChangesNothing(t *testing.T) {
	type tc struct {
		g     *Grammar
		texts []string
	}
	var cases []tc
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		cases = append(cases, tc{g, c.Inputs})
	}
	texts := []string{"£45k and £55,000 a year. What next: Lead", "ab. ab:  What a  b", "xxyx", "", "Ab aB", "1 2 3",
		"up to 40 hours, Max 48, upTo 3", "backup to 4", "up   to\tx"}
	for _, src := range []string{
		`grammar L1 { token TOP { <?after '£'> \d+ } }`,
		`grammar L2 { regex TOP { <?after <[.!?:]> \s+> What } }`,
		`grammar L3 { token TOP { <?after \d ** 2..3 > \s } }`,
		`grammar L4 { token TOP { <?after [ ab | b ]> \s* <:Lu> } }`,
		`grammar L5 { token TOP { <!after x> y } }`,
		`grammar L6 { token TOP { <?after <w> '.'> \s }; token w { \w+ } }`,
		`grammar L7 { token TOP { <?after :i ab> . } }`,
		`grammar L8 { token TOP { <?after a? > b } }`,
		`grammar L9 { token TOP { <?after [ x+ ]+ % y > \s? } }`,
		`grammar L10 { token TOP { <?after <@p> > . } }`,
		`grammar L11 { token TOP { <?after [ \w+ & ab ] > . } }`,
		`grammar L12 { token TOP { <?after '(' ~ ')' \w > . } }`,
		`grammar L13 { token TOP { <?after <r> > . }; token r { a <r>? } }`,
		`grammar L14 { token TOP { <!after @h \s+> \d } }`,
		`grammar L15 { token TOP { <?after @h \s ** 1..3> \w } }`,
		`grammar L16 { token TOP { <?after @loose> \s } }`,
	} {
		cases = append(cases, tc{MustCompile(src, MustPatternList("p", `a`, `ab`, `\d+`), hedgeList(), looseList()), texts})
	}
	// A lookbehind whose pattern starts with a regex terminal: Find skips
	// to where the regex next matches, but a lookbehind can't narrow its
	// starts by that, so tries them all.
	cases = append(cases,
		tc{New("L17").Token("TOP", Seq(NotAfter(Call("e")), Class(isWord))).Token("e", Re(`[ab]+`)), append(texts, "a", "xa ba")},
		tc{New("L18").Token("TOP", Seq(After(Re(`\d+`)), Lit("k"))), texts})
	for _, c := range cases {
		for _, text := range c.texts {
			with := matchAll(c.g, text)
			var without *scalar.SV
			withoutBounds(func() { without = matchAll(c.g, text) })
			if d := with.Diff(without); d != "" {
				t.Errorf("%s on %q: %s", c.g.Name(), text, d)
			}
		}
	}
}

// hedgeList and looseList are word lists for lookbehinds to use: one with
// a bounded width, one without.
func hedgeList() *WordList {
	return NewWordList("h", FoldCase(), WholeWords(), Plurals()).Add("up to").Add("max").Add("ab")
}

func looseList() *WordList {
	return NewWordList("loose", FoldCase(), LooseSpacing()).Add("up to").Add("ab")
}

// The width of what a pattern can match, as lookbehinds use it.
func TestWidth(t *testing.T) {
	g := MustCompile(`grammar W { token TOP { x }; token w { ab }; token r { a <r>? } }`, hedgeList(), looseList())
	for src, want := range map[string][2]int{
		`'£'`:              {1, 1},
		`\d ** 2..3`:       {2, 3},
		`\d+`:              {1, -1},
		`[ ab | b ]`:       {1, 2},
		`<w> '.'`:          {3, 3},
		`<r>`:              {1, -1}, // recursive: no telling how long
		`x+ % y`:           {1, -1},
		`x ** 2 % y`:       {3, 3},
		`x ** 1..3 % ','`:  {1, 5},
		`x ** 1..2 %% ','`: {1, 4},
		`[ \w+ & ab ]`:     {2, 2},
		`'(' ~ ')' \w`:     {3, 3},
		`a?`:               {0, 1},
		`@h`:               {0, 6}, // its longest phrase is the plural "up tos"
		`@h \s`:            {1, 7},
		`@loose`:           {0, -1}, // any run of spacing matches a space
	} {
		body := MustCompile(`grammar T is W { token t { `+src+` } }`, g, hedgeList(), looseList()).lookup("t").body
		lo, hi := g.width(body, map[string]bool{})
		if [2]int{lo, hi} != want {
			t.Errorf("%s: width %d..%d, want %d..%d", src, lo, hi, want[0], want[1])
		}
	}
}

// A lookbehind stops at its place: what takes text goes no further, and what
// only looks sees past it. These are what the Raku cases can't ask: Raku
// matches a list, and a rule, backwards there, and has no regex terminals.
func TestLookbehindStopsAtItsPlace(t *testing.T) {
	list := func(opts ...ListOption) *WordList {
		return NewWordList("u", opts...).Add("per").Add("per annum").Add("on site")
	}
	raku := func(body string, uses ...Use) *Grammar {
		return MustCompile(`grammar G { token TOP { `+body+` }; token fig { \d+ }; token unit { per | 'per annum' } }`, uses...)
	}
	after := func(n Node) *Grammar { return New("G").Token("TOP", After(n)) }
	for _, c := range []struct {
		name string
		g    *Grammar
		text string
		want []int // the places it's true
	}{
		{"list", raku(`<?after @u>`, list()), "per annum", []int{3, 9}},
		{"list, WholeWords", raku(`<?after @u>`, list(WholeWords())), "per annum pers", []int{3, 9}},
		{"list, LooseSpacing", raku(`<?after @u>`, list(LooseSpacing())), "per  annum", []int{3, 10}},
		{"list, JoinedSpacing", raku(`<?after @u>`, list(JoinedSpacing())), "perannum onsite", []int{3, 8, 15}},
		{"list, ExactAcronyms", raku(`<?after @a>`, NewWordList("a", FoldCase(), ExactAcronyms()).Add("IT").Add("IT support")), "IT support", []int{2, 10}},
		{"list among branches", raku(`<?after [ @u | x ] >`, list()), "per annum", []int{3, 9}},
		{"list a branch goes on to", raku(`<?after [ p @e? | per ]>`, NewWordList("e").Add("er annum")), "per annum", []int{1, 3, 9}},
		{"a branch longer past the place, beside a list", raku(`<?after [ a [ bcd ]? | @ab x? ]>`, NewWordList("ab").Add("ab")), "abcd", []int{1, 2, 4}},
		{"list under :i", raku(`<?after :i @u>`, list()), "PER ANNUM", []int{3, 9}},
		{"rule", raku(`<?after x <fig> >`), "x123", []int{2, 3, 4}},
		{"rule's alternation", raku(`<?after <unit> >`), "per annum", []int{3, 9}},
		{"pattern list", raku(`<?after <@p> >`, MustPatternList("p", `per`, `per ' ' annum`)), "per annum", []int{3, 9}},
		{"variable", raku(`:my $x = 'abc'; <?after $x>`), "abcd", []int{3}},
		{"backreference", raku(`<?after (\w) $0 >`), "aab", []int{2}},
		{"regex", after(Re(`\d+`)), "123", []int{1, 2, 3}},
		{"regex, among branches", after(Alt(Re(`\d+`), Lit("x"))), "12x", []int{1, 2, 3}},
		{"regex that looks", after(Re(`\d+\b`)), "123", []int{3}},
		{"regex that looks ahead", after(Re(`\d(?=k)`)), "1k2", []int{1}},
		{"regex after a line ending", after(Seq(Class(isAlpha), LineEnd, MustCompile(`grammar N { token TOP { \n } }`).lookup("TOP").body, Re(`x*`))), "a\r\nx", []int{3, 4}},
		{"lookahead", raku(`<?after per <?before ' annum' > >`), "per annum per", []int{3}},
		{"list in a lookahead", raku(`<?after per <!before @s> >`, NewWordList("s").Add(" annum")), "per annum per", []int{13}},
		{"a lookbehind in a lookbehind", raku(`<?after <?after @u> ' annum'>`, list()), "per annum", []int{9}},
		{"after a lookahead", raku(`<?after per <?before ' annum'> [ \s \w+ ]?>`), "per annum", []int{3, 5, 6, 7, 8, 9}},
	} {
		var got []int
		for i := range len(c.text) + 1 {
			if c.g.Subparse(c.text, Pos(i)).Defined() {
				got = append(got, i)
			}
			if _, err := c.g.SubparseErr(c.text, Pos(i)); (err == nil) != slices.Contains(c.want, i) {
				t.Errorf("%s: SubparseErr at %d gave %v", c.name, i, err)
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s in %q: true at %v, want %v", c.name, c.text, got, c.want)
		}
	}
}

// A list's match, found while putting branches in order, is only for the end
// it was found with: not for the lookbehind it's outside, nor after the one
// it's in.
func TestLookbehindKeepsNoListMatch(t *testing.T) {
	u := NewWordList("u").Add("per").Add("per annum")
	er := NewWordList("er").Add("er").Add("er ann")
	g := MustCompile(`grammar G { regex TOP { <a> | <b> }; regex a { per <!after [ @u | x ]> }; regex b { [ @u | y ] $ } }`, u)
	if !g.Parse("per annum").Defined() {
		t.Error("the lookbehind's shorter phrase was taken for the text's")
	}
	for _, body := range []string{
		`per <?after [ @u | x ]> ' annum'`,
		`[ x || per <!after [ @u | x ]> || @u ]`,
		// The list's branch is found, and the other tried, so that nothing
		// takes what was kept: here inside, for @u after it to find, and in
		// the next outside, for the innermost @u to.
		`[ per <?after [ per | @u z? ]> x || @u ]`,
		`[ p @er x? | 'per annum' <?after <?after p @er> ' annum'> ]`,
	} {
		if !MustCompile(`grammar G { token TOP { `+body+` } }`, u, er).Parse("per annum").Defined() {
			t.Errorf("%s doesn't match", body)
		}
	}
}
