package grammar

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"unsafe"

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

	compared, defined, mades, stopped, failed := 0, 0, 0, 0, 0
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
		for _, text := range tries {
			want := tryNative(func() string { return fmt.Sprintf("%q", p.g.Split(text).StrSlice()) })
			if got := tryNative(func() string { return fmt.Sprintf("%q", p.g.SplitNative(text)) }); got != want {
				t.Fatalf("%s.Split(%q): native %s, scalar %s", p.g.Name(), text, got, want)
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
					scalar func() ([]*scalar.SV, error)
					native func() ([]Match, error)
				}{
					{"Parse", func() ([]*scalar.SV, error) { return []*scalar.SV{p.g.Parse(text, Actions(set[0]))}, nil },
						func() ([]Match, error) { return []Match{p.g.ParseNative(text, Actions(set[1]))}, nil }},
					{"Subparse", func() ([]*scalar.SV, error) { return []*scalar.SV{p.g.Subparse(text, Actions(set[0]))}, nil },
						func() ([]Match, error) { return []Match{p.g.SubparseNative(text, Actions(set[1]))}, nil }},
					{"Find", func() ([]*scalar.SV, error) { return []*scalar.SV{p.g.Find(text, Actions(set[0]))}, nil },
						func() ([]Match, error) { return []Match{p.g.FindNative(text, Actions(set[1]))}, nil }},
					{"FindAll", func() ([]*scalar.SV, error) { return p.g.FindAll(text, Actions(set[0]), Overlap()).Items(), nil },
						func() ([]Match, error) { return p.g.FindAllNative(text, Actions(set[1]), Overlap()), nil }},
					{"ParseErr", func() ([]*scalar.SV, error) {
						m, err := p.g.ParseErr(text, Actions(set[0]))
						return []*scalar.SV{m}, err
					},
						func() ([]Match, error) { m, err := p.g.ParseErrNative(text, Actions(set[1])); return []Match{m}, err }},
					{"SubparseErr", func() ([]*scalar.SV, error) {
						m, err := p.g.SubparseErr(text, Actions(set[0]))
						return []*scalar.SV{m}, err
					},
						func() ([]Match, error) {
							m, err := p.g.SubparseErrNative(text, Actions(set[1]))
							return []Match{m}, err
						}},
					{"FindErr", func() ([]*scalar.SV, error) {
						m, err := p.g.FindErr(text, Actions(set[0]))
						return []*scalar.SV{m}, err
					},
						func() ([]Match, error) { m, err := p.g.FindErrNative(text, Actions(set[1])); return []Match{m}, err }},
					{"FindAllErr", func() ([]*scalar.SV, error) {
						all, err := p.g.FindAllErr(text, Actions(set[0]))
						return all.Items(), err
					},
						func() ([]Match, error) { return p.g.FindAllErrNative(text, Actions(set[1])) }},
				} {
					if strings.HasSuffix(call.name, "Err") && name != "scalar" && name != "native" {
						continue // those two take every route that the errors' calls have of their own
					}
					var read, viaScalar strings.Builder
					calls = 0
					want := tryNative(func() string {
						var b strings.Builder
						ms, err := call.scalar()
						if err != nil {
							failed++
						}
						fmt.Fprintf(&b, "%#v ", err) // every field
						for _, m := range ms {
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
						ms, err := call.native()
						fmt.Fprintf(&read, "%#v ", err)
						fmt.Fprintf(&viaScalar, "%#v ", err)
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
	t.Logf("%d compared, %d matches, %d of them made values, %d panics, %d errors", compared, defined, mades, stopped, failed)
	if compared < 10_000 || defined < 5_000 || mades < 1_000 || failed < 1_000 {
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

// A native call that says why says the same where a limit is reached, an
// option changes the search, or a variable isn't declared, and gives no match.
func TestNativeErrorsAgree(t *testing.T) {
	g := MustCompile(`grammar G { regex TOP { <a>+ '!' }; regex a { \w+ } }`)
	unset := MustCompile(`grammar U { token TOP { a <b> }; token b { "$*GONE" } }`)
	text := strings.Repeat("a", 30)
	reached := map[string]int{}
	defer func(steps, depth int) { StepLimit, DepthLimit = steps, depth }(StepLimit, DepthLimit)
	for _, limits := range [][2]int{{100_000, DepthLimit}, {500, DepthLimit}, {100_000, 40}} {
		StepLimit, DepthLimit = limits[0], limits[1]
		for _, c := range []struct {
			g    *Grammar
			text string
			opts []Option
		}{
			{g, "ab!", nil}, {g, "ab", nil}, {g, "", nil}, {g, "ab", []Option{Pos(1)}}, {g, "ab", []Option{Pos(9)}}, {g, "-- ab", []Option{Rule("a")}},
			{g, text, nil}, {g, "ab! " + text + " !", nil}, {g, "ab! cd!", []Option{Overlap()}}, {g, "ab!", []Option{Exhaustive()}}, {g, text, []Option{Exhaustive()}}, {g, "ab " + text, []Option{Exhaustive()}}, {unset, "ab", nil}, {unset, "ab", []Option{With("GONE", "b")}},
		} {
			for name, call := range map[string]func() (string, string, error, error, bool){
				"ParseErr": func() (string, string, error, error, bool) {
					m, err := c.g.ParseErr(c.text, c.opts...)
					n, nerr := c.g.ParseErrNative(c.text, c.opts...)
					return m.Dump(), n.Scalar().Dump(), err, nerr, n.Defined()
				},
				"SubparseErr": func() (string, string, error, error, bool) {
					m, err := c.g.SubparseErr(c.text, c.opts...)
					n, nerr := c.g.SubparseErrNative(c.text, c.opts...)
					return m.Dump(), n.Scalar().Dump(), err, nerr, n.Defined()
				},
				"FindErr": func() (string, string, error, error, bool) {
					m, err := c.g.FindErr(c.text, c.opts...)
					n, nerr := c.g.FindErrNative(c.text, c.opts...)
					return m.Dump(), n.Scalar().Dump(), err, nerr, n.Defined()
				},
				"FindAllErr": func() (string, string, error, error, bool) {
					all, err := c.g.FindAllErr(c.text, c.opts...)
					alln, nerr := c.g.FindAllErrNative(c.text, c.opts...)
					var a, b string
					for _, m := range all.Items() {
						a += m.Dump()
					}
					for _, m := range alln {
						b += m.Scalar().Dump()
					}
					return a, b, err, nerr, alln != nil
				},
			} {
				want, got, err, nerr, found := call()
				if got != want || !reflect.DeepEqual(nerr, err) || found != (err == nil) {
					t.Errorf("%s.%s(%q), limits %v:\n native %s, %v\n scalar %s, %v", c.g.Name(), name, c.text, limits, got, nerr, want, err)
				}
				reached[fmt.Sprintf("%T", err)]++
			}
		}
	}
	for _, kind := range []string{"<nil>", "*grammar.ParseError", "*grammar.StepLimitError", "*grammar.DepthLimitError", "*grammar.VariableError"} {
		if reached[kind] == 0 {
			t.Errorf("no call gave a %s, only %v", kind, reached)
		}
	}
}

// atPaths are paths to read from match m: every one that it has, what follows
// each, whether it's there or not, and some that no match has.
func atPaths(m *scalar.SV) []string {
	paths := []string{"", "$", "$.~", "~", "from", "to", "made", "nope", "nope.~", "nope[0].made", "[0]", "[-1]", "0", "0.~", "[0].~"}
	for _, p := range realPaths(m, "") {
		paths = append(paths, p)
		for _, next := range []string{".~", ".0", "[0]", "[-1]", "[-1].~", "[-9]", "[9]", ".k", ".k[1]", ".k.0", `["~"]`, "{made}", ".-1.from"} {
			paths = append(paths, p+next)
		}
	}
	return paths
}

// sameAt fails unless every path reads alike from m and n, the same match by
// either route, and gives how many of them led to something.
func sameAt(t *testing.T, m *scalar.SV, n Match) (there int) {
	t.Helper()
	for _, path := range atPaths(m) {
		want, got := m.At(path), n.At(path)
		if got.Dump() != want.Dump() || got.Kind() != want.Kind() || got.Or("none").Dump() != want.Or("none").Dump() {
			t.Fatalf("%q in %q:\n native: %s\n scalar: %s", path, n, got.Dump(), want.Dump())
		}
		if got.Defined() {
			there++
		}
		exists := func(v *scalar.SV) string {
			return tryNative(func() string { return fmt.Sprint(v.Exists("x", "y")) }) + tryNative(func() string { return fmt.Sprint(v.Exists(0)) })
		}
		if want, got := exists(want), exists(got); got != want {
			t.Fatalf("%q in %q: Exists is %s, and for scalar data %s", path, n, got, want)
		}
		if got.At("x.y").Defined() || got.At("[1].y").Defined() || got.Dump() != want.Dump() {
			t.Fatalf("%q in %q: reading on from it made something: %s", path, n, got.Dump())
		}
	}
	return there
}

// At reads every path of a native match as scalar's At does in Parse's: those
// the match has, those it hasn't, and into what the actions made.
func TestNativeAtMatchesScalar(t *testing.T) {
	made := func(text string) any {
		switch len(text) % 6 {
		case 0:
			return map[string]any{"k": []any{text, 7}, "0": "zero", "~": "own"}
		case 1:
			return []any{text, map[string]any{"k": 1.5}}
		case 2:
			return text
		case 3:
			return scalar.Value(map[string]any{"k": text})
		case 4:
			return nil
		}
		return struct {
			K string `json:"k"`
		}{text}
	}
	reads, there := 0, 0
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		acts := map[string]func(Match) any{}
		for name := range g.rules {
			if len(name)%3 != 0 { // some matches have no made value
				acts[name] = func(m Match) any { return made(m.Text()) }
			}
		}
		for _, text := range c.Inputs {
			for _, opts := range [][]Option{nil, {Actions(acts)}, {Actions(c.Acts)}} {
				there += sameAt(t, g.Parse(text, opts...), g.ParseNative(text, opts...))
				all, alln := g.FindAll(text, opts...), g.FindAllNative(text, opts...)
				for i, m := range all.All() {
					there += sameAt(t, m, alln[i])
					reads++
				}
				reads++
			}
		}
	}
	t.Logf("%d matches read, %d paths that led somewhere", reads, there)
	if reads < 1_000 || there < 10_000 {
		t.Error("too few read")
	}
}

// A path that isn't written properly panics as scalar's At does, and reading a
// match that isn't there gives undef, and stays that way.
func TestNativeAtEdges(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <a>* <b>? }; token a { a }; token b { b* } }`)
	m, n := g.Parse("aa"), g.ParseNative("aa")
	for _, path := range []string{"a..b", "a[", "a[x]", "a.", ".", "{a", "$x"} {
		want := tryNative(func() string { return m.At(path).Dump() })
		for _, n := range []Match{n, {}} {
			if got := tryNative(func() string { return n.At(path).Dump() }); got != want || !strings.HasPrefix(got, "panic: ") {
				t.Errorf("%q: native %s, scalar %s", path, got, want)
			}
		}
	}
	if none := (Match{}).At("a[0].~"); none.Defined() || none.Or("none").Str() != "none" || none.At("b").Defined() || none.Defined() {
		t.Errorf("no match: %s", none.Dump())
	}
	n.At("a[0]").HV().Set("~", "changed")
	if got := n.At("a[0].~").Str(); got != "a" {
		t.Errorf("writing to what At gave changed the match: %q", got)
	}
	for _, c := range []struct {
		m    Match
		want string
	}{{n.Get("a"), "a"}, {n.Get("b"), ""}, {n.Get("c"), "none"}, {n.Get("c").Get("d"), "none"}, {Match{}, "none"}} {
		if got := c.m.TextOr("none"); got != c.want {
			t.Errorf("TextOr gave %q, want %q", got, c.want)
		}
	}
	for name, use := range map[string]string{"~": "Text()", "from": "From()", "to": "To()", "made": "Made()"} {
		if !slices.Contains(reserved, name) {
			t.Errorf("%s isn't reserved", name)
		}
		for _, n := range []Match{n, {}} {
			if got := tryNative(func() string { return n.Get(name).Text() }); !strings.HasPrefix(got, "panic: grammar: Match.Get(") || !strings.Contains(got, use) {
				t.Errorf("Get(%q): %s", name, got)
			}
			if got := tryNative(func() string { return fmt.Sprint(n.All(name)) }); !strings.HasPrefix(got, "panic: grammar: Match.All(") || !strings.Contains(got, use) {
				t.Errorf("All(%q): %s", name, got)
			}
		}
	}
	for _, name := range reserved {
		if got := tryNative(func() string { return n.Get(name).Text() }); !strings.HasPrefix(got, "panic: ") {
			t.Errorf("Get(%q) didn't panic, and it's reserved", name)
		}
	}
}

// The paths kept are bounded, however many a program reads, and from however
// many goroutines.
func TestKnownPathsBounded(t *testing.T) {
	n := MustCompile(`grammar G { token TOP { <a>+ }; token a { a } }`).ParseNative("aa")
	var wg sync.WaitGroup
	for w := range 4 {
		wg.Go(func() {
			for i := range maxKnownPaths {
				if got := n.At(fmt.Sprintf("a[%d].~", i*4+w)).Defined(); got != (i*4+w < 2) {
					t.Errorf("a[%d] is there: %v", i*4+w, got)
				}
			}
		})
	}
	wg.Wait()
	kept := 0
	knownPaths.Range(func(any, any) bool { kept++; return true })
	if kept == 0 || kept > maxKnownPaths+4 {
		t.Errorf("%d paths are kept", kept)
	}
	if n := knownCount.Load(); n > maxKnownPaths+4 { // or each new path would empty it again
		t.Errorf("the count is %d, with %d paths kept", n, kept)
	}
}

// A path that's kept is a copy, so that one cut from a long text doesn't keep
// the rest of it in memory.
func TestKnownPathsKeepNoText(t *testing.T) {
	n := MustCompile(`grammar G { token TOP { <a>+ }; token a { a } }`).ParseNative("aa")
	text := "a[1].~ " + strings.Repeat("x", 1000)
	path, _, _ := strings.Cut(text, " ")
	kept := 0
	knownPaths.Clear()
	if (Match{}).At(path).Defined() { // no match reads through the same cache
		t.Fatal("no match has a capture")
	}
	if knownPaths.Range(func(any, any) bool { kept++; return true }); kept != 1 {
		t.Errorf("no match kept %d paths here, so scalar's cache has it", kept)
	}
	if got := n.At(path).Str(); got != "a" {
		t.Fatalf("%q", got)
	}
	inText := func(s string) bool {
		at, start := uintptr(unsafe.Pointer(unsafe.StringData(s))), uintptr(unsafe.Pointer(unsafe.StringData(text)))
		return s != "" && at >= start && at < start+uintptr(len(text))
	}
	kept = 0
	knownPaths.Range(func(k, v any) bool {
		kept++
		if inText(k.(string)) {
			t.Errorf("the path %q is part of the text", k)
		}
		for _, st := range v.([]scalar.AtStep) {
			if inText(st.Key) {
				t.Errorf("the step %q is part of the text", st.Key)
			}
		}
		return true
	})
	if kept != 1 {
		t.Errorf("%d paths kept", kept)
	}
}

// Split takes no more allocations than adding its pieces in pairs does, as it
// did in v0.11.0: added one at a time, it took one more for every piece.
func TestSplitAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector changes what's allocated")
	}
	g := MustCompile(`grammar C { token TOP { ',' ' '? } }`)
	text := strings.Repeat("Go, SQL,Perl, ", 50)
	native := testing.AllocsPerRun(50, func() { g.SplitNative(text) })
	both := testing.AllocsPerRun(50, func() { g.Split(text) })
	pieces := float64(g.Split(text).Length())
	t.Logf("%v pieces, %v allocations, %v native", pieces, both, native)
	if both > native+1.6*pieces {
		t.Errorf("Split took %v allocations for %v pieces, and SplitNative %v", both, pieces, native)
	}
}

// A native call writes the trace that its scalar one does, once, whether it finds
// a match, finds none, or reaches a limit.
func TestNativeTraces(t *testing.T) {
	t.Run("matching", func(t *testing.T) { sameTraces(t) })
	t.Run("limited", func(t *testing.T) {
		defer func(steps int) { StepLimit = steps }(StepLimit)
		StepLimit = 20
		sameTraces(t)
	})
}

func sameTraces(t *testing.T) {
	compared, wrote := 0, 0
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		n := g.Native()
		for _, text := range append([]string{"", "zz"}, c.Inputs...) {
			for name, calls := range map[string][2]func(...Option){
				"Parse":       {func(o ...Option) { g.Parse(text, o...) }, func(o ...Option) { n.Parse(text, o...) }},
				"Subparse":    {func(o ...Option) { g.Subparse(text, o...) }, func(o ...Option) { n.Subparse(text, o...) }},
				"Find":        {func(o ...Option) { g.Find(text, o...) }, func(o ...Option) { n.Find(text, o...) }},
				"FindAll":     {func(o ...Option) { g.FindAll(text, o...) }, func(o ...Option) { n.FindAll(text, o...) }},
				"ParseErr":    {func(o ...Option) { g.ParseErr(text, o...) }, func(o ...Option) { n.ParseErr(text, o...) }},
				"SubparseErr": {func(o ...Option) { g.SubparseErr(text, o...) }, func(o ...Option) { n.SubparseErr(text, o...) }},
				"FindErr":     {func(o ...Option) { g.FindErr(text, o...) }, func(o ...Option) { n.FindErr(text, o...) }},
				"FindAllErr":  {func(o ...Option) { g.FindAllErr(text, o...) }, func(o ...Option) { n.FindAllErr(text, o...) }},
				"Split":       {func(o ...Option) { g.Split(text, o...) }, func(o ...Option) { n.Split(text, o...) }},
			} {
				trace := func(call func(...Option)) string { // whether or not it panics
					var b strings.Builder
					tryNative(func() string { call(Actions(c.Acts), Trace(&b)); return "" })
					return b.String()
				}
				want, got := trace(calls[0]), trace(calls[1])
				if got != want {
					t.Fatalf("%s.%s(%q) wrote:\n%s\nand its scalar form:\n%s", g.Name(), name, text, got, want)
				}
				if plain, ok := strings.CutSuffix(name, "Err"); ok && strings.HasPrefix(name, "Find") {
					if once := trace(func(o ...Option) { reflect.ValueOf(g).MethodByName(plain).Call(traceArgs(text, o)) }); got != once {
						t.Fatalf("%s.%s(%q) wrote:\n%s\nand %s:\n%s", g.Name(), name, text, got, plain, once)
					}
				}
				compared++
				if got != "" {
					wrote++
				}
			}
		}
	}
	if compared < 10_000 || wrote < 5_000 {
		t.Errorf("only %d compared, and %d wrote anything", compared, wrote)
	}
}

func traceArgs(text string, opts []Option) []reflect.Value {
	in := []reflect.Value{reflect.ValueOf(text)}
	for _, o := range opts {
		in = append(in, reflect.ValueOf(o))
	}
	return in
}

// The two places where what Parse gives and what a native match gives differ, or
// writing to one goes further than the match, as Actions and At say.
func TestWritingToAMatch(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <a> }; token a { \w } }`)
	writes := Actions(map[string]func(*scalar.SV) any{
		"a":   func(m *scalar.SV) any { m.HV().Set("extra", "x"); return 1 },
		"TOP": func(m *scalar.SV) any { return "saw " + m.At("a.extra").Str() },
	})
	m, n := g.Parse("q", writes), g.ParseNative("q", writes)
	if m.At("made").Str() != "saw x" || n.At("made").Str() != "saw x" {
		t.Errorf("an action above one that wrote: %s, and native %s", m.At("made"), n.At("made"))
	}
	if m.At("a.extra").Str() != "x" || n.At("a.extra").Defined() || n.Scalar().At("a.extra").Defined() {
		t.Errorf("what an action wrote: %s, and native %s", m.At("a.extra").Dump(), n.At("a.extra").Dump())
	}
	type wrote struct {
		A struct {
			Extra string `json:"extra"`
		} `json:"a"`
	}
	only := Actions(map[string]func(*scalar.SV) any{"a": func(m *scalar.SV) any { m.HV().Set("extra", "x"); return nil }})
	inner := MustCompile(`grammar I { token TOP { <a> }; token a { <b> }; token b { \w } }`)
	fromScalar, err := To[wrote](inner.Parse("q", only))
	fromNative, err2 := To[wrote](inner.ParseNative("q", only))
	if err != nil || err2 != nil || fromScalar.A.Extra != "x" || fromNative.A.Extra != "" {
		t.Errorf("To of what an action wrote: %v, %v, and native %v, %v", fromScalar, err, fromNative, err2)
	}
	for _, shared := range []bool{false, true} { // whether autovivification is off already
		kept := scalar.Hash("k", "v")
		if shared {
			kept.Autovivify(false)
		}
		n := g.ParseNative("q", Actions(map[string]func(Match) any{"a": func(Match) any { return kept }}))
		n.At("a.made").HV().Set("k", "written")
		if got := kept.Get("k").Str() == "written"; got != shared {
			t.Errorf("shared %v: writing to what At gave wrote to the action's own: %v", shared, got)
		}
	}
}

// What a path costs, against Get, and against scalar data.
func BenchmarkMatchAt(b *testing.B) {
	g := MustCompile(`grammar Pay { rule TOP { <min=money> '–' <max=money> per <unit> }
    token money { '£' <amount=num> <k>? }; token num { \d+ [ ',' \d+ ]* }; token k { k }; token unit { \w+ } }`)
	const text = "£45k – £55,000 per year"
	m, n := g.Parse(text), g.ParseNative(text)
	if m.At("max.amount.~").Str() != "55,000" || n.At("max.amount.~").Str() != "55,000" {
		b.Fatal("no match")
	}
	b.Run("text/At", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = n.At("max.amount.~").Str()
		}
	})
	b.Run("text/Get", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = n.Get("max").Get("amount").Text()
		}
	})
	b.Run("text/scalar At", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = m.At("max.amount.~").Str()
		}
	})
	four := []string{"min.amount.~", "min.k.~", "max.amount.~", "unit.~"}
	b.Run("parse/scalar At", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			m := g.Parse(text)
			for _, p := range four {
				_ = m.At(p).Str()
			}
		}
	})
	b.Run("parse/At", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			m := g.ParseNative(text)
			for _, p := range four {
				_ = m.At(p).Str()
			}
		}
	})
	b.Run("parse/Get", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			m := g.ParseNative(text)
			_, _, _, _ = m.Get("min").Get("amount").Text(), m.Get("min").Get("k").Text(), m.Get("max").Get("amount").Text(), m.Get("unit").Text()
		}
	})
}
