package grammar

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/nukopian/scalar"
)

// Found by the wash-up before v0.10.0.

var washupPay = MustCompile(`grammar G { token TOP { <min=money> ['-' <max=money>]? }; token money { '£' <num> <k>? }; token num { \d+ }; token k { k } }`)

func nativeAct(rule string, fn func(Match) any) Option {
	return Actions(map[string]func(Match) any{rule: fn})
}

// A Match can be read from several goroutines, whatever its actions
// returned: Scalar turned autovivification off in the scalar data one
// returned, which is a write, and changed what Made gives.
func TestMadeDataShared(t *testing.T) {
	for _, made := range []any{scalar.Hash("a", scalar.Array(1, 2)), scalar.Value(scalar.Hash("b", 1)), scalar.Array(1), map[string]any{"a": 1}} {
		m := washupPay.ParseNative("£1-£2", nativeAct("money", func(Match) any { return made }))
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				for range 20 {
					_ = m.Scalar().Dump()
					if _, err := ToNative[struct{ Min, Max any }](m); err != nil {
						t.Error(err)
					}
					if _, err := ToNative[struct{ Money []*scalar.SV }](m); err != nil {
						t.Error(err)
					}
				}
			})
		}
		wg.Wait()
	}
	table := scalar.Hash()
	m := washupPay.ParseNative("£1", nativeAct("money", func(Match) any { return table }))
	m.Scalar()
	table.At("x.y").Set(1) // makes x, unless autovivification is off
	if got := table.At("x.y").Int(); got != 1 {
		t.Errorf("Scalar changed the action's own hash: %s", table.Dump())
	}
}

// What the documents say of an action that returns scalar data it keeps: a
// Clone of it can be returned to several goroutines, and the native calls
// don't write to it. The race detector checks the first part of each.
func TestActionsSharedTable(t *testing.T) {
	table := scalar.Hash()
	table.Set("a", scalar.Array(1, 2))
	cloned := Actions(map[string]func(*scalar.SV) any{"money": func(*scalar.SV) any { return table.Clone() }})
	nativeCloned := nativeAct("money", func(Match) any { return table.Clone() })
	shared := nativeAct("money", func(Match) any { return table })
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				for _, acts := range []Option{cloned, nativeCloned} {
					if got := washupPay.Parse("£1-£2", acts).At("max.made.a[1]").Int(); got != 2 {
						t.Errorf("made %d", got)
					}
					washupPay.FindAll("£1 £2", acts)
				}
				washupPay.ParseNative("£1-£2", shared)
				washupPay.FindAllNative("£1 £2", shared)
			}
		})
	}
	wg.Wait()
	if !table.Autovivifies() || !table.AutovivifiesDeeply() {
		t.Error("the action's own table was changed")
	}
}

// A Match an action returns is worth its text in scalar data, as a Match
// is in Raku, where it was an empty hash; and one that isn't there is
// nothing.
func TestMadeMatch(t *testing.T) {
	type pay struct{ Min, Max int }
	acts := nativeAct("money", func(m Match) any { return m.Get("num") })
	for name, got := range map[string]string{
		"Parse":    washupPay.Parse("£45-£55", acts).At("max.made").Dump(),
		"Scalar":   washupPay.ParseNative("£45-£55", acts).Scalar().At("max.made").Dump(),
		"in a map": scalar.Value(map[string]any{"m": washupPay.ParseNative("£45-£55").Get("max").Get("num")}).At("m").Dump(),
	} {
		if strings.Trim(strings.TrimSpace(got), `"`) != "55" {
			t.Errorf("%s: made %s", name, got)
		}
	}
	a, errA := To[pay](washupPay.Parse("£45-£55", acts))
	b, errB := ToNative[pay](washupPay.ParseNative("£45-£55", acts))
	if a != (pay{45, 55}) || a != b || errA != nil || errB != nil {
		t.Errorf("To %v %v, ToNative %v %v", a, errA, b, errB)
	}

	missing := nativeAct("money", func(m Match) any { return m.Get("k") })
	if made := washupPay.ParseNative("£45", missing).Get("min").Made(); made != nil {
		t.Errorf("made %#v of a capture that isn't there", made)
	}
	if made := washupPay.Parse("£45", missing).At("min.made"); made.Defined() {
		t.Errorf("made %s of a capture that isn't there", made.Dump())
	}

	// A match that holds itself, or a struct that does, doesn't go round for
	// ever.
	type kept struct{ M Match }
	for _, fn := range []func(Match) any{func(m Match) any { return m }, func(m Match) any { return kept{m} }, func(m Match) any { return []Match{m} }} {
		if got := washupPay.Parse("£45", nativeAct("TOP", fn)).At("made").Dump(); !strings.Contains(got, "45") {
			t.Errorf("made %s", got)
		}
	}
	if b, err := json.Marshal(washupPay.ParseNative("£45").Get("min")); string(b) != `"£45"` || err != nil {
		t.Errorf("as JSON, %s, %v", b, err)
	}
}

// A Match field keeps its capture, where it was silently left empty.
func TestToNativeKeepsMatch(t *testing.T) {
	type pay struct {
		Min   *Match
		Max   Match
		Money []Match
	}
	g := washupPay
	acts := nativeAct("num", func(m Match) any { return len(m.Text()) })
	got, err := ToNative[pay](g.ParseNative("£45-£5", acts))
	if err != nil || got.Min == nil || got.Min.Text() != "£45" || got.Max.Get("num").Made() != 1 || got.Max.From() != 4 {
		t.Errorf("%+v, %v", got, err)
	}
	if got, err := ToNative[pay](g.ParseNative("£45")); err != nil || got.Max.Defined() {
		t.Errorf("%+v, %v", got, err)
	}
	list, err := ToNative[struct{ Num []Match }](MustCompile(`grammar L { token TOP { <num>+ % ',' }; token num { \d+ } }`).ParseNative("1,22"))
	if err != nil || fmt.Sprint(list.Num) != "[1 22]" {
		t.Errorf("%v, %v", list, err)
	}
	if ms, err := ToAllNative[Match](g.FindAllNative("£1 £2k")); err != nil || fmt.Sprint(ms) != "[£1 £2k]" {
		t.Errorf("%v, %v", ms, err)
	}
}

// A map of actions of the wrong type is an error, where it was silently no
// actions; and one whose type has a name works.
func TestActionMapTypes(t *testing.T) {
	type nativeActs map[string]func(Match) any
	type scalarActs map[string]func(*scalar.SV) any
	native, sc := func(Match) any { return "made" }, func(*scalar.SV) any { return "made" }
	for _, acts := range []any{nativeActs{"TOP": native}, scalarActs{"TOP": sc}} {
		if got := washupPay.ParseNative("£1", Actions(acts)).Made(); got != "made" {
			t.Errorf("%T made %v", acts, got)
		}
	}
	for _, acts := range []any{map[string]any{"TOP": native, "num": sc}, map[string]func(Match) string{}, map[string]func(scalar.SV) any{}} {
		got := tryNative(func() string { return washupPay.Parse("£1", Actions(acts)).Dump() })
		if want := fmt.Sprintf("panic: grammar: Actions was given a %T", acts); !strings.HasPrefix(got, want) {
			t.Errorf("%T gave %s", acts, got)
		}
	}
	if got := washupPay.Parse("£1", Actions(methodMap{})).At("made").Str(); got != "by method" {
		t.Errorf("a map with methods made %q", got)
	}
}

type methodMap map[string]int

func (methodMap) TOP(Match) any { return "by method" }
