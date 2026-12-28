package grammar

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/scalar"
)

// nativeDump is m written as Parse's match is dumped, read through Match's
// own methods and nothing else, so that comparing the two compares each. A
// match under two names is the same Match, as it's the same hash in Parse's.
func nativeDump(m Match) string {
	return nativeData(m, map[Match]*scalar.SV{}).Dump()
}

func nativeData(m Match, seen map[Match]*scalar.SV) *scalar.SV {
	if sv := seen[m]; sv != nil {
		return sv
	}
	if !m.Defined() {
		return &scalar.SV{}
	}
	h := scalar.Hash("~", m.Text(), "from", m.From(), "to", m.To())
	names := map[string]int{}
	for name := range m.Caps() {
		names[name]++
	}
	for name, n := range names {
		all := m.All(name)
		if len(all) != n || all[0] != m.Get(name) {
			panic(fmt.Sprintf("Caps gives %d of %s, All %d, and Get %v", n, name, len(all), m.Get(name)))
		}
		if m.m.sc.many[name] {
			list := scalar.Array()
			for _, one := range all {
				list.Push(nativeData(one, seen))
			}
			h.Set(name, list)
		} else {
			h.Set(name, nativeData(all[0], seen))
		}
	}
	for _, k := range m.m.sc.manyKeys { // Parse has an empty array for these
		if names[k] == 0 {
			h.Set(k, scalar.Array())
		}
	}
	if made := m.Made(); made != nil {
		h.Set("made", made)
	}
	sv := scalar.Value(h)
	seen[m] = sv
	return sv
}

// capsText is what Caps and Chunks give, for either kind of match.
func capsText(m *scalar.SV) string {
	var b strings.Builder
	for k, c := range Caps(m) {
		fmt.Fprintf(&b, "%s=%q ", k, c.At("~").Str())
	}
	for k, c := range Chunks(m) {
		if k == "~" {
			fmt.Fprintf(&b, "%q ", c.Str())
		} else {
			fmt.Fprintf(&b, "[%s=%q %v] ", k, c.At("~").Str(), c.At("from"))
		}
	}
	return b.String()
}

func nativeCapsText(m Match) string {
	var b strings.Builder
	for k, c := range m.Caps() {
		fmt.Fprintf(&b, "%s=%q ", k, c.Text())
	}
	for k, c := range m.Chunks() {
		if k == "~" {
			if c.To() <= c.From() || c.Made() != nil || nativeDump(c) != c.Scalar().Dump() {
				panic("a chunk of text isn't plain text: " + nativeDump(c))
			}
			fmt.Fprintf(&b, "%q ", c.Text())
		} else {
			fmt.Fprintf(&b, "[%s=%q %v] ", k, c.Text(), c.From())
		}
	}
	return b.String()
}

// tryNative is what f gives, or its panic, so that both routes can be seen
// to stop alike.
func tryNative(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprint("panic: ", r)
		}
	}()
	return f()
}

// Every Raku case gives the same match by either route: from Parse and
// ParseNative, and the calls beside them, with no actions, and with scalar
// ones, native ones and a mix, each run as often. The match is read through
// Match's methods, and through Scalar.
func TestNativeMatchesScalar(t *testing.T) {
	type pair struct {
		g     *Grammar
		texts []string
		acts  map[string]func(*scalar.SV) any
	}
	var pairs []pair
	var texts []string
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		pairs = append(pairs, pair{g, c.Inputs, c.Acts})
		texts = append(texts, c.Inputs...)
	}
	lists := MustCompile(`grammar L { token TOP { <kind>+ % ', ' }; token kind { <!before x> @kinds <?before ',' | $> } }`,
		NewWordList("kinds", FoldCase(), Plurals()).Add("Care Assistant").Add("nurse"))
	pairs = append(pairs, pair{pay, []string{"£45,000 - £55,000 per annum", "£5k"}, nil}, pair{lists, []string{"care assistants, Nurse"}, nil})

	compared, defined, mades, stopped := 0, 0, 0, 0
	for i, p := range pairs {
		tries := slices.Clone(p.texts)
		for j := i % 61; j < len(texts); j += 61 {
			tries = append(tries, texts[j])
		}
		for _, in := range p.texts {
			tries = append(tries, "xx "+in+" ;"+in)
		}

		// The same actions in each form, counting their calls: every rule's
		// value is its text and what its captures made, in order.
		var calls int
		scalarActs, nativeActs := map[string]func(*scalar.SV) any{}, map[string]func(Match) any{}
		for k, name := range p.g.ruleNames() {
			if k%4 == 3 {
				continue // some rules have none
			}
			scalarActs[name] = func(m *scalar.SV) any {
				calls++
				s := name + ":" + m.At("~").Str()
				for _, c := range Caps(m) {
					s += "(" + c.At("made").Str() + ")"
				}
				return s
			}
			nativeActs[name] = func(m Match) any {
				calls++
				s := name + ":" + m.Text()
				for _, c := range m.Caps() {
					s += "(" + scalar.Value(c.Made()).Str() + ")"
				}
				return s
			}
		}
		sets := map[string][2]any{"none": {nil, nil}, "scalar": {scalarActs, scalarActs}, "native": {scalarActs, nativeActs}, "native in Parse": {nativeActs, scalarActs}}
		if p.acts != nil {
			sets["the case's"] = [2]any{p.acts, p.acts}
		}
		for _, name := range slices.Sorted(maps.Keys(sets)) {
			set := sets[name]
			for _, text := range tries {
				for _, call := range []struct {
					name   string
					scalar func() []*scalar.SV
					native func() []Match
				}{
					{"Parse", func() []*scalar.SV { return []*scalar.SV{p.g.Parse(text, Actions(set[0]))} },
						func() []Match { return []Match{p.g.ParseNative(text, Actions(set[1]))} }},
					{"Subparse", func() []*scalar.SV { return []*scalar.SV{p.g.Subparse(text, Actions(set[0]))} },
						func() []Match { return []Match{p.g.SubparseNative(text, Actions(set[1]))} }},
					{"Find", func() []*scalar.SV { return []*scalar.SV{p.g.Find(text, Actions(set[0]))} },
						func() []Match { return []Match{p.g.FindNative(text, Actions(set[1]))} }},
					{"FindAll", func() []*scalar.SV { return p.g.FindAll(text, Actions(set[0]), Overlap()).Items() },
						func() []Match { return p.g.FindAllNative(text, Actions(set[1]), Overlap()) }},
				} {
					var read, viaScalar strings.Builder
					calls = 0
					want := tryNative(func() string {
						var b strings.Builder
						for _, m := range call.scalar() {
							b.WriteString(m.Dump() + capsText(m))
							if m.Defined() {
								defined++
							}
							if m.At("made").Defined() {
								mades++
							}
						}
						return b.String()
					})
					wantCalls := calls
					calls = 0
					got := tryNative(func() string {
						ms := call.native()
						for _, m := range ms {
							read.WriteString(nativeDump(m) + nativeCapsText(m))
							viaScalar.WriteString(m.Scalar().Dump() + capsText(m.Scalar()))
						}
						return read.String()
					})
					where := fmt.Sprintf("%s.%s(%q), actions %s", p.g.Name(), call.name, text, name)
					if got != want {
						t.Fatalf("%s:\n native: %s\n scalar: %s", where, got, want)
					}
					if strings.HasPrefix(want, "panic: ") {
						stopped++
					} else if viaScalar.String() != want {
						t.Fatalf("%s, Scalar:\n native: %s\n scalar: %s", where, viaScalar.String(), want)
					}
					if calls != wantCalls {
						t.Fatalf("%s: %d action calls, want %d", where, calls, wantCalls)
					}
					compared++
				}
			}
		}
	}
	t.Logf("%d compared, %d matches, %d of them made values, %d panics", compared, defined, mades, stopped)
	if compared < 10_000 || defined < 5_000 || mades < 1_000 {
		t.Error("too few compared")
	}
}

// Actions of both forms, as one value's methods, read what each other made,
// by either route.
type mixedActions struct{ calls *int }

func (a mixedActions) Num(m Match) any { *a.calls++; return len(m.Text()) }
func (a mixedActions) Amount(m *scalar.SV) any {
	*a.calls++
	return m.At("num.made").Int() * 10
}
func (a mixedActions) TOP(m Match) any {
	*a.calls++
	return fmt.Sprintf("%v and %v", m.Get("min").Made(), m.Get("max").Made())
}

func TestMixedActions(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <min=amount> '-' <max=amount> }; token amount { <num> }; token num { \d+ } }`)
	calls := 0
	acts := Actions(mixedActions{&calls})
	if got := g.Parse("12-345", acts).At("made").Str(); got != "20 and 30" || calls != 5 {
		t.Errorf("Parse made %q in %d calls", got, calls)
	}
	calls = 0
	m := g.ParseNative("12-345", acts)
	if got := fmt.Sprint(m.Made()); got != "20 and 30" || calls != 5 {
		t.Errorf("ParseNative made %q in %d calls", got, calls)
	}
	if got := m.Scalar().At("min.num.made").Int(); got != 2 || calls != 5 {
		t.Errorf("Scalar: %d, after %d calls", got, calls)
	}
}

// Made is what the action returned, not a copy or a scalar of it.
func TestMadeAsReturned(t *testing.T) {
	type figure struct{ n int }
	want := &figure{7}
	g := MustCompile(`grammar G { token TOP { x } }`)
	m := g.ParseNative("x", Actions(map[string]func(Match) any{"TOP": func(Match) any { return want }}))
	if m.Made() != any(want) {
		t.Errorf("made %#v", m.Made())
	}
}

// No match reads as nothing, however far it's read.
func TestNoMatchNative(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { x <y>? }; token y { y } }`)
	for _, m := range []Match{{}, g.ParseNative("z"), g.ParseNative("x", Pos(9)), g.FindNative(""), g.ParseNative("x").Get("y"), g.ParseNative("x").Get("nope")} {
		if m.Defined() || m.Get("a").Get("b").Text() != "" || m.String() != "" || m.All("a") != nil || m.Made() != nil || m.From() != 0 || m.To() != 0 || m.Scalar().Defined() {
			t.Errorf("%#v isn't nothing", m)
		}
		for range m.Caps() {
			t.Error("a capture of no match")
		}
		for range m.Chunks() {
			t.Error("a chunk of no match")
		}
	}
	if all := g.FindAllNative("zzz"); all != nil {
		t.Errorf("FindAllNative = %v", all)
	}
}
