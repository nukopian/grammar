package grammar

import (
	"slices"
	"strings"
	"unicode"

	"github.com/dlclark/regexp2"
)

// <?after …> matches its pattern ending at the current position, by trying
// each start before it. Tried at every start back to the beginning of the
// text, that costs time in proportion to how far into the text it is, and
// FindAll, which tries the grammar at every position, then takes time in
// proportion to the square of the text's length. So a lookbehind narrows
// the starts it tries: only as far back as its pattern can reach, when its
// width is bounded, as for <?after '£'> or <?after \d ** 1..3>, and only
// where its pattern can start, from the characters it can start with, as
// for <?after <[.!?:]> \s+>. And it tries none if the character just before
// can't be its pattern's last, as where that one isn't after a space. What it
// matches doesn't change.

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
// with, and what it ends with.
type lookInfo struct {
	gen    uint64
	lo, hi int
	s      *starts
	empty  bool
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

// lookbehind returns n's lookInfo, as Grammar.lookbehind does.
func (st *state) lookbehind(n *look, ci bool) *lookInfo {
	key := lookKey{n, ci}
	if l := &st.after; l.g != st.g || l.key != key || l.info.gen != generation.Load() {
		*l = lastLook{st.g, key, st.g.lookbehind(n, ci)}
	}
	return st.after.info
}

// lookbehind returns n's lookInfo in g, worked out once until a grammar
// changes, as the rules its pattern calls may.
func (g *Grammar) lookbehind(n *look, ci bool) *lookInfo {
	gen := generation.Load()
	key := lookKey{n, ci}
	if v, ok := g.afters.Load(key); ok && v.(*lookInfo).gen == gen {
		return v.(*lookInfo)
	}
	info := &lookInfo{gen: gen, s: &starts{runes: map[rune]bool{}}}
	info.lo, info.hi = g.width(n.inner, map[string]bool{})
	info.empty = (&startFinder{g: g, rules: map[string]*ruleStarts{}}).add(n.inner, ci, info.s)
	info.s.table()
	info.last = g.lastAtom(n.inner, ci, map[string]bool{})
	info.regex, info.regexCI = asRegex(n.inner, ci)
	info.inner = markLast(n.inner)
	g.afters.Store(key, info)
	return info
}

// width returns the least and most text n can match, in characters; hi is
// -1 where there's no limit, or no telling, as for a regex terminal or a
// rule that calls itself.
func (g *Grammar) width(n Node, calling map[string]bool) (lo, hi int) {
	switch n := n.(type) {
	case lit:
		return len(n.rs), len(n.rs)
	case class:
		if n.takesCRLF() {
			return 1, 2
		}
		return 1, 1
	case anchor, *look, *code, *myVar:
		return 0, 0
	case seq:
		for _, c := range n {
			l, h := g.width(c, calling)
			lo += l
			if hi >= 0 {
				hi = sumWidth(hi, h)
			}
		}
		return lo, hi
	case *goal:
		return g.width(n.seq(), calling)
	case *alt, first, patterns:
		var kids []Node
		if p, ok := n.(patterns); ok {
			kids = p.l.nodes
		} else {
			kids = children(n)
		}
		if len(kids) == 0 {
			return 0, 0
		}
		lo, hi = -1, 0
		for _, c := range kids {
			l, h := g.width(c, calling)
			if lo < 0 || l < lo {
				lo = l
			}
			if h < 0 || hi < 0 {
				hi = -1
			} else {
				hi = max(hi, h)
			}
		}
		return lo, hi
	case conj:
		// Every branch matches the same text: at least the most any must,
		// and at most the least any can.
		hi = -1
		for _, c := range n {
			l, h := g.width(c, calling)
			lo = max(lo, l)
			if h >= 0 && (hi < 0 || h < hi) {
				hi = h
			}
		}
		return lo, hi
	case *Quant:
		il, ih := g.width(n.item, calling)
		sl, sh := 0, 0
		if n.sep != nil {
			sl, sh = g.width(n.sep, calling)
		}
		lo = n.min*il + max(n.min-1, 0)*sl
		if n.max < 0 || ih < 0 || n.sep != nil && sh < 0 && (n.max > 1 || n.trailing) {
			return lo, -1
		}
		seps := max(n.max-1, 0)
		if n.trailing {
			seps = max(n.max, 1) // it can come alone, with no items
		}
		return lo, n.max*ih + seps*sh
	case *call:
		r := g.lookup(n.name)
		if r == nil || calling[n.name] {
			return 0, -1
		}
		calling[n.name] = true
		defer delete(calling, n.name)
		return g.width(r.body, calling)
	case *group, *named, *mode, commit:
		return g.width(children(n)[0], calling)
	case words:
		return n.l.width()
	}
	return 0, -1 // a regex, a backreference: no telling
}

// asRegex is n as one regex, if it's nothing but regex terminals and literals,
// and whether it's under :i, or nil.
func asRegex(n Node, ci bool) (*reSpan, bool) {
	var pattern strings.Builder
	parts, last := 0, (*reSpan)(nil)
	var add func(n Node, under bool) bool
	add = func(n Node, under bool) bool {
		switch n := n.(type) {
		case re:
			if parts > 0 && under != ci {
				return false
			}
			ci, last = under, n.span
			pattern.WriteString(`(?:` + n.pattern + `)`)
			parts++
			return true
		case lit:
			if parts > 0 && under != ci || under && slices.ContainsFunc(n.rs, unicode.IsLetter) {
				return false // regexp2 has its own idea of a letter's cases
			}
			ci = under
			pattern.WriteString(regexp2.Escape(string(n.rs)))
			parts++
			return true
		case *mode:
			if n.ratchet != nil && *n.ratchet {
				return false // it keeps its first match
			}
			if n.ci != nil {
				under = *n.ci
			}
			return add(n.inner, under)
		case seq:
			for _, c := range n {
				if !add(c, under) {
					return false
				}
			}
			return true
		}
		return false
	}
	switch {
	case !add(n, ci) || last == nil:
		return nil, false
	case parts > 1:
		last = newReSpan(pattern.String())
	}
	if last.oneWay {
		return nil, false
	}
	return last, ci
}

// markLast is n with the regex terminal or word list that comes last in it, if one
// does, marked as last. It's a copy, as the same one can be used elsewhere.
func markLast(n Node) Node {
	switch n := n.(type) {
	case re:
		n.last = true
		return n
	case words:
		n.last = true
		return n
	case *mode:
		if n.ratchet == nil || !*n.ratchet {
			m := *n
			m.inner = markLast(n.inner)
			return &m
		}
	case seq:
		if len(n) > 0 {
			s := slices.Clone(n)
			s[len(s)-1] = markLast(s[len(s)-1])
			return s
		}
	}
	return n
}

// hasWays reports whether n, or a rule it calls, has a regex terminal or a word list in
// it, which a lookbehind can match in more ways than its first.
func (g *Grammar) hasWays(n Node, calling map[string]bool) (found bool) {
	walk(n, func(n Node) {
		switch n := n.(type) {
		case re, words:
			found = true
		case *call:
			if r := g.lookup(n.name); r != nil && !calling[n.name] {
				calling[n.name] = true
				found = g.hasWays(r.body, calling) || found
			}
		}
	})
	return found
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

// lastAtom finds n's; see lastAtom. calling are the rules it's inside.
func (g *Grammar) lastAtom(n Node, ci bool, calling map[string]bool) lastAtom {
	switch n := n.(type) {
	case re:
		if !n.span.oneWay {
			return lastAtom{n, ci}
		}
	case lit:
		if len(n.rs) > 0 {
			return lastAtom{n, ci}
		}
	case class:
		if !n.takesCRLF() { // which may end two characters after it starts
			return lastAtom{n, ci}
		}
	case seq:
		for _, c := range slices.Backward(n) {
			switch c.(type) {
			case anchor, *look, *code, *myVar:
				continue // these match no text
			}
			return g.lastAtom(c, ci, calling)
		}
	case *goal:
		return g.lastAtom(n.close, ci, calling)
	case *Quant:
		if n.min > 0 && !n.trailing {
			return g.lastAtom(n.item, ci, calling)
		}
	case *mode:
		if n.ci != nil {
			ci = *n.ci
		}
		return g.lastAtom(n.inner, ci, calling)
	case *group, *named, commit:
		return g.lastAtom(children(n)[0], ci, calling)
	case *call:
		if r := g.lookup(n.name); r != nil && !calling[n.name] {
			calling[n.name] = true
			defer delete(calling, n.name)
			return g.lastAtom(r.body, false, calling)
		}
	}
	return lastAtom{}
}

func sumWidth(a, b int) int {
	if a < 0 || b < 0 {
		return -1
	}
	return a + b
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
		if info.s.has(r) {
			starts = append(starts, i)
		}
	}
	if st.afterStarts == nil {
		st.afterStarts = map[*lookInfo][]int{}
	}
	st.afterStarts[info] = starts
	return starts
}
