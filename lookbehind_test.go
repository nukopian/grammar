package grammar

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/dlclark/regexp2"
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
		"up to 40 hours, Max 48, upTo 3", "backup to 4", "up   to\tx", "a\r\nb\nc"}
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
		`grammar L19 { token TOP { <!after \d [ [ \w+ ' '? ]+ ] ':' >> > . } }`,
		`grammar L20 { token TOP { <?after [ :i A ]+ % ' ' <!before x> > . } }`,
		`grammar L21 { token TOP { <?after x <e> ** 1..3 > . }; token e { :i <[Y T]> } }`,
		`grammar L22 { token TOP { <?after :i 'WHAT' <n> $> }; token n { ' next' } }`,
		`grammar L23 { token TOP { <?after \d+ %% ' '> . } }`,
		`grammar L24 { token TOP { <?after (\d)+ $<k>=[ ' ' ]> . } }`,
		`grammar L25 { token TOP { <?after :i <v> > . }; proto token v {*}; token v:sym<up> { up }; token v:sym<to> { <sym> } }`,
		`grammar L26 { token TOP { <?after \w \n> . } }`,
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
		{"regex that looks, and goes on", after(Re(`\bper(?: annum)?\b`)), "per annum pers", []int{3, 9}},
		{"regex that looks, under :i", after(IgnoreCase(Re(`\bPER(?: ANNUM)?\b`))), "per annum", []int{3, 9}},
		{"regex that looks, before more", after(Seq(Re(`\bper(?: annum)?\b`), Lit(" "))), "per annum x", []int{4, 10}},
		{"regex that looks, after more", after(Seq(Lit("£"), Re(`\d+(?:\.\d+)?(?!\d)`))), "£12.50", []int{3, 6}},
		{"regex that looks, and could start later", after(Seq(Lit("-"), Re(`aXYZ\b|XY`))), "-aXYZ", []int{5}},
		{"regex that looks, with a group", after(Re(`\b(?:(a)|b)c(?: d)?\b`)), "ac d", []int{2, 4}},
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
		`[ x || per <!after [ @u | x ]> || [ @u ] ]`,
		// The list's branch is found, and the other tried, so that nothing
		// takes what was kept: here inside, for @u after it to find, and in
		// the next outside, for the innermost @u to.
		`[ per <?after [ per | @u z? ]> x || [ @u ] ]`,
		`[ p @er x? | 'per annum' <?after <?after p @er> ' annum'> ]`,
	} {
		if !MustCompile(`grammar G { token TOP { `+body+` } }`, u, er).Parse("per annum").Defined() {
			t.Errorf("%s doesn't match", body)
		}
	}
}

// A lookbehind is true where some stretch of the text that ends there matches
// its pattern as a regex would, and nowhere else, whatever kind of rule it's
// in. The other side of the comparison has no lookbehind in it.
func TestLookbehindFindsAnyWay(t *testing.T) {
	texts := []string{"aaab", "abab", "a,a,b", "ab ab", "abc", "per annum", "b", "", "aabbcab", ",a,,b", "a b c ab"}
	for _, pattern := range []string{
		`a+ ab`, `a a+`, `a? ab`, `a* a b?`, `[ a || ab ] c`, `[ ab || a ] b`, `x* [ b || ab ]`, `[ a | ab ] [ bc | c ]`,
		`[ a+ b? ]+ ab`, `[ \w+ ' '? ]+ ab`, `(a+) ab`, `( [ a | b ]+ ) b`, `$<x>=[ a+ ] ab`, `a+ % ',' b`, `a* %% ',' b`,
		`\w ** 1..3 b`, `[ a? ] ** 0..3 b`, `\w+? b`, `[ \w+ & a+ b ] ab`, `[ a [ bcd ]? | ab ]`, `per [ ' annum' ]?`, `:i A+ AB`,
		`<[ab]>* ',' <[ab]>*`, `[ [ a | b ]+ ','? ]+ b`, `[ a* ]+ b`, `[ ',' | a* ] ** 2..* b`, `'a' ~ 'b' a*`,
	} {
		alone := MustCompile(`grammar A { regex TOP { ` + pattern + ` } }`)
		for _, kind := range []string{"token", "rule", "regex"} {
			behind := MustCompile(`grammar B { ` + kind + ` TOP { <?after [` + pattern + `]> } }`)
			if kind == "rule" {
				behind = MustCompile(`grammar B { rule TOP { :!s <?after [` + pattern + `]> } }`)
			}
			for _, text := range texts {
				for end := range len(text) + 1 {
					want := false
					for start := range end + 1 {
						want = want || alone.Parse(text[start:end]).Defined()
					}
					for _, countEmpties = range []bool{false, true} {
						if got := behind.Subparse(text, Pos(end)).Defined(); got != want {
							t.Errorf("%s { <?after %s> } at %d in %q: %v, want %v", kind, pattern, end, text, got, want)
						}
					}
				}
			}
		}
	}
}

// Where something reads what a repeat captured, as $<x> does here, one way of
// reaching a place isn't as good as another, so none is passed over.
func TestLookbehindReadsCaptures(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <?after ^ [ $<x>=\w | $<y>=\w ]+ '-' $<x> > } }`)
	for text, want := range map[string]bool{"ab-ab": true, "ab-b": true, "abc-bc": true, "abc-ac": false, "abc-d": false} {
		if got := g.Subparse(text, Pos(len(text))).Defined(); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}

// What a lookbehind passes over to fail sooner, nothing after it does:
// Exhaustive still finds every way of matching.
func TestLookbehindLeavesExhaustive(t *testing.T) {
	const rest = `[ a | aa ]+ b?`
	ways := func(body string) (n int) {
		for range MustCompile(`grammar G { regex TOP { `+body+` } }`).FindAll("xaaaab", Exhaustive()).All() {
			n++
		}
		return n
	}
	with, without := ways(`^ x <?after x> `+rest), ways(`^ x `+rest)
	if with != without || with < 5 {
		t.Errorf("%d ways after a lookbehind, %d without", with, without)
	}
}

// Giving back doesn't have a lookbehind try every way of dividing a text
// among repeats one inside another, of which there are 2ⁿ, before it fails.
func TestLookbehindFailsSoon(t *testing.T) {
	defer func(limit int) { StepLimit = limit }(StepLimit)
	StepLimit = 1_000_000
	text := strings.Repeat("a", 40) + "!"
	for _, pattern := range []string{`[ \w+ ' '? ]+ x '!'`, `[ [ a | aa ]+ ]+ x '!'`, `[ \w+ ]+ % [ ' '? ] x '!'`, `[ a+ ] ** 2..* x '!'`, `[ [ \w* ]+ ]+ x '!'`} {
		g := MustCompile(`grammar G { token TOP { <?after ` + pattern + ` > } }`)
		if _, err := g.SubparseErr(text, Pos(41)); err == nil || errors.As(err, new(*StepLimitError)) {
			t.Errorf("%s: %v", pattern, err)
		}
	}
}

// A regex terminal finds any way too: a lookbehind of regexes and literals is
// true where they'd match as one regex, asked for each stretch that ends
// there, and nowhere else.
func TestLookbehindFindsAnyWayRe(t *testing.T) {
	type piece struct {
		src string
		lit bool
	}
	r, l := func(s string) piece { return piece{s, false} }, func(s string) piece { return piece{s, true} }
	texts := []string{"per annum", "£125", "£12", "aa x aa", "xxab c", "aaab", "-ab-cd", "a\nb", "", "abcabc 12.50", "PER Annum",
		"aa " + strings.Repeat("x", 40) + " bb"}
	for _, pieces := range [][]piece{
		{r(`per|per annum`)}, {r(`\bper\b|\bper annum\b`)}, {r(`\bper(?: annum)?\b`)}, {r(`\d+?`)}, {r(`\d+(?!\d)`)},
		{r(`\b(\w)\1(?: x)?\b`)}, {r(`(?<c>a)\k<c>+`)}, {r(`(?>a+)b?`)}, {r(`(?>a+)ab`)}, {r(`a*`)}, {r(`(?=a)a+|b`)}, {r(`^a+`)}, {r(`(?m)^b$`)},
		{l("£"), r(`\d+`), l("5")}, {l("x"), r(`x*ab(?: c)?\b`)}, {l("-"), r(`\w+\b`)}, {l("-"), r(`\w+\b`), l("-")},
		{r(`a+`), r(`a+b`)}, {r(`a+\b|a`), r(`a?b\b`)}, {r(`\w+`), l(" "), r(`\w+`)}, {r(`\w+(?=b)`), l("b")}, {r(`[a-c]+\B`), r(`\w+`)},
		{l("a"), r(`(?>a*)`), l("b")}, {r(`\d+(?:\.\d)?`), r(`\d\b`)}, {r(`x*`), r(`x*`), l("a")},
		{r(`\b(\w)\1(?: x{17,33})?`)}, {r(`(\w)\1 x+\b`)}, {l("£"), r(`\d+?`), r(`x*`)},
	} {
		var nodes, inBranch []Node
		var all string
		for _, p := range pieces {
			n, src := Node(nil), `(?:`+p.src+`)`
			if p.lit {
				n = Lit(p.src)
			} else {
				n = Re(p.src)
			}
			nodes, all = append(nodes, n), all+src
			inBranch = append(inBranch, Alt(Lit("zz"), n, Seq(n, Lit("z"))))
		}
		no := Assertion("no", func(*scalar.SV) bool { return false })
		for _, ci := range []bool{false, true} {
			fold := func(n Node) Node { return n }
			opts := regexp2.RegexOptions(regexp2.None)
			if ci {
				fold, opts = IgnoreCase, regexp2.IgnoreCase
			}
			grammars := map[string]*Grammar{
				"token":    New("G").Token("TOP", After(fold(Seq(nodes...)))),
				"regex":    New("G").Regex("TOP", After(fold(Seq(nodes...)))),
				"branches": New("G").Token("TOP", After(fold(Seq(inBranch...)))),
				"called":   New("G").Token("TOP", After(Call("r"))).Regex("r", fold(Seq(nodes...))),
				"checked":  MustCompile(`grammar C { token other { <?{ no($/) }> } }`, no).Token("TOP", After(fold(Seq(nodes...)))),
			}
			for _, text := range texts {
				rs := []rune(text)
				for end := range len(rs) + 1 {
					want := false
					for start := 0; start <= end && !want; start++ {
						rx, in := regexp2.MustCompile(fmt.Sprintf(`\G(?:%s)(?<=\G[\s\S]{%d})`, all, end-start), opts), rs
						if strings.Contains(all, "(?>") {
							in = rs[:end] // it takes all it can, up to the place
						}
						m, err := rx.FindRunesMatchStartingAt(in, start)
						if err != nil {
							t.Fatal(err)
						}
						want = m != nil && m.Index == start
					}
					for name, g := range grammars {
						if got := g.Subparse(text, Pos(end)).Defined(); got != want {
							t.Errorf("%s, ci %t: %s at %d in %q: %v, want %v", name, ci, all, end, text, got, want)
						}
						if _, err := g.SubparseErr(text, Pos(end)); (err == nil) != want {
							t.Errorf("%s, ci %t: SubparseErr of %s at %d in %q: %v, want %v", name, ci, all, end, text, err, want)
						}
					}
				}
			}
		}
	}
}

// A branch goes on from any match of its regex, not only the first, which is
// what the order to try branches in is worked out from; and a regex and a
// literal beside it are each under their own :i.
func TestLookbehindReBeside(t *testing.T) {
	for i, tt := range []struct {
		inner Node
		text  string
		want  bool
	}{
		{Ratchet(Seq(Re(`a|ab`), Lit("c")), true), "abc", false}, // it keeps its first match
		{Ratchet(Seq(Re(`a|ab`), Lit("c")), true), "ac", true},
		{Seq(Alt(Seq(Re(`p|per`), Lit(" annum")), Lit("q")), Lit(" x")), "per annum x", true},
		{Seq(Alt(Lit("per a"), Seq(Re(`per|per annum`), Lit("s"))), Digit), "per annums1", true},
		{Alt(Seq(Lit("p"), Re(`e|er`), Digit), Lit("pe")), "per1", true},
		{Seq(Re(`a`), IgnoreCase(Lit("1"))), "a1", true},
		{Seq(Re(`a`), IgnoreCase(Lit("1"))), "A1", false},
		{Seq(IgnoreCase(Re(`a`)), Lit("b")), "Ab", true},
		{Seq(IgnoreCase(Re(`a`)), Lit("b")), "AB", false},
		{Seq(IgnoreCase(Lit("a")), Re(`b`)), "Ab", true},
		{Seq(IgnoreCase(Lit("a")), Re(`b`)), "AB", false},
		{Seq(Lit("a"), IgnoreCase(Re(`b`))), "aB", true},
		{Seq(Lit("a"), IgnoreCase(Re(`b`))), "AB", false},
		{Seq(Re(`\d`), Lit(".")), "1.", true},
		{Seq(Re(`\d`), Lit(".")), "1x", false},
	} {
		g := New("G").Token("TOP", After(tt.inner))
		if got := g.Subparse(tt.text, Pos(len([]rune(tt.text)))).Defined(); got != tt.want {
			t.Errorf("%d: in %q: %v, want %v", i, tt.text, got, tt.want)
		}
	}
}

// A regex in a token that a lookbehind calls keeps its first match, as it does
// anywhere: the first that ends by the place.
func TestLookbehindCallsRe(t *testing.T) {
	g := New("G").Token("TOP", After(Call("e"))).Token("e", Re(`per|per annum`))
	h := New("H").Token("TOP", After(Call("e"))).Token("e", Re(`\bper(?: annum)?\b`))
	for end := range 10 {
		if got, want := g.Subparse("per annum", Pos(end)).Defined(), end == 3; got != want {
			t.Errorf("per|per annum at %d: %v", end, got)
		}
		if got, want := h.Subparse("per annum", Pos(end)).Defined(), end == 3 || end == 9; got != want {
			t.Errorf("with assertions at %d: %v", end, got)
		}
	}
}

// A list in a lookbehind finds any of its phrases that end there, not only the
// longest, checked against a list of each phrase alone, with no lookbehind.
func TestLookbehindFindsAnyWayList(t *testing.T) {
	phrases := []string{"per", "per annum", "per annum pro rata", "IT", "it s", "a", "a a", "week"}
	texts := []string{"per annum annum", "per annum pro rata annum", "PER  ANNUM  annum", "perannum annum", "a a a a", "it s annum IT annum",
		"weeks annum", "xper annum", "per annum prorata x", "£a a annum", ""}
	found := 0
	for name, opts := range map[string][]ListOption{
		"plain": nil, "fold": {FoldCase()}, "loose": {FoldCase(), LooseSpacing()}, "joined": {FoldCase(), JoinedSpacing()},
		"loose, joined": {LooseSpacing(), JoinedSpacing()}, "whole": {WholeWords()}, "acronyms": {FoldCase(), ExactAcronyms()}, "plurals": {Plurals()},
	} {
		all := NewWordList("all", opts...)
		var alone []*WordList
		for _, p := range phrases {
			all.Add(p)
		}
		if name == "plurals" {
			opts = nil // each is among the phrases below, as one of its own
		}
		for p := range all.valuesIn(false) {
			alone = append(alone, NewWordList("one", opts...).Add(p))
		}
		for i, beside := range []func(Node) Node{
			func(l Node) Node { return l },
			func(l Node) Node { return Seq(l, Lit(" annum")) },
			func(l Node) Node { return Seq(l, Lit(" "), l) },
			func(l Node) Node { return Seq(Lit("£"), l, Lit(" a")) },
			func(l Node) Node { return Seq(l, Re(` a`)) },
			func(l Node) Node { return IgnoreCase(Seq(l, Lit(" annum"))) },
		} {
			var oracles []*Grammar
			for _, one := range alone {
				if i != 2 {
					oracles = append(oracles, New("G").Regex("TOP", beside(Words(one))))
					continue
				}
				for _, two := range alone {
					oracles = append(oracles, New("G").Regex("TOP", Seq(Words(one), Lit(" "), Words(two))))
				}
			}
			l := Words(all)
			grammars := map[string]*Grammar{
				"token":    New("G").Token("TOP", After(beside(l))),
				"regex":    New("G").Regex("TOP", After(beside(l))),
				"branches": New("G").Token("TOP", After(beside(Alt(Lit("zz"), Seq(l, Lit("z")), l)))),
				"called":   New("G").Token("TOP", After(beside(Call("r")))).Regex("r", l),
			}
			for _, text := range texts {
				rs := []rune(text)
				ends := map[int]bool{}
				for _, o := range oracles {
					for _, m := range o.FindAllNative(text, Exhaustive()) {
						ends[m.To()] = true
					}
				}
				for end := range len(rs) + 1 {
					want := ends[end]
					if want {
						found++
					}
					for kind, g := range grammars {
						if got := g.Subparse(text, Pos(end)).Defined(); got != want {
							t.Errorf("%s, %s, %d at %d in %q: %v, want %v", name, kind, i, end, text, got, want)
						}
					}
				}
			}
		}
	}
	if found < 100 {
		t.Errorf("only %d places are after a phrase", found)
	}
}

// Nor does a pattern list there keep to its longest match.
func TestLookbehindFindsAnyWayPatterns(t *testing.T) {
	l := Use(MustPatternList("p", `per`, `per ' annum'`, `p \w+`, `a+`, `a+ b*`, `b | bc`))
	const same = `(?:per|per annum|p\w+|a+b*|bc?)`
	for _, tt := range []struct{ src, rx string }{
		{`<@p>`, same}, {`<@p> ' annum'`, same + ` annum`}, {`<@p> a`, same + `a`}, {`<@p> <@p>`, same + same},
		{`'£' <@p> r`, `£` + same + `r`}, {`<@p>+ c`, same + `+c`}, {`[ zz | <@p> z | <@p> ] b`, same + `b`},
	} {
		for _, kind := range []string{"token", "regex"} {
			for _, src := range []string{`grammar G { ` + kind + ` TOP { <?after ` + tt.src + `> } }`,
				`grammar G { token TOP { <?after <r>> }; regex r { ` + tt.src + ` } }`} {
				g := MustCompile(src, l)
				for _, text := range []string{"per annum annum", "aaab", "abcbc", "£perr", "pera", "xaabbcaab", ""} {
					rs := []rune(text)
					for end := range len(rs) + 1 {
						m, err := regexp2.MustCompile(`(?:`+tt.rx+`)\z`, regexp2.None).FindRunesMatch(rs[:end])
						if err != nil {
							t.Fatal(err)
						}
						if got, want := g.Subparse(text, Pos(end)).Defined(), m != nil; got != want {
							t.Errorf("%s at %d in %q: %v, want %v", src, end, text, got, want)
						}
					}
				}
			}
		}
	}
}

// A shorter phrase is found beside one that's only a character longer, and in a
// branch that the longer one would leave out.
func TestLookbehindFindsShorterPhrase(t *testing.T) {
	uses := []Use{NewWordList("w").Add("a").Add("ab"), MustPatternList("p", `ab`, `a`)}
	for src, want := range map[string]bool{
		`@w bcd`: true, `[ @w bc | q ] d`: true, `[ q | <@p> bc ] d`: true, `[ q | <w> bc ] d`: true, `[ <@p> bc | ab ] d`: true,
		`[ @w bc | a ] d`: true, `[ a | <w> bc ] d`: true, `[ <@p> bc | a ] d`: true, `[ @w c | q ] d`: true, `[ @w cc | q ] d`: false, `@w: bcd`: false, `:r @w bcd`: false,
	} {
		g := MustCompile(`grammar G { token TOP { <?after `+src+`> }; regex w { @w } }`, uses...)
		if got := g.Subparse("abcd", Pos(4)).Defined(); got != want {
			t.Errorf("%s after abcd: %v, want %v", src, got, want)
		}
	}
}

// A phrase that's only spacing can match no text, and there's none shorter.
func TestLookbehindEmptyPhrase(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <?after x @w b> } }`, NewWordList("w", JoinedSpacing()).Add("-").Add("a"))
	for text, want := range map[string]bool{"xb": true, "x-b": true, "xab": true, "xcb": false, "x-": false} {
		if got := g.Subparse(text, Pos(len(text))).Defined(); got != want {
			t.Errorf("after %q: %v, want %v", text, got, want)
		}
	}
}

// A token that a lookbehind calls keeps the first match of what it calls, which
// has to be the one it keeps anywhere else.
func TestLookbehindCallsInOrder(t *testing.T) {
	uses := []Use{NewWordList("w").Add("a").Add("ab"), MustPatternList("p", `a`, `ab`)}
	for _, r := range []string{`a | @w`, `a | <@p>`, `@w`, `<@p>`, `<@p> | a`} {
		for _, rest := range []string{"c", "bc"} {
			rules := `; token t { <r> }; regex r { ` + r + ` } }`
			want := MustCompile(`grammar G { token TOP { <t> `+rest+` }`+rules, uses...).Parse("abc").Defined()
			if got := MustCompile(`grammar G { token TOP { <?after <t> `+rest+`> }`+rules, uses...).Subparse("abc", Pos(3)).Defined(); got != want {
				t.Errorf("%s, then %s: %v, want %v", r, rest, got, want)
			}
		}
	}
	g := New("G").Token("TOP", After(Seq(Call("t"), Lit("c")))).Token("t", Call("r")).Regex("r", Alt(Lit("a"), Re(`ab`)))
	if !g.Subparse("abc", Pos(3)).Defined() {
		t.Error("a branch that's a regex: not after abc")
	}
}

// What keeps its first match, a token, a : or :r, keeps the one it does
// anywhere, though a regex, a list or a Re is in it: the first of these was
// "abcd" in a lookbehind, by way of the list's shorter phrase, and "abc" out of
// one.
func TestLookbehindKeepsAsElsewhere(t *testing.T) {
	uses := []Use{NewWordList("w").Add("a").Add("ab"), MustPatternList("p", `a`, `ab`)}
	const rules = `; token t { <r> }; regex r { [ @w bcd || abc ] }; regex s { [ <@p> bcd || abc ] }; token u { <s> }; ` +
		`proto regex v {*}; regex v:sym<a> { @w bcd }; regex v:sym<b> { abc } }`
	for _, src := range []string{`<t> d`, `<u> d`, `[ @w bcd || abc ]: d`, `[ <r> ]: d`, `:r <r> d`, `:r [ <@p> bcd || abc ] d`, `<v> d`} {
		if !MustCompile(`grammar G { token TOP { `+src+` }`+rules, uses...).Parse("abcd").Defined() {
			t.Errorf("%s doesn't match abcd", src)
		}
		if !MustCompile(`grammar G { token TOP { <?after `+src+`> }`+rules, uses...).Subparse("abcd", Pos(4)).Defined() {
			t.Errorf("<?after %s> isn't true after abcd", src)
		}
	}
	// A proto keeps to its variant, and that can still match any way, the one it
	// would try first in a lookbehind among them.
	g := MustCompile(`grammar G { token TOP { <?after ^ <w>> }; proto regex w {*}; regex w:sym<a> { [ @w bcd || abc ] } }`, uses...)
	if !g.Subparse("abcd", Pos(4)).Defined() {
		t.Error("<?after ^ <w>> isn't true after abcd")
	}
	// And no more than it does anywhere.
	for _, src := range []string{`[ @w bc ]: d`, `[ <@p> bc ]: d`, `:r @w bcd`} {
		if MustCompile(`grammar G { token TOP { <?after `+src+`> }`+rules, uses...).Subparse("abcd", Pos(4)).Defined() {
			t.Errorf("<?after %s> is true after abcd", src)
		}
	}
	// A regex terminal's first match that ends by the place is the first it
	// prefers, not the longest.
	g = New("G").Token("TOP", After(Seq(Lit("x"), Call("e"), Lit("b")))).Token("e", Re(`\b(?:abcd|a|ab)|(?=a)(?:abcd|a|ab)`))
	if !g.Subparse("xabcd", Pos(3)).Defined() {
		t.Error("a token's Re kept its longest match, not its first")
	}
}

// A lookahead in a lookbehind is as it is anywhere else: in a token, each piece of
// it keeps its first match. Finding any way made <!before \w+ k> false before
// "40k", where a token's \w+ takes the "k" and it's true.
func TestLookbehindLookaheadAsElsewhere(t *testing.T) {
	uses := []Use{NewWordList("unit").Add("per").Add("per annum"), MustPatternList("p", `per`, `'per annum'`)}
	for _, tt := range []struct {
		look, text   string
		token, regex bool
	}{
		{`<!before \w+ k >`, "£40k", true, false},
		{`<?before \w+ k >`, "£40k", false, true},
		{`<!before [ \w+ k ] >`, "£40k", true, false},
		{`<?before <?before \w+ k > >`, "£40k", false, true},
		{`<!before <!before \w+ k > >`, "£40k", false, true},
		{`( <!before \w+ k > )`, "£40k", true, false},
		{`<!before \w+: k >`, "£40k", true, true},
		{`<!before :r \w+ k >`, "£40k", true, true},
		{`:r <!before \w+ k >`, "£40k", true, true},
		{`[ :i <!before \w+ K > ]`, "£40k", true, false},
		{`:!r <!before \w+ k >`, "£40k", false, false},
		{`<!before :!r \w+ k >`, "£40k", false, false},
		{`:r [ :!r <!before \w+ k > ]`, "£40k", false, false},
		{`<!before <any> >`, "£40k", false, false},
		{`<!before <kept> >`, "£40k", true, true},
		{`<seen>`, "£40k", false, false}, // the lookahead is in a regex
		{`<unseen>`, "£40k", true, true}, // and in a token
		{`<!before <?after '£' \d+ 0 k> >`, "£40k", true, true},
		{`<!before \w \w <?after '£' \d+ 0> >`, "£40k", false, false}, // a lookbehind in it finds any way again
		{`<!before @unit ' annum' >`, "£per annum", true, true},       // a list keeps its longest
		{`<!before <@p> ' annum' >`, "£per annum", true, true},
		{`<!before :!r @unit ' annum' >`, "£per annum", true, true}, // which :!r doesn't change
		{`<!before :!r [ per | 'per annum' ] ' annum' >`, "£per annum", false, false},
	} {
		const rules = `; regex any { \w+ k }; token kept { \w+ k }; regex seen { <!before \w+ k > }; token unseen { <!before \w+ k > } }`
		for _, kind := range []string{"token", "regex"} {
			want := tt.token
			if kind == "regex" {
				want = tt.regex
			}
			ahead := MustCompile(`grammar G { `+kind+` TOP { '£' `+tt.look+` }`+rules, uses...)
			if got := ahead.Subparse(tt.text).Defined(); got != want {
				t.Errorf("%s: '£' %s: %v in %q, want %v", kind, tt.look, got, tt.text, want)
			}
			for _, neg := range []bool{false, true} {
				src := map[bool]string{false: `<?after`, true: `<!after`}[neg] + ` '£' ` + tt.look + ` >`
				g := MustCompile(`grammar G { `+kind+` TOP { `+src+` }`+rules, uses...)
				if got := g.Subparse(tt.text, Pos(1)).Defined(); got != (want != neg) {
					t.Errorf("%s: %s: %v in %q, want %v", kind, src, got, tt.text, want != neg)
				}
			}
		}
	}
}

// Nothing outside a lookbehind can read what's captured in it, so a code
// assertion or a backreference elsewhere in the rule doesn't have it try the
// 2ⁿ ways that TestLookbehindFailsSoon has it pass over.
func TestLookbehindFailsSoonBesideReaders(t *testing.T) {
	defer func(limit int) { StepLimit = limit }(StepLimit)
	StepLimit = 1_000_000
	yes := Assertion("yes", func(*scalar.SV) bool { return true })
	text := strings.Repeat("a", 40) + "!"
	for _, body := range []string{
		`<?{ yes($/) }> <!after [ \w+ ' '? ]+ x '!'>`,
		`<?before <?{ yes($/) }> > <!after [ \w+ ' '? ]+ x '!'>`,
		`$<x>=[ <?> ] <!after [ $<x>=[\w+] ' '? ]+ x '!'> $<x>`,
		`<?{ yes($/) }> <!after <words> x '!'>`,
	} {
		g := MustCompile(`grammar G { token TOP { `+body+` }; regex words { [ \w+ ' '? ]+ } }`, yes)
		if _, err := g.SubparseErr(text, Pos(41)); err != nil {
			t.Errorf("%s: %v", body, err)
		}
	}
	// One in the lookbehind still can: the first way to reach the "-" has no y.
	hasY := Assertion("hasY", func(m *scalar.SV) bool { return m.At("y").Defined() || m.At("r.y.0").Defined() })
	for _, src := range []string{`[ $<x>=\w | $<y>=\w ]+`, `<r>`} {
		g := MustCompile(`grammar G { token TOP { <?after ^ `+src+` '-' <?{ hasY($/) }> > }; regex r { [ $<x>=\w | $<y>=\w ]+ } }`, hasY)
		if !g.Subparse("ab-", Pos(3)).Defined() {
			t.Errorf("the assertion after %s wasn't given another way", src)
		}
	}
}

// Regexes that can't be read backwards, or be given less text, but were.
func TestLookbehindReReadForwards(t *testing.T) {
	isA := func(r rune) bool { return r == 'a' }
	for i, tt := range []struct {
		inner Node
		text  string
		want  bool
	}{
		{Re(`(?<c>a|b)x\<c>`), "axa", true},
		{Re(`(?<c>a|b)x\<c>`), "axb", false},
		{Re(`(?<c>a|b)x\'c'`), "axa", true},
		{Re(`(?<o>\()+a(?<-o>\))+`), "((a))", true}, // balancing
		{Re(`(?<o>\()a(?<-o>\))(?<-o>\))`), "(a))", false},
		{Re(`(?'o'\()a(?'c-o'\))`), "(a)", true},
		{Seq(Re(`(?>a+)`), Class(isA), Lit("b")), "aaab", false}, // it gives nothing back
		{Seq(Re(`(?>a+)`), Lit("b")), "aaab", true},
		{Seq(Re(`(?>a+)|b`), Class(isA)), "ba", true},
	} {
		g := New("G").Token("TOP", After(tt.inner))
		if got := g.Subparse(tt.text, Pos(len(tt.text))).Defined(); got != tt.want {
			t.Errorf("%d: after %q: %t, want %t", i, tt.text, got, tt.want)
		}
	}
	if !New("G").Token("TOP", After(Re(`(?(ab)a|x)`))).Subparse("ab", Pos(1)).Defined() {
		t.Error("what a (?(ab)…) looks for was cut short")
	}
}

// A lookbehind whose regex can't start anywhere isn't read back for, as one
// that repeats a repeat takes for ever to fail.
func TestLookbehindReNeedsItsStart(t *testing.T) {
	g := New("G").Token("TOP", NotAfter(Seq(Lit("£"), Re(`(?:\w+ ?)+`), Lit("!"))))
	if !g.Subparse(strings.Repeat("a", 40)+"!", Pos(41)).Defined() {
		t.Error("something starts with a £")
	}
}

// A branch that starts with a lookahead is tried where the lookbehind's place
// comes before what the lookahead sees, so that the order, worked out from the
// text up to there, has nothing for it.
func TestLookbehindTriesEveryBranch(t *testing.T) {
	for _, tt := range []struct {
		look, rules, text string
		at                int
	}{
		{`a [ <?before b> | c ]`, ``, "ab", 1},
		{`a [ c | <?before b> ]`, ``, "ab", 1},
		{`[ a | y? <?before b> ]`, ``, "xb", 1},
		{`\d <u>`, `token u { '%' | <?before <[a..z]>> }`, "5k", 1},
		{`\d <u>`, `regex u { '%' | <?before <[a..z]>> }`, "5k", 1},
		{`\d <e>`, `proto token e {*}; token e:sym<k> { <?before 'k'> }; token e:sym<m> { m }`, "5k", 1},
		{`\d <e>`, `proto regex e {*}; regex e:sym<k> { <?before 'k'> }; regex e:sym<m> { m }`, "5k", 1},
		{`:r a [ <?before b> | c ]`, ``, "ab", 1},
	} {
		src := `grammar G { token TOP { <?after ` + tt.look + `> }; ` + tt.rules + ` }`
		g := MustCompile(src)
		if !g.Subparse(tt.text, Pos(tt.at)).Defined() {
			t.Errorf("%s at %d in %q: no match", src, tt.at, tt.text)
		}
		if _, err := g.SubparseErr(tt.text, Pos(tt.at)); err != nil {
			t.Errorf("%s at %d in %q: %v", src, tt.at, tt.text, err)
		}
	}
}

// A token called from a lookbehind keeps the branch it does elsewhere: its branches
// are tried in the order of the whole text, whatever of it is past the place.
func TestLookbehindTokenKeepsItsBranch(t *testing.T) {
	unit := NewWordList("unit").Add("hours").Add("hours a week")
	for _, tt := range []struct {
		body, rules, text, want string
	}{
		{`a <?before bc> | ab`, ``, "abc", "a"},
		{`ab | a <?before bc>`, ``, "abc", "a"},
		{`ab <?before c> | a`, ``, "abc", "ab"},
		{`\d+ <?before '%'> | \d`, ``, "25%", "25"},
		{`\d+ <?before ' hours'> | \d`, ``, "40 hours", "40"},
		{`\d+ ' ' <?before @unit> | \d+`, ``, "40 hours a week", "40 "},
		{`4 <?before 0 ' ' @unit> | 40`, ``, "40 hours a week", "4"},
		{`40 | 4 <?before <rest>>`, `token rest { 0 ' ' <word> }; token word { h | ho }`, "40 hours", "4"},
		{`40 | 4 <?rest>`, `token rest { 0 ' ' h }`, "40 hours", "4"},
		{`40 | 4 <?before <e>>`, `proto token e {*}; token e:sym<h> { 0 ' h' }; token e:sym<m> { 0 ' m' }`, "40 hours", "4"},
		{`40 | 4 <?before 0 <?before ' hours'> >`, ``, "40 hours", "4"},
		{`40 | <four>`, `token four { 4 <?before '0 h' > }`, "40 hours", "4"},
		{`40 | 4 <?before \N+ \n>`, ``, "40\r\nx", "4"},
		{`40 | 4 <?before 0 \n x>`, ``, "40\r\nx", "4"},
		{`:i ab | a <?before BC>`, ``, "abc", "a"},
		// What follows a prefix that ends twice goes on from inside the lookahead.
		{`<?before <?before \w > > \w \w | c`, ``, "cbb", "cb"},
		{`[ <?before <?before \w > > | b ] \w \w | c`, ``, "cbb", "cb"},
		{`\d | [ <?before \d > | '$' ] <.ws> \d \d`, ``, "456", "45"},
		{`\d | [ '$' | <?before \d > ] {} \d \d`, ``, "456", "45"},
		{`[ <?before \w > | b ] {} \w \w | c`, ``, "cbb", "cb"},
		{`\d | <r> \d`, `token r { <?before <?before \d > > \d }`, "456", "45"},
		// What a .*? or a +? counts to is further than it takes.
		{`'£' .*? k | '£' \d+ <?before k ' to' >`, ``, "£40k to £50k", "£40k"},
		{`'"' .*? '"' | '"' \w+ <?before .*? '"' >`, ``, `"ab" "c"`, `"ab"`},
		{`'(' .*? ')' | '(' <?before .*? ')' >`, ``, "(a) (b)", "(a)"},
		{`a+? | <?before \w \w \w >`, ``, "aaaa", "a"},
		{`[ x {} | a ] <?before b> b [ c d ]? | xbc`, ``, "xbcd", "xbcd"},
		{`ab | a [ b c ]?`, ``, "abc", "abc"},
		{`ab | a <?before <@tail> >`, ``, "abc", "ab"}, // a pattern list has no prefix
	} {
		rules := `; token t { ` + tt.body + ` }; ` + tt.rules + ` }`
		uses := []Use{unit, MustPatternList("tail", `bc`)}
		whole := MustCompile(`grammar G { token TOP { <t> }`+rules, uses...)
		behind := MustCompile(`grammar G { token TOP { <?after ^ <t>> }`+rules, uses...)
		if got := whole.Subparse(tt.text).At("t.~").Str(); got != tt.want {
			t.Errorf("%s in %q: t keeps %q, want %q", tt.body, tt.text, got, tt.want)
		}
		for _, tables := range []bool{true, false} {
			prefixTables = tables
			at := len([]rune(tt.want))
			for range 2 { // again, from the tables
				if !behind.Subparse(tt.text, Pos(at)).Defined() {
					t.Errorf("%s in %q, tables %t: not after %q", tt.body, tt.text, tables, tt.want)
				}
				if tt.want == "a" || tt.want == "4" {
					if behind.Subparse(tt.text, Pos(at+1)).Defined() {
						t.Errorf("%s in %q, tables %t: after one more than %q", tt.body, tt.text, tables, tt.want)
					}
				}
			}
		}
		prefixTables = true
	}
}

// What stops at the place is what a branch takes, not its place in the order. One
// that would run past it takes what there's room for, or the next is tried.
func TestLookbehindTokenOrderStops(t *testing.T) {
	unit := NewWordList("unit").Add("hours").Add("hours a week")
	for _, tt := range []struct {
		body, text string
		want       []int
	}{
		{`ab | a [ b c ]?`, "abc", []int{1, 3}}, // the second is first, and takes "a" where "abc" won't fit
		{`ab | a [ b c ]? | x <?before y>`, "abc", []int{1, 3}},
		{`ab | abc`, "abc", []int{2, 3}},
		{`<?before @unit> x | @unit`, "hours a week", []int{5, 12}},
		{`@unit | <?before @unit> x`, "hours a week", []int{5, 12}},
		{`@unit <?before ' a'> | <?before @unit> x`, "hours a week", []int{5}},
		{`@unit ' a' | hour`, "hours a week", []int{4}},
		{`@unit ' a' | x`, "hours a week", []int{7}}, // with the list's shorter phrase
		// t takes "40 to", but the first has only "40" to take before the place, and
		// matches there. The reference has this one.
		{`\d+ [ ' to ' \d+ ]? <?before ' to 5'> | \d+ ' to'`, "40 to 50", []int{2}},
		// And with nothing that looks past the place: t takes "40", but the "4" is
		// enough for the second.
		{`\d+ | [ \d+ ' to ' \d+ ]? \d`, "40 to 50", []int{1}},
	} {
		g := MustCompile(`grammar G { token TOP { <?after ^ <t>> }; token t { `+tt.body+` } }`, unit)
		for _, tables := range []bool{true, false} {
			prefixTables = tables
			var got []int
			for at := range len(tt.text) + 1 {
				if g.Subparse(tt.text, Pos(at)).Defined() {
					got = append(got, at)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("%s in %q, tables %t: after %v, want %v", tt.body, tt.text, tables, got, tt.want)
			}
		}
		prefixTables = true
	}
}

// The branch a token keeps in a lookbehind, against a plain account of the rule:
// the longest prefix in the whole text, then the longest literal, then the first
// written, and of those, the first that matches when it stops at the place.
func TestLookbehindTokenOrderAtRandom(t *testing.T) {
	rnd := rand.New(rand.NewPCG(66, 16))
	type branch struct {
		lit    string // text it takes
		class  int    // then so many of any letter
		more   int    // then so many more, if there are
		look   string // then a lookahead for this, unless it's empty
		wild   int    // and for so many of any letter
		listed bool   // the lookahead's text is a word list's
	}
	word := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = "ab"[rnd.IntN(2)]
		}
		return string(b)
	}
	list := NewWordList("w").Add("a").Add("ab").Add("bba")
	differ := 0
	for n := range 4000 {
		branches := make([]branch, 2+rnd.IntN(3))
		var src []string
		for i := range branches {
			b := branch{lit: word(1 + rnd.IntN(2)), class: rnd.IntN(2)}
			s := "'" + b.lit + "'" + strings.Repeat(` \w`, b.class)
			if b.more = rnd.IntN(3); b.more > 0 {
				s += " [" + strings.Repeat(` \w`, b.more) + " ]?"
			}
			if rnd.IntN(3) > 0 {
				b.look, b.wild = word(rnd.IntN(3)), rnd.IntN(2)
				b.listed = rnd.IntN(4) == 0
				if b.look == "" && b.wild == 0 && !b.listed {
					b.wild = 1
				}
				s += " <?before"
				if b.listed {
					b.look = ""
					s += " @w"
				} else if b.look != "" {
					s += " '" + b.look + "'"
				}
				s += strings.Repeat(` \w`, b.wild) + " >"
			}
			branches[i], src = b, append(src, s)
		}
		text := word(3 + rnd.IntN(4))
		body := strings.Join(src, " | ")
		g := MustCompile(`grammar G { token TOP { <?after ^ <t>> }; token t { `+body+` } }`, list)
		// looks is how far b's lookahead sees from at, or -1 if it's false.
		looks := func(b branch, at int) int {
			look, rest := b.look, text[at:]
			if b.listed {
				for _, p := range []string{"a", "ab", "bba"} {
					if strings.HasPrefix(rest, p) {
						look = p
					}
				}
				if look == "" {
					return -1
				}
			}
			if len(rest) < len(look)+b.wild || !strings.HasPrefix(rest, look) {
				return -1
			}
			return at + len(look) + b.wild
		}
		// keeps is where t ends with the text it takes stopping at stop, or -1.
		keeps := func(stop int) int {
			best, end, lits := -1, -1, -1
			for _, b := range branches {
				short := len(b.lit) + b.class
				if short > len(text) || !strings.HasPrefix(text, b.lit) {
					continue
				}
				// The prefix is the longest either way, and the match, in a
				// token, is with more if there's room before the place.
				long, reach := short, looks(b, short)
				if short+b.more <= len(text) {
					reach = max(reach, looks(b, short+b.more))
				}
				if short+b.more <= stop {
					long = short + b.more
				}
				if long > stop || looks(b, long) < 0 {
					continue
				}
				if reach > best || reach == best && len(b.lit) > lits {
					best, end, lits = reach, long, len(b.lit)
				}
			}
			return end
		}
		for at := range len(text) + 1 {
			want := keeps(at) == at
			prefixTables = n%2 == 0
			if got := g.Subparse(text, Pos(at)).Defined(); got != want {
				t.Fatalf("%s at %d in %q: %t, want %t", body, at, text, got, want)
			}
			if want {
				differ++
			}
		}
	}
	prefixTables = true
	if differ < 1000 {
		t.Errorf("only %d matched", differ)
	}
}

// A prefix that has ended can go on from where it first did, and that can be inside
// a lookahead, or past one, or in a rule: what's read from there is what the
// lookahead saw. A lookbehind that calls the token is true where the token ends.
func TestLookbehindTokenOrderPastItsEnd(t *testing.T) {
	rnd := rand.New(rand.NewPCG(66, 17))
	pick := func(s ...string) string { return s[rnd.IntN(len(s))] }
	matched := 0
	for range 3000 {
		look := "<?before " + pick(`a`, `b`, `\w`, `<[ab]>`, `<?before a>`, `<?before \w >`, `a {}`, `<l>`) + " >"
		group := pick(look, "<r>", "[ "+look+" | "+pick("a", "b", "c", "'$'")+" ]", "[ "+pick("a", "b", "c", "'$'")+" | "+look+" ]")
		long := group + pick("", " {}", " <.ws>") + strings.Repeat(pick(` \w`, ` <[ab]>`, ` .`), 1+rnd.IntN(2))
		short := pick(`a`, `b`, `\w`, `ab`, `\w \w`)
		body := short + " | " + long
		if rnd.IntN(2) == 0 {
			body = long + " | " + short
		}
		rules := `; token t { ` + body + ` }; token r { ` + look + ` }; token l { a | \w {} } }`
		whole := MustCompile(`grammar G { token TOP { <t> }` + rules)
		behind := MustCompile(`grammar G { token TOP { <?after ^ <t>> }` + rules)
		for range 4 {
			text := ""
			for range 2 + rnd.IntN(4) {
				text += pick("a", "b", "c")
			}
			m := whole.SubparseNative(text)
			if !m.Defined() {
				continue
			}
			matched++
			if !behind.SubparseNative(text, Pos(m.To())).Defined() {
				t.Fatalf("%s in %q: t ends at %d, and nothing's after it there", rules, text, m.To())
			}
		}
	}
	if matched < 5000 {
		t.Errorf("only %d matched", matched)
	}
}

// A pattern that matches only with a word list at less than its longest is
// found, though it has no match to find a longer one than.
func TestLookbehindPatternOfShorterPhrase(t *testing.T) {
	uses := []Use{NewWordList("unit").Add("per").Add("per annum"), MustPatternList("p", `<r>`)}
	const rules = `; regex r { @unit ' annum' } }`
	for look, want := range map[string]bool{`<@p>`: true, `<r>`: true, `:r <@p>`: false, `<@p>:`: false} {
		g := MustCompile(`grammar G { token TOP { <?after `+look+`> }`+rules, uses...)
		if got := g.Subparse("per annum", Pos(9)).Defined(); got != want {
			t.Errorf("%s after per annum: %v, want %v", look, got, want)
		}
		if _, err := g.SubparseErr("per annum", Pos(9)); (err == nil) != want {
			t.Errorf("%s after per annum: %v, want a match: %v", look, err, want)
		}
	}
}

// What stops at the place, and :i, reach every piece of a lookbehind.
func TestLookbehindReachesEveryPiece(t *testing.T) {
	list := Use(MustPatternList("p", `zz`, `(a) $0 b?`))
	src := func(look, rules string) *Grammar {
		return MustCompile(`grammar G { token TOP { <?after `+look+`> }; `+rules+` }`, list)
	}
	top := func(n Node) *Grammar { return New("G").Token("TOP", n) }
	same := Re(`a\b`)
	for name, tt := range map[string]struct {
		g    *Grammar
		text string
		at   int
		want bool
	}{
		"a variable that runs past":       {src(`<t>`, `token t { :my $v = 'ab'; [ $v || a ] }`), "ab", 1, true},
		"a backreference that runs past":  {src(`<t>`, `token t { $<x>=[ab] [ $<x> || a ] }`), "abab", 3, true},
		"a pattern's own captures":        {src(`<@p> b`, ``), "aab", 3, true},
		":i outside":                      {top(IgnoreCase(After(Seq(Plus(Lit("a")), Lit("b"))))), "AAB", 3, true},
		"a regex with :i and without":     {top(First(After(same), IgnoreCase(After(same)))), "A", 1, true},
		"a regex without :i and with":     {top(First(IgnoreCase(After(Seq(same, Lit("x")))), After(same))), "A", 1, false},
		"a letter's cases beside a regex": {top(IgnoreCase(After(Seq(Lit("s"), Re(`\d`))))), "ſ1", 2, true},
		"a letter as it is, with :i":      {top(IgnoreCase(After(Seq(Lit("s"), Re(`\d`))))), "S1", 2, true},
		"two regexes, the second with :i": {top(After(Seq(Re(`a`), IgnoreCase(Re(`b`))))), "aB", 2, true},
		"two regexes, the first without":  {top(After(Seq(Re(`a`), IgnoreCase(Re(`b`))))), "AB", 2, false},
		"two regexes, the first with :i":  {top(After(Seq(IgnoreCase(Re(`a`)), Re(`b`)))), "Ab", 2, true},
		"two regexes, the second without": {top(After(Seq(IgnoreCase(Re(`a`)), Re(`b`)))), "AB", 2, false},
	} {
		if got := tt.g.Subparse(tt.text, Pos(tt.at)).Defined(); got != tt.want {
			t.Errorf("%s: %v at %d in %q, want %v", name, got, tt.at, tt.text, tt.want)
		}
	}
}
