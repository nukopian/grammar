package grammar

import (
	"slices"
	"strings"
)

// A grammar's needs (see needs.go) are characters, and a word list's are
// its phrases' first letters, in every case under :i or FoldCase, which
// almost every line of prose holds. So Find and FindAll also work out
// phrase needs: strings every match holds at least one of, such as a
// phrase's longest word for each of a list's phrases, or a literal; and
// reject a text that holds none of them.
//
// They answer only for ASCII text, as rejecting by characters does before
// reading a text into runes: NFC leaves ASCII as it is, and its case folds
// within ASCII. So a phrase or literal with a character that isn't ASCII
// is treated as matching no ASCII text, or, where case folding could bring
// one to ASCII, as needing nothing. Where it can't tell, as for a regex
// terminal or a repeat that may match nothing, there are none, as for
// needs of characters.

// skipPhrases has a search reject a text without any phrase of a word list
// that every match needs. Tests turn it off to check that it changes no
// results.
var skipPhrases = true

// maxPhrases is the most strings a set of phrase needs keeps: past it, a
// text is checked for so many that it's no longer worth it.
const maxPhrases = 512

// phrase is a string a match may hold, in ASCII; under fold, in any case,
// and kept in lower case.
type phrase struct {
	s    string
	fold bool
}

// phraseSet is a set of phrases every match holds at least one of. An empty
// set means no match can be made in ASCII text; nil, that it can't tell.
type phraseSet []phrase

// phraseNeeds are a rule's phrase needs, ready to check a text for.
type phraseNeeds struct {
	byFirst [128][]phrase // each phrase, by its first character in lower case
}

// phraseFinder works out phrase needs, each rule's once: nil for a rule
// that needs none, as for one while it's being worked out.
type phraseFinder struct {
	g     *Grammar
	rules map[string]phraseSet
}

// phrasesOf returns the phrase needs of a search for rule, or nil if there
// are none.
func (g *Grammar) phrasesOf(rule string) *phraseNeeds {
	f := &phraseFinder{g: g, rules: map[string]phraseSet{}}
	set := f.need(&call{name: rule}, false)
	if set == nil {
		return nil
	}
	p := &phraseNeeds{}
	for _, n := range set {
		b := lowerASCII(n.s[0])
		p.byFirst[b] = append(p.byFirst[b], n)
	}
	return p
}

// need returns the phrases every match of n holds one of, or nil. ci is
// whether n is under :i. A set it returns is never changed after.
func (f *phraseFinder) need(n Node, ci bool) phraseSet {
	switch n := n.(type) {
	case lit:
		s := string(n.rs)
		if s == "" || !isASCII(s) {
			return nil // under :i, the Kelvin sign matches "k"
		}
		if ci {
			s = strings.ToLower(s)
		}
		return phraseSet{{s, ci}}
	case words:
		return listPhrases(n.l, ci)
	case *goal:
		return f.need(n.seq(), ci)
	case seq, conj:
		// Every item matches, so any item's phrases will do: the best.
		var best phraseSet
		for _, c := range children(n) {
			best = better(best, f.need(c, ci))
		}
		return best
	case *alt, first, patterns:
		// Any branch may be the one that matches, so the phrases are all of
		// theirs, and none if any branch has none.
		cs := children(n)
		if len(cs) == 0 {
			return nil
		}
		var u phraseSet
		for _, c := range cs {
			s := f.need(c, ci)
			if s == nil {
				return nil
			}
			u = append(u, s...)
		}
		return minimal(u)
	case *Quant:
		if n.min == 0 {
			return nil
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
	// Anything else, as for needs of characters, needs nothing as far as
	// this knows; a class's needs are its characters, which needs.go has.
	return nil
}

// rule works out a rule's phrase needs once. A rule reached again while
// it's being worked out needs none, as far as this knows.
func (f *phraseFinder) rule(name string) phraseSet {
	if s, ok := f.rules[name]; ok {
		return s
	}
	f.rules[name] = nil
	var s phraseSet
	if rl := f.g.lookup(name); rl != nil {
		s = f.need(rl.body, false) // :i doesn't reach into a call
	}
	f.rules[name] = s
	return s
}

// listPhrases returns a word list's phrase needs: for each phrase, made
// plurals and forms included, its longest word, a run of characters between spacing,
// which every match of it holds, however LooseSpacing or JoinedSpacing
// lets its spacing be written. A phrase with a character in a word that
// isn't ASCII can't match ASCII text, and needs nothing from it; with
// ExactAcronyms, an acronym matches as written or in lower case, which
// folding covers. A phrase that's all spacing could match anywhere, so
// the list needs nothing.
func listPhrases(l *WordList, ci bool) phraseSet {
	fold := l.fold || ci
	keys := l.values
	if fold {
		keys = l.valuesFold
	}
	set := phraseSet{}
	for key := range keys {
		ws := strings.FieldsFunc(key, isListSpace)
		if len(ws) == 0 {
			return nil
		}
		if slices.ContainsFunc(ws, func(w string) bool { return !isASCII(w) }) {
			continue
		}
		longest := ws[0]
		for _, w := range ws[1:] {
			if len(w) > len(longest) {
				longest = w
			}
		}
		if fold {
			longest = strings.ToLower(longest)
		}
		set = append(set, phrase{longest, fold})
	}
	return minimal(set)
}

// better returns whichever of a and b a text is less likely to hold one
// of, as guessed by its shortest phrase, then by how few phrases it has,
// preferring a; nil, no needs, loses to any set.
func better(a, b phraseSet) phraseSet {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	if sa, sb := shortest(a), shortest(b); sb != sa {
		if sb > sa {
			return b
		}
		return a
	}
	if len(b) < len(a) {
		return b
	}
	return a
}

// shortest returns the length of s's shortest phrase, or a length longer
// than any for an empty set, which no text can hold one of.
func shortest(s phraseSet) int {
	n := int(^uint(0) >> 1)
	for _, p := range s {
		n = min(n, len(p.s))
	}
	return n
}

// minimal returns s without the phrases a text can't hold without holding
// another of s too: "managers" beside "manager", or "Lead" beside "lead"
// in any case. Past maxPhrases, it returns nil, as checking for so many
// isn't worth it, and it gives up as soon as it's past, so that each phrase
// is compared with at most maxPhrases others, not every other: a list of
// 20,000 phrases took 5.4s otherwise (TestPhrasesGiveUpEarly).
func minimal(s phraseSet) phraseSet {
	slices.SortFunc(s, func(a, b phrase) int { return len(a.s) - len(b.s) })
	out := phraseSet{}
	for _, p := range s {
		if !slices.ContainsFunc(out, func(q phrase) bool { return implies(p, q) }) {
			if out = append(out, p); len(out) > maxPhrases {
				return nil
			}
		}
	}
	return out
}

// implies reports whether a text holding p holds q too.
func implies(p, q phrase) bool {
	switch {
	case q.fold:
		return strings.Contains(strings.ToLower(p.s), q.s)
	case p.fold:
		return false
	}
	return strings.Contains(p.s, q.s)
}

// rejects reports whether text, which must be ASCII to say so, holds none
// of the phrases. It goes through the text once, checking at each
// character only the phrases that start with it.
func (p *phraseNeeds) rejects(text string) bool {
	for i := 0; i < len(text); i++ {
		b := text[i]
		if b >= 128 {
			return false // NFC could change it; leave it to the search
		}
		for _, n := range p.byFirst[lowerASCII(b)] {
			if holdsAt(text, i, n) {
				return false
			}
		}
	}
	return true
}

// holdsAt reports whether text holds n at i.
func holdsAt(text string, i int, n phrase) bool {
	if len(text)-i < len(n.s) {
		return false
	}
	if !n.fold {
		return text[i:i+len(n.s)] == n.s
	}
	for j := 0; j < len(n.s); j++ {
		if lowerASCII(text[i+j]) != n.s[j] {
			return false
		}
	}
	return true
}

func lowerASCII(b byte) byte {
	if 'A' <= b && b <= 'Z' {
		return b + 'a' - 'A'
	}
	return b
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 128 {
			return false
		}
	}
	return true
}
