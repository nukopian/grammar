package grammar

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// scalarCalls are the methods of t, a grammar's type, that give scalar data.
func scalarCalls(t reflect.Type) map[string]reflect.Type {
	calls := map[string]reflect.Type{}
	for i := range t.NumMethod() {
		m := t.Method(i)
		for j := range m.Type.NumOut() {
			if out := m.Type.Out(j); out == reflect.TypeFor[*scalar.SV]() || out == reflect.TypeFor[*scalar.AV]() || out == reflect.TypeFor[*scalar.HV]() {
				calls[m.Name] = m.Type
			}
		}
	}
	return calls
}

// signature is a method's type without its receiver.
func signature(m reflect.Method) string {
	_, s, _ := strings.Cut(strings.Replace(m.Type.String(), "(", "(,", 1), ",")
	_, s, _ = strings.Cut(s, ", ")
	return s
}

// Every call that gives scalar data has a form for each kind of match, and a
// native grammar's own is the native one: a call added without them fails here,
// as Go would pass on the ordinary grammar's to a native one.
func TestNativeGrammarIsNative(t *testing.T) {
	ordinary, native := reflect.TypeFor[*Grammar](), reflect.TypeFor[*NativeGrammar]()
	own := 0
	for name := range scalarCalls(ordinary) {
		if strings.HasSuffix(name, "Scalar") {
			if _, ok := ordinary.MethodByName(strings.TrimSuffix(name, "Scalar")); !ok {
				t.Errorf("%s says which match it gives, but there's no call that doesn't", name)
			}
			continue
		}
		own++
		plain, _ := ordinary.MethodByName(name)
		asScalar, ok := ordinary.MethodByName(name + "Scalar")
		if !ok || signature(asScalar) != signature(plain) {
			t.Errorf("%s has no %sScalar that gives the same", name, name)
		}
		asNative, ok := ordinary.MethodByName(name + "Native")
		if !ok {
			t.Errorf("%s has no %sNative", name, name)
			continue
		}
		if got, _ := native.MethodByName(name); signature(got) != signature(asNative) {
			t.Errorf("a native grammar's %s is %s, not %s", name, signature(got), signature(asNative))
		}
	}
	if own != 9 {
		t.Errorf("%d calls give scalar data, and 9 were looked for", own)
	}
	for name := range scalarCalls(native) {
		if !strings.HasSuffix(name, "Scalar") {
			t.Errorf("a native grammar's %s gives scalar data", name)
		}
	}
}

// What each call gives, from an ordinary grammar and a native one, is what the
// call that says which match it gives does, options and errors included.
func TestNativeGrammarCalls(t *testing.T) {
	src := `grammar G { token TOP { <a>+ % ',' }; token a { \w } }`
	g := MustCompile(src)
	n := g.Native()
	show := func(out []reflect.Value) string {
		var b strings.Builder
		for _, v := range out {
			switch v := v.Interface().(type) {
			case *scalar.SV:
				b.WriteString("scalar " + v.Dump())
			case *scalar.AV:
				b.WriteString("scalars " + v.Dump())
			case Match:
				b.WriteString("native " + nativeDump(v))
			case []Match:
				b.WriteString("natives ")
				for _, m := range v {
					b.WriteString(nativeDump(m))
				}
			default:
				fmt.Fprintf(&b, " %T %#v", v, v)
			}
		}
		return b.String()
	}
	seen := map[string]bool{}
	for name := range scalarCalls(reflect.TypeFor[*Grammar]()) {
		if strings.HasSuffix(name, "Scalar") {
			continue
		}
		for _, text := range []string{"a,b", "-a,b c", "", "a,"} {
			for _, opts := range [][]Option{nil, {Rule("a")}, {Pos(1)}, {Actions(map[string]func(Match) any{"a": func(m Match) any { return m.Text() + "!" }})}} {
				call := func(on any, name string) string {
					in := []reflect.Value{reflect.ValueOf(text)}
					for _, o := range opts {
						in = append(in, reflect.ValueOf(o))
					}
					return show(reflect.ValueOf(on).MethodByName(name).Call(in))
				}
				for _, c := range []struct {
					on         any
					plain, say string
				}{{g, name, name + "Scalar"}, {n, name, name + "Native"}} {
					got, want := call(c.on, c.plain), call(c.on, c.say)
					if got != want {
						t.Errorf("%T.%s(%q): %s, and %s gives %s", c.on, c.plain, text, got, c.say, want)
					}
					seen[got] = true
				}
				for _, say := range []string{name + "Scalar", name + "Native"} { // on either
					if a, b := call(g, say), call(n, say); a != b {
						t.Errorf("%s(%q): %s from the ordinary grammar, %s from the native", say, text, a, b)
					}
				}
			}
		}
	}
	if len(seen) < 50 {
		t.Errorf("only %d different results", len(seen))
	}
}

// A native grammar works wherever an ordinary one does.
func TestNativeGrammarAnywhere(t *testing.T) {
	money := MustCompile(`role Money { token money { '£' \d+ } }`).Native()
	pay := MustCompile(`grammar Pay does Money { token TOP { <money> <per>? }; token per { ' per ' \w+ } }`, money).Native()
	if m := pay.Parse("£5 per day"); m.At("money.~").Str() != "£5" || m.Get("per").Text() != " per day" {
		t.Errorf("a role from a native grammar: %v", m)
	}
	for name, use := range map[string]Use{"a pointer": pay, "a value": *pay, "the grammar in it": pay.Grammar} {
		euro := MustCompile(`grammar Euro is Pay { token money { '€' \d+ } }`, use)
		if !euro.Parse("€5 per day").Defined() || euro.Parse("£5").Defined() {
			t.Errorf("%s: a grammar that extends it doesn't", name)
		}
	}
	if ext := pay.Extend("Dollar").Token("money", Seq(Lit("$"), Plus(Digit))).Native(); !ext.Parse("$5").Defined() || pay.Parse("$5").Defined() {
		t.Error("Extend didn't, or changed what it extends")
	}
	if pay.CheckPath("money.~") != nil || pay.CheckPath("mony") == nil || pay.Name() != "Pay" || pay.EBNF() != pay.Grammar.EBNF() || pay.IsRole() || !money.IsRole() || pay.Check() != nil {
		t.Error("a native grammar doesn't answer as its grammar does")
	}
	built := New("B").Token("TOP", Lit("a")).Native()
	built.Token("TOP", Lit("b")) // the same grammar, not a copy
	if !built.Parse("b").Defined() || !built.Native().Parse("b").Defined() || built.Native().Grammar != built.Grammar {
		t.Error("a change to a native grammar's rules didn't take")
	}
}

// To and ToAll take either kind of match, and give the same.
func TestToTakesEither(t *testing.T) {
	type pair struct {
		A string `json:"a"`
		B *int   `json:"b"`
	}
	g := MustCompile(`grammar G { token TOP { <a> <b>? }; token a { <:L>+ }; token b { \d+ } }`)
	n := g.Native()
	for _, text := range []string{"x12 y", "x", "-", "x99999999999999999999"} {
		p, perr := To[pair](g.Find(text))
		q, qerr := To[pair](n.Find(text))
		if !reflect.DeepEqual(p, q) || fmt.Sprint(perr) != fmt.Sprint(qerr) {
			t.Errorf("To of %q: %v, %v from scalar data, and %v, %v", text, p, perr, q, qerr)
		}
		ps, perr := ToAll[pair](g.FindAll(text))
		qs, qerr := ToAll[pair](n.FindAll(text))
		if !reflect.DeepEqual(ps, qs) || fmt.Sprint(perr) != fmt.Sprint(qerr) {
			t.Errorf("ToAll of %q: %v, %v from scalar data, and %v, %v", text, ps, perr, qs, qerr)
		}
	}
	var none *scalar.SV
	if _, err := To[pair](none); err != ErrNoMatch {
		t.Errorf("a nil scalar: %v", err)
	}
	if _, err := To[pair](Match{}); err != ErrNoMatch {
		t.Errorf("no match: %v", err)
	}
	var nothing *scalar.AV
	if all, err := ToAll[pair](nothing); all == nil || len(all) != 0 || err != nil {
		t.Errorf("a nil array: %v, %v", all, err)
	}
	if all, err := ToAll[pair]([]Match(nil)); all == nil || len(all) != 0 || err != nil {
		t.Errorf("no matches: %v, %v", all, err)
	}
}

// What the guide says to look for when a grammar's declared native: the code
// that compiles for both kinds of match, and differs.
func TestDeclaredNativeDiffers(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <n> }; token n { \d+ } }`)
	acts := Actions(map[string]func(Match) any{"TOP": func(Match) any { return "top" }})
	m, n := g.Parse("42", acts), g.Native().Parse("42", acts)
	js := func(v any) string {
		out, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	if !strings.HasPrefix(fmt.Sprint(m), "HASH(0x") || !strings.HasPrefix(m.String(), "HASH(0x") || fmt.Sprint(n) != "42" || n.String() != "42" {
		t.Errorf("printed: %v and %v", m, n)
	}
	if !strings.Contains(js(m), `"made":"top"`) || js(n) != `"42"` {
		t.Errorf("as JSON: %s and %s", js(m), js(n))
	}
	if got := tryNative(func() string { return n.Get("made").String() }); m.Get("made").String() != "top" || !strings.Contains(got, "use Made()") {
		t.Errorf("made: %s and %s", m.Get("made"), got)
	}
	for _, path := range []string{"made", "n.~"} {
		m, n := g.Parse("42", acts), g.Native().Parse("42", acts)
		was := n.At(path).Str()
		m.At(path).Set("mine")
		n.At(path).Set("mine")
		if m.At(path).Str() != "mine" || n.At(path).Str() != was {
			t.Errorf("written to through At, %s is %s and %s", path, m.At(path), n.At(path))
		}
	}
	if scalar.Value(m).Kind() != scalar.HashRef || scalar.Value(n).Kind() == scalar.HashRef || scalar.Value(n).Str() != "42" {
		t.Errorf("in scalar data: %s and %s", scalar.Value(m).Dump(), scalar.Value(n).Dump())
	}
	none, nothing := g.FindAll("-"), g.Native().FindAll("-")
	if none == nil || nothing != nil || js(none) != "[]" || js(nothing) != "null" || js(g.Parse("-")) != "null" || js(g.Native().Parse("-")) != `""` {
		t.Errorf("nothing found: %s and %s, and no match %s and %s", js(none), js(nothing), js(g.Parse("-")), js(g.Native().Parse("-")))
	}
	if searched := MustCompile(`grammar S { token TOP { \d+ x } }`).FindAllNative("42 xx"); searched != nil {
		t.Errorf("nothing found by a search that ran: %#v, and not nil", searched) // "-" is turned down before one
	}
	if all, native := fmt.Sprint(g.FindAll("4 2")), fmt.Sprint(g.Native().FindAll("4 2")); !strings.Contains(all, "from =>") || native != "[4 2]" {
		t.Errorf("FindAll printed: %s and %s", all, native)
	}
	if pieces, native := fmt.Sprint(g.Split("a4b")), fmt.Sprint(g.Native().Split("a4b")); !strings.Contains(pieces, `"a"`) || native != "[a 4 b]" {
		t.Errorf("Split printed: %s and %s", pieces, native)
	}
	many := MustCompile(`grammar M { token TOP { x <n>* % ',' }; token n { \d+ } }`)
	for text, want := range map[string]struct {
		count int
		first string
	}{"x1,2": {2, "1"}, "x": {0, ""}} {
		m, n := many.Parse(text).Get("n"), many.Native().Parse(text)
		if !m.Defined() || m.AV().Length() != want.count || n.Get("n").Defined() != (want.count > 0) || n.Get("n").Text() != want.first || len(n.All("n")) != want.count {
			t.Errorf("a capture that repeats, in %q: %s and %v", text, m.Dump(), n.Get("n"))
		}
	}
	// The methods that both kinds have are the ones to have looked at.
	var shared []string
	for i := range reflect.TypeFor[*scalar.SV]().NumMethod() {
		name := reflect.TypeFor[*scalar.SV]().Method(i).Name
		if _, ok := reflect.TypeFor[Match]().MethodByName(name); ok {
			shared = append(shared, name)
		}
	}
	if got := strings.Join(shared, " "); got != "At Defined Get String" {
		t.Errorf("a scalar and a Match both have %s: say in the guide's table what differs", got)
	}
	if m.At("n.~").Str() != n.At("n.~").Str() || m.Defined() != n.Defined() || js(n.Scalar()) != js(m) {
		t.Error("what goes on as it was doesn't")
	}
}
