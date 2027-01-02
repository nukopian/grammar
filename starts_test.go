package grammar

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dlclark/regexp2"
	"github.com/nukopian/scalar"
)

// findBoth runs Find, and FindAll alone, with Overlap and with Outermost,
// with and without skipping positions where no match can start.
func findBoth(g *Grammar, text string) (with, without [4]*scalar.SV) {
	defer func() { skipStarts = true }()
	for _, skip := range []bool{true, false} {
		skipStarts = skip
		r := [4]*scalar.SV{g.Find(text), scalar.Value(g.FindAll(text)), scalar.Value(g.FindAll(text, Overlap())),
			scalar.Value(g.FindAll(text, Outermost()))}
		if skip {
			with = r
		} else {
			without = r
		}
	}
	return with, without
}

// Skipping positions never changes what Find and FindAll find: checked over
// every Raku case, each input searched for inside some surrounding text; see
// someTexts.
func TestStartsChangeNothing(t *testing.T) {
	acronyms := NewWordList("acro", FoldCase(), WholeWords(), Plurals(), ExactAcronyms()).Add("IT").Add("NHS trust").Add("pay")
	grammars := []*Grammar{pay, payErr, shapes, MustCompile(`grammar Acro { token TOP { @acro } }`, acronyms)}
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
		"IT and it, an NHS Trust, nhs trust, PAY and pay, ITs")
	texts = eachOnce(texts)
	for n, g := range grammars {
		tried := texts
		if own[n] != nil {
			tried = someTexts(n, own[n], texts)
		}
		for _, text := range tried {
			with, without := findBoth(g, text)
			for i, name := range []string{"Find", "FindAll", "FindAll with Overlap", "FindAll with Outermost"} {
				if d := with[i].Diff(without[i]); d != "" {
					t.Errorf("%s.%s(%q): %s", g.Name(), name, text, d)
				}
			}
		}
	}
}

// textShare is how many of the shared texts someTexts passes over for each it
// takes.
const textShare = 8

// someTexts are the texts to try the n-th grammar on, with a speed-up on and
// off: its own, and one in textShare of those all the grammars share, others
// for each grammar, so that every text is tried on many. Trying every
// grammar on every text took time that grew with the square of the Raku
// cases, and ran past 20 minutes in CI at 475 of them (2026-12-29).
func someTexts(n int, own, shared []string) []string {
	out := slices.Clone(own)
	for i := n % textShare; i < len(shared); i += textShare {
		out = append(out, shared[i])
	}
	return eachOnce(out)
}

// surrounded are inputs, each also inside some other text.
func surrounded(inputs []string) []string {
	texts := slices.Clone(inputs)
	for _, in := range inputs {
		texts = append(texts, "xx "+in+" ;"+in, strings.ToUpper(in)+"\n"+in)
	}
	return texts
}

// eachOnce is texts, sorted, with each only once, as the Raku cases share
// many of theirs.
func eachOnce(texts []string) []string {
	slices.Sort(texts)
	return slices.Compact(texts)
}

// canStart says whether a match can start at position at, asking the starts of
// that position alone, as a scan's next doesn't.
func canStart(c scan, at int) bool {
	if at > c.last {
		return false
	}
	if c.all || at < len(c.in) && c.s.has(c.in[at]) {
		return true
	}
	return slices.ContainsFunc(c.s.res, func(rx *regexp2.Regexp) bool {
		m, err := rx.FindRunesMatchStartingAt(c.in, at)
		return err != nil || m != nil && m.Index == at
	})
}

// A scan's next gives the positions that canStart does, from every position of
// every text, for every Raku case's grammar and some that start with a regex,
// with one or a character, with ^ or with characters outside ASCII.
func TestNextStarts(t *testing.T) {
	grammars := []*Grammar{pay, payErr, shapes, New("R").Token("TOP", Re(`£\d+`)),
		New("M").Token("TOP", Alt(Re(`£\d+`), Lit("a"), Re(`\bp`))), New("N").Token("TOP", Alt(Lit("é"), Re(`\d`))),
		MustCompile(`grammar A { token TOP { ^ \w+ } }`), MustCompile(`grammar B { token TOP { <[é–£a]> } }`),
		MustCompile(`grammar C { token TOP { :i É | \d } }`)}
	texts := []string{"", "£", "a", "£1 £2 and £3", "É – é, 1", "none here", "pay: £45k – £55,000 per annum"}
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		grammars = append(grammars, g)
		for _, in := range c.Inputs {
			if len(in) < 200 {
				texts = append(texts, in)
			}
		}
	}
	slices.Sort(texts)
	texts = slices.Compact(texts)
	skipped := 0
	for _, g := range grammars {
		for _, text := range texts {
			in := []rune(nfc(text))
			all := g.scanner("TOP", in)
			want := make([]int, len(in)+2) // the next start from each position
			want[len(in)+1] = all.last + 1
			cans := make([]bool, len(in)+1)
			for at := range cans {
				cans[at] = canStart(all, at)
			}
			for at := len(in); at >= 0; at-- {
				if want[at] = want[at+1]; cans[at] {
					want[at] = at
				}
			}
			sc := g.scanner("TOP", in)
			for at := 0; at <= sc.last; at++ {
				got := sc.next(at)
				if got != want[at] {
					t.Fatalf("%s: %q: next(%d) = %d, want %d", g.Name(), text, at, got, want[at])
				}
				skipped += got - at
			}
		}
	}
	if skipped == 0 {
		t.Error("nothing was skipped")
	}
}

// The starts' table of ASCII characters says what asking the starts does,
// for every character, for every Raku case's grammar and the package's test
// grammars, and for each lookbehind in them.
func TestStartsTableChangesNothing(t *testing.T) {
	grammars := []*Grammar{pay, payErr, shapes}
	var texts []string
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		grammars = append(grammars, g)
		texts = append(texts, c.Inputs...)
	}
	same := func(name string, s *charSet) {
		if s.tabled == 0 {
			t.Fatalf("%s: no table", name)
		}
		slow := *s
		slow.tabled = 0
		for r := rune(0); r < 128; r++ {
			if s.has(r) != slow.has(r) {
				t.Errorf("%s: %q: table says %v", name, r, s.has(r))
			}
		}
	}
	lookbehinds := 0
	for _, g := range grammars {
		s, _ := g.startsOf("TOP")
		same(g.Name(), &s.charSet)
		for _, text := range texts {
			g.FindAll(text) // works out its lookbehinds' starts
		}
		g.afters.Range(func(_, v any) bool {
			if s := v.(*lookInfo).s; s != nil { // nil where they don't narrow it
				same(g.Name()+" lookbehind", s)
				lookbehinds++
			}
			return true
		})
	}
	if lookbehinds == 0 {
		t.Fatal("no lookbehinds checked")
	}
}

// What a grammar can start with.
func TestStarts(t *testing.T) {
	units := NewWordList("units").Add("day").Add("hour")
	folded := NewWordList("folded", FoldCase()).Add("Week")
	for _, c := range []struct {
		src        string
		yes, no    string // characters a match can and can't start with
		everywhere bool   // no positions can be skipped
	}{
		{src: `grammar S1 { token TOP { '£' \d+ } }`, yes: "£", no: "$1a "},
		{src: `grammar S2 { token TOP { <money> }; token money { '£' | '$' } }`, yes: "£$", no: "1"},
		{src: `grammar S3 { token TOP { :i per } }`, yes: "pP", no: "e"},
		{src: `grammar S4 { token TOP { \d+ } }`, yes: "05٣", no: "a"},
		{src: `grammar S5 { token TOP { a? b } }`, yes: "ab", no: "c"},
		{src: `grammar S6 { token TOP { <?before a> . } }`, yes: "ab", everywhere: false},
		{src: `grammar S7 { token TOP { @units } }`, yes: "dh", no: "Dw"},
		{src: `grammar S8 { token TOP { :i @units } }`, yes: "dDhH", no: "w"},
		{src: `grammar S9 { token TOP { @folded } }`, yes: "wW", no: "d"},
		{src: `grammar S10 { token TOP { a* } }`, everywhere: true},
		{src: `grammar S11 { token TOP { ^ a } }`, yes: "a", no: "b"},
		{src: `grammar S12 { token TOP { [ x? ]+ % ',' y } }`, yes: "x,y", no: "z"},
		{src: `grammar S13 { rule TOP { a b } }`, yes: "a", no: " b"},
		{src: `grammar S14 { token TOP { <[a..c]> | <-[\d]> } }`, yes: "abz ", no: "5"},
	} {
		g, err := Compile(c.src, units, folded)
		if err != nil {
			t.Fatal(err)
		}
		s, empty := g.startsOf("TOP")
		if c.everywhere {
			if !empty && !s.any {
				t.Errorf("%s: can skip positions", c.src)
			}
			continue
		}
		if empty || s.any {
			t.Errorf("%s: can't skip positions", c.src)
			continue
		}
		for _, r := range c.yes {
			if !s.has(r) {
				t.Errorf("%s: can't start with %q", c.src, r)
			}
		}
		for _, r := range c.no {
			if s.has(r) {
				t.Errorf("%s: can start with %q", c.src, r)
			}
		}
	}
	// A regex terminal is asked where it next matches, unless it can match
	// empty text or uses \G, when it could start anywhere.
	for _, c := range []struct {
		pattern    string
		everywhere bool
	}{{`\d+`, false}, {`\d*`, true}, {`\G\d`, true}, {`(?=\d)`, true}} {
		s, empty := New("R").Token("TOP", Re(c.pattern)).startsOf("TOP")
		if got := empty || s.any; got != c.everywhere || !got && len(s.res) != 1 {
			t.Errorf("Re(%s): everywhere %v, %d regexes; want everywhere %v", c.pattern, got, len(s.res), c.everywhere)
		}
	}
}

// Grammars that start with a regex terminal skip the positions before
// where it next matches, and find what they found without skipping: alone,
// beside a literal, under :i, after a lookahead or optional spaces, with
// lookbehind in the pattern, in a called rule, and where they can't skip.
func TestReStartsChangeNothing(t *testing.T) {
	grammars := []*Grammar{
		New("R1").Token("TOP", Re(`£\d[\d,]*(?:k\b)?`)),
		New("R2").Token("TOP", Alt(Re(`\d+k`), Lit("£"))),
		New("R3").Token("TOP", IgnoreCase(Re(`up to £\d+`))),
		New("R4").Token("TOP", Seq(Before(Lit("£")), Re(`£\d+`))),
		New("R5").Token("TOP", Seq(Star(Lit(" ")), Re(`\d+`), Lit("k"))),
		New("R6").Token("TOP", Re(`(?<=£)\d+`)),
		New("R7").Token("TOP", Seq(Call("num"), Lit("k"))).Token("num", Re(`\d+`)),
		New("R8").Token("TOP", Seq(Re(`\d+`), Opt(Re(`k`)))),
		New("R9").Token("TOP", Re(`\G£\d`)),
		New("R10").Token("TOP", Re(`\d*k`)),
		New("R11").Regex("TOP", Seq(Re(`\d+`), Lit("0k"))),
	}
	texts := []string{
		"Salary: £45k – £55,000 per annum, plus £5k bonus", "", "£", "45k", "x£1 £ 2 £3,000k",
		"UP TO £50 or up to £60", "Up To £7", "  45k and 100k", "£1£2£3", "1000k", "10k, 20k\n30k",
	}
	for _, g := range grammars {
		for _, text := range texts {
			with, without := findBoth(g, text)
			for i, name := range []string{"Find", "FindAll", "FindAll with Overlap", "FindAll with Outermost"} {
				if d := with[i].Diff(without[i]); d != "" {
					t.Errorf("%s.%s(%q): %s", g.Name(), name, text, d)
				}
			}
			skipStarts = false
			split := g.Split(text)
			skipStarts = true
			if d := split.Diff(g.Split(text)); d != "" {
				t.Errorf("%s.Split(%q): %s", g.Name(), text, d)
			}
		}
	}
}

// A search skips the positions before a regex terminal's next match: on a
// long text with three figures, the matcher is tried at just those.
func TestReStartsSkip(t *testing.T) {
	g := New("R").Token("TOP", Re(`£\d+`))
	text := strings.Repeat("no figures here. ", 50) + "£1 £2 and £3"
	in := []rune(text)
	sc := g.scanner("TOP", in)
	var tried []int
	for at := sc.next(0); at <= sc.last; at = sc.next(at + 1) {
		tried = append(tried, at)
	}
	if want := []int{850, 853, 860}; !slices.Equal(tried, want) {
		t.Errorf("tried %v, want %v", tried, want)
	}
}

// A regex whose search over the rest of the text runs past RegexTimeout,
// as (?:a|aa)+b does over a run of a's, stops skipping, and every position
// is tried, as without it, rather than the search panicking.
func TestReStartsTimeout(t *testing.T) {
	old := scalar.RegexTimeout
	scalar.RegexTimeout = time.Millisecond
	defer func() { scalar.RegexTimeout = old }()
	g := New("S").Token("TOP", Re(`(?:a|aa)+b|c`))
	in := []rune(strings.Repeat("a", 40) + " c")
	sc := g.scanner("TOP", in)
	for at := 0; at <= len(in); at++ {
		if sc.next(at) != at {
			t.Fatalf("position %d skipped after the search timed out", at)
		}
	}
	if !sc.stuck[0] {
		t.Error("the search didn't time out: lengthen the run of a's")
	}
}

// A scan asks a regex to search the text only where v0.10.1's did, going
// position by position: not where a character already says that a match can
// start, as a slow regex could then run to its timeout for nothing.
func TestNextAsksNoMore(t *testing.T) {
	old := scalar.RegexTimeout
	scalar.RegexTimeout = time.Millisecond
	defer func() { scalar.RegexTimeout = old }()
	slow := strings.Repeat("x", 45)
	for _, g := range []*Grammar{
		New("One").Token("TOP", Alt(Lit("a"), Re(`(?:x|xx)+y`))),
		New("Two").Token("TOP", Alt(Lit("a"), Re(`£\d+`), Re(`(?:x|xx)+y`))),
		New("Three").Token("TOP", Alt(Re(`£\d+`), Lit("a"), Re(`\bp`))),
	} {
		for _, text := range []string{"a " + slow, "aaaa" + slow, "££a" + slow, "£1" + slow, slow, "a £1 p a £2 pa", "no", ""} {
			in := []rune(text)
			sc, each := g.scanner("TOP", in), g.scanner("TOP", in)
			byEach := func(at int) int {
				for ; at <= each.last; at++ {
					if at < len(in) && each.s.has(in[at]) {
						return at
					}
					for i := range each.s.res {
						if each.nextRe(i, at) == at {
							return at
						}
					}
				}
				return at
			}
			for at := 0; at <= sc.last; at++ {
				got, want := sc.next(at), byEach(at)
				if got != want || !slices.Equal(sc.from, each.from) || !slices.Equal(sc.stuck, each.stuck) {
					t.Fatalf("%s: %q: next(%d) = %d, having asked from %v, stuck %v; want %d, %v, %v",
						g.Name(), text, at, got, sc.from, sc.stuck, want, each.from, each.stuck)
				}
				at = got
			}
		}
	}
}

// TestBranchStartsDontGrow checks that a search's state doesn't grow with
// the alternations made elsewhere in the program: they were once kept on
// the state by a number counted across every grammar, so that after
// 200,000 alternations, a new state took 9.6 MB.
func TestBranchStartsDontGrow(t *testing.T) {
	for range 100000 {
		Alt(Lit("x"), Lit("y"))
	}
	g := MustCompile(`grammar G { token TOP { a | b } }`)
	runtime.GC()
	runtime.GC() // empties g's states
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	g.Parse("a")
	runtime.ReadMemStats(&after)
	if n := after.TotalAlloc - before.TotalAlloc; n > 100000 {
		t.Errorf("a parse on a new state made %d bytes", n)
	}
}

// TestBranchStartsPerGrammar checks that an alternation shared by two
// grammars skips branches by what each grammar's rules start with.
func TestBranchStartsPerGrammar(t *testing.T) {
	shared := Alt(Seq(Call("x"), Lit("!")), Lit("b"))
	a := New("A").Token("x", Lit("a")).Token("TOP", shared)
	b := New("B").Token("x", Lit("b")).Token("TOP", shared)
	for range 2 {
		for _, c := range []struct {
			g    *Grammar
			text string
			want bool
		}{{a, "a!", true}, {b, "b!", true}, {a, "b", true}, {b, "a!", false}} {
			if got := c.g.Parse(c.text).Defined(); got != c.want {
				t.Errorf("%s on %q: %v, want %v", c.g.Name(), c.text, got, c.want)
			}
		}
	}
}

// shifts is a grammar searched for several rules in turn, as jdc-lab's
// headings stage searches its Schedule grammar for a rota, then days, then
// a shift.
var shifts = MustCompile(`
grammar Shifts {
    token TOP   { <days> \s+ <shift> }
    token days  { :i [ mon | tue | wed | thu | fri | sat | sun ] [ '-' <days> ]? }
    token shift { <clock> \s* '-' \s* <clock> }
    token clock { \d ** 1..2 ':' \d ** 2 }
}`)

// TestStartsKeptPerRule checks that a grammar searched for one rule, then
// another, keeps the first rule's starts: they were once kept for the last
// rule only, and worked out afresh at almost every search.
func TestStartsKeptPerRule(t *testing.T) {
	g := shifts.Extend("Kept") // a grammar of its own, with nothing cached
	clock, _ := g.startsOf("clock")
	days, _ := g.startsOf("days")
	if again, _ := g.startsOf("clock"); again != clock {
		t.Error("clock's starts were worked out again after days'")
	}
	if again, _ := g.startsOf("days"); again != days {
		t.Error("days' starts were worked out again after clock's")
	}
}

// TestStartsDroppedOnChange checks that a change to a grammar drops every
// rule's starts, not only the last one's.
func TestStartsDroppedOnChange(t *testing.T) {
	g := shifts.Extend("Dropped")
	days, _ := g.startsOf("days")
	g.startsOf("clock")
	if !g.Find("Mon-Fri 9:00 - 17:00", Rule("clock")).Defined() {
		t.Fatal("no clock")
	}
	g.Token("clock", Lit("noon"))
	if again, _ := g.startsOf("days"); again == days {
		t.Error("days' starts were kept after the grammar changed")
	}
	if got := g.Find("Mon-Fri 9:00 - noon", Rule("clock")); got.At("~").Str() != "noon" {
		t.Errorf("clock after the change: %s, want noon", got.Dump())
	}
}

// A phrase added to a word list after a search is found by the next, as
// Parse finds it: the starts worked out for the search before don't stand.
// Under FoldCase, the starts' table of ASCII characters doesn't either.
func TestStartsSeeLaterPhrases(t *testing.T) {
	for _, fold := range []bool{false, true} {
		var opts []ListOption
		if fold {
			opts = append(opts, FoldCase())
		}
		l := NewWordList("w", opts...).Add("perm")
		g := MustCompile(`grammar G { token TOP { @w } }`, l)
		if !g.Find("a perm role").Defined() {
			t.Fatalf("fold %v: perm not found", fold)
		}
		l.Add("temp")
		if !g.Parse("temp").Defined() {
			t.Fatalf("fold %v: Parse doesn't find temp", fold)
		}
		if got := g.Find("a temp role"); got.At("~").Str() != "temp" {
			t.Errorf("fold %v: Find after adding temp: %s, want temp", fold, got.Dump())
		}
	}
}

// One grammar searched for several rules from many goroutines at once,
// while other grammars are made, gives each what it gives alone. Run with
// -race, as CI does.
func TestStartsSharedAcrossRules(t *testing.T) {
	text := "Rota: Mon-Fri 9:00 - 17:00, Sat 10:00 - 14:00"
	rules := []string{"TOP", "days", "shift", "clock"}
	want := make([]string, len(rules))
	for i, r := range rules {
		want[i] = scalar.Value(shifts.FindAll(text, Rule(r))).Dump()
	}
	var wg sync.WaitGroup
	errs := make(chan string, 1000)
	for n := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range 200 {
				if n == 0 && k%10 == 0 {
					New("Other").Token("TOP", Lit("x")) // a new generation
				}
				i := (n + k) % len(rules)
				if got := scalar.Value(shifts.FindAll(text, Rule(rules[i]))).Dump(); got != want[i] {
					errs <- fmt.Sprintf("%s: got %s, want %s", rules[i], got, want[i])
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

// anchorGrammars are grammars whose matches start with ^, or seem to and
// don't, with whether each does.
var anchorGrammars = []struct {
	src  string
	want bool
}{
	{`grammar G { token TOP { ^ <-[\w]>* [ \d+ \s+ ]? <w> }; token w { :i [ we | you ] >> } }`, true},
	{`grammar G { token TOP { ^^ \w+ } }`, false},
	{`grammar G { token TOP { << ^ \w+ } }`, true},
	{`grammar G { token TOP { <?before \w> ^^ \w+ } }`, false},
	{`grammar G { token TOP { <!{ no($/) }> ^ \w+ } }`, true},
	{`grammar G { token TOP { [ ^ a | ^ b ] \w* } }`, true},
	{`grammar G { token TOP { [ ^ a | ^^ b ] \w* } }`, false},
	{`grammar G { token TOP { [ ^ a | b ] \w* } }`, false},
	{`grammar G { token TOP { <start> \w+ }; token start { ^^ } }`, false},
	{`grammar G { token TOP { [ ^^ \w ]+ } }`, false},
	{`grammar G { token TOP { [ ^^ \w ]* x } }`, false},
	{`grammar G { token TOP { $<x>=[ :i ^ a ] } }`, true},
	{`grammar G { token TOP { ^ \w+ && \w ** 2 } }`, true},
	{`grammar G { token TOP { \w ** 2 && ^^ \w+ } }`, false},
	{`grammar G { token TOP { a ^ } }`, false},
	{`grammar G { token TOP { <?before ^> \w+ } }`, false},
	{`grammar G { token TOP { <t> }; token t { ^ a | x <t> } }`, false},
	{`grammar G { token TOP { $ } }`, false},
	{`grammar G { token TOP { '(' ~ ')' [ \w+ ] } }`, false},
	{`grammar G { token TOP { <@starts> \w* } }`, false},
}

func anchorUses() []Use {
	return []Use{MustPatternList("starts", `^ a`, `^^ b`), Assertion("no", func(*scalar.SV) bool { return false })}
}

// Whether every match of a grammar starts with ^, worked out as far as it
// can tell; ^^ isn't.
func TestAnchors(t *testing.T) {
	for _, c := range anchorGrammars {
		g, err := Compile(c.src, anchorUses()...)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if got := g.searchFor("TOP").anchored; got != c.want {
			t.Errorf("%s: anchored %v, want %v", c.src, got, c.want)
		}
	}
}

// Trying an anchored grammar only where its anchor holds changes nothing:
// each grammar above, searched in texts of a line or several.
func TestAnchorsChangeNothing(t *testing.T) {
	texts := []string{"", "a", "ab", " a", "we are", "- 3 you", "x\nab\nb c", "\nb", "a\n", "a\n\n", "b\na b\n\nbb",
		"aa x", "ba", "(ab)", "x\n(a) b", "We want you", "\n", "\n\na"}
	tried := 0
	for _, c := range anchorGrammars {
		g, err := Compile(c.src, anchorUses()...)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		for _, text := range texts {
			with, without := findBoth(g, text)
			for i, name := range []string{"Find", "FindAll", "FindAll with Overlap", "FindAll with Outermost"} {
				if d := with[i].Diff(without[i]); d != "" {
					t.Errorf("%s.%s(%q): %s", c.src, name, text, d)
				}
			}
			if with[1].AV().Length() > 0 {
				tried++
			}
			for _, pos := range []int{1, 2} {
				if w, wo := searchesFrom(g, text, pos); w != wo {
					t.Errorf("%s.Find(%q, Pos(%d)): %s, without skipping %s", c.src, text, pos, w, wo)
				}
			}
		}
	}
	if tried < 30 {
		t.Fatalf("only %d searches found anything: too few to show anything", tried)
	}
}

// searchesFrom returns what FindAll finds from pos, with and without
// skipping, as text.
func searchesFrom(g *Grammar, text string, pos int) (with, without string) {
	defer func() { skipStarts = true }()
	with = fmt.Sprint(scalar.Value(g.FindAll(text, Pos(pos))).Dump())
	skipStarts = false
	without = fmt.Sprint(scalar.Value(g.FindAll(text, Pos(pos))).Dump())
	return with, without
}

// BenchmarkFindAnchored searches lines of prose for a grammar anchored at
// the start, as jdc-lab reads each line's opening, which can start with
// almost any character.
func BenchmarkFindAnchored(b *testing.B) {
	openings := NewWordList("openings", FoldCase(), LooseSpacing(), WholeWords(), MapOnly())
	if err := openings.AddRules("we offer, what we offer, benefits include => benefits\nyou will, you'll be, the role => duties\napply today, to apply => apply"); err != nil {
		b.Fatal(err)
	}
	g := MustCompile(`grammar Opening { token TOP { ^ <-[\w]>* $<phrase>=[ [ \d+ \s+ ]? $<open>=@openings ] } }`, openings)
	lines := strings.Split(strings.Repeat(`We are looking for an experienced care assistant to join our friendly team.
You will support residents with their daily needs and help them live well.
- Previous experience is desirable but full training will be given.
Salary: £24,500 - £26,000 per annum
Benefits include a pension, free parking and generous holiday.
Apply today with your CV and a short covering letter.
`, 20), "\n")
	b.ReportAllocs()
	for b.Loop() {
		found := 0
		for _, line := range lines {
			if g.Find(line).Defined() {
				found++
			}
		}
		if found != 60 {
			b.Fatalf("found %d", found)
		}
	}
}
