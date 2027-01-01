package grammar

import (
	"fmt"
	"math/bits"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"

	"github.com/dlclark/regexp2"

	"github.com/nukopian/scalar"
)

// The matcher works in continuation-passing style: each node matches at pos
// and, for every way it can match, calls k with the position after it and
// the captures so far. When k returns false, the node tries its next way, so
// backtracking, including back into a regex called as a subrule, is just a
// node returning false to its caller. A ratcheted match (a token, or :r)
// takes only the first way of each atom; see step.

// Node is one piece of a grammar: a literal, a character class, a sequence,
// a call to another rule, and so on. Build nodes with this package's
// functions, or write the grammar in Raku syntax and Compile it.
type Node interface {
	match(st *state, pos int, c *capList, e env, k cont) bool
}

type cont func(pos int, c *capList) bool

// env is the lexical context a node matches in: the adverbs in force, and
// the scope its captures belong to. It's passed at every step, in
// registers, one a field, so a field more slows every grammar: where a
// scope started, which code assertions need, is marked on its capture
// list instead, by the scopes that have one in them; see start.
type env struct {
	ratchet ratchet
	ci      bool
	sc      *scope
}

// ratchet is whether what's matched keeps its first match, as in a token, or
// can be asked for another, as in a regex. ratchetPaused is off, for the
// pattern of a lookbehind, which finds any way, where what's around the
// lookbehind has it on: a lookahead in the pattern has it on again. It isn't a
// field of its own, as one more would slow every grammar; see env.
type ratchet uint8

const (
	ratchetOff ratchet = iota
	ratchetOn
	ratchetPaused
)

// ratchetIf is ratchetOn if b is true, or ratchetOff.
func ratchetIf(b bool) ratchet {
	if b {
		return ratchetOn
	}
	return ratchetOff
}

// state is one match attempt over one input.
type state struct {
	in []rune
	g  *Grammar

	// end is where what takes text must stop: the end of in, or, in a
	// lookbehind, the place it looks back from. What only looks, an anchor
	// or a lookahead, sees all of in. behind is whether a lookbehind's pattern
	// is being matched. See lookFrom.
	end    int
	behind bool

	// tr tracks failures, for ParseErr and SubparseErr. It's nil
	// otherwise, so ordinary parsing pays nothing for it.
	tr *tracker

	// trace writes a trace of the parse, for Trace. It's nil otherwise.
	trace *tracer

	// steps counts the matcher's steps, against limit (0: no limit). Find,
	// FindAll and Split share one state, and so one count, across every
	// position they try.
	steps, limit int
	listed       listed // see point.jump

	// depth is how deeply the matcher has recursed, against maxDepth (0:
	// no limit); see deeper.
	depth, maxDepth int

	// afterStarts are, for each lookbehind, the positions in the text its
	// pattern can start at, listed once; see lookbehind.go.
	afterStarts map[*lookInfo][]int
	after       lastLook // the last lookbehind tried
	readBack    readBack // and where a regex in one was last found to start

	// slots are once's results, a stack as deep as once has nested yet,
	// of which the first used are taken; see once.
	slots []*onceSlot
	used  int

	// act are the parse's actions, and b builds its matches, for code
	// assertions and the result; see builder.
	act *actions
	b   *builder

	// onNodes has the actions keep what they make on the matches, as a
	// native call or action needs; see builder. src is the text, for
	// native matches to share, made when the first is.
	onNodes bool
	src     *source

	// top is the call runState matches at each position, topK its
	// continuation, which puts the match in found, and whole whether it
	// must reach the end.
	top   *call
	topK  cont
	whole bool
	found *mnode

	// unread is the grammar's, or nil before it's asked for; see reads.
	unread *unreadEntry

	// ways, for Exhaustive, takes each way of matching from a position,
	// instead of found the first; see keep.
	ways *[]*mnode

	// rules are the rules calls have found, by their names' numbers, as
	// they were at generation rulesGen; see ruleOf.
	rules    []*rule
	rulesGen uint64

	// vars are the variables of the rule being matched, if it has any. In
	// a rule with none they're its nearest caller's that has, whose dynamic
	// ones it can use. See vars.go.
	vars *vars
}

// deeper counts one more level of the matcher's recursion: every node that
// matches another inside it counts one, as do an atom stepped over, a
// repeat taking an item, and a rule call. Matching recurses as it
// goes, a level or so for each item it has matched, so a long match goes
// deep, and Go's stack, though it grows, has a limit, past which the
// program dies with no chance to recover. Past maxDepth, deeper panics
// with a *DepthLimitError instead, which ParseErr and SubparseErr return
// as an error. Each deeper is paired with a shallower.
func (st *state) deeper() {
	st.depth++
	if st.maxDepth > 0 && st.depth > st.maxDepth {
		panic(st.depthLimitError())
	}
}

func (st *state) depthLimitError() *DepthLimitError {
	e := &DepthLimitError{Grammar: st.g.name, Limit: st.maxDepth}
	e.Rule, e.Offset, e.Line, e.Column = st.limitPlace()
	return e
}

// limitPlace is where a limit was reached, for its error: the rule whose
// body was matching, and where that rule's match started. Only the tracker
// and the tracer know, keeping their stacks of rules right as matching
// passes continuations; keeping one for every match costs Parse a few per
// cent (measured 2026-10-26), so without either the place is left empty.
// The tracker's is used first, as the tracer leaves out built-in rules.
func (st *state) limitPlace() (rule string, offset, line, column int) {
	var calls []frame
	if st.tr != nil {
		calls = st.tr.calls
	} else if st.trace != nil {
		calls = st.trace.calls
	}
	if len(calls) == 0 {
		return "", 0, 0, 0
	}
	f := calls[len(calls)-1]
	line, column = lineCol(st.in, f.pos)
	return f.rule, f.pos, line, column
}

func (st *state) shallower() { st.depth-- }

// tick counts one step of the matcher: a repeat taking an item, an
// alternation, a rule call, a lookbehind trying a start, or a word list's
// search for a joined spelling trying a place. Anything that
// backtracks badly does these over and over, so counting them bounds the
// time a match can take. Past the limit, it panics with a *StepLimitError,
// which ParseErr and SubparseErr return as an error.
func (st *state) tick() {
	st.steps++
	if st.limit > 0 && st.steps > st.limit {
		e := &StepLimitError{Grammar: st.g.name, Limit: st.limit}
		e.Rule, e.Offset, e.Line, e.Column = st.limitPlace()
		panic(e)
	}
}

// tracker records failures for a failure report. far is the furthest
// position at which anything failed, and exp what was expected there. calls
// are the rules being matched, outermost first, so that a failure where a
// rule started can be reported as that rule. quiet is above 0 where failures
// aren't worth reporting: inside lookarounds, and inside <ws>, whose own
// failure failSpace reports. opt are where the
// optional repeats being tried began, innermost last: one more \s in \s* not
// matching is no news.
type tracker struct {
	far   int
	exp   []string
	calls []frame
	quiet int
	opt   []int
}

type frame struct {
	rule string
	pos  int
}

func (t *tracker) enter(f frame) {
	t.calls = append(t.calls, f)
	if f.rule == "ws" {
		t.quiet++
	}
}

func (t *tracker) leave(f frame) {
	t.calls = t.calls[:len(t.calls)-1]
	if f.rule == "ws" {
		t.quiet--
	}
}

// fail records that n didn't match at pos, for a failure report. The report
// names the outermost rule that started at pos, other than the one parsing
// started with, and otherwise describes n.
func (st *state) fail(pos int, n Node, e env) {
	t := st.tr
	if t == nil || t.quiet > 0 || pos < t.far {
		return
	}
	if _, isClass := n.(class); isClass && len(t.opt) > 0 && t.opt[len(t.opt)-1] == pos {
		return // a class repeat such as \s* stopping, as it was free to
	}
	desc := t.startedAt(pos)
	if desc == "" {
		desc = describe(n, e.ci)
	}
	st.failAs(pos, desc)
}

// startedAt is the outermost rule that started at pos, other than the one
// parsing started with, as <name>, or empty if none did.
func (t *tracker) startedAt(pos int) string {
	if len(t.calls) > 1 {
		for _, f := range t.calls[1:] {
			if f.pos == pos {
				return "<" + f.rule + ">"
			}
		}
	}
	return ""
}

// failSpace records that r, a ws, didn't match at pos. What's inside it is
// quiet, so this is all that's said of it: the built-in one fails only
// inside a word, where a space was due, and a grammar's own is named.
func (st *state) failSpace(pos int, r *rule) {
	if pos < st.tr.far {
		return
	}
	desc := st.tr.startedAt(pos)
	switch {
	case desc != "":
	case traced(r):
		desc = "<ws>"
	default:
		desc = "space"
	}
	st.failAs(pos, desc)
}

// failAs records a failure at pos, described as desc: what the text should
// have had there. An empty desc marks how far the parse got, but adds no
// expectation, as for <!>.
func (st *state) failAs(pos int, desc string) {
	t := st.tr
	if t == nil || t.quiet > 0 || pos < t.far {
		return
	}
	if pos > t.far {
		t.far, t.exp = pos, t.exp[:0]
	}
	if desc != "" && !slices.Contains(t.exp, desc) {
		t.exp = append(t.exp, desc)
	}
}

// describe says what n matches, for a failure report, as the grammar would
// write it where it can: 'text', \d, <[a..z]>, @list, <rule>.
func describe(n Node, ci bool) string {
	switch n := n.(type) {
	case lit:
		s := "'" + string(n.rs) + "'"
		if ci {
			s += " (ignoring case)"
		}
		return s
	case class:
		return n.desc
	case words:
		return "@" + n.l.name
	case re:
		return "/" + n.pattern + "/"
	case anchor:
		return anchorNames[n]
	case *call:
		return "<" + n.name + ">"
	case symText:
		return "<sym>"
	case backref:
		if _, err := strconv.Atoi(n.key); err == nil {
			return "$" + n.key
		}
		return "$<" + n.key + ">"
	case patterns:
		return "<@" + n.l.name + ">"
	case *textOf:
		return n.v.String()
	case *code:
		if n.neg {
			return "<!{ " + n.name + "(" + n.argList() + ") }>"
		}
		return "<?{ " + n.name + "(" + n.argList() + ") }>"
	case *look:
		if inner, ok := n.inner.(seq); ok && len(inner) == 0 {
			return "" // <?> or <!>: nothing the text could have had
		}
		if n.neg {
			return "not " + describe(n.inner, ci)
		}
		return describe(n.inner, ci)
	case *myVar:
		return n.String()
	case seq:
		for _, c := range n {
			if _, my := c.(*myVar); !my && c != Node(aBlock) {
				return describe(c, ci)
			}
		}
	case *goal:
		return describe(n.open, ci)
	case conj:
		return describe(n[0], ci)
	case *alt, first:
		var descs []string
		for _, c := range children(n) {
			descs = append(descs, describe(c, ci))
		}
		return strings.Join(descs, " or ")
	case *Quant, *group, *named, commit:
		return describe(children(n)[0], ci)
	case *mode:
		if n.ci != nil {
			ci = *n.ci
		}
		return describe(n.inner, ci)
	}
	return "more"
}

// capList is the captures made so far in one scope, newest first. It's
// persistent, so backtracking past a capture forgets it for free.
type capList struct {
	key  string
	m    *mnode
	next *capList
}

// mnode is a finished match of a rule or a capture group.
type mnode struct {
	rule     string // the rule that made it; "" for a group
	from, to int
	caps     *capList
	sc       *scope
	words    *WordList // the list the rule is, if it is one
	made     *madeValue
}

// once matches n and keeps only its first way of matching.
//
// With the fast paths on, it takes a slot from the state for the result,
// with the continuation that fills it made when the slot was, instead of a
// new closure and two escaping variables at every call, which were most of
// what the matcher allocated. That's safe because calls to once nest
// strictly: nothing keeps a continuation after the match it was passed to
// returns, so the slot is free again when once returns. A limit's panic
// leaves slots taken, but ends the state's use.
//
// In a lookbehind, what keeps one match has to keep the one it does anywhere
// else, so what's in it isn't matched any way it can be, as the lookbehind is.
func once(n Node, st *state, pos int, c *capList, e env) (int, *capList, bool) {
	behind := st.behind
	st.behind = false
	if !fastPaths {
		var end int
		var caps *capList
		ok := n.match(st, pos, c, e, func(p int, cc *capList) bool {
			end, caps = p, cc
			return true
		})
		st.behind = behind
		return end, caps, ok
	}
	if st.used == len(st.slots) {
		s := &onceSlot{}
		s.k = func(p int, cc *capList) bool {
			s.end, s.caps = p, cc
			return true
		}
		st.slots = append(st.slots, s)
	}
	s := st.slots[st.used]
	st.used++
	ok := n.match(st, pos, c, e, s.k)
	st.used--
	st.behind = behind
	end, caps := s.end, s.caps
	// Cleared, so a failed match gives what the closure's would, and the
	// slot doesn't keep a finished match alive.
	s.end, s.caps = 0, nil
	return end, caps, ok
}

// onceSlot is where once keeps a result, filled by k.
type onceSlot struct {
	end  int
	caps *capList
	k    cont
}

// step matches n as one atom: under ratchet, it commits to n's first way of
// matching, which is what makes quantifiers possessive and alternations
// final in a token. A frugal quantifier still takes one more item when what
// follows it fails, as in Raku, so that token { .*? x } finds the x; see
// extendable.
func step(n Node, st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	var ok bool
	if q, isQuant := n.(*Quant); isQuant && fastPaths && e.ratchet == ratchetOn && st.tr == nil && q.loopable() {
		ok = q.loop(st, pos, c, e, k)
	} else if e.ratchet != ratchetOn || extendable(n) || fastPaths && oneWay(n) {
		ok = n.match(st, pos, c, e, k)
	} else {
		var p int
		var cc *capList
		p, cc, ok = once(n, st, pos, c, e)
		ok = ok && k(p, cc)
	}
	st.shallower()
	return ok
}

// fastPaths has the matcher skip machinery that can't change the result. That's
// committing to an atom that matches only one way (oneWay), a greedy repeat as
// a loop (loop), once's results in slots on the state, and seq stepping over
// atoms in a loop. Tests turn it off to check that the fast paths change
// nothing, as skipStarts does for Find.
var fastPaths = true

// oneWay reports whether n calls its continuation at most once, at the one
// place it can match: a literal, a class, an anchor, a regex or a
// backreference. Committing to its first match, as ratchet does, then
// changes nothing, so step can match it directly, without the closure once
// needs to catch a first match.
func oneWay(n Node) bool {
	switch n.(type) {
	case lit, class, anchor, re, backref, *code, *myVar:
		return true
	}
	return false
}

// loopable reports whether q can be matched by loop: a greedy repeat with
// no separator, of an item that commits to its first match under ratchet,
// which so takes as many items as it can and never gives one back.
func (q *Quant) loopable() bool {
	if q.sep != nil || q.frugal || q.gives || q.vars {
		return false
	}
	if lit, isLit := q.item.(lit); isLit {
		return len(lit.rs) > 0 // an empty literal could repeat forever
	}
	return !extendable(q.item)
}

// atomItem reports whether q is a greedy repeat, with no separator, of a
// class or a non-empty literal, whose items each match one width of text
// (a class that takes \r\n whole doesn't),
// so that backtrack can give them back without matching them again.
func (q *Quant) atomItem() bool {
	if q.sep != nil || q.frugal {
		return false
	}
	switch item := q.item.(type) {
	case class:
		return !item.takesCRLF()
	case lit:
		return len(item.rs) > 0
	}
	return false
}

// sepFirst reports whether q can start with its separator, having no items.
func (q *Quant) sepFirst() bool { return q.trailing && q.min == 0 }

// endless reports whether an item that matches no text, after count others,
// could be followed by another for ever. One with a maximum can't, and nor
// can the first of a list, as a separator comes next: they're kept, as in
// Raku.
func (q *Quant) endless(count int) bool {
	return q.max < 0 && (q.sep == nil || count > 0)
}

// loop is what iter does for a loopable q under ratchet, when failures
// aren't being tracked, without its closures or recursion: take items
// while they match, up to the maximum, then go on if there are enough.
// It ticks as iter does, once for each item and once more, so StepLimit is
// reached at the same step, and it reaches the depths iter's recursion
// would, so DepthLimit is too. st.depth is step's own level on entry.
func (q *Quant) loop(st *state, pos int, c *capList, e env, k cont) bool {
	p, cc, ok := q.loopAt(st, pos, c, e)
	return ok && k(p, cc)
}

// loopAt is loop without a continuation: where the repeat ends, and the
// captures then, or false.
func (q *Quant) loopAt(st *state, pos int, c *capList, e env) (int, *capList, bool) {
	p, cc, count := q.take(st, pos, c, e)
	return p, cc, count >= q.min
}

// take takes q's items while they match, as loop does, and gives where
// they end, the captures then, and how many it took. st.depth is as it
// was on entry when it returns.
func (q *Quant) take(st *state, pos int, c *capList, e env) (int, *capList, int) {
	base := st.depth
	reach := func(d int) {
		st.depth = base + d
		if st.maxDepth > 0 && st.depth > st.maxDepth {
			panic(st.depthLimitError())
		}
	}
	count := 0
	deep := 0 // the items iter would recurse for: not those of empty, below
	for {
		st.tick()
		reach(1 + 2*deep) // iter, for this item
		if q.max >= 0 && count >= q.max {
			break
		}
		reach(2 + 2*deep) // step, matching the item
		var p int
		var ok bool
		switch item := q.item.(type) {
		case class:
			p, ok = item.at(st, pos, e)
		case lit:
			p, ok = item.at(st, pos, e)
		default:
			var cc *capList
			p, cc, ok = firstAt(item, st, pos, c, e)
			if ok && p == pos && count >= q.min {
				if q.endless(count) || cc == c && !st.apart(q, c, cc) {
					// It would repeat for ever, or to no effect.
					ok = false
				} else if !st.apart(q, c, cc) {
					deep-- // the rest are the same, which iter doesn't recurse for
				}
			}
			if ok {
				c = cc
			}
		}
		if !ok {
			break
		}
		pos = p
		count++
		deep++
	}
	st.depth = base
	return pos, c, count
}

// backtrack is iter for a repeat with atomItem outside ratchet, when
// failures aren't being tracked: take as many items as it can, as loop
// does, then go on with each count in turn, most first, at the depth
// iter's recursion would have reached it, without matching an item again.
func (q *Quant) backtrack(st *state, pos int, c *capList, e env, k cont) bool {
	base := st.depth
	end, _, count := q.take(st, pos, c, e)
	width := 1
	if lit, isLit := q.item.(lit); isLit {
		width = len(lit.rs)
	}
	for n := count; n >= q.min; n-- {
		st.depth = base + 1 + 2*n
		if k(end-(count-n)*width, c) {
			st.depth = base
			return true
		}
	}
	st.depth = base
	return false
}

// firstAt is what step does under ratchet for n, which isn't extendable,
// without a continuation: n's first match, and the captures then.
func firstAt(n Node, st *state, pos int, c *capList, e env) (int, *capList, bool) {
	if q, isQuant := n.(*Quant); isQuant && st.tr == nil && q.loopable() {
		return q.loopAt(st, pos, c, e)
	}
	return once(n, st, pos, c, e)
}

// extendable reports whether n holds something that can be matched another way
// under ratchet: a frugal quantifier, which can take more, or one with a !, or anything
// under :!r, which can give something back. As in Raku, a token commits to an alternation, a
// quantifier, a capture ( ... ) and a call, and never to brackets as such, so what
// follows can go back through [ ... ], $<name>=[ ... ], &, ~ and an adverb to
// something in them that isn't one of those. It can go back to the last branch of
// || too, which Raku doesn't commit to, as it does to those before.
func extendable(n Node) bool {
	switch n := n.(type) {
	case *Quant:
		return n.frugal || n.gives
	case seq:
		return slices.ContainsFunc(n, extendable)
	case conj:
		return slices.ContainsFunc(n, extendable)
	case first:
		return len(n) > 0 && extendable(n[len(n)-1])
	case *goal:
		return extendable(n.seq())
	case *named:
		return extendable(n.inner)
	case *mode:
		return n.ratchet != nil && !*n.ratchet || extendable(n.inner)
	}
	return false
}

// Literals and character classes.

type lit struct{ rs []rune }

// Lit matches s exactly, or ignoring case inside IgnoreCase.
func Lit(s string) Node { return lit{[]rune(nfc(s))} }

func (n lit) match(st *state, pos int, c *capList, e env, k cont) bool {
	if p, ok := n.at(st, pos, e); ok {
		return k(p, c)
	}
	return false
}

// at matches n at pos, without a continuation: where it ends, or false,
// having recorded the failure, as match does.
func (n lit) at(st *state, pos int, e env) (int, bool) {
	if pos+len(n.rs) > st.end {
		st.fail(pos, n, e)
		return 0, false
	}
	for i, r := range n.rs {
		if !runeEq(st.in[pos+i], r, e.ci) {
			st.fail(pos, n, e)
			return 0, false
		}
	}
	return pos + len(n.rs), true
}

func runeEq(a, b rune, ci bool) bool {
	if a == b {
		return true
	}
	if !ci {
		return false
	}
	for f := unicode.SimpleFold(a); f != a; f = unicode.SimpleFold(f) {
		if f == b {
			return true
		}
	}
	return false
}

type class struct {
	in   func(rune) bool
	desc string // for failure reports, as the grammar writes it: \d, <[a..z]>

	// raku is what else a class written in Raku syntax says, or nil. It's a
	// pointer to keep a class small, as the matcher copies it at every
	// character: one more field took a pay parse 3% longer.
	raku *rakuClass
}

type rakuClass struct {
	// inCI is the class under :i, which folds the case of its sets but not
	// of its properties or named classes, as Raku does: :i <[a..z] - :Ll>
	// is <[A..Z]>. Without it, under :i a character matches if any case of
	// it is in.
	inCI func(rune) bool

	// crlf is whether \r\n is one of its characters, as it is for \n and
	// <[\n]>, which take both.
	crlf bool

	// lit is whether it's a literal in Raku, as \- is, and parts are what
	// Raku makes of one that isn't one test of one character, or nil; see
	// prefixer.class.
	lit   bool
	parts []classPart
}

// classPart is one part of a class written in more than one, as Raku puts
// them together: a test, a call, or something that ends a declarative
// prefix.
type classPart struct {
	in, inCI func(rune) bool
	fate     bool
	call     string      // the rule Raku calls for it, as it does upper
	then     []classPart // what follows, for one that looks ahead first
}

// takesCRLF reports whether n takes \r\n whole.
func (n class) takesCRLF() bool { return n.raku != nil && n.raku.crlf }

// Class matches one character for which in returns true.
func Class(in func(rune) bool) Node { return class{in: in, desc: "a character of a class"} }

func (n class) match(st *state, pos int, c *capList, e env, k cont) bool {
	if p, ok := n.at(st, pos, e); ok {
		return k(p, c)
	}
	return false
}

// at matches n at pos, without a continuation, as lit.at does.
func (n class) at(st *state, pos int, e env) (int, bool) {
	if pos >= st.end {
		st.fail(pos, n, e)
		return 0, false
	}
	r := st.in[pos]
	if e.ci && n.raku != nil && n.raku.inCI != nil {
		if !n.raku.inCI(r) {
			st.fail(pos, n, e)
			return 0, false
		}
		return n.raku.after(st, r, pos), true
	}
	ok := n.in(r)
	if !ok && e.ci {
		for f := unicode.SimpleFold(r); f != r && !ok; f = unicode.SimpleFold(f) {
			ok = n.in(f)
		}
	}
	if !ok {
		st.fail(pos, n, e)
		return 0, false
	}
	return n.raku.after(st, r, pos), true
}

// after is where a class's match of r, at pos, ends: after both characters
// of a \r\n, if it takes that whole.
func (c *rakuClass) after(st *state, r rune, pos int) int {
	if r == '\r' && c != nil && c.crlf && midCRLF(st.in, pos+1) {
		return pos + 2
	}
	return pos + 1
}

func isDigit(r rune) bool { return unicode.IsDigit(r) }
func isAlpha(r rune) bool { return unicode.IsLetter(r) || r == '_' } // Raku's <alpha> includes _
func isWord(r rune) bool  { return isAlpha(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) }
func isSpace(r rune) bool { return unicode.IsSpace(r) }
func isHSpace(r rune) bool {
	return r == '\t' || unicode.Is(unicode.Zs, r)
}
func isVSpace(r rune) bool                  { return r >= '\n' && r <= '\r' || r == 0x85 || r == 0x2028 || r == 0x2029 }
func not(f func(rune) bool) func(rune) bool { return func(r rune) bool { return !f(r) } }

// The character classes of Raku's backslash sequences.
var (
	AnyChar Node = class{in: func(rune) bool { return true }, desc: "any character"} // .
	Digit   Node = class{in: isDigit, desc: `\d`}                                    // \d
	Word    Node = class{in: isWord, desc: `\w`}                                     // \w
	Space   Node = class{in: isSpace, desc: `\s`}                                    // \s
)

// Regexes from regexp2, as terminals.

type re struct {
	rx, rxI *regexp2.Regexp
	pattern string
	empty   bool    // can match empty text somewhere; see reCanBeEmpty
	span    *reSpan // for a lookbehind
	last    bool    // the last thing in a lookbehind; see markLast
}

// Re matches pattern, a Perl-style regex (as scalar's M takes), at the
// current position. It's one atom: whatever it matches first is final, as
// if it were a token, but in a lookbehind, as After makes, which finds any way
// it can match. As with scalar's regexes, an invalid pattern panics,
// and so does a match that runs longer than scalar.RegexTimeout.
func Re(pattern string) Node {
	pattern = nfc(pattern)
	src := `\G(?:` + pattern + `)`
	n := re{regexp2.MustCompile(src, regexp2.None), regexp2.MustCompile(src, regexp2.IgnoreCase), pattern, reCanBeEmpty(pattern), newReSpan(pattern), false}
	n.rx.MatchTimeout, n.rxI.MatchTimeout = scalar.RegexTimeout, scalar.RegexTimeout
	return n
}

// reCanBeEmpty reports whether pattern can match empty text anywhere, for
// Check's left-recursion test. Matching it against an empty string isn't
// enough: (?=x) and \b match nothing there, but match empty text before an
// x or a word. A zero-width assertion only ever rules matches out, so the
// pattern without its assertions matches everything the pattern does, and
// can match empty text if the pattern can. If the stripped pattern doesn't
// compile, as when a backreference refers to a group inside a lookaround,
// assume it can.
func reCanBeEmpty(pattern string) bool {
	rx, err := regexp2.Compile(`\A(?:`+stripAssertions(pattern)+`)`, regexp2.None)
	if err != nil {
		return true
	}
	ok, err := rx.MatchString("")
	return ok || err != nil
}

// stripAssertions removes pattern's zero-width assertions: lookarounds,
// \b, \B, \A, \z, \Z, \G, ^ and $. Inside a character class, those are
// characters, and stay.
func stripAssertions(pattern string) string {
	rs := []rune(pattern)
	var out []rune
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; {
		case r == '\\' && i+1 < len(rs):
			if !strings.ContainsRune("bBAzZG", rs[i+1]) {
				out = append(out, r, rs[i+1])
			}
			i++
		case r == '[':
			end := classEnd(rs, i)
			out = append(out, rs[i:end]...)
			i = end - 1
		case r == '^' || r == '$':
		case r == '(' && isLookaround(rs[i+1:]):
			i = groupEnd(rs, i) - 1
		default:
			out = append(out, r)
		}
	}
	return string(out)
}

// isLookaround reports whether rest, the pattern after a (, starts a
// lookaround: ?=, ?!, ?<= or ?<!. (?<name> is a named group.
func isLookaround(rest []rune) bool {
	s := string(rest[:min(len(rest), 3)])
	return strings.HasPrefix(s, "?=") || strings.HasPrefix(s, "?!") || s == "?<=" || s == "?<!"
}

// classEnd returns the index after the character class starting at
// rs[start]. A ] first in the class, or after ^, is a character.
func classEnd(rs []rune, start int) int {
	i := start + 1
	if i < len(rs) && rs[i] == '^' {
		i++
	}
	if i < len(rs) && rs[i] == ']' {
		i++
	}
	for ; i < len(rs); i++ {
		switch rs[i] {
		case '\\':
			i++
		case ']':
			return i + 1
		}
	}
	return len(rs)
}

// groupEnd returns the index after the group starting at rs[start], minding
// nested groups, escapes and classes.
func groupEnd(rs []rune, start int) int {
	depth := 0
	for i := start; i < len(rs); i++ {
		switch rs[i] {
		case '\\':
			i++
		case '[':
			i = classEnd(rs, i) - 1
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return len(rs)
}

func (n re) match(st *state, pos int, c *capList, e env, k cont) bool {
	if st.behind && e.ratchet != ratchetOn {
		return n.matchBehind(st, pos, c, e, k)
	}
	end := n.end(st, pos, e.ci)
	if end < 0 {
		st.fail(pos, n, e)
		return false
	}
	return k(end, c)
}

// end is where the pattern's match at pos ends, or -1: the first it finds,
// and in a lookbehind, for a token called there, the first that ends by the
// place, if that's not the same.
func (n re) end(st *state, pos int, ci bool) int {
	if pos > st.end {
		return -1 // past the \n of a \r\n the place is in the middle of
	}
	in := st.in
	if !n.span.looks {
		in = in[:st.end] // so it stops there, in the order it prefers
	}
	end := n.first(in, pos, ci)
	if end <= st.end {
		return end
	}
	st.tick()
	if length := n.span.ofLength(st.in, pos, lengths{0, st.end - pos, ci}); length >= 0 {
		return pos + length
	}
	return -1
}

// first is where the pattern's first match in in at pos ends, or -1.
func (n re) first(in []rune, pos int, ci bool) int {
	rx := n.rx
	if ci {
		rx = n.rxI
	}
	if m := findAt(rx, in, pos); m != nil && m.Index == pos {
		return pos + m.Length
	}
	return -1
}

// matchBehind is match for a pattern written in a lookbehind, which finds any
// way to end at its place: it goes on from each end the pattern can have, not
// only the first regexp2 gives. If it's last, it can only end at the place.
func (n re) matchBehind(st *state, pos int, c *capList, e env, k cont) bool {
	if pos > st.end {
		return false
	}
	if n.last {
		st.tick()
		return n.span.matches(st, pos, st.end, e.ci) && k(st.end, c)
	}
	in := st.in
	if !n.span.looks {
		in = in[:st.end]
	}
	if n.first(in, pos, e.ci) < 0 {
		st.fail(pos, n, e)
		return false // nothing starts here, wherever it might end
	}
	before := st.vars
	var each func(least, most int) bool
	each = func(least, most int) bool {
		if least > most {
			return false
		}
		st.tick()
		length := n.span.within(st, pos, least, most, e.ci)
		if length < 0 {
			return false
		}
		if k(pos+length, c) {
			return true
		}
		st.vars = before
		return each(length+1, most) || each(least, length-1)
	}
	if each(0, st.end-pos) {
		return true
	}
	st.fail(pos, n, e)
	return false
}

func findAt(rx *regexp2.Regexp, in []rune, pos int) *regexp2.Match {
	m, err := rx.FindRunesMatchStartingAt(in, pos)
	if err != nil {
		panic("grammar: " + err.Error())
	}
	return m
}

// reSpan asks whether a pattern can match from one place to another, for a
// lookbehind: any way it can, where regexp2 gives only its first. Its regexes
// are made when they're first needed, as few patterns are in a lookbehind.
type reSpan struct {
	pattern string
	looks   bool // it has an assertion, such as \b, so it has to see all the text
	atomic  bool // it has a (?>…), which takes all that the text it's given has
	oneWay  bool // read backwards, it might not match the same; see readsBack

	whole, back reLazy
	sized       sync.Map // lengths → *regexp2.Regexp
	kept        atomic.Int32
}

func newReSpan(pattern string) *reSpan {
	return &reSpan{
		pattern: pattern,
		looks:   stripAssertions(pattern) != pattern || strings.Contains(pattern, `(?(`), // (?(x)…) looks for an x
		atomic:  strings.Contains(pattern, `(?>`),
		oneWay:  !readsBack(pattern),
	}
}

// lengths are the fewest and the most characters a match may have, with no most
// if it's negative.
type lengths struct {
	least, most int
	ci          bool
}

// maxLengths is how many regexes for lengths a pattern keeps. Those past it
// are made each time.
const maxLengths = 1 << 9

// matches reports whether the pattern can match all of the text from start to
// end.
//
// With no assertion, that's whether it can match to the end of a text cut
// there. One with an assertion has to see what comes after, so it's asked for a
// match of that length, by a regex made for it. Reading back from the end
// mostly saves that: if nothing ends there, or what does starts at start,
// that's the answer.
func (s *reSpan) matches(st *state, start, end int, ci bool) bool {
	if !s.looks {
		m := findAt(s.whole.get(`\G(?:`+s.pattern+`)\z`, ci), st.in[:end], start)
		return m != nil && m.Index == start
	}
	if !s.oneWay {
		if !s.endsAt(st, end, ci) {
			return false
		}
		if st.readBack.start == start {
			return true
		}
	}
	length := end - start
	if length >= 16 {
		// Few patterns match much, so whether this one can match as far as
		// the power of 2 below saves a regex for most lengths.
		if s.ofLength(st.in, start, lengths{1 << (bits.Len(uint(length)) - 1), -1, ci}) < 0 {
			return false
		}
	}
	return s.ofLength(st.in, start, lengths{length, length, ci}) >= 0
}

// endsAt reports whether any match of the pattern ends at end, which it has to
// be able to read backwards from; see readsBack.
func (s *reSpan) endsAt(st *state, end int, ci bool) bool {
	b := &st.readBack
	if b.span != s || b.end != end || b.ci != ci {
		*b = readBack{s, end, ci, s.startOf(st.in, end, ci)}
	}
	return b.start >= 0
}

// readBack is where startOf last found a match to start, for a lookbehind that
// asks of the same end from one start after another.
type readBack struct {
	span  *reSpan
	end   int
	ci    bool
	start int
}

// within is the length of a match at start of from least to most characters, or
// -1. There may be others. Where it can, it's given no more text than that, which
// is sooner than asking for no more, but a (?>…) would give back for it.
func (s *reSpan) within(st *state, start, least, most int, ci bool) int {
	in := st.in
	switch {
	case s.looks:
	case s.atomic:
		in = in[:st.end]
	default:
		in = in[:start+most]
	}
	length := s.ofLength(in, start, lengths{least, -1, ci})
	if length > most {
		length = s.ofLength(in, start, lengths{least, most, ci})
	}
	return length
}

// ofLength is the length of the pattern's first match at start that has one of
// those lengths, or -1.
func (s *reSpan) ofLength(in []rune, start int, l lengths) int {
	var rx *regexp2.Regexp
	if v, ok := s.sized.Load(l); ok {
		rx = v.(*regexp2.Regexp)
	} else {
		// Fewest is asked as not fewer, which reads back no further than
		// that many: (?<=\G[\s\S]{5,}) reads to the start of the text when
		// it fails.
		src := `\G(?:` + s.pattern + `)`
		switch {
		case l.least == l.most:
			src += fmt.Sprintf(`(?<=\G[\s\S]{%d})`, l.least)
		case l.most >= 0:
			src += fmt.Sprintf(`(?<=\G[\s\S]{%d,%d})`, l.least, l.most)
		case l.least > 0:
			src += fmt.Sprintf(`(?<!\G[\s\S]{0,%d})`, l.least-1)
		}
		rx = compileRe(src, l.ci)
		if s.kept.Add(1) <= maxLengths {
			s.sized.Store(l, rx)
		}
	}
	if m := findAt(rx, in, start); m != nil && m.Index == start {
		return m.Length
	}
	return -1
}

// startOf is a place that a match ending at end starts, read back from there by
// regexp2's own lookbehind, or -1. There may be others.
func (s *reSpan) startOf(in []rune, end int, ci bool) int {
	m := findAt(s.back.get(`\G(?<=(?<`+spanStart+`>`+s.pattern+`))`, ci), in, end)
	if m == nil || m.Index != end {
		return -1
	}
	return m.GroupByName(spanStart).Index
}

// spanStart is the group that says where the match startOf finds starts.
const spanStart = "grammar_start"

// readsBack reports whether pattern matches the same texts read backwards, as
// regexp2 reads a lookbehind. A group it refers back to, as \1, \k<x>, \<x> or
// \'x', isn't matched yet, nor is one that a balancing group, (?<x-y>…), takes
// off, and a group that never gives back takes from the other end. \G would be
// the match's end, not its start. What only looks like one of these is taken for
// one, which is always safe.
func readsBack(pattern string) bool {
	for _, s := range []string{`\k`, `\<`, `\'`, `\G`, `(?>`, `(?(`} {
		if strings.Contains(pattern, s) {
			return false
		}
	}
	for d := '1'; d <= '9'; d++ {
		if strings.Contains(pattern, `\`+string(d)) {
			return false
		}
	}
	return !balances.MatchString(pattern)
}

// balances finds a balancing group, (?<x-y>…), (?<-y>…) or either with quotes.
var balances = regexp.MustCompile(`\(\?[<'][^<>'=!()]*-`)

// reLazy is a regex made when it's first needed, as it is and under :i.
type reLazy struct {
	rx, rxI atomic.Pointer[regexp2.Regexp]
}

func (l *reLazy) get(src string, ci bool) *regexp2.Regexp {
	p := &l.rx
	if ci {
		p = &l.rxI
	}
	rx := p.Load()
	if rx == nil {
		rx = compileRe(src, ci)
		p.Store(rx) // another goroutine's, if it was sooner, is the same
	}
	return rx
}

func compileRe(src string, ci bool) *regexp2.Regexp {
	opts := regexp2.RegexOptions(regexp2.None)
	if ci {
		opts = regexp2.IgnoreCase
	}
	rx := regexp2.MustCompile(src, opts)
	rx.MatchTimeout = scalar.RegexTimeout
	return rx
}

// Anchors.

type anchor int

const (
	aStart anchor = iota
	aEnd
	aLineStart
	aLineEnd
	aWordStart
	aWordEnd
	aNotWithinWord // <!ww>, as <ws> uses
	aBlock         // {}, which always holds; see valueCheck
)

var anchorNames = map[anchor]string{
	aStart: "start of text", aEnd: "end of text", aLineStart: "start of line", aLineEnd: "end of line",
	aWordStart: "start of word", aWordEnd: "end of word", aNotWithinWord: "a word boundary",
}

// The anchors: ^, $, ^^, $$, << and >>.
var (
	Start     Node = aStart
	End       Node = aEnd
	LineStart Node = aLineStart
	LineEnd   Node = aLineEnd
	WordStart Node = aWordStart
	WordEnd   Node = aWordEnd
)

func (n anchor) match(st *state, pos int, c *capList, e env, k cont) bool {
	return n.at(st, pos, e) && k(pos, c)
}

// at reports whether the anchor holds at pos.
func (n anchor) at(st *state, pos int, e env) bool {
	in := st.in
	wordBefore := pos > 0 && isWord(in[pos-1])
	wordAfter := pos < len(in) && isWord(in[pos])
	var ok bool
	switch n {
	case aStart:
		ok = pos == 0
	case aEnd:
		ok = pos == len(in)
	case aLineStart:
		ok = lineStartsAt(in, pos)
	case aLineEnd:
		ok = lineEndsAt(in, pos)
	case aWordStart:
		ok = !wordBefore && wordAfter
	case aWordEnd:
		ok = wordBefore && !wordAfter
	case aNotWithinWord:
		ok = !(wordBefore && wordAfter)
	case aBlock:
		ok = true
	}
	if !ok {
		st.fail(pos, n, e)
	}
	return ok
}

// Sequences and alternations.

type seq []Node

// Seq matches each node in turn.
func Seq(nodes ...Node) Node {
	if len(nodes) == 1 {
		return nodes[0]
	}
	return seq(nodes)
}

func (n seq) match(st *state, pos int, c *capList, e env, k cont) bool {
	return n.from(0, st, pos, c, e, k)
}

func (n seq) from(i int, st *state, pos int, c *capList, e env, k cont) bool {
	// With the fast paths on, a run of literals, classes and anchors is
	// stepped over in a loop, without a closure for each, and so, under
	// ratchet, is anything step would commit to its first match. Each
	// raises the depth before it matches and holds it while the rest of the
	// sequence does, as step would, so DepthLimit is reached where it would
	// be.
	stepped := 0
	for ; fastPaths && i < len(n); i++ {
		item := n[i]
		var p int
		var ok bool
		if atom(item) {
			st.deeper()
			stepped++
			p, ok = atomAt(item, st, pos, e)
		} else if e.ratchet == ratchetOn && !extendable(item) {
			st.deeper()
			stepped++
			p, c, ok = firstAt(item, st, pos, c, e)
		} else {
			break
		}
		if !ok {
			st.depth -= stepped
			return false
		}
		pos = p
	}
	var ok bool
	if i == len(n) {
		ok = k(pos, c)
	} else {
		ok = step(n[i], st, pos, c, e, func(p int, cc *capList) bool {
			return n.from(i+1, st, p, cc, e, k)
		})
	}
	st.depth -= stepped
	return ok
}

// atom reports whether n is a literal, a class or an anchor, which match
// in one way, without a continuation; see atomAt.
func atom(n Node) bool {
	switch n.(type) {
	case lit, class, anchor:
		return true
	}
	return false
}

// atomAt matches an atom at pos, giving the position after it.
func atomAt(n Node, st *state, pos int, e env) (int, bool) {
	switch n := n.(type) {
	case lit:
		return n.at(st, pos, e)
	case class:
		return n.at(st, pos, e)
	}
	return pos, n.(anchor).at(st, pos, e)
}

type alt struct {
	branches []Node
	ranks    atomic.Pointer[ranker] // see state.ranks
	vars     bool                   // a :my is in it; see guarded
}

func newAlt(branches []Node) *alt { return &alt{branches: branches} }

// Alt is Raku's |. The branches are tried in the order of their declarative
// prefixes, the longest first, and the first that matches is the match. A
// prefix is how far a branch could match before the first thing in it that
// takes more than looking at characters, such as <ws> or a lookahead. Of two
// as long, the one that starts with the longer literal is first, then the one
// written first.
func Alt(nodes ...Node) Node { return newAlt(nodes) }

// match tries the branches in the order of their declarative prefixes, as
// Raku does (see prefix.go), until one matches.
func (n *alt) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.tick()
	st.deeper()
	defer st.shallower()
	if st.tr != nil {
		return n.matchAll(st, pos, c, e, k)
	}
	before := st.vars
	rk := st.ranks(n, e.ci)
	for _, i := range rk.order(st, pos) {
		if !rk.mayStart(st, i, pos) {
			continue
		}
		b := n.branches[i]
		if e.ratchet != ratchetOn {
			if b.match(st, pos, c, e, k) {
				return true
			}
		} else if p, cc, ok := once(b, st, pos, c, e); ok {
			return k(p, cc) // a token commits to its first match
		}
		if n.vars {
			st.vars = before
		}
	}
	return false
}

// matchAll is match for a failure report: it takes the same branch, but
// tries every one, so that the report has what each expected.
func (n *alt) matchAll(st *state, pos int, c *capList, e env, k cont) bool {
	before := st.vars
	order := st.ranks(n, e.ci).order(st, pos)
	if e.ratchet != ratchetOn {
		won := -1
		for i, b := range order {
			if n.branches[b].match(st, pos, c, e, k) {
				won = i
				break
			}
			st.vars = before
		}
		// The rest are matched only once, whatever they're in, so that
		// alternations one inside another don't double the work.
		after := st.vars
		for i, b := range n.branches {
			if at := slices.Index(order, int32(i)); at < 0 || won >= 0 && at > won {
				st.vars = before
				once(b, st, pos, c, e)
			}
		}
		st.vars = after
		return won >= 0
	}
	type result struct {
		end  int
		caps *capList
		vars *vars
		ok   bool
	}
	results := make([]result, len(n.branches))
	for i, b := range n.branches {
		p, cc, ok := once(b, st, pos, c, e)
		results[i] = result{p, cc, st.vars, ok}
		st.vars = before
	}
	for _, i := range order {
		if r := results[i]; r.ok {
			st.vars = r.vars
			return k(r.end, r.caps)
		}
	}
	return false
}

// matchLoose is as alt's is, for ||, in the order written.
func (n first) matchLoose(st *state, pos int, c *capList, e env, k cont) bool {
	st.tick()
	before := st.vars
	for _, b := range n {
		if step(b, st, pos, c, e, k) {
			return true
		}
		st.vars = before
	}
	return false
}

// matchLoose is match under ratchet where the branch taken isn't kept: if what
// follows fails, the next is tried. Each branch keeps what's in it. See stepLoose.
func (n *alt) matchLoose(st *state, pos int, c *capList, e env, k cont) bool {
	st.tick()
	before := st.vars
	rk := st.ranks(n, e.ci)
	order := rk.order(st, pos)
	for at, i := range order {
		if st.tr == nil && !rk.mayStart(st, i, pos) {
			continue
		}
		if step(n.branches[i], st, pos, c, e, k) {
			if st.tr != nil { // for what the others expected, as in matchAll
				after := st.vars
				for _, rest := range order[at+1:] {
					st.vars = before
					once(n.branches[rest], st, pos, c, e)
				}
				st.vars = after
			}
			return true
		}
		st.vars = before
	}
	return false
}

type goal struct{ open, inner, close Node }

// Goal is Raku's goal matching, open ~ close inner: open, then inner, then
// close, as Seq(open, inner, close) is, written with the brackets
// together, as in '(' ~ ')' <qualifiers>. As in Raku, a missing close
// fails the match like anything else, so another branch can still match.
// What it adds is in failure reports: ParseErr says which open the close
// was for, and where it was: expected ')' to close '(' from line 1,
// column 17.
func Goal(open, close, inner Node) Node { return &goal{open, inner, close} }

func (n *goal) seq() seq { return seq{n.open, n.inner, n.close} }

func (n *goal) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	defer st.shallower()
	return step(n.open, st, pos, c, e, func(p int, cc *capList) bool {
		before := st.vars
		if step(n.inner, st, p, cc, e, func(p int, cc *capList) bool {
			return n.closeAt(st, pos, p, cc, e, k)
		}) {
			return true
		}
		st.vars = before // the open may try again
		return false
	})
}

// closeAt matches the close at pos, for an open at start. If it fails
// there, the failure is reported as the close for that open; what the
// close itself expected is left out, as one says the other.
func (n *goal) closeAt(st *state, start, pos int, c *capList, e env, k cont) bool {
	t := st.tr
	if t == nil {
		return step(n.close, st, pos, c, e, k)
	}
	matched := false
	t.quiet++
	ok := step(n.close, st, pos, c, e, func(p int, cc *capList) bool {
		matched = true
		t.quiet--
		defer func() { t.quiet++ }()
		return k(p, cc)
	})
	t.quiet--
	if !matched {
		line, col := lineCol(st.in, start)
		st.failAs(pos, fmt.Sprintf("%s to close %s from line %d, column %d", describe(n.close, e.ci), describe(n.open, e.ci), line, col))
	}
	return ok
}

type conj []Node

// Conj is Raku's & and &&: every node matches, over the same text, as in
// [ <:Lu> \S* ]+ % ' ' & @titles, a list phrase in title case. Each must
// start where the first does and end where it ends. In a regex, they
// backtrack until they agree: [ \w+ && ab ] c matches "abc", as \w+ gives
// back the c. In a token, each takes its first match, and they must agree
// on that. The captures of all of them are kept. Raku may try &'s branches
// in any order, and && left to right; with no code to watch, the two are
// the same, so both are Conj, tried left to right.
func Conj(nodes ...Node) Node { return conj(nodes) }

func (n conj) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.tick()
	st.deeper()
	defer st.shallower()
	return step(n[0], st, pos, c, e, func(end int, cc *capList) bool {
		return n.rest(1, st, pos, end, cc, e, k)
	})
}

// rest matches the nodes from i on over in[start:end], each ending exactly
// at end. Where one ends elsewhere, a failure report says where they part,
// and which they were.
func (n conj) rest(i int, st *state, start, end int, c *capList, e env, k cont) bool {
	if i == len(n) {
		return k(end, c)
	}
	before := st.vars
	if step(n[i], st, start, c, e, func(p int, cc *capList) bool {
		if p != end {
			if st.tr != nil {
				st.failAs(min(p, end), describe(n[0], e.ci)+" and "+describe(n[i], e.ci)+" to match the same text")
			}
			return false
		}
		return n.rest(i+1, st, start, end, cc, e, k)
	}) {
		return true
	}
	st.vars = before // n[0] may try again
	return false
}

type backref struct{ key string }

// Backref is $<name>, or $0 for the first positional capture: it matches
// the text the capture last matched, as Raku's does: a separator used
// again, as in \d+ $<sep>=<[,.]> \d ** 3 - \d+ $<sep> \d ** 3, or a
// closing quote. Of a capture that matched more than once, it's the last
// match and those before it with nothing between them, as one text: all of
// <x>+, but only the last of <x>+ % ','. As in Raku, it matches exactly, even
// under :i, and fails if the capture hasn't matched yet. It sees captures in
// the rule it's in, not in a capture group around it.
func Backref(name string) Node { return backref{name} }

func (n backref) match(st *state, pos int, c *capList, e env, k cont) bool {
	var first, last *mnode
	for cc := c; cc != nil; cc = cc.next {
		if cc.key != n.key || cc.m == first {
			continue // another name, or, as in $<x>=<x>, the same match again
		}
		if last == nil {
			last = cc.m
		} else if cc.m.to != first.from {
			break
		}
		first = cc.m
	}
	if last != nil {
		want := st.in[first.from:last.to]
		if pos+len(want) <= st.end && slices.Equal(st.in[pos:pos+len(want)], want) {
			return k(pos+len(want), c)
		}
	}
	st.fail(pos, n, e)
	return false
}

type first []Node

// First is Raku's ||: the first branch that matches wins.
func First(nodes ...Node) Node { return first(nodes) }

func (n first) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.tick()
	st.deeper()
	defer st.shallower()
	// As in Raku, a token commits to every branch but the last, which can be
	// matched another way, if it's extendable. If it isn't, step has committed to n.
	last := len(n) - 1
	commit := e.ratchet == ratchetOn && extendable(n)
	for i, b := range n {
		if commit && i < last {
			if p, cc, ok := once(b, st, pos, c, e); ok {
				return k(p, cc)
			}
		} else if b.match(st, pos, c, e, k) {
			return true
		}
	}
	return false
}

// Quantifiers.

// Quant is a quantified node: ?, *, +, or ** min..max, optionally with a
// separator (% or %%) and frugal (?) rather than greedy.
type Quant struct {
	item     Node
	min, max int // max < 0: no limit
	sep      Node
	trailing bool // %%: a separator may follow the last item, or come alone if there are none
	counted  bool // written as a count, whose captures are lists however few, as in Raku
	frugal   bool
	gives    bool // written with a !, as in +!: it can give items back, even under ratchet
	vars     bool // a :my is in it; see guarded
}

// Opt is n?.
func Opt(n Node) *Quant { return &Quant{item: n, max: 1} }

// Star is n*.
func Star(n Node) *Quant { return &Quant{item: n, max: -1} }

// Plus is n+.
func Plus(n Node) *Quant { return &Quant{item: n, min: 1, max: -1} }

// Repeat is n ** min..max; a negative max is no limit, as in ** 2..*. A
// capture in n is a list, even with a max of 1, as in Raku, where Opt's isn't.
func Repeat(n Node, min, max int) *Quant {
	return &Quant{item: n, min: min, max: max, counted: true}
}

// Sep returns q with sep between items, as % does.
func (q *Quant) Sep(sep Node) *Quant {
	r := *q
	r.sep, r.trailing = sep, false
	return &r
}

// SepTrailing returns q with sep between items and optionally after the
// last, as %% does. As in Raku, a q that may have no items matches sep alone.
func (q *Quant) SepTrailing(sep Node) *Quant {
	r := *q
	r.sep, r.trailing = sep, true
	return &r
}

// Frugal returns q matching as few items as it can, as *? and +? do.
func (q *Quant) Frugal() *Quant {
	r := *q
	r.frugal = true
	return &r
}

func (q *Quant) match(st *state, pos int, c *capList, e env, k cont) bool {
	if fastPaths && (e.ratchet != ratchetOn || q.gives) && st.tr == nil && q.atomItem() {
		return q.backtrack(st, pos, c, e, k)
	}
	if e.ratchet == ratchetOn && q.keeps() {
		return q.keep(st, pos, c, e, k)
	}
	if st.behind && e.ratchet != ratchetOn && countEmpties && !st.reads(q) {
		// Failures are kept for a repeat with no limit too, as [ \w+ ' '? ]+
		// can divide a text in so many ways, and a lookbehind mostly fails.
		return q.counting(st, pos, c, e, 0, k, newFailures(q))
	}
	if q.revisits(st, e) && countEmpties && st.ways == nil && !st.reads(q) {
		// These can divide a text in as many ways, where until v0.17.0 they had one.
		return q.counting(st, pos, c, e, 0, k, newFailures(q))
	}
	if q.endless(0) || solid(q.item) {
		return q.iter(st, pos, c, e, 0, k)
	}
	var failed *failures
	if q.max != 1 && countEmpties && st.ways == nil && !st.reads(q) {
		failed = newFailures(q)
	}
	return q.counting(st, pos, c, e, 0, k, failed)
}

// keeps reports whether q, under ratchet, has to be matched by keep: a greedy
// repeat of something extendable, or with a separator that is. Any other item
// is kept by step. A frugal repeat keeps none of its items, as in Raku, nor
// does one with %%, whose items can give something back for it to have enough
// of them.
func (q *Quant) keeps() bool {
	return !q.frugal && !q.gives && !q.trailing && (extendable(q.item) || q.sep != nil && extendable(q.sep))
}

// keep is iter for a repeat that keeps each item, with the separator before
// it, once they've matched. The separator can be matched another way for the
// item to match, and neither can for the next item to, so [ :!r a+ ] ** 2
// doesn't match "aa": the first item has both.
func (q *Quant) keep(st *state, pos int, c *capList, e env, k cont) bool {
	behind := st.behind
	st.behind = false // as in once
	st.deeper()
	count := 0
	for {
		st.tick()
		if q.max >= 0 && count >= q.max {
			break
		}
		before := st.vars
		p, cc, ok := q.next(st, pos, c, e, count)
		if !ok {
			if q.vars {
				st.vars = before
			}
			break
		}
		same := p == pos && cc == c && count >= q.min && !q.vars && !st.apart(q, c, cc) &&
			(q.sep == nil || count > 0) // a separator comes before the next, as in emptied.empty
		pos, c = p, cc
		count++
		if same {
			break // the rest are the same, to no effect
		}
	}
	st.shallower()
	st.behind = behind
	return count >= q.min && k(pos, c)
}

// next gives the first way to match q's next item, after count others, with
// the separator before it: where it ends, and the captures then.
func (q *Quant) next(st *state, pos int, c *capList, e env, count int) (end int, caps *capList, ok bool) {
	item := func(p0 int, c0 *capList) bool {
		// As in iter, an item beyond the minimum is optional.
		t := st.tr
		optional := t != nil && count >= q.min
		if optional {
			t.opt = append(t.opt, p0)
		}
		ok := q.how()(q.item, st, p0, c0, e, func(p int, cc *capList) bool {
			if p == pos && count >= q.min && q.endless(count) {
				return false // an empty item would repeat forever
			}
			end, caps = p, cc
			return true
		})
		if optional {
			t.opt = t.opt[:len(t.opt)-1]
		}
		return ok
	}
	if count > 0 && q.sep != nil {
		ok = step(q.sep, st, pos, c, e, item)
	} else {
		ok = item(pos, c)
	}
	return end, caps, ok
}

// iter matches q from its count-th item on.
func (q *Quant) iter(st *state, pos int, c *capList, e env, count int, k cont) bool {
	st.tick()
	st.deeper()
	defer st.shallower()
	more := func() bool {
		if q.max >= 0 && count >= q.max {
			return false
		}
		item := func(p0 int, c0 *capList) bool {
			// An item beyond the minimum is optional: note where it
			// starts, for failure reports, while it's being tried.
			t := st.tr
			optional := t != nil && count >= q.min
			if optional {
				t.opt = append(t.opt, p0)
			}
			ok := q.how()(q.item, st, p0, c0, e, func(p int, cc *capList) bool {
				if p == pos && count >= q.min && q.endless(count) {
					return false // an empty item would repeat forever
				}
				if optional {
					t.opt = t.opt[:len(t.opt)-1]
				}
				res := q.iter(st, p, cc, e, count+1, k)
				if optional {
					t.opt = append(t.opt, p0)
				}
				return res
			})
			if optional {
				t.opt = t.opt[:len(t.opt)-1]
			}
			return ok
		}
		if count > 0 && q.sep != nil {
			return step(q.sep, st, pos, c, e, item)
		}
		return item(pos, c)
	}
	done := func() bool {
		return count >= q.min && q.end(st, pos, c, e, k)
	}
	if q.frugal {
		return done() || more()
	}
	if !q.vars {
		return more() || done()
	}
	before := st.vars
	if more() {
		return true
	}
	st.vars = before
	return done()
}

// counting is iter where an item that matches no text may be kept, and is
// counted rather than tried again. failed is where q is known not to match,
// or nil; see emptied. It's apart from iter because what its closures hold
// for that made every repeat about 6% slower.
func (q *Quant) counting(st *state, pos int, c *capList, e env, count int, k cont, failed *failures) bool {
	st.tick()
	before := st.vars
	if failed.has(before, pos, count) {
		return false
	}
	st.deeper()
	defer st.shallower()
	var em *emptied // only where an empty item is kept; it's never set again
	if count >= q.min && count != q.max && !q.endless(count) && !solid(q.item) {
		em = &emptied{q: q, st: st, pos: pos, e: e, before: c, count: count, k: k, failed: failed, depth: st.depth}
	}
	more := func() bool {
		if q.max >= 0 && count >= q.max {
			return false
		}
		item := func(p0 int, c0 *capList) bool {
			// An item beyond the minimum is optional: note where it
			// starts, for failure reports, while it's being tried.
			t := st.tr
			optional := t != nil && count >= q.min
			if optional {
				t.opt = append(t.opt, p0)
			}
			ok := q.how()(q.item, st, p0, c0, e, func(p int, cc *capList) bool {
				if p == pos && count >= q.min && q.endless(count) {
					return false // an empty item would repeat forever
				}
				if optional {
					t.opt = t.opt[:len(t.opt)-1]
				}
				var res bool
				switch {
				case em == nil:
					res = q.counting(st, p, cc, e, count+1, k, failed)
				case p == pos && !q.vars && !st.apart(q, c, cc):
					res = em.empty(cc)
				default:
					res = em.deepest() || q.counting(st, p, cc, e, count+1, k, failed)
				}
				if optional {
					t.opt = append(t.opt, p0)
				}
				return res
			})
			if optional {
				t.opt = t.opt[:len(t.opt)-1]
			}
			return ok
		}
		if count > 0 && q.sep != nil {
			return step(q.sep, st, pos, c, e, item)
		}
		return item(pos, c)
	}
	done := func() bool {
		if count < q.min || em != nil && em.seen && !q.frugal {
			return false // too few, or it has been tried, after an empty item
		}
		return q.end(st, pos, c, e, k)
	}
	if q.frugal {
		if done() || more() {
			return true
		}
		failed.add(q, before, pos, count)
		return false
	}
	if more() {
		return true
	}
	if q.vars {
		st.vars = before
	}
	if done() {
		return true
	}
	failed.add(q, before, pos, count)
	return false
}

// end goes on after q's last item, and perhaps a separator.
func (q *Quant) end(st *state, pos int, c *capList, e env, k cont) bool {
	return q.trailing && step(q.sep, st, pos, c, e, k) || k(pos, c)
}

// revisits reports whether q can go back into items that a token keeps elsewhere, as
// one that's frugal or has a ! can, or into a pattern list. A text that then fails is
// gone over in every way the items can divide it, unless failures are kept.
func (q *Quant) revisits(st *state, e env) bool {
	if q.max == 1 || solid(q.item) && (q.sep == nil || solid(q.sep)) {
		return false
	}
	if e.ratchet != ratchetOn {
		u := st.unreadQuants()
		return len(u.lists) > 0 && u.lists[q]
	}
	return q.frugal || q.gives
}

// how is the way to match one of q's items: step, or stepLoose for a repeat that's
// frugal or has a !. It's chosen here, and not in a function that calls one of them,
// as that took BenchmarkAlternation 6% longer.
func (q *Quant) how() func(Node, *state, int, *capList, env, cont) bool {
	if q.frugal || q.gives {
		return stepLoose
	}
	return step
}

// stepLoose is step for the item of a repeat that's frugal or has a !. Raku doesn't
// have a token keep what one of those repeats, so what follows can go back into it:
// another branch, if it's a choice, or another match of a regex it calls. What's in the
// item's own brackets, or a capture's, is kept as ever.
func stepLoose(n Node, st *state, pos int, c *capList, e env, k cont) bool {
	le, ok := looseIn(n, e)
	if !ok || e.ratchet != ratchetOn {
		return step(n, st, pos, c, e, k)
	}
	if m, isMode := n.(*mode); isMode { // a choice with a :my in it; see guarded
		before := st.vars
		if stepLoose(m.inner, st, pos, c, e, k) {
			return true
		}
		st.vars = before
		return false
	}
	st.deeper()
	defer st.shallower()
	switch n := n.(type) {
	case *alt:
		return n.matchLoose(st, pos, c, le, k)
	case first:
		return n.matchLoose(st, pos, c, le, k)
	}
	return n.match(st, pos, c, le, k)
}

// looseIn reports whether n, the item of a repeat that doesn't keep it, could
// match in more ways than one under ratchet, and gives what to match it with.
func looseIn(n Node, e env) (env, bool) {
	switch n := n.(type) {
	case *alt, first:
		return e, true
	case *call, patterns:
		e.ratchet = ratchetOff
		return e, true
	case *named:
		return looseIn(n.inner, e)
	case *mode:
		if n.guard {
			return looseIn(n.inner, e)
		}
	}
	return e, false
}

// one matches one more of q's items at pos, with a separator before it, as
// iter does for those past the minimum.
func (q *Quant) one(st *state, pos int, c *capList, e env, k cont) bool {
	item := func(p0 int, c0 *capList) bool {
		t := st.tr
		if t == nil {
			return q.how()(q.item, st, p0, c0, e, k)
		}
		t.opt = append(t.opt, p0)
		ok := q.how()(q.item, st, p0, c0, e, func(p int, cc *capList) bool {
			t.opt = t.opt[:len(t.opt)-1]
			res := k(p, cc)
			t.opt = append(t.opt, p0)
			return res
		})
		t.opt = t.opt[:len(t.opt)-1]
		return ok
	}
	if q.sep != nil {
		return step(q.sep, st, pos, c, e, item)
	}
	return item(pos, c)
}

// solid reports whether n is an atom that always matches some text.
func solid(n Node) bool {
	switch n := n.(type) {
	case class:
		return true
	case lit:
		return len(n.rs) > 0
	}
	return false
}

// emptied is what one count of a repeat with a maximum knows of its items
// that match no text. Raku keeps those, up to the maximum, and so tries what
// follows, and the item's other ways of matching, after every number of them:
// [ a? ] ** 0..30 b on twelve a's takes it for ever. An empty item leads
// nowhere new, though. With fewer to come, what failed before it fails again,
// so they're counted rather than tried:
//
//   - After the first, only more of them can matter, up to the maximum, and
//     then what follows the repeat, once. That's empty.
//   - If that fails, the ways the item has after its empty one are tried, as
//     in a??, after as many empty ones as can be, then one fewer, as Raku
//     tries them, until one leads to a match. That's deepest.
//
// What fails is kept, so that it's tried once from each place and count.
//
// This holds only if nothing tells one number of empty items from another;
// see state.apart.
type emptied struct {
	q      *Quant
	st     *state
	pos    int
	e      env
	before *capList
	count  int // the items before
	k      cont
	failed *failures
	depth  int // of the count's own iter

	seen  bool       // an empty item has been tried
	tried bool       // and so have the ways after it, following more of them
	after []*capList // the captures after one empty item, two, and so on

	filled bool // after goes up to the maximum; see fill
}

// empty goes on after the first empty item, whose captures are then c.
func (em *emptied) empty(c *capList) bool {
	if em.seen {
		return false // as after the last
	}
	em.seen = true
	q, st := em.q, em.st
	em.after = []*capList{c}
	if q.sep != nil && em.count == 0 {
		// A separator comes before the next, so it isn't the same again.
		return q.counting(st, em.pos, c, em.e, 1, em.k, em.failed)
	}
	if q.frugal {
		return false // what follows was tried before the item was
	}
	if _, ok := em.failed.at(em.pos); ok {
		return false // as that did, with as many items as can be
	}
	defer em.level()()
	return q.end(st, em.pos, em.fill(), em.e, em.k)
}

// level puts the matcher's depth back to the count's own, as the matches of
// an empty item aren't one inside another, until what it returns is called.
func (em *emptied) level() func() {
	was := em.st.depth
	em.st.depth = em.depth
	return func() { em.st.depth = was }
}

// fill matches empty items up to the maximum, if they have captures to
// keep, and gives the captures after the last.
func (em *emptied) fill() *capList {
	c := em.after[len(em.after)-1]
	if !em.captures() || em.filled {
		return c
	}
	em.filled = true
	if t := em.st.tr; t != nil {
		// What fails here fails for the first of them too, in its turn.
		t.quiet++
		defer func() { t.quiet-- }()
	}
	for n := em.count + len(em.after); ; n++ {
		em.st.tick()
		if n >= em.q.max {
			return c
		}
		em.q.one(em.st, em.pos, c, em.e, func(p int, cc *capList) bool {
			if p == em.pos {
				c = cc
			}
			return p == em.pos
		})
		em.after = append(em.after, c)
	}
}

// captures reports whether an empty item captures anything.
func (em *emptied) captures() bool { return em.after[0] != em.before }

// deepest tries the ways the item has after its empty one, following two
// empty items or more: most first. It does nothing if there has been none.
func (em *emptied) deepest() bool {
	q, st := em.q, em.st
	if !em.seen || em.tried || q.sep != nil && em.count == 0 {
		return false
	}
	em.tried = true
	if em.count+1 >= q.max {
		return false
	}
	defer em.level()()
	most := q.max - 1
	if least, ok := em.failed.at(em.pos); ok {
		most = min(most, least-1) // the rest failed when those before did
	}
	if most > em.count {
		em.fill()
	}
	for n := most; n > em.count; n-- {
		c := em.after[min(n-em.count, len(em.after))-1]
		past := false
		if q.one(st, em.pos, c, em.e, func(p int, cc *capList) bool {
			if p == em.pos && !st.apart(q, c, cc) {
				past = true
				return false
			}
			if !past {
				return false
			}
			return q.counting(st, p, cc, em.e, n+1, em.k, em.failed)
		}) {
			return true
		}
	}
	return false
}

// failures are the places a repeat has failed to go on from, each with the
// fewest items it had when it did. With more, it can only do less, and with
// nothing reading its captures, how it got there doesn't matter. So each is
// tried once, however many ways lead to it, as they do in
// [ [ \w* \W? ] ** 1..12 ] ** 0..12. It's nil where they aren't kept: where
// something reads the captures, for Exhaustive, and for one item at most.
//
// With fewer items than its minimum it can't end, which more could, so then a failure
// counts only for as many items again. And where a :my is in the repeat, what follows may
// use the variable, so a place counts as the same only with the same values.
type failures struct {
	min    int
	places map[int]int     // the fewest items, of the minimum or more, without a :my
	short  map[[2]int]bool // the places and counts below the minimum, without one
	valued map[string]int  // both, with one: by the place and the values, and the count below it
}

func newFailures(q *Quant) *failures {
	if q.vars {
		return &failures{min: q.min, valued: map[string]int{}}
	}
	return &failures{min: q.min, places: map[int]int{}}
}

// at is the fewest items that failed at pos, where there's no :my.
func (f *failures) at(pos int) (least int, ok bool) {
	if f != nil {
		least, ok = f.places[pos]
	}
	return least, ok
}

func (f *failures) has(v *vars, pos, count int) bool {
	switch {
	case f == nil || count == 0: // it starts only once
		return false
	case f.valued != nil:
		least, ok := f.valued[f.key(v, pos, count)]
		return ok && count >= least
	case count < f.min:
		return f.short[[2]int{pos, count}]
	}
	least, ok := f.places[pos]
	return ok && count >= least
}

func (f *failures) key(v *vars, pos, count int) string {
	if count < f.min {
		return fmt.Sprint(count, " of ", v.key(pos))
	}
	return v.key(pos)
}

// add notes that q has failed from pos, after count items. Before the first
// item there's no separator to match, so that says nothing of others.
func (f *failures) add(q *Quant, v *vars, pos, count int) {
	if q.max < 0 {
		count = min(count, max(q.min, 1)) // with no limit, more than that are the same
	}
	switch {
	case f == nil || count == 0 || f.has(v, pos, count):
	case f.valued != nil:
		f.valued[f.key(v, pos, count)] = count
	case count < q.min:
		if f.short == nil {
			f.short = map[[2]int]bool{}
		}
		f.short[[2]int{pos, count}] = true
	default:
		f.places[pos] = count
	}
}

// apart reports whether something could tell a match after an empty item of
// q's, with the captures after, from one without it, with those before:
// Exhaustive, which wants every way of matching, or, if the item captured
// anything, whatever reads what q captures.
func (st *state) apart(q *Quant, before, after *capList) bool {
	return !countEmpties || st.ways != nil || before != after && st.reads(q)
}

// countEmpties has a limited repeat count its empty items rather than try
// each. See emptied. Tests turn it off to check that it changes nothing.
var countEmpties = true

// reads reports whether anything in the state's grammar can depend on what q
// captures.
func (st *state) reads(q *Quant) bool {
	return !st.unreadQuants().quants[q]
}

func (st *state) unreadQuants() *unreadEntry {
	if st.unread == nil {
		st.unread = st.g.unreadQuants()
	}
	return st.unread
}

// unreadEntry is the repeats whose captures nothing in a grammar reads as it
// matches, at a generation, and those that can go back into a pattern list.
type unreadEntry struct {
	gen    uint64
	quants map[*Quant]bool
	lists  map[*Quant]bool // with a pattern list in them, or in a regex they call
}

// unreadQuants works out g's unreadEntry, and keeps it until any grammar
// changes.
//
// A backreference, an argument, or a variable's or a string's value reads the
// text of a capture of its own rule, by name, so it reads a repeat only if
// that's in the same rule and captures that name. A code assertion is given
// its rule's match so far, and so whatever the rules it calls captured too.
// What's captured in a lookaround is dropped when it's done, so only what's in
// it can read that.
func (g *Grammar) unreadQuants() *unreadEntry {
	gen := generation.Load()
	if u := g.unread.Load(); u != nil && u.gen == gen {
		return u
	}
	bodies := map[string][]Node{} // every rule of a name, whichever is called
	bases := map[string]string{}  // the proto of each variant
	calls := map[string][]string{}
	var seen []string // the rules an assertion can see into
	for _, gg := range g.mro {
		for name, r := range gg.rules {
			r = g.asHere(r)
			bodies[name] = append(bodies[name], r.body)
			if r.base != "" {
				bases[name] = r.base
				calls[r.base] = append(calls[r.base], name)
			}
			for i, part := range lookParts(r.body) {
				var called []string
				walkOutsideLooks(part, func(n Node) {
					if n, ok := n.(*call); ok {
						called = append(called, n.name)
					}
				})
				switch {
				case i == 0:
					calls[name] = append(calls[name], called...)
					if anyCode(part) {
						seen = append(seen, name)
					}
				case anyCode(part):
					seen = append(seen, called...)
				}
			}
		}
	}
	asserted := map[string]bool{}
	for len(seen) > 0 {
		name := seen[len(seen)-1]
		seen = seen[:len(seen)-1]
		if !asserted[name] {
			asserted[name] = true
			seen = append(seen, calls[name]...)
		}
	}
	u := &unreadEntry{gen, map[*Quant]bool{}, withLists(bodies, bases)}
	read := map[*Quant]bool{} // a role's can be in more than one rule
	for name, all := range bodies {
		for _, body := range all {
			for i, part := range lookParts(body) {
				keys, code := keysRead(part), i == 0 && asserted[name] || i > 0 && anyCode(part)
				walkOutsideLooks(part, func(n Node) {
					if q, ok := n.(*Quant); ok {
						if code || captures(q, keys) {
							read[q] = true
						}
						u.quants[q] = true
					}
				})
			}
		}
	}
	for q := range read {
		delete(u.quants, q)
	}
	g.unread.Store(u)
	return u
}

// withLists is the repeats in bodies, the rules of each name, that have a pattern list
// in them, or call a rule that has, through others or not.
func withLists(bodies map[string][]Node, bases map[string]string) map[*Quant]bool {
	has := map[string]bool{} // the rules that have one
	reaches := func(n Node) (found bool) {
		walk(n, func(n Node) {
			switch n := n.(type) {
			case patterns:
				found = true
			case *call:
				found = found || has[n.name]
			}
		})
		return found
	}
	for more := true; more; {
		more = false
		for name, all := range bodies {
			if !has[name] && slices.ContainsFunc(all, reaches) {
				has[name], more = true, true
				if base := bases[name]; base != "" {
					has[base] = true
				}
			}
		}
	}
	lists := map[*Quant]bool{}
	if len(has) == 0 {
		return lists // the usual case
	}
	for _, all := range bodies {
		for _, body := range all {
			walk(body, func(n Node) {
				if q, ok := n.(*Quant); ok && reaches(q) {
					lists[q] = true
				}
			})
		}
	}
	return lists
}

// lookParts is a rule's body, and then the pattern of each lookaround in it,
// however deep. What one captures, only what's in it can read.
func lookParts(body Node) []Node {
	parts := []Node{body}
	walk(body, func(n Node) {
		if l, ok := n.(*look); ok {
			parts = append(parts, l.inner)
		}
	})
	return parts
}

// walkOutsideLooks is walk that doesn't go into the lookarounds in n.
func walkOutsideLooks(n Node, f func(Node)) {
	f(n)
	if _, ok := n.(*look); ok {
		return
	}
	for _, c := range children(n) {
		walkOutsideLooks(c, f)
	}
}

// anyCode reports whether a code assertion is in n, in a lookaround or not, as
// one in a lookaround can be given what's captured outside it.
func anyCode(n Node) (found bool) {
	walk(n, func(n Node) {
		_, ok := n.(*code)
		found = found || ok
	})
	return found
}

// keysRead is the names of the captures that a rule with this body reads the
// text of as it matches.
func keysRead(body Node) map[string]bool {
	var vals []val
	walk(body, func(n Node) {
		switch n := n.(type) {
		case backref:
			vals = append(vals, capVal(n))
		case *textOf:
			vals = append(vals, n.v)
		case *myVar:
			vals = append(vals, n.v)
		case *call:
			vals = append(vals, n.args...)
		}
	})
	keys := map[string]bool{}
	for _, v := range vals {
		for _, c := range capsIn(v, nil) {
			keys[c.key] = true
		}
	}
	return keys
}

// captures reports whether n can make a capture with one of these names.
// What's in a ( ... ) in n counts, though it's not among n's own.
func captures(n Node, keys map[string]bool) bool {
	found := false
	walk(n, func(n Node) {
		switch n := n.(type) {
		case *call:
			found = found || n.capture && keys[n.name] || slices.ContainsFunc(n.aliases, func(a string) bool { return keys[a] })
		case *named:
			found = found || keys[n.name]
		case *group:
			for key := range keys {
				found = found || n.name == key || key[0] >= '0' && key[0] <= '9'
			}
		case symText:
			found = found || keys["sym"]
		}
	})
	return found
}

// Calls and captures.

// call is a node that matches another rule, by its name.
type call struct {
	name    string
	id      int      // the name's number, for ruleOf; see ruleID
	capture bool     // false for <.name>
	aliases []string // <alias=name>, and another for $<name>=<alias=name>
	args    []val    // <name(…)>; see params.go
}

// ruleIDs number rule names as calls to them are made, from 1, so that a
// state can keep the rules it has looked up in a slice; see ruleOf.
var ruleIDs = struct {
	sync.Mutex
	m map[string]int
}{m: map[string]int{}}

// ruleID is name's number, given it the first time it's asked for.
func ruleID(name string) int {
	ruleIDs.Lock()
	defer ruleIDs.Unlock()
	id, ok := ruleIDs.m[name]
	if !ok {
		id = len(ruleIDs.m) + 1
		ruleIDs.m[name] = id
	}
	return id
}

// ruleOf is the rule n calls, as st's grammar sees it. With the fast paths
// on, it's kept on the state, by the name's number, until a grammar
// changes, rather than looked up through the grammar and its parents at
// every call; a state used again for another search keeps them.
func (st *state) ruleOf(n *call) *rule {
	if !fastPaths || n.id == 0 {
		return st.g.lookup(n.name)
	}
	if gen := generation.Load(); st.rulesGen != gen {
		clear(st.rules)
		st.rulesGen = gen
	}
	if n.id < len(st.rules) {
		if r := st.rules[n.id]; r != nil {
			return r
		}
	}
	r := st.g.lookup(n.name)
	if r != nil {
		if n.id >= len(st.rules) {
			st.rules = append(st.rules, make([]*rule, n.id+1-len(st.rules))...)
		}
		st.rules[n.id] = r
	}
	return r
}

// Call is <name>: it matches the rule name and captures it under that name.
func Call(name string) Node { return &call{name: name, id: ruleID(name), capture: true} }

// Silent is <.name>: it matches the rule name without capturing it.
func Silent(name string) Node { return &call{name: name, id: ruleID(name)} }

// Alias is <alias=name>. As in Raku, the match is captured under both names.
func Alias(alias, name string) Node {
	return &call{name: name, id: ruleID(name), capture: true, aliases: []string{alias}}
}

// AliasOnly is <alias=.name>, captured only as alias.
func AliasOnly(alias, name string) Node {
	return &call{name: name, id: ruleID(name), aliases: []string{alias}}
}

// match finds the rule that n names, and matches it.
func (n *call) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.tick()
	st.deeper()
	defer st.shallower()
	r := st.ruleOf(n)
	if r == nil {
		panic("grammar: no rule " + n.name + " in " + st.g.name)
	}
	if r.vars != nil {
		return n.matchWith(st, pos, c, e, k, r)
	}
	if st.trace != nil && traced(r) {
		return n.matchTraced(st, pos, c, e, k, r)
	}
	return n.run(st, pos, c, e, k, r)
}

// run matches a call to r, the rule it names.
func (n *call) run(st *state, pos int, c *capList, e env, k cont, r *rule) bool {
	if r.proto {
		return n.matchProto(st, pos, c, e, k, r)
	}
	ce := env{ratchet: ratchetIf(r.ratchet), sc: r.sc}
	t := st.tr
	if t == nil && r.ratchet && fastPaths {
		// Without finish, which a closure would allocate at every call.
		p, inner, ok := once(r.body, st, pos, start(r.code, pos), ce)
		return ok && k(p, n.captured(c, r, pos, p, inner))
	}
	finish := func(p int, inner *capList) bool {
		return k(p, n.captured(c, r, pos, p, inner))
	}
	if t == nil {
		if r.ratchet {
			p, inner, ok := once(r.body, st, pos, start(r.code, pos), ce)
			return ok && finish(p, inner)
		}
		return r.body.match(st, pos, start(r.code, pos), ce, finish)
	}
	// Tracking failures: keep the rule on the stack while its body
	// matches, and off it while the caller goes on.
	f := frame{r.name, pos}
	t.enter(f)
	if r.ratchet {
		p, inner, ok := once(r.body, st, pos, start(r.code, pos), ce)
		t.leave(f)
		if !ok && r.name == "ws" {
			st.failSpace(pos, r)
		}
		return ok && finish(p, inner)
	}
	matched := false
	ok := r.body.match(st, pos, start(r.code, pos), ce, func(p int, inner *capList) bool {
		matched = true
		t.leave(f)
		res := finish(p, inner)
		t.enter(f)
		return res
	})
	t.leave(f)
	if !matched && r.name == "ws" {
		st.failSpace(pos, r)
	}
	return ok
}

// captured is c with the match of r added, as the call captures it: under its
// name, its aliases, both or neither. The match is from pos to p, and inner are
// its captures.
func (n *call) captured(c *capList, r *rule, pos, p int, inner *capList) *capList {
	m := mnode{rule: r.name, from: pos, to: p, caps: inner, sc: r.sc, words: r.words}
	rest := n.aliases
	switch {
	case n.capture && len(rest) > 0:
		c, rest = captureTwice(n.name, rest[0], m, c), rest[1:]
	case n.capture:
		return captureAs(n.name, m, c)
	case len(rest) > 0:
		c, rest = captureAs(rest[0], m, c), rest[1:]
	}
	for _, alias := range rest {
		c = &capList{alias, c.m, c}
	}
	return c
}

// captureAs is c with m captured under key. The capture and its match are
// made in one allocation, as they're kept and dropped together.
func captureAs(key string, m mnode, c *capList) *capList {
	x := &struct {
		c capList
		m mnode
	}{capList{key: key, next: c}, m}
	x.c.m = &x.m
	return &x.c
}

// captureTwice is c with m captured under key, then under alias, sharing
// the one match, as <alias=name> does; see builder.
func captureTwice(key, alias string, m mnode, c *capList) *capList {
	x := &struct {
		c, a capList
		m    mnode
	}{m: m}
	x.c = capList{key, &x.m, c}
	x.a = capList{alias, &x.m, &x.c}
	return &x.a
}

// rematch goes on from v, the variant a proto chose, after what follows its
// first match has failed: if v and the caller backtrack, it tries v's other
// matches.
func (n *call) rematch(st *state, pos int, c *capList, e env, k cont, v *rule) bool {
	if v.ratchet || e.ratchet == ratchetOn {
		return false
	}
	f := frame{v.name, pos}
	enter := func() {
		if st.tr != nil {
			st.tr.enter(f)
		}
		if st.trace != nil {
			st.trace.enter(f)
			st.trace.depth++
		}
	}
	leave := func() {
		if st.tr != nil {
			st.tr.leave(f)
		}
		if st.trace != nil {
			st.trace.leave()
			st.trace.depth--
		}
	}
	callers := st.vars
	if v.vars != nil {
		st.vars = newVars(v, callers)
	}
	first := true
	enter()
	ok := v.body.match(st, pos, start(v.code, pos), env{sc: v.sc}, func(p int, inner *capList) bool {
		if first && !st.behind { // where the first way may be another; see once
			first = false
			return false
		}
		own := st.vars
		st.vars = callers
		leave()
		if k(p, n.captured(c, v, pos, p, inner)) {
			enter()
			return true
		}
		enter()
		st.vars = own
		return false
	})
	leave()
	if !ok {
		st.vars = callers
	}
	return ok
}

// matchProto matches a call to a proto: the variants the grammar can see are
// tried in order, as an alternation's branches are, and the first that
// matches wins. As in Raku, the call commits to it: if what follows fails, no
// other variant is tried, though one that's a regex can match another way,
// where the caller backtracks. Its match is the variant's, under the name
// the call captures with, so its action is the variant's.
func (n *call) matchProto(st *state, pos int, c *capList, e env, k cont, r *rule) bool {
	t := st.tr
	f := frame{r.name, pos}
	if t != nil {
		t.enter(f)
	}
	callers := st.vars
	try := func(v *rule) (int, *capList, bool) {
		// The variant's frame is inside the proto's, so a failure report,
		// which names the outermost rule, still names the proto; a limit
		// error names the variant.
		vf := frame{v.name, pos}
		if t != nil {
			t.enter(vf)
		}
		tr := st.trace
		if tr != nil {
			tr.line(v.name)
			tr.enter(vf)
			tr.depth++
		}
		if v.vars != nil {
			st.vars = newVars(v, callers)
		}
		p, inner, ok := once(v.body, st, pos, start(v.code, pos), env{ratchet: ratchetIf(v.ratchet), sc: v.sc})
		st.vars = callers
		if tr != nil {
			tr.leave()
			tr.depth--
			if ok {
				tr.matched(st.in[pos:p])
			} else {
				tr.line("* FAIL")
			}
		}
		if t != nil {
			t.leave(vf)
		}
		return p, inner, ok
	}
	rk := st.ranks(r.body.(*alt), false)
	order := rk.order(st, pos)
	if t == nil {
		for _, i := range order {
			if !rk.mayStart(st, i, pos) {
				continue
			}
			if p, inner, ok := try(r.variants[i]); ok {
				return k(p, n.captured(c, r.variants[i], pos, p, inner)) || n.rematch(st, pos, c, e, k, r.variants[i])
			}
		}
		return false
	}
	// For a failure report, every variant is tried, as in alt.matchAll.
	type result struct {
		end   int
		inner *capList
		ok    bool
	}
	results := make([]result, len(r.variants))
	for i, v := range r.variants {
		p, inner, ok := try(v)
		results[i] = result{p, inner, ok}
	}
	t.leave(f)
	for _, i := range order {
		if res := results[i]; res.ok {
			return k(res.end, n.captured(c, r.variants[i], pos, res.end, res.inner)) || n.rematch(st, pos, c, e, k, r.variants[i])
		}
	}
	if r.name == "ws" {
		st.failSpace(pos, r)
	}
	return false
}

// symText is <sym> in a variant's body, until the variant is added, when it
// becomes the variant's sym; see distinct.
type symText struct{}

func (symText) match(st *state, pos int, c *capList, e env, k cont) bool {
	panic("grammar: <sym> is only for a rule named name:sym<…>")
}

// Sym is <sym>: in a rule named name:sym<…>, it matches the text between
// the angle brackets, and captures it as sym, as Raku's does. So
// token period:sym<hour> { 'per ' <sym> } matches "per hour". As in Raku,
// it matches the text exactly, even under :i.
func Sym() Node { return Named("sym", symText{}) }

// group is ( ... ), or $<name>=( ... ): a capture with a scope of its own.
type group struct {
	inner Node
	sc    *scope
	name  string // "" for a positional capture
	code  bool   // a code assertion is in it; see start
}

// Capture is ( n ): a positional capture, numbered from 0 in its scope.
func Capture(n Node) Node {
	n, _ = distinct(n, map[*group]bool{}, "")
	return &group{inner: n, sc: newScope(n), code: hasCode(n)}
}

func (n *group) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	defer st.shallower()
	key := n.name
	if key == "" {
		key = e.sc.posKey[n]
	}
	ie := env{ratchet: e.ratchet, ci: e.ci, sc: n.sc}
	return n.inner.match(st, pos, start(n.code, pos), ie, func(p int, inner *capList) bool {
		return k(p, captureAs(key, mnode{from: pos, to: p, caps: inner, sc: n.sc}, c))
	})
}

// named is $<name>=atom, for an atom that isn't a ( ... ) group: it
// captures the text, and captures inside the atom stay in the outer scope.
type named struct {
	name  string
	inner Node
	words *WordList // the list it has its made value from; see wordsIn
}

// Named is $<name>=n. Named(name, Capture(n)) captures with a scope of its
// own, as $<name>=( ... ) does, and Named(name, Call(rule)) is
// Alias(name, rule), as $<name>=<rule> is <name=rule>. A call that has an alias
// is given another, as in $<name>=<alias=rule>. For $<name>=[ ( ... ) ],
// which captures $0 as well, put something beside the capture:
// Named(name, Seq(Capture(n), Seq())). Named(name,
// Words(list)), $<name>=@list, has the canonical value of what it matched
// as its made value, as a rule that's only a list does; so does
// $<name>=[ @list <!before ':'> ], with lookarounds or anchors beside it.
func Named(name string, n Node) Node {
	switch n := n.(type) {
	case *group:
		if n.name == "" {
			return &group{inner: n.inner, sc: n.sc, name: name, code: n.code}
		}
	case *call:
		return &call{name: n.name, id: n.id, capture: n.capture, aliases: append(slices.Clone(n.aliases), name), args: n.args}
	}
	l, n := wordsIn(n)
	return &named{name, n, l}
}

func (n *named) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	defer st.shallower()
	return n.inner.match(st, pos, c, e, func(p int, cc *capList) bool {
		m := mnode{from: pos, to: p, sc: emptyScope, words: n.words}
		if cc != nil && cc.key == listSpan {
			// The inner list's, which is the capture's; see wordsIn.
			m.caps, cc = &capList{listSpan, cc.m, nil}, cc.next
		}
		return k(p, captureAs(n.name, m, cc))
	})
}

// Lookaround.

type look struct {
	inner  Node
	neg    bool
	behind bool
	code   bool // a code assertion is in it, outside any rule or group; see start
	rule   bool // it's written <?rule>, not <?before <rule>>
}

// newLook is a lookaround, with whether it needs a mark; see mark.
func newLook(inner Node, neg, behind bool) *look {
	return &look{inner: inner, neg: neg, behind: behind, code: hasCode(inner)}
}

// hasCode reports whether a code assertion is in n, outside any rule, ( ...
// ) group or lookaround, each of which starts a match so far of its own,
// and so whether a scope with n as its body needs start's mark.
func hasCode(n Node) bool {
	switch n.(type) {
	case *code:
		return true
	case *group, *look:
		return false
	}
	return slices.ContainsFunc(children(n), hasCode)
}

// start is the capture list a rule's or a group's body starts with, at
// pos: empty, or, if a code assertion is in it, a mark of where it
// started, for the assertion's match so far; see sofar. Building a match
// passes over the mark.
func start(code bool, pos int) *capList {
	if !code {
		return nil
	}
	return mark(pos, nil)
}

// mark is c with a mark on top of where a match so far starts, at pos. A
// lookaround with a code assertion inside marks c, the captures so far, so
// that its match so far is its own captures, from where it is, as in Raku;
// what it captures is dropped, mark and all, when it's done.
func mark(pos int, c *capList) *capList {
	return &capList{startMark, &mnode{from: pos, to: pos}, c}
}

// startMark is the key of start's mark, which no capture can have.
const startMark = "\x00start"

// Before is <?before n>, NotBefore <!before n>, After <?after n> and
// NotAfter <!after n>. They match no text, and keep no captures.
func Before(n Node) Node    { return newLook(n, false, false) }
func NotBefore(n Node) Node { return newLook(n, true, false) }
func After(n Node) Node     { return newLook(n, false, true) }
func NotAfter(n Node) Node  { return newLook(n, true, true) }

func (n *look) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	defer st.shallower()
	var ok bool
	if st.tr != nil {
		st.tr.quiet++ // what's inside a lookaround failing is no news
	}
	if n.behind {
		ok = n.endsAt(st, pos, c, e)
	} else {
		cc := c
		if n.code {
			cc = mark(pos, c)
		}
		was := st.lookFrom(len(st.in), st.behind)
		if e.ratchet == ratchetPaused {
			e.ratchet = ratchetOn // what's in it matches as it would outside a lookbehind
		}
		_, _, ok = once(n.inner, st, pos, cc, e)
		st.lookDone(was)
	}
	if st.tr != nil {
		st.tr.quiet--
	}
	if ok == n.neg {
		st.fail(pos, n, e)
		return false
	}
	return k(pos, c)
}

// endsAt reports whether a lookbehind's pattern matches from some start to
// pos. It tries the starts the pattern could end here from, latest first; see
// lookbehind.go. Mostly there are none, so that's found out before anything's
// got ready.
func (n *look) endsAt(st *state, pos int, c *capList, e env) bool {
	if !boundLookbehind {
		return n.endsFrom(st, pos, c, e, n.inner, nil, 0, pos)
	}
	info := st.lookbehind(n, e.ci)
	lo, hi := 0, pos-info.lo
	if info.hi >= 0 {
		lo = max(0, pos-info.hi)
	}
	var starts []int
	if !info.empty && !info.s.any && len(info.s.res) == 0 {
		// Only where the pattern can start. A regex start says where a
		// search can go next, not which characters start a match, so with
		// one, every start is tried.
		starts = st.lookbehindStarts(info)
		starts = starts[:sort.SearchInts(starts, hi+1)]
		if len(starts) == 0 || starts[len(starts)-1] < lo {
			return false
		}
	}
	if lo <= hi && info.regex != nil {
		// regexp2 can be asked once, not at each start.
		st.tick()
		return info.regex.endsAt(st, pos, info.regexCI)
	}
	return lo <= hi && info.last.endsAt(st, pos) && n.endsFrom(st, pos, c, e, info.inner, starts, lo, hi)
}

// endsFrom is endsAt for the starts from hi back to lo: those listed, or, if
// starts is nil, all of them. inner is n's pattern, as lookInfo has it.
func (n *look) endsFrom(st *state, pos int, c *capList, e env, inner Node, starts []int, lo, hi int) bool {
	was := st.lookFrom(pos, true)
	// It's matched as in a regex, so that it finds any way to end here:
	// forwards, a+ ab in a token would never match "aaab". What it calls is
	// as it's declared, and a lookahead in it as it would be out here.
	if e.ratchet == ratchetOn {
		e.ratchet = ratchetPaused
	}
	endsHere := func(p int, _ *capList) bool { return p == pos }
	try := func(from int) bool {
		st.tick()
		cc := c
		if n.code {
			cc = mark(from, c)
		}
		return inner.match(st, from, cc, e, endsHere)
	}
	ok := false
	if starts != nil {
		for i := len(starts) - 1; i >= 0 && starts[i] >= lo && !ok; i-- {
			ok = try(starts[i])
		}
	} else {
		for from := hi; from >= lo && !ok; from-- {
			ok = try(from)
		}
	}
	st.lookDone(was)
	return ok
}

// looking is what a lookaround changes on the state for its pattern, to put
// back after.
type looking struct {
	end    int
	behind bool
	listed listed
}

// lookFrom has what takes text stop at end, for a lookaround's pattern, and
// returns what to give lookDone. A list's match found for one end may be longer
// or shorter than for another, so it isn't kept across them. A lookaround
// finishes with its pattern before anything after it is matched, so nothing
// outside sees its end.
func (st *state) lookFrom(end int, behind bool) looking {
	was := looking{st.end, st.behind, st.listed}
	st.behind = behind
	if end != was.end {
		st.end, st.listed = end, listed{}
	}
	return was
}

// lookDone undoes lookFrom.
func (st *state) lookDone(was looking) {
	st.behind = was.behind
	if st.end != was.end {
		st.end, st.listed = was.end, was.listed
	}
}

// Adverbs.

type mode struct {
	inner   Node
	ci      *bool
	ratchet *bool
	guard   bool // puts the variables back if what's in it fails; see guarded
}

// IgnoreCase is :i over n.
func IgnoreCase(n Node) Node { t := true; return &mode{inner: n, ci: &t} }

// Ratchet is :r over n, or :!r when on is false. Under :!r, what's in n can give
// something back to what follows it, in a token too.
func Ratchet(n Node, on bool) Node { return &mode{inner: n, ratchet: &on} }

func (n *mode) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	defer st.shallower()
	if n.ci != nil {
		e.ci = *n.ci
	}
	if n.ratchet != nil {
		e.ratchet = ratchetIf(*n.ratchet)
	}
	if n.guard {
		return n.matchGuarded(st, pos, c, e, k)
	}
	return step(n.inner, st, pos, c, e, k)
}

// matchGuarded is match for a mode that puts the variables back.
func (n *mode) matchGuarded(st *state, pos int, c *capList, e env, k cont) bool {
	before := st.vars
	if n.inner.match(st, pos, c, e, k) { // as it would match unwrapped, not as an atom
		return true
	}
	st.vars = before
	return false
}

// commit is a possessive quantifier, such as \d+: — no backtracking into it.
type commit struct{ inner Node }

func (n commit) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	defer st.shallower()
	p, cc, ok := once(n.inner, st, pos, c, e)
	return ok && k(p, cc)
}

// children returns the nodes directly inside n.
func children(n Node) []Node {
	switch n := n.(type) {
	case seq:
		return n
	case conj:
		return n
	case patterns:
		return n.l.nodes
	case *goal:
		return n.seq()
	case *alt:
		return n.branches
	case first:
		return n
	case *Quant:
		if n.sep != nil {
			return []Node{n.item, n.sep}
		}
		return []Node{n.item}
	case *group:
		return []Node{n.inner}
	case *named:
		return []Node{n.inner}
	case *look:
		return []Node{n.inner}
	case *mode:
		return []Node{n.inner}
	case commit:
		return []Node{n.inner}
	case *paramsOf:
		return []Node{n.inner}
	}
	return nil // leaves, including words
}

// distinct returns n with every capture group in it appearing once: a group
// used again is copied, with what's inside it. A scope numbers its groups by
// node, so one Capture node used twice, as a Go variable can be, would
// otherwise be numbered once and capture once. Nodes are never changed: a
// node with a copied group inside is copied too.
//
// Given a variant's sym, it also replaces each <sym> with that text.
func distinct(n Node, seen map[*group]bool, sym string) (Node, bool) {
	if _, ok := n.(symText); ok && sym != "" {
		// Exactly, as in Raku: :i doesn't reach <sym>.
		exact := false
		return &mode{inner: Lit(sym), ci: &exact}, true
	}
	kids := children(n)
	changed := false
	copied := make([]Node, len(kids))
	for i, kid := range kids {
		var c bool
		copied[i], c = distinct(kid, seen, sym)
		changed = changed || c
	}
	if g, ok := n.(*group); ok {
		if !changed && !seen[g] {
			seen[g] = true
			return g, false
		}
		ng := &group{inner: copied[0], sc: newScope(copied[0]), name: g.name, code: g.code}
		seen[ng] = true
		return ng, true
	}
	if !changed {
		return n, false
	}
	return rebuilt(n, copied), true
}

// rebuilt is n, which isn't a group, with kids in place of its children.
func rebuilt(n Node, copied []Node) Node {
	switch n := n.(type) {
	case seq:
		return seq(copied)
	case conj:
		return conj(copied)
	case *goal:
		return &goal{copied[0], copied[1], copied[2]}
	case *alt:
		return newAlt(copied)
	case first:
		return first(copied)
	case *Quant:
		q := *n
		q.item = copied[0]
		if n.sep != nil {
			q.sep = copied[1]
		}
		return &q
	case *named:
		return &named{n.name, copied[0], n.words}
	case *look:
		l := *n
		l.inner = copied[0]
		return &l
	case *mode:
		m := *n
		m.inner = copied[0]
		return &m
	case commit:
		return commit{copied[0]}
	case *paramsOf:
		return &paramsOf{copied[0], n.params}
	}
	return n
}

// methodName is the Go method an action for rule is: amount is Amount, and
// pay-range and pay_range are PayRange.
func methodName(rule string) string {
	if base, sym, ok := splitSym(rule); ok {
		// A variant's: period:sym<hour> is PeriodSymHour. A sym that isn't
		// a word, such as +, has no method; use a map.
		if !isWordName(sym) {
			return ""
		}
		return methodName(base) + "Sym" + methodName(sym)
	}
	var b strings.Builder
	for part := range strings.FieldsFuncSeq(rule, func(r rune) bool { return r == '-' || r == '_' }) {
		rs := []rune(part)
		rs[0] = unicode.ToUpper(rs[0])
		b.WriteString(string(rs))
	}
	return b.String()
}

// isWordName reports whether s is a name, as in a rule's: a letter or _,
// then letters, digits, _ and -.
func isWordName(s string) bool {
	for i, r := range s {
		if !(unicode.IsLetter(r) || r == '_' || i > 0 && (unicode.IsDigit(r) || r == '-')) {
			return false
		}
	}
	return s != ""
}
