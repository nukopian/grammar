package grammar

import (
	"fmt"
	"reflect"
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
