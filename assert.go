package grammar

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nukopian/scalar"
)

// Assertion is a Go function for a grammar's code assertions to call by
// name: <?{ name($/) }> goes on where fn returns true, and <!{ name($/) }>
// where it returns false. Pass it to Compile with the grammar's source. As
// in Raku, fn is given the match so far: the rule's (or the ( ... )
// group's) captures up to the assertion, each with the made value its
// action gave it, and its text from where the rule started to where the
// assertion is. In a regex, a false answer backtracks, so a reading that
// passes can still be found:
//
//	grammar Range {
//	    regex TOP { <min=num> '-' <max=num> <?{ hourly($/) }> }
//	    regex num { \d+ }
//	}
//
// with hourly checking that max is at most 100 takes "5-12" of "5-1234".
// The same source runs in Raku, given a sub hourly($/).
//
// The match fn is given is read-only, and it's called as the parse reaches
// the assertion, from the goroutine parsing, so a grammar parsing on
// several goroutines at once calls fn on each.
//
// Naming the captures fn reads, as reads, builds only those, with the
// match's text and position, which is quicker where the rule has others:
// Assertion("pay", pay, "cur", "period"). A named capture the match
// hasn't got reads as undef, or an empty array where it can capture more
// than once, and reading a capture that isn't named panics, saying which.
func Assertion(name string, fn func(m *scalar.SV) bool, reads ...string) Use {
	return &assertion{name: name, fn: fn, reads: reads}
}

type assertion struct {
	name  string
	fn    func(*scalar.SV) bool
	with  func(*scalar.SV, ...*scalar.SV) bool // AssertionWith's, in place of fn
	reads []string

	// AssertionNative's and AssertionWithNative's, in place of fn and with.
	native     func(Match) bool
	withNative func(Match, ...string) bool
}

// AssertionNative is Assertion for a function that's given a Match, plain
// Go values, rather than scalar data. Nothing is built for it, so it's much
// quicker, and needn't be told which captures are read. It's called
// whichever way the parse is made, by Parse or ParseNative.
//
// The match so far has no made value of its own, as its rule hasn't
// finished; its captures have theirs, from actions of either form.
func AssertionNative(name string, fn func(m Match) bool) Use {
	return &assertion{name: name, native: fn}
}

// AssertionWithNative is AssertionWith for a function that's given a Match,
// and the values after it as the text each stands for, as only text and
// numbers can be passed. One with no value is "".
func AssertionWithNative(name string, fn func(m Match, args ...string) bool) Use {
	return &assertion{name: name, withNative: fn}
}

// AssertionWith is Assertion for a function that takes values as well as
// the match: <?{ atMost($/, $max) }> calls the function passed as
// AssertionWith("atMost", fn) with the match so far and the value of $max.
// They're as they would be passed to a rule: strings and numbers,
// variables, and captures, as the text they matched. One with no value is
// undef.
func AssertionWith(name string, fn func(m *scalar.SV, args ...*scalar.SV) bool) Use {
	return &assertion{name: name, with: fn}
}

func (a *assertion) useName() string { return a.name }

// Assert is <?{ name($/) }>: it matches no text, and goes on only if fn,
// given the match so far, returns true. The name is how failure reports
// show it, and reads names the captures fn reads. See Assertion.
func Assert(name string, fn func(m *scalar.SV) bool, reads ...string) Node {
	return &code{name: name, fn: fn, reads: reads}
}

// AssertNot is <!{ name($/) }>: it goes on only if fn returns false.
func AssertNot(name string, fn func(m *scalar.SV) bool, reads ...string) Node {
	return &code{name: name, fn: fn, neg: true, reads: reads}
}

// AssertWith is <?{ name($/, …) }>, and AssertNotWith <!{ name($/, …) }>:
// Assert and AssertNot for a function that takes values too, which are
// given as CallWith's are.
func AssertWith(name string, fn func(m *scalar.SV, args ...*scalar.SV) bool, args ...any) Node {
	return &code{name: name, with: fn, args: valuesOf(args)}
}

// AssertNotWith is <!{ name($/, …) }>; see AssertWith.
func AssertNotWith(name string, fn func(m *scalar.SV, args ...*scalar.SV) bool, args ...any) Node {
	return &code{name: name, with: fn, args: valuesOf(args), neg: true}
}

// AssertNative is Assert for a function that's given a Match; see
// AssertionNative.
func AssertNative(name string, fn func(m Match) bool) Node {
	return &code{name: name, native: fn}
}

// AssertNotNative is AssertNot for a function that's given a Match.
func AssertNotNative(name string, fn func(m Match) bool) Node {
	return &code{name: name, native: fn, neg: true}
}

// AssertWithNative is AssertWith for a function that's given a Match, and
// values as text; see AssertionWithNative.
func AssertWithNative(name string, fn func(m Match, args ...string) bool, args ...any) Node {
	return &code{name: name, withNative: fn, args: valuesOf(args)}
}

// AssertNotWithNative is AssertNotWith for a function that's given a Match.
func AssertNotWithNative(name string, fn func(m Match, args ...string) bool, args ...any) Node {
	return &code{name: name, withNative: fn, args: valuesOf(args), neg: true}
}

// code is a node that asks a Go function whether the match can go on. The
// function is one of fn, with, native and withNative.
type code struct {
	name  string
	fn    func(*scalar.SV) bool
	with  func(*scalar.SV, ...*scalar.SV) bool // given args
	args  []val
	neg   bool
	reads []string // nil: every capture

	native     func(Match) bool
	withNative func(Match, ...string) bool // given args
}

// isNative reports whether the function is given a Match.
func (n *code) isNative() bool { return n.native != nil || n.withNative != nil }

// argList is what the assertion passes its function, as it's written.
func (n *code) argList() string {
	s := "$/"
	for _, a := range n.args {
		s += ", " + a.String()
	}
	return s
}

func (n *code) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.tick()
	if n.isNative() {
		if n.askNative(st, pos, c, e) == n.neg {
			st.fail(pos, n, e)
			return false
		}
		return k(pos, c)
	}
	m := st.sofar(pos, c, e, n.reads)
	var ok bool
	if n.with != nil {
		args := make([]*scalar.SV, len(n.args))
		for i, v := range n.args {
			args[i] = scalar.Value(st.there(v.eval(st, c)).v)
		}
		ok = n.with(m, args...)
	} else {
		ok = n.call(m)
	}
	if ok == n.neg {
		st.fail(pos, n, e)
		return false
	}
	return k(pos, c)
}

// askNative calls a native function with the match so far.
func (n *code) askNative(st *state, pos int, c *capList, e env) bool {
	sofar := matchSofar(pos, c, e)
	if st.act != nil {
		b := st.builder()
		b.src = st.source()
		b.runCaps(sofar.caps) // it can read what they made
	}
	m := Match{st.source(), sofar}
	if n.withNative == nil {
		return n.native(m)
	}
	args := make([]string, len(n.args))
	for i, v := range n.args {
		args[i] = string(st.there(v.eval(st, c)).rs)
	}
	return n.withNative(m, args...)
}

// call calls fn, saying which assertion it was if fn reads a capture it
// doesn't name, which the restricted match it's given panics at.
func (n *code) call(m *scalar.SV) bool {
	if n.reads != nil && namedReads {
		defer func() {
			if r := recover(); r != nil {
				if s, ok := r.(string); ok && strings.HasPrefix(s, "scalar: Attempt to access disallowed key") {
					r = fmt.Sprintf("grammar: %s($/) reads a capture it doesn't name (it names %s): %s",
						n.name, strings.Join(n.reads, ", "), s)
				}
				panic(r)
			}
		}()
	}
	return n.fn(m)
}

// namedReads has an assertion that names the captures it reads build only
// those. Tests turn it off to check that it changes no match.
var namedReads = true

// matchSofar is the match so far, as a code assertion at pos sees it,
// Raku's $/ there: the scope's captures since it started, from where it started,
// which start's mark says. Inside a lookaround, that's the lookaround's
// own captures, from where it is. It has no made value of its own, as its
// rule hasn't finished.
func matchSofar(pos int, c *capList, e env) *mnode {
	at := c
	for at != nil && at.key != startMark {
		at = at.next
	}
	if at == nil {
		panic("grammar: a code assertion outside any rule") // hasCode marks every scope one is in
	}
	from, mine := at.m.from, c // build passes over the mark at the bottom
	if at.next != nil {
		// A lookaround's: only the captures above the mark, newest
		// first, as a list of their own that ends at nil.
		var caps []*capList
		for ; c != at; c = c.next {
			caps = append(caps, c)
		}
		mine = nil
		for i := len(caps) - 1; i >= 0; i-- {
			mine = &capList{caps[i].key, caps[i].m, mine}
		}
	}
	sc := e.sc
	if sc == nil {
		sc = emptyScope
	}
	return &mnode{from: from, to: pos, caps: mine, sc: sc}
}

// sofar is matchSofar as scalar data, with the captures reads names, or
// every one if it names none.
func (st *state) sofar(pos int, c *capList, e env, reads []string) *scalar.SV {
	m := matchSofar(pos, c, e)
	if reads != nil && namedReads {
		return st.only(m, reads)
	}
	if st.act == nil {
		// With no actions, nothing built here is kept for the result, so
		// it needs no copy to stay read-only.
		b := &builder{in: st.in, built: map[*mnode]*scalar.SV{}}
		return b.build(m).Lock()
	}
	b := st.builder()
	if st.onNodes {
		b.runCaps(m.caps)
	}
	sv := b.build(m)
	delete(b.built, m) // it's made afresh at each assertion
	// A copy, locked, so that nothing fn does changes the match the parse
	// returns, which shares the captures' matches.
	return sv.Clone().Lock().Autovivify(false)
}

// only is sofar for an assertion that names the captures it reads: the
// match's text and position, an undef made, as it has none yet, and those
// captures, each named one there, undef or an empty array if it hasn't
// matched. Its own keys are fixed, so reading another panics, while what's
// below them reads as sofar's does.
func (st *state) only(m *mnode, reads []string) *scalar.SV {
	var b *builder
	if st.act == nil {
		b = &builder{in: st.in, built: map[*mnode]*scalar.SV{}}
	} else {
		b = st.builder()
	}
	h := scalar.Hash("~", string(st.in[m.from:m.to]), "from", m.from, "to", m.to, "made", nil)
	for _, k := range reads {
		if m.sc.many[k] {
			h.Set(k, scalar.Array())
		} else {
			h.Set(k, nil)
		}
	}
	var caps []*capList
	for c := m.caps; c != nil; c = c.next {
		if slices.Contains(reads, c.key) {
			caps = append(caps, c)
		}
	}
	for _, c := range slices.Backward(caps) {
		if st.onNodes {
			st.builder().runActions(c.m) // b, but calling it b would put every b on the heap
		}
		if v := b.build(c.m); m.sc.many[c.key] {
			h.Get(c.key).AV().Push(v)
		} else {
			h.Set(c.key, v)
		}
	}
	sv := scalar.Value(h)
	if st.act != nil {
		// A copy, as in sofar: the captures are the result's too.
		sv = sv.Clone()
		h = sv.HV()
	}
	sv.Lock()
	h.Autovivify(true, false)
	return sv
}
