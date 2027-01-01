package grammar

import (
	"fmt"
	"slices"
)

// Repeats: x?, x*, x+ and x ** 2..5, with a separator or not. There are five ways
// to match one. step, in node.go, takes the first where it can, and match chooses
// between the rest:
//
//   - loop takes what it can in a loop, under ratchet, for an item that never gives
//     any back.
//   - backtrack does the same for a class or a literal outside ratchet, or with a
//     !, as in a+!, and then gives the items back one at a time.
//   - keep takes items under ratchet that may match in more than one way, and keeps
//     the first way that each fits.
//   - iter tries every number of items, and every way of each, by calling itself.
//   - counting is iter for a repeat that may keep items that match no text, as one
//     with a maximum or a separator does, or whose items can divide a text in many
//     ways. It counts the empty ones, and mostly remembers the places that failed,
//     so that each is tried once.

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
