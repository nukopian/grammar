package grammar

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// WordList is a list of words and phrases, each with a canonical value: the
// synonyms "Software Developer" and "SWE" can both mean "Software
// Engineer". A grammar matches it with Words, or @name in Raku syntax,
// and a rule whose whole body is a word list has the canonical value of
// what it matched as its made value. So does a rule whose only part that
// matches text of its own is one list, beside lookarounds, anchors and the
// whitespace of a rule, as in token pattern { @patterns <!before ':'> }.
//
// Build a list fully before parsing with it; it isn't safe to change while
// a parse is using it. To refresh a list, build a new one and a grammar
// that uses it.
type WordList struct {
	added int // how many phrases have been, to know which came first

	name   string
	fold   bool
	loose  bool
	joined bool
	whole  bool
	plural bool
	acro   bool                           // ExactAcronyms
	mapped bool                           // MapOnly
	forms  []func(phrase string) []string // Forms, each one given
	root   *trie
	values map[string][]string // a normalised phrase's canonical values, in the order added

	// The same, with case folded, for matching under :i.
	rootFold   *trie
	valuesFold map[string][]string

	// made are the keys of values that only Plurals or Forms made, and
	// madeFold the same for valuesFold, so Phrases, Len and Ambiguous can leave them out,
	// and a phrase added as itself can take one over.
	made, madeFold map[string]bool

	// canonicals are the canonical values, each once, in the order a
	// phrase first meant them, for Canonicals; isCanonical holds the same.
	canonicals  []string
	isCanonical map[string]bool
}

func (l *WordList) useName() string { return l.name }

type trie struct {
	next map[rune]*trie
	end  bool
	at   int    // at an end, when its phrase was added, counting from 1; see inOrder
	key  string // at an end, the phrase as stored, to find its values

	// spacing are the nodes after a space, hyphen, dash or underscore, the
	// ones JoinedSpacing may skip to, kept apart so the search doesn't
	// have to look through next for them.
	spacing []*trie
}

// ListOption changes how a WordList matches.
type ListOption func(*WordList)

// FoldCase matches a list's phrases ignoring case, wherever it's used.
// Without it, a list ignores case only under :i, as in Raku.
func FoldCase() ListOption { return func(l *WordList) { l.fold = true } }

// LooseSpacing matches any run of spaces, hyphens, dashes and underscores
// in the text with any such run in a phrase, so "front-end" in the list
// matches "front end" and "front – end" in the text.
func LooseSpacing() ListOption { return func(l *WordList) { l.loose = true } }

// JoinedSpacing lets the text leave out the spacing in a phrase, so "on
// site" in the list matches "onsite" too, and "front-end" matches
// "frontend". Job postings write the same term run together, hyphenated and
// spaced, and without this a list must spell out every form.
//
// It works one way only: write the spaced form in the list. A phrase
// written "onsite" can't match "on site", as there's no telling where a
// space would go. Each space, hyphen, dash or underscore in a phrase may be
// left out, and each separately: "full stack web developer" matches
// "fullstack web developer" and "fullstackwebdeveloper". With LooseSpacing
// as well, the text can have any spacing between the words, or none.
//
// A phrase with a long run of spacing, without LooseSpacing, can be
// matched or skipped a character at a time, which can take a while; the
// search counts against StepLimit, as backtracking does.
//
// Run together, two words can make a different word: "pen is" would match
// "penis". A phrase in the list as written wins over a joined reading of
// another, so add the joined word too where it means something else.
func JoinedSpacing() ListOption { return func(l *WordList) { l.joined = true } }

// Plurals lets each phrase match its plural too, as postings write "Care
// Assistants" for a list's "Care Assistant": the canonical value is the
// same. Without it, a list must spell out both forms, or use a stem such
// as "opportunit" that matches neither word whole.
//
// Only the last word changes ("sales assistants", not "saleses
// assistants"), by the regular English rules: -es after s, x, z, ch and
// sh ("coaches"), -ies for a y after a consonant ("secretaries"), and -s
// otherwise ("engineers", "days"). The ending is lower case, as for
// acronyms ("PMs"); with FoldCase, case doesn't matter anyway. A phrase
// that doesn't end with a letter, such as "level 2" or "c++", has no
// plural. Irregular plurals ("people", "analyses") are ordinary synonyms:
// add them.
//
// The plurals are made, not added: Phrases, Len and Ambiguous show only
// what was added, while Canonical and matching know the plurals. A phrase
// added as itself beats a plural made from another, whichever came first,
// so with "new" and "news" both in the list, "news" means news.
func Plurals() ListOption { return func(l *WordList) { l.plural = true } }

// Forms lets each phrase match its other forms too, which the function
// gives: with one that gives "visits" and "visiting" for "visit", a list
// with "visit" matches all three, and the canonical value is the same. The
// rules are the caller's, so they can be for any language, or any kind of
// word; grammar has none of its own but Plurals.
//
// The function is given each phrase as it's added, whole: in NFC, with
// single spaces, and its case as written, whatever the list's other
// options. It returns the phrase's other forms, whole too, or nil if it has
// none; stray spaces in them don't matter. A form no text will have does no
// harm, so its rules can be simple.
//
// Forms can be given more than once, and with Plurals. Each is given only
// the phrase as added, never a form another made, so a function that wants
// a form's plural returns it.
//
// The forms are made, not added, as plurals are: Phrases, Len and
// Ambiguous show only what was added, while Canonical and matching know the
// forms. A phrase added as itself beats a form of another, whichever came
// first, and a form that two phrases share means both.
func Forms(forms func(phrase string) []string) ListOption {
	return func(l *WordList) { l.forms = append(l.forms, forms) }
}

// WholeWords matches a phrase only where it isn't part of a longer word:
// "java" doesn't match the start of "JavaScript", nor "lead" the start of
// "leadership". It's << @list >> without having to write the boundaries,
// except that a phrase beginning or ending with punctuation, such as "c++",
// can end where punctuation does. The longest phrase that fits still wins.
//
// Digits are word characters, as in Raku, so "pa" in "£45000pa" isn't a
// whole word: the 0 before it makes it part of one. Where a phrase may
// follow a figure directly, as a unit of pay does, leave this off and
// check only the end, with <!before \w> after the list.
func WholeWords() ListOption { return func(l *WordList) { l.whole = true } }

// ExactAcronyms keeps a list's acronyms in capitals where it otherwise
// ignores case (FoldCase, or :i): "IT" in the list doesn't match "it" in
// the text, though "computing" matches "Computing". An acronym is a word
// of two or more capitals, perhaps with a plural s ("NHS", "PMs"); the
// rest of a phrase still ignores case, so "NHS trust" matches "NHS Trust"
// but not "nhs trust". Without FoldCase or :i, case matters anyway.
func ExactAcronyms() ListOption { return func(l *WordList) { l.acro = true } }

// MapOnly makes a rule written phrases => values add the phrases meaning
// the values, as AddAs does, without making the values phrases too. Use it
// for a value that names something else in the text: with "legal notice,
// the legal bit => legal", a heading "Legal Notice" means legal, but
// "Legal Secretary" doesn't. Rules without =>, and Add and AddAs, are
// unchanged, and Canonicals still lists the values in the rules' order.
//
// Without it, as in Elasticsearch, where a text left as written still
// matches, each value is a phrase too.
func MapOnly() ListOption { return func(l *WordList) { l.mapped = true } }

// NewWordList returns an empty list called name, which is how Raku syntax
// refers to it: @name.
func NewWordList(name string, opts ...ListOption) *WordList {
	l := &WordList{name: name, root: &trie{}, values: map[string][]string{},
		rootFold: &trie{}, valuesFold: map[string][]string{}, made: map[string]bool{}, madeFold: map[string]bool{},
		isCanonical: map[string]bool{}}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

// Name returns the list's name.
func (l *WordList) Name() string { return l.name }

// Len returns how many distinct phrases the list holds, not counting
// those that Plurals and Forms made.
func (l *WordList) Len() int { return len(l.values) - len(l.made) }

// Add adds canonical and each of synonyms to the list, all meaning
// canonical. A phrase added for two canonical values means both; see
// Ambiguous. Empty phrases are skipped.
func (l *WordList) Add(canonical string, synonyms ...string) *WordList {
	return l.AddAs(canonical, append([]string{canonical}, synonyms...)...)
}

// AddAs adds each of phrases to the list, all meaning value, without adding
// value itself as a phrase. Use it when the value is a code or an ID rather
// than words, such as an occupation code: AddAs("2134", "Software engineer")
// matches "Software engineer" but not "2134". Empty phrases are skipped.
func (l *WordList) AddAs(value string, phrases ...string) *WordList {
	for _, phrase := range phrases {
		key := l.normalise(phrase)
		if key == "" {
			continue
		}
		if !l.isCanonical[value] {
			l.isCanonical[value] = true
			l.canonicals = append(l.canonicals, value)
		}
		l.addKey(key, value, false)
		if plural := pluralOf(key); l.plural && plural != "" {
			l.addKey(plural, value, true)
		}
		if written := tidy(phrase); written != "" {
			for _, forms := range l.forms {
				for _, form := range forms(written) {
					if form = l.normalise(tidy(form)); form != "" {
						l.addKey(form, value, true)
					}
				}
			}
		}
	}
	return l
}

// tidy is phrase as a function given to Forms sees it, and as the forms it
// returns are read: in NFC, with single spaces and none at the ends.
func tidy(phrase string) string { return strings.Join(strings.Fields(nfc(phrase)), " ") }

// addKey adds key, meaning canonical, to the list, and its case-folded
// form to the folded trie. A made plural or form doesn't replace a phrase
// added as itself, and a phrase added as itself replaces a made one. It
// counts as a change to the grammars, so that what's worked out from the
// list before, as a search's starts are, is worked out again.
func (l *WordList) addKey(key, canonical string, made bool) {
	defer generation.Add(1)
	l.added++
	add := func(root *trie, values map[string][]string, madeKeys map[string]bool, key string) {
		_, exists := values[key]
		switch {
		case made && exists && !madeKeys[key]:
			return
		case made:
			madeKeys[key] = true
		case madeKeys[key]:
			delete(values, key)
			delete(madeKeys, key)
		}
		insert(root, values, key, canonical, root == l.rootFold, l.added)
	}
	add(l.root, l.values, l.made, key)
	add(l.rootFold, l.valuesFold, l.madeFold, l.folded(key))
}

// folded is key as the folded trie's values hold it: foldKey's, in NFC
// again, since folding can leave a phrase out of NFC (see foldStep).
func (l *WordList) folded(key string) string { return nfc(l.foldKey(key)) }

// foldStep follows r from t in the folded trie, which holds each character
// decomposed. Case folds a character at a time, and a capital can have no
// precomposed form where its lower case does: Y and a ring is two
// characters, and in lower case they're ẙ, one. Decomposed, both are y and
// a ring, so a phrase is the same however it's spelt, as Raku's fc has it.
// Below U+00C0 nothing decomposes, so ASCII and Latin-1 text takes one
// step, as before, inlined where it's called.
func foldStep(t *trie, r rune) *trie {
	if r < 0xC0 {
		return t.next[r]
	}
	return foldSteps(t, r)
}

// foldSteps is foldStep for a character from U+00C0 on.
func foldSteps(t *trie, r rune) *trie {
	var b [utf8.UTFMax]byte
	d := norm.NFD.Properties(b[:utf8.EncodeRune(b[:], r)]).Decomposition()
	if d == nil {
		return t.next[r]
	}
	for len(d) > 0 && t != nil {
		r, n := utf8.DecodeRune(d)
		t, d = t.next[r], d[n:]
	}
	return t
}

// foldPath is key as the folded trie's path spells it: each character
// decomposed, as foldStep reads them.
func foldPath(key string) []rune {
	var path []rune
	for _, r := range key {
		var b [utf8.UTFMax]byte
		if d := norm.NFD.Properties(b[:utf8.EncodeRune(b[:], r)]).Decomposition(); r >= 0xC0 && d != nil {
			path = append(path, []rune(string(d))...)
		} else {
			path = append(path, r)
		}
	}
	return path
}

// foldKey is key as the folded trie holds it: lower case, but for
// ExactAcronyms, its acronyms as they are.
func (l *WordList) foldKey(key string) string {
	if !l.acro {
		return strings.ToLower(key)
	}
	var b strings.Builder
	word := func(w string) {
		if isAcronym(w) {
			b.WriteString(w)
		} else {
			b.WriteString(strings.ToLower(w))
		}
	}
	start := -1
	for i, r := range key {
		switch letterOrDigit := unicode.IsLetter(r) || unicode.IsDigit(r); {
		case letterOrDigit && start < 0:
			start = i
		case !letterOrDigit && start >= 0:
			word(key[start:i])
			start = -1
			b.WriteRune(r)
		case !letterOrDigit:
			b.WriteRune(r)
		}
	}
	if start >= 0 {
		word(key[start:])
	}
	return b.String()
}

// isAcronym reports whether w is a word of two or more capitals, perhaps
// with a plural s: "IT", "NHS", "PMs".
func isAcronym(w string) bool {
	w = strings.TrimSuffix(w, "s")
	letters := 0
	for _, r := range w {
		switch {
		case unicode.IsLower(r):
			return false
		case unicode.IsLetter(r):
			letters++
		}
	}
	return letters >= 2 && utf8.RuneCountInString(w) >= 2
}

// pluralOf returns phrase with its last word made plural by the regular
// English rules, or "" if it doesn't end with a letter.
func pluralOf(phrase string) string {
	rs := []rune(phrase)
	n := len(rs)
	if n == 0 || !unicode.IsLetter(rs[n-1]) {
		return ""
	}
	lower := strings.ToLower(phrase)
	switch {
	case strings.HasSuffix(lower, "s") || strings.HasSuffix(lower, "x") || strings.HasSuffix(lower, "z") ||
		strings.HasSuffix(lower, "ch") || strings.HasSuffix(lower, "sh"):
		return phrase + "es"
	case n >= 2 && unicode.ToLower(rs[n-1]) == 'y' && unicode.IsLetter(rs[n-2]) &&
		!strings.ContainsRune("aeiou", unicode.ToLower(rs[n-2])):
		return string(rs[:n-1]) + "ies"
	}
	return phrase + "s"
}

func insert(root *trie, values map[string][]string, key, canonical string, fold bool, at int) {
	if !slices.Contains(values[key], canonical) {
		values[key] = append(values[key], canonical)
	}
	path := []rune(key)
	if fold {
		path = foldPath(key)
	}
	t := root
	for _, r := range path {
		if t.next == nil {
			t.next = map[rune]*trie{}
		}
		if t.next[r] == nil {
			t.next[r] = &trie{}
			if isListSpace(r) {
				t.spacing = append(t.spacing, t.next[r])
			}
		}
		t = t.next[r]
	}
	t.end, t.key = true, key
	if t.at == 0 {
		t.at = at
	}
}

// AddRule adds one synonym rule in the format Elasticsearch and Solr use:
//
//	i-pod, i pod => ipod      each phrase on the left means ipod
//	ipod, i-pod, i pod        all mean the first, ipod
//	pm => product manager, project manager
//	                          pm means both; see Ambiguous
//
// Each value on the right of => is a phrase too, meaning itself, unless the
// list has MapOnly. Commas and => may be escaped with a backslash. Blank
// rules and rules starting with # are ignored.
func (l *WordList) AddRule(rule string) error {
	rule = strings.TrimSpace(rule)
	if rule == "" || strings.HasPrefix(rule, "#") {
		return nil
	}
	sides := splitRule(rule, "=>")
	switch len(sides) {
	case 1:
		phrases := phrasesOf(sides[0])
		l.Add(phrases[0], phrases[1:]...)
	case 2:
		lhs, rhs := phrasesOf(sides[0]), phrasesOf(sides[1])
		if len(rhs) == 1 && rhs[0] == "" {
			return fmt.Errorf("grammar: synonym rule %q has nothing after =>", rule)
		}
		if l.mapped && !slices.ContainsFunc(lhs, func(p string) bool { return p != "" }) {
			return fmt.Errorf("grammar: synonym rule %q has nothing before =>, so with MapOnly it would add nothing", rule)
		}
		for _, canonical := range rhs {
			if l.mapped {
				l.AddAs(canonical, lhs...)
			} else {
				l.Add(canonical, lhs...)
			}
		}
	default:
		return fmt.Errorf("grammar: synonym rule %q has more than one =>", rule)
	}
	return nil
}

// AddRules adds each line of rules as a rule, as AddRule does, and reports
// the first bad one. A line ending with a comma carries on onto the next,
// so a long rule can be wrapped:
//
//	annum, year, yr, pa,
//	    per annum, p.a.
func (l *WordList) AddRules(rules string) error {
	var rule strings.Builder
	for line := range strings.Lines(rules) {
		line = strings.TrimSpace(line)
		rule.WriteString(line)
		if strings.HasSuffix(line, ",") && !strings.HasSuffix(line, `\,`) {
			rule.WriteString(" ")
			continue
		}
		if err := l.AddRule(rule.String()); err != nil {
			return err
		}
		rule.Reset()
	}
	return l.AddRule(rule.String())
}

// WordLists makes a word list of each set of synonym rules in lists, named by
// its key and read as AddRules reads them, with opts for every list. The
// result goes straight to Compile:
//
//	uses, err := grammar.WordLists(map[string]string{
//	    "units":  "Year, annum, pa\nWeek, wk",
//	    "levels": "Senior, snr, sr",
//	}, grammar.FoldCase())
//	g, err := grammar.Compile(src, uses...)
func WordLists(lists map[string]string, opts ...ListOption) ([]Use, error) {
	var uses []Use
	for _, name := range slices.Sorted(maps.Keys(lists)) {
		l := NewWordList(name, opts...)
		if err := l.AddRules(lists[name]); err != nil {
			return nil, fmt.Errorf("word list %s: %w", name, err)
		}
		uses = append(uses, l)
	}
	return uses, nil
}

// splitRule splits s at each sep that isn't escaped with a backslash,
// keeping the escapes for phrasesOf.
func splitRule(s, sep string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); {
		switch {
		case s[i] == '\\' && i+1 < len(s):
			i += 2
		case strings.HasPrefix(s[i:], sep):
			parts = append(parts, s[start:i])
			i += len(sep)
			start = i
		default:
			i++
		}
	}
	return append(parts, s[start:])
}

// phrasesOf splits one side of a rule into its phrases, unescaped and
// trimmed.
func phrasesOf(side string) []string {
	parts := splitRule(side, ",")
	for i, p := range parts {
		var b strings.Builder
		for j := 0; j < len(p); j++ {
			if p[j] == '\\' && j+1 < len(p) {
				j++
			}
			b.WriteByte(p[j])
		}
		parts[i] = strings.TrimSpace(b.String())
	}
	return parts
}

// Canonical returns what phrase means: its canonical values, in the order
// they were added, or nil if it isn't in the list. A phrase that's only in
// the list ignoring case, as :i matches, means what its other case does.
//
// With JoinedSpacing, a phrase written without the spacing of one in the
// list means what that one does: "onsite" means what "on site" does. With
// ExactAcronyms, a word in capitals means what the list's word does unless
// the list's is an acronym: "BANKING" means what "banking" does, but "it"
// isn't "IT".
func (l *WordList) Canonical(phrase string) []string {
	key := l.normalise(phrase)
	if v, ok := l.values[key]; ok {
		return slices.Clone(v)
	}
	if v, ok := l.valuesFold[l.folded(key)]; ok || !l.joined && !l.acro {
		return slices.Clone(v)
	}
	// Else walk the trie, as matching does: past spacing the phrase leaves
	// out (JoinedSpacing), or with its words in capitals that aren't the
	// list's acronyms ("BANKING" for "banking", with ExactAcronyms), which
	// foldKey kept in capitals as if they were.
	// The second time, the phrase is as written, as the text is when it's
	// matched: folding it first loses the capitals of "NHSTrust".
	written := nfc(phrase)
	if l.loose {
		written = strings.Join(strings.FieldsFunc(written, isListSpace), " ")
	}
	for _, fold := range []bool{false, true} {
		in := []rune(key)
		if fold {
			in = []rune(written)
		}
		if end, t := l.longest(in, 0, len(in), fold, nil); end == len(in) {
			return slices.Clone(l.valuesIn(fold)[t.key])
		}
	}
	return nil
}

func (l *WordList) valuesIn(fold bool) map[string][]string {
	if fold {
		return l.valuesFold
	}
	return l.values
}

// Ambiguous returns the phrases that mean more than one thing, with what
// each means. A match of one of them has the first as its made value.
func (l *WordList) Ambiguous() map[string][]string {
	out := map[string][]string{}
	for k, v := range l.values {
		if len(v) > 1 && !l.made[k] {
			out[k] = slices.Clone(v)
		}
	}
	return out
}

// Canonicals returns the list's canonical values, each once, in the order
// they were first added: by Add, AddAs, AddRule or AddRules, so a rules
// file's order is kept, as data. A value no phrase means, as from AddAs
// with none, isn't one.
func (l *WordList) Canonicals() []string { return slices.Clone(l.canonicals) }

// Phrases returns the list's phrases, normalised, in sorted order, without
// those that Plurals and Forms made.
func (l *WordList) Phrases() []string {
	var out []string
	for k := range l.values {
		if !l.made[k] {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

func isListSpace(r rune) bool {
	return unicode.IsSpace(r) || r == '-' || r == '_' || unicode.Is(unicode.Pd, r)
}

// normalise is how the list stores phrase, and how it reads text it
// matched: with case folded and runs of spacing collapsed, if the list says
// so.
func (l *WordList) normalise(phrase string) string {
	phrase = nfc(phrase)
	if l.fold {
		phrase = l.folded(phrase)
	}
	if l.loose {
		phrase = strings.Join(strings.FieldsFunc(phrase, isListSpace), " ")
	}
	return phrase
}

type words struct {
	l    *WordList
	span bool // it keeps where it matched, under listSpan; see wordsIn
	last bool // the last thing in a lookbehind; see markLast

	// inOrder is whether it's written straight after a ||, where Raku takes the
	// first phrase that matches, in the order the list has them, and not the longest.
	inOrder bool
}

// Words matches the longest phrase in l, as @name does. Like Raku's, it's
// one atom: it never gives back part of what it matched, even in a regex.
// Only in a lookbehind, as After makes, does it try its shorter phrases too.
func Words(l *WordList) Node { return words{l: l} }

// width is the least and most text the list can match, in characters, for
// a lookbehind to narrow its starts by: up to its longest phrase, plurals
// and forms included (folded text is no longer than the decomposed path it
// follows, and JoinedSpacing only shortens), but no limit with
// LooseSpacing, where any run of spacing matches a space. The least is
// taken as none, which is always safe.
func (l *WordList) width() (lo, hi int) {
	if l.loose {
		return 0, -1
	}
	for k := range l.values {
		hi = max(hi, utf8.RuneCountInString(k))
	}
	for k := range l.valuesFold {
		hi = max(hi, len(foldPath(k))) // no character of text is shorter than its path
	}
	return 0, hi
}

func (n words) match(st *state, pos int, c *capList, e env, k cont) bool {
	if n.span {
		then := k
		k = func(p int, cc *capList) bool {
			return then(p, &capList{listSpan, &mnode{from: pos, to: p}, cc})
		}
	}
	var end int
	if n.inOrder {
		end = n.firstEnd(st, pos, e.ci)
	} else if f := &st.listed; f.list == n.l && f.pos == pos && f.ci == e.ci {
		end, f.list = f.end, nil // found while putting the branches in order
	} else {
		end = n.end(st, pos, st.end, e.ci)
	}
	if end < 0 {
		st.fail(pos, n, e)
		return false
	}
	if !st.behind || e.ratchet == ratchetOn || n.last {
		return k(end, c) // last, a shorter phrase wouldn't reach the place either
	}
	// In a lookbehind, a shorter phrase will do: any way to end there does.
	before := st.vars
	for {
		if k(end, c) {
			return true
		}
		st.vars = before
		if end == pos {
			return false
		}
		st.tick()
		if end = n.end(st, pos, end-1, e.ci); end < 0 {
			return false
		}
	}
}

// firstEnd is where the phrase that was added to the list first ends, of those
// that match at pos, or -1.
func (n words) firstEnd(st *state, pos int, ci bool) int {
	best, at := -1, 0
	if n.l.whole && midWord(st.in, pos) {
		return -1
	}
	for stop := st.end; stop >= pos; {
		end, t := n.l.longest(st.in, pos, stop, n.l.fold || ci, st)
		if end < 0 {
			break
		}
		if best < 0 || t.at < at {
			best, at = end, t.at
		}
		stop = end - 1
	}
	return best
}

// end is where the longest phrase starting at pos, and going no further than
// stop, ends, or -1.
func (n words) end(st *state, pos, stop int, ci bool) int {
	in, l := st.in, n.l
	fold := l.fold || ci
	if l.joined || l.acro && fold {
		// The search that branches: past spacing the text leaves out, or
		// to an acronym's capitals as well as to lower case.
		end := -1
		if !(l.whole && midWord(in, pos)) {
			end, _ = l.longest(in, pos, stop, fold, st)
		}
		return end
	}
	t, i, end := l.root, pos, -1
	if fold {
		t = l.rootFold
	}
	if l.whole && midWord(in, pos) {
		return -1
	}
	for t != nil {
		if t.end && !(l.whole && midWord(in, i)) {
			end = i
		}
		if i >= stop {
			break
		}
		r, width := in[i], 1
		if l.loose && isListSpace(r) {
			for i+width < stop && isListSpace(in[i+width]) {
				width++
			}
			r = ' '
		}
		if fold {
			t = foldStep(t, unicode.ToLower(r))
		} else {
			t = t.next[r]
		}
		i += width
	}
	return end
}

// longest returns where the longest phrase starting at in[pos], and going no
// further than stop, ends, and the trie node it ends at, or -1 and nil. It's
// the loop in words.match, searching every way through the trie, as JoinedSpacing lets a phrase's
// spacing be skipped. (Canonical looks a phrase up as written before
// calling it, which is how an exact phrase beats a joined reading of
// another.)
//
// Each spacing character can be matched or skipped, so a run of n of them
// has 2ⁿ ways through. A node reached at a position always leads to the
// same ends, so the search remembers where it's been, and does no more work
// than nodes × positions. It only starts remembering at the first skip:
// until then there's one way through, as without JoinedSpacing.
//
// That's still a lot for a phrase with a long run of spacing, which can be
// matched or skipped a character at a time, so in a match each place the
// search visits is a step, counted against StepLimit. Canonical passes no
// state: it reads text that has already matched, which searched as far.
func (l *WordList) longest(in []rune, pos, stop int, fold bool, st *state) (int, *trie) {
	root := l.root
	if fold {
		root = l.rootFold
	}
	type place struct {
		t *trie
		i int
	}
	end, at := -1, (*trie)(nil)
	var seen map[place]bool
	var walk func(t *trie, i int)
	walk = func(t *trie, i int) {
		if seen != nil {
			if seen[place{t, i}] {
				return
			}
			seen[place{t, i}] = true
		}
		if st != nil {
			st.tick()
		}
		if t.end && i > end && !(l.whole && midWord(in, i)) {
			end, at = i, t
		}
		if i < stop {
			r, width := in[i], 1
			if l.loose && isListSpace(r) {
				for i+width < stop && isListSpace(in[i+width]) {
					width++
				}
				r = ' '
			}
			var next *trie
			if fold {
				lower := unicode.ToLower(r)
				if l.acro && lower != r {
					if next := foldStep(t, r); next != nil {
						walk(next, i+width) // an acronym's capital, as written
					}
				}
				next = foldStep(t, lower)
			} else {
				next = t.next[r]
			}
			if next != nil {
				walk(next, i+width)
			}
		}
		if !l.joined {
			return // it's only an acronym's capitals that branch
		}
		for _, next := range t.spacing {
			if seen == nil {
				seen = map[place]bool{}
			}
			walk(next, i) // the text leaves this spacing out
		}
	}
	walk(root, pos)
	return end, at
}

// midWord reports whether position at is inside a word: between two word
// characters, where WholeWords won't start or end a phrase.
func midWord(in []rune, at int) bool {
	return at > 0 && at < len(in) && isWord(in[at-1]) && isWord(in[at])
}

// wordsIn returns the list a rule body or named capture has its made
// value from, if any, and the body to match. A body that is the list, as
// wordsBody finds it, is matched as it is, and what it matched is looked
// up. So is one whose only part that matches text of its own is one list,
// beside lookarounds, anchors and the <.ws> of :sigspace, as in
// @patterns <!before ':'>; but there what the rest matched isn't the
// list's, so the list is marked to keep where it matched, under listSpan,
// and only that is looked up. If it isn't there, the list was left out, as
// @patterns? can be, and there's no value.
func wordsIn(n Node) (l *WordList, body Node, marked bool) {
	if l := wordsBody(n); l != nil {
		return l, n, false
	}
	var mark func(Node) Node // nil: n isn't such a body
	mark = func(n Node) Node {
		switch n := n.(type) {
		case seq:
			out := make(seq, len(n))
			for i, kid := range n {
				if out[i] = mark(kid); out[i] == nil {
					return nil
				}
			}
			return out
		case *mode:
			inner := mark(n.inner)
			if inner == nil {
				return nil
			}
			m := *n
			m.inner = inner
			return &m
		case commit:
			if inner := mark(n.inner); inner != nil {
				return commit{inner}
			}
			return nil
		case *Quant:
			if n.max != 1 || n.trailing {
				return nil // what it matched isn't one phrase, or not only that
			}
			q := *n
			if q.item = mark(n.item); q.item == nil {
				return nil
			}
			return &q
		case words:
			if l != nil {
				return nil
			}
			l = n.l
			return words{l: n.l, span: true, inOrder: n.inOrder}
		case *look, anchor, *code, *myVar:
			return n
		case *call:
			if n.name == "ws" && !n.capture && len(n.aliases) == 0 {
				return n
			}
		}
		return nil
	}
	if body := mark(n); body != nil && l != nil {
		return l, body, true
	}
	return nil, n, false
}

// listSpan keys where a list marked by wordsIn matched, kept with the
// captures but never shown as one. Raku syntax can't name a capture so.
const listSpan = "\x00list"

// hasSpan reports whether a list marked by wordsIn matched, by the captures there.
func hasSpan(c *capList) bool {
	for ; c != nil; c = c.next {
		if c.key == listSpan {
			return true
		}
	}
	return false
}

// wordsBody returns the list a rule body or named capture is, if it's
// nothing else: the list itself, under an adverb, or quantified, as in
// $<level>=@levels?. What matched is looked up in the list, so it has a
// canonical value only when it's one of the list's phrases.
func wordsBody(n Node) *WordList {
	for {
		switch b := n.(type) {
		case words:
			return b.l
		case *mode:
			n = b.inner
		case *Quant:
			n = b.item
		case commit:
			n = b.inner
		default:
			return nil
		}
	}
}
