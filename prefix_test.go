package grammar

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// prefixThrough are pieces of a branch that match "ab", or start to, in
// 2026-0020's record's table of what ends a declarative prefix in Raku, and
// more: some a prefix goes on through, and some that end it.
var prefixThrough = []string{
	`a b`, `\w b`, `<[a]> b`, `. b`, `<-[b]> b`, `<[a..c]> b`, `<[a..c x]> b`, `[ :i A B ]`,
	`a b?`, `a b+`, `a b*`, `a b+?`, `ab??`, `\w ** 2`, `a b ** 1..2`, `a ** 1 b`, `a ** 1..1 b`, `a+ % x b`,
	`a+ %% x b`, `a ** 1..2 % x b`, `[ a | x ] b`, `[ x || a ] b`, `[ a || x ] b`, `( a ) b`, `a $<k>=[ b ]`, `a: b`,
	`a <b>`, `a <.b>`, `a <k=b>`, `a <k=.b>`, `a <rb>`, `a <p>`, `a <par('b')>`, `<nest>`, `<rec>`, `a <own>`,
	`a <?before b> b`, `a <!before x> b`, `a <?after a> b`, `<?before a> ab`, `<?b> || ab`, `a <?b> b`, `a <!x> b`,
	`<?alpha> ab`, `<alpha> b`, `<.alpha> b`, `<k=alpha> b`, `<k=.alpha> b`, `<upper>? ab`, `<lower> b`,
	`a {} b`, `[ [ x {} | a ] {} b ]`, `[ a <.ws> ] ** 1..2 b`, `[ ^ | x ] ab`, `<< a b`, `a <?> b`, `a b [ $ | <?> ]`, `a <.ws> b`,
	`a [ b & \w ]`, `a [ b && \w ]`, `$<q>=[ x? ] $<q> ab`, `$*E ab`, `"$*E" ab`, `:my $n = 1; ab`, `'a' ~ 'b' x?`,
	`<:Ll> b`, `<-:Lu> b`, `<[a..c]-[b]> b`, `<[a]+[x]> b`, `<[a]+:Lu> b`, `<:Lu+[a]> b`, `<+alpha+[0..9]> b`,
	`<+upper+[a]> b`, `<+upper+[ab]> <?before \w??>`, `<+upper+[ab]> {} \w`, `<+[ab]+upper> <?before \w> b`, `<+upper+lower> {} b`,
	`<[a..c]-[b]> ** 1..2`, `<-upper> ** 2..3`, `[ <[a..c]-[b]> ] ** 1..2 b`, `[ [a] b \d | a ]`, `[ a [b] \d | a ]`, `[ [a] \- | \w ] b`, `<-alpha>? ab`, `<-[x..z_]> b`, `<-[x..z]> b`, `<[a..c \d]> b`, `<[\w]> b`, `<[\W a]> b`, `a <[b]-[x]>`,
}

func prefixCases() []rakuCase {
	var cases []rakuCase
	for i, some := range slices.Collect(slices.Chunk(prefixThrough, 13)) {
		src := fmt.Sprintf("grammar Prefix%d { token TOP { :my $*E = ''; ", i)
		rules := ""
		for j, x := range some {
			src += fmt.Sprintf("<x%d> ' ' ", j)
			rules += fmt.Sprintf(" token x%d { [ $<two>=[ ab ] | $<one>=[ [ %s ] c ] ] \\w* };", j, x)
		}
		src += "};" + rules + ` token b { b }; token x { x }; regex rb { b }; token nest { a <b> }; token par($z) { $z };
	token rec { a <rec>? b }; token own { <b> | <x> }; proto token p {*}; token p:sym<b> { <sym> }; token p:sym<x> { <sym> } }`
		cases = append(cases, rakuCase{Src: src, Inputs: []string{strings.Repeat("abcd ", len(some))}})
	}
	return append(cases,
		// Of branches with prefixes as long, the one that starts with the
		// longer literal is first, and then the one written first. A capture
		// isn't a literal, and nor is what follows one, or a quantifier.
		rakuCase{Src: `grammar PrefixTies { token TOP { <a> ' ' <b> ' ' <c> ' ' <d> ' ' <e> ' ' <f> ' ' <g> }
	token a { \w\w <e1> | ab <e2> }
	token b { \w\w <e1> | $<k>=[ ab ] <e2> }
	token c { \w b <e1> | a \w <e2> | [ a ] [ b ] <e3> }
	token d { \w\w <e1> | [ a | b ] b <e2> }
	token e { \w\w <e1> | [ a | b? ] b <e2> }
	token f { \w\w <e1> | a? b <e2> | <w> <e3> }
	token g { :i \w\w <e1> | AB <e2> }
	token w { ab }
	token e1 { '' }; token e2 { '' }; token e3 { '' } }`, Inputs: []string{strings.TrimSpace(strings.Repeat("ab ", 7))}},
		rakuCase{Src: `grammar PrefixProtoTie { token TOP { <x> } ; proto token x {*}
	token x:sym<one> { $<one>=[ a ] b } ; token x:sym<two> { a $<two>=[ . ] } }`, Inputs: []string{"ab", "ax"}},
		// Texts that differ only in the literals they start with, all through
		// the same states.
		rakuCase{Src: `grammar PrefixLits { token TOP { [ [ ab | \w\w ] c <e1> | [ a \w | \w\w ] c <e2> ] } ; token e1 { '' } ; token e2 { '' } }`,
			Inputs: []string{"abc", "axc", "xyc", "abc"}},
		// If the first to try fails, the next longest is tried, and in a
		// regex, if what follows does.
		rakuCase{Src: `grammar PrefixNext { token TOP { [ abc {} x <e1> | ab <e2> | a <e3> ] .* } ; token e1 { '' } ; token e2 { '' } ; token e3 { '' } }`,
			Inputs: []string{"abcx", "abcd", "ax"}},
		rakuCase{Src: `grammar PrefixBack { regex TOP { [ abc <e1> | ab <e2> | a <e3> ] c? d } ; token e1 { '' } ; token e2 { '' } ; token e3 { '' } }`,
			Inputs: []string{"abcd", "abd", "ad", "abcc"}},
		// An array ends the prefix, as a pattern list does.
		rakuCase{Src: `grammar PrefixPatterns { token TOP { [ $<one>=[ <@ends> c ] | $<two>=[ ab ] ] .* } }`,
			Inputs: []string{"abc", "abd"}, Patterns: map[string][]string{"ends": {`\w b`, `x`}}},
	)
}

func init() { rakuCases = append(rakuCases, prefixCases()...) }

// Rakudo loses sight of what these branches could match, so it never tries
// them where the rest of the text doesn't show their prefix. Here each is
// tried, after any that Raku would try.
func TestBranchesRakuMisses(t *testing.T) {
	for _, c := range []struct{ body, text, want string }{
		{`[ [ x || y ] a | bc ]`, "ya", "ya"},
		{`[ [ x || y ] a | \w ]`, "ya", "y"},
		{`[ a* % b c | a d ]`, "abac", "abac"},
		{`[ <ident> | xy ]`, "1a", "1a"},
		{`[ <alpha> | \d\d ]`, "1", "1"},
	} {
		g := MustCompile("grammar G { token TOP { " + c.body + " } ; token ident { \\d \\w } ; token alpha { \\d } }")
		if got := g.Subparse(c.text).At("~").Str(); got != c.want {
			t.Errorf("%s on %q: %q, want %q", c.body, c.text, got, c.want)
		}
	}
}

// A word list is measured by the phrase it matches, and is a literal, as
// its phrases are, where in Raku an array ends the prefix. So is a regex
// terminal measured.
func TestListsInOrder(t *testing.T) {
	short := NewWordList("short").Add("ab")
	long := NewWordList("long", FoldCase(), WholeWords()).Add("ab cd").Add("ab")
	base := New("Base").Token("re", Re(`ab cd|^$`))
	joined := NewWordList("joined", JoinedSpacing()).Add("ab cd")
	one := NewWordList("one").Add("a")
	for _, c := range []struct{ body, text, want string }{
		{`<x=s> | <y=l>`, "ab cd", "y"},
		{`<x=s> | <y=l>`, "ab cde", "x"},
		{`<x=w> | <y=s>`, "ab", "y"},
		{`<x=s> | <y=w>`, "ab", "x"},
		{`<x=s> | <y=j> | <z=w>`, "abcd", "y"},
		{`<x=w> | <y=j>`, "abcde", "x"},
		{`<x=s> | <y=re>`, "ab cd", "y"},
		{`<x=s> | <y=re>`, "abcd", "x"},
		{`<x=re> | <y=nl>`, "\r\n", "y"},
		// A list alone matches, beside branches that could go further,
		// have ended already, or end where it does.
		{`<x=s> | <y=lit>`, "abcd", "y"},
		{`<x=s> | <y=lit>`, "abce", "x"},
		{`<x=s> | <y=none>`, "ab", "x"},
		{`<y=none> | <x=s>`, "ab", "x"},
		{`<y=none> | <x=s>`, "ac", "y"},
		{`<y=none> | [ @short x <x=none> | <?> <z=none> ]`, "abcd", "y"},
		{`<y=a> | <x=one>`, "ab", "y"},
		{`<x=one> | <y=ay>`, "ab", "y"},
		{`[ <s> ' ' ]? <x=s> | [ <l> \s+ ]+ <y=l>`, "ab ab  AB", "y"},
	} {
		g := MustCompile("grammar G is Base { regex TOP { "+c.body+` } ; token s { @short } ; token l { @long } ;
			token j { @joined } ; token w { \w+ } ; token nl { \n } ;
			token lit { abcd } ; token none { {} } ; token a { a } ; token ay { a <?before b> }; token one { @one } }`, short, long, joined, one, base)
		if m := g.Subparse(c.text); !m.At(c.want).Defined() {
			t.Errorf("%s on %q: %s, want %s", c.body, c.text, m.Dump(), c.want)
		}
	}
}

// Rules that call the next in each of two branches would need
// 2 ** 40 states if they were all added at the start.
func TestPrefixStatesAsNeeded(t *testing.T) {
	src := "grammar Deep { token TOP { <r0> x | <r0> y } "
	for i := range 40 {
		src += fmt.Sprintf("; token r%d { a <r%d> | b <r%d> } ", i, i+1, i+1)
	}
	g := MustCompile(src + "; token r40 { a } }")
	if !g.Parse(strings.Repeat("ab", 20) + "ay").Defined() {
		t.Error("no match")
	}
	// And a repeat of a repeat of a repeat ends the prefix, not the memory.
	g = MustCompile("grammar Many { token TOP { [ [ [ a ** 0..999 b? ] ** 0..999 c? ] ** 0..999 | d ] } }")
	if !g.Parse("d").Defined() || !g.Parse("aabac").Defined() {
		t.Error("no match for a big repeat")
	}
}

// sharedStarts is n words that all start alike, so that an alternation of
// them can't rule any out by its first character: qaaq, qabq and on.
func sharedStarts(n int) []string {
	words := make([]string, n)
	for i := range words {
		words[i] = fmt.Sprintf("q%c%cq", 'a'+i/26, 'a'+i%26)
	}
	return words
}

// BenchmarkAlternation matches words in turn with an alternation of 5, 20
// and 100 that start alike; BenchmarkProto does with as many variants.
func BenchmarkAlternation(b *testing.B) {
	benchmarkBranches(b, func(words []string) string {
		return "token word { " + strings.Join(words, " | ") + " }"
	})
}

func BenchmarkProto(b *testing.B) {
	benchmarkBranches(b, func(words []string) string {
		rules := "proto token word {*}"
		for i, w := range words {
			rules += fmt.Sprintf("; token word:sym<w%d> { %s }", i, w)
		}
		return rules
	})
}

func benchmarkBranches(b *testing.B, rules func([]string) string) {
	for _, n := range []int{5, 20, 100} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			words := sharedStarts(n)
			g := MustCompile("grammar Words { token TOP { [ <.word> ' ' ]+ }; " + rules(words) + " }")
			var text strings.Builder
			for i := range 20 {
				text.WriteString(words[i*7%n] + " ")
			}
			for b.Loop() {
				if !g.Parse(text.String()).Defined() {
					b.Fatal("no match")
				}
			}
		})
	}
}

// BenchmarkNested matches alternations one inside another in a regex, each
// with a second branch that starts as the first does and ends short of it.
func BenchmarkNested(b *testing.B) {
	for _, depth := range []int{4, 8, 12} {
		b.Run(fmt.Sprint(depth), func(b *testing.B) {
			src := "a"
			for range depth {
				src = "[ " + src + " b | a ]"
			}
			g := MustCompile("grammar Nested { regex TOP { " + src + " } }")
			text := "a" + strings.Repeat("b", depth)
			for b.Loop() {
				if !g.Parse(text).Defined() {
					b.Fatal("no match")
				}
			}
		})
	}
}

// The tables of what each character leads to change no result, not even a
// failure report: checked over every Raku case and the
// package's test grammars, each input also searched for inside some
// surrounding text; see someTexts.
func TestPrefixTablesChangeNothing(t *testing.T) {
	defer func() { prefixTables = true }()
	acronyms := NewWordList("acro", FoldCase(), WholeWords(), Plurals(), ExactAcronyms()).Add("IT").Add("NHS trust").Add("pay")
	grammars := []*Grammar{pay, payErr, shapes, MustCompile(`grammar Acro { token TOP { @acro | IT \d | \w+ } }`, acronyms)}
	own := make([][]string, len(grammars)) // each Raku case's texts
	var texts []string
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		grammars, own = append(grammars, g), append(own, surrounded(c.Inputs))
		texts = append(texts, surrounded(c.Inputs)...)
	}
	texts = append(texts, "Salary: £45k – £55,000 per annum, plus £5k bonus", "", "££", "£", "£ 1",
		"IT and it, an NHS Trust, nhs trust, PAY and pay, ITs, IT4", "£45,000 - £55,000 per annum")
	texts = eachOnce(texts)
	for n, g := range grammars {
		tried := texts
		if own[n] != nil {
			tried = someTexts(n, own[n], texts)
		}
		for _, text := range tried {
			prefixTables = true
			with := results(g, text)
			prefixTables = false
			without := results(g, text)
			for i := range len(with) - 1 { // the last is the steps
				if with[i] != without[i] {
					t.Errorf("%s on %q:\n with: %s\n without: %s", g.Name(), text, with[i], without[i])
				}
			}
		}
	}
}

// Every character's point is found again, however many there are and
// wherever they land in the table.
func TestRunePoints(t *testing.T) {
	var points *runePoints
	want := map[rune]*point{}
	for i := range rune(3000) {
		r := 0x80 + i*i%0x10000 // some of them twice
		if want[r] == nil {
			want[r] = &point{}
		}
		points = points.with(r, want[r])
		if points.get(r) != want[r] {
			t.Fatalf("%U isn't there once it's added", r)
		}
	}
	for r, p := range want {
		if points.get(r) != p {
			t.Errorf("%U leads to another's point", r)
		}
	}
	if points.n != len(want) || points.get('a') != nil || (*runePoints)(nil).get('a') != nil {
		t.Errorf("n = %d, want %d; get('a') = %v, want nil", points.n, len(want), points.get('a'))
	}
}

// listAmongBranches has a list among branches that match the same text, so that
// its branches are put in order for each text alone, with ranker.follow.
func listAmongBranches() (*Grammar, []string) {
	jobs := NewWordList("jobs", FoldCase(), WholeWords()).Add("java developer").Add("senior")
	g := MustCompile(`grammar D { token TOP { [ @jobs | \w+ \s developer | <lead> | senior \s \w+ ] }; token lead { lead \s @jobs } }`, jobs)
	var texts []string
	for i := range 64 {
		texts = append(texts, strings.Repeat(fmt.Sprintf("the senior java developer %d, lead java developer, ", i), 1+i%4))
	}
	return g, texts
}

// A repeat that can match none leads on to what follows, though the prefix ends
// with the last thing in its item. Rakudo 2025.11 can't say: it stops with
// "Invalid to edge 0 in NFA statelist".
func TestPrefixPastRepeat(t *testing.T) {
	for _, src := range []string{`[ a {} ] ** 0..3 b | c`, `[ a <?before x> ] ** 0..3 b | c`, `[ a {} ] ** 0..2 % ',' b | c`} {
		if g := MustCompile(`grammar G { token TOP { ` + src + ` } }`); !g.Parse("b").Defined() {
			t.Errorf("%s doesn't match b", src)
		}
	}
	g := MustCompile(`grammar G { token TOP { [ \d\d ' ' | [ \d\d <!before \d> ] ** 1..3 % ',' ' per' ] } }`)
	if !g.Parse("12 per").Defined() {
		t.Error("a repeat of at least one doesn't match 12 per")
	}
	// In a rule, each space ends the prefix, so it's ended before the last.
	if g := MustCompile(`grammar G { rule TOP { [ x | [ about ] ** 0..2 \d+ ] } }`); !g.Parse("5").Defined() {
		t.Error("a rule with a repeat first doesn't match 5")
	}
}

// Goroutines that share a grammar put its branches in the same order as one
// alone does.
func TestPrefixesTogether(t *testing.T) {
	_, texts := listAmongBranches()
	want := make([]string, len(texts))
	for i, text := range texts {
		alone, _ := listAmongBranches()
		want[i] = fmt.Sprint(alone.FindAll(text))
	}
	g, _ := listAmongBranches() // with nothing worked out yet
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range texts {
				i = (i + 8*w) % len(texts)
				if got := fmt.Sprint(g.FindAll(texts[i])); got != want[i] {
					t.Errorf("%q: got %s, want %s", texts[i], got, want[i])
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkListAmong(b *testing.B) {
	g, texts := listAmongBranches()
	for i := 0; b.Loop(); i++ {
		g.FindAll(texts[i%len(texts)])
	}
}

// BenchmarkListAmongParallel is the same from a goroutine for each
// processor, which mustn't wait for each other.
func BenchmarkListAmongParallel(b *testing.B) {
	g, texts := listAmongBranches()
	b.RunParallel(func(pb *testing.PB) {
		for i := 0; pb.Next(); i++ {
			g.FindAll(texts[i%len(texts)])
		}
	})
}

// BenchmarkNewCharacters searches Chinese text with a grammar that has seen
// none, so each character is new to it.
func BenchmarkNewCharacters(b *testing.B) {
	text := make([]rune, 4000)
	for i := range text {
		text[i] = 0x4e00 + rune(i*i%6000)
		if i%7 == 6 {
			text[i] = ' '
		}
	}
	for b.Loop() {
		MustCompile(`grammar A { token TOP { \w+ | pay | <[一..龥]> \w+ \s \w+ } }`).FindAll(string(text))
	}
}

// Three places where the tables hand over to follow, or settle an order
// with a list in it, each of which nothing else here would notice going
// wrong: a class that takes \r\n whole, a regex that can match at the end
// of the text, and a list that goes further than all the rest.
func TestPrefixTablesHandOver(t *testing.T) {
	defer func() { prefixTables = true }()
	words := NewWordList("l").Add("per annum")
	for _, c := range []struct{ body, text, want string }{
		{`[ $<two>=[ \v ] | $<one>=[ \n b ] ] .*`, "\r\nb", "one"},
		{`[ $<two>=[ a ] | $<one>=[ a \n ] ] .*`, "a\r\n", "one"},
		{`[ $<two>=[ \w ] | a $<one>=<re> ]`, "a", "one"},
		{`[ $<one>=[ @l ] | $<two>=[ \w ] ] .*`, "per annum", "one"},
		{`[ $<two>=[ \w ] | $<one>=[ @l ] ] .*`, "per annum", "one"},
	} {
		base := New("Base").Token("re", Re(`z*`))
		g := MustCompile(`grammar G is Base { token TOP { `+c.body+` } }`, words, base)
		for _, prefixTables = range []bool{true, false} {
			if m := g.Parse(c.text); !m.At(c.want).Defined() {
				t.Errorf("%s on %q, tables %t: %v, want %s", c.body, c.text, prefixTables, m, c.want)
			}
		}
	}
}
