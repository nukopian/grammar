package grammar

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/nukopian/scalar"
)

// A pay grammar whose <max> and <k> need not match.
var ownPay = MustCompile(`grammar OwnPay { token TOP { <min=money> ['-' <max=money>]? }; token money { '£' <num> <k>? }; token num { \d+ }; token k { k } }`)

type scalarActs = map[string]func(*scalar.SV) any
type nativeActs = map[string]func(Match) any

// kept are the ways an action can return a table it keeps: as it is, as a
// scalar that refers to it, and inside a value made afresh, whether scalar's
// or Go's.
func kept(table *scalar.HV) map[string]func() any {
	return map[string]func() any{
		"a hash":             func() any { return table },
		"a scalar":           func() any { return scalar.Value(table) },
		"an array":           func() any { return scalar.Array(scalar.Value(table)) },
		"a new hash":         func() any { return scalar.Hash("t", scalar.Value(table)) },
		"a Go map":           func() any { return map[string]any{"t": table} },
		"a Go slice":         func() any { return []any{table} },
		"a Go slice's value": func() any { return []*scalar.SV{scalar.Value(table)} },
	}
}

// under reads what isn't there, throughout a match and what its actions made.
func under(m *scalar.SV) {
	for _, path := range []string{"min", "money[0]"} {
		m.At(path + ".k.nope.x").Defined()
		underMade(m.At(path + ".made"))
	}
	m.At("max.num.~").Str()
	m.Get("max").HV().Get("k").HV().Get("x")
}

// underMade is under for a value that holds the table, as kept returns it.
func underMade(made *scalar.SV) {
	in := []*scalar.SV{made}
	switch made.Ref() {
	case "HASH":
		in = append(in, made.Get("t"))
	case "ARRAY":
		in = []*scalar.SV{made.Get(0), made.Get(5)}
	}
	for _, v := range in {
		v.At("nope.x.y").Defined()
		v.Get("d").HV().Get("nope").HV().Get("x")
		v.Exists("other", "x")
	}
}

// Nothing a parse does writes to scalar data an action keeps, by any call,
// whichever kind of action returned it, and whether it's read by another
// action, a code assertion or the caller. The race detector checks that
// goroutines can share it. Reading what isn't there adds nothing to the
// match, inside an action or out.
func TestActionsKeepTheirData(t *testing.T) {
	table := scalar.Hash("k", 1)
	table.Set("d", scalar.Hash("e", 1, "list", scalar.Value(scalar.Array(1, 2))))
	js := func(v any) string {
		out, err := json.Marshal(v)
		if err != nil {
			t.Error(err)
		}
		return string(out)
	}
	before := js(table)
	checked := MustCompile(`grammar Checked { token TOP { <min=money> <?{ read($/) }> <?{ named($/) }> ['-' <max=money>]? }; token money { '£' <num> <k>? }; token num { \d+ }; token k { k } }`,
		Assertion("read", func(m *scalar.SV) bool { under(m); return true }),
		Assertion("named", func(m *scalar.SV) bool { underMade(m.At("min.made")); return true }, "min"))
	for name, value := range kept(table) {
		read := func(m *scalar.SV) any { under(m); return "read" }
		scalarBoth := Actions(scalarActs{"money": func(*scalar.SV) any { return value() }, "TOP": read})
		nativeOne := Actions(nativeActs{"money": func(Match) any { return value() }})
		mixed := Actions(mixedActs{value})
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				for range 10 {
					var ms []*scalar.SV
					for _, acts := range []Option{scalarBoth, nativeOne, mixed} {
						e, err := ownPay.ParseErr("£1", acts)
						if err != nil {
							t.Error(err)
						}
						two, twoNative := ownPay.Parse("£1-£2", acts), ownPay.ParseNative("£1-£2", acts).Scalar()
						if two.Get("max").Exists("k") || !two.Exists("max", "made") || !twoNative.Exists("max", "made") {
							t.Errorf("%s: £1-£2 is %s and %s", name, two.Dump(), twoNative.Dump())
						}
						ms = append(ms, ownPay.Parse("£1", acts), ownPay.Find("x £1", acts), ownPay.FindAll("£1 £2", acts).Get(1), e,
							ownPay.ParseNative("£1", acts).Scalar(), ownPay.FindAllNative("£1", acts)[0].Scalar(),
							checked.Parse("£1", acts), checked.ParseNative("£1", acts).Scalar())
					}
					for _, m := range ms {
						dump := m.Dump()
						under(m)
						if m.Exists("max") || m.Exists("min", "k") {
							t.Errorf("%s: a capture that didn't match is there: %s", name, m.Dump())
						}
						if m.Dump() != dump {
							t.Errorf("%s: reading changed the match: %s", name, m.Dump())
						}
						if made := m.At("min.made"); !made.Defined() || made.AutovivifiesDeeply() {
							t.Errorf("%s: made is %s", name, made.Dump())
						}
					}
				}
			})
		}
		wg.Wait()
		if got := js(table); got != before {
			t.Fatalf("%s: a parse changed the table: %s", name, got)
		}
		if !table.Autovivifies() || !table.AutovivifiesDeeply() || !table.Get("d").HV().Autovivifies() || !table.At("d.list").AV().Autovivifies() {
			t.Fatalf("%s: a parse turned the table's autovivification off", name)
		}
	}
}

// mixedActs has a native action for money and a scalar one for TOP, which
// reads what it made.
type mixedActs struct{ value func() any }

func (a mixedActs) Money(Match) any      { return a.value() }
func (a mixedActs) TOP(m *scalar.SV) any { under(m); return "read" }

// A list is changed while searches go on as the guide's "Changing a word list while a
// program runs" does it: each search has one grammar or another, whole, and never a
// mixture. Each list maps all its phrases to its own number, so a mixture would show.
func TestListSwappedWhileSearching(t *testing.T) {
	build := func(n int) *Grammar {
		l := NewWordList("roles", FoldCase(), Plurals())
		for i := range 20 + n%5 {
			l.AddAs(fmt.Sprint(n), fmt.Sprintf("role %c", 'a'+i))
		}
		return MustCompile(`grammar G { token TOP { << @roles >> } }`, l)
	}
	var current atomic.Pointer[Grammar]
	current.Store(build(0))
	var wg sync.WaitGroup
	done := make(chan struct{})
	for range 4 {
		wg.Go(func() {
			last := 0
			for {
				var n []string
				for _, m := range current.Load().FindAll("Role A, role b and ROLE T").All() {
					n = append(n, m.At("made").Str())
				}
				now := -1
				if len(n) == 3 && n[0] == n[1] && n[1] == n[2] {
					now, _ = strconv.Atoi(n[0])
				}
				if now < last {
					t.Errorf("a search found %q, after one that had list %d", n, last)
					return
				}
				last = now
				select {
				case <-done:
					return
				default:
				}
			}
		})
	}
	for n := range 200 {
		current.Store(build(n + 1))
	}
	close(done)
	wg.Wait()
}

// Goroutines can each read their own match throughout, listing its keys and
// writing it out too, when an action returns one table to them all: copied,
// or shared because it's read-only. One that's only quiet isn't safe to
// share, as listing a hash's keys keeps their order, so the documents say to
// lock it.
func TestMatchesReadAtOnce(t *testing.T) {
	newTable := func() *scalar.HV {
		h := scalar.Hash("a", 1, "b", 2)
		h.Set("d", scalar.Hash("x", 1, "y", 2))
		return h
	}
	for name, table := range map[string]*scalar.HV{"copied": newTable(), "read-only": newTable().Autovivify(false).Lock()} {
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				for range 50 {
					for _, acts := range []Option{
						Actions(scalarActs{"money": func(*scalar.SV) any { return table }}),
						Actions(nativeActs{"money": func(Match) any { return table }}),
					} {
						m := ownPay.Parse("£1", acts)
						under(m)
						made := m.At("min.made").HV()
						if made.Keys().Length() != 3 || !strings.Contains(m.Dump(), "y") {
							t.Errorf("%s: %s", name, m.Dump())
						}
						for range made.All() {
						}
						if _, err := json.Marshal(m); err != nil {
							t.Error(err)
						}
						if _, err := To[map[string]any](m); err != nil {
							t.Error(err)
						}
						if (made == table) != (name == "read-only") {
							t.Errorf("%s: shared is %v", name, made == table)
						}
					}
				}
			})
		}
		wg.Wait()
	}
}

// A match's made is its own copy, so a change to it isn't one to the
// action's data; and data that's quiet already is shared, not copied.
func TestMadeIsTheMatchs(t *testing.T) {
	table := scalar.Hash("k", 1)
	quiet := scalar.Hash("k", 1).Autovivify(false)
	for name, get := range map[string]func(o Option) *scalar.SV{
		"Parse":              func(o Option) *scalar.SV { return ownPay.Parse("£1", o) },
		"ParseNative.Scalar": func(o Option) *scalar.SV { return ownPay.ParseNative("£1", o).Scalar() },
	} {
		for kind, act := range map[string]func(h *scalar.HV) Option{
			"scalar": func(h *scalar.HV) Option { return Actions(scalarActs{"money": func(*scalar.SV) any { return h }}) },
			"native": func(h *scalar.HV) Option { return Actions(nativeActs{"money": func(Match) any { return h }}) },
		} {
			m := get(act(table))
			m.At("min.made.k").Set(2)
			m.At("min.made.new").Set(3)
			if got := table.Dump(); got != scalar.Hash("k", 1).Dump() {
				t.Fatalf("%s, %s action: writing to made changed the table: %s", name, kind, got)
			}
			if m := get(act(quiet)); m.At("min.made").HV() != quiet {
				t.Errorf("%s, %s action: data that's quiet already was copied", name, kind)
			}
		}
	}
	// What several native actions made goes in together, once: the copy a
	// scalar action above them reads is the one in the result.
	for _, text := range []string{"£1", "£1-£2"} {
		var read *scalar.HV
		m := ownPay.Parse(text, Actions(readsMade{table, &read}))
		if made := m.At("min.made").HV(); made != read || made == table {
			t.Errorf("%s: the result's made is the one the action above read: %v, is the table: %v", text, made == read, made == table)
		}
		if !table.Autovivifies() {
			t.Fatalf("%s: a parse turned the table's autovivification off", text)
		}
	}
	if m := ownPay.ParseNative("£1", Actions(scalarActs{"money": func(*scalar.SV) any { return table }})); m.Get("min").Made() != any(table) {
		t.Error("a native match's Made isn't what the action returned")
	}
}

// readsMade has a native action return table, and a scalar one keep the copy
// of it that it reads.
type readsMade struct {
	table *scalar.HV
	read  **scalar.HV
}

func (a readsMade) Money(Match) any { return a.table }
func (a readsMade) TOP(m *scalar.SV) any {
	*a.read = m.At("min.made").HV()
	return nil
}

// What an action made is copied once, however deep the matches above it, so
// building data from the inside out doesn't slow with the square of its
// depth: twice the depth allocates about twice as much.
func TestNestedMadeCopiedOnce(t *testing.T) {
	list := MustCompile(`grammar List { token TOP { <item> }; token item { \w [ ',' <item> ]? } }`)
	acts := Actions(scalarActs{"item": func(m *scalar.SV) any {
		h := scalar.Hash("v", m.At("~").Str()[:1])
		if m.Exists("item") {
			h.Set("next", m.At("item.made"))
		}
		return h
	}})
	// A native action reads what the one below it returned, itself, and not
	// the match's copy: copying each on its own copied the innermost once for
	// every match above it. Found by the wash-up before v0.10.1.
	native := Actions(nativeActs{"item": func(m Match) any {
		h := scalar.Hash("v", m.Text()[:1])
		if of := m.Get("item"); of.Defined() {
			h.Set("next", of.Made())
		}
		return h
	}})
	for name, get := range map[string]func(text string) *scalar.SV{
		"scalar actions":         func(text string) *scalar.SV { return list.Parse(text, acts) },
		"native actions":         func(text string) *scalar.SV { return list.Parse(text, native) },
		"native actions, Scalar": func(text string) *scalar.SV { return list.ParseNative(text, native).Scalar() },
	} {
		allocs := func(n int) float64 {
			text := strings.Repeat("a,", n) + "a"
			return testing.AllocsPerRun(5, func() { get(text) })
		}
		// Not under the race detector, whose own allocations vary: see raceEnabled.
		if a, b := allocs(50), allocs(200); !raceEnabled && b > 5*a {
			t.Errorf("%s: four times the depth took %v allocations, from %v", name, b, a)
		}
		m := get("a,b,c")
		if got := fmt.Sprint(m.At("item.made.next.next.v"), m.At("item.item.made").HV() == m.At("item.made.next").HV()); got != "c true" {
			t.Errorf("%s: nested made values: %s", name, got)
		}
		if made := m.At("item.made"); made.Autovivifies() || made.AutovivifiesDeeply() {
			t.Errorf("%s: made has autovivification on", name)
		}
	}
}

// BenchmarkActions parses pay with actions that return each kind of value:
// what a scalar one costs is its copy.
func BenchmarkActions(b *testing.B) {
	g := MustCompile(`grammar P { token TOP { <min=amount> ' - ' <max=amount> ' ' <period> }; token amount { '£' <num> }; token num { <[\d,]>+ }; token period { 'per ' \w+ } }`)
	text := func(m *scalar.SV) any { return strings.ReplaceAll(m.At("~").Str(), ",", "") }
	table := func() *scalar.HV {
		h := scalar.Hash()
		for i := range 1000 {
			h.Set(fmt.Sprint(i), i)
		}
		return h
	}
	big, readOnly := table(), table().Autovivify(false).Lock()
	for _, c := range []struct {
		name string
		acts scalarActs
	}{
		{"none", nil},
		{"text", scalarActs{"num": text}},
		{"hash", scalarActs{"TOP": func(m *scalar.SV) any {
			return scalar.Hash("min", m.At("min.num.~").Str(), "max", m.At("max.num.~").Str(), "period", m.At("period.~").Str())
		}}},
		{"nested", scalarActs{"num": text,
			"amount": func(m *scalar.SV) any { return scalar.Hash("n", m.At("num.made").Str()) },
			"TOP":    func(m *scalar.SV) any { return scalar.Hash("min", m.At("min.made"), "max", m.At("max.made")) }}},
		{"table", scalarActs{"period": func(*scalar.SV) any { return big }}},
		{"read-only table", scalarActs{"period": func(*scalar.SV) any { return readOnly }}},
	} {
		var opts []Option
		if c.acts != nil {
			opts = append(opts, Actions(c.acts))
		}
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if !g.Parse("£45,000 - £55,000 per annum", opts...).Defined() {
					b.Fatal("no match")
				}
			}
		})
	}
}

// Reading what an action made by path, from a native match, copies it as
// Parse's match has it copied: the action's own data stays as it was, still
// autovivifies, and can be shared by goroutines, each reading its own match.
// Data that's quiet already is shared, not copied.
func TestNativeAtKeepsTheirData(t *testing.T) {
	table := scalar.Hash("k", 1)
	table.Set("d", scalar.Hash("e", 1))
	quiet := scalar.Hash("k", 1).Autovivify(false)
	before := table.Dump()
	var wg sync.WaitGroup
	for name, value := range kept(table) {
		acts := Actions(nativeActs{"money": func(Match) any { return value() }})
		for range 2 {
			wg.Go(func() {
				m := ownPay.ParseNative("£1", acts)
				underMade(m.At("min.made"))
				for _, path := range []string{"min", "money", "min.made.t", "min.made[0]"} {
					m.At(path).At("nope.x.y").Defined()
				}
				if m.At("min.made").Dump() != ownPay.Parse("£1", acts).At("min.made").Dump() {
					t.Errorf("%s: made is %s", name, m.At("min.made").Dump())
				}
				if made := m.At("min.made"); made.Ref() == "HASH" {
					made.Get("k").Set(2)
					made.At("t.k").Set(2)
				}
			})
		}
	}
	wg.Wait()
	if table.Dump() != before || !table.Autovivifies() || !table.Get("d").Autovivifies() {
		t.Errorf("reading by path changed the action's data: %s, autovivifies %v", table.Dump(), table.Autovivifies())
	}
	if m := ownPay.ParseNative("£1", Actions(nativeActs{"money": func(Match) any { return quiet }})); m.At("min.made").HV() != quiet {
		t.Error("data that's quiet already was copied")
	}
}
