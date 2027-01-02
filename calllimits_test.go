package grammar

import (
	"fmt"
	"io"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/nukopian/scalar"
)

// limitCalls is every call of a grammar that takes a text and options, by name, each
// giving what it returned or panicked with as text. They're found by reflection, so
// that a new one is tested too.
func limitCalls(g any) map[string]func(text string, opts ...Option) string {
	calls := map[string]func(string, ...Option) string{}
	v, option := reflect.ValueOf(g), reflect.TypeFor[[]Option]()
	for i := range v.NumMethod() {
		name, m := v.Type().Method(i).Name, v.Method(i)
		if t := m.Type(); !t.IsVariadic() || t.NumIn() != 2 || t.In(0).Kind() != reflect.String || t.In(1) != option || name == "CheckPath" {
			continue
		}
		calls[name] = func(text string, opts ...Option) (got string) {
			defer func() {
				if r := recover(); r != nil {
					got = fmt.Sprintf("panic %T: %v", r, r)
				}
			}()
			for _, out := range m.CallSlice([]reflect.Value{reflect.ValueOf(text), reflect.ValueOf(opts)}) {
				got += limitShown(out.Interface()) + "; "
			}
			return got
		}
	}
	return calls
}

func limitShown(x any) string {
	switch x := x.(type) {
	case *scalar.SV:
		return limitTree(x)
	case *scalar.AV:
		var all []string
		for _, m := range x.All() {
			all = append(all, limitTree(m))
		}
		return fmt.Sprintf("%q", all)
	case Match:
		return fmt.Sprintf("%v %q", x.Defined(), x.String())
	case []Match:
		return fmt.Sprintf("%d %q", len(x), fmt.Sprint(x))
	case error:
		return fmt.Sprintf("%T: %v", x, x)
	}
	return fmt.Sprintf("%#v", x)
}

// limitTree is m's captures and text, or what it is if it's no match, as a piece of
// Split's is.
func limitTree(m *scalar.SV) string {
	if !m.Defined() || !strings.HasPrefix(m.String(), "HASH(") {
		return fmt.Sprintf("%v %q", m.Defined(), m.String())
	}
	tree := fmt.Sprintf("%q@%s", m.At("~").String(), m.At("from").String())
	for name, c := range Caps(m) {
		tree += " " + name + "(" + limitTree(c) + ")"
	}
	return tree
}

// A limit given to a call gives what the variable set to the same number gives, for
// every call, and leaves the variables, and the next call, alone.
func TestLimitsOfACall(t *testing.T) {
	grammars := map[string]*Grammar{
		"runaway": MustCompile(`grammar Shout { regex TOP { <word>+ '!' }; regex word { \w+ \s? } }`),
		"deep":    MustCompile(`grammar Dots { regex TOP { [ <d> ]* }; token d { \w | ' ' } }`),
		"plain":   MustCompile(`grammar Word { token TOP { \w+ } }`),
	}
	texts := []string{"", "we need an engineer", "we need an engineer!", strings.Repeat("ab ", 60)}
	type most struct{ steps, depth int }
	none := most{}
	steps, depth := StepLimit, DepthLimit
	defer func() { StepLimit, DepthLimit = steps, depth }()
	stopped := map[string]int{}
	n := 0
	for gname, g := range grammars {
		for _, given := range []any{g, g.Native()} {
			calls := limitCalls(given)
			if len(calls) < 10 {
				t.Fatalf("%T has only %d calls that take options", given, len(calls))
			}
			for name, call := range calls {
				for _, text := range texts {
					for _, l := range []most{{5, 0}, {300, 0}, {5_000, 12}, {20_000, 40}, {-1, 12}, {20_000, -1}, none} {
						if l.steps <= 0 && gname == "runaway" && l.depth <= 0 && len(text) > 30 {
							continue // it runs away
						}
						StepLimit, DepthLimit = l.steps, l.depth
						want := call(text)
						StepLimit, DepthLimit = steps, depth
						before := ""
						if gname != "runaway" {
							before = call(text)
						}
						if got := call(text, MaxSteps(l.steps), MaxDepth(l.depth)); got != want {
							t.Errorf("%s, %T.%s(%q) with %+v\n gives %s\n with the variables %s", gname, given, name, text, l, got, want)
						}
						if gname != "runaway" && call(text) != before {
							t.Errorf("%s, %T.%s(%q): %+v lasted past its call", gname, given, name, text, l)
						}
						for _, kind := range []string{"StepLimitError", "DepthLimitError"} {
							if strings.Contains(want, kind) {
								stopped[kind+" "+strings.SplitN(want, " ", 2)[0]]++
							}
						}
						n++
					}
				}
			}
		}
	}
	if len(stopped) < 4 {
		t.Errorf("only these were reached, over %d calls: %v", n, stopped)
	}
	t.Logf("%d calls, and the limits reached: %v", n, stopped)
}

// One limit leaves the other as the variable has it, and the last one given counts.
func TestLimitsAlone(t *testing.T) {
	g := MustCompile(`grammar Dots { token TOP { <d>* }; token d { '.' } }`)
	depth := DepthLimit
	defer func() { DepthLimit = depth }()
	DepthLimit = 20
	text := strings.Repeat(".", 100)
	for _, c := range []struct {
		opts []Option
		want string
	}{
		{nil, "*grammar.DepthLimitError"},
		{[]Option{MaxSteps(1_000_000)}, "*grammar.DepthLimitError"},
		{[]Option{MaxDepth(0)}, "<nil>"},
		{[]Option{MaxDepth(0), MaxSteps(50)}, "*grammar.StepLimitError"},
		{[]Option{MaxSteps(50), MaxDepth(0), MaxSteps(1_000_000)}, "<nil>"},
	} {
		_, err := g.ParseErr(text, c.opts...)
		if got := fmt.Sprintf("%T", err); got != c.want {
			t.Errorf("%d options: %s (%v), want %s", len(c.opts), got, err, c.want)
		}
	}
}

// Goroutines can search one grammar at once, each with limits of its own.
func TestLimitsAtOnce(t *testing.T) {
	g := MustCompile(`grammar Shout { regex TOP { <word>+ '!' }; regex word { \w+ \s? } }`)
	const text = "we need an engineer"
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			most := 100 * (i + 1)
			for range 50 {
				_, err := g.FindErr(text, MaxSteps(most))
				if e, ok := err.(*StepLimitError); !ok || e.Limit != most {
					t.Errorf("with MaxSteps(%d): %v", most, err)
				}
			}
		})
	}
	wg.Wait()
}

// Every call that gives up says in which rule and where, whether it panics or returns
// an error, and whichever options it's given: what it says when it's traced, as then it
// keeps track from the start.
func TestEveryCallSaysWhere(t *testing.T) {
	cues := func(cue string) Option { return With("CUE", cue) }
	grammars := map[string]*Grammar{
		// The second has a place to give up after several matches.
		"steps": MustCompile(`grammar Steps { token TOP { <n> | <bad> }; token n { \d }; regex bad { [ a+ ]+ $ } }`),
		"depth": MustCompile(`grammar Depth { token TOP { <n> | <run> }; token n { \d }; token run { x <in> }; regex in { [ <a> ]* }; token a { a } }`),
		"variable": MustCompile(`grammar Variable { token TOP { <n> | x <cue> }; token n { \d };
			token cue { a+ <?{ late($/) }> $*CUE } }`, Assertion("late", func(Match) bool { return true })),
	}
	given := map[string][]Option{
		"nothing": nil, "Pos": {Pos(2)}, "Overlap": {Overlap()}, "Outermost": {Outermost()}, "Exhaustive": {Exhaustive()},
		"Rule": {Rule("TOP"), cues("b")}, "Actions": {Actions(map[string]func(Match) any{"n": func(m Match) any { return m.Text() }})},
	}
	reached := map[string]int{}
	for gname, g := range grammars {
		for _, form := range []any{g, g.Native()} {
			for name, call := range limitCalls(form) {
				for oname, opts := range given {
					for _, text := range []string{"xaaaaaaaaaaaaaaaaaaaaaaaab", "1 2 xaaaaaaaaaaaaaaaaaaaaaaaab", "1\n2 aaaaaaaaaaaaaaaaaaaaaaaab"} {
						opts := append([]Option{MaxSteps(1_000), MaxDepth(map[bool]int{true: 60, false: 1_000}[gname == "depth"])}, opts...)
						got, want := call(text, opts...), call(text, append(opts, Trace(io.Discard))...)
						if got != want {
							t.Errorf("%s, %T.%s(%q) with %s\n gives %s\n and traced %s", gname, form, name, text, oname, got, want)
						}
						for _, kind := range []string{"*grammar.StepLimitError", "*grammar.DepthLimitError", "*grammar.VariableError"} {
							if strings.Contains(got, kind) {
								if !strings.Contains(got, ", in ") {
									t.Errorf("%s, %T.%s(%q) with %s doesn't say where: %s", gname, form, name, text, oname, got)
								}
								reached[name+" "+kind]++
							}
						}
					}
				}
			}
		}
	}
	if want := 3 * len(limitCalls(grammars["steps"])); len(reached) != want {
		t.Errorf("%d pairs of a call and what stops it, want %d: %v", len(reached), want, reached)
	}
}

// What happens in the match that says where changes nothing but the place: the call panics with
// what it gave up with, though an assertion panics, ends its goroutine or doesn't
// answer the same the second time.
func TestSayingWhereGoesWrong(t *testing.T) {
	for name, again := range map[string]func() bool{
		"panics":         func() bool { panic("the second time") },
		"ends":           func() bool { runtime.Goexit(); return true },
		"another answer": func() bool { return false },
	} {
		calls := 0
		g := MustCompile(`grammar Once { token TOP { <?{ ask($/) }> <slow> }; regex slow { [ a+ ]+ $ } }`,
			Assertion("ask", func(Match) bool {
				if calls++; calls > 1 {
					return again()
				}
				return true
			}))
		got := limitCalls(g)["Parse"](strings.Repeat("a", 30)+"b", MaxSteps(1_000))
		if want := "panic *grammar.StepLimitError: grammar Once: match too long: gave up after 1000 steps (see StepLimit)"; got != want || calls != 2 {
			t.Errorf("%s: %s, after %d calls, want %s", name, got, calls, want)
		}
	}
}

// A rule that has matched, or failed, isn't the one that a later limit is reached in,
// whatever kind of rule it is: a token, a regex, which can be gone back into, one with
// variables, a proto, whose variant is a rule too, or a built-in.
func TestARuleThatIsOverIsNotBlamed(t *testing.T) {
	kinds := map[string]string{
		"token":            `token r { x }`,
		"regex":            `regex r { x }`,
		"regex, two ways":  `regex r { x y? }`,
		"token, variable":  `token r { :my $a = 1; x }`,
		"regex, variable":  `regex r { :my $a = 1; x }`,
		"proto":            `proto token r {*}; token r:sym<a> { x }; token r:sym<b> { z }`,
		"proto, regex":     `proto regex r {*}; regex r:sym<a> { x y? }; regex r:sym<b> { z }`,
		"proto, variable":  `proto token r {*}; token r:sym<a> { :my $a = 1; x }; token r:sym<b> { z }`,
		"calls a built-in": `token r { <alpha> }`,
		"calls a proto":    `token r { <s> }; proto token s {*}; token s:sym<a> { x }`,
		"with an argument": `token r($a = 'x') { $a }`,
	}
	slow := `[ a+ ]+ $`
	for name, rule := range kinds {
		for how, top := range map[string]string{
			"matched":        `regex TOP { <r> ` + slow + ` }`,
			"in an unseen":   `regex TOP { <.r> ` + slow + ` }`,
			"failed":         `regex TOP { <!before <r> q> [ <r> q | x ` + slow + ` ] }`,
			"in a repeat":    `regex TOP { <r>+ ` + slow + ` }`,
			"in a token":     `token TOP { <r> <in> }; regex in { ` + slow + ` }`,
			"gone back into": `regex TOP { <r> [ q | ` + slow + ` ] }`,
		} {
			g := MustCompile(`grammar Over { ` + top + `; ` + rule + ` }`)
			text, want := "x"+strings.Repeat("a", 30)+"b", "TOP from line 1, column 1 "
			if how == "in a token" {
				want = "in from line 1, column 2 "
			}
			calls := limitCalls(g)
			for call, opts := range map[string][]Option{"Parse": nil, "Find": {Pos(0)}, "ParseErr": nil, "FindErr": nil, "FindAll": {Exhaustive()}} {
				for traced, o := range map[bool][]Option{false: opts, true: append(opts, Trace(io.Discard))} {
					if got := calls[call](text, append([]Option{MaxSteps(1_000)}, o...)...); !strings.Contains(got, ", in "+want) {
						t.Errorf("%s, %s, %s, traced %v: %s, want it in %s", name, how, call, traced, got, want)
					}
				}
			}
		}
	}
}
