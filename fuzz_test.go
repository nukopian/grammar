package grammar

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nukopian/scalar"
)

// The fuzz tests run their seeds with go test, and search for failures
// with -fuzz:
//
//	go test -run '^$' -fuzz FuzzCompile -fuzztime 60s
//	go test -run '^$' -fuzz FuzzMatch -fuzztime 60s
//	go test -run '^$' -fuzz FuzzWords -fuzztime 60s

// Compile never panics, however mangled its source: it returns an error.
func FuzzCompile(f *testing.F) {
	for _, c := range rakuCases {
		f.Add(c.Src)
	}
	for _, src := range []string{`grammar G { token TOP { <[a..`, `grammar G { rule TOP { a ** 3..1 } }`, `role R {`,
		`grammar G { token TOP { a <?{ f($/) }> <!{f( $/ )}> } }`, `grammar G { token TOP { <?{ f($/`,
		`grammar G { token TOP { <a(`, `grammar G { token a($c, $d = "$c`, `grammar G { token TOP { "$<q>$0$*x" {} } }`,
		`grammar G { token TOP { :my $x = ~$<q>; :my $*y`, `grammar G { token a($*c?) { [ :my $*x; ] } }`} {
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		Compile(src, fuzzList(), fuzzAssertion) // a panic fails the test
	})
}

// Whatever grammar compiles, EBNF prints it, what it prints can be read, and a
// diagram of it says the same.
func FuzzEBNF(f *testing.F) {
	for _, c := range rakuCases {
		f.Add(c.Src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		g, err := Compile(src, fuzzList(), fuzzAssertion)
		if err != nil {
			return
		}
		if _, err := readEBNF(g.EBNF()); err != nil {
			t.Errorf("%s\nprints\n%s\n%v", src, g.EBNF(), err)
		}
		if _, err := checkDiagrams(g, 80, 20); err != nil {
			t.Errorf("%s\nis drawn wrong %v", src, err)
		}
	})
}

// FromEBNF never panics, and what it writes compiles, unless a rule isn't
// defined, or gets back to itself before it matches anything.
func FuzzFromEBNF(f *testing.F) {
	for _, src := range append(slices.Clone(ebnfMistakes), xmlRules, namesEBNF, `a ::= a "b" | c - "d" | (e | #x9)*?`, "[1] a ::= /* b */ [^a-z#x5D]+ [VC: c]") {
		f.Add(src)
	}
	for _, body := range ebnfBodies {
		f.Add(ebnfGrammar(body).EBNF())
	}
	f.Fuzz(func(t *testing.T, ebnf string) {
		src, err := FromEBNF("G", ebnf)
		if err != nil {
			return
		}
		if _, err := Compile(src); err != nil && !strings.Contains(err.Error(), "doesn't exist") && !strings.Contains(err.Error(), "left-recursive") {
			t.Errorf("%s\nbecomes\n%s\n%v", ebnf, src, err)
		}
	})
}

// fuzzAssertion is a code assertion for fuzzed grammars to call, as
// <?{ f($/) }>. What it says depends only on the match so far, so it's
// the same each time the matcher reaches the same place the same way: its
// text has an even length, counting a <c> as one more. It names c as the
// capture it reads, so FuzzMatch checks that naming changes nothing.
var fuzzAssertion = Assertion("f", func(m *scalar.SV) bool {
	n := utf8.RuneCountInString(m.At("~").Str())
	if m.At("c").Defined() {
		n++
	}
	return n%2 == 0
}, "c")

// fuzzAssertionWith is one given values, <?{ g($/, $0, 'x') }>.
var fuzzAssertionWith = AssertionWith("g", func(m *scalar.SV, args ...*scalar.SV) bool {
	n := utf8.RuneCountInString(m.At("~").Str())
	for _, a := range args {
		n += utf8.RuneCountInString(a.Str())
	}
	return n%2 == 0
})

// fuzzList is a word list for fuzzed grammars to use, as @w.
func fuzzList() *WordList {
	return NewWordList("w", FoldCase(), LooseSpacing()).Add("ab", "a-b", "abc").Add("x")
}

// Whatever grammar and text, matching keeps its promises: no panics; Parse
// and ParseErr agree, as do Find and FindErr, and FindAll and FindAllErr;
// a parse matches all of the text; Find finds what FindAll finds first; skipping start positions changes nothing; tracing
// changes nothing, and closes every rule it opens; and Values takes any
// match, and CheckPath every path in one.
// fuzzPatterns is a pattern list for FuzzMatch's grammars, <@pats>.
var fuzzPatterns = MustPatternList("pats", `x+`, `<c> y`, `'z z'`, `(a) $0?`)

// fuzzMatchSeeds are FuzzMatch's starting rule bodies and texts, one or
// more for each kind of syntax; TestFuzzMatchSeedsCompile keeps them
// compiling, as FuzzMatch passes over a body that doesn't.
var fuzzMatchSeeds = [][2]string{
	{`<a>+ % ',' <c>?`, "x,x,abc"},
	{`[ a | ab | abc ] .*? <b>`, "abc y z"},
	{`:i @w+ % <.ws>`, "AB a-b X"},
	{`( \d+ ) $<k>=[ k ]? <!before \w>`, "45k "},
	{`^^ <a> $$ \n?`, "x\nx"},
	{`[ ^^ \N* $$ \n ]+ <-[\n]>`, "x\r\n\r\nx\ry"},
	{`\n+ \n <?after \n> .`, "\r\n\r\nx"},
	{`[ <?after x> y ]* <<x>>`, "xyx"},
	{`<c> <?after <[a..c]> ** 2> \s* <?after <c> \s?> a`, "abc a"},
	{`:s a b`, "a  b"},
	{`<c> ** 2..3 %% '-'`, "ab-c-"},
	// The later additions: conjunctions, goal matching, backreferences,
	// : after an atom, Unicode properties, the proto <p> and the
	// pattern list <@pats> in the grammar below.
	{`<c> & <[a..c]>+`, "abc"},
	{`<a> && \w || y`, "x"},
	{`'(' ~ ')' <c>`, "(ab)"},
	{`$<q>=<[xy]> <c>? $<q>`, "xabx"},
	{`$<x> = [ a ] $<x>`, "aa"},
	{`(\w) $0+`, "aaa"},
	{`[ a | ab ]: b`, "abb"},
	{`[ :!r <a>+ ] <a>`, "xxx"},
	{`$<x>=[ :!r [ab|a] c? ] b?`, "abb"},
	{`[ :!r (\w)+ & <c>? \w* ]+ % ',' b`, "ab,abb"},
	{`[ a+? & \w+? ] <b>`, "aay"},
	{`<:L>+ <:!L>? <:Lu + [_]>*`, "Zoë1A_"},
	{`<p>+ % ','`, "x,xyab,x"},
	{`:i <@pats>+ % ' '`, "XX z z abY"},
	{`<s>`, "xab"}, // backtracking into <r>, a regex that has matched
	{`<e>+ % ','`, "ab,xy,abc"},
	{`:i <e> <c>?`, "zzABCa xy"},
	// Code assertions, which backtrack in <r>, see a group's match inside
	// it, and a lookaround's.
	{`[ <c> <?{ f($/) }> ]+ <!{ f($/) }>`, "abcab"},
	{`( \w+ <?{ f($/) }> ) <?before <c> <?{ f($/) }>> \w`, "xyzab"},
	// Rules with parameters: <v>, which passes its own on, and <u>, a regex
	// that <t> backtracks into.
	{`<v('x')>+ % ',' <.v: 'a+', 1>`, "xxb,xxba+a+1"},
	{`<c> {} '-' <v($<c>, "$<c>!")>`, "ab-abab!"},
	{`:i <v("\$a")> | <t('b')> $`, "abcb"},
	{`(\w) {} <v($0)>? "$0"* <?{ g($/, $0, 'x') }>`, "aaabaa"},
	// Variables: <d> uses $*D, which <m> has its own of, as TOP has.
	{`<d> <m>+ [ :my $*D = 'b'; <d> || :my $*D = "$*D+"; <d> ]`, "aabccba"},
	{`[ [ \w <?{ f($/) }> :my $x = "b$*D"; "$x" ] | :my $x = ~$*D; ]? <r> <?{ g($/, $x) }> $*D?`, "aabbxab"},
	{`.*? <?before :my $*D = 'c'; <d>> [ <m> :my $x = 'b'; ]+? $x`, "xcacb"},
}

// fuzzGrammar is FuzzMatch's grammar around a fuzzed rule body. Its
// rules are tokens, but for <s>, a regex that backtracks into <r>, which
// tries again after matching, with little to try. <e> is a regex terminal,
// with lookbehind, so a search skips to where it next matches.
func fuzzGrammar(body string) (*Grammar, error) {
	g, err := Compile("grammar F { token TOP { :my $*D = 'a'; "+body+" }; token a { x }; rule b { y z }; token c { <[a..c]>+ }; "+
		"proto token p {*}; token p:sym<x> { <sym> }; token p:sym<xy> { xy <c>? }; "+
		"regex r { <a> <c> || <a> <?{ f($/) }> }; regex s { <r> <c> }; token e { x }; "+
		"token v($c, $d = 'b') { $c <w($d, $c)>? $d }; token w($c, $e) { \"$e$c\" | $e }; "+
		"regex t($c) { <u($c)> \\w? $c }; regex u($d) { <[a..c]>+ $d? }; "+
		"token d { $*D }; regex m { :my $*D = 'c'; <d>? \\w <d>? } }", fuzzList(), fuzzPatterns, fuzzAssertion, fuzzAssertionWith)
	if err != nil {
		return nil, err
	}
	return g.Token("e", Re(`[ab]+c?|(?<=x)y`)), nil
}

func TestFuzzMatchSeedsCompile(t *testing.T) {
	for _, seed := range fuzzMatchSeeds {
		if _, err := fuzzGrammar(seed[0]); err != nil {
			t.Errorf("%s: %v", seed[0], err)
		}
	}
}

func FuzzMatch(f *testing.F) {
	for _, seed := range fuzzMatchSeeds {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, body, text string) {
		// Short texts, and no regex rules, as unrestricted backtracking can
		// take exponential time by design. :!r allows it too, so with one the
		// texts are shorter still.
		if len(body) > 200 || utf8.RuneCountInString(text) > 40 || strings.Contains(body, "regex") {
			t.Skip()
		}
		if strings.Contains(body, ":!") && (len(body) > 60 || utf8.RuneCountInString(text) > 10) {
			t.Skip()
		}
		g, err := fuzzGrammar(body)
		if err != nil {
			return
		}
		// Running past StepLimit or DepthLimit is a panic by design, as for
		// '' ** 2111111, and so is using a $*X that isn't there; nothing
		// else is.
		defer func() {
			switch r := recover().(type) {
			case nil, *StepLimitError, *DepthLimitError, *VariableError:
			default:
				panic(r)
			}
		}()
		for _, sub := range []bool{false, true} {
			parse, parseErr := g.Parse, g.ParseErr
			if sub {
				parse, parseErr = g.Subparse, g.SubparseErr
			}
			m := parse(text)
			m2, err := parseErr(text)
			if d := m.Diff(m2); d != "" || m.Defined() != (err == nil) {
				t.Fatalf("Parse and ParseErr disagree (sub %v): %s, err %v", sub, d, err)
			}
			var trace strings.Builder
			if d := m.Diff(parse(text, Trace(&trace))); d != "" {
				t.Fatalf("tracing changed the match (sub %v): %s", sub, d)
			}
			checkTrace(t, trace.String())
			// Text is read as Go reads it into runes, each byte that isn't
			// UTF-8 becoming U+FFFD, and then in NFC.
			if read := nfc(text); !sub && m.Defined() && m.At("~").Str() != read {
				t.Fatalf("Parse matched %q of %q", m.At("~").Str(), read)
			}
			Values(m)
			native := g.ParseNative
			if sub {
				native = g.SubparseNative
			}
			n := native(text)
			if read, built := nativeDump(n), n.Scalar().Dump(); read != m.Dump() || built != read {
				t.Fatalf("the native match differs (sub %v):\n native: %s\n Scalar: %s\n scalar: %s", sub, read, built, m.Dump())
			}
			nativeErr := g.ParseErrNative
			if sub {
				nativeErr = g.SubparseErrNative
			}
			if n2, err2 := nativeErr(text); nativeDump(n2) != nativeDump(n) || !reflect.DeepEqual(err2, err) {
				t.Fatalf("ParseErrNative differs (sub %v): %s, %v, not %s, %v", sub, nativeDump(n2), err2, nativeDump(n), err)
			}
			sameAt(t, m, n)
			if m.Defined() {
				checkRealPaths(t, g, m) // CheckPath takes every path a match has
			}
		}
		all := g.FindAll(text)
		var trace strings.Builder
		if d := all.Diff(g.FindAll(text, Trace(&trace))); d != "" {
			t.Fatalf("tracing changed FindAll's matches: %s", d)
		}
		checkTrace(t, trace.String())
		natives := g.FindAllNative(text)
		_, err = g.FindAllErr(text)
		if found, err2 := g.FindAllErrNative(text); len(found) != len(natives) || !reflect.DeepEqual(err2, err) {
			t.Fatalf("FindAllErrNative found %d, %v, not %d, %v", len(found), err2, len(natives), err)
		}
		_, err = g.FindErr(text)
		if m, err2 := g.FindErrNative(text); nativeDump(m) != nativeDump(g.FindNative(text)) || !reflect.DeepEqual(err2, err) {
			t.Fatalf("FindErrNative gives %s, %v, not %s, %v", nativeDump(m), err2, nativeDump(g.FindNative(text)), err)
		}
		if want, got := g.Split(text).StrSlice(), g.SplitNative(text); !slices.Equal(got, want) {
			t.Fatalf("SplitNative gives %q, Split %q", got, want)
		}
		if len(natives) != all.Length() {
			t.Fatalf("FindAllNative found %d, FindAll %d", len(natives), all.Length())
		}
		for i, m := range all.All() {
			if nativeDump(natives[i]) != m.Dump() {
				t.Fatalf("FindAllNative's match %d differs: %s, not %s", i, nativeDump(natives[i]), m.Dump())
			}
		}
		first := g.Find(text)
		if m, err := g.FindErr(text); m.Diff(first) != "" || m.Defined() != (err == nil) {
			t.Fatalf("Find and FindErr disagree: %s, err %v", m.Diff(first), err)
		}
		if a, err := g.FindAllErr(text); a.Diff(all) != "" || (a.Length() > 0) != (err == nil) {
			t.Fatalf("FindAll and FindAllErr disagree: %s, err %v", a.Diff(all), err)
		}
		if all.Length() > 0 {
			if d := first.Diff(all.Get(0)); d != "" {
				t.Fatalf("Find and FindAll's first differ: %s", d)
			}
		} else if first.Defined() {
			t.Fatalf("Find found %v, FindAll nothing", first)
		}
		// With Overlap, a match from each place one starts: what Find
		// finds from there, with FindAll's matches among them.
		over := g.FindAll(text, Overlap())
		last, i := -1, 0
		for _, m := range over.All() {
			from := int(m.At("from").Int())
			if from <= last {
				t.Fatalf("Overlap's matches start at %d after %d", from, last)
			}
			last = from
			if d := m.Diff(g.Find(text, Pos(from))); d != "" {
				t.Fatalf("Overlap's match at %d isn't Find's from there: %s", from, d)
			}
			if i < all.Length() && from == int(all.Get(i).At("from").Int()) {
				if d := m.Diff(all.Get(i)); d != "" {
					t.Fatalf("Overlap's match at %d isn't FindAll's: %s", from, d)
				}
				i++
			}
		}
		if i != all.Length() {
			t.Fatalf("Overlap's matches leave out FindAll's from %v", all.Get(i).At("from"))
		}
		// With Exhaustive, Overlap's are the first from each position, and
		// the fast paths find the same. It can reach the limit where they
		// don't.
		var ways *scalar.AV
		if !limited(func() { ways = g.FindAll(text, Exhaustive()) }) {
			firsts, last := scalar.Array(), int64(-1)
			for _, m := range ways.All() {
				if from := m.At("from").Int(); from != last {
					last = from
					firsts.Push(m)
				}
			}
			if d := firsts.Diff(over); d != "" {
				t.Fatalf("Exhaustive's first matches aren't Overlap's: %s", d)
			}
			var slowly *scalar.AV
			withoutFastPaths(func() { slowly = g.FindAll(text, Exhaustive()) })
			if d := ways.Diff(slowly); d != "" {
				t.Fatalf("the fast paths changed FindAll with Exhaustive: %s", d)
			}
		}
		// With Outermost, Overlap's matches less each inside a longer one,
		// as jdc-lab first wrote it.
		outer := g.FindAll(text, Outermost())
		span := func(m *scalar.SV) (int64, int64) { return m.At("from").Int(), m.At("to").Int() }
		want := over.Grep(func(m *scalar.SV) bool {
			from, to := span(m)
			return !slices.ContainsFunc(over.Items(), func(n *scalar.SV) bool {
				f, t := span(n)
				return f <= from && to <= t && t-f > to-from
			})
		})
		if d := outer.Diff(want); d != "" {
			t.Fatalf("Outermost isn't Overlap less the nested matches: %s", d)
		}
		_, without := findBoth(g, text) // restores skipStarts, even on a panic
		if d := all.Diff(without[1].AV()); d != "" {
			t.Fatalf("skipping start positions changed FindAll: %s", d)
		}
		if d := over.Diff(without[2].AV()); d != "" {
			t.Fatalf("skipping start positions changed FindAll with Overlap: %s", d)
		}
		if d := outer.Diff(without[3].AV()); d != "" {
			t.Fatalf("skipping start positions changed FindAll with Outermost: %s", d)
		}
		// Nor does rejecting by what every match needs, nor FindErr's report.
		var unneeded, unneededOver []*scalar.SV
		withoutNeeds(func() {
			unneeded = searches(g, text, true)
			unneededOver = []*scalar.SV{scalar.Value(g.FindAll(text, Overlap()))}
		})
		for i, s := range searches(g, text, true) {
			if d := s.Diff(unneeded[i]); d != "" {
				t.Fatalf("rejecting by needs changed %s: %s", searchNames[i], d)
			}
		}
		if d := scalar.Value(over).Diff(unneededOver[0]); d != "" {
			t.Fatalf("rejecting by needs changed FindAll with Overlap: %s", d)
		}
		// Narrowing lookbehinds' starts changes nothing either.
		var unbounded *scalar.AV
		withoutBounds(func() { unbounded = g.FindAll(text) })
		if d := all.Diff(unbounded); d != "" {
			t.Fatalf("narrowing lookbehinds changed FindAll: %s", d)
		}
		// So do the matcher's fast paths.
		var slow *scalar.AV
		var slowParse *scalar.SV
		withoutFastPaths(func() { slow, slowParse = g.FindAll(text), g.Subparse(text) })
		if d := all.Diff(slow); d != "" {
			t.Fatalf("the fast paths changed FindAll: %s", d)
		}
		if d := g.Subparse(text).Diff(slowParse); d != "" {
			t.Fatalf("the fast paths changed Subparse: %s", d)
		}
		// And so does building every capture for f, which names c.
		var every *scalar.AV
		var everyParse *scalar.SV
		withoutNamedReads(func() { every, everyParse = g.FindAll(text), g.Subparse(text) })
		if d := all.Diff(every); d != "" {
			t.Fatalf("naming f's reads changed FindAll: %s", d)
		}
		if d := g.Subparse(text).Diff(everyParse); d != "" {
			t.Fatalf("naming f's reads changed Subparse: %s", d)
		}
	})
}

// Synonym rules never panic, and every phrase in a list matches itself.
func FuzzWords(f *testing.F) {
	f.Add("Year, annum, yr\nhr, ph => Hour\npm => product manager, project manager\nc\\, d => cd", true, true)
	f.Add("a\\\\, b => c\n# comment\n=>\n, ,", false, true)
	f.Add("Front-end Developer, Frontend Developer", true, false)
	f.Add("legal notice, the legal bit => legal\nlegal, law => legal", true, true)
	f.Fuzz(func(t *testing.T, rules string, fold, loose bool) {
		// A phrase with a long run of spacing makes JoinedSpacing's search
		// slow, by design, until StepLimit stops it; a low limit keeps
		// each input quick, and running past it is a panic by design.
		defer func(old int) { StepLimit = old }(StepLimit)
		StepLimit = 200_000
		defer func() {
			switch r := recover().(type) {
			case nil, *StepLimitError, *DepthLimitError, *VariableError:
			default:
				panic(r)
			}
		}()
		for _, extra := range [][3]bool{{}, {true, false, false}, {false, true, false}, {true, true, false}, {false, false, true}, {true, true, true}} {
			joined, plural, formed := extra[0], extra[1], extra[2]
			var opts []ListOption
			if fold {
				opts = append(opts, FoldCase())
			}
			if loose {
				opts = append(opts, LooseSpacing())
			}
			if joined {
				opts = append(opts, JoinedSpacing())
			}
			if plural {
				opts = append(opts, Plurals())
			}
			forms := func(phrase string) []string { return []string{phrase + "ing", "re " + phrase + " "} }
			// The phrases each list gives its Forms function, as they were
			// written, which Phrases may show otherwise.
			var given, givenMapped []string
			noting := func(given *[]string) (opts []ListOption) {
				if formed {
					opts = append(opts, Forms(func(phrase string) []string {
						*given = append(*given, phrase)
						return forms(phrase)
					}))
				}
				return opts
			}
			l := NewWordList("w", append(noting(&given), opts...)...)
			err := l.AddRules(rules) // errors are fine; panics aren't
			mapped := NewWordList("w", append(append(noting(&givenMapped), opts...), MapOnly())...)
			errMapped := mapped.AddRules(rules)
			if err == nil && errMapped == nil {
				// MapOnly only takes phrases and meanings away.
				for _, phrase := range mapped.Phrases() {
					for _, c := range mapped.Canonical(phrase) {
						if !slices.Contains(l.Canonical(phrase), c) {
							t.Fatalf("with MapOnly, %q means %q, which it doesn't without", phrase, c)
						}
					}
				}
				for _, c := range mapped.Canonicals() {
					if !slices.Contains(l.Canonicals(), c) {
						t.Fatalf("with MapOnly, %q is a canonical value, which it isn't without", c)
					}
				}
			}
			for _, l := range []*WordList{l, mapped} {
				g := MustCompile(`grammar W { token TOP { @w } }`, l)
				for _, phrase := range l.Phrases() {
					texts := []string{phrase}
					if joined && utf8.ValidString(phrase) {
						// Run together, it still matches, and means something.
						// (Joining the bytes of invalid UTF-8 could make a
						// character that was never in the phrase. And where a
						// word starts with a bare combining mark, joining can
						// put two marks together, which NFC then reorders, so
						// the text is no longer the phrase without its spaces:
						// those are left out.)
						if run := strings.Join(strings.FieldsFunc(phrase, isListSpace), ""); nfc(run) == run {
							texts = append(texts, run)
						}
					}
					if p := pluralOf(phrase); plural && p != "" {
						texts = append(texts, p) // and its plural
					}
					for _, text := range texts {
						if text == "" {
							continue
						}
						if len(l.Canonical(text)) == 0 {
							t.Fatalf("%q (from phrase %q) has no meaning", text, phrase)
						}
						m := g.Parse(text)
						if !m.Defined() {
							t.Fatalf("%q (from phrase %q) doesn't match", text, phrase)
						}
						if len(l.Canonical(m.At("~").Str())) == 0 {
							t.Fatalf("%q matched as %q, which has no meaning", text, m.At("~").Str())
						}
					}
				}
				// Every form matches, and means something its phrase does,
				// unless it's a phrase of its own.
				phrases, given := l.Phrases(), given
				if l == mapped {
					given = givenMapped
				}
				for _, phrase := range given {
					for _, form := range forms(phrase) {
						form = l.normalise(tidy(form)) // LooseSpacing drops spacing at the ends
						if !g.Parse(form).Defined() {
							t.Fatalf("%q, a form of %q, doesn't match", form, phrase)
						}
						if slices.Contains(phrases, form) {
							continue
						}
						// One of its values, not all: with LooseSpacing, "0" and
						// "0-" are one phrase, but their forms may not be. (And
						// without it, a phrase added with a run of spaces isn't
						// the one its function was given, with single ones.)
						means := l.Canonical(form)
						if values := l.Canonical(phrase); len(values) > 0 && !slices.ContainsFunc(values, func(c string) bool { return slices.Contains(means, c) }) {
							t.Fatalf("%q means %q, but %q, which it's a form of, means %q", form, means, phrase, values)
						}
					}
				}
				g.FindAll(rules)
			}
		}
	})
}

// checkTrace checks that a trace closes every rule it opens, once, at the
// depth it opened it, and goes no deeper than one level at a time.
func checkTrace(t *testing.T, trace string) {
	t.Helper()
	open := 0 // rules open, each one level deeper
	for i, l := range strings.Split(strings.TrimSuffix(trace, "\n"), "\n") {
		if l == "" {
			continue
		}
		rest, depth := l, 0
		for strings.HasPrefix(rest, "|  ") {
			rest, depth = rest[3:], depth+1
		}
		switch {
		case strings.HasPrefix(rest, "* MATCH"), rest == "* FAIL":
			if depth != open-1 {
				t.Fatalf("line %d closes depth %d with %d open:\n%s", i+1, depth, open, trace)
			}
			open--
		default:
			if depth != open {
				t.Fatalf("line %d opens %q at depth %d with %d open:\n%s", i+1, rest, depth, open, trace)
			}
			open++
		}
	}
	if open != 0 {
		t.Fatalf("%d rules left open:\n%s", open, trace)
	}
}
