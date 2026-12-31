package grammar

import (
	"cmp"
	"iter"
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

// phraseTables has a text checked for all of a search's phrases at once, by a
// phraseTable. Tests turn it off to check that it changes no results.
var phraseTables = true

// maxTable is the most entries a rule's phrase tables have, of 4 bytes each. A
// set of phrases that needs more isn't looked for: by then most texts hold one
// of them, and looking for each by itself takes longer than the search does.
const maxTable = 1 << 18

// phraseLengths are how many characters of a phrase are looked for: a text that
// holds a phrase holds its start. The first is enough to tell nearly all of them
// apart, and the others are for a set whose table would be too large.
var phraseLengths = []int{32, 16, 8}

// phrase is a string a match may hold, in ASCII; under fold, in any case,
// and kept in lower case.
type phrase struct {
	s    string
	fold bool
}

// phraseSet is a set of phrases every match holds at least one of. An empty
// set means no match can be made in ASCII text; nil, that it can't tell.
type phraseSet []phrase

// phraseNeeds are a rule's phrase needs, ready to check a text for. They're
// never changed, as rules that need the same phrases share them.
type phraseNeeds struct {
	set    phraseSet      // as minimal gives it
	tables []*phraseTable // one, or two if the case of some matters and of others doesn't
}

// phraseFinder works out phrase needs, each rule's once: nil for a rule
// that needs none, as for one while it's being worked out.
type phraseFinder struct {
	g     *Grammar
	rules map[string]phraseSet
}

// phrasesOf returns the phrase needs of a search for rule, or nil if there
// are none. had is the needs that the grammar's rules have now, or had before a
// change: if one has the same phrases, it's shared, since a table can be large and
// takes a while to make. That's safe after a change, as only the phrases matter.
func (g *Grammar) phrasesOf(rule string, had iter.Seq[*phraseNeeds]) *phraseNeeds {
	f := &phraseFinder{g: g, rules: map[string]phraseSet{}}
	set := f.need(&call{name: rule}, false)
	if set == nil {
		return nil
	}
	for p := range had {
		if slices.Equal(p.set, set) {
			return p
		}
	}
	return &phraseNeeds{set, set.tables()}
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
		return minimal(phraseSet{{s, ci}}) // nil if it's too long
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
// in any case. A long one is cut short; see phraseLengths. It's in an order of its
// own, whatever order s was in, so that two sets of the same phrases are equal.
// It returns nil if a table for them would be too large.
func minimal(s phraseSet) phraseSet {
	longest := 0
	for _, p := range s {
		longest = max(longest, len(p.s))
	}
	for i, most := range phraseLengths {
		if i > 0 && longest <= most {
			continue // the last length cut nothing either, and that was too large
		}
		if out := s.cut(most).minimal(); out != nil {
			return out
		}
	}
	return nil
}

// cut returns each different phrase once, with no more than most characters.
func (s phraseSet) cut(most int) phraseSet {
	out := make(phraseSet, 0, len(s))
	seen := make(map[phrase]bool, len(s))
	for _, p := range s {
		p.s = p.s[:min(len(p.s), most)]
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// minimal is the function of that name for phrases that have been cut. The
// shortest go first, so that what each might hold is in the trees already. It
// gives up as soon as those are too large, so a list of 50,000 phrases costs little
// more than sorting it.
func (s phraseSet) minimal() phraseSet {
	slices.SortFunc(s, func(a, b phrase) int {
		if a.fold != b.fold && len(a.s) == len(b.s) {
			if a.fold { // it may be in the other
				return -1
			}
			return 1
		}
		return cmp.Or(len(a.s)-len(b.s), strings.Compare(a.s, b.s))
	})
	sets := s.byCase()
	var fold, written *phraseTree
	for _, set := range sets {
		if len(set) > 0 && set[0].fold {
			fold = newPhraseTree(set)
		} else {
			written = newPhraseTree(set)
		}
	}
	out := phraseSet{}
	for _, p := range s {
		tree := written
		if p.fold {
			tree = fold
		}
		if fold != nil && fold.holds(p.s) || !p.fold && written.holds(p.s) {
			continue
		}
		tree.add(p.s)
		out = append(out, p)
		size := 0
		if fold != nil {
			size += len(fold.next)
		}
		if written != nil {
			size += len(written.next)
		}
		if size > maxTable {
			return nil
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

// byCase returns the phrases to be found in any case, and those to be found as
// they're written, without either if there are none, and at least one.
func (s phraseSet) byCase() []phraseSet {
	var fold, written phraseSet
	for _, p := range s {
		if p.fold {
			fold = append(fold, p)
		} else {
			written = append(written, p)
		}
	}
	switch {
	case fold == nil:
		return []phraseSet{written}
	case written == nil:
		return []phraseSet{fold}
	}
	return []phraseSet{fold, written}
}

// tables makes the tables that look for the phrases.
func (s phraseSet) tables() []*phraseTable {
	var out []*phraseTable
	for _, set := range s.byCase() {
		out = append(out, newPhraseTable(set))
	}
	return out
}

// tableSize is how many entries newPhraseTable makes for set: a row for each
// different start of a phrase, and the empty one, with an entry for each class
// of character.
func tableSize(set phraseSet) int {
	all := make([]string, len(set))
	var seen [128]bool
	classes := firstClass
	for i, p := range set {
		all[i] = p.s
		for _, b := range []byte(p.s) {
			if !seen[b] {
				seen[b] = true
				classes++
			}
		}
	}
	slices.Sort(all) // so that a phrase shares the most with the one before
	rows, last := 1, ""
	for _, s := range all {
		n := 0
		for n < len(s) && n < len(last) && s[n] == last[n] {
			n++
		}
		rows += len(s) - n
		last = s
	}
	return rows * classes
}

// rejects reports whether text, which must be ASCII to say so, holds none
// of the phrases.
func (p *phraseNeeds) rejects(text string) bool {
	if !phraseTables {
		return p.rejectsEach(text)
	}
	if len(p.tables) == 2 {
		return !eitherMayHold(p.tables[0], p.tables[1], text)
	}
	return !p.tables[0].mayHold(text)
}

// rejectsEach is rejects, looking for each phrase by itself, which takes much
// longer: it's there for tests to compare the tables with.
func (p *phraseNeeds) rejectsEach(text string) bool {
	if !isASCII(text) {
		return false // NFC could change it; leave it to the search
	}
	return !slices.ContainsFunc(p.set, func(q phrase) bool { return implies(phrase{text, false}, q) })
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

// phraseTable looks for any of a set of phrases at once, as Aho and Corasick
// showed. It goes through the text a character at a time, and its state is the
// longest start of any phrase that the text has just had: so a text takes the
// same time however many phrases there are. A character that's in no phrase, or
// isn't ASCII, is in a class of its own, and all those that make no difference
// share one, which keeps the table small.
type phraseTable struct {
	class [256]uint8
	next  []uint32 // by a state and a class: the state after, or phraseFound
}

// phraseFound is the state after a phrase, or after a character that isn't
// ASCII, which the search has to see to. Any other state is the place its row
// starts at in the table.
const phraseFound = 1<<32 - 1

// The classes of characters that aren't in any phrase.
const (
	noPhrase = iota // ASCII
	notASCII
	firstClass // that of the first character of the phrases'
)

// phraseTree is phrases as a tree: a row for each different start of one, the
// first for the empty one, with the row to go on to for each class of character,
// or 0 where no phrase goes on so, as none goes back to the first. A row is known
// by the place it starts at.
type phraseTree struct {
	class   [256]uint8
	classes int
	next    []uint32
	ends    []bool // by row: whether a phrase ends there
}

// newPhraseTree is a tree for set, with none of it added yet. The phrases are all
// to be found in any case, or all as they're written.
func newPhraseTree(set phraseSet) *phraseTree {
	t := &phraseTree{classes: firstClass, ends: []bool{false}}
	for b := 128; b < 256; b++ {
		t.class[b] = notASCII
	}
	letters := 0
	for _, p := range set {
		letters += len(p.s)
		for i := range len(p.s) {
			if b := p.s[i]; t.class[b] == noPhrase {
				t.class[b] = uint8(t.classes)
				t.classes++
			}
		}
	}
	if len(set) > 0 && set[0].fold {
		for b := byte('A'); b <= 'Z'; b++ {
			t.class[b] = t.class[lowerASCII(b)]
		}
	}
	t.next = make([]uint32, t.classes, min(t.classes*(letters+1), maxTable+t.classes)) // or less, where they start alike
	return t
}

// add adds a phrase.
func (t *phraseTree) add(s string) {
	at := 0
	for i := range len(s) {
		c := int(t.class[s[i]])
		if t.next[at+c] == 0 {
			t.next[at+c] = uint32(len(t.next))
			t.next = append(t.next, make([]uint32, t.classes)...)
			t.ends = append(t.ends, false)
		}
		at = int(t.next[at+c])
	}
	t.ends[at/t.classes] = true
}

// holds reports whether s holds a phrase that's been added.
func (t *phraseTree) holds(s string) bool {
	for i := range len(s) {
		at := 0
		for j := i; j < len(s); j++ {
			if at = int(t.next[at+int(t.class[s[j]])]); at == 0 {
				break
			}
			if t.ends[at/t.classes] {
				return true
			}
		}
	}
	return false
}

// newPhraseTable is a table for set, whose phrases are all to be found in any
// case, or all as they're written.
func newPhraseTable(set phraseSet) *phraseTable {
	tree := newPhraseTree(set)
	tree.next = make([]uint32, tree.classes, tableSize(set)) // no more than it needs, as it's kept
	for _, p := range set {
		tree.add(p.s)
	}
	t := &phraseTable{class: tree.class, next: tree.next}
	classes, ends := tree.classes, tree.ends

	// Then each row, the shorter starts first, has its gaps filled from that of
	// the longest start of a phrase that ends it, its back, which is shorter.
	back := make([]int, len(ends))
	rows := []int{0}
	for i := 0; i < len(rows); i++ {
		row := rows[i]
		from := back[row/classes]
		for c := range classes {
			to := int(t.next[row+c])
			switch {
			case c == notASCII:
				t.next[row+c] = phraseFound
			case to == 0:
				t.next[row+c] = t.next[from+c] // the root's own gaps go to the root
			default:
				if row != 0 {
					back[to/classes] = int(t.next[from+c])
				}
				if ends[to/classes] || back[to/classes] == phraseFound {
					t.next[row+c] = phraseFound // so nothing goes on to it
				} else {
					rows = append(rows, to)
				}
			}
		}
	}
	return t
}

// mayHold reports whether text holds a phrase, or a character that isn't ASCII.
func (t *phraseTable) mayHold(text string) bool {
	state := uint32(0)
	for i := 0; i < len(text); i++ {
		state = t.next[int(state)+int(t.class[text[i]])]
		if state == phraseFound {
			return true
		}
	}
	return false
}

// eitherMayHold is mayHold for two tables, in one pass over the text, which
// takes the processor little longer than one table does.
func eitherMayHold(t, u *phraseTable, text string) bool {
	a, b := uint32(0), uint32(0)
	for i := 0; i < len(text); i++ {
		a = t.next[int(a)+int(t.class[text[i]])]
		b = u.next[int(b)+int(u.class[text[i]])]
		if a == phraseFound || b == phraseFound {
			return true
		}
	}
	return false
}
