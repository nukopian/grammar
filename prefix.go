package grammar

import (
	"encoding/binary"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"unicode"
)

// An alternation, |, and a proto try their branches in the order of their
// declarative prefixes, as Raku does: how far into the text each branch
// could match before the first thing in it that Raku can't decide without
// running it, such as <ws>, a lookahead or a backreference. The longest is
// tried first, and the first branch that matches is the match.
//
// Raku finds the prefixes with a finite automaton, in NQP's QRegex::NFA.
// The one here is built the same way, step for step, by prefixer below, as
// where a prefix ends in Raku is whatever that code makes of it: a ** 1
// ends one, and a ** 2 doesn't. The functions are named for NQP's, and an
// edge to state 0 is, as there, the end of the rule or branch.
//
// Three things here aren't in Raku's. A word list is an edge of its own,
// matched as the list matches, where in Raku an array ends the prefix. So
// is a regex terminal. And a rule's states are only added when the text
// reaches a call to it: Rakudo adds them all at the start, which doubles
// them at each level of rules that call another twice.

// prefixTables turns on keeping what's worked out about a text's characters
// for the next, as a table of the automaton's states; see ranker. Tests
// turn it off, so that ranker.follow works out every order afresh, to check
// that the tables change no results.
var prefixTables = true

type edgeKind uint8

const (
	eEpsilon edgeKind = iota // moves on without a character
	eFate                    // the prefix ends
	eLast                    // it could end here, but Raku doesn't see it; see last
	eRune                    // one character, r
	eClass                   // one character of class
	eCall                    // a call to the rule called name
	eWords                   // a word list's longest phrase
	eRegex                   // a regex terminal's match
)

type edge struct {
	kind edgeKind
	ci   bool
	lit  bool // the end of a literal that nothing but literals come before
	to   int32
	r    rune
	node Node   // eClass, eWords and eRegex: what matches
	name string // eCall
	rule *rule  // eCall: the rule, for a variant

	starts *starts // eWords: what its phrases can start with
}

// has reports whether e, an eRune or an eClass, matches r.
func (e *edge) has(r rune) bool {
	if e.kind == eRune {
		return runeEq(r, e.r, e.ci)
	}
	return e.node.(class).has(r, e.ci)
}

// maxPrefixStates is the most states one rule or branch may need for its
// prefix, which ends where it would need more: \d ** 1..1000 needs one for
// each count, and nested, their product.
const maxPrefixStates = 1 << 14

// prefixer builds the states of one rule's or branch's prefix, as an
// NQP QRegex::NFA does. State 0 is where the rule ends and 1 where it starts.
type prefixer struct {
	g      *Grammar
	states [][]edge
	known  int  // the first state to end the prefix, which others then go to
	litEnd bool // something other than literals came before
}

// prefixOf is n's states, under ci, as g sees it.
func prefixOf(g *Grammar, n Node, ci bool) [][]edge {
	p := &prefixer{g: g, states: make([][]edge, 2)}
	p.node(n, ci, 1, 0)
	return p.states
}

func (p *prefixer) addState() int {
	p.states = append(p.states, nil)
	return len(p.states) - 1
}

// add adds an edge from a state to another, a new one if to is negative,
// and returns the state it goes to. A negative from is the last state, as
// it is in NQP, whose lists count back from the end: it's what a group that
// ended the prefix gives to a repeat of it, as in [ a <ws> ] ** 1..2. State
// 0's edges are never followed.
func (p *prefixer) add(from, to int, e edge) int {
	if to < 0 {
		to = p.addState()
	}
	if from < 0 {
		from = len(p.states) - 1
	}
	e.to = int32(to)
	p.states[from] = append(p.states[from], e)
	return to
}

func (p *prefixer) epsilon(from, to int) int { return p.add(from, to, edge{}) }

// fate ends the prefix at from. It returns 0, and what follows isn't added,
// unless the prefix has ended before: then it returns the state where it
// first did, and what follows goes on from there. That looks like an
// accident in NQP, but [ [ x {} | a ] {} bc | ab ] shows it: Raku tries the
// first branch first for "abc", as if the second {} weren't there.
func (p *prefixer) fate(from int) int {
	if p.known != 0 {
		return p.epsilon(from, p.known)
	}
	if from > 0 && len(p.states[from]) == 0 {
		p.known = from
	}
	return p.add(from, 0, edge{kind: eFate})
}

// last marks from as a place where Raku loses sight of what could match, and
// never tries the branch if the rest of its prefix doesn't: for "ya", it
// doesn't try the first of [ [ x || y ] a | b ], nor for "abac" the first of
// [ a* % b c | d ]. So that a branch that could match is always tried, one
// that gets as far as here is, after any that Raku would try.
func (p *prefixer) last(from int) { p.add(from, 0, edge{kind: eLast}) }

// node adds n between two states, making the second if to is negative. It
// returns the state n ends at, or 0 if the prefix ends in it.
func (p *prefixer) node(n Node, ci bool, from, to int) int {
	if len(p.states) > maxPrefixStates {
		return p.fate(from)
	}
	switch n := n.(type) {
	case *goal:
		return p.concat(seq{n.open, aBlock}, ci, from, to) // the text before the ~, and no more
	case lit:
		return p.literal(n.rs, ci, from, to)
	case seq:
		return p.concat(n, ci, from, to)
	case *mode:
		if n.ci != nil {
			ci = *n.ci
		}
		return p.node(n.inner, ci, from, to)
	case commit:
		return p.node(n.inner, ci, from, to)
	case words:
		// Any phrase of it is a literal.
		s := &starts{runes: map[rune]bool{}}
		(&startFinder{g: p.g}).add(n, ci, s)
		s.table()
		return p.add(from, to, edge{kind: eWords, node: n, ci: ci, starts: s, lit: !p.litEnd})
	case class:
		if n.raku != nil && n.raku.lit {
			return p.literal([]rune(n.desc)[1:], ci, from, to)
		}
	case *alt:
		return p.alt(len(n.branches), from, to, func(i, to int) int { return p.node(n.branches[i], ci, from, to) })
	}
	p.litEnd = true
	switch n := n.(type) {
	case class:
		return p.class(n, ci, from, to)
	case re:
		return p.add(from, to, edge{kind: eRegex, node: n, ci: ci})
	case anchor:
		if n == aBlock || n == aNotWithinWord {
			break
		}
		return p.epsilon(from, to)
	case *code, *myVar:
		return p.epsilon(from, to)
	case *group:
		return p.node(n.inner, ci, from, to)
	case *named:
		return p.node(n.inner, ci, from, to)
	case first:
		// ||: its first branch, or nothing.
		if len(n) == 0 {
			break
		}
		if state := p.node(n[0], ci, from, to); to < 0 && state > 0 {
			to = state
		}
		if len(n) > 1 {
			p.last(from)
		}
		return p.epsilon(from, to)
	case *look:
		if s, ok := n.inner.(seq); ok && len(s) == 0 && !n.behind {
			return p.epsilon(from, to) // <?> or <!>
		}
		if n.neg || n.behind {
			break
		}
		end := p.addState()
		if c, ok := n.inner.(*call); ok && n.rule {
			p.add(from, end, edge{kind: eCall, name: c.name})
		} else {
			p.node(n.inner, ci, from, end)
		}
		return p.fate(end)
	case *call:
		return p.call(n, from, to)
	case *Quant:
		return p.quant(n, ci, from, to)
	}
	return p.fate(from)
}

// literal adds a character at a time.
func (p *prefixer) literal(rs []rune, ci bool, from, to int) int {
	if len(rs) == 0 {
		return p.epsilon(from, to)
	}
	last := len(rs) - 1
	for _, r := range rs[:last] {
		from = p.add(from, -1, edge{kind: eRune, r: r, ci: ci})
	}
	return p.add(from, to, edge{kind: eRune, r: rs[last], ci: ci, lit: !p.litEnd})
}

// concat adds one thing after another, up to where the prefix ends. As in
// Raku, literals in a row are one, but for one alone in its brackets.
func (p *prefixer) concat(n seq, ci bool, from, to int) int {
	var parts []Node
	for _, kid := range n {
		rs, ok := literalText(kid)
		if !ok {
			parts = append(parts, kid)
			continue
		}
		if len(parts) > 0 {
			if before, ok := parts[len(parts)-1].(lit); ok && !before.alone {
				parts[len(parts)-1] = lit{rs: slices.Concat(before.rs, rs)}
				continue
			}
		}
		parts = append(parts, lit{rs: rs})
	}
	last := len(parts) - 1
	for i := 0; i < last && from > 0; i++ {
		from = p.node(parts[i], ci, from, -1)
	}
	if from > 0 && last >= 0 {
		return p.node(parts[last], ci, from, to)
	}
	return to
}

// literalText is the text n is in Raku, if it's a literal that joins those
// beside it: \- is one.
func literalText(n Node) ([]rune, bool) {
	switch n := n.(type) {
	case lit:
		return n.rs, !n.alone
	case class:
		if n.raku != nil && n.raku.lit {
			return []rune(n.desc)[1:], !n.raku.alone
		}
	}
	return nil, false
}

// alt adds n branches between the same two states, each with branch.
func (p *prefixer) alt(n, from, to int, branch func(i, to int) int) int {
	front, back := p.litEnd, false
	for i := range n {
		p.litEnd = front
		if state := branch(i, to); to < 0 && state > 0 {
			to = state
		}
		back = back || p.litEnd
	}
	p.litEnd = back
	return to
}

// class adds a character class. One written in more than one part is, in
// Raku, an alternation of them, of which a property such as :Lu ends the
// prefix, as does anything taken away. A named class but for <alpha> is a
// call, to a method with no prefix, which ends it too.
func (p *prefixer) class(n class, ci bool, from, to int) int {
	if n.raku == nil || n.raku.parts == nil {
		return p.add(from, to, edge{kind: eClass, node: n, ci: ci})
	}
	return p.classParts(n.raku.parts, n.raku.crlf, ci, from, to)
}

func (p *prefixer) classParts(parts []classPart, crlf, ci bool, from, to int) int {
	if len(parts) == 1 {
		return p.classPart(parts[0], crlf, ci, from, to)
	}
	return p.alt(len(parts), from, to, func(i, to int) int {
		p.litEnd = true
		return p.classPart(parts[i], crlf, ci, from, to)
	})
}

func (p *prefixer) classPart(part classPart, crlf, ci bool, from, to int) int {
	if part.call != "" {
		return p.add(from, to, edge{kind: eCall, name: part.call})
	}
	if !part.fate {
		return p.add(from, to, edge{kind: eClass, node: class{in: part.in, raku: &rakuClass{inCI: part.inCI, crlf: crlf}}, ci: ci})
	}
	if part.then != nil && from <= 0 {
		return to // a sequence in Raku, so as in concat
	}
	from = p.fate(from)
	switch {
	case part.then == nil:
		return from
	case from > 0:
		return p.classParts(part.then, crlf, ci, from, to)
	}
	return to
}

// call adds a call to a rule. As in Raku, <ws> ends the prefix, and
// <alpha> and <ident> are Raku's own, whatever the grammar's are.
func (p *prefixer) call(n *call, from, to int) int {
	plain := n.alias == ""
	switch {
	case plain && n.name == "ws":
		return p.fate(from)
	case plain && (n.name == "alpha" || n.name == "ident"):
		if r := p.g.lookup(n.name); r == nil || traced(r) {
			p.last(from)
		}
		alpha := edge{kind: eClass, node: class{in: isAlpha}}
		if n.name == "alpha" {
			return p.add(from, to, alpha)
		}
		begin := p.addState()
		p.epsilon(from, begin)
		mid := p.addState()
		p.add(begin, mid, alpha)
		p.add(mid, mid, edge{kind: eClass, node: Word})
		return p.epsilon(mid, to)
	}
	return p.add(from, to, edge{kind: eCall, name: n.name})
}

// quant adds a repeat. Without a limit it's a loop; with one, a copy for
// each count.
func (p *prefixer) quant(q *Quant, ci bool, from, to int) int {
	if q.trailing {
		// a+ %% b is a+ % b, then perhaps a b.
		plain := *q
		plain.trailing = false
		if from = p.quant(&plain, ci, from, -1); from <= 0 {
			return to
		}
		return p.quant(&Quant{item: q.sep, max: 1}, ci, from, to)
	}
	item := func(from, to int) int { return p.node(q.item, ci, from, to) }
	sep := func(from, to int) int { return p.node(q.sep, ci, from, to) }
	switch {
	case q.max > 1 || q.min > 1:
		count, state := 0, -1
		for count < q.max || count < q.min {
			if len(p.states) > maxPrefixStates {
				return p.fate(from)
			}
			if count >= q.min {
				state = p.epsilon(from, to)
			}
			if q.sep != nil && count > 0 {
				from = sep(from, -1)
			}
			from = item(from, state)
			count++
		}
		state = p.epsilon(from, to)
		if q.max < 0 {
			start := p.addState()
			p.epsilon(from, start)
			from = start
			looper := p.addState()
			p.epsilon(looper, to)
			p.epsilon(looper, from)
			if q.sep != nil && count > 0 {
				from = sep(from, -1)
			}
			item(from, looper)
		}
		if to < 0 && state > 0 {
			return state
		}
		return to
	case q.max < 0:
		state := 0
		switch {
		case q.min > 0:
			start := p.addState()
			p.epsilon(from, start)
			looper := p.addState()
			state = item(start, looper)
			if q.sep != nil {
				sep(looper, start)
			} else {
				p.epsilon(looper, start)
			}
			if to >= 0 {
				p.epsilon(looper, to)
			}
		case q.sep != nil:
			start := p.addState()
			p.epsilon(from, start)
			looper := p.addState()
			item(start, looper)
			sep(looper, start)
			if to >= 0 {
				p.epsilon(looper, to)
			}
			if state = p.epsilon(from, to); to < 0 {
				p.last(from) // there's no way on from the items
			}
		default:
			item(from, from)
			state = p.epsilon(from, to)
		}
		if to < 0 && state > 0 {
			return state
		}
		return to
	case q.min == 0 && q.max == 1:
		if state := item(from, to); to < 0 && state > 0 {
			to = state
		}
		return p.epsilon(from, to)
	}
	return p.fate(from)
}

// ranker puts an alternation's branches in order for a place in the text,
// as one grammar sees them, with or without :i, at one generation; next is
// the others kept at that generation, as an alternation can be shared
// between grammars. Kept on the state, by a number given each alternation,
// they'd make every new state as big as the number of them.
//
// It follows every branch's states at once, a character at a time. What
// that comes to, a set of states and the branches whose prefixes have ended
// so far, best first, is a point, and the point a character leads to from
// another is always the same: so each is worked out the first time a text
// goes there, and kept in the first's table.
type ranker struct {
	g    *Grammar
	ci   bool
	gen  uint64
	next *ranker

	start *point
	first []int32 // the state each branch starts at

	// mu guards the rest, which grows as texts reach new points.
	mu     sync.Mutex
	states []rankState
	rules  map[*rule][][]edge // the states of the rules called
	points map[string]*point
	marks  []int // for each state, the last closure to reach it
	mark   int
}

// rankState is a state of one branch, fate.
type rankState struct {
	edges []edge
	fate  int32
	seen  *callChain // the rules it's in
}

// callChain is the rules a state is in, innermost first. As in Raku, a call
// to one of them ends the prefix.
type callChain struct {
	name string
	next *callChain
}

func (c *callChain) has(name string) bool {
	for ; c != nil; c = c.next {
		if c.name == name {
			return true
		}
	}
	return false
}

// point is where following the branches has got to.
type point struct {
	order []int32 // the branches whose prefixes have ended, best first
	live  []int32 // the states with a character to match next, in order

	// lits ranks each branch by where the last literal its prefix started
	// with ended, for ties: 0 for none, and more for further.
	lits []int32

	done  bool // no more text can change order
	regex bool // a regex is next, which can match at the end of the text

	// bare is, for one where a list or a regex is next, the same without
	// them, and is set too in that one itself.
	bare *point

	crlf  bool // a class that takes \r\n whole is next
	ascii [128]atomic.Pointer[point]
	other atomic.Pointer[map[rune]*point]
}

// maxPoints is how many points a ranker keeps, of about a kilobyte each.
// Those past it are worked out each time.
const maxPoints = 1 << 11

// ranks is n's ranker under ci, as st's grammar sees it.
func (st *state) ranks(n *alt, ci bool) *ranker {
	gen := generation.Load()
	old := n.ranks.Load()
	for r := old; r != nil; r = r.next {
		if r.g == st.g && r.ci == ci && r.gen == gen {
			return r
		}
	}
	rk := newRanker(st.g, n, ci, gen)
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

func newRanker(g *Grammar, n *alt, ci bool, gen uint64) *ranker {
	rk := &ranker{g: g, ci: ci, gen: gen, rules: map[*rule][][]edge{}, points: map[string]*point{}}
	rk.first = make([]int32, len(n.branches))
	for i, b := range n.branches {
		rk.first[i] = rk.embed(prefixOf(g, b, ci), int32(i), -1, nil)
	}
	rk.start = rk.keep(&point{lits: make([]int32, len(rk.first))}, rk.first)
	return rk
}

// embed adds a rule's or branch's states to rk's, for branch fate, and
// returns the one it starts at. Where the rule ends, the states go to
// state end; a branch, for which end is negative, ends its prefix.
func (rk *ranker) embed(states [][]edge, fate, end int32, seen *callChain) int32 {
	base := int32(len(rk.states)) - 1 // state 0 isn't copied
	for _, edges := range states[1:] {
		edges = slices.Clone(edges)
		for i := range edges {
			e := &edges[i]
			switch {
			case e.to != 0:
				e.to += base
			case end >= 0:
				e.to = end
			case e.kind == eEpsilon:
				e.kind = eFate
			case e.kind == eFate || e.kind == eLast:
			default:
				e.to = -1 // made below, as few need it
			}
		}
		rk.states = append(rk.states, rankState{edges, fate, seen})
	}
	last := int32(-1)
	for i := base + 1; i < int32(len(rk.states)); i++ {
		for j := range rk.states[i].edges {
			if e := &rk.states[i].edges[j]; e.to < 0 {
				if last < 0 {
					last = int32(len(rk.states))
					rk.states = append(rk.states, rankState{[]edge{{kind: eFate}}, fate, seen})
				}
				e.to = last
			}
		}
	}
	return base + 1
}

// enter makes e, a call from state s, go to the states of the rule it
// calls, or end the prefix if it has none.
func (rk *ranker) enter(s int32, e *edge) {
	from := rk.states[s]
	r := e.rule
	if r == nil {
		r = rk.g.lookup(e.name)
	}
	if r == nil || !traced(r) || from.seen.has(e.name) {
		*e = edge{kind: eFate}
		return
	}
	states, ok := rk.rules[r]
	if !ok {
		if r.proto {
			states = make([][]edge, 2)
			for _, v := range r.variants {
				states[1] = append(states[1], edge{kind: eCall, name: v.name, rule: v})
			}
		} else {
			states = prefixOf(rk.g, r.body, false)
		}
		rk.rules[r] = states
	}
	to := rk.embed(states, from.fate, e.to, &callChain{e.name, from.seen})
	*e = edge{to: to}
}

// closure follows from, a set of states, through the edges that take no
// text. It returns the states reached that have an edge that does, in
// order, the branches whose prefixes end here, and those that eLast says
// to try after them. jump is asked where an
// edge for a list or a regex goes, and those that match no text are
// followed too; it's nil if that's not known yet.
func (rk *ranker) closure(from []int32, jump func(*edge) int, at int) (live, ended, last []int32) {
	rk.mark++
	stack := slices.Clone(from)
	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for len(rk.marks) < len(rk.states) {
			rk.marks = append(rk.marks, 0)
		}
		if rk.marks[s] == rk.mark {
			continue
		}
		rk.marks[s] = rk.mark
		takes := false
		edges := rk.states[s].edges // shared with rk.states, which enter grows
		for i := range edges {
			e := &edges[i]
			if e.kind == eCall {
				rk.enter(s, e)
			}
			switch e.kind {
			case eEpsilon:
				stack = append(stack, e.to)
			case eFate:
				if f := rk.states[s].fate; !slices.Contains(ended, f) {
					ended = append(ended, f)
				}
			case eLast:
				last = append(last, rk.states[s].fate)
			case eWords, eRegex:
				takes = true
				if jump != nil && jump(e) == at {
					stack = append(stack, e.to)
				}
			default:
				takes = true
			}
		}
		if takes {
			live = append(live, s)
		}
	}
	slices.Sort(live)
	slices.Sort(last)
	return live, ended, last
}

// rank puts the branches that have just ended in front of those that ended
// before, the one with the longest literal first, then the first written.
// Those in last go after them all, unless they're there already.
func rank(order, ended, last, lits []int32) []int32 {
	if len(ended) == 0 && len(last) == 0 {
		return order
	}
	slices.SortFunc(ended, func(a, b int32) int {
		if lits[a] != lits[b] {
			return int(lits[b] - lits[a])
		}
		return int(a - b)
	})
	out := make([]int32, 0, len(order)+len(ended))
	out = append(out, ended...)
	for _, f := range order {
		if !slices.Contains(ended, f) {
			out = append(out, f)
		}
	}
	for _, f := range last {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

// settled reports whether no more text can change order: nothing's left to
// match, or only for the branch that's first already. A branch that's the
// only one left needn't be followed either, as it's the only one to try.
func (rk *ranker) settled(order, live []int32) ([]int32, bool) {
	if len(live) == 0 {
		return order, true
	}
	f := rk.states[live[0]].fate
	for _, s := range live[1:] {
		if rk.states[s].fate != f {
			return order, false
		}
	}
	if len(order) == 0 {
		return []int32{f}, true
	}
	return order, order[0] == f
}

// keep is the point where following states from, with before's order and
// lits, comes to. It's the one kept, if there is one the same.
func (rk *ranker) keep(before *point, from []int32) *point {
	live, ended, last := rk.closure(from, nil, 0)
	p := &point{lits: before.lits, live: live}
	p.order, p.done = rk.settled(rank(before.order, ended, last, p.lits), live)
	if p.done {
		p.live, p.lits = nil, nil
	} else {
		p.lits = rk.ranked(p.lits, live)
	}
	var key []byte
	for _, part := range [][]int32{p.order, p.live, p.lits} {
		key = binary.AppendUvarint(key, uint64(len(part)))
		for _, v := range part {
			key = binary.AppendUvarint(key, uint64(v))
		}
	}
	if kept := rk.points[string(key)]; kept != nil {
		return kept
	}
	jumps := false
	for _, s := range p.live {
		for i := range rk.states[s].edges {
			switch e := &rk.states[s].edges[i]; e.kind {
			case eWords, eRegex:
				jumps = true
				p.regex = p.regex || e.kind == eRegex
			case eClass:
				p.crlf = p.crlf || e.node.(class).takesCRLF()
			}
		}
	}
	if jumps {
		p.bare = &point{order: p.order, live: p.live, lits: p.lits, crlf: p.crlf}
		p.bare.bare = p.bare
	}
	if len(rk.points) < maxPoints {
		rk.points[string(key)] = p
	}
	return p
}

// ranked is lits with its values 1, 2 and so on, in the order they were,
// and 0 for a branch with no states left, whose value can't matter: so that
// places that differ only in how far the text has gone are the same.
func (rk *ranker) ranked(lits, live []int32) []int32 {
	out := make([]int32, len(lits))
	for _, s := range live {
		f := rk.states[s].fate
		out[f] = lits[f]
	}
	values := slices.Compact(slices.Sorted(slices.Values(out)))
	if values[0] != 0 {
		values = slices.Insert(values, 0, 0)
	}
	for i, v := range out {
		n, _ := slices.BinarySearch(values, v)
		out[i] = int32(n)
	}
	return out
}

// leap is where a character leads to when a list or a regex could match
// from it, and it matters whether one does.
var leap = new(point)

// step is the point r leads to from p, or leap.
func (rk *ranker) step(p *point, r rune) *point {
	rk.mu.Lock()
	defer rk.mu.Unlock()
	var to []int32
	before := &point{order: p.order, lits: p.lits}
	jumper, jumpers := int32(-1), 0 // the branch that a list or regex is in, and how many
	for _, s := range p.live {
		st := rk.states[s]
		for i := range st.edges {
			e := &st.edges[i]
			switch e.kind {
			case eRune, eClass:
				if !e.has(r) {
					continue
				}
			case eWords, eRegex:
				if p.bare != p && (e.kind == eRegex || e.starts.has(r)) && jumper != st.fate {
					jumper = st.fate
					jumpers++
				}
				continue
			default:
				continue
			}
			to = append(to, e.to)
			if e.lit {
				if &before.lits[0] == &p.lits[0] {
					before.lits = slices.Clone(p.lits)
				}
				before.lits[st.fate] = math.MaxInt32 // further than any before
			}
		}
	}
	next := rk.keep(before, to)
	if jumpers > 0 {
		// Where it's in the branch to try first, or the only one, whatever
		// it matches, it needn't be matched here.
		switch {
		case jumpers > 1 || !next.done || len(next.order) > 0 && next.order[0] != jumper:
			next = leap
		case len(next.order) == 0:
			next = &point{order: []int32{jumper}, done: true}
		}
	}
	if r >= 0 && r < 128 {
		p.ascii[r].Store(next)
		return next
	}
	kept := map[rune]*point{r: next}
	if old := p.other.Load(); old != nil {
		if len(*old) >= maxPoints {
			return next
		}
		for r, p := range *old {
			kept[r] = p
		}
	}
	p.other.Store(&kept)
	return next
}

// order is the branches to try at pos, best first. Those it leaves out
// can't match there.
func (rk *ranker) order(st *state, pos int) []int32 {
	if !prefixTables {
		return rk.follow(st, pos)
	}
	p, i := rk.start, pos
	for !p.done {
		if i >= len(st.in) {
			if p.regex {
				return rk.follow(st, pos)
			}
			break
		}
		r := st.in[i]
		var next *point
		switch {
		case r == '\r' && p.crlf:
			return rk.follow(st, pos)
		case r >= 0 && r < 128:
			next = p.ascii[r].Load()
		default:
			if others := p.other.Load(); others != nil {
				next = (*others)[r]
			}
		}
		if next == nil {
			next = rk.step(p, r)
		}
		if next == leap {
			if rk.jumps(st, p, i) {
				return rk.follow(st, pos)
			}
			p = p.bare
			continue
		}
		p = next
		i++
	}
	st.looked(i - pos)
	return p.order
}

// jumps reports whether a list or a regex that's next at p matches at i.
func (rk *ranker) jumps(st *state, p *point, i int) bool {
	rk.mu.Lock()
	edges := make([][]edge, len(p.live))
	for j, s := range p.live {
		edges[j] = rk.states[s].edges
	}
	rk.mu.Unlock()
	for _, es := range edges {
		for j := range es {
			if e := &es[j]; (e.kind == eWords || e.kind == eRegex) && e.end(st, i) >= 0 {
				return true
			}
		}
	}
	return false
}

// follow is order, worked out for this text alone, where an edge can take
// more than one character.
func (rk *ranker) follow(st *state, pos int) []int32 {
	rk.mu.Lock()
	defer rk.mu.Unlock()
	type arrival struct {
		at    int
		state int32
		lit   bool
	}
	in := st.in
	var order []int32
	lits := make([]int32, len(rk.first))
	var coming []arrival
	from := slices.Clone(rk.first)
	for at := pos; ; {
		ends := map[*edge]int{}
		jump := func(e *edge) int {
			end, ok := ends[e]
			if !ok {
				end = e.end(st, at)
				ends[e] = end
			}
			return end
		}
		live, ended, last := rk.closure(from, jump, at)
		order = rank(order, ended, last, lits)
		if len(coming) == 0 {
			if settled, done := rk.settled(order, live); done {
				return settled
			}
		}
		for _, s := range live {
			edges := rk.states[s].edges
			for i := range edges {
				e := &edges[i]
				to := -1
				switch e.kind {
				case eRune, eClass:
					if at < len(in) && e.has(in[at]) {
						to = at + 1
						if e.kind == eClass {
							to = e.node.(class).raku.after(st, in[at], at)
						}
					}
				case eWords, eRegex:
					if to = jump(e); to == at {
						continue // the closure has followed it
					}
				}
				if to >= 0 {
					coming = append(coming, arrival{to, e.to, e.lit})
				}
			}
		}
		if len(coming) == 0 {
			return order
		}
		next := coming[0].at
		for _, a := range coming {
			next = min(next, a.at)
		}
		st.looked(next - at)
		at = next
		from = from[:0]
		rest := coming[:0]
		for _, a := range coming {
			if a.at != at {
				rest = append(rest, a)
				continue
			}
			from = append(from, a.state)
			if a.lit {
				lits[rk.states[a.state].fate] = int32(at - pos)
			}
		}
		coming = rest
	}
}

// end is where e, a list's or a regex's edge, ends its match at pos, or -1.
func (e *edge) end(st *state, pos int) int {
	switch n := e.node.(type) {
	case words:
		return n.end(st, pos, e.ci)
	case re:
		return n.end(st, pos, e.ci)
	}
	return -1
}

// looked counts characters read to put branches in order as steps, so that
// StepLimit holds for a grammar that reads far ahead at every one.
func (st *state) looked(n int) {
	st.steps += max(n-1, 0)
	if st.limit > 0 && st.steps > st.limit {
		st.tick()
	}
}

// has reports whether the class takes r, under ci as asked.
func (n class) has(r rune, ci bool) bool {
	if ci && n.raku != nil && n.raku.inCI != nil {
		return n.raku.inCI(r)
	}
	if n.in(r) {
		return true
	}
	if ci {
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if n.in(f) {
				return true
			}
		}
	}
	return false
}
