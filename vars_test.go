package grammar

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/nukopian/scalar"
)

// What a mistake with a variable says. That the rest match as Raku's do is
// in rakuCases.
func TestVariableErrors(t *testing.T) {
	const one = ":my here declares one variable, $name or $*NAME"
	const value = "a value here is a string, a number, a variable"
	for _, c := range []struct{ src, want string }{
		{`token TOP { $x :my $x = 'a'; }`, "line 1, column 25: $x isn't declared"},
		{`token TOP { :my $x = "$x-"; $x }`, "$x isn't declared"},
		{`token TOP { :my $x = 'a'; $x :my $x = "$x-"; $x }`, "in TOP: $x can't be given a value made from its own"},
		{`token TOP { :my $x = $x; }`, "$x isn't declared"},
		{`token TOP { :my $x = 'a'; <b> }; token b { $x }`, "$x isn't declared"},
		{`token b { :my $x = 'a'; $x }; token TOP { $x }`, "$x isn't declared"},
		{`token TOP { $*C :my $*C = 'a'; }`, "in TOP: $*C is used before it's declared"},
		{`token TOP { <b> }; token b($c = $*C) { :my $*C = 'a'; $c }`, "in b: $*C is used before it's declared"},
		{`token TOP { <b('a')> }; token b($c) { :my $c = 'a'; $c }`, "in b: $c is a parameter, so it can't be declared again"},
		{`token TOP { x }; token b($c, $*c, $*c) { x }`, "$*c is declared twice"},
		{`token TOP { :my Str $x = 'a'; $x }`, one},
		{`token TOP { :my @x; a }`, one},
		{`token TOP { :my ($x, $y); a }`, one},
		{`token TOP { :my`, one},
		{`token TOP { :my $x = `, value},
		{`token TOP { :my $x = a; b }`, value},
		{`token TOP { :my $x = ~a; b }`, value},
		{`token TOP { :my $x = ~'a'; b }`, value},
		{`token TOP { :my $x = 'a' or die; b }`, "expected ; after :my $x = 'a'"},
		{`token TOP { :my $x = 'a'.uc; b }`, "expected ; after :my $x = 'a'"},
		{`token TOP { :my $x = 'a' | b }`, "expected ; after :my $x = 'a'"},
		{`token TOP { :my $x = 'a';+ b }`, ":my matches no text, so it can't be repeated"},
		{`token TOP { :our $x = 'a'; b }`, ":our isn't supported: declare a variable with :my"},
		{`token TOP { :i :let $x = 'a'; b }`, ":let isn't supported"},
		{`token TOP { :my-x a }`, "unknown adverb :my-x"},
		{`token TOP { <q> :my $x = $<q>; $x }; token q { \W }`, "$<q> isn't ready to use here, as in Raku: put {} between"},
		{`token TOP { <q> {} :my $x = 'a'; \w :my $y = $<r>; $y }; token q { \W }`, "$<r> isn't captured before it's used"},
		{`token TOP { <$*C> }`, "<$…>, a pattern made as the text is matched, isn't supported"},
		{`token TOP { <{ 'a' }> }`, "<{…>, a pattern made as the text is matched, isn't supported"},
		{`token TOP { { $*C = 'a' } x }`, "code blocks aren't supported"},
	} {
		_, err := Compile("grammar G { " + c.src + " }")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s:\n got %v\nwant %s", c.src, err, c.want)
		}
	}
	if _, err := NewPatternList("ps", `:my $x = 'a'; $x`); err == nil || !strings.Contains(err.Error(), "a pattern in a list can't declare a variable") {
		t.Errorf("a pattern with a :my: %v", err)
	}
}

// A :my that a match backtracks past is undone, which Raku's isn't, so a
// rule never reads a value that no part of the match set. Every kind of
// node that commits to a match, or tries more than one, is here, with the
// fast paths on and off, and with failures tracked.
func TestVariablesUndone(t *testing.T) {
	defer func() { fastPaths = true }()
	for _, body := range []string{
		`[ a :my $*D = 'x'; z || a ]`,
		`[ a :my $*D = 'x'; z | a ]`,
		`[ :my $*D = 'x'; | a ]`,
		`[ [ a :my $*D = 'x'; ] z || a ]`,
		`[ [ a :my $*D = 'x'; ]: z || a ]`,
		`[ ( a :my $*D = 'x'; ) z || a ]`,
		`[ $<k>=[ a :my $*D = 'x'; ] z || a ]`,
		`[ :i [ a :my $*D = 'x'; ] z || a ]`,
		`[ :r [ a :my $*D = 'x'; ] [ z ] || a ]`,
		`[ [ a :my $*D = 'x'; ]+ z || a ]`,
		`[ [ a :my $*D = 'x'; ] ** 2 || a ]`,
		`[ [ a :my $*D = 'x'; ]+ % ',' z || a ]`,
		`[ [ a :my $*D = 'x'; ]+? z || a ]`,
		`[ a [ :my $*D = 'x'; ]? z || a ]`,
		`[ a?? a ]+ % [ :my $*D = 'x'; ]`,
		`a [ :my $*D = 'x'; b ]*`,
		`a [ :my $*D = 'x'; ]*`,
		`[ <?before a :my $*D = 'x'; > z || a ]`,
		`<!before a :my $*D = 'x'; z> a`,
		`a <!after b :my $*D = 'x'; >`,
		`[ a <?after a :my $*D = 'x'; > z || a ]`,
		`[ [ a && a :my $*D = 'x'; ] z || a ]`,
		`[ [ a && a :my $*D = 'x'; b ] || a ]`,
		`[ a ~ z [ :my $*D = 'x'; ] || a ]`,
		`[ a [ :my $*D = 'x'; | :my $*D = 'y'; ] z || a ]`,
		`[ a <e> :my $*D = 'x'; <e> z || a ]`,
		`[ [ [ a :my $*D = 'x'; ]+ && a <!> ] || a ]`,
		`[ [ [ a :my $*D = 'x'; ] ** 2 && a ] || a ]`,
		`[ [ [ a :my $*D = 'x'; c?? ] && a <!> ] || a ]`,
		`[ <!before :my $*D = 'x'; a> || a ]`,
		`a <?after [ :my $*D = 'x'; '[' | a | '' ] >`,
		`a? .*? [ [ :my $*D = 'x'; <!before '['> || <?> ] ] <?before '['>`,
		`[ a?? ~ '' [ :my $*D = 'x'; <!before '['> || <?> ] ] <?before '['>`,
		`[ a?? && [ [ :my $*D = 'x'; <!before a.> '' ] || a ] ]`,
		// Only a regex tries these again, or only what's after is longer.
		`regex:[ <?before a :my $*D = 'x'; > || a ]`,
		`regex:[ [ :my $*D = 'x'; ]: || a ]`,
		`regex:[ :my $*D = 'x'; || a ]`,
		`regex:[ [ :r :my $*D = 'x'; ] || a ]`,
		`regex:[ [ :my $*D = 'x'; ]? | a ]`,
		`regex:[ [ :my $*D = 'x'; | :my $*D = 'y'; ] || a ]`,
		`regex:[ <?> :my $*D = 'x'; || a ]`,
		`<!before b> . <?after [ :my $*D = 'x'; <?before a> '' | a ] >`,
		`<?before a [ :my $*D = 'x'; <!> | '' ]> a`,
	} {
		only, rest, one := strings.Cut(body, ":[")
		kinds := []string{"token", "regex"}
		if one && only == "regex" {
			body, kinds = "["+rest, kinds[1:]
		}
		for _, kind := range kinds {
			g := MustCompile(fmt.Sprintf(`grammar G { %s TOP { :my $*D = 'o'; %s <v> }; token v { "[$*D]" }; token e { :my $*D = 'e'; '' } }`, kind, body))
			for _, fast := range []bool{true, false} {
				fastPaths = fast
				if m, err := g.ParseErr("a[o]"); err != nil {
					t.Errorf("%s { %s }, fastPaths %v: %v", kind, body, fast, err)
				} else if d := m.Diff(g.Parse("a[o]")); d != "" {
					t.Errorf("%s { %s }, fastPaths %v: Parse and ParseErr differ", kind, body, fast)
				}
			}
		}
	}
}

// A :my in what matched is kept for what follows it, whatever it was in.
func TestVariablesKept(t *testing.T) {
	defer func() { fastPaths = true }()
	for _, body := range []string{
		`[ a?? a :my $*D = 'x'; ]+`, `[ b || a+? :my $*D = 'x'; ]`,
		`[ a :my $*D = 'x'; | b ]`, `[ b | a :my $*D = 'x'; ]`, `[ b || a :my $*D = 'x'; ]`, `( a :my $*D = 'x'; )`,
		`[ a :my $*D = 'x'; ]+`, `[ a :my $*D = 'x'; ]:`, `[ a :my $*D = 'x'; ]+?`, `[ a :my $*D = 'x'; ]+ % ','`,
		`<?before a :my $*D = 'x'; > a`, `a <?after a :my $*D = 'x'; >`, `[ a && . :my $*D = 'x'; ]`,
		// Tried twice, and set from its own value, so once undone.
		`:my $*D = ''; [ a?? && a :my $*D = "x$*D"; ]`,
		`$<k>=[ :i a :my $*D = 'x'; ]`,
	} {
		for _, kind := range []string{"token", "regex"} {
			g := MustCompile(fmt.Sprintf(`grammar G { %s TOP { :my $*D = 'o'; %s <v> }; token v { "[$*D]" } }`, kind, body))
			for _, fast := range []bool{true, false} {
				fastPaths = fast
				if _, err := g.ParseErr("a[x]"); err != nil || !g.Parse("a[x]").Defined() {
					t.Errorf("%s { %s }, fastPaths %v: %v", kind, body, fast, err)
				}
			}
		}
	}
}

// With gives a dynamic variable to a match, by every method, and a state
// used again doesn't keep it.
func TestWith(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <a> }; token a { $*CUR $<num>=[\d+] "$*unit"? } }`)
	in := []Option{With("CUR", "£"), With("unit", "k")}
	const text = "$5 or £75k or £8"
	if m := g.Find(text, in...); m.At("~").Str() != "£75k" {
		t.Errorf("Find = %s", m.Dump())
	}
	for i, want := range []string{"£", "$", "£"} { // a state used again has the new one
		if m := g.Find(text, With("$*CUR", want), With("*unit", 1)); !strings.HasPrefix(m.At("~").Str(), want) {
			t.Errorf("Find %d = %s", i, m.Dump())
		}
	}
	if n := g.FindAll(text, in...).Length(); n != 2 {
		t.Errorf("FindAll found %d", n)
	}
	if !g.Parse("£5k", in...).Defined() || !g.Subparse("£5 a", in...).Defined() || g.Split(text, in...).Length() != 5 {
		t.Error("Parse, Subparse or Split doesn't use With")
	}
	if _, err := g.FindErr("a 5", in...); err == nil || !strings.Contains(err.Error(), "expected <a>") {
		t.Errorf("FindErr: %v", err)
	}
	// The last given wins, a rule's own hides it, and nil is no value.
	own := MustCompile(`grammar G { token TOP { <v> <a> <v> }; token a { :my $*C = 'x'; <v> }; token v { "[$*C]" } }`)
	for text, opts := range map[string][]Option{"[b][x][b]": {With("C", "a"), With("C", "b")}, "[][x][]": {With("C", nil)}, "[5][x][5]": {With("C", 5)}} {
		if !own.Parse(text, opts...).Defined() {
			t.Errorf("%s doesn't match", text)
		}
	}
	for want, f := range map[string]func(){
		`With("", …) isn't a variable's name`:    func() { With("", 1) },
		`With("a b", …) isn't a variable's name`: func() { With("a b", 1) },
		"With takes a string or a number":        func() { With("C", Var("x")) },
	} {
		if r := panicked(f); !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}
}

func panicked(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

// A dynamic variable that isn't there is an error, once it's used, that
// says which, and where; the methods that return no error panic with it.
func TestVariableError(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { a <b> }; token b { b [ "$*C" || c ] } }`)
	if !g.Parse("ab-", With("C", "-")).Defined() || g.Parse("ac").Defined() {
		t.Error("$*C is needed before it's used")
	}
	const want = `grammar G: $*C isn't there, in b from line 1, column 2: ` +
		`declare it with :my in a rule that calls the one using it, or give it with With`
	for name, f := range map[string]func() error{
		"ParseErr":    func() error { _, err := g.ParseErr("abc"); return err },
		"SubparseErr": func() error { _, err := g.SubparseErr("abc"); return err },
		"FindErr":     func() error { _, err := g.FindErr("abc"); return err },
		"FindAllErr":  func() error { _, err := g.FindAllErr("abc"); return err },
	} {
		err := f()
		var ve *VariableError
		if !errors.As(err, &ve) || err.Error() != want || ve.Name != "$*C" || ve.Offset != 1 {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, f := range map[string]func(){
		"Parse":    func() { g.Parse("abc") },
		"Subparse": func() { g.Subparse("abc") },
		"Find":     func() { g.Find("abc") },
		"FindAll":  func() { g.FindAll("abc") },
		"Split":    func() { g.Split("abc") },
	} {
		ve, ok := panicked(f).(*VariableError)
		if !ok || ve.Name != "$*C" || !strings.HasPrefix(ve.Error(), "grammar G: $*C isn't there: declare") {
			t.Errorf("%s: %v", name, ve)
		}
	}
	if !g.Parse("ab-", With("C", "-")).Defined() {
		t.Error("a state a panic stopped isn't as good as new")
	}
	// It can be passed on, and is missed when it's used: as text, in a
	// string, or by an assertion.
	yes := AssertionWith("yes", func(*scalar.SV, ...*scalar.SV) bool { return true })
	for _, rules := range []string{
		`token TOP { a <b($*C)> }; token b($d) { $d }`, `token TOP { a :my $d = $*C; "$d" }`, `token TOP { a <?{ yes($/, $*C) }> }`,
		`token TOP { a :my $d = ~$*C; }`, `token TOP { a <?before $*C> }`,
	} {
		_, err := MustCompile("grammar G { "+rules+" }", yes).ParseErr("a")
		var ve *VariableError
		if !errors.As(err, &ve) || ve.Name != "$*C" {
			t.Errorf("%s: %v", rules, err)
		}
	}
}

// The same rules built in Go match as those compiled do.
func TestVariablesInGo(t *testing.T) {
	compiled := MustCompile(`grammar G {
		token TOP { :my $*CUR = '£'; :my $sep = ', '; <price>+ % $sep }
		token price { $*CUR \d+ [ <q> {} :my $*Q = $<q>; <in> $*Q ]? }
		token q { \W }
		token in { :my $none; "$*CUR$none$*Q" }
	}`)
	built := New("G").
		Token("TOP", Seq(My("$*CUR", "£"), My("sep", ", "), Plus(Call("price")).Sep(Var("sep")))).
		Token("price", Seq(Var("*CUR"), Plus(Digit), Opt(Seq(Call("q"), My("*Q", Backref("q")), Call("in"), Var("*Q"))))).
		Token("q", Class(not(isWord))).
		Token("in", Seq(My("none", nil), CallWith("text", Seq(Var("$*CUR"), Var("none"), Var("*Q"))))).
		Token("text", Params(Var("t"), "$t"))
	for text, want := range map[string]bool{"£5, £6!£!!": true, "£5, £6!£!?": false, "£5; £6": false} {
		a, b := compiled.Parse(text), built.Parse(text)
		if a.Defined() != want || b.Defined() != want {
			t.Errorf("%q: compiled %v, built %v, want %v", text, a.Defined(), b.Defined(), want)
		}
	}
	for want, f := range map[string]func(){
		"$x isn't declared":              func() { New("G").Token("TOP", Seq(Var("x"), My("x", 1))) },
		"$*x is used before":             func() { New("G").Token("TOP", Seq(Var("*x"), My("*x", 1))) },
		"$x is a parameter":              func() { New("G").Token("TOP", Params(My("x", 1), "$x")) },
		`"a b" isn't a variable's name`:  func() { My("a b", 1) },
		`"**a" isn't a variable's name`:  func() { My("**a", 1) },
		"only a Var, a Backref, a Lit":   func() { My("a", Word) },
		"$<q> isn't captured before it'": func() { New("G").Token("TOP", My("a", Backref("q"))) },
	} {
		if r := panicked(f); !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}
}

// Beside a word list, a :my leaves the rule its canonical value, as an
// anchor does; and what a failure expected isn't the :my before it.
func TestVariableBesideOthers(t *testing.T) {
	l := NewWordList("units", FoldCase()).Add("hour", "hr")
	g := MustCompile(`grammar G { token TOP { <u> <e> }; token u { :my $x = 'a'; @units }; token e { [ :my $y = 'b'; {} b ] } }`, l)
	if m := g.Parse("hrb"); m.At("u.made").Str() != "hour" {
		t.Errorf("made = %s", m.Dump())
	}
	h := MustCompile(`grammar G { token TOP { x [ :my $y = 'b'; $y | <!before :my $z = 'c'; $z> . ] } }`)
	if _, err := h.ParseErr("xc"); err == nil || err.Error() != `grammar G: line 1, column 2: expected 'b' ($y) or not $z, found "c"` {
		t.Errorf("ParseErr: %v", err)
	}
}

// One grammar serves several goroutines, each with its own variables.
func TestVariablesShared(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { :my $*E = "$*C!"; <a>+ % ',' }; token a { $*E } }`)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			c := string(rune('a' + i))
			for range 500 {
				if m := g.Find("a!,a! b!,b! c!,c! d!,d! e!,e! f!,f! g!,g! h!,h!", With("C", c)); m.At("~").Str() != c+"!,"+c+"!" {
					t.Errorf("%s: %s", c, m.Dump())
					return
				}
			}
		})
	}
	wg.Wait()
}
