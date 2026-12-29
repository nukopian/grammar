package grammar

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nukopian/scalar"
)

// textKind reads its own text, and says so; jsonKind its own JSON; bothKind
// either.
type textKind struct{ Read string }

func (k *textKind) UnmarshalText(b []byte) error {
	if strings.HasPrefix(string(b), "9") {
		return errors.New("no nines")
	}
	k.Read = "text " + string(b)
	return nil
}

type jsonKind struct{ Read string }

func (k *jsonKind) UnmarshalJSON(b []byte) error {
	if strings.HasPrefix(string(b), `"9`) {
		return errors.New("no nines")
	}
	k.Read = "json " + string(b)
	return nil
}

type bothKind struct{ Read string }

func (k *bothKind) UnmarshalText(b []byte) error { k.Read = "text " + string(b); return nil }
func (k *bothKind) UnmarshalJSON(b []byte) error {
	if b[0] == '{' {
		return errors.New("no objects")
	}
	k.Read = "json " + string(b)
	return nil
}

// The struct shapes filled from the grammar in TestToNativeMatchesTo.
type (
	namedText string
	count     int8
	nameMap   map[namedText]any
	inner     struct{ N, Unit string }
	Embedded  struct {
		Num  float64
		Word string
	}
	hidden struct{ Num, Word string }
	loop   struct {
		Item []loop
		Num  *loop
		*Embedded
	}
	tagged struct {
		A    string   `json:"num"`
		B    []string `json:"item,omitempty"`
		C    any      `json:"word"`
		Skip string   `json:"-"`
	}
	foldedNames struct {
		NUM  string
		Num  int `json:"nUm"`
		ITEM [2]string
		Word *string
	}
	embeds struct {
		*Embedded
		Item []any
	}
	embedsHidden struct {
		*hidden
		Item []any
	}
	clash struct {
		Embedded
		hidden
		Item [5]*string
	}
	twice struct { // both fill one field, in the captures' order
		Item [3]string
	}
	numbers struct {
		Num  int8
		Item []float32
		Word uint
	}
	ints struct {
		Num  count
		Item []int64
		Pair struct{ N float64 }
	}
	bools     struct{ Num, Word bool }
	byteLists struct {
		Num  []byte
		Item [][]byte
	}
	loose struct {
		Num  scalar.SV
		Word *scalar.SV
		Item *scalar.AV
		Pair *scalar.HV
	}
	looseWrong struct {
		Num  scalar.AV
		Pair scalar.AV
	}
	selves struct {
		Num  textKind
		Item []textKind
		Word *jsonKind
		Pair jsonKind
	}
	selvesMany struct {
		Item textKind
	}
	jsonMany struct{ Item jsonKind }
	boths    struct {
		Num, Word bothKind
		Item      []*bothKind
	}
	pairs struct {
		Pair  *inner
		Pairs []inner
		Deep  map[string]map[string]string
	}
	odd struct {
		Num  chan int
		Word fmt.Stringer
	}
	PlainNum struct{ Num string }
	TagNum   struct {
		Text string `json:"Num"`
	}
	tagWins struct { // the tagged of two as deep
		PlainNum
		TagNum
	}
	neither struct { // two as deep, and neither tagged
		PlainNum
		hidden
	}
	Selfish struct { // embeds itself
		*Selfish
		Num, Word string
	}
	pairText struct{ Pair, Num textKind }
	timed    struct {
		Num  time.Time
		Word *big.Rat
	}
)

// same compares what To and ToNative give for a T: the value, or the error.
func same[T any](ms []*scalar.SV, ns []Match) (msg string, ok bool) {
	show := func(v any, err error) string {
		var de *scalar.DecodeError
		if errors.As(err, &de) {
			err = fmt.Errorf("at %q: %s", de.Path, de.Msg)
		}
		return fmt.Sprintf("%s, error %v", showValue(reflect.ValueOf(v)), err)
	}
	for i := range ms {
		a, errA := To[T](ms[i])
		b, errB := ToNative[T](ns[i])
		if x, y := show(a, errA), show(b, errB); x != y {
			return fmt.Sprintf("%T of %s:\n To:       %s\n ToNative: %s", a, ms[i].Dump(), x, y), false
		}
		ok = ok || errA == nil
	}
	all := scalar.Array()
	for _, m := range ms {
		all.Push(m)
	}
	a, errA := ToAll[T](all)
	b, errB := ToAllNative[T](ns)
	if x, y := show(a, errA), show(b, errB); x != y {
		return fmt.Sprintf("%T:\n ToAll:       %s\n ToAllNative: %s", a, x, y), false
	}
	return "", ok
}

// sameFilled compares them only where To gives a value, for a T that reads
// text, which ToNative can fill where To can't.
func sameFilled[T any](ms []*scalar.SV, ns []Match) (msg string, ok bool) {
	for i := range ms {
		a, err := To[T](ms[i])
		if err != nil {
			continue
		}
		ok = true
		b, err := ToNative[T](ns[i])
		if x, y := showValue(reflect.ValueOf(a)), showValue(reflect.ValueOf(b)); x != y || err != nil {
			return fmt.Sprintf("%T of %s:\n To:       %s\n ToNative: %s, error %v", a, ms[i].Dump(), x, y, err), false
		}
	}
	return "", ok
}

// showValue writes v whole, following pointers, with nil told from empty.
func showValue(v reflect.Value) string {
	if !v.IsValid() {
		return "nil"
	}
	if v.Kind() == reflect.Pointer && v.IsNil() {
		// Said here, as fmt recovers from a fault to say it of a Stringer,
		// and on Windows a recovered fault can crash Go (golang/go#81238).
		return "nil"
	}
	if v.CanInterface() {
		switch x := v.Interface().(type) {
		case *scalar.SV:
			return unshared(x).Dump()
		case *scalar.AV:
			return unshared(scalar.Value(x)).Dump()
		case *scalar.HV:
			return unshared(scalar.Value(x)).Dump()
		case scalar.SV:
			return unshared(&x).Dump()
		case scalar.AV:
			return unshared(scalar.Value(&x)).Dump()
		case scalar.HV:
			return unshared(scalar.Value(&x)).Dump()
		case fmt.Stringer:
			return fmt.Sprint(x)
		}
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return "nil"
		}
		return "&" + showValue(v.Elem())
	case reflect.Struct:
		s := v.Type().String() + "{"
		for i := range v.NumField() {
			s += v.Type().Field(i).Name + ":" + showValue(v.Field(i)) + " "
		}
		return s + "}"
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return "nil"
		}
		s := "["
		for i := range v.Len() {
			s += showValue(v.Index(i)) + " "
		}
		return s + "]"
	case reflect.Map:
		if v.IsNil() {
			return "nil"
		}
		keys := map[string]string{}
		for _, k := range v.MapKeys() {
			keys[showValue(k)] = showValue(v.MapIndex(k))
		}
		return fmt.Sprintf("%q", keys)
	}
	return fmt.Sprintf("%#v", v)
}

// unshared is s with an array or hash that's in it twice as two, as Dump
// shows which are one. To's fields share the match's copy of what an action
// made, and ToNative, which has no match to share, gives each its own.
func unshared(s *scalar.SV) *scalar.SV {
	switch s.Ref() {
	case "ARRAY":
		out := scalar.Array()
		for i := range s.AV().Length() {
			out.Push(unshared(s.Get(i)))
		}
		return scalar.Value(out)
	case "HASH":
		out := scalar.Hash()
		for _, k := range s.HV().Keys().StrSlice() {
			out.Set(k, unshared(s.Get(k)))
		}
		return scalar.Value(out)
	}
	return s
}

var sameAs = []func([]*scalar.SV, []Match) (string, bool){
	same[string], same[namedText], same[int], same[count], same[uint], same[float32], same[float64], same[bool], same[any], same[*string], same[**int],
	same[[]string], same[[]byte], same[[2]string], same[map[string]any], same[nameMap], same[map[string]string], same[map[int]string], same[map[bool]string],
	same[map[string]*inner], same[map[string][]string], same[fmt.Stringer], same[error], same[chan int],
	same[scalar.SV], same[*scalar.SV], same[*scalar.HV], same[*scalar.AV], same[jsonKind], same[json.RawMessage],
	same[tagged], same[foldedNames], same[embeds], same[embedsHidden], same[clash], same[twice], same[numbers], same[ints], same[bools], same[byteLists],
	same[loose], same[looseWrong], same[selves], same[selvesMany], same[jsonMany], same[pairs], same[odd], same[*tagged], same[loop], same[inner], same[Embedded], same[Selfish], sameFilled[boths], sameFilled[timed], sameFilled[bothKind], sameFilled[textKind], sameFilled[pairText], same[tagWins], same[neither],
}

// ToNative and ToAllNative give what To and ToAll give, the value or the
// error, for many shapes of T: over a grammar made to fill them, with
// actions that return all sorts of things, and every Raku case.
func TestToNativeMatchesTo(t *testing.T) {
	compared, filled := 0, 0
	check := func(g *Grammar, text string, acts Option) {
		t.Helper()
		for _, find := range []bool{false, true} {
			var ms []*scalar.SV
			var ns []Match
			if find {
				ms, ns = g.FindAll(text, acts).Items(), g.FindAllNative(text, acts)
			} else {
				ms, ns = []*scalar.SV{g.Parse(text, acts)}, []Match{g.ParseNative(text, acts)}
			}
			for _, same := range sameAs {
				msg, ok := same(ms, ns)
				if msg != "" {
					t.Fatalf("%s on %q: %s", g.Name(), text, msg)
				}
				compared++
				if ok && len(ms) > 0 {
					filled++
				}
			}
		}
	}

	g := MustCompile(`grammar G {
		token TOP   { <num> [ ' ' <word> ]? [ ' ' <pair> ]? [ ', ' <item> ]* [ '; ' <pairs=pair> ]* [ ' /' <deep> ]? }
		token num   { <[-+.\d]>+ [e \d+]? }
		token word  { <[a..z =]>+? <?before ' ' | ',' | ';' | $> }
		token item  { <[\w.]>+ }
		token pair  { <n=num> '|' <unit=word> }
		token deep  { <odd-key=pair> }
	}`)
	made := []any{nil, "8200", "", " 42 ", "45,000", 7, -7, 300, int64(9), uint8(3), 1.5, math.NaN(), math.Inf(1), 1e300, float32(2.5), true, false,
		[]string{"a", "b"}, []any{1, nil}, map[string]any{"n": 1, "unit": "k"}, []byte("xy"), (*int)(nil), &scalar.SV{}, scalar.Value("12"),
		scalar.Hash("num", 3), scalar.Array(1, "2"), time.Unix(0, 0).UTC(), inner{"1", "x"}, namedText("nm"), count(4), json.Number("12")}
	for _, text := range []string{"42", "9 word", "-7 dGVzdA==", "1.5 ab, 1, 2.5, x", "007, 300, 9", "1e3", "18446744073709551615, 99999999999999999999",
		"9223372036854775807, 123456789012345678", ".5", "5.", "1.2.3", "+4 true", "1 2|k; 3|m; 4|n", "0, 0, 1, 2, 3, 4, 5", "1 ab 2|k, a /3|z", "1 /2|k", "nope"} {
		check(g, text, Actions(nil))
		for _, v := range made {
			for _, rule := range []string{"num", "word", "item", "pair", "deep", "TOP"} {
				check(g, text, Actions(map[string]func(Match) any{rule: func(Match) any { return v }}))
			}
		}
	}
	lists := MustCompile(`grammar L { token TOP { <item>+ % ', ' [' x' <num=item>]? }; token item { @kinds } }`, NewWordList("kinds", FoldCase(), Plurals()).Add("Care Assistant").Add("nurse"))
	for _, text := range []string{"care assistants, Nurse", "NURSES xNurse"} {
		check(lists, text, Actions(nil))
	}
	cases := MustCompile(`grammar C { token TOP { [<Item=n> ' ']+ '/' [' ' <item=n>]+ }; token n { \d+ } }`)
	for _, text := range []string{"1 2 3 / 4", "1 / 2 3 4 5", "1 2 3 4 5 6 / 7 8"} {
		check(cases, text, Actions(nil)) // two lists that fill one field
	}
	for _, c := range rakuCases {
		g, err := Compile(c.Src, c.uses()...)
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range c.Inputs {
			if tryNative(func() string { g.Parse(text, Actions(c.Acts)); g.FindAll(text, Actions(c.Acts)); return "" }) != "" {
				continue
			}
			check(g, text, Actions(c.Acts))
		}
	}
	t.Logf("%d compared, %d of them filled", compared, filled)
	if compared < 50_000 || filled < 10_000 {
		t.Error("too few compared")
	}
}

// A type that reads its own text gets it, captures or not, where To can't
// give it any; and one that reads JSON as well gets its captures first.
func TestToNativeReadsText(t *testing.T) {
	g := MustCompile(`grammar G { token TOP { <num>+ % ' ' [ ' ' <word> ]? }; token num { <d>+ [ '-' <d> ]* }; token d { \d }; token word { <l>+ }; token l { <[a..z]> } }`)
	type both struct {
		Num  []textKind
		Word *bothKind
	}
	got, err := ToNative[both](g.ParseNative("12-3 45 abc"))
	if want := "grammar.both{Num:[grammar.textKind{Read:\"text 12-3\" } grammar.textKind{Read:\"text 45\" } ] Word:&grammar.bothKind{Read:\"text abc\" } }"; err != nil || showValue(reflect.ValueOf(got)) != want {
		t.Errorf("got %s, %v", showValue(reflect.ValueOf(got)), err)
	}
	if _, err := To[both](g.Parse("12-3 45 abc")); err == nil {
		t.Error("To filled it too: say so in the reference")
	}
	if one, err := ToNative[textKind](g.ParseNative("1 2 a")); err != nil || one.Read != "text 1 2 a" {
		t.Errorf("got %v, %v", one, err)
	}
	_, err = ToNative[both](g.ParseNative("12 95"))
	var de *scalar.DecodeError
	if !errors.As(err, &de) || de.Path != "num[1]" || de.Msg != "no nines" {
		t.Errorf("error %v", err)
	}
	if _, err := ToNative[string](Match{}); !errors.Is(err, ErrNoMatch) {
		t.Errorf("no match: %v", err)
	}
	if all, err := ToAllNative[string](nil); all == nil || len(all) != 0 || err != nil {
		t.Errorf("no matches: %#v, %v", all, err)
	}
	type day struct{ Num []time.Time }
	dates := MustCompile(`grammar D { token TOP { <num>+ }; token num { <y=n> '-' <m=n> '-' <d=n> 'T00:00:00Z' }; token n { \d+ } }`)
	if d, err := ToNative[day](dates.ParseNative("2026-12-28T00:00:00Z")); err != nil || d.Num[0].Day() != 28 {
		t.Errorf("a time: %v, %v", d, err)
	}
}

// What's read as a number directly is what scalar reads.
func checkPlain(t *testing.T, s string) {
	t.Helper()
	if n, ok := plainInt(s); ok {
		if want, err := scalar.To[int64](scalar.Value(s)); err != nil || n != want {
			t.Errorf("plainInt(%q) = %d, want %d, %v", s, n, want, err)
		}
	}
	if n, ok := plainFloat(s); ok {
		if want, err := scalar.To[float64](scalar.Value(s)); err != nil || math.Float64bits(n) != math.Float64bits(want) {
			t.Errorf("plainFloat(%q) = %v, want %v, %v", s, n, want, err)
		}
	}
}

func FuzzPlainNumbers(f *testing.F) {
	for _, s := range []string{"", "0", "007", "45000", "18.50", ".5", "5.", "1.2.3", "1e3", "-1", "+1", " 1", "999999999999999999", "9999999999999999999", strings.Repeat("9", 400), "0." + strings.Repeat("0", 400) + "1", strconv.Itoa(1<<53+1) + ".0"} {
		f.Add(s)
	}
	f.Fuzz(checkPlain)
}

func BenchmarkToNative(b *testing.B) {
	type Pay struct {
		Min, Max struct {
			Num string
		}
		Period string
	}
	g := MustCompile(`grammar P { token TOP { <min=amount> ' - ' <max=amount> ' ' <period> }; token amount { '£' <num> }; token num { <[\d,]>+ }; token period { 'per ' \w+ } }`)
	const text = "£45,000 - £55,000 per annum"
	b.Run("To", func(b *testing.B) {
		b.ReportAllocs()
		m := g.Parse(text)
		for b.Loop() {
			if _, err := To[Pay](m); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("To/native", func(b *testing.B) {
		b.ReportAllocs()
		m := g.ParseNative(text)
		for b.Loop() {
			if _, err := To[Pay](m); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("ToNative", func(b *testing.B) {
		b.ReportAllocs()
		m := g.ParseNative(text)
		for b.Loop() {
			if _, err := ToNative[Pay](m); err != nil {
				b.Fatal(err)
			}
		}
	})
}
