package grammar

import (
	"reflect"

	"github.com/nukopian/scalar"
)

// The calls that parse and search: those that give a match as scalar data, those
// that give a native one, and NativeGrammar, whose own calls do. Their options are
// in options.go. Nothing that matches uses these, so they can use what makes a
// search quick.

// Parse matches the whole of text, as Raku's .parse does, and returns the
// match, or undef if text doesn't match.
func (g *Grammar) Parse(text string, opts ...Option) *scalar.SV {
	o, in := g.prepare(opts), []rune(nfc(text))
	if o.pos > len(in) {
		return noMatch()
	}
	st := g.newState(in, o.limits)
	defer g.finish(st, &o, parse)
	return st.result(g.runState(st, o.pos, true, &o))
}

// Subparse matches from the start of text, without needing to reach the
// end, as Raku's .subparse does.
func (g *Grammar) Subparse(text string, opts ...Option) *scalar.SV {
	o, in := g.prepare(opts), []rune(nfc(text))
	if o.pos > len(in) {
		return noMatch()
	}
	st := g.newState(in, o.limits)
	defer g.finish(st, &o, parse)
	return st.result(g.runState(st, o.pos, false, &o))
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
	st := g.newState(in, o.limits)
	defer g.finish(st, &o, findFirst)
	if m := g.findIn(st, o); m != nil {
		return st.result(m)
	}
	return nil
}

// findIn is the first match in st's text, or nil.
func (g *Grammar) findIn(st *state, o options) *mnode {
	sc := g.scanner(o.rule, st.in)
	for from := sc.next(o.pos); from <= sc.last; from = sc.next(from + 1) {
		if m := g.runState(st, from, false, &o); m != nil {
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
	st := g.newState(in, o.limits)
	defer g.finish(st, &o, findEvery)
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
			g.runState(st, from, false, &o)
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
		m := g.runState(st, from, false, &o)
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
	o.pos = min(o.pos, len(in))
	o.overlap, o.outermost, o.exhaustive = false, false, false // pieces can't overlap
	st := g.newState(in, o.limits)
	defer g.finish(st, &o, findEvery)
	from := o.pos
	g.findAllIn(st, o, func(m *mnode) {
		found(string(in[from:m.from]), string(in[m.from:m.to]))
		from = m.to
	})
	return string(in[from:])
}

// newState starts a match over in, with the limits given, or those in force now
// for one that isn't.
func (g *Grammar) newState(in []rune, given *limits) *state {
	steps, depth := StepLimit, DepthLimit
	if given != nil {
		if given.steps != nil {
			steps = *given.steps
		}
		if given.depth != nil {
			depth = *given.depth
		}
	}
	if fastPaths {
		if st, _ := g.states.Get().(*state); st != nil {
			st.in, st.end, st.limit, st.maxDepth = in, len(in), steps, depth
			return st
		}
	}
	return &state{in: in, end: len(in), g: g, help: help{}, limit: steps, maxDepth: depth}
}

// help works out what the matcher asks for; see helper. It's here as nothing that
// matches uses this file, so it can use what does the work.
type help struct{}

func (help) ranking(g *Grammar, n *alt, ci bool, gen uint64) *ranking {
	return newRanking(g, n, ci, gen)
}

func (help) lookbehind(g *Grammar, n *look, ci bool) *lookInfo { return g.lookbehind(n, ci) }

// again is how a call matches, for doing it again once it has given up; see sayWhere.
type again int

const (
	parse again = iota // at one place, whether or not it has to reach the end: it gave up before it matched
	findFirst
	findEvery
)

// finish is done, for a call that panics if it gives up, as it says where first.
func (g *Grammar) finish(st *state, o *options, how again) {
	if st.stopped != nil {
		g.sayWhere(st, *o, how)
	}
	g.done(st)
}

// sayWhere has the error that st gave up with say which rule was being matched,
// and where. Keeping track of that costs every match a little, so the match is done
// again, as how says, keeping track, unless it was traced and knows. It takes the
// same steps, so it gives up at the same place. If it doesn't, as could happen if an
// assertion's function doesn't always answer the same, the error is left as it is.
//
// It has a goroutine of its own for its stack. This can run in the middle of a panic, when
// the stack the match gave up on is still in use, and two as deep as DepthLimit
// allows could be too much for one, if a program has raised it.
func (g *Grammar) sayWhere(st *state, o options, how again) {
	where := st.stopped.where()
	if *where.rule != "" {
		return
	}
	o.trace = nil
	second := g.newState(st.in, &limits{&st.limit, &st.maxDepth})
	second.calls = new([]frame)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		defer func() { _ = recover() }() // the call is panicking already, with what matters
		switch how {
		case parse:
			g.runState(second, o.pos, true, &o)
		case findFirst:
			g.findIn(second, o)
		case findEvery:
			g.findAllIn(second, o, func(*mnode) {})
		}
	}()
	<-ended
	if e := second.stopped; e != nil && reflect.TypeOf(e) == reflect.TypeOf(st.stopped) {
		p := e.where()
		*where.rule, *where.offset, *where.line, *where.column = *p.rule, *p.offset, *p.line, *p.column
	}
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
	*st = state{g: g, help: help{}, slots: st.slots, top: st.top, topK: st.topK, rules: st.rules, rulesGen: st.rulesGen}
	g.states.Put(st)
}

// runState matches the rule asked for at one place in the text, and gives its
// match, or nil if it doesn't match there.
func (g *Grammar) runState(st *state, from int, whole bool, o *options) *mnode {
	if o.trace != nil && st.trace == nil {
		st.trace = &tracer{w: o.trace}
		if st.calls == nil {
			st.calls = new([]frame)
		}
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
		if st.calls != nil {
			// No rule is being matched now: it's the whole match's.
			e.where().set(m.rule, st.in, m.from)
		}
		st.giveUp(e)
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
	if trackLate && o.trace == nil {
		if matched, err := g.untracked(in, whole, o, found); matched || err != nil {
			return err
		}
	}
	// The text doesn't match, and this says why.
	// It could match now, if an assertion's function doesn't always answer
	// the same, and then that's the answer.
	st := g.newState(in, o.limits)
	st.track(0)
	if m := g.runState(st, o.pos, whole, &o); m != nil {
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
// whether there is one, or the error if it gave up. Only matching's are
// taken for that: a panic from an action is the caller's.
func (g *Grammar) untracked(in []rune, whole bool, o options, found func(*state, *mnode)) (matched bool, err error) {
	st := g.newState(in, o.limits)
	defer g.done(st)
	m := func() *mnode {
		defer func() { err = limitErr(recover()) }()
		return g.runState(st, o.pos, whole, &o)
	}()
	if st.stopped != nil {
		g.sayWhere(st, o, parse)
	}
	if m != nil {
		found(st, m)
	}
	return m != nil, err
}

// FindErr is Find, but when nothing is found it also returns a *ParseError
// saying why: of the attempts at each position, the one that got furthest
// past where it started, where it stopped and what it expected there, as
// ParseErr says for a single parse. From says where that attempt started.
// Raku has nothing like it. Working it out means searching the text again,
// so it costs nothing when there's a match, and Find never does it.
func (g *Grammar) FindErr(text string, opts ...Option) (match *scalar.SV, err error) {
	err = g.findErr(text, opts, func() bool {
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
	err = g.findErr(text, opts, func() bool {
		all = g.findAll(text, opts)
		return all != nil && all.Length() > 0
	})
	if all == nil {
		all = scalar.Array()
	}
	return all, err
}

// findErr runs search, and says why if it finds nothing or gives up.
func (g *Grammar) findErr(text string, opts []Option, search func() bool) (err error) {
	defer func() {
		if e := limitErr(recover()); e != nil {
			err = e
		}
	}()
	if search() {
		return nil
	}
	return g.whyNotFound(text, opts)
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
	st := g.newState(in, o.limits)
	var best *ParseError
	try := func(from int) {
		st.track(from)
		g.runState(st, from, false, &o)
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
	st := g.newState(in, o.limits)
	defer g.finish(st, &o, parse)
	return st.native(g.runState(st, o.pos, whole, &o))
}

// FindNative is Find, giving a Match, as ParseNative does.
func (g *Grammar) FindNative(text string, opts ...Option) Match {
	o := g.prepareNative(opts)
	in, ok := g.read(o.rule, text)
	if !ok {
		return Match{}
	}
	st := g.newState(in, o.limits)
	defer g.finish(st, &o, findFirst)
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
	st := g.newState(in, o.limits)
	defer g.finish(st, &o, findEvery)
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
	err = g.findErr(text, opts, func() bool {
		match = g.FindNative(text, opts...)
		return match.Defined()
	})
	return match, err
}

// FindAllErrNative is FindAllErr, giving each match as a Match, as ParseNative
// does. The matches are nil if there are none.
func (g *Grammar) FindAllErrNative(text string, opts ...Option) (all []Match, err error) {
	err = g.findErr(text, opts, func() bool {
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
