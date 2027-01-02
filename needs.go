package grammar

// Most texts a grammar is searched in hold no match, and many can't: a line
// of prose with no digit can't hold a pay figure. So Find and the rest work
// out, from the grammar, a set of characters every match holds at least one
// of, its needs, and try no position past the last of them in the text. A
// text with none is rejected without trying the grammar at all. Skipping
// starts can't do this alone: a rule that allows a space before a figure
// can start at every space.
//
// The working out is cautious, as for starts: where it can't tell, as with
// a regex terminal or a rule that can match nothing, there are no needs, and
// every position is tried as before.

// skipNeeds has a search reject a text without a character that every match
// needs. Tests turn it off to check that it changes no results.
var skipNeeds = true

// needFinder works out what every match holds at least one of, each rule's once: a set
// of characters, or of phrases (see phrases.go). kind says which.
type needFinder[S any] struct {
	g     *Grammar
	kind  needKind[S]
	rules map[string]S
}

// needKind is what differs between needs of characters and needs of phrases. The zero S,
// nil, is no needs. A set is never changed once it's made, as it may be shared.
type needKind[S any] struct {
	none   func(S) bool
	leaf   func(g *Grammar, n Node, ci bool) S // for a node with no others in it
	better func(a, b S) S                      // the one a text is less likely to hold one of; no needs loses to any
	all    func([]S) S                         // what either holds one of, for a choice between them
}

// needsIn returns what every match of rule in g holds at least one of.
func needsIn[S any](g *Grammar, rule string, kind needKind[S]) S {
	f := &needFinder[S]{g: g, kind: kind, rules: map[string]S{}}
	return f.need(&call{name: rule}, false)
}

// needsOf returns a set of characters every match of rule holds at least
// one of, or nil if it can't tell. The set is tabled, and mustn't change.
func (g *Grammar) needsOf(rule string) *charSet {
	s := needsIn(g, rule, charNeeds)
	if s != nil {
		s.table()
	}
	return s
}

// need returns what every match of n holds one of, or nil. ci is whether n is
// under :i.
func (f *needFinder[S]) need(n Node, ci bool) (needs S) {
	switch n := n.(type) {
	case lit, class, words:
		return f.kind.leaf(f.g, n, ci)
	case *goal:
		return f.need(n.seq(), ci)
	case seq, conj:
		// Every item matches, so any item's needs are the sequence's: the
		// best will do. Every branch of a conjunction matches the same text.
		for _, c := range children(n) {
			needs = f.kind.better(needs, f.need(c, ci))
		}
		return needs
	case *alt, first, patterns:
		// Any branch may be the one that matches, so the needs are all of
		// theirs, and none if any branch has none.
		cs := children(n)
		if len(cs) == 0 {
			return needs
		}
		each := make([]S, len(cs))
		for i, c := range cs {
			if each[i] = f.need(c, ci); f.kind.none(each[i]) {
				return needs
			}
		}
		return f.kind.all(each)
	case *Quant:
		if n.min == 0 {
			return needs
		}
		return f.need(n.item, ci)
	case *call:
		return f.rule(n.name)
	case *mode:
		if n.ci != nil {
			ci = *n.ci
		}
		return f.need(n.inner, ci)
	case *group, *named, commit:
		return f.need(children(n)[0], ci)
	}
	// Anchors, lookarounds and code assertions match no text; a backref
	// matches what a capture did, which may be nothing; a regex terminal
	// could match anything. Anything else, too, needs nothing as far as
	// this knows.
	return needs
}

// rule works out a rule's needs once. A rule reached again while it's being
// worked out needs nothing, as far as this knows.
func (f *needFinder[S]) rule(name string) (needs S) {
	if s, ok := f.rules[name]; ok {
		return s
	}
	f.rules[name] = needs
	if rl := f.g.lookup(name); rl != nil {
		needs = f.need(rl.body, false) // :i doesn't reach into a call
	}
	f.rules[name] = needs
	return needs
}

// charNeeds are needs of characters.
var charNeeds = needKind[*charSet]{
	none:   func(s *charSet) bool { return s == nil },
	leaf:   leafChars,
	better: rarer,
	all: func(each []*charSet) *charSet {
		u := newCharSet()
		for _, s := range each {
			u.merge(s)
		}
		return u
	},
}

// leafChars returns the characters that every match of n, a literal, class or word
// list, holds one of.
func leafChars(g *Grammar, n Node, ci bool) *charSet {
	l, ok := n.(lit)
	if !ok {
		// A match starts with one of the characters it can start with.
		s := newStarts()
		(&startFinder{g: g}).add(n, ci, s)
		return &s.charSet
	}
	// Each of its characters is in every match: the rarest will do.
	var best *charSet
	for _, r := range l.rs {
		s := newCharSet()
		s.addRune(r, ci)
		best = rarer(best, s)
	}
	return best
}

// rarer returns whichever of a and b holds fewer ASCII characters, as a
// guess at which a text is less likely to hold, preferring a; nil, no
// needs, loses to any set.
func rarer(a, b *charSet) *charSet {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	if asciiIn(b) < asciiIn(a) {
		return b
	}
	return a
}

// asciiIn counts the ASCII characters in s.
func asciiIn(s *charSet) int {
	n := 0
	for r := rune(0); r < 128; r++ {
		if s.has(r) {
			n++
		}
	}
	return n
}

// lastNeeded returns the last position in in holding a character in needs,
// or -1 if none does. No match can start after it.
func lastNeeded(needs *charSet, in []rune) int {
	for i := len(in) - 1; i >= 0; i-- {
		if needs.has(in[i]) {
			return i
		}
	}
	return -1
}
