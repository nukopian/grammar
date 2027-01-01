package grammar

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// ordered checks a pay range's minimum is at most its maximum.
func ordered(m *scalar.SV) bool { return m.At("min.~").Int() <= m.At("max.~").Int() }

// The builder's Assert and AssertNot match as <?{ }> and <!{ }> do.
func TestAssertBuilder(t *testing.T) {
	range_ := func(check Node) *Grammar {
		return New("Range").
			Token("TOP", Seq(Alias("min", "num"), Lit("-"), Alias("max", "num"), check)).
			Token("num", Plus(Class(isDigit)))
	}
	for _, c := range []struct {
		g    *Grammar
		in   string
		want bool
	}{
		{range_(Assert("ordered", ordered)), "5-12", true},
		{range_(Assert("ordered", ordered)), "12-5", false},
		{range_(AssertNot("ordered", ordered)), "5-12", false},
		{range_(AssertNot("ordered", ordered)), "12-5", true},
	} {
		if got := c.g.Parse(c.in).Defined(); got != c.want {
			t.Errorf("%q: matched %v, want %v", c.in, got, c.want)
		}
	}
}

// Code assertions' mistakes are compile errors that say what to do.
func TestAssertCompileErrors(t *testing.T) {
	check := Assertion("ordered", ordered)
	for _, c := range []struct{ src, want string }{
		{`grammar G { token TOP { <?{ missing($/) }> } }`,
			`line 1, column 25: there's no function missing for <?{ missing($/) }>: pass grammar.Assertion("missing", fn) to Compile`},
		{`grammar G { token TOP { <!{ $<min> <= $<max> }> } }`,
			`line 1, column 29: a code assertion here can only call a Go function with the match, as <?{ name($/) }>`},
		{`grammar G { token TOP { <?{ ordered() }> } }`, `column 29: a code assertion here can only call`},
		{`grammar G { token TOP { <?{ ordered($/); }> } }`, `column 29: a code assertion here can only call`},
		{`grammar G { token TOP { <?{ ordered($/) } } }`, `column 43: expected >`},
	} {
		_, err := Compile(c.src, check)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s:\n got %v\nwant %s", c.src, err, c.want)
		}
	}
	// Spaces are allowed where Raku allows them.
	if _, err := Compile(`grammar G { token TOP { <?{ordered( $/ )}> <!{  ordered($/)  }> } }`, check); err != nil {
		t.Error(err)
	}
}

// The match an assertion is given is read-only, so it can't change the
// match the parse returns, which shares its captures.
func TestAssertReadOnly(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <num> <?{ meddle($/) }> }; token num { \d+ } }`,
		Assertion("meddle", func(m *scalar.SV) (ok bool) {
			defer func() {
				if recover() == nil {
					t.Error("the match so far could be written")
				}
				ok = true
			}()
			m.At("num.~").Set("changed")
			return true
		}))
	// With actions and without, as the match so far is made differently:
	// a copy of what the result shares, or built for the assertion alone.
	acts := Actions(map[string]func(*scalar.SV) any{"num": func(m *scalar.SV) any { return 1 }})
	for _, opts := range [][]Option{nil, {acts}} {
		m := g.Parse("12", opts...)
		if m.At("num.~").Str() != "12" {
			t.Errorf("num is %q", m.At("num.~").Str())
		}
		// The result is the caller's to change, as ever.
		m.At("num").Set(scalar.Hash("mine", 1))
		if m.At("num.mine").Int() != 1 {
			t.Error("the result is read-only")
		}
	}
}

// An action runs once for each match, however often assertions read it,
// and the result has the value it made.
func TestAssertActionsOnce(t *testing.T) {
	calls := 0
	acts := map[string]func(*scalar.SV) any{"num": func(m *scalar.SV) any {
		calls++
		return m.At("~").Int() * 10
	}}
	g := MustCompile(`grammar G { token TOP { <num> <?{ a($/) }> <?{ a($/) }> '-' <?{ a($/) }> }; token num { \d+ } }`,
		Assertion("a", func(m *scalar.SV) bool { return m.At("num.made").Int() == 120 }))
	m := g.Parse("12-", Actions(acts))
	if !m.Defined() || m.At("num.made").Int() != 120 || calls != 1 {
		t.Errorf("match %v, num.made %v, %d calls", m.Defined(), m.At("num.made"), calls)
	}
}

// An assertion that names the captures it reads is given those, with the
// match's text and position: one that hasn't matched is undef, or an empty
// array where it can capture more than once, and what's below them reads
// as ever. With actions as well, and in the builder's Assert.
func TestAssertReads(t *testing.T) {
	src := `grammar Pay {
    token TOP { <cur>? <min=num> [ '-' <cur>? <max=num> ]? <period>? <?{ pay($/) }> }
    token cur { '£' }
    token num { \d+ }
    token period { ' ph' }
}`
	var seen []string
	pay := func(m *scalar.SV) bool {
		seen = append(seen, fmt.Sprintf("%s %d-%d cur %d period %v %v",
			m.At("~").Str(), m.At("from").Int(), m.At("to").Int(),
			len(m.At("cur").AV().Items()), m.At("period").Defined(), m.At("period.missing").Defined()))
		return len(m.At("cur").AV().Items()) > 0 || m.At("period").Defined()
	}
	acts := Actions(map[string]func(*scalar.SV) any{"num": func(m *scalar.SV) any { return 1 }})
	var want []string
	for _, opts := range [][]Option{nil, {acts}} {
		for _, reads := range [][]string{nil, {"cur", "period"}} {
			seen = nil
			g := MustCompile(src, Assertion("pay", pay, reads...))
			all := g.FindAll("5-12 and £5-£12, 12 ph", opts...)
			if all.Length() != 2 {
				t.Errorf("reads %v: %d matches", reads, all.Length())
			}
			if want == nil {
				want = seen
			} else if !slices.Equal(seen, want) {
				t.Errorf("reads %v, actions %v: the assertion saw\n%s\nwant\n%s", reads, opts != nil,
					strings.Join(seen, "\n"), strings.Join(want, "\n"))
			}
		}
	}
	b := New("Range").
		Token("TOP", Seq(Alias("min", "num"), Lit("-"), Alias("max", "num"), Assert("ordered", ordered, "min", "max"))).
		Token("num", Plus(Class(isDigit)))
	if !b.Parse("5-12").Defined() || b.Parse("12-5").Defined() {
		t.Error("Assert with reads")
	}
}

// The match so far has no made value of its own, as its rule hasn't
// finished, and reads it as undef whether the assertion names its reads
// or not: made isn't a capture to name.
func TestAssertReadsMade(t *testing.T) {
	for _, reads := range [][]string{nil, {"n"}} {
		g := MustCompile(`grammar G { token TOP { <n=num> <?{ unmade($/) }> }; token num { \d+ } }`,
			Assertion("unmade", func(m *scalar.SV) bool { return !m.At("made").Defined() }, reads...))
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("reads %v: %v", reads, r)
				}
			}()
			if !g.Parse("12").Defined() {
				t.Errorf("reads %v: no match", reads)
			}
		}()
	}
}

// Reading a capture an assertion doesn't name panics, saying which
// assertion and what it names, and so does writing to the match.
func TestAssertReadsUnnamed(t *testing.T) {
	for _, c := range []struct {
		fn   func(*scalar.SV) bool
		want string
	}{
		{func(m *scalar.SV) bool { return m.At("max").Defined() },
			"grammar: ordered($/) reads a capture it doesn't name (it names min): scalar: Attempt to access disallowed key 'max' in a restricted hash"},
		{func(m *scalar.SV) bool { m.At("min").Set(1); return true }, "Modification of a read-only value attempted"},
	} {
		g := MustCompile(`grammar Range { token TOP { <min=num> '-' <max=num> <?{ ordered($/) }> }; token num { \d+ } }`,
			Assertion("ordered", c.fn, "min"))
		func() {
			defer func() {
				if r := fmt.Sprint(recover()); !strings.Contains(r, c.want) {
					t.Errorf("panicked with %s\nwant %s", r, c.want)
				}
			}()
			g.Parse("5-12")
		}()
	}
}

// Naming the captures an assertion reads changes no match or failure
// report: checked over the Raku cases, with each named and with none.
func TestNamedReadsChangeNothing(t *testing.T) {
	compared := 0
	for _, c := range rakuCases {
		if c.Reads == nil {
			continue
		}
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		for _, in := range c.Inputs {
			for _, text := range []string{in, "xx " + in + " ;" + in} {
				with := results(g, text)
				var without []string
				withoutNamedReads(func() { without = results(g, text) })
				if !slices.Equal(with, without) {
					t.Errorf("%s on %q: naming reads changed\n%s\nto\n%s", c.Src, text,
						strings.Join(without, "\n"), strings.Join(with, "\n"))
				}
				compared++
			}
		}
	}
	if compared == 0 {
		t.Fatal("nothing compared")
	}
}

// withoutNamedReads runs f building every capture for every assertion,
// and turns naming back on, even if f panics.
func withoutNamedReads(f func()) {
	defer func() { namedReads = true }()
	namedReads = false
	f()
}

// A native assertion does as a scalar one does: over every Raku case with
// an assertion, each function is shown the same matches, in the same order,
// with the same values, and everything the grammar gives is the same, with
// no actions, and with scalar and native ones, whichever way it's called.
func TestNativeAssertionsAgree(t *testing.T) {
	compared, shown, made := 0, 0, 0
	for _, c := range rakuCases {
		if c.Checks == nil && c.With == nil {
			continue
		}
		var seen []string
		see := func(match string, args ...string) {
			seen = append(seen, match+strings.Join(args, "|"))
		}
		scalars, natives := caseUses(c.Lists, c.Patterns), caseUses(c.Lists, c.Patterns)
		for name, fn := range c.Checks {
			scalars = append(scalars, Assertion(name, func(m *scalar.SV) bool { see(m.Dump()); return fn(m) }))
			natives = append(natives, Assertion(name, func(m Match) bool { see(nativeDump(m)); return fn(m.Scalar()) }))
		}
		for name, fn := range c.With {
			scalars = append(scalars, Assertion(name, func(m *scalar.SV, args ...*scalar.SV) bool {
				var texts []string
				for _, a := range args {
					texts = append(texts, a.Str())
				}
				see(m.Dump(), texts...)
				return fn(m, args...)
			}))
			natives = append(natives, Assertion(name, func(m Match, args ...string) bool {
				see(nativeDump(m), args...)
				var svs []*scalar.SV
				for _, a := range args {
					svs = append(svs, scalar.Value(a))
				}
				return fn(m.Scalar(), svs...)
			}))
		}
		g, h := MustCompile(c.Src, scalars...), MustCompile(c.Src, natives...)

		calls := 0
		scalarActs, nativeActs := map[string]func(*scalar.SV) any{}, map[string]func(Match) any{}
		for _, name := range g.ruleNames() {
			scalarActs[name] = func(m *scalar.SV) any { calls++; return name + m.At("~").Str() }
			nativeActs[name] = func(m Match) any { calls++; return name + m.Text() }
		}
		for _, in := range c.Inputs {
			for _, text := range []string{in, "xx " + in + " ;" + in} {
				if a, b := results(g, text), results(h, text); !slices.Equal(a, b) {
					t.Fatalf("%s on %q:\n scalar: %s\n native: %s", c.Src, text, a, b)
				}
				var want string
				for i, try := range []struct {
					g    *Grammar
					acts any
					via  func(*Grammar, string, ...Option) string
				}{
					{g, scalarActs, findAllDump}, {h, scalarActs, findAllDump}, {h, nativeActs, findAllDump}, {g, nativeActs, findAllDump},
					{h, scalarActs, findAllNativeDump}, {h, nativeActs, findAllNativeDump}, {g, nativeActs, findAllNativeDump}, {g, scalarActs, findAllNativeDump},
				} {
					seen, calls = nil, 0
					got := try.via(try.g, text, Actions(try.acts))
					got += strings.Join(seen, "\n") + fmt.Sprint(calls)
					if i == 0 {
						want = got
						shown += len(seen)
						made += strings.Count(strings.Join(seen, ""), "made =>")
					} else if got != want {
						t.Fatalf("%s on %q, way %d:\n got: %s\n want: %s", c.Src, text, i, got, want)
					}
					compared++
				}
			}
		}
	}
	t.Logf("%d compared, %d matches shown, with %d made values", compared, shown, made)
	if compared < 200 || shown < 50 || made < 50 {
		t.Error("too few compared")
	}
}

func findAllDump(g *Grammar, text string, opts ...Option) string {
	var b strings.Builder
	for _, m := range g.FindAll(text, opts...).All() {
		b.WriteString(m.Dump())
	}
	return b.String()
}

func findAllNativeDump(g *Grammar, text string, opts ...Option) string {
	var b strings.Builder
	for _, m := range g.FindAllNative(text, opts...) {
		b.WriteString(nativeDump(m))
	}
	return b.String()
}

// The builder's native assertions match as its scalar ones do.
func TestAssertNativeBuilder(t *testing.T) {
	ordered := func(m Match) bool { return m.Get("min").Text() <= m.Get("max").Text() }
	under := func(m Match, args ...string) bool { return m.Get("max").Text() < args[0] }
	for _, c := range []struct {
		check Node
		in    string
		want  bool
	}{
		{Assert("ordered", ordered), "5-7", true}, {Assert("ordered", ordered), "7-5", false},
		{AssertNot("ordered", ordered), "5-7", false}, {AssertNot("ordered", ordered), "7-5", true},
		{AssertWith("under", under, 6), "7-5", true}, {AssertWith("under", under, 6), "5-7", false},
		{AssertNotWith("under", under, "6"), "7-5", false}, {AssertNotWith("under", under, "6"), "5-7", true},
	} {
		g := New("Range").
			Token("TOP", Seq(Alias("min", "num"), Lit("-"), Alias("max", "num"), c.check)).
			Token("num", Plus(Class(isDigit)))
		if got := g.Parse(c.in).Defined(); got != c.want {
			t.Errorf("%s on %q: matched %v, want %v", describe(c.check, false), c.in, got, c.want)
		}
	}
}

// Values given to a native assertion are text, and "" where there's none;
// and one that takes only the match can't be given any.
func TestAssertNativeValues(t *testing.T) {
	var got []string
	g := MustCompile(`grammar G { token TOP { <n('x', 24)> }; token n($a, $b, $c?) { (\w) <k>? <?{ see($/, $a, $b, $c, $0, $<k>) }> }; token k { '!' } }`,
		Assertion("see", func(_ Match, args ...string) bool { got = args; return true }))
	if g.Parse("q"); !slices.Equal(got, []string{"x", "24", "", "q", ""}) {
		t.Errorf("args %q", got)
	}
	_, err := Compile(`grammar G { token TOP { a <?{ f($/, 1) }> } }`, Assertion("f", func(Match) bool { return true }))
	if err == nil || !strings.Contains(err.Error(), "f takes only the match") {
		t.Errorf("error %v", err)
	}
}

// A failed assertion is reported as the grammar writes it.
func TestAssertParseErr(t *testing.T) {
	g := MustCompile(`grammar Range { token TOP { <min=num> '-' <max=num> <?{ ordered($/) }> }; token num { \d+ } }`,
		Assertion("ordered", ordered))
	_, err := g.ParseErr("12-5")
	var pe *ParseError
	want := `grammar Range: line 1, column 5: expected <?{ ordered($/) }>, found end of text`
	if !errors.As(err, &pe) || err.Error() != want {
		t.Errorf("got %v\nwant %s", err, want)
	}
}

// BenchmarkAssert searches lines of the kind job postings state facts in
// with a pay grammar whose figures are pay only with a currency or a
// period, checked by a code assertion, as jdc-lab's is: most figures in
// such lines are something else, so the check is reached and fails often.
func BenchmarkAssert(b *testing.B) { benchmarkAssert(b, payAssertion()) }

// BenchmarkAssertReads is BenchmarkAssert with the assertion naming the
// captures it reads.
func BenchmarkAssertReads(b *testing.B) { benchmarkAssert(b, payAssertion("cur", "period")) }

// ownCheck and ownValues are a program's own types of function.
type (
	ownCheck  func(Match) bool
	ownValues func(*scalar.SV, ...*scalar.SV) bool
)

// TestAssertionKinds: Assertion and the four for a grammar built in Go take each kind
// of function that fits, a program's own types of it included, and what they refuse
// is refused as they're called, saying why.
func TestAssertionKinds(t *testing.T) {
	scalars := func(m *scalar.SV) bool { return m.At("d.~").Str() == "5" }
	natives := func(m Match) bool { return m.Get("d").Text() == "5" }
	scalarValues := func(m *scalar.SV, args ...*scalar.SV) bool {
		return m.At("d.~").Str() == "5" && (len(args) == 0 || args[0].Str() == "x")
	}
	nativeValues := func(m Match, args ...string) bool {
		return m.Get("d").Text() == "5" && (len(args) == 0 || args[0] == "x")
	}
	d := Alias("d", "digit")
	for what, c := range map[string]struct {
		use      Use
		yes, not Node
		values   bool
	}{
		"scalar":            {Assertion("f", scalars), Assert("f", scalars), AssertNot("f", scalars), false},
		"scalar, reads":     {Assertion("f", scalars, "d"), Assert("f", scalars, "d"), AssertNot("f", scalars, "d"), false},
		"native":            {Assertion("f", natives), Assert("f", natives), AssertNot("f", natives), false},
		"native, its own":   {Assertion("f", ownCheck(natives)), Assert("f", ownCheck(natives)), AssertNot("f", ownCheck(natives)), false},
		"values":            {Assertion("f", scalarValues), AssertWith("f", scalarValues, "x"), AssertNotWith("f", scalarValues, "x"), true},
		"values, its own":   {Assertion("f", ownValues(scalarValues)), AssertWith("f", ownValues(scalarValues), "x"), AssertNotWith("f", ownValues(scalarValues), "x"), true},
		"native and values": {Assertion("f", nativeValues), AssertWith("f", nativeValues, "x"), AssertNotWith("f", nativeValues, "x"), true},
	} {
		grammars := map[string]bool{"<?{ f($/) }>": true, "<!{ f($/) }>": false}
		if c.values {
			grammars["<?{ f($/, 'x') }>"], grammars["<!{ f($/, 'x') }>"], grammars["<?{ f($/, 'y') }>"] = true, false, false
		}
		for body, want := range grammars {
			g := MustCompile("grammar G { token TOP { <d=digit> "+body+" } }", c.use)
			if got := g.Parse("5").Bool(); got != want {
				t.Errorf("%s: %s gives %t", what, body, got)
			}
			if got := g.ParseNative("5").Defined(); got != want {
				t.Errorf("%s: %s gives %t, natively", what, body, got)
			}
		}
		for node, want := range map[*Node]bool{&c.yes: true, &c.not: false} {
			if got := New("G").Token("TOP", Seq(d, *node)).Parse("5").Bool(); got != want {
				t.Errorf("%s: %s gives %t", what, describe(*node, false), got)
			}
		}
	}
	// Naming no captures, and not leaving the names out, is to say that it reads none.
	func() {
		defer func() {
			if r := fmt.Sprint(recover()); !strings.Contains(r, "reads a capture it doesn't name") {
				t.Errorf("reading a capture when none is named: %q", r)
			}
		}()
		New("G").Token("TOP", Seq(d, Assert("f", scalars, []string{}...))).Parse("5")
	}()
	for want, call := range map[string]func(){
		`Assertion("f", …) names the captures`:        func() { Assertion("f", natives, "d") },
		`Assertion("g", …) names the captures`:        func() { Assertion("g", scalarValues, "d") },
		`Assert("f", …) names the captures`:           func() { Assert("f", natives, "d") },
		`AssertNot("f", …) names the captures`:        func() { AssertNot("f", natives, "d") },
		`Assertion("f", …) was given a nil function`:  func() { Assertion[func(Match) bool]("f", nil) },
		`AssertWith("f", …) was given a nil function`: func() { AssertWith[ownValues]("f", nil) },
	} {
		func() {
			defer func() {
				if r := fmt.Sprint(recover()); !strings.Contains(r, want) {
					t.Errorf("panic %q, not %s", r, want)
				}
			}()
			call()
		}()
	}
}

// BenchmarkAssertNative is BenchmarkAssert with a native assertion.
func BenchmarkAssertNative(b *testing.B) {
	benchmarkAssert(b, Assertion("pay", func(m Match) bool {
		return m.Get("cur").Defined() || m.Get("period").Defined()
	}))
}

func payAssertion(reads ...string) Use {
	return Assertion("pay", func(m *scalar.SV) bool {
		return len(m.At("cur").AV().Items()) > 0 || m.At("period").Defined()
	}, reads...)
}

func benchmarkAssert(b *testing.B, pay Use) {
	g := MustCompile(`grammar Pay {
    token TOP    { <cur>? \s? <min=num> [ <.sep> <cur>? \s? <max=num> ]? <period>? <?{ pay($/) }> }
    token cur    { '£' | '$' | '€' }
    token num    { \d+ [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | :i to ] \s* }
    token period { \s* :i [ 'p.a.' | per \s+ annum | per \s+ hour | ph | pa ] >> }
}`, pay)
	text := strings.Repeat("Ref 225682916. Hours: 37.5 per week, 8 - 4, Mon-Fri. 2 - 3 years' experience. ", 20) +
		"Salary: £45,000 - £55,000 p.a. and 12.50 ph at weekends."
	for b.Loop() {
		if n := g.FindAll(text, Outermost()).Length(); n != 2 {
			b.Fatalf("%d matches", n)
		}
	}
}

// A rule or group marks where it started only for an assertion of its
// own: one inside a lookaround is the lookaround's, which marks itself, as
// is one inside a group or a called rule.
func TestAssertMarks(t *testing.T) {
	yes := Assertion("yes", func(*scalar.SV) bool { return true })
	g := MustCompile(`grammar G {
    token TOP  { <look> <group> <own> }
    token look { <?before <?{ yes($/) }>> \w }
    token group { ( \w <?{ yes($/) }> ) }
    token own  { \w <?{ yes($/) }> }
}`, yes)
	for rule, want := range map[string]bool{"TOP": false, "look": false, "group": false, "own": true} {
		if got := g.lookup(rule).code; got != want {
			t.Errorf("%s marks where it started: %v, want %v", rule, got, want)
		}
	}
	if !g.Parse("abc").Defined() {
		t.Error("no match")
	}
}
