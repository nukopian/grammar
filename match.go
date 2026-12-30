package grammar

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/nukopian/scalar"
)

// Match is a match as plain Go values, as ParseNative and the other calls
// ending in Native give it, and as a native action is given it (see
// Actions). It reads the places in the text that the grammar found, so it
// costs much less than Parse's match, which is scalar data, built whole.
// Scalar gives that, when it's wanted.
//
// The zero Match is no match: what a call gives when the text doesn't
// match, and what Get gives for a capture that isn't there. Reading one is
// safe, and gives no text, no captures and no made value, so reads can be
// chained: m.Get("max").Get("amount").Text() is "" if there's no max.
//
// A Match is read-only, and may be read from several goroutines. It keeps
// the text it was found in alive.
type Match struct {
	src *source
	m   *mnode
}

// source is the text a match was found in, shared by all its captures.
type source struct{ in []rune }

// Defined reports whether there was a match.
func (m Match) Defined() bool { return m.m != nil }

// Text returns the text matched, as Raku's ~$/ is.
func (m Match) Text() string {
	if m.m == nil {
		return ""
	}
	return string(m.src.in[m.m.from:m.m.to])
}

// String returns Text, so that a match prints as the text it matched.
func (m Match) String() string { return m.Text() }

// MarshalText gives Text, so that a match is its text as JSON, and as
// scalar data: where an action returns one of its captures, or a struct
// that holds one, Parse's match has the capture's text.
func (m Match) MarshalText() ([]byte, error) { return []byte(m.Text()), nil }

// From returns where the match starts, in characters (runes) from the start
// of the text.
func (m Match) From() int {
	if m.m == nil {
		return 0
	}
	return m.m.from
}

// To returns where the match ends: the place after its last character, in
// characters (runes) from the start of the text.
func (m Match) To() int {
	if m.m == nil {
		return 0
	}
	return m.m.to
}

// TextOr returns Text, or def if there's no match: m.Get("k").TextOr("none")
// is "none" if there's no k. A capture that matched no text is there, so it
// gives "".
func (m Match) TextOr(def string) string {
	if m.m == nil {
		return def
	}
	return m.Text()
}

// Get returns the capture called name, or no match if there isn't one.
// Positional captures are "0", "1" and so on. If it matched more than once,
// Get returns the first; All returns them all. For a path, use At.
//
// Get panics for "~", "from", "to" and "made", which At reads, as no capture
// can be called any of them: use Text, From, To and Made.
func (m Match) Get(name string) Match {
	notReserved("Get", name)
	return m.get(name)
}

// notReserved panics if name is one a match keeps for itself, which the method
// called was given for a capture's.
func notReserved(method, name string) {
	use := ""
	switch name {
	case "~":
		use = "Text"
	case "from":
		use = "From"
	case "to":
		use = "To"
	case "made":
		use = "Made"
	default:
		return
	}
	panic(fmt.Sprintf("grammar: Match.%s(%q): no capture can be called %s, use %s() or At(%q)", method, name, name, use, name))
}

func (m Match) get(name string) Match {
	if m.m == nil {
		return Match{}
	}
	var found *mnode
	for c := m.m.caps; c != nil; c = c.next { // newest first
		if c.key == name {
			found = c.m
			if !m.m.sc.many[name] {
				break // the newest is the one Parse's match has
			}
		}
	}
	if found == nil {
		return Match{}
	}
	return Match{m.src, found}
}

// All returns every match of the capture called name, in the order they
// came, or nil if there are none. It panics for the names that Get does.
func (m Match) All(name string) []Match {
	notReserved("All", name)
	return m.all(name)
}

func (m Match) all(name string) []Match {
	if m.m == nil {
		return nil
	}
	if !m.m.sc.many[name] {
		if one := m.get(name); one.Defined() {
			return []Match{one}
		}
		return nil
	}
	var all []Match
	for c := m.m.caps; c != nil; c = c.next {
		if c.key == name {
			all = append(all, Match{m.src, c.m})
		}
	}
	slices.Reverse(all)
	return all
}

// Caps iterates over the captures in the order they come in the text, each
// with its name, as the function Caps does for Parse's match, and Raku's
// .caps does.
func (m Match) Caps() iter.Seq2[string, Match] {
	return func(yield func(string, Match) bool) {
		if m.m == nil {
			return
		}
		var caps []*capList
		seen := map[string]bool{}
		for c := m.m.caps; c != nil; c = c.next {
			if c.key == listSpan || c.key == startMark {
				continue
			}
			if !m.m.sc.many[c.key] {
				if seen[c.key] {
					continue // only the newest is in the match
				}
				seen[c.key] = true
			}
			caps = append(caps, c)
		}
		slices.Reverse(caps)
		slices.SortStableFunc(caps, func(a, b *capList) int {
			return cmp.Or(cmp.Compare(a.m.from, b.m.from), cmp.Compare(a.m.to, b.m.to), keyCmp(a.key, b.key))
		})
		for _, c := range caps {
			if !yield(c.key, Match{m.src, c.m}) {
				return
			}
		}
	}
}

// Chunks iterates over the match in pieces, in the order they come in the
// text: its captures, as Caps gives them, with the text between them under
// "~", as the function Chunks does for Parse's match, and Raku's .chunks
// does. A piece of text is a Match too, with its place, and no captures.
func (m Match) Chunks() iter.Seq2[string, Match] {
	return func(yield func(string, Match) bool) {
		if m.m == nil {
			return
		}
		pos := m.m.from
		gap := func(to int) bool {
			return to <= pos || yield("~", Match{m.src, &mnode{from: pos, to: to, sc: emptyScope}})
		}
		for name, c := range m.Caps() {
			if !gap(c.m.from) || !yield(name, c) {
				return
			}
			pos = c.m.to
		}
		gap(m.m.to)
	}
}

// Made returns the match's made value: what its action returned, just as it
// returned it, or, with no action, the canonical value of a word list's
// phrase, a string. It's nil if there's neither, or if the action returned
// a capture that isn't there.
func (m Match) Made() any {
	if m.m == nil {
		return nil
	}
	if m.m.made.real() {
		return m.m.made.v
	}
	if v, ok := m.m.canonical(m.src.in); ok {
		return v
	}
	return nil
}

// At reads a path, as scalar's At does in Parse's match, and gives the same
// scalar data: m.At("max.amount.~").Str() is the text of max's amount, and
// m.At("skill[0].from"), m.At("made.currency") and m.At("skill").Items() are
// read alike too. A step that isn't there gives undef, so Or gives a default
// after any path, and a malformed path panics.
//
// Only what the path ends at is made into scalar data, afresh at each call, so
// writing to it changes nothing in the match, but for data an action returned
// with autovivification off, which is shared, as Actions says. A path that ends
// at a capture builds all of it: to ask only whether one is there, use Get and
// Defined.
func (m Match) At(path string) *scalar.SV {
	steps := pathSteps(path)
	if m.m == nil {
		return readOn(noMatch(), steps)
	}
	for i := 0; i < len(steps); i++ {
		st := steps[i]
		if st.Kind == scalar.StepIndex {
			return readOn(scalar.Value(scalar.Hash().Autovivify(false)), steps[i:]) // a match isn't a list
		}
		switch st.Key {
		case "~":
			return readOn(scalar.Value(m.Text()), steps[i+1:])
		case "from":
			return readOn(scalar.Value(m.m.from), steps[i+1:])
		case "to":
			return readOn(scalar.Value(m.m.to), steps[i+1:])
		case "made":
			return readOn(m.madeScalar(), steps[i+1:])
		}
		if !m.m.sc.many[st.Key] {
			one := m.get(st.Key)
			if one.m == nil {
				return readOn(scalar.Value(scalar.Hash().Autovivify(false)), steps[i:])
			}
			m = one
			continue
		}
		all := m.all(st.Key)
		if i++; i == len(steps) {
			return m.list(all)
		}
		n := steps[i].Index
		if n < 0 {
			n += len(all)
		}
		if steps[i].Kind == scalar.StepKey || n < 0 || n >= len(all) {
			return readOn(scalar.Value(scalar.Array().Autovivify(false)), steps[i:])
		}
		m = all[n]
	}
	return m.Scalar()
}

// pathSteps is the steps of a path, which are read and never changed. A
// malformed path panics, as scalar's At does.
func pathSteps(path string) []scalar.AtStep {
	if steps, ok := knownPaths.Load(path); ok {
		return steps.([]scalar.AtStep)
	}
	path = strings.Clone(path) // it may be part of a long text, which keeping it would keep
	steps, err := scalar.AtSteps(path)
	if err != nil {
		panic(err.Error())
	}
	if knownCount.Add(1) > maxKnownPaths {
		knownPaths.Clear()
		knownCount.Store(1)
	}
	knownPaths.Store(path, steps)
	return steps
}

// knownPaths is the steps of the paths that At has read, as working them out
// takes about twice as long as following them. A program's own paths are
// few, but it may build them from data, so past maxKnownPaths it starts again
// empty.
var (
	knownPaths sync.Map // path → []scalar.AtStep
	knownCount atomic.Int64
)

const maxKnownPaths = 4096

// readOn takes the rest of a path's steps from v, as scalar's At does, once
// they've left the matches: for a match's text, its place or what an action
// made, or for a step that isn't there, when v is an empty hash or list.
func readOn(v *scalar.SV, steps []scalar.AtStep) *scalar.SV {
	for _, st := range steps {
		if st.Kind == scalar.StepIndex || st.Kind == scalar.StepEither && v.Kind() != scalar.HashRef {
			v = v.Get(st.Index)
		} else {
			v = v.Get(st.Key)
		}
	}
	return v
}

// madeScalar is Made as scalar data, as it's kept in Parse's match.
func (m Match) madeScalar() *scalar.SV {
	switch made := m.Made().(type) {
	case string, bool, int, float64:
		return scalar.Value(made)
	default:
		return scalar.Hash().Autovivify(false).Set("made", quieted(made))
	}
}

// list is matches of one capture of m as scalar data, in an array.
func (m Match) list(all []Match) *scalar.SV {
	b := &builder{in: m.src.in, built: map[*mnode]*scalar.SV{}}
	var kept []keptMade
	list := scalar.Array().Autovivify(false)
	for _, one := range all {
		list.Push(b.buildNode(one.m, &kept))
	}
	if len(kept) > 0 {
		storeKept(kept)
	}
	return scalar.Value(list)
}

// Scalar returns the match as Parse gives it, as scalar data, or undef for
// no match. It's built afresh at each call, but its made values are the
// ones the actions returned, copied as Parse copies them: no action runs
// again.
func (m Match) Scalar() *scalar.SV {
	if m.m == nil {
		return noMatch()
	}
	b := &builder{in: m.src.in, built: map[*mnode]*scalar.SV{}}
	return b.build(m.m)
}

// madeValue is what a match's action returned, kept on the match when it's
// needed there: when the call is native, or an action is. Otherwise the
// builder puts it straight into the scalar data. It's separate from the
// match to keep that small, as most have none.
type madeValue struct{ v any }

// notMade marks a match whose actions have been seen to, but that has no
// value from one.
var notMade = &madeValue{}

func (v *madeValue) real() bool { return v != nil && v != notMade }

// canonical is the canonical value of the word list m's rule is, if it is
// one.
func (m *mnode) canonical(in []rune) (string, bool) {
	if m.words == nil {
		return "", false
	}
	from, to := m.from, m.to
	for c := m.caps; c != nil; c = c.next {
		if c.key == listSpan {
			from, to = c.m.from, c.m.to
		}
	}
	if values := m.words.Canonical(string(in[from:to])); len(values) > 0 {
		return values[0], true
	}
	return "", false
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

// ParseNative is Parse, giving a Match: the same match, much sooner, as it
// isn't built as scalar data. It takes the same options, and runs the same
// actions. When the text doesn't match, ParseErrNative says why.
func (g *Grammar) ParseNative(text string, opts ...Option) Match {
	return g.parseNative(text, true, opts)
}

// SubparseNative is Subparse, giving a Match, as ParseNative does.
func (g *Grammar) SubparseNative(text string, opts ...Option) Match {
	return g.parseNative(text, false, opts)
}

// prepareNative is prepare for a call that gives a Match, whose made values
// are all kept on the matches.
func (g *Grammar) prepareNative(opts []Option) options {
	o := g.prepare(opts)
	o.onNodes = o.actions != nil
	return o
}

func (g *Grammar) parseNative(text string, whole bool, opts []Option) Match {
	o, in := g.prepareNative(opts), []rune(nfc(text))
	if o.pos > len(in) {
		return Match{}
	}
	st := g.newState(in)
	defer g.done(st)
	return st.native(g.runState(st, o.pos, whole, o))
}

// FindNative is Find, giving a Match, as ParseNative does.
func (g *Grammar) FindNative(text string, opts ...Option) Match {
	o := g.prepareNative(opts)
	in, ok := g.read(o.rule, text)
	if !ok {
		return Match{}
	}
	st := g.newState(in)
	defer g.done(st)
	return st.native(g.findIn(st, o))
}

// FindAllNative is FindAll, giving each match as a Match, as ParseNative
// does. It returns nil if there are none.
func (g *Grammar) FindAllNative(text string, opts ...Option) []Match {
	o := g.prepareNative(opts)
	in, ok := g.read(o.rule, text)
	if !ok {
		return nil
	}
	st := g.newState(in)
	defer g.done(st)
	var all []Match
	g.findAllIn(st, o, func(m *mnode) { all = append(all, st.native(m)) })
	return all
}

// ParseErrNative is ParseErr, giving a Match, as ParseNative does: when the
// text doesn't match, the *ParseError says why, just as ParseErr's does.
func (g *Grammar) ParseErrNative(text string, opts ...Option) (Match, error) {
	return g.parseErrNative(text, true, opts)
}

// SubparseErrNative is SubparseErr, giving a Match, as ParseNative does.
func (g *Grammar) SubparseErrNative(text string, opts ...Option) (Match, error) {
	return g.parseErrNative(text, false, opts)
}

func (g *Grammar) parseErrNative(text string, whole bool, opts []Option) (match Match, err error) {
	err = g.parseErr(text, whole, g.prepareNative(opts), func(st *state, m *mnode) { match = st.native(m) })
	return match, err
}

// FindErrNative is FindErr, giving a Match, as ParseNative does.
func (g *Grammar) FindErrNative(text string, opts ...Option) (match Match, err error) {
	err = g.findErr(text, opts, false, func() bool {
		match = g.FindNative(text, opts...)
		return match.Defined()
	})
	return match, err
}

// FindAllErrNative is FindAllErr, giving each match as a Match, as ParseNative
// does. The matches are nil if there are none.
func (g *Grammar) FindAllErrNative(text string, opts ...Option) (all []Match, err error) {
	err = g.findErr(text, opts, true, func() bool {
		all = g.FindAllNative(text, opts...)
		return len(all) > 0
	})
	return all, err
}

// SplitNative is Split, giving the pieces as strings.
func (g *Grammar) SplitNative(text string, opts ...Option) []string {
	var pieces []string
	rest := g.split(text, opts, func(before, match string) { pieces = append(pieces, before, match) })
	return append(pieces, rest)
}
