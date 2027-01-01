package grammar

import (
	"fmt"
	"io"
	"sync"

	"github.com/nukopian/scalar"
)

// The calls that parse and search: their options, then those that give a match as
// scalar data, those that give a native one, and NativeGrammar, whose own calls do.

// Option changes how Parse, Subparse, Find and FindAll match.
type Option func(*options)

type options struct {
	rule       string
	actions    *actions
	pos        int  // where to start, in runes of the NFC text
	overlap    bool // Overlap, or Outermost
	outermost  bool // Outermost
	exhaustive bool // Exhaustive
	onNodes    bool // what's made is kept on the matches; see builder
	trace      io.Writer
	args       []val // Args
	vars       *vars // With
}

// Pos starts matching n characters into the text (of its NFC form, as
// grammars match it), as Raku's :pos does: Parse and Subparse match from
// there, Parse still to the end; Find, FindAll and Split search from
// there. What's before is still there for a lookbehind or a word boundary
// to look at, and the match's positions are still the whole text's. A Pos
// past the end matches nothing; one before the start panics.
func Pos(n int) Option { return func(o *options) { o.pos = n } }

// Overlap has FindAll find a match from each position where one starts, as
// Raku's :ov (:overlap) does, rather than going on from the end of the last
// one: in "in this role you will need", a list with "in this role you will"
// and "you will need" finds both. Each is the match Find would find there,
// so at most one starts at each position. The other methods ignore it, as
// Raku's .parse, .subparse and .split take no :ov, and Find's first match
// is the same either way.
func Overlap() Option { return func(o *options) { o.overlap = true } }

// Outermost has FindAll find the matches Overlap finds, less each one
// wholly inside another, so it implies Overlap. In "in this role you will
// need", "you will need" reaches past the end of "in this role you will"
// and is kept; in "Company Profile", "profile" lies inside "company
// profile" and isn't, so it can't outweigh the phrase it's part of. An
// empty match at another's end is inside it. Raku has no such adverb; the
// other methods ignore it, as they do Overlap.
func Outermost() Option {
	return func(o *options) { o.overlap, o.outermost = true, true }
}

// Exhaustive has FindAll find every way of matching from each position where
// one starts, in the order the matcher tries them, as Raku's :ex
// (:exhaustive) does: with regex { a+ }, "aaa" gives "aaa", "aa" and "a"
// from the start, then "aa" and "a", then "a". Overlap gives only the first
// from each. Two ways of matching the same text are two matches, as in Raku,
// and may differ in their captures. A token never gives anything back, so it
// matches in one way from each position, and so does a word list.
//
// The ways can double with each character, as for regex { [ a | a ]+ }, and
// each is kept, so give it short texts, or a grammar with few ways of
// matching. Each counts towards StepLimit by its size, ten steps or more, so
// a search that finds far too many stops there.
//
// The other methods ignore it, as they do Overlap, which it includes.
// Outermost asks for the opposite, so giving both panics. An action runs once
// for each match and capture, though several matches may share a capture.
func Exhaustive() Option { return func(o *options) { o.exhaustive = true } }

// Rule starts the match at the named rule instead of TOP, as :rule does.
func Rule(name string) Option { return func(o *options) { o.rule = name } }

// Actions has a's methods turn matches into values, as :actions does. When
// a rule matches, the method named after it is called with the match, and
// what it returns is the match's made value: rule amount calls Amount, and
// pay-range and pay_range call PayRange. Methods must be
// func(*scalar.SV) any, or native, as below; rules without a method are
// left alone. A map[string]func(*scalar.SV) any, keyed by rule name, works
// too, a map of any other type panics, and nil means no actions. Methods may
// have value or pointer receivers, whether a is a value or a pointer.
//
// A native action, func(grammar.Match) any, is given a Match, which costs
// much less than scalar data, and is best with ParseNative and the other
// native calls. Its map is a map[string]func(grammar.Match) any, and a
// value's methods may be of both forms. Either form works with any call:
// given to Parse, a native action's value is made, as a scalar one's is, and
// given to ParseNative, a scalar action has scalar data built for it alone.
//
// Actions run once the whole match has succeeded, innermost first, so a
// method can read its subrules' made values. For a rule whose body is a word
// list, perhaps beside lookarounds (see WordList), made already holds the
// canonical value when its action runs, and the action may replace it. Raku runs them as each rule
// matches, even for matches it later backtracks out of; that's only
// visible to actions with side effects.
//
// The match has its own copy of a scalar hash or array an action returns, so
// an action can return one it keeps, from several goroutines at once. One
// with autovivification off already is shared, not copied, which suits a
// big table: make it read-only once, before parsing, with
// Autovivify(false).Lock(), as goroutines can't safely read one that isn't
// locked. ParseNative and the other native calls copy nothing.
//
// A scalar action can write to the match it's given, too. What it writes is in
// Parse's match, and seen by the scalar actions above it, but a native match
// doesn't have it. Return a value instead, and it's made either way.
func Actions(a any) Option {
	return func(o *options) {
		o.actions = newActions(a)
		o.onNodes = o.actions != nil && len(o.actions.natives) > 0
	}
}

// Parse matches the whole of text, as Raku's .parse does, and returns the
// match, or undef if text doesn't match.
func (g *Grammar) Parse(text string, opts ...Option) *scalar.SV {
	o, in := g.prepare(opts), []rune(nfc(text))
	if o.pos > len(in) {
		return noMatch()
	}
	st := g.newState(in)
	defer g.done(st)
	return st.result(g.runState(st, o.pos, true, o))
}

// Subparse matches from the start of text, without needing to reach the
// end, as Raku's .subparse does.
func (g *Grammar) Subparse(text string, opts ...Option) *scalar.SV {
	o, in := g.prepare(opts), []rune(nfc(text))
	if o.pos > len(in) {
		return noMatch()
	}
	st := g.newState(in)
	defer g.done(st)
	return st.result(g.runState(st, o.pos, false, o))
}

// Find returns the first match anywhere in text, or undef.
func (g *Grammar) Find(text string, opts ...Option) *scalar.SV {
	// Small enough to be inlined, so that a caller that only
	// asks whether there's a match has the undef on its stack.
	if m := g.find(text, opts); m != nil {
		return m
	}
	m := lockedUndef // as noMatch, which would make this too big
	return &m
}

// find is Find, but nil when there's no match.
func (g *Grammar) find(text string, opts []Option) *scalar.SV {
	o := g.prepare(opts)
	in, ok := g.read(o.rule, text)
	if !ok {
		return nil
	}
	st := g.newState(in)
	defer g.done(st)
	if m := g.findIn(st, o); m != nil {
		return st.result(m)
	}
	return nil
}

// findIn is the first match in st's text, or nil.
func (g *Grammar) findIn(st *state, o options) *mnode {
	sc := g.scanner(o.rule, st.in)
	for from := sc.next(o.pos); from <= sc.last; from = sc.next(from + 1) {
		if m := g.runState(st, from, false, o); m != nil {
			return m
		}
	}
	return nil
}

// FindAll returns every match in text, left to right and not overlapping,
// unless Overlap, Outermost or Exhaustive is given.
func (g *Grammar) FindAll(text string, opts ...Option) *scalar.AV {
	// Small enough to be inlined, as Find is, for the empty array.
	if all := g.findAll(text, opts); all != nil {
		return all
	}
	return &scalar.AV{}
}

// findAll is FindAll, but nil when the text is rejected.
func (g *Grammar) findAll(text string, opts []Option) *scalar.AV {
	o := g.prepare(opts)
	in, ok := g.read(o.rule, text)
	if !ok {
		return nil
	}
	all := scalar.Array()
	st := g.newState(in)
	defer g.done(st)
	g.findAllIn(st, o, func(m *mnode) { all.Push(st.result(m)) })
	return all
}

// findAllIn gives found each match in st's text that FindAll returns, as
// it's found.
func (g *Grammar) findAllIn(st *state, o options, found func(*mnode)) {
	sc := g.scanner(o.rule, st.in)
	if o.exhaustive {
		// Each position's matches are handed on once it has been tried in
		// every way, so no action runs in the middle of matching.
		var ways []*mnode
		st.ways = &ways
		for from := sc.next(o.pos); from <= sc.last; from = sc.next(from + 1) {
			ways = ways[:0]
			g.runState(st, from, false, o)
			for _, m := range ways {
				found(m)
			}
		}
		return
	}
	// end is the furthest end of the matches so far. Overlap's matches
	// come in order of where they start, one from each position, so a
	// match is inside an earlier one exactly when it ends by then.
	end := -1
	for from := sc.next(o.pos); from <= sc.last; from = sc.next(from) {
		m := g.runState(st, from, false, o)
		if m == nil {
			from++
			continue
		}
		if !o.outermost || m.to > end {
			found(m)
		}
		end = max(end, m.to)
		if o.overlap {
			from++
		} else {
			from = max(m.to, from+1)
		}
	}
}

// Split returns the text between the grammar's matches, with each match's
// text in place between them, as Raku's split with :v does: "a, b" split at
// commas is "a", ", ", "b". The pieces are found as FindAll finds matches,
// and there's always text before the first match and after the last, even
// if it's empty. For a match's captures, use FindAll.
func (g *Grammar) Split(text string, opts ...Option) *scalar.AV {
	pieces := scalar.Array()
	rest := g.split(text, opts, func(before, match string) { pieces.Push(before, match) })
	return pieces.Push(rest)
}

// split gives found each match's text, with the text between it and the one
// before, and returns the text after the last. They come in pairs as adding
// each to an array by itself takes another allocation.
func (g *Grammar) split(text string, opts []Option, found func(before, match string)) string {
	o, in := g.prepare(opts), []rune(nfc(text))
	sc := g.scanner(o.rule, in)
	st := g.newState(in)
	defer g.done(st)
	from := min(o.pos, len(in))
	for at := sc.next(from); at <= sc.last; at = sc.next(at) {
		m := g.runState(st, at, false, o)
		if m == nil {
			at++
			continue
		}
		found(string(in[from:m.from]), string(in[m.from:m.to]))
		from = m.to
		at = max(m.to, at+1)
	}
	return string(in[from:])
}

// prepare applies opts, and panics if Check finds a problem, as a bad regex
// panics in scalar. Check's result is kept until a grammar changes.
func (g *Grammar) prepare(opts []Option) options {
	o := options{rule: "TOP"}
	if len(opts) > 0 {
		o = chosen(opts)
	}
	if o.pos < 0 {
		panic(fmt.Sprintf("grammar %s: Pos(%d) is before the start of the text", g.name, o.pos))
	}
	if gen := generation.Load(); g.checked.Load() != gen {
		if err := g.Check(); err != nil {
			panic(err.Error())
		}
		g.asks.Store(g.asksNatively())
		g.checked.Store(gen)
	}
	if o.actions != nil && (o.exhaustive || g.asks.Load()) {
		// A native assertion can read what an action made, and Exhaustive's
		// matches can share captures, whose actions run once.
		o.onNodes = true
	}
	if o.exhaustive && o.outermost {
		panic(fmt.Sprintf("grammar %s: Exhaustive finds every way of matching, and Outermost leaves out matches inside others: give one or the other", g.name))
	}
	r := g.lookup(o.rule)
	if r == nil {
		panic(fmt.Sprintf("grammar %s: no rule %s", g.name, o.rule))
	}
	if r.params != nil || o.args != nil {
		if wrong := r.wrongArgs(len(o.args)); wrong != "" {
			panic(fmt.Sprintf("grammar %s: this starts at %s: give them with Args", g.name, wrong))
		}
	}
	return o
}

// chosen is the options opts choose. Each is given a pointer, so what it
// points to is on the heap: it's kept from call to call, rather than made
// for each, as a program searching line by line makes many.
func chosen(opts []Option) options {
	p := optionSets.Get().(*options)
	*p = options{rule: "TOP"}
	for _, opt := range opts {
		opt(p)
	}
	o := *p
	*p = options{} // keep nothing alive
	optionSets.Put(p)
	return o
}

var optionSets = sync.Pool{New: func() any { return new(options) }}

// newState starts a match over in, with the step and depth limits in force
// now.
func (g *Grammar) newState(in []rune) *state {
	if fastPaths {
		if st, _ := g.states.Get().(*state); st != nil {
			st.in, st.end, st.limit, st.maxDepth = in, len(in), StepLimit, DepthLimit
			return st
		}
	}
	return &state{in: in, end: len(in), g: g, limit: StepLimit, maxDepth: DepthLimit}
}

// done is finished with st, a state from newState, and keeps it for the
// grammar's next search. That way once's slots and runState's call are
// made once for many searches rather than for each, as when searching a
// posting line by line. Everything else is reset, so a state a limit
// stopped in the middle of a match, as done is deferred, is as good as
// new. A state tracking failures or tracing is made for that alone.
func (g *Grammar) done(st *state) {
	if !fastPaths || st.tr != nil || st.trace != nil {
		return
	}
	if st.top != nil {
		st.top.args = nil
	}
	*st = state{g: g, slots: st.slots, top: st.top, topK: st.topK, rules: st.rules, rulesGen: st.rulesGen}
	g.states.Put(st)
}

// runState matches the rule asked for at one place in the text, and gives its
// match, or nil if it doesn't match there.
func (g *Grammar) runState(st *state, from int, whole bool, o options) *mnode {
	if o.trace != nil && st.trace == nil {
		st.trace = &tracer{w: o.trace}
	}
	st.act, st.vars = o.actions, o.vars
	st.onNodes = o.onNodes
	if !fastPaths {
		var m *mnode
		(&call{name: o.rule, capture: true, args: o.args}).match(st, from, nil, env{}, func(p int, c *capList) bool {
			if whole && p != len(st.in) {
				st.fail(p, aEnd, env{})
				return false
			}
			if st.ways != nil {
				return st.keep(c.m)
			}
			m = c.m
			return true
		})
		return m
	}
	// The call and its continuation are made once for the state, not at
	// every position a search tries.
	if st.top == nil || st.top.name != o.rule {
		st.top = &call{name: o.rule, id: ruleID(o.rule), capture: true}
		st.topK = func(p int, c *capList) bool {
			if st.whole && p != len(st.in) {
				st.fail(p, aEnd, env{})
				return false
			}
			if st.ways != nil {
				return st.keep(c.m)
			}
			st.found = c.m
			return true
		}
	}
	st.whole, st.found, st.top.args = whole, nil, o.args
	st.top.match(st, from, nil, env{}, st.topK)
	m := st.found
	st.found = nil
	return m
}

// keep adds m to the ways of matching from a position, for Exhaustive, and
// reports false, as if it hadn't matched, so that the matcher goes on to
// try the next way. A match costs far more memory than a step of the matcher
// does, and there can be millions, so each counts as steps too, about one
// for each 100 bytes it takes as scalar data. Without that, regex { .* } on
// 6,000 characters took 32 GB to reach StepLimit (measured 2026-12-29).
func (st *state) keep(m *mnode) bool {
	st.steps += m.weight()
	if st.limit > 0 && st.steps > st.limit {
		e := &StepLimitError{Grammar: st.g.name, Limit: st.limit}
		if st.tr != nil || st.trace != nil {
			// No rule is being matched now: it's the whole match's.
			e.Rule, e.Offset = m.rule, m.from
			e.Line, e.Column = lineCol(st.in, m.from)
		}
		panic(e)
	}
	*st.ways = append(*st.ways, m)
	return false
}

// weight is how many steps keeping m counts as: ten for it and for each
// match in it, and one for each 100 characters of their text.
func (m *mnode) weight() int {
	w := 10 + (m.to-m.from)/100
	for c := m.caps; c != nil; c = c.next {
		if c.key != listSpan && c.key != startMark {
			w += c.m.weight()
		}
	}
	return w
}

// ParseErr is Parse, but when the text doesn't match it also returns a
// *ParseError, saying where the parse got furthest and what it expected
// there. Working that out means matching the text again, so it costs
// nothing when the text matches, and Parse never does it.
func (g *Grammar) ParseErr(text string, opts ...Option) (*scalar.SV, error) {
	return g.parseErrScalar(text, true, opts)
}

// SubparseErr is Subparse, with a *ParseError when the text doesn't match,
// as ParseErr has.
func (g *Grammar) SubparseErr(text string, opts ...Option) (*scalar.SV, error) {
	return g.parseErrScalar(text, false, opts)
}

func (g *Grammar) parseErrScalar(text string, whole bool, opts []Option) (match *scalar.SV, err error) {
	err = g.parseErr(text, whole, g.prepare(opts), func(st *state, m *mnode) { match = st.result(m) })
	if match == nil {
		match = noMatch()
	}
	return match, err
}

// parseErr gives found the match of text, with the state it was made in, or
// says why there's none. What found makes of the match is the caller's kind.
func (g *Grammar) parseErr(text string, whole bool, o options, found func(*state, *mnode)) (err error) {
	in := []rune(nfc(text))
	defer func() {
		if e := limitErr(recover()); e != nil {
			err = e
		}
	}()
	if o.pos > len(in) {
		e := newParseError(g.name, in, len(in), nil)
		e.From = len(in)
		return e
	}
	// A traced parse is tracked from the start: it's written once, and shows
	// every branch tried, where Parse skips those it can see won't match.
	if trackLate && o.trace == nil && g.untracked(in, whole, o, found) {
		return nil
	}
	// The text doesn't match, or reached a limit: this says why, or where.
	// It could match now, if an assertion's function doesn't always answer
	// the same, and then that's the answer.
	st := g.newState(in)
	st.tr = &tracker{}
	if m := g.runState(st, o.pos, whole, o); m != nil {
		found(st, m)
		return nil
	}
	e := newParseError(g.name, in, st.tr.far, st.tr.exp)
	e.From = o.pos
	return e
}

// trackLate has ParseErr and SubparseErr match without tracking failures
// first, as most texts match and tracking makes a parse take half as long
// again. Tests turn it off to check that it changes no result.
var trackLate = true

// untracked gives found Parse's match, or Subparse's, of in, and reports
// whether there is one: not if a limit was reached. Only matching's limits are
// taken for that: a panic from an action is the caller's.
func (g *Grammar) untracked(in []rune, whole bool, o options, found func(*state, *mnode)) bool {
	st := g.newState(in)
	defer g.done(st)
	m := func() (m *mnode) {
		defer func() {
			if limitErr(recover()) != nil {
				m = nil
			}
		}()
		return g.runState(st, o.pos, whole, o)
	}()
	if m != nil {
		found(st, m)
	}
	return m != nil
}

// FindErr is Find, but when nothing is found it also returns a *ParseError
// saying why: of the attempts at each position, the one that got furthest
// past where it started, where it stopped and what it expected there, as
// ParseErr says for a single parse. From says where that attempt started.
// Raku has nothing like it. Working it out means searching the text again,
// so it costs nothing when there's a match, and Find never does it.
func (g *Grammar) FindErr(text string, opts ...Option) (match *scalar.SV, err error) {
	err = g.findErr(text, opts, false, func() bool {
		match = g.find(text, opts)
		return match != nil
	})
	if match == nil {
		match = noMatch()
	}
	return match, err
}

// FindAllErr is FindAll, with FindErr's *ParseError when there are no
// matches at all.
func (g *Grammar) FindAllErr(text string, opts ...Option) (all *scalar.AV, err error) {
	err = g.findErr(text, opts, true, func() bool {
		all = g.findAll(text, opts)
		return all != nil && all.Length() > 0
	})
	if all == nil {
		all = scalar.Array()
	}
	return all, err
}

// findErr runs search, and says why if it finds nothing or reaches a limit.
// all is whether search looks for every match, or only the first.
func (g *Grammar) findErr(text string, opts []Option, all bool, search func() bool) (err error) {
	defer func() {
		if e := limitErr(recover()); e != nil {
			err = g.limitWhere(e, text, opts, all)
		}
	}()
	if search() {
		return nil
	}
	return g.whyNotFound(text, opts)
}

// limitWhere is e, an error for a limit that Find or FindAll reached, with
// the rule and the place it was reached, as ParseErr's has. Find doesn't
// know them, as knowing costs every match a little, so this searches again,
// tracking them, unless e has them already, as when it was traced. It keeps
// e if the second search reaches no limit, as it could if an assertion's
// function doesn't always answer the same.
func (g *Grammar) limitWhere(e error, text string, opts []Option, all bool) (where error) {
	switch e := e.(type) {
	case *StepLimitError:
		if e.Rule != "" {
			return e
		}
	case *DepthLimitError:
		if e.Rule != "" {
			return e
		}
	case *VariableError:
		if e.Rule != "" {
			return e
		}
	}
	defer func() {
		if again := limitErr(recover()); again != nil {
			where = again
		}
	}()
	o, in := g.prepare(opts), []rune(nfc(text))
	o.trace = nil // the first search was traced already
	sc := g.scanner(o.rule, in)
	st := g.newState(in)
	st.tr = &tracker{}
	if all && o.exhaustive { // the ways are tried again, not kept
		st.ways = new([]*mnode)
	}
	for from := sc.next(o.pos); from <= sc.last; from = sc.next(from) {
		if st.ways != nil {
			*st.ways = (*st.ways)[:0]
		}
		m := g.runState(st, from, false, o)
		switch {
		case m == nil || all && o.overlap:
			from++
		case all:
			from = max(m.to, from+1)
		default:
			return e
		}
	}
	return e
}

// whyNotFound searches text again, tracking failures from each position
// where a match could start, and reports the attempt that got furthest past
// its start, the earlier on a tie. Ranking attempts by where in the text
// they stopped, as a single parse is, would favour those that started late;
// pooling their failures, as one tracker over the whole search would, would
// merge two that stop at the same place, such as one expecting <period>
// after "£45k - £55k" and another expecting <sep> after "£55k". An attempt
// that gets nowhere ranks last, so the many positions that fail at once
// don't crowd out the one that nearly matched. If no position could start a
// match, the report is from an attempt at the first.
func (g *Grammar) whyNotFound(text string, opts []Option) *ParseError {
	o, in := g.prepare(opts), []rune(nfc(text))
	o.trace = nil // Find has traced the search already
	if o.pos > len(in) {
		return newParseError(g.name, in, len(in), nil).searched(in, len(in))
	}
	sc := g.scanner(o.rule, in)
	sc.last = len(in) // try past the needs, for the attempt that got furthest
	st := g.newState(in)
	var best *ParseError
	try := func(from int) {
		st.tr = &tracker{far: from}
		g.runState(st, from, false, o)
		if best == nil || st.tr.far-from > best.Offset-best.From {
			best = newParseError(g.name, in, st.tr.far, st.tr.exp).searched(in, from)
		}
	}
	for from := sc.next(o.pos); from <= len(in); from = sc.next(from + 1) {
		try(from)
	}
	if best == nil {
		try(o.pos)
	}
	return best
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

// NativeGrammar is a grammar whose own calls give native matches: its Parse,
// Find and the rest give what ParseNative, FindNative and the rest do, a Match.
// Native makes one from a grammar, once, where it's declared.
//
// Everything else is the ordinary grammar's, which it holds: Name, CheckPath,
// EBNF and the diagrams, and the calls that say which match they give, such as
// ParseScalar. Other grammars can extend it, given to Compile. The ones that
// build a grammar, such as Token and Extend, give an ordinary one, so Native
// comes last.
type NativeGrammar struct{ *Grammar }

// Native gives g as a grammar whose Parse, Find and the rest give native matches:
//
//	var Hours = grammar.MustCompile(src).Native()
//
//	m := Hours.Parse(text) // a Match, as Hours.ParseNative(text) gives
//
// It's the same grammar, with the same rules, and not a copy, so g is as it
// was, and gives scalar data still.
func (g *Grammar) Native() *NativeGrammar { return &NativeGrammar{g} }

// ParseScalar is Parse, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) ParseScalar(text string, opts ...Option) *scalar.SV {
	return g.Parse(text, opts...)
}

// SubparseScalar is Subparse, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) SubparseScalar(text string, opts ...Option) *scalar.SV {
	return g.Subparse(text, opts...)
}

// FindScalar is Find, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) FindScalar(text string, opts ...Option) *scalar.SV {
	return g.Find(text, opts...)
}

// FindAllScalar is FindAll, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) FindAllScalar(text string, opts ...Option) *scalar.AV {
	return g.FindAll(text, opts...)
}

// ParseErrScalar is ParseErr, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) ParseErrScalar(text string, opts ...Option) (*scalar.SV, error) {
	return g.ParseErr(text, opts...)
}

// SubparseErrScalar is SubparseErr, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) SubparseErrScalar(text string, opts ...Option) (*scalar.SV, error) {
	return g.SubparseErr(text, opts...)
}

// FindErrScalar is FindErr, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) FindErrScalar(text string, opts ...Option) (*scalar.SV, error) {
	return g.FindErr(text, opts...)
}

// FindAllErrScalar is FindAllErr, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) FindAllErrScalar(text string, opts ...Option) (*scalar.AV, error) {
	return g.FindAllErr(text, opts...)
}

// SplitScalar is Split, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) SplitScalar(text string, opts ...Option) *scalar.AV {
	return g.Split(text, opts...)
}

// Parse is ParseNative: a Grammar's Parse, giving a Match.
func (g *NativeGrammar) Parse(text string, opts ...Option) Match {
	return g.ParseNative(text, opts...)
}

// Subparse is SubparseNative: a Grammar's Subparse, giving a Match.
func (g *NativeGrammar) Subparse(text string, opts ...Option) Match {
	return g.SubparseNative(text, opts...)
}

// Find is FindNative: a Grammar's Find, giving a Match.
func (g *NativeGrammar) Find(text string, opts ...Option) Match {
	return g.FindNative(text, opts...)
}

// FindAll is FindAllNative: a Grammar's FindAll, giving each match as a Match.
func (g *NativeGrammar) FindAll(text string, opts ...Option) []Match {
	return g.FindAllNative(text, opts...)
}

// ParseErr is ParseErrNative: a Grammar's ParseErr, giving a Match.
func (g *NativeGrammar) ParseErr(text string, opts ...Option) (Match, error) {
	return g.ParseErrNative(text, opts...)
}

// SubparseErr is SubparseErrNative: a Grammar's SubparseErr, giving a Match.
func (g *NativeGrammar) SubparseErr(text string, opts ...Option) (Match, error) {
	return g.SubparseErrNative(text, opts...)
}

// FindErr is FindErrNative: a Grammar's FindErr, giving a Match.
func (g *NativeGrammar) FindErr(text string, opts ...Option) (Match, error) {
	return g.FindErrNative(text, opts...)
}

// FindAllErr is FindAllErrNative: a Grammar's FindAllErr, giving each match as a Match.
func (g *NativeGrammar) FindAllErr(text string, opts ...Option) ([]Match, error) {
	return g.FindAllErrNative(text, opts...)
}

// Split is SplitNative: a Grammar's Split, giving the pieces as strings.
func (g *NativeGrammar) Split(text string, opts ...Option) []string {
	return g.SplitNative(text, opts...)
}
