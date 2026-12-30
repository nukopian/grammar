package grammar

import (
	"encoding/binary"
	"maps"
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

// prefixTables has an alternation keep the order it works out for some text,
// to use again, as a table of the automaton's states. See ranker. Tests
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
	sees bool // in a lookahead, which sees past a lookbehind's place; see follow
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
	sees   bool // in a lookahead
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
	e.to, e.sees = int32(to), p.sees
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
		end, was := p.addState(), p.sees
		p.sees = true
		if c, ok := n.inner.(*call); ok && n.rule {
			p.add(from, end, edge{kind: eCall, name: c.name})
		} else {
			p.node(n.inner, ci, from, end)
		}
		p.sees = was
		return p.fate(end)
	case *call:
		return p.call(n, from, to)
	case backref, *textOf:
		// $0, $<x> or $v is, in Raku, a call to a method with no prefix, which
		// ends it.
		return p.add(from, to, edge{kind: eCall, name: variableMethod})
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
// Raku, literals in a row are one; the parser keeps apart those that aren't.
func (p *prefixer) concat(n seq, ci bool, from, to int) int {
	var parts []Node
	for _, kid := range n {
		rs, ok := literalText(kid)
		if !ok {
			parts = append(parts, kid)
			continue
		}
		if len(parts) > 0 {
			if before, ok := parts[len(parts)-1].(lit); ok {
				parts[len(parts)-1] = lit{slices.Concat(before.rs, rs)}
				continue
			}
		}
		parts = append(parts, lit{rs})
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

// literalText is the text n is in Raku, if it's a literal: \- is one.
func literalText(n Node) ([]rune, bool) {
	switch n := n.(type) {
	case lit:
		return n.rs, true
	case class:
		if n.raku != nil && n.raku.lit {
			return []rune(n.desc)[1:], true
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
	plain := n.alias == "" || n.boxed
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

// variableMethod is Raku's own, which no grammar has a rule for.
const variableMethod = "!INTERPOLATE"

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
			before := from
			if count >= q.min {
				state = p.epsilon(from, to)
			}
			if q.sep != nil && count > 0 {
				from = sep(from, -1)
			}
			if from = item(from, state); from != state && before > 0 && state > 0 {
				// The prefix ends in the item, and with it what comes after
				// the repeat, though the item can be left out. Rakudo can stop
				// with an error there.
				p.last(before)
			}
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

	start  *point
	first  []int32   // the state each branch starts at
	starts []*starts // what each branch can start with, or nil: see mayStart
	alone  []int32   // each branch: alone[f:f+1] is the order with only f to try

	ways bool // a branch, or a rule it calls, has a regex or a word list in it; see order

	// mu guards the rest, which grows as texts reach new points.
	mu sync.Mutex
	automaton
	points map[string]*point

	// walks are automatons for follow, each used by one goroutine at a time.
	// Sharing the one above would have goroutines wait for each other while
	// a list or a regex is matched.
	walks sync.Pool
}

// automaton is the states of an alternation's branches, and of the rules
// they call, which are added as a text reaches the calls.
type automaton struct {
	states []rankState
	rules  map[*rule][][]edge // the states of the rules called
	looks  atomic.Bool        // one of them has a lookahead in it
	marks  []int              // for each state, the last closure to reach it
	mark   int

	// What follow needs, kept for the next time.
	stack, from, saw []int32
	coming           []arrival
	ends             []jumpEnd
}

// arrival is a state that follow reaches at a place in the text, perhaps by
// the last of a literal.
type arrival struct {
	at    int
	state int32
	lit   bool
	saw   bool // by way of a lookahead
}

// jumpEnd is where follow found that a list's or a regex's edge ends.
type jumpEnd struct {
	edge *edge
	saw  bool
	end  int
}

// walk is an automaton for one goroutine to follow, a copy of rk's unless
// there's one to use again.
func (rk *ranker) walk() *automaton {
	if a, ok := rk.walks.Get().(*automaton); ok {
		return a
	}
	rk.mu.Lock()
	defer rk.mu.Unlock()
	a := &automaton{states: slices.Clone(rk.states), rules: maps.Clone(rk.rules)}
	for i := range a.states {
		a.states[i].edges = slices.Clone(a.states[i].edges) // enter changes them
	}
	return a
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
	dead  bool // no branch has anything more to match
	regex bool // a regex is next, which can match at the end of the text

	// bare is, for one where a list or a regex is next, the same without
	// them, and is set too in that one itself.
	bare *point

	jumps []jump // the lists and regexes that are next

	crlf  bool // a class that takes \r\n whole is next
	ascii [128]atomic.Pointer[point]
	other atomic.Pointer[runePoints]
}

// runePoints is the points that characters beyond ASCII lead to: a hash
// table, with an entry in the first free slot from its character's own. One
// goroutine at a time adds to it, while others read it.
type runePoints struct {
	slots []atomic.Pointer[runePoint] // a power of two of them, at least half free
	n     int
}

type runePoint struct {
	r  rune
	to *point
}

// slot is where r is in t, or would go.
func (t *runePoints) slot(r rune) *atomic.Pointer[runePoint] {
	mask := len(t.slots) - 1
	for i := int(uint32(r)*0x9E3779B1>>7) & mask; ; i = (i + 1) & mask {
		if e := t.slots[i].Load(); e == nil || e.r == r {
			return &t.slots[i]
		}
	}
}

// get is the point r leads to, or nil if it's not in t, which can be nil.
func (t *runePoints) get(r rune) *point {
	if t != nil {
		if e := t.slot(r).Load(); e != nil {
			return e.to
		}
	}
	return nil
}

// with is t with r leading to p: t itself, or a table twice the size if it's
// half full.
func (t *runePoints) with(r rune, p *point) *runePoints {
	if t == nil {
		t = &runePoints{slots: make([]atomic.Pointer[runePoint], 8)}
	} else if 2*(t.n+1) > len(t.slots) {
		bigger := &runePoints{slots: make([]atomic.Pointer[runePoint], 2*len(t.slots)), n: t.n}
		for i := range t.slots {
			if e := t.slots[i].Load(); e != nil {
				bigger.slot(e.r).Store(e)
			}
		}
		t = bigger
	}
	if s := t.slot(r); s.Load() == nil {
		t.n++
		s.Store(&runePoint{r, p})
	}
	return t
}

// jump is a list or a regex, in the branch fate. Its edge never changes, as
// a call's does, so it's read without ranker.mu.
type jump struct {
	fate int32
	edge *edge
	ends bool // the branch's prefix ends after it
}

// listed is where the longest phrase of a list at pos ends, kept from putting
// branches in order for the match that follows, so it's only looked for once.
type listed struct {
	list     *WordList
	pos, end int
	ci       bool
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
	rk := &ranker{g: g, ci: ci, gen: gen, automaton: automaton{rules: map[*rule][][]edge{}}, points: map[string]*point{}}
	rk.first = make([]int32, len(n.branches))
	rk.alone = make([]int32, len(n.branches))
	rk.starts = make([]*starts, len(n.branches))
	finder := &startFinder{g: g, rules: map[string]*ruleStarts{}}
	for i, b := range n.branches {
		rk.alone[i] = int32(i)
		rk.ways = rk.ways || g.hasWays(b, map[string]bool{})
		s := &starts{runes: map[rune]bool{}}
		if !finder.add(b, ci, s) && !s.any && len(s.res) == 0 {
			s.table()
			rk.starts[i] = s
		}
		rk.first[i] = rk.embed(prefixOf(g, b, ci), int32(i), -1, nil)
	}
	rk.start = rk.keep(&point{lits: make([]int32, len(rk.first))}, rk.first)
	return rk
}

// embed adds a rule's or branch's states to a's, for branch fate, and
// returns the one it starts at. Where the rule ends, the states go to
// state end; a branch, for which end is negative, ends its prefix.
func (a *automaton) embed(states [][]edge, fate, end int32, seen *callChain) int32 {
	base := int32(len(a.states)) - 1 // state 0 isn't copied
	for _, edges := range states[1:] {
		edges = slices.Clone(edges)
		for i := range edges {
			e := &edges[i]
			if e.sees {
				a.looks.Store(true)
			}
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
		a.states = append(a.states, rankState{edges, fate, seen})
	}
	last := int32(-1)
	for i := base + 1; i < int32(len(a.states)); i++ {
		for j := range a.states[i].edges {
			if e := &a.states[i].edges[j]; e.to < 0 {
				if last < 0 {
					last = int32(len(a.states))
					a.states = append(a.states, rankState{[]edge{{kind: eFate}}, fate, seen})
				}
				e.to = last
			}
		}
	}
	return base + 1
}

// enter makes e, a call from state s, go to the states of the rule it
// calls, or end the prefix if it has none.
func (a *automaton) enter(g *Grammar, s int32, e *edge) {
	from := a.states[s]
	r := e.rule
	if r == nil {
		r = g.lookup(e.name)
	}
	if r == nil || !traced(r) || from.seen.has(e.name) {
		*e = edge{kind: eFate}
		return
	}
	states, ok := a.rules[r]
	if !ok {
		if r.proto {
			states = make([][]edge, 2)
			for _, v := range r.variants {
				states[1] = append(states[1], edge{kind: eCall, name: v.name, rule: v})
			}
		} else {
			states = prefixOf(g, r.body, false)
		}
		a.rules[r] = states
	}
	to := a.embed(states, from.fate, e.to, &callChain{e.name, from.seen})
	*e = edge{to: to, sees: e.sees}
}

// closure follows from, a set of states, through the edges that take no
// text. It returns the states reached that have an edge that does, in
// order, the branches whose prefixes end here, and those that eLast says
// to try after them. jump is asked where an
// edge for a list or a regex goes, and those that match no text are
// followed too; it's nil if that's not known yet. An edge that's in a lookahead
// isn't followed if saw isn't nil: the state it goes to is added to saw.
func (a *automaton) closure(g *Grammar, from []int32, jump func(*edge) int, at int, saw *[]int32) (live, ended, last []int32) {
	a.mark++
	stack := append(a.stack[:0], from...)
	follow := func(e *edge) {
		if saw != nil && e.sees {
			*saw = append(*saw, e.to)
		} else {
			stack = append(stack, e.to)
		}
	}
	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for len(a.marks) < len(a.states) {
			a.marks = append(a.marks, 0)
		}
		if a.marks[s] == a.mark {
			continue
		}
		a.marks[s] = a.mark
		takes := false
		edges := a.states[s].edges // shared with a.states, which enter grows
		for i := range edges {
			e := &edges[i]
			if e.kind == eCall {
				a.enter(g, s, e)
			}
			switch e.kind {
			case eEpsilon:
				follow(e)
			case eFate:
				if f := a.states[s].fate; !slices.Contains(ended, f) {
					ended = append(ended, f)
				}
			case eLast:
				last = append(last, a.states[s].fate)
			case eWords, eRegex:
				takes = true
				if jump != nil && jump(e) == at {
					follow(e)
				}
			default:
				takes = true
			}
		}
		if takes {
			live = append(live, s)
		}
	}
	a.stack = stack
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
func (a *automaton) settled(order, live []int32) ([]int32, bool) {
	if len(live) == 0 {
		return order, true
	}
	f := a.states[live[0]].fate
	for _, s := range live[1:] {
		if a.states[s].fate != f {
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
	live, ended, last := rk.closure(rk.g, from, nil, 0, nil)
	p := &point{lits: before.lits, live: live, dead: len(live) == 0}
	p.order, p.done = rk.settled(rank(before.order, ended, last, p.lits), live)
	if p.done {
		p.live, p.lits = nil, nil
	} else {
		p.lits = rk.ranked(p.lits, live)
	}
	key := []byte{0}
	if p.dead {
		key[0] = 1
	}
	for _, part := range [][]int32{p.order, p.live, p.lits} {
		key = binary.AppendUvarint(key, uint64(len(part)))
		for _, v := range part {
			key = binary.AppendUvarint(key, uint64(v))
		}
	}
	if kept := rk.points[string(key)]; kept != nil {
		return kept
	}
	for _, s := range p.live {
		for i := range rk.states[s].edges {
			switch e := &rk.states[s].edges[i]; e.kind {
			case eWords, eRegex:
				p.jumps = append(p.jumps, jump{rk.states[s].fate, e, rk.ends(e.to)})
				p.regex = p.regex || e.kind == eRegex
			case eClass:
				p.crlf = p.crlf || e.node.(class).takesCRLF()
			}
		}
	}
	if p.jumps != nil {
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
	if old := p.other.Load(); old == nil || old.n < maxPoints {
		p.other.Store(old.with(r, next))
	}
	return next
}

// mayStart reports whether branch i could match at pos, as far as the next
// character says: one whose prefix is empty, as <@patterns>'s is, is in
// every order. Trace shows it tried, as Raku would.
func (rk *ranker) mayStart(st *state, i int32, pos int) bool {
	s := rk.starts[i]
	return s == nil || !prefixTables || st.trace != nil || pos < st.end && s.has(st.in[pos])
}

// order is the branches to try at pos, best first. Those it leaves out
// can't match there.
//
// In a lookbehind, byText can leave out one that could. It works out the order
// from the first match of a regex terminal or a list, which could go on from
// another. So those are added, after the rest, as what keeps one match, a token,
// say, keeps the first that matches.
func (rk *ranker) order(st *state, pos int) []int32 {
	order := rk.byText(st, pos)
	if len(order) == len(rk.starts) || st.end == len(st.in) && !(st.behind && rk.ways) {
		return order
	}
	order = slices.Clip(order) // so that adding to it copies it, as it may be kept for other places
	for i := range int32(len(rk.starts)) {
		if !slices.Contains(order, i) && rk.mayStart(st, i, pos) {
			order = append(order, i)
		}
	}
	return order
}

// byText is order, as the text says: up to a lookbehind's place, but for what a
// lookahead sees, which can be past it. The tables don't say what a lookahead led
// to, so where that matters, it's left to follow.
func (rk *ranker) byText(st *state, pos int) []int32 {
	if !prefixTables {
		return rk.follow(st, pos)
	}
	p, i := rk.start, pos
	for !p.done {
		if i >= st.end {
			if p.regex || st.end < len(st.in) && rk.looks.Load() {
				return rk.follow(st, pos)
			}
			break
		}
		r := st.in[i]
		if r == '\r' && p.crlf {
			return rk.follow(st, pos)
		}
		next := rk.reach(p, r)
		if next == leap {
			if st.end < len(st.in) && rk.looks.Load() {
				// jump would keep where a list ends for a lookahead, for what isn't in one.
				return rk.follow(st, pos)
			}
			j, end, branches := p.jump(st, i)
			if branches == 0 {
				p = p.bare
				continue
			}
			if branches == 1 {
				// Where nothing else matches as much, there's no order to
				// work out.
				if other := rk.reach(p.bare, r); other.dead {
					if len(other.order) == 0 {
						st.looked(i - pos)
						return rk.alone[j.fate : j.fate+1]
					}
					if j.ends && end > i+1 {
						st.looked(end - pos)
						return other.after(j.fate)
					}
				}
			}
			return rk.follow(st, pos)
		}
		p = next
		i++
	}
	st.looked(i - pos)
	return p.order
}

// reach is the point r leads to from p, or leap, worked out if it's not
// been yet.
func (rk *ranker) reach(p *point, r rune) *point {
	var next *point
	if r >= 0 && r < 128 {
		next = p.ascii[r].Load()
	} else {
		next = p.other.Load().get(r)
	}
	if next == nil {
		next = rk.step(p, r)
	}
	return next
}

// jump is a list or a regex that's next at p and matches at i, where it
// ends, and how many branches have one, counting no further than two.
func (p *point) jump(st *state, i int) (found *jump, end, branches int) {
	for k := range p.jumps {
		j := &p.jumps[k]
		if found != nil && j.fate == found.fate {
			continue
		}
		if to := j.edge.end(st, i, false); to >= 0 {
			if found, end, branches = j, to, branches+1; branches == 2 {
				break
			}
			if n, ok := j.edge.node.(words); ok {
				st.listed = listed{n.l, i, to, j.edge.ci}
			}
		}
	}
	return found, end, branches
}

// after is p's order with branch f before the rest.
func (p *point) after(f int32) []int32 {
	order := append(make([]int32, 0, len(p.order)+1), f)
	for _, o := range p.order {
		if o != f {
			order = append(order, o)
		}
	}
	return order
}

// ends reports whether a branch's prefix ends at state s, with no other way
// on.
func (rk *ranker) ends(s int32) bool {
	for range rk.states { // enough, if they go round in a circle
		edges := rk.states[s].edges
		switch {
		case len(edges) != 1:
			return false
		case edges[0].kind == eFate:
			return true
		case edges[0].kind != eEpsilon:
			return false
		}
		s = edges[0].to
	}
	return false
}

// follow is order, worked out for this text alone, where an edge can take
// more than one character, or a lookahead is in a lookbehind.
//
// What takes text stops at the lookbehind's place, and what a lookahead sees
// doesn't. A prefix can go on from inside a lookahead, as fate says, and the same
// states can be reached without one, so what counts is how a state was reached:
// those reached by way of a lookahead are kept apart, in saw, and read on to the
// end of the text.
func (rk *ranker) follow(st *state, pos int) []int32 {
	a := rk.walk() // not put back after a panic, but another's soon made
	var order []int32
	lits := make([]int32, len(rk.first))
	coming := a.coming[:0]
	from, saw := append(a.from[:0], rk.first...), a.saw[:0]
	var apart *[]int32
	if st.end < len(st.in) {
		apart = &saw
	}
	at := pos
	jump := func(e *edge, saw bool) int {
		for _, j := range a.ends {
			if j.edge == e && j.saw == saw {
				return j.end
			}
		}
		end := e.end(st, at, saw)
		a.ends = append(a.ends, jumpEnd{e, saw, end})
		return end
	}
	plain := func(e *edge) int { return jump(e, e.sees) }
	seen := func(e *edge) int { return jump(e, true) }
	// read adds where each edge of live's goes, taking text.
	read := func(live []int32, saw bool) {
		for _, s := range live {
			edges := a.states[s].edges
			for i := range edges {
				e := &edges[i]
				to, saw := -1, saw || e.sees
				switch e.kind {
				case eRune, eClass:
					if (at < st.end || saw && at < len(st.in)) && e.has(st.in[at]) {
						to = at + 1
						if e.kind == eClass {
							to = e.node.(class).raku.after(st, st.in[at], at)
						}
					}
				case eWords, eRegex:
					if to = jump(e, saw); to == at {
						continue // the closure has followed it
					}
				}
				if to >= 0 {
					coming = append(coming, arrival{to, e.to, e.lit, saw})
				}
			}
		}
	}
	for {
		a.ends = a.ends[:0]
		live, ended, last := a.closure(rk.g, from, plain, at, apart)
		var sawLive []int32
		if len(saw) > 0 {
			var sawEnded, sawLast []int32
			sawLive, sawEnded, sawLast = a.closure(rk.g, saw, seen, at, nil)
			for _, f := range sawEnded {
				if !slices.Contains(ended, f) {
					ended = append(ended, f)
				}
			}
			last = append(last, sawLast...)
			slices.Sort(last)
		}
		order = rank(order, ended, last, lits)
		if len(coming) == 0 {
			var done bool
			if order, done = a.settled(order, slices.Concat(live, sawLive)); done {
				break
			}
		}
		read(live, false)
		read(sawLive, true)
		if len(coming) == 0 {
			break
		}
		next := coming[0].at
		for _, c := range coming {
			next = min(next, c.at)
		}
		st.looked(next - at)
		at = next
		from, saw = from[:0], saw[:0]
		rest := coming[:0]
		for _, c := range coming {
			switch {
			case c.at != at:
				rest = append(rest, c)
				continue
			case c.saw && apart != nil:
				saw = append(saw, c.state)
			default:
				from = append(from, c.state)
			}
			if c.lit {
				lits[a.states[c.state].fate] = int32(at - pos)
			}
		}
		coming = rest
	}
	a.coming, a.from, a.saw = coming[:0], from[:0], saw[:0]
	rk.walks.Put(a)
	return order
}

// end is where e, a list's or a regex's edge, ends its match at pos, or -1. saw is
// whether it's what a lookahead sees, which a lookbehind's place doesn't stop.
func (e *edge) end(st *state, pos int, saw bool) int {
	if saw && st.end < len(st.in) {
		defer st.lookDone(st.lookFrom(len(st.in), st.behind))
	}
	switch n := e.node.(type) {
	case words:
		return n.end(st, pos, st.end, e.ci)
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
