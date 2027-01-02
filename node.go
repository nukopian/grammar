package grammar

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"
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

// helper gives what the matcher needs to know of an alternation or a lookbehind, which is
// worked out once for each until a grammar changes. The answers are types of the matcher's own,
// which it reads as it goes. So the matcher doesn't name what works them out, and can be
// read without it. Asking at each place in a text instead made a lookbehind 24 percent
// slower (roadmap 2027-0007).
type helper interface {
	ranking(g *Grammar, n *alt, ci bool, gen uint64) *ranking
	lookbehind(g *Grammar, n *look, ci bool) *lookInfo
}

// ranking is what gives an alternation's branches their order, as one grammar sees them,
// with or without :i, at one generation; next is the others kept at that generation, as an
// alternation can be shared between grammars.
type ranking struct {
	g    *Grammar
	ci   bool
	gen  uint64
	next *ranking

	starts []*charSet // what each branch can start with, or nil: see mayStart

	// by is asked for the order at each place. It's Raku's, so it decides which
	// branch matches, and isn't only a shortcut.
	by interface {
		// order is the branches to try at pos, best first. Those it leaves out
		// can't match there.
		order(st *state, pos int) []int32
	}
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

	// calls are the rules being matched, outermost first: a rule isn't one while
	// its caller goes on, though it's still on Go's stack. It's nil unless failures
	// are tracked, the parse is traced or sayWhere is asking, as keeping them for
	// every match costs Parse a few per cent (measured 2026-10-26).
	calls *[]frame

	// steps counts the matcher's steps, against limit (0: no limit). Find,
	// FindAll and Split share one state, and so one count, across every
	// position they try.
	steps, limit int
	listed       listed // see point.jump

	// depth is how deeply the matcher has recursed, against maxDepth (0:
	// no limit); see deeper.
	depth, maxDepth int

	// stopped is what the match gave up with, or nil.
	stopped gaveUp

	help helper

	// afterStarts are, for each lookbehind, the positions in the text its
	// pattern can start at, listed once.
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
		st.tooDeep()
	}
}

// tooDeep gives up at the limit on depth, and tooLong at the one on steps. They're never
// inlined, so that deeper and tick, which the matcher calls all the time, are small
// enough to be.
//
//go:noinline
func (st *state) tooDeep() { st.giveUp(&DepthLimitError{Grammar: st.g.name, Limit: st.maxDepth}) }

//go:noinline
func (st *state) tooLong() { st.giveUp(&StepLimitError{Grammar: st.g.name, Limit: st.limit}) }

// giveUp panics with e, which says where if that's known: the rule whose
// body was matching, and where that rule's match started. Without calls it's
// left for sayWhere.
func (st *state) giveUp(e gaveUp) {
	if st.calls != nil && len(*st.calls) > 0 {
		f := (*st.calls)[len(*st.calls)-1]
		e.where().set(f.rule, st.in, f.pos)
	}
	st.stopped = e
	panic(e)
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
		st.tooLong()
	}
}

// tracker records failures for a failure report. far is the furthest
// position at which anything failed, and exp what was expected there. A failure
// where one of the state's calls started is reported as that rule: see
// startedAt. quiet is above 0 where failures
// aren't worth reporting: inside lookarounds, and inside <ws>, whose own
// failure failSpace reports. opt are where the
// optional repeats being tried began, innermost last: one more \s in \s* not
// matching is no news.
type tracker struct {
	far   int
	exp   []string
	quiet int
	opt   []int
}

type frame struct {
	rule string
	pos  int
}

// track starts tracking failures, from far.
func (st *state) track(far int) { st.tr, st.calls = &tracker{far: far}, new([]frame) }

// enter adds f to the calls.
func (st *state) enter(f frame) {
	*st.calls = append(*st.calls, f)
	if st.tr != nil && f.rule == "ws" {
		st.tr.quiet++
	}
}

// leave takes f, the innermost, off them.
func (st *state) leave(f frame) {
	*st.calls = (*st.calls)[:len(*st.calls)-1]
	if st.tr != nil && f.rule == "ws" {
		st.tr.quiet--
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
	desc := st.startedAt(pos)
	if desc == "" {
		desc = describe(n, e.ci)
	}
	st.failAs(pos, desc)
}

// startedAt is the outermost rule that started at pos, other than the one
// parsing started with, as <name>, or empty if none did.
func (st *state) startedAt(pos int) string {
	if calls := *st.calls; len(calls) > 1 {
		for _, f := range calls[1:] {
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
	if st.tr == nil || pos < st.tr.far {
		return
	}
	desc := st.startedAt(pos)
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
		s := rakuLit(n.rs)
		if ci {
			s += " (ignoring case)"
		}
		return s
	case class:
		return n.desc
	case words:
		return "@" + n.l.name
	case re:
		return "/" + regexText(n.pattern) + "/"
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

	// lit is the character it is, if it's a literal in Raku, as \- is, and parts are what
	// Raku makes of one that isn't one test of one character, or nil; see
	// prefixer.class.
	lit   []rune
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
func not(f func(rune) bool) func(rune) bool { return func(r rune) bool { return !f(r) } }

// The character classes of Raku's backslash sequences.
var (
	AnyChar Node = class{in: func(rune) bool { return true }, desc: "any character"} // .
	Digit   Node = class{in: isDigit, desc: `\d`}                                    // \d
	Word    Node = class{in: isWord, desc: `\w`}                                     // \w
	Space   Node = class{in: isSpace, desc: `\s`}                                    // \s
)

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
	ranks    atomic.Pointer[ranking] // see state.ranks
	vars     bool                    // a :my is in it; see guarded
}

func newAlt(branches []Node) *alt { return &alt{branches: branches} }

// prefixTables has an alternation keep the order it works out for some text,
// to use again, as a table of an automaton's states. See prefix.go. Tests
// turn it off, so that its ranker.follow works out every order afresh, to check
// that the tables change no results.
var prefixTables = true

// ranks is n's ranking under ci, as st's grammar sees it.
func (st *state) ranks(n *alt, ci bool) *ranking {
	gen := generation.Load()
	old := n.ranks.Load()
	for r := old; r != nil; r = r.next {
		if r.g == st.g && r.ci == ci && r.gen == gen {
			return r
		}
	}
	rk := st.help.ranking(st.g, n, ci, gen)
	for {
		rk.next = nil
		if old != nil && old.gen == gen {
			rk.next = old
		}
		if n.ranks.CompareAndSwap(old, rk) {
			return rk
		}
		old = n.ranks.Load()
	}
}

// mayStart reports whether branch i could match at pos, as far as the next
// character says: one whose prefix is empty, as <@patterns>'s is, is in
// every order. Trace shows it tried, as Raku would.
func (rk *ranking) mayStart(st *state, i int32, pos int) bool {
	s := rk.starts[i]
	return s == nil || !prefixTables || st.trace != nil || pos < st.end && s.bit(st.in[pos]) != 0
}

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
	for _, i := range rk.by.order(st, pos) {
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
	order := st.ranks(n, e.ci).by.order(st, pos)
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
	order := rk.by.order(st, pos)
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

// group is ( ... ), or $<name>=( ... ): a capture with a scope of its own.
type group struct {
	inner Node
	sc    *scope
	name  string // "" for a positional capture
	code  bool   // a code assertion is in it; see start

	looksOut bool // a value in it reads a capture from outside it; see capVal.eval
}

// Capture is ( n ): a positional capture, numbered from 0 in its scope.
func Capture(n Node) Node {
	n, _ = distinct(n, map[*group]bool{}, "")
	sc := newScope(n)
	return &group{inner: n, sc: sc, code: hasCode(n), looksOut: looksOut(n, sc)}
}

func (n *group) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	defer st.shallower()
	key := n.name
	if key == "" {
		key = e.sc.posKey[n]
	}
	ie := env{ratchet: e.ratchet, ci: e.ci, sc: n.sc}
	begin := start(n.code, pos)
	if n.looksOut {
		begin = mark(pos, nil)
		begin.m.caps, begin.m.sc = c, e.sc
	}
	return n.inner.match(st, pos, begin, ie, func(p int, inner *capList) bool {
		return k(p, captureAs(key, mnode{from: pos, to: p, caps: inner, sc: n.sc}, c))
	})
}

// named is $<name>=atom, for an atom that isn't a ( ... ) group: it
// captures the text, and captures inside the atom stay in the outer scope.
type named struct {
	name   string
	inner  Node
	words  *WordList // the list it has its made value from; see wordsIn
	marked bool      // words has other things beside it, and says where it matched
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
			return &group{inner: n.inner, sc: n.sc, name: name, code: n.code, looksOut: n.looksOut}
		}
	case *call:
		return &call{name: n.name, id: n.id, capture: n.capture, aliases: append(slices.Clone(n.aliases), name), args: n.args}
	}
	l, n, marked := wordsIn(n)
	return &named{name, n, l, marked}
}

func (n *named) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.deeper()
	defer st.shallower()
	return n.inner.match(st, pos, c, e, func(p int, cc *capList) bool {
		m := mnode{from: pos, to: p, sc: emptyScope, words: n.words}
		if cc != nil && cc.key == listSpan {
			// The inner list's, which is the capture's; see wordsIn.
			m.caps, cc = &capList{listSpan, cc.m, nil}, cc.next
		} else if n.marked {
			m.words = nil // the list was left out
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

// boundLookbehind has a lookbehind try only the places its pattern could
// start. Tests turn it off to check that it changes no results.
var boundLookbehind = true

// lookKey is a lookbehind as one grammar sees it, with :i or not.
type lookKey struct {
	n  *look
	ci bool
}

// lookInfo is what narrows a lookbehind's starts: the least and most text
// its pattern can match (hi < 0: no limit), the characters it can start
// with, and what it ends with. See lookbehind.go, which works it out.
type lookInfo struct {
	gen    uint64
	lo, hi int
	s      *charSet // nil if they don't narrow it
	last   lastAtom

	// regex is the whole pattern, where it can be one, and regexCI whether
	// it's under :i; see asRegex.
	regex   *reSpan
	regexCI bool

	inner Node // the pattern, as markLast has it
}

// lastLook is the last lookbehind a search tried. A search asks for the same
// one at position after position, so mostly this saves looking it up.
type lastLook struct {
	g    *Grammar
	key  lookKey
	info *lookInfo
}

// lookbehind returns n's lookInfo, as its helper has it.
func (st *state) lookbehind(n *look, ci bool) *lookInfo {
	key := lookKey{n, ci}
	if l := &st.after; l.g != st.g || l.key != key || l.info.gen != generation.Load() {
		*l = lastLook{st.g, key, st.help.lookbehind(st.g, n, ci)}
	}
	return st.after.info
}

// lastAtom is the literal, class or regex that whatever a pattern matches ends with,
// under :i or not, or no node where it's not always the same one.
type lastAtom struct {
	n  Node
	ci bool
}

// endsAt reports whether the text just before pos could be the end of the
// pattern's match.
func (l lastAtom) endsAt(st *state, pos int) bool {
	var ok bool
	switch n := l.n.(type) {
	case lit:
		if pos < len(n.rs) {
			return false
		}
		_, ok = n.at(st, pos-len(n.rs), env{ci: l.ci})
	case class:
		if pos < 1 {
			return false
		}
		_, ok = n.at(st, pos-1, env{ci: l.ci})
	case re:
		return n.span.endsAt(st, pos, l.ci)
	default:
		return true
	}
	return ok
}

// lookbehindStarts returns the positions in st's text where info's
// pattern can start, in order, listing them the first time they're asked
// for, so each lookbehind looks at only those, not every position before
// it.
func (st *state) lookbehindStarts(info *lookInfo) []int {
	if starts, ok := st.afterStarts[info]; ok {
		return starts
	}
	var starts []int
	for i, r := range st.in {
		if info.s.bit(r) != 0 {
			starts = append(starts, i)
		}
	}
	if st.afterStarts == nil {
		st.afterStarts = map[*lookInfo][]int{}
	}
	st.afterStarts[info] = starts
	return starts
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
	if info.s != nil {
		// Only where the pattern can start.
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
		ng := &group{inner: copied[0], sc: newScope(copied[0]), name: g.name, code: g.code, looksOut: g.looksOut}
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
		return &named{n.name, copied[0], n.words, n.marked}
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

// literalText is the text n is in Raku, if it's a literal: \- is one.
func literalText(n Node) ([]rune, bool) {
	switch n := n.(type) {
	case lit:
		return n.rs, true
	case class:
		if n.raku != nil && n.raku.lit != nil {
			return n.raku.lit, true
		}
	}
	return nil, false
}

// listed is where the longest phrase of a list at pos ends, kept from putting
// branches in order for the match that follows, so it's only looked for once.
type listed struct {
	list     *WordList
	pos, end int
	ci       bool
}
