package grammar

import (
	"cmp"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/nukopian/scalar"
)

// To fills a T from a match, of either kind, so a grammar fills a struct
// directly:
//
//	title, err := grammar.To[Title](g.Parse(text))
//
// It reduces a match that's scalar data with Values, and converts it with
// scalar.To. It fills a T from a native match, a Match, as ToNative does, which
// comes to the same, sooner, but for what a scalar action wrote to the match it
// was given, as Actions says.
//
// It returns ErrNoMatch if there's no match, so a failed parse isn't mistaken
// for an empty T; otherwise its errors are scalar.To's.
func To[T any, M *scalar.SV | Match](m M) (T, error) {
	switch m := any(m).(type) {
	case Match:
		return ToNative[T](m)
	case *scalar.SV:
		if m.Defined() {
			return scalar.To[T](Values(m))
		}
	}
	var zero T
	return zero, ErrNoMatch
}

// ToAll is To for what FindAll gives, from an ordinary grammar or a native one:
// it converts each match, and gives them as a []T, in order, so a word list's
// canonical values come back as Go strings:
//
//	kinds, err := grammar.ToAll[string](g.FindAll(text))
//
// No match gives an empty slice; its errors are scalar.To's, which name
// the match by its index. Raku's nearest idiom is @matches».made.
func ToAll[T any, M *scalar.AV | []Match](matches M) ([]T, error) {
	if native, ok := any(matches).([]Match); ok {
		return ToAllNative[T](native)
	}
	all, _ := any(matches).(*scalar.AV)
	return scalar.To[[]T](all.Map(func(m *scalar.SV) any { return Values(m) }))
}

// ToNative is To for a native match alone: it fills a T from it directly, with
// no scalar data built:
//
//	pay, err := grammar.ToNative[Pay](g.ParseNative(text, acts))
//
// Each match, at every level, gives its made value, or else its captures,
// or else its text, as Values says, and they convert as scalar.To converts
// them, so ToNative gives what To gives, less anything a scalar action wrote to
// the match it was given, as Actions says. It does one thing more: a type
// with an UnmarshalText method is given the match's text even where the
// match has captures, so an Amount that reads "£45k" needs no action. And a
// Match field keeps the capture itself, for the parts to be read later.
//
// It returns ErrNoMatch for no match; otherwise its errors are scalar.To's.
func ToNative[T any](m Match) (T, error) {
	var out T
	if !m.Defined() {
		return out, ErrNoMatch
	}
	if err := (filler{m.src}).match(m.m, reflect.ValueOf(&out).Elem(), nil); err != nil {
		var zero T
		return zero, err
	}
	return out, nil
}

// ToAllNative is ToAll for FindAllNative: it converts each match as
// ToNative does, and gives them in order. No match gives an empty slice, and
// an error names the match by its index.
func ToAllNative[T any](matches []Match) ([]T, error) {
	out := make([]T, len(matches))
	for i, m := range matches {
		f, v, at := filler{m.src}, reflect.ValueOf(&out[i]).Elem(), &spot{index: i}
		var err error
		if m.Defined() {
			err = f.match(m.m, v, at)
		} else {
			err = f.decode(&scalar.SV{}, v, at) // as ToAll takes an undef one
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// filler fills Go values from the matches in a text, by the rules of
// scalar's Decode, given what Values makes of each. The commonest
// conversions are done here, and the rest left to Decode itself, so that
// its rules needn't be copied.
type filler struct{ src *source }

// spot is where a value is in the match, for an error: a capture's name,
// or, with none, an index in a list. It's only written out if there's an
// error.
type spot struct {
	up    *spot
	key   string
	index int
}

// path is p as a path for scalar's At, followed by rest, a path from there.
func (p *spot) path(rest string) string {
	for ; p != nil; p = p.up {
		if rest != "" && rest[0] != '[' && rest[0] != '{' {
			rest = "." + rest
		}
		switch {
		case p.key == "":
			rest = "[" + strconv.Itoa(p.index) + "]" + rest
		case isPathKey(p.key):
			rest = p.key + rest
		default:
			rest = "{" + strings.NewReplacer(`\`, `\\`, `}`, `\}`).Replace(p.key) + "}" + rest
		}
	}
	return rest
}

// isPathKey reports whether At takes key after a dot as it is.
func isPathKey(key string) bool {
	for i, r := range key {
		if r != '_' && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// decode has scalar convert sv, for what isn't done here.
func (f filler) decode(sv *scalar.SV, v reflect.Value, at *spot) error {
	err := sv.Decode(v.Addr().Interface())
	var de *scalar.DecodeError
	if at != nil && errors.As(err, &de) {
		return &scalar.DecodeError{Path: at.path(de.Path), Msg: de.Msg}
	}
	return err
}

// values is m's captures and what's in them as Values gives them, for Decode
// to read.
func (f filler) values(m *mnode) *scalar.SV {
	b := &builder{in: f.src.in, built: map[*mnode]*scalar.SV{}}
	return Values(b.build(m))
}

// match fills v from m: from its made value, if it has one, or else its
// captures, or else its text.
func (f filler) match(m *mnode, v reflect.Value, at *spot) error {
	if v.Type() == matchType {
		v.Set(reflect.ValueOf(Match{f.src, m}))
		return nil
	}
	t := typeOf(v.Type())
	if made := (Match{f.src, m}).Made(); made != nil {
		if t.plain {
			switch made := made.(type) {
			case string:
				if v.Kind() == reflect.String {
					v.SetString(made)
					return nil
				}
			case float64:
				if v.Kind() == reflect.Float64 {
					v.SetFloat(made)
					return nil
				}
			case int:
				if v.CanInt() && !v.OverflowInt(int64(made)) {
					v.SetInt(int64(made))
					return nil
				}
			}
		}
		if sv := scalar.Value(made); sv.Defined() {
			return f.decode(sv, v, at)
		}
	}
	if !m.hasCaptures() {
		return f.text(string(f.src.in[m.from:m.to]), t, v, at)
	}
	switch {
	case t.json:
		// To gives such a type its captures as JSON, so what it makes of
		// those comes first.
		err := f.decode(f.values(m), v, at)
		if err != nil && t.text {
			v.SetZero()
			return f.unmarshal(string(f.src.in[m.from:m.to]), v, at)
		}
		return err
	case t.text:
		return f.unmarshal(string(f.src.in[m.from:m.to]), v, at)
	case t.loose:
	case v.Kind() == reflect.Pointer:
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		return f.match(m, v.Elem(), at)
	case v.Kind() == reflect.Struct:
		return f.fields(m, t, v, at)
	case v.Kind() == reflect.Map && v.Type().Key().Kind() == reflect.String:
		return f.entries(m, v, at)
	}
	return f.decode(f.values(m), v, at)
}

// hasCaptures reports whether m has any captures, or a list that could have
// had some, which Values makes an empty array.
func (m *mnode) hasCaptures() bool {
	if len(m.sc.manyKeys) > 0 {
		return true
	}
	for c := m.caps; c != nil; c = c.next {
		if c.key != listSpan && c.key != startMark {
			return true
		}
	}
	return false
}

// keys are the names of m's captures, sorted, as Decode takes them, so that
// of several that don't fit, the error is about the same one.
func (m *mnode) keys(room []string) []string {
	keys := append(room, m.sc.manyKeys...)
	for c := m.caps; c != nil; c = c.next {
		if c.key != listSpan && c.key != startMark && !m.sc.many[c.key] && !slices.Contains(keys, c.key) {
			keys = append(keys, c.key)
		}
	}
	slices.Sort(keys)
	return keys
}

// fields fills the struct v from m's captures.
func (f filler) fields(m *mnode, t *typeInfo, v reflect.Value, at *spot) error {
	var room [16]string
	for _, key := range m.keys(room[:0]) {
		index, ok := t.field(key)
		if !ok {
			continue // a capture with no field
		}
		fv, err := fieldByIndex(v, index)
		if err != nil {
			return &scalar.DecodeError{Path: (&spot{up: at, key: key}).path(""), Msg: err.Error()}
		}
		if err := f.capture(m, key, fv, &spot{up: at, key: key}); err != nil {
			return err
		}
	}
	return nil
}

// entries fills the map v from m's captures.
func (f filler) entries(m *mnode, v reflect.Value, at *spot) error {
	if v.IsNil() {
		v.Set(reflect.MakeMap(v.Type()))
	}
	for _, key := range m.keys(nil) {
		k := reflect.New(v.Type().Key()).Elem()
		k.SetString(key)
		elem := reflect.New(v.Type().Elem()).Elem()
		if err := f.capture(m, key, elem, &spot{up: at, key: key}); err != nil {
			return err
		}
		v.SetMapIndex(k, elem)
	}
	return nil
}

// capture fills v from m's capture called key: a match, or a list of them,
// if it can match more than once.
func (f filler) capture(m *mnode, key string, v reflect.Value, at *spot) error {
	if !m.sc.many[key] {
		for c := m.caps; c != nil; c = c.next {
			if c.key == key {
				return f.match(c.m, v, at)
			}
		}
	}
	return f.list(m, key, v, at)
}

// list fills v from every match of m's capture called key.
func (f filler) list(m *mnode, key string, v reflect.Value, at *spot) error {
	t := typeOf(v.Type())
	switch {
	case t.json || t.text || t.loose:
	case v.Kind() == reflect.Pointer:
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		return f.list(m, key, v.Elem(), at)
	case v.Kind() == reflect.Slice || v.Kind() == reflect.Array:
		n := 0
		for c := m.caps; c != nil; c = c.next {
			if c.key == key {
				n++
			}
		}
		if v.Kind() == reflect.Slice {
			v.Set(reflect.MakeSlice(v.Type(), n, n))
		}
		all := make([]*mnode, n)
		for c := m.caps; c != nil; c = c.next { // newest first
			if c.key == key {
				n--
				all[n] = c.m
			}
		}
		for i := range v.Len() {
			if i >= len(all) {
				v.Index(i).SetZero() // an array longer than the list
				continue
			}
			if err := f.match(all[i], v.Index(i), &spot{up: at, index: i}); err != nil {
				return err
			}
		}
		return nil
	}
	all := scalar.Array()
	for _, one := range (Match{f.src, m}).All(key) {
		all.Push(f.values(one.m))
	}
	return f.decode(scalar.Value(all), v, at)
}

// text fills v from a match's text.
func (f filler) text(s string, t *typeInfo, v reflect.Value, at *spot) error {
	switch {
	case t.text && !t.json:
		return f.unmarshal(s, v, at)
	case !t.plain:
	case v.Kind() == reflect.String:
		v.SetString(s)
		return nil
	case v.CanInt():
		if n, ok := plainInt(s); ok && !v.OverflowInt(n) {
			v.SetInt(n)
			return nil
		}
	case v.Kind() == reflect.Float64:
		if n, ok := plainFloat(s); ok {
			v.SetFloat(n)
			return nil
		}
	}
	return f.decode(scalar.Value(s), v, at)
}

// unmarshal has v's own UnmarshalText read s.
func (f filler) unmarshal(s string, v reflect.Value, at *spot) error {
	if err := v.Addr().Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(s)); err != nil {
		return &scalar.DecodeError{Path: at.path(""), Msg: err.Error()}
	}
	return nil
}

// plainInt is s as a number, if it's only digits, and few enough that it's
// sure to fit. Decode reads any other.
func plainInt(s string) (int64, bool) {
	if s == "" || len(s) > 18 {
		return 0, false
	}
	var n int64
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}

// plainFloat is s as a number, if it's only digits, with perhaps a point
// among them. Decode reads any other.
func plainFloat(s string) (float64, bool) {
	for _, c := range []byte(s) {
		if (c < '0' || c > '9') && c != '.' {
			return 0, false
		}
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil
}

// typeInfo is what filling a type needs to know of it.
type typeInfo struct {
	json, text bool // it has an UnmarshalJSON, or UnmarshalText
	loose      bool // one of scalar's own types, which take a copy of what's there
	plain      bool // none of those, so its kind says all

	// A struct's fields: by the name a capture must have, and by that name
	// folded, for one that matches only ignoring case.
	byName, byFold map[string][]int
	found          sync.Map // capture name → []int, nil for none
}

var (
	typeInfos sync.Map // reflect.Type → *typeInfo

	matchType = reflect.TypeFor[Match]()
	jsonType  = reflect.TypeFor[json.Unmarshaler]()
	textType  = reflect.TypeFor[encoding.TextUnmarshaler]()
	looseType = []reflect.Type{reflect.TypeFor[scalar.SV](), reflect.TypeFor[scalar.AV](), reflect.TypeFor[scalar.HV]()}
)

func typeOf(t reflect.Type) *typeInfo {
	if info, ok := typeInfos.Load(t); ok {
		return info.(*typeInfo)
	}
	info := &typeInfo{loose: slices.Contains(looseType, t)}
	if p := reflect.PointerTo(t); !info.loose && t.Kind() != reflect.Interface {
		info.json, info.text = p.Implements(jsonType), p.Implements(textType)
	}
	info.plain = !info.json && !info.text && !info.loose
	if t.Kind() == reflect.Struct && info.plain {
		info.byName, info.byFold = structFields(t)
	}
	kept, _ := typeInfos.LoadOrStore(t, info)
	return kept.(*typeInfo)
}

// field is the field a capture called key fills, if there is one.
func (t *typeInfo) field(key string) ([]int, bool) {
	if index, ok := t.found.Load(key); ok {
		return index.([]int), index.([]int) != nil
	}
	index, ok := t.byName[key]
	if !ok {
		index = t.byFold[foldKey(key)]
	}
	t.found.Store(key, index)
	return index, index != nil
}

// structFields lists t's fields as scalar's Decode does, which is as
// encoding/json does: by the json tag's name, or the field's own, with
// embedded structs' fields promoted; where several have a name, the
// shallowest wins, then the one that's tagged, and if that leaves more than
// one, none does. A name that matches only ignoring case goes to the first
// such field in the struct's order.
func structFields(t reflect.Type) (byName, byFold map[string][]int) {
	type field struct {
		name   string
		index  []int
		tagged bool
	}
	var all []field
	walking := map[reflect.Type]bool{}
	var walk func(t reflect.Type, index []int)
	walk = func(t reflect.Type, index []int) {
		if walking[t] {
			return // a struct that embeds itself: its fields are already here
		}
		walking[t] = true
		defer delete(walking, t)
		for i := range t.NumField() {
			f := t.Field(i)
			tag := f.Tag.Get("json")
			if tag == "-" {
				continue
			}
			name, _, _ := strings.Cut(tag, ",")
			at := append(slices.Clone(index), i)
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			switch {
			case f.Anonymous && name == "" && ft.Kind() == reflect.Struct:
				walk(ft, at)
			case f.IsExported():
				all = append(all, field{cmp.Or(name, f.Name), at, name != ""})
			}
		}
	}
	walk(t, nil)

	byName, byFold = map[string][]int{}, map[string][]int{}
	for _, f := range all { // in the struct's order
		wins := !slices.ContainsFunc(all, func(o field) bool {
			if o.name != f.name || slices.Equal(o.index, f.index) || len(o.index) > len(f.index) {
				return false
			}
			return len(o.index) < len(f.index) || o.tagged || !f.tagged
		})
		if !wins {
			continue
		}
		byName[f.name] = f.index
		if k := foldKey(f.name); byFold[k] == nil {
			byFold[k] = f.index
		}
	}
	return byName, byFold
}

// foldKey is s with each character replaced by the smallest that equals it
// ignoring case, so that names equal ignoring case have the same foldKey.
func foldKey(s string) string {
	return strings.Map(func(r rune) rune {
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			least = min(least, f)
		}
		return least
	}, s)
}

// fieldByIndex is v.FieldByIndex, making any embedded pointers that are nil
// on the way.
func fieldByIndex(v reflect.Value, index []int) (reflect.Value, error) {
	for i, x := range index {
		if i > 0 && v.Kind() == reflect.Pointer {
			if v.IsNil() {
				if !v.CanSet() {
					return reflect.Value{}, fmt.Errorf("can't set the embedded %s, which isn't exported", v.Type().Elem())
				}
				v.Set(reflect.New(v.Type().Elem()))
			}
			v = v.Elem()
		}
		v = v.Field(x)
	}
	return v, nil
}
