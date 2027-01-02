package grammar

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/nukopian/scalar"
)

// What a mistake with a parameter, an argument or a variable says. That
// the rest match as Raku's do is in rakuCases.
func TestParamErrors(t *testing.T) {
	atMost := Assertion("atMost", func(*scalar.SV) bool { return true })
	const notReady = "isn't ready to use here, as in Raku: put {} between its capture and here"
	for _, c := range []struct{ src, want string }{
		// Calls, checked when the grammar compiles.
		{`token TOP { <a> }; token a($c) { $c }`, "rule TOP calls <a> with 0 arguments, but it takes 1"},
		{`token TOP { <a('x', 'y', 1)> }; token a($c, $d?) { $c }`, "rule TOP calls <a> with 3 arguments, but it takes 1 to 2"},
		{`token TOP { <a('x')> }; token a { x }`, "rule TOP calls <a> with 1 argument, but it takes none"},
		{`token TOP { <a('x', 2)> }; token a($c?) { x }`, "rule TOP calls <a> with 2 arguments, but it takes up to 1"},
		{`token TOP { <alpha('x')> }`, "rule TOP calls <alpha> with 1 argument, but it takes none"},
		{`token TOP { <+a> }; token a($c) { $c }`, "rule TOP calls <a> with 0 arguments, but it takes 1"},
		{`token TOP { <b('x')> }`, "rule TOP calls <b>, which doesn't exist"},
		{`token TOP { <p('x')> }; proto token p {*}; token p:sym<a> { a }`, "it's a proto, and Raku doesn't pass a proto's arguments on"},
		// Protos.
		{`token TOP { <p> }; proto token p($c) {*}`, "a proto can't take parameters"},
		{`token TOP { <p> }; proto token p {*}; token p:sym<a>($c) { a }`, "p:sym<a> can't take parameters"},
		// Variables.
		{`token TOP { $c }`, "line 1, column 25: $c isn't declared"},
		{`token TOP { "a$c" }`, "$c isn't declared"},
		{`token TOP { <a('x')> $c }; token a($c) { $c }`, "$c isn't declared"},
		{`token a($c) { $c }; token TOP { $c }`, "$c isn't declared"},
		// Parameters.
		{`token TOP { x }; token a($c, $c) { $c }`, "$c is declared twice"},
		{`token TOP { x }; token a($c?, $d) { $c }`, "$d must come before the parameters that can be left out"},
		{`token TOP { x }; token a(:$c) { $c }`, "a parameter here is $name"},
		{`token TOP { x }; token a(Str $c) { $c }`, "a parameter here is $name"},
		{`token TOP { x }; token a(@c) { x }`, "a parameter here is $name"},
		{`token TOP { x }; token a($c where 1) { x }`, "a parameter here is $name"},
		{`token TOP { x }; token a($c = $d, $d = 1) { x }`, "$d isn't declared"},
		{`token TOP { x }; token a($c = $<q>) { x }`, "$<q> can't be a default"},
		// Values.
		{`token TOP { <a(x)> }; token a($c) { $c }`, "a value here is a string, a number, a variable"},
		{`token TOP { <a($)> }; token a($c) { $c }`, "a value here is a string, a number, a variable"},
		{`token TOP { <a('x' ~ 'y')> }; token a($c) { $c }`, "expected , or ) after an argument"},
		{`token TOP { <a(1..2)> }; token a($c) { $c }`, "a number here is a whole one or a decimal"},
		{`token TOP { <a(1e3)> }; token a($c) { $c }`, "a number here is a whole one or a decimal"},
		{`token TOP { <a(99999999999999999999)> }; token a($c) { $c }`, "too large a number: quote it"},
		{`token TOP { <a(0.12345678901234567)> }; token a($c) { $c }`, "too many digits: quote it"},
		{`token TOP { <a('x'`, "expected , or ) after an argument"},
		{`token TOP { <a(`, "a value here is a string"},
		// Strings.
		{`token a($c) { "$c[0]" }; token TOP { x }`, `Raku reads [ after $c in a string as part of it: put a \ before it`},
		{`token a($c) { "$c<b>" }; token TOP { x }`, "Raku reads < after $c"},
		{`token a($c) { "$c.uc()" }; token TOP { x }`, "Raku reads . after $c"},
		{`token TOP { x "$/" }`, "$/ in a string isn't supported"},
		// Captures: {} first, as Raku needs.
		{`token TOP { <q> \w <a($<q>)> }; token q { \W }; token a($c) { $c }`, "in TOP: $<q> " + notReady},
		{`token TOP { (\W) \w "$0" }`, "$0 " + notReady},
		{`token TOP { {} <q> \w "$<q>" }; token q { \W }`, notReady},
		{`token TOP { <q> [ {} ]? "$<q>" }; token q { \W }`, notReady},
		{`token TOP { [ <q> {} | <q> ] "$<q>" }; token q { \W }`, notReady},
		{`token TOP { "$<q>" }`, "$<q> isn't captured before it's used"},
		{`token TOP { "$5" }`, "$5 isn't captured before it's used"},
		{`token TOP { <q>+ "$<q>" }; token q { \W }`, "$<q> " + notReady},
		{`token TOP { [ {} <q> "$<q>" ]+ }; token q { \W }`, "$<q> " + notReady},
		{`token TOP { [ "$<q>" {} ]+ <q> }; token q { \W }`, "$<q> isn't captured before it's used"},
		{`token TOP { <q> {} [ "$<q>" <q> ]+ }; token q { \W }`, "$<q> " + notReady},   // on the second time round
		{`token TOP { <q>+ % [ ',' {} ] "$<q>" }; token q { \W }`, "$<q> " + notReady}, // the last has no {} after it
		{`token TOP { <q> ( "$<q>" ) }; token q { \W }`, "put {} between its capture and the ( … )"},
		{`token TOP { <q> {} ( {} "$<q>" ) }; token q { \W }`, "isn't there after a {} or an assertion"},
		{`token TOP { <q> {} ( [ 'a' {} | 'b' ] "$<q>" ) }; token q { \W }`, "isn't there after a {} or an assertion"},
		{`token TOP { <q> {} ( [ "$<q>" 'a' {} ]+ ) }; token q { \W }`, "isn't there after a {} or an assertion"},
		{`token TOP { <q> {} ( ( {} ) "$<q>" ) }; token q { \W }`, "isn't there after a {} or an assertion"},
		{`token TOP { <q> {} ( "$<q>" <q> ) }; token q { \W }`, "and in it too: give one another name"},
		{`token TOP { <q> <?before "$<q>" > . }; token q { \W }`, "put {} between its capture and the ( … ) or lookaround"},
		{`token TOP { <q> {} ( 'a' {} ) "$<q>" }; token q { \W }`, "put another {} before here"},
		{`token TOP { <q> {} ( <?{ atMost($/) }> . ) "$<q>" }; token q { \W }`, "put another {} before here"},
		{`token TOP { <q> {} 'a'+ % ( ',' {} ) "$<q>" }; token q { \W }`, "put another {} before here"},
		{`token TOP { <q> {} <!before 'a' {} > "$<q>" }; token q { \W }`, "put another {} before here"},
		{`token TOP { <q> {} [ 'b' || ( 'a' {} ) ] "$<q>" }; token q { \W }`, "put another {} before here"},
		{`token TOP { <?before <q>+ {} "$<q>" > . }; token q { \W }`, "$<q> is captured more than once, in a lookaround"},
		{`token TOP { <?before <q>+ {} ( "$<q>" ) > . }; token q { \W }`, "$<q> is captured more than once, in a lookaround"},
		{`token TOP { (.) <?before (.)+ {} "$1" > . }`, "$1 is captured more than once, in a lookaround"},
		{`token TOP { <q> <?before <q>? {} "$<q>" > . }; token q { \W }`, "$<q> is captured more than once, in a lookaround or outside it too"},
		// Assertions.
		{`token TOP { \d <?{ atMost($/, 3) }> }`, "atMost takes only the match: to give it values too, pass Compile grammar.Assertion(\"atMost\", fn)"},
		// Blocks.
		{`token TOP { { say 1 } x }`, "code blocks aren't supported, but for an empty one, {}"},
		{`token TOP { x {}+ }`, "{} matches no text, so it can't be repeated"},
		// A pattern in a variable.
		{`token TOP { x }; token a($c) { <$c> }`, "<$…>, a pattern made as the text is matched, isn't supported"},
	} {
		_, err := Compile("grammar G { "+c.src+" }", atMost)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s:\n got %v\nwant %s", c.src, err, c.want)
		}
	}
}

// What's ready to pass: a block, or a code assertion, makes ready what's
// captured before it.
func TestCapturesReady(t *testing.T) {
	yes := Assertion("yes", func(*scalar.SV) bool { return true })
	for _, body := range []string{
		`<q> {} \w "$<q>"`, `[ <q> {} ] \w "$<q>"`, `<q> <?{ yes($/) }> \w "$<q>"`, `[ <q> || <q> ] {} \w "$<q>"`,
		`<q> {} \w <?before "$<q>"> .`, `[ <q> {} | $<q>='"' {} ] \w "$<q>"`, `<q> {} [ \w "$<q>" ]+`,
	} {
		g, err := Compile("grammar G { token TOP { "+body+" }; token q { \\W } }", yes)
		if err != nil {
			t.Errorf("%s: %v", body, err)
		} else if !g.Parse(`"b"`).Defined() || g.Parse(`"b!`).Defined() {
			t.Errorf("%s doesn't match as it should", body)
		}
	}
}

// Args gives the rule a match starts at its arguments, whichever call it
// is, and a state used again doesn't keep them.
func TestArgs(t *testing.T) {
	g := MustCompile(`grammar G { token TOP($cur, $n = 2) { $cur $<num>=[\d+] <?{ digits($/, $n) }> } }`,
		Assertion("digits", func(m *scalar.SV, args ...*scalar.SV) bool {
			return scalar.NumCmp(scalar.Value(len(m.At("num.~").Str())), args[0]) >= 0
		}))
	const text = "$5 or $75 or £45 or £8"
	if m := g.Find(text, Args("£")); m.Str() == "" || m.At("~").Str() != "£45" {
		t.Errorf("Find = %s", m.Dump())
	}
	for i, want := range []int{2, 1, 2} { // a state used again has the new arguments
		if n := g.FindAll(text, Args("$", 1+i%2)).Length(); n != want {
			t.Errorf("FindAll %d found %d, want %d", i, n, want)
		}
	}
	if !g.Parse("€12", Args("€")).Defined() || !g.Subparse("€12 a", Args("€")).Defined() || g.Parse("€12", Args("£")).Defined() {
		t.Error("Parse and Subparse don't use Args")
	}
	if _, err := g.ParseErr("$12", Args("£")); fmt.Sprint(err) != `grammar G: line 1, column 1: expected '£' ($cur), found "$12"` {
		t.Errorf("ParseErr: %v", err)
	}
	if _, err := g.FindErr("a 12", Args("£")); err == nil || !strings.Contains(err.Error(), "'£' ($cur)") {
		t.Errorf("FindErr: %v", err)
	}
	for name, f := range map[string]func(){
		"this starts at <TOP> with 0 arguments, but it takes 1 to 2: give them with Args": func() { g.Parse("£12") },
		"this starts at <TOP> with 3 arguments":                                           func() { g.Find("£12", Args(1, 2, 3)) },
		"Args takes strings and numbers":                                                  func() { Args(Var("x")) },
	} {
		func() {
			defer func() {
				if r := fmt.Sprint(recover()); !strings.Contains(r, name) {
					t.Errorf("panic %q, want %q", r, name)
				}
			}()
			f()
		}()
	}
}

// A failure report says what a variable held, and how it's written.
func TestParamFailures(t *testing.T) {
	for _, c := range []struct{ rules, text, want string }{
		{`token TOP { x <a('y')> }; token a($c) { \d $c }`, "x1z", `line 1, column 3: expected 'y' ($c), found "z"`},
		{`token TOP { x <a('y')> }; token a($c) { \d "$c: \"" }`, "x1z", `line 1, column 3: expected 'y: "' ("$c: \""), found "z"`},
		{`token TOP { x <a> }; token a($c?) { \d $c }`, "x1z", `line 1, column 3: expected $c, which has no value, found "z"`},
		{`token TOP { x <a('y')> }; token a($c) { \d :i $c }`, "x1z", `line 1, column 3: expected 'y' (ignoring case) ($c), found "z"`},
	} {
		if _, err := MustCompile("grammar G { " + c.rules + " }").ParseErr(c.text); fmt.Sprint(err) != "grammar G: "+c.want {
			t.Errorf("%s on %q:\n got %v\nwant %s", c.rules, c.text, err, c.want)
		}
	}
}

// In Go, where there's no {}, a capture is ready at once, in a Capture or in the rule
// around it, whatever is asserted in between. The same Capture can be used twice.
func TestOutsideInGo(t *testing.T) {
	same := func(m *scalar.SV, args ...*scalar.SV) bool { return m.At("~").Str() == "-"+args[0].Str() }
	for name, c := range map[string]struct {
		body    Node
		yes, no string
	}{
		"a repeat":     {Seq(Plus(Call("q")), Lit("-"), CallWith("is", Backref("q"))), "ab-a b", "ab-ab"},
		"from outside": {Seq(Call("q"), Capture(Seq(Lit("-"), CallWith("is", Backref("q")))), CallWith("is", Backref("q"))), "a-aa", "a-ab"},
		"an assertion": {Seq(Call("q"), Capture(Seq(Lit("-"), Call("any"), AssertWith("same", same, Backref("q"))))), "a-a", "a-b"},
	} {
		g := New("G").Token("TOP", c.body).Token("q", Word).Token("any", Word).Token("is", Params(Var("x"), "$x"))
		if !g.Parse(c.yes).Defined() || g.Parse(c.no).Defined() {
			t.Errorf("%s: %q should match, and %q shouldn't", name, c.yes, c.no)
		}
	}
	again := Capture(Seq(Lit("-"), CallWith("is", Backref("q"))))
	g := New("G").Token("TOP", Seq(Call("q"), again, again)).Token("q", Word).Token("is", Params(Var("x"), "$x"))
	if !g.Parse("a-a-a").Defined() || g.Parse("a-a-b").Defined() {
		t.Error("a Capture used twice doesn't read what's outside it both times")
	}
}

// The same rules built in Go match as those compiled do.
func TestParamsInGo(t *testing.T) {
	compiled := MustCompile(`grammar G {
		token TOP { <field('Salary')> ', ' <.field('Hours', '=')> ', ' <q> {} <w=wrap($<q>, "$<q>$<q>")> }
		token field($label, $sep = ':') { $label $sep ' ' (\d+) <?{ atMost($/, $label, 99) }> <!{ atMost($/, $label, 9) }> }
		token q { \W }
		token wrap($a, $b) { $a \w $b }
	}`, Assertion("atMost", atMostNumber))
	atMost := func(args ...any) Node { return AssertWith("atMost", atMostNumber, args...) }
	built := New("G").
		Token("TOP", Seq(CallWith("field", "Salary"), Lit(", "), SilentWith("field", "Hours", "="), Lit(", "),
			Call("q"), Named("w", CallWith("wrap", Backref("q"), Seq(Backref("q"), Backref("q")))))).
		Token("field", Params(Seq(Var("label"), Var("$sep"), Lit(" "), Capture(Plus(Digit)),
			atMost(Var("label"), 99), AssertNotWith("atMost", atMostNumber, Var("label"), 9)), "$label, $sep = ':'")).
		Token("q", Class(not(isWord))).
		Token("wrap", Params(Seq(Var("a"), Word, Var("b")), "$a, $b"))
	matched := 0
	for _, text := range []string{"Salary: 45, Hours= 37, !!a!!", "Salary: 45, Hours= 37, !!a!", "Salary: 45, Hours: 37, !!a!!",
		"Salary: 450, Hours= 37, !!a!!", "Salary: 4, Hours= 37, !!a!!"} {
		a, aerr := compiled.ParseErr(text)
		b, berr := built.ParseErr(text)
		if d := a.Diff(b); d != "" || fmt.Sprint(aerr) != fmt.Sprint(berr) {
			t.Errorf("%q: %s\ncompiled: %v\n   built: %v", text, d, aerr, berr)
		}
		if a.Defined() {
			matched++
		}
	}
	if matched != 1 {
		t.Errorf("%d texts matched, want 1", matched)
	}
	for want, f := range map[string]func(){
		"$b isn't declared":                 func() { New("G").Token("TOP", Params(Var("b"), "$a")) },
		"$a isn't declared":                 func() { New("G").Token("TOP", Var("a")) },
		`parameters "$a, b": a parameter`:   func() { Params(Word, "$a, b") },
		`parameters "$a) x": unexpected`:    func() { Params(Word, "$a) x") },
		"Params is for the whole body":      func() { New("G").Token("TOP", Seq(Word, Params(Word, "$a"))) },
		"only a Var, a Backref, a Lit":      func() { CallWith("a", Word) },
		"$<q> isn't captured before":        func() { New("G").Token("TOP", CallWith("a", Backref("q"))) },
		"can't take parameters, as Raku":    func() { New("G").Proto("p").Token("p:sym<a>", Params(Word, "$a")) },
		"calls <a> with 1 argument, but it": func() { New("G").Token("TOP", CallWith("a", 1)).Token("a", Word).Parse("x") },
	} {
		func() {
			defer func() {
				if r := fmt.Sprint(recover()); !strings.Contains(r, want) {
					t.Errorf("panic %q, want %q", r, want)
				}
			}()
			f()
		}()
	}
}

func atMostNumber(m *scalar.SV, args ...*scalar.SV) bool {
	return scalar.NumCmp(m.At("0.~"), args[1]) <= 0
}

// Matching backtracks into a rule with parameters, which gets its own
// back, and one grammar serves several goroutines, each with its own.
func TestParamsBacktrackAndShare(t *testing.T) {
	g := MustCompile(`grammar G { regex TOP { <a('x')> <a('y')> }; regex a($c) { \w+ $c } }`)
	for text, want := range map[string]bool{"axyxy": true, "aybx": false, "axxxyy": true, "xy": false} {
		if got := g.Parse(text).Defined(); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
	shared := MustCompile(`grammar G { token TOP($c) { <a($c)>+ % ',' }; token a($d) { "$d!" } }`)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			c := string(rune('a' + i))
			for range 500 {
				if m := shared.Find("a!,a! b!,b! c!,c! d!,d! e!,e! f!,f! g!,g! h!,h!", Args(c)); m.At("~").Str() != c+"!,"+c+"!" {
					t.Errorf("%s: %s", c, m.Dump())
					return
				}
			}
		})
	}
	wg.Wait()
}

// A rule that calls itself after a variable isn't called left-recursive,
// as nested brackets, $open [ <nest($open)> | \w ]*, need. One given
// nothing to match first does recurse, and reaches DepthLimit.
func TestParamsRecurse(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <n('')> }; token n($o) { $o <n($o)>? \w } }`)
	if _, err := g.ParseErr("((ab"); err == nil || !strings.Contains(err.Error(), "match too deep") {
		t.Errorf("ParseErr = %v, want a DepthLimitError", err)
	}
	// Where a branch before it matches, neither Parse nor ParseErr gets to
	// it, though tracking failures would.
	g = MustCompile(`grammar G { token TOP { <n('(')> | <n('')> }; token n($o) { $o <n($o)>? \w } }`)
	if m, err := g.ParseErr("((ab"); err != nil || m.Dump() != g.Parse("((ab").Dump() {
		t.Errorf("ParseErr = %s, %v, want Parse's match", m.Dump(), err)
	}
	h := MustCompile(`grammar H { token TOP { <n('(')> }; token n($o) { $o <n($o)>? \w } }`)
	if !h.Parse("((ab").Defined() {
		t.Error("a rule that calls itself after a variable doesn't match")
	}
}

// A trace shows a rule with parameters as any other, and changes nothing.
func TestTraceParams(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <a('x')> <a('y')> }; token a($c) { $c } }`)
	var b strings.Builder
	if !g.Parse("xy", Trace(&b)).Defined() || strings.Count(b.String(), "a\n") != 2 {
		t.Errorf("trace:\n%s", b.String())
	}
}

// Only text can be passed: a slice's text would be ARRAY(0x…), and a
// match's HASH(0x…), which match nothing and say nothing.
func TestOnlyTextIsPassed(t *testing.T) {
	m := MustCompile(`grammar G { token TOP { <f> }; token f { a } }`).Parse("a")
	for _, x := range []any{[]string{"a"}, []int{1}, map[string]int{"a": 1}, struct{ A int }{1}, true, m, m.At("f"), scalar.Value([]int{1})} {
		for name, pass := range map[string]func(){
			"Args":       func() { Args(x) },
			"With":       func() { With("X", x) },
			"My":         func() { My("x", x) },
			"CallWith":   func() { CallWith("f", x) },
			"AssertWith": func() { AssertWith("f", func(Match, ...string) bool { return true }, x) },
		} {
			func() {
				defer func() {
					if r := fmt.Sprint(recover()); !strings.Contains(r, "can't be passed") {
						t.Errorf("%s(%T): panic %q", name, x, r)
					}
				}()
				pass()
			}()
		}
	}
	g := MustCompile(`grammar G { token TOP($x) { $x } }`)
	for _, x := range []any{"5", 5, 5.0, uint8(5), scalar.Value(5), []byte("5")} {
		if !g.Parse("5", Args(x)).Defined() {
			t.Errorf("Args(%T) didn't match 5", x)
		}
	}
	if !g.Parse("a", Args(m.At("f.~"))).Defined() {
		t.Error("a match's text didn't match")
	}
}

// Raku reads all of these after a variable in a string as part of it, so
// they're errors here, not text.
func TestStringMethodChains(t *testing.T) {
	for _, s := range []string{`$x.b()`, `$x.b.c()`, `$x.b-c()`, `$x.^b()`, `$x.?b()`, `$x.[0]`, `$x.<a>`, `$x.{0}`, `$x.()`, `$x[0]`} {
		if _, err := Compile(`grammar G { token TOP($x) { "` + s + `" } }`); err == nil || !strings.Contains(err.Error(), "as part of it") {
			t.Errorf("%q: %v", s, err)
		}
	}
	for s, want := range map[string]string{`$x.b`: "a.b", `$x.b.c`: "a.b.c", `$x.`: "a.", `$x. (b)`: "a. (b)", `$x.5`: "a.5", `$x\.b()`: "a.b()"} {
		if !MustCompile(`grammar G { token TOP($x) { "`+s+`" } }`).Parse(want, Args("a")).Defined() {
			t.Errorf("%q didn't match %q", s, want)
		}
	}
}

// Windows line endings, in double quotes. Raku counts one as a character,
// so it isn't in rakuCases.
func TestStringLineEnding(t *testing.T) {
	if !MustCompile(`grammar G { token TOP { a "\r\n" b } }`).Parse("a\r\nb").Defined() {
		t.Error(`"\\r\\n" didn't match a line ending`)
	}
}
