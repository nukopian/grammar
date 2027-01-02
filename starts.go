package grammar

import (
	"slices"
	"strings"
	"unicode"

	"github.com/dlclark/regexp2"
	"github.com/nukopian/scalar"
)

// Find and FindAll try a grammar at each position in the text in turn. Most
// positions can't start a match: pay can only start at a £. So they work
// out, from the grammar, every character a match can start with, and skip
// the positions where none does. A regex terminal (Re) that a match can start
// with is asked where it next matches, and the positions before that are
// skipped. The working out is cautious: where it can't tell, as with a rule
// that can match nothing, it skips nothing.

// skipStarts has a search pass over places where no match can start. Tests
// turn it off to check that it changes no results.
var skipStarts = true

// starts are the characters a match can start with, or more, and the patterns of
// the regex terminals it can start with, unanchored. A regex can start a match where
// has says no: ask a scan.
type starts struct {
	charSet
	res []*regexp2.Regexp
}

func newStarts() *starts { return &starts{charSet: *newCharSet()} }

func (s *starts) merge(o *starts) {
	s.charSet.merge(&o.charSet)
	s.res = append(s.res, o.res...)
}

type startFinder struct {
	g     *Grammar
	rules map[string]*ruleStarts
}

type ruleStarts struct {
	s     *starts
	empty bool
	done  bool // false while it's being worked out
}

// add adds what n can start with to s, and reports whether n can match
// nothing, in which case what follows n can start the match too. ci is
// whether n is under :i.
func (f *startFinder) add(n Node, ci bool, s *starts) bool {
	switch n := n.(type) {
	case lit:
		if len(n.rs) == 0 {
			return true
		}
		s.addRune(n.rs[0], ci)
		return false
	case class:
		if ci && n.raku != nil && n.raku.inCI != nil {
			s.preds = append(s.preds, n.raku.inCI)
		} else {
			s.addPred(n.in, ci)
		}
		return false
	case words:
		l := n.l
		if l.joined && len(l.root.spacing) > 0 {
			// A phrase starts with spacing the text may leave out, so it
			// can start with anything.
			s.preds = append(s.preds, func(rune) bool { return true })
			return false
		}
		if l.fold || ci {
			root := l.rootFold
			acro := l.acro // an acronym starts with its capital, as written
			s.preds = append(s.preds, func(r rune) bool {
				return foldStep(root, unicode.ToLower(r)) != nil || acro && foldStep(root, r) != nil
			})
		} else {
			for r := range l.root.next {
				s.runes[r] = true
			}
		}
		return false
	case anchor, *look, *code, *myVar:
		return true // they match no text, so what follows starts the match
	case *goal:
		return f.add(n.seq(), ci, s)
	case patterns:
		empty := false
		for _, c := range n.l.nodes {
			empty = f.add(c, ci, s) || empty
		}
		return empty
	case conj:
		// Every branch starts where the first does, so its starts will do.
		return f.add(n[0], ci, s)
	case seq:
		for _, c := range n {
			if !f.add(c, ci, s) {
				return false
			}
		}
		return true
	case *alt, first:
		empty := false
		for _, c := range children(n) {
			empty = f.add(c, ci, s) || empty
		}
		return empty
	case *Quant:
		itemEmpty := f.add(n.item, ci, s)
		sepEmpty := true
		if n.sep != nil && (itemEmpty || n.sepFirst()) {
			sepEmpty = f.add(n.sep, ci, s)
		}
		return n.min == 0 || itemEmpty && (n.min <= 1 || sepEmpty)
	case *call:
		r := f.rule(n.name)
		s.merge(r.s)
		return r.empty
	case *mode:
		if n.ci != nil {
			ci = *n.ci
		}
		return f.add(n.inner, ci, s)
	case *group, *named, commit:
		return f.add(children(n)[0], ci, s)
	case re:
		// A match can start only where the pattern matches, which regexp2
		// finds with the pattern unanchored. A pattern that can match
		// empty text could start anywhere; one with \G means something
		// else unanchored.
		if n.empty || strings.Contains(n.pattern, `\G`) {
			break
		}
		opt := regexp2.None
		if ci {
			opt = regexp2.IgnoreCase
		}
		rx := regexp2.MustCompile(`(?:`+n.pattern+`)`, opt)
		rx.MatchTimeout = scalar.RegexTimeout
		s.res = append(s.res, rx)
		return false
	}
	// Anything else could start with anything.
	s.any = true
	return true
}

// rule works out a rule's starts once. A rule reached again while it's
// being worked out could start with anything, as far as this knows.
func (f *startFinder) rule(name string) *ruleStarts {
	if r, ok := f.rules[name]; ok {
		if !r.done {
			return &ruleStarts{s: &starts{charSet: charSet{any: true}}, empty: true}
		}
		return r
	}
	r := &ruleStarts{s: newStarts()}
	f.rules[name] = r
	if rl := f.g.lookup(name); rl != nil {
		r.empty = f.add(rl.body, false, r.s) // :i doesn't reach into a call
	} else {
		r.s.any, r.empty = true, true
	}
	r.done = true
	return r
}

// Every match of some rules starts with ^, as one reading a line's
// opening does: only the start of the text can start one, though its first
// characters may be almost any. So a search works out, with the starts,
// whether every match starts with ^, and tries only the start. As for
// starts, where it can't tell, it says not.
//
// ^^ isn't worked out: trying only the start of each line cost a search
// that skips most positions, such as BenchmarkFindAll, 5%, wherever the
// check was made (roadmap 2026-0032's record).

// anchorFinder works out whether every match of a node starts with ^,
// each rule's once.
type anchorFinder struct {
	g     *Grammar
	rules map[string]bool
}

// rule reports whether every match of the rule starts with ^. A rule
// reached again while it's being worked out doesn't, as far as this knows.
func (f *anchorFinder) rule(name string) bool {
	if a, ok := f.rules[name]; ok {
		return a
	}
	f.rules[name] = false
	a := false
	if rl := f.g.lookup(name); rl != nil {
		a = f.anchored(rl.body)
	}
	f.rules[name] = a
	return a
}

// matchesNoText reports whether n never matches text, so that what follows
// it starts where it does: an anchor, a lookaround or a code assertion.
func matchesNoText(n Node) bool {
	switch n.(type) {
	case anchor, *look, *code, *myVar:
		return true
	}
	return false
}

// anchored reports whether every match of n starts where ^ holds.
func (f *anchorFinder) anchored(n Node) bool {
	switch n := n.(type) {
	case anchor:
		return n == aStart
	case seq:
		// The first item that matches text decides, unless an anchor
		// before it, matching none, already has.
		for _, c := range n {
			if f.anchored(c) {
				return true
			}
			if !matchesNoText(c) {
				return false
			}
		}
	case *goal:
		return f.anchored(n.seq())
	case *alt, first, patterns:
		cs := children(n)
		return len(cs) > 0 && !slices.ContainsFunc(cs, func(c Node) bool { return !f.anchored(c) })
	case conj:
		// Every branch matches the same text, so one anchored will do.
		return slices.ContainsFunc(n, f.anchored)
	case *Quant:
		return n.min >= 1 && f.anchored(n.item)
	case *call:
		return f.rule(n.name)
	case *mode, *group, *named, commit:
		return f.anchored(children(n)[0])
	}
	return false
}
