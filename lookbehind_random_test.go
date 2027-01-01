package grammar

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/nukopian/scalar"
)

// lookPattern is a pattern made up for a lookbehind, and the same one for a
// regex with no lookbehind, to say what the lookbehind should find. They
// differ in what only a lookbehind takes any way it can: a list or a regex
// terminal in it is, in the other, an alternation of what it matches.
type lookPattern struct {
	in, alone Node
	src       string
}

// lookGen makes lookPatterns, choosing with next, which gives a number under
// its argument. The rules a pattern calls are added to the two grammars.
type lookGen struct {
	next          func(int) int
	behind, alone *Grammar
	rules         []string // as src has them
	ordered       int      // how many alternations that keep their first match we're in

	text []rune // what alone is matching from, to its end
}

// sees is a lookahead for a character, in the grammar that says what a lookbehind
// should find. Its text stops where the lookbehind looks back from, and a
// lookahead sees past that, so this one looks in g's.
type sees struct {
	g   *lookGen
	r   rune
	neg bool
}

func (n sees) match(_ *state, pos int, c *capList, e env, k cont) bool {
	ok := pos < len(n.g.text) && (n.g.text[pos] == n.r || e.ci && unicode.ToLower(n.g.text[pos]) == n.r)
	return ok != n.neg && k(pos, c)
}

// lookRegexes are regex terminals for gen, each with the same as nodes.
var lookRegexes = func() []func() (string, Node) {
	ab := func() Node { return Class(func(r rune) bool { return r == 'a' || r == 'b' }) }
	return []func() (string, Node){
		func() (string, Node) { return `a|ab`, Alt(Lit("a"), Lit("ab")) },
		func() (string, Node) { return `ab?`, Seq(Lit("a"), Opt(Lit("b"))) },
		func() (string, Node) { return `[ab]+`, Plus(ab()) },
		func() (string, Node) { return `[ab]*?`, Star(ab()) },
		func() (string, Node) { return `(a|b)c?`, Seq(ab(), Opt(Lit("c"))) },
		func() (string, Node) { return `(?:ab|b)+c?`, Seq(Plus(Alt(Lit("ab"), Lit("b"))), Opt(Lit("c"))) },
		func() (string, Node) { return `(?<c>a|b)\k<c>`, Alt(Lit("aa"), Lit("bb")) },
		func() (string, Node) { return `(?<c>a|b)\<c>`, Alt(Lit("aa"), Lit("bb")) },
		func() (string, Node) { return `(?<c>a)+(?<-c>b)`, Seq(Plus(Lit("a")), Lit("b")) },
		func() (string, Node) { return `(a|b)\1?`, Alt(Lit("aa"), Lit("bb"), Lit("a"), Lit("b")) },
		func() (string, Node) { return `(?i)a|bc`, IgnoreCase(Alt(Lit("a"), Lit("bc"))) },
		func() (string, Node) {
			return `(?:a|ab)(?:c|bcd)`, Seq(Alt(Lit("a"), Lit("ab")), Alt(Lit("c"), Lit("bcd")))
		},
	}
}()

// gen is a pattern with no more than depth others round any part of it. kept
// is whether it's in something that keeps its first match, where a list or a
// regex terminal is as it is anywhere.
func (g *lookGen) gen(depth int, kept bool) lookPattern {
	same := func(n Node, s string) lookPattern { return lookPattern{n, n, s} }
	if depth <= 0 || g.next(4) == 0 {
		switch g.next(10) {
		case 9:
			// What a lookahead has in it counts for the order of an alternation's
			// branches, and a sees has nothing, so not where the order matters.
			if g.ordered > 0 {
				return same(Lit("a"), "'a'")
			}
			r := rune('a' + g.next(3))
			if g.next(3) == 0 {
				return lookPattern{NotBefore(Lit(string(r))), sees{g, r, true}, "<!before " + string(r) + ">"}
			}
			return lookPattern{Before(Lit(string(r))), sees{g, r, false}, "<?before " + string(r) + ">"}
		case 0, 1:
			s := []string{"a", "b", "c", "ab", "bc", ""}[g.next(6)]
			return same(Lit(s), "'"+s+"'")
		case 2:
			return same(Class(isWord), `\w`)
		case 3:
			return same(Class(func(r rune) bool { return r == 'a' || r == 'b' }), "<[ab]>")
		case 4, 5:
			set := [][]string{{"a", "ab"}, {"ab", "abc", "b"}, {"b", "bc", "bcd"}, {"a", "a b"}}[g.next(4)]
			l := NewWordList("w")
			var alts []Node
			for _, p := range set {
				l.Add(p)
				alts = append(alts, Lit(p))
			}
			if g.next(3) == 0 {
				n := patterns{l: MustPatternList("p", quoteAll(set)...)}
				if kept {
					return same(n, "@p"+fmt.Sprint(set))
				}
				return lookPattern{n, Alt(alts...), "@p" + fmt.Sprint(set)}
			}
			if kept {
				return same(Words(l), "@w"+fmt.Sprint(set))
			}
			return lookPattern{Words(l), Alt(alts...), "@w" + fmt.Sprint(set)}
		default:
			pattern, n := lookRegexes[g.next(len(lookRegexes))]()
			if kept {
				return same(Re(pattern), "/"+pattern+"/")
			}
			return lookPattern{Re(pattern), n, "/" + pattern + "/"}
		}
	}
	d := depth - 1
	switch g.next(13) {
	case 0, 1, 2, 3:
		var in, al []Node
		var srcs []string
		for range 2 + g.next(2) {
			p := g.gen(d, kept)
			in, al, srcs = append(in, p.in), append(al, p.alone), append(srcs, p.src)
		}
		return lookPattern{Seq(in...), Seq(al...), strings.Join(srcs, " ")}
	case 4, 5:
		var in, al []Node
		var srcs []string
		if kept {
			g.ordered++
			defer func() { g.ordered-- }()
		}
		for range 2 + g.next(2) {
			p := g.gen(d, kept)
			in, al, srcs = append(in, p.in), append(al, p.alone), append(srcs, p.src)
		}
		if g.next(2) == 0 {
			return lookPattern{Alt(in...), Alt(al...), "[" + strings.Join(srcs, " | ") + "]"}
		}
		return lookPattern{First(in...), First(al...), "[" + strings.Join(srcs, " || ") + "]"}
	case 6, 7:
		p := g.gen(d, kept)
		mk, s := Opt, "?"
		switch g.next(5) {
		case 1:
			mk, s = Star, "*"
		case 2:
			mk, s = Plus, "+"
		case 3:
			mk, s = func(n Node) *Quant { return Repeat(n, 1, 2) }, "**1..2"
		case 4:
			mk, s = func(n Node) *Quant { return Repeat(n, 0, 3) }, "**0..3"
		}
		a, b := mk(p.in), mk(p.alone)
		if g.next(3) == 0 {
			a, b, s = a.Frugal(), b.Frugal(), s+"?"
		}
		switch g.next(5) {
		case 0:
			q := g.gen(0, kept)
			a, b, s = a.Sep(q.in), b.Sep(q.alone), s+" % "+q.src
		case 1:
			q := g.gen(0, kept)
			a, b, s = a.SepTrailing(q.in), b.SepTrailing(q.alone), s+" %% "+q.src
		}
		return lookPattern{a, b, "[" + p.src + "]" + s}
	case 8:
		p, q := g.gen(d, kept), g.gen(d, kept)
		return lookPattern{Conj(p.in, q.in), Conj(p.alone, q.alone), "[" + p.src + " & " + q.src + "]"}
	case 9:
		p := g.gen(d, true)
		if g.next(2) == 0 {
			return lookPattern{Ratchet(p.in, true), Ratchet(p.alone, true), "[:r " + p.src + "]"}
		}
		return lookPattern{commit{p.in}, commit{p.alone}, "[" + p.src + "]:"}
	case 10:
		p := g.gen(d, true)
		name := "t" + strconv.Itoa(len(g.rules))
		g.behind.Token(name, p.in)
		g.alone.Token(name, p.alone)
		g.rules = append(g.rules, "token "+name+" { "+p.src+" }")
		return same(Call(name), "<"+name+">")
	case 11:
		p := g.gen(d, kept)
		name := "r" + strconv.Itoa(len(g.rules))
		g.behind.Regex(name, p.in)
		g.alone.Regex(name, p.alone)
		g.rules = append(g.rules, "regex "+name+" { "+p.src+" }")
		return same(Call(name), "<"+name+">")
	default:
		p := g.gen(d, kept)
		if g.next(2) == 0 {
			return lookPattern{Capture(p.in), Capture(p.alone), "(" + p.src + ")"}
		}
		if g.next(2) == 0 {
			return lookPattern{IgnoreCase(p.in), IgnoreCase(p.alone), "[:i " + p.src + "]"}
		}
		return lookPattern{Seq(Named("x", p.in), Backref("x")), Seq(Named("x", p.alone), Backref("x")), "$<x>=[" + p.src + "] $<x>"}
	}
}

func quoteAll(phrases []string) (quoted []string) {
	for _, p := range phrases {
		quoted = append(quoted, "'"+p+"'")
	}
	return quoted
}

// checkLookPattern makes a pattern with next, and checks that a lookbehind with
// it is true after just the stretches of each text that it matches. It returns
// how many places it was true at.
func checkLookPattern(t *testing.T, next func(int) int, texts ...string) (found int) {
	g := &lookGen{next: next, behind: New("B"), alone: New("A")}
	p := g.gen(3, false)
	g.behind.Token("TOP", After(p.in))
	g.alone.Regex("TOP", p.alone)
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(*StepLimitError); !ok { // which some do by design
				panic(fmt.Sprintf("<?after %s> %v: %v", p.src, g.rules, r))
			}
		}
	}()
	for _, text := range texts {
		rs := []rune(text)
		for end := range len(rs) + 1 {
			want := false
			for start := 0; start <= end && !want; start++ {
				g.text = rs[start:]
				want = g.alone.Parse(string(rs[start:end])).Defined()
			}
			if want {
				found++
			}
			got := g.behind.Subparse(text, Pos(end)).Defined()
			_, err := g.behind.SubparseErr(text, Pos(end))
			var unbounded, slowly bool
			withoutFastPaths(func() { slowly = g.behind.Subparse(text, Pos(end)).Defined() })
			withoutBounds(func() { unbounded = g.behind.Subparse(text, Pos(end)).Defined() })
			if got != want || unbounded != want || slowly != want || (err == nil) != want {
				t.Errorf("<?after %s> %v at %d in %q: %t, trying every start %t, with no fast paths %t, SubparseErr %v, want %t", p.src, g.rules, end, text, got, unbounded, slowly, err, want)
				return found
			}
		}
	}
	return found
}

// lookSteps lowers StepLimit for patterns made up at random, some of which are
// slow by design, until the test is done. It raises scalar.RegexTimeout, which
// goes by the clock: on a busy computer, a regex that takes less than a
// millisecond can be left waiting for longer than the usual 100.
func lookSteps(t testing.TB) {
	steps, timeout := StepLimit, scalar.RegexTimeout
	StepLimit, scalar.RegexTimeout = 200_000, 10*time.Second
	t.Cleanup(func() { StepLimit, scalar.RegexTimeout = steps, timeout })
}

// A lookbehind finds what its pattern matches, however its pieces are put
// together: the tests beside this one have the pieces somebody thought of.
func TestLookbehindAtRandom(t *testing.T) {
	lookSteps(t)
	patterns, found := 12_000, 0
	if testing.Short() {
		patterns = 3_000
	}
	for i := range patterns {
		r := rand.New(rand.NewPCG(2026, uint64(i)))
		found += checkLookPattern(t, r.IntN, "abcd", "aabbc", "ababcb", "a bca", "ABcab")
	}
	if found < 5*patterns {
		t.Errorf("true at only %d places, for %d patterns", found, patterns)
	}
}

// FuzzLookbehind is TestLookbehindAtRandom with patterns and texts that the
// fuzzer makes up: each byte of choices is one that gen makes.
func FuzzLookbehind(f *testing.F) {
	lookSteps(f)
	for i := range 20 {
		r := rand.New(rand.NewPCG(7, uint64(i)))
		choices := make([]byte, 40)
		for j := range choices {
			choices[j] = byte(r.IntN(256))
		}
		f.Add(choices, []string{"abcd", "aabbc", "a bca"}[i%3])
	}
	f.Fuzz(func(t *testing.T, choices []byte, text string) {
		if len(choices) > 200 || utf8.RuneCountInString(text) > 10 || !utf8.ValidString(text) || nfc(text) != text {
			t.Skip()
		}
		checkLookPattern(t, func(n int) int {
			if len(choices) == 0 {
				return 0
			}
			c := int(choices[0]) % n
			choices = choices[1:]
			return c
		}, text)
	})
}

// promises makes up patterns, with everything in them that has given a lookbehind
// trouble, to check what the reference says of a lookbehind: that what it calls,
// and a lookahead in it, are as they are anywhere else.
type promises struct{ *rand.Rand }

const promisedRules = `; token u { a <?before b> | a b }; regex v { b c? | \w+ }; token v2 { <v> }; ` +
	`proto token p {*}; token p:sym<a> { a+ }; token p:sym<b> { a b } }`

func promisedLists() []Use {
	return []Use{NewWordList("w").Add("a").Add("ab").Add("ab c"), MustPatternList("l", `a`, `a b`, `\w+ <?before c>`)}
}

func (r promises) pick(s ...string) string { return s[r.IntN(len(s))] }

// piece is a pattern with no more than depth others round any part of it, and
// ahead a lookahead.
func (r promises) piece(depth int) string {
	if depth <= 0 || r.IntN(4) == 0 {
		return r.pick(`a`, `b`, `c`, `\w`, `.`, `'ab'`, `<[ab]>`, `@w`, `<@l>`, `<u>`, `<v>`, `<v2>`, `<p>`, `{}`, `<.ws>`, `.*? c`, `\w+? b`, `\w+`, `\w+: b`)
	}
	d := depth - 1
	switch r.IntN(10) {
	case 0, 1, 2:
		return r.piece(d) + " " + r.piece(d)
	case 3, 4:
		return "[ " + r.piece(d) + r.pick(" | ", " | ", " || ") + r.piece(d) + " ]"
	case 5, 6:
		return "[ " + r.piece(d) + " ]" + r.pick("?", "*", "+", "+?", "*?", " ** 0..2", " ** 1..2", "+ % ' '")
	case 7:
		in := r.piece(d)
		return r.pick("[ :r "+in+" ]", "[ :!r "+in+" ]", "[ :i "+in+" ]", "( "+in+" )", "$<x>=[ "+in+" ]")
	default:
		return r.ahead(d)
	}
}

func (r promises) ahead(depth int) string {
	return r.pick("<?before ", "<!before ") + r.piece(depth) + " >"
}

func (r promises) text() string {
	var b strings.Builder
	for range 1 + r.IntN(6) {
		b.WriteString(r.pick("a", "b", "c", "a", "b", " "))
	}
	return b.String()
}

// A lookahead in a lookbehind is true just where it is with no lookbehind round it,
// whatever's in it.
func TestLookbehindLookaheadAtRandom(t *testing.T) {
	r := promises{rand.New(rand.NewPCG(66, 19))}
	held := [2]int{}
	for range 4000 {
		look := r.ahead(3)
		kind := r.pick("token", "regex")
		grammar := func(top string) *Grammar {
			return MustCompile(`grammar G { `+kind+` TOP { `+top+` }`+promisedRules, promisedLists()...)
		}
		alone, after, notAfter := grammar(`'x' `+look), grammar(`<?after 'x' `+look+` >`), grammar(`<!after 'x' `+look+` >`)
		for range 4 {
			text := "x" + r.text()
			want := alone.SubparseNative(text).Defined()
			if got := after.SubparseNative(text, Pos(1)).Defined(); got != want {
				t.Fatalf("%s, in %q: <?after 'x' %s > is %t, and 'x' %s is %t", kind, text, look, got, look, want)
			}
			if got := notAfter.SubparseNative(text, Pos(1)).Defined(); got == want {
				t.Fatalf("%s, in %q: <!after 'x' %s > is %t, and 'x' %s is too", kind, text, look, got, look)
			}
			held[map[bool]int{true: 1}[want]]++
		}
	}
	if min(held[0], held[1]) < 3000 {
		t.Errorf("true and false %v times: too few of one", held)
	}
}

// A lookbehind that calls a token is true just after what the token takes, but for
// a few: where a branch or a repeat that the token would try first, and give up,
// has less text to take before the place, and matches there. As \d+ [ ' to ' \d+ ]?
// <?before ' to 5'> does before the end of "40 to 50", with | \d+ ' to' after it.
func TestLookbehindTokenAtRandom(t *testing.T) {
	r := promises{rand.New(rand.NewPCG(66, 20))}
	matched, missed := 0, []string{}
	for range 8000 {
		body := r.piece(2) + r.pick(" | ", " | ", " || ") + r.piece(2) + " " + r.piece(1)
		rules := `; token t { ` + body + ` }` + promisedRules
		whole := MustCompile(`grammar G { token TOP { <t> }`+rules, promisedLists()...)
		behind := MustCompile(`grammar G { token TOP { <?after ^ <t>> }`+rules, promisedLists()...)
		for range 4 {
			text := r.text()
			m := whole.SubparseNative(text)
			if !m.Defined() {
				continue
			}
			matched++
			if !behind.SubparseNative(text, Pos(m.To())).Defined() {
				missed = append(missed, fmt.Sprintf("%s in %q, at %d", body, text, m.To()))
			}
		}
	}
	if matched < 15000 {
		t.Errorf("only %d matched", matched)
	}
	if len(missed) > 2 { // each wrong order of the branches that's been tried gave more
		t.Errorf("%d of %d missed, more than the few that stopping at the place gives:\n%s", len(missed), matched, strings.Join(missed, "\n"))
	}
}
