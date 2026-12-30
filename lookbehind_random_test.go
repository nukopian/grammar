package grammar

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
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
// slow by design, until the test is done.
func lookSteps(t testing.TB) {
	was := StepLimit
	StepLimit = 200_000
	t.Cleanup(func() { StepLimit = was })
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
