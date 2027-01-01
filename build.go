package grammar

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/nukopian/scalar"
)

// Turning a finished match into scalar data, and calling its actions.

// result is m as scalar data, or undef if there's no match.
func (st *state) result(m *mnode) *scalar.SV {
	if m == nil {
		return noMatch()
	}
	if st.onNodes {
		st.builder().runActions(m)
	}
	// The parse's builder, if something made one already; otherwise one of
	// its own, which needn't outlive this, so costs less.
	b := st.b
	if st.ways != nil {
		// Exhaustive's matches can share captures. Each is built afresh, so
		// that a change to one match doesn't show in another.
		b = &builder{in: st.in, onNodes: st.onNodes, built: map[*mnode]*scalar.SV{}}
	} else if b == nil {
		b = &builder{in: st.in, act: st.act, built: map[*mnode]*scalar.SV{}}
	}
	return b.build(m)
}

// builder returns the parse's builder, made when it's first needed. It's
// one for the parse, so that a match a code assertion has seen is built
// once, and its action runs once, however often it's seen, and whether or
// not it's in the result.
func (st *state) builder() *builder {
	if st.b == nil {
		st.b = &builder{in: st.in, act: st.act, onNodes: st.onNodes, built: map[*mnode]*scalar.SV{}}
	}
	return st.b
}

// noMatch is the undef that means no match. It's locked, so reading
// through it, as m.At("made") does, gives undef and leaves it undef, as
// reading does in Raku, rather than autovivifying it into a hash that
// Defined then reports as a match. Writing into it panics.
func noMatch() *scalar.SV {
	m := lockedUndef
	return &m
}

// lockedUndef is copied for each result, so no two share one.
var lockedUndef = *(&scalar.SV{}).Lock()

// The shape of a match.
//
// A match is a hash. Its text is under "~" (Raku's ~$/; read a capture's
// text as m.At("name.~"), as m.At("name") is its match), and its position
// under "from" and "to", counted in characters (runes). Named captures are
// under their names, positional captures under "0", "1" and so on, and an
// action's value under "made". A capture that may match more than once, by
// being quantified or by appearing twice, is always an array, empty if it
// didn't match; any other capture is a match, or missing if it didn't
// match. That's how Raku decides too.

// reserved are the keys a match uses for itself.
var reserved = []string{"~", "from", "to", "made"}

// builder turns a finished match into scalar data. A match captured under
// two names, as <min=money> is, is built once and shared by both, as Raku's
// $<min> and $<money> are the same match; so its action runs once.
type builder struct {
	in    []rune
	act   *actions
	built map[*mnode]*scalar.SV

	// onNodes says that runActions runs the actions, before anything is
	// built, keeping what they make on the matches for a native call or a
	// native action to read. Without it, build runs them. build doesn't
	// call runActions itself, as Go would then put every builder on the
	// heap.
	onNodes bool
	src     *source // for native actions' matches, made when it's needed
}

// build is m as scalar data, and the matches in it. Autovivification is
// off from the start, so that reading a match creates nothing, as in
// Raku: a capture it hasn't got reads as undef, and isn't added, in an
// action or an assertion too. What's stored in a hash with it off takes
// the setting, and scalar leaves alone what has it off already, as the
// captures here do, so none is set twice.
func (b *builder) build(m *mnode) *scalar.SV {
	var kept []keptMade
	sv := b.buildNode(m, &kept)
	if len(kept) > 0 {
		storeKept(kept)
	}
	return sv
}

// buildNode is build for m and the matches in it, but for what it adds to
// kept, for storeKept. That isn't a field of b, as Go would then put every
// builder's map on the heap.
func (b *builder) buildNode(m *mnode, kept *[]keptMade) *scalar.SV {
	if sv, ok := b.built[m]; ok {
		return sv
	}
	in, act := b.in, b.act
	if b.onNodes {
		act = nil // runActions has run them
	}
	h := scalar.Hash("~", string(in[m.from:m.to]), "from", m.from, "to", m.to).Autovivify(false)
	for _, k := range m.sc.manyKeys {
		h.Set(k, scalar.Array())
	}
	var caps []*capList
	from, to := m.from, m.to // the text a word list's value is looked up from
	for c := m.caps; c != nil; c = c.next {
		if c.key == listSpan {
			from, to = c.m.from, c.m.to
			continue
		}
		if c.key == startMark {
			continue
		}
		caps = append(caps, c)
	}
	for _, c := range slices.Backward(caps) {
		v := b.buildNode(c.m, kept)
		if m.sc.many[c.key] {
			h.Get(c.key).AV().Push(v)
		} else {
			h.Set(c.key, v)
		}
	}
	sv := scalar.Value(h)
	if m.words != nil {
		if values := m.words.Canonical(string(in[from:to])); len(values) > 0 {
			h.Set("made", values[0])
		}
	}
	if act != nil && m.rule != "" {
		if made, ok := act.call(m.rule, sv); ok {
			h.Set("made", quieted(made))
		}
	}
	if m.made.real() {
		switch made := m.made.v.(type) {
		case nil, string, bool, int, float64:
			h.Set("made", made)
		default:
			*kept = append(*kept, keptMade{h, made})
		}
	}
	b.built[m] = sv
	return sv
}

// keptMade is what an action made, kept on its match, and the match's hash
// it's to go into.
type keptMade struct {
	h    *scalar.HV
	made any
}

// storeKept puts what actions made into their matches, once those are all
// built. A native action reads what the ones below it returned, themselves,
// so what it returns can hold theirs, all the way down. Quieted all at once,
// each is copied once; one at a time, the innermost would be copied for
// every match above it.
func storeKept(kept []keptMade) {
	if len(kept) == 1 {
		kept[0].h.Set("made", quieted(kept[0].made))
		return
	}
	all := make([]any, len(kept))
	for i, k := range kept {
		all[i] = k.made
	}
	quiet := scalar.Value(all).Quieted()
	for i, k := range kept {
		k.h.Set("made", quiet.Get(i))
	}
}

// quieted is what an action made, ready to go into a match. Storing it there
// turns its autovivification off, which is a write to data that belongs to
// the action, and that goroutines may share. So what has it on is copied
// first, and what has it off already goes in as it is.
func quieted(made any) any {
	switch v := made.(type) {
	case nil, string, bool, int, float64:
		return v
	case *scalar.SV:
		return v.Quieted()
	}
	return scalar.Value(made).Quieted()
}

// Actions.

// actions are a set of action functions, keyed by rule name (from a map) or
// by method name (from a value's methods), looked up once.
type actions struct {
	funcs    map[string]func(*scalar.SV) any
	natives  map[string]func(Match) any
	byMethod bool
	wrong    map[string]reflect.Type // methods of the wrong type, by name
}

func newActions(a any) *actions {
	switch a := a.(type) {
	case nil:
		return nil
	case map[string]func(*scalar.SV) any:
		return &actions{funcs: a}
	case map[string]func(Match) any:
		return &actions{natives: a}
	}
	v := reflect.ValueOf(a)
	if v.Kind() == reflect.Map && v.NumMethod() == 0 && reflect.PointerTo(v.Type()).NumMethod() == 0 {
		// A map type with a name of its own is as good as one without.
		// Any other map would be no actions at all, without a word.
		for _, t := range []reflect.Type{reflect.TypeFor[map[string]func(*scalar.SV) any](), reflect.TypeFor[map[string]func(Match) any]()} {
			if v.CanConvert(t) {
				return newActions(v.Convert(t).Interface())
			}
		}
		panic(fmt.Sprintf("grammar: Actions was given a %T, not a map[string]func(*scalar.SV) any or a map[string]func(grammar.Match) any; "+
			"for actions of both forms, give it a type with a method for each", a))
	}
	if v.Kind() != reflect.Pointer {
		// A pointer has the methods of both receivers, so a value with
		// methods on *T works as well as a *T.
		p := reflect.New(v.Type())
		p.Elem().Set(v)
		v = p
	}
	acts := &actions{
		funcs:    map[string]func(*scalar.SV) any{},
		natives:  map[string]func(Match) any{},
		byMethod: true,
		wrong:    map[string]reflect.Type{},
	}
	for i := range v.NumMethod() {
		name, meth := v.Type().Method(i).Name, v.Method(i)
		switch f := meth.Interface().(type) {
		case func(*scalar.SV) any:
			acts.funcs[name] = f
		case func(Match) any:
			acts.natives[name] = f
		default:
			acts.wrong[name] = meth.Type()
		}
	}
	return acts
}

// of is the action for rule, in the form it was given: one of the two is
// set, or neither if it has none.
func (a *actions) of(rule string) (func(*scalar.SV) any, func(Match) any) {
	key := rule
	if a.byMethod {
		key = methodName(rule)
		if t, ok := a.wrong[key]; ok {
			panic(fmt.Sprintf("grammar: action %s is %s, not func(*scalar.SV) any or func(grammar.Match) any", key, t))
		}
	}
	return a.funcs[key], a.natives[key]
}

// call calls rule's action with m, and reports whether it has one. It's for
// scalar actions: runActions runs any set with a native one.
func (a *actions) call(rule string, m *scalar.SV) (any, bool) {
	f, _ := a.of(rule)
	if f == nil {
		return nil, false
	}
	return f(m), true
}

// runActions runs the actions for m and the matches in it, innermost first, and
// keeps what they make on the matches. It runs each once, however many
// names the match has, and whether or not a code assertion has seen it. A
// scalar action is given scalar data, built for it.
func (b *builder) runActions(m *mnode) {
	if m.made != nil {
		return
	}
	b.runCaps(m.caps)
	m.made = notMade // so that building m, for a scalar action, doesn't come back here
	if m.rule == "" {
		return
	}
	scalarAct, nativeAct := b.act.of(m.rule)
	switch {
	case nativeAct != nil:
		if b.src == nil {
			b.src = &source{b.in}
		}
		made := nativeAct(Match{b.src, m})
		if of, ok := made.(Match); ok && !of.Defined() {
			made = nil // a capture that isn't there, as undef is from a scalar action
		}
		m.made = &madeValue{made}
	case scalarAct != nil:
		sv := b.build(m)
		m.made = &madeValue{scalarAct(sv)}
		sv.HV().Set("made", quieted(m.made.v))
	}
}

// runCaps is runActions for captures, oldest first.
func (b *builder) runCaps(c *capList) {
	var room [16]*mnode
	ms := room[:0]
	for ; c != nil; c = c.next {
		if c.key != listSpan && c.key != startMark {
			ms = append(ms, c.m)
		}
	}
	for _, m := range slices.Backward(ms) {
		b.runActions(m)
	}
}

// native is m as a Match, once its actions have run.
func (st *state) native(m *mnode) Match {
	if m == nil {
		return Match{}
	}
	if st.act != nil {
		b := st.builder()
		if b.src == nil {
			b.src = st.source()
		}
		b.runActions(m)
	}
	return Match{st.source(), m}
}

// source is the text being matched, for the matches in it to share.
func (st *state) source() *source {
	if st.src == nil {
		st.src = &source{st.in}
	}
	return st.src
}
