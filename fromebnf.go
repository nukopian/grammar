package grammar

import (
	"fmt"
	"iter"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/nukopian/scalar"
)

// FromEBNF writes the source of a grammar called name from rules in EBNF,
// the notation of the W3C's specifications, such as XML's. It's a place to
// start for someone who knows EBNF: read it, edit it, and Compile it.
//
//	src, err := grammar.FromEBNF("Pay", `
//	    money ::= "£" [0-9]+ ("." [0-9]+)?
//	`)
//
// gives, after a few lines of comments,
//
//	grammar Pay {
//	    regex TOP { <money> }
//
//	    regex money { '£' <[0..9]>+ [ '.' <[0..9]>+ ]? }
//	}
//
// The first rule is where a parse starts, so TOP calls it. Each rule is a
// regex, which tries every way of matching, as EBNF means it. Change one to
// a token, which is quicker, if it never needs to give back what it has
// matched, or to a rule, if spaces may come between its parts.
//
// A comment in the source says what had to change, such as a name that Raku
// can't have or a rule that starts with itself, and what couldn't be carried
// over. The numbers and the notes in square brackets that specifications
// have, [4] and [VC: Unique], are taken too.
//
// It returns an error for text that isn't in the notation, and for a rule
// defined twice. A rule that's used and not defined is left for Compile to
// refuse, as is one that gets back to itself through another before it
// matches anything.
func FromEBNF(name, ebnf string) (string, error) {
	if !grammarName.MatchString(name) {
		return "", fmt.Errorf("grammar: %q can't name a grammar: use letters, digits and _, such as Pay", name)
	}
	rules, err := readW3C(ebnf)
	if err != nil {
		return "", fmt.Errorf("grammar: reading EBNF: %w", err)
	}
	w := &ebnfSource{rules: rules, names: map[string]string{}, defined: map[string]*ebnfRule{}}
	for i, r := range rules {
		if w.defined[r.name] != nil {
			return "", fmt.Errorf("grammar: reading EBNF: %s is defined twice", r.name)
		}
		w.defined[r.name] = &rules[i]
	}
	return w.source(name), nil
}

var grammarName = regexp.MustCompile(`^[\pL_][\pL\p{Nd}_]*$`)

// What EBNF says, whichever notation it's in. A reader for a notation makes
// these, and ebnfSource writes them as Raku, knowing nothing of how they
// were written: a new notation needs only a reader.
type (
	ebnfRule struct {
		name  string
		body  ebnfNode
		notes []string // the comments that go with it
	}

	// ebnfNode is one of the types below.
	ebnfNode interface{}

	ebnfText []rune     // these characters
	ebnfName string     // what the rule of this name matches
	ebnfSeq  []ebnfNode // each in turn
	ebnfAlt  []ebnfNode // any one of these
	ebnfSet  struct {   // one character in ranges, or, with not, one that isn't
		ranges [][2]rune
		not    bool
	}
	ebnfRepeat struct { // item from min to max times, or with no end if max < 0
		item     ebnfNode
		min, max int
	}
	ebnfLess struct{ item, less ebnfNode } // what item matches and less doesn't
	ebnfLink string                        // what's defined at this address
)

// Reading the W3C's notation.

// w3cEBNF is the notation, as https://www.w3.org/TR/xml/#sec-notation has it.
var w3cEBNF = sync.OnceValue(func() *Grammar {
	return MustCompile(`grammar EBNF {
    token TOP        { <.gap> <production>+ }
    token production { <start> <choice> }
    token start      { <.label>? <.gap> <name> <.gap> '::=' <.gap> }
    token label      { '[' \d+ \w* ']' }
    token choice     { <sequence>+ % [ '|' <.gap> ] }
    token sequence   { [ <!start> <term> ]* }
    token term       { <item> [ '-' <.gap> <less=.item> ]? }
    token item       { [ <name> | <string> | <code> | <link> || <set> | '(' <.gap> <choice> ')' ] $<count>=[ <[?*+]>* ] <.gap> }
    token name       { <+alpha> [ \w | <[.\-]> <?before \w> ]* }
    token string     { '"' $<text>=[ <-["]>* ] '"' | "'" $<text>=[ <-[']>* ] "'" }
    token code       { '#x' $<hex>=[ <[0..9 A..F a..f]>+ ] }
    token link       { '[' $<url>=[ 'http' s? '://' <-[\]]>+ ] ']' }
    token set        { '[' $<not>=[ '^'? ] <range>+ ']' }
    token range      { <first=.char> [ '-' <last=.char> ]? }
    token char       { <code> || <-[\]]> }
    token gap        { [ \s | <.comment> | <.note> ]* }
    token comment    { '/*' [ <!before '*/'> . ]* '*/' }
    token note       { '[' \s* [:i vc | wfc | nsc ] \s* ':' <-[\]]>* ']' }
}`)
})

// w3cPieces finds the comments in some EBNF, by going past whatever could
// have a /* in it that isn't one.
var w3cPieces = regexp.MustCompile(`(?is)"[^"]*"|'[^']*'|/\*(.*?)\*/|\[\s*((?:vc|wfc|nsc)\s*:[^\]]*)\]|\[[^\]]*\]`)

// readW3C reads rules in the W3C's notation.
func readW3C(text string) ([]ebnfRule, error) {
	text = nfc(text) // as the parse reads it, so that its positions are the text's
	m, err := w3cEBNF().ParseErr(text)
	if err != nil {
		return nil, err
	}
	var rules []ebnfRule
	productions := m.At("production").AV()
	// What's before the first rule goes with it, and so does a comment on a
	// line of its own before any other.
	before := string([]rune(text)[:productions.Get(0).At("from").Int()])
	notes, more := w3cNotes(before)
	notes = append(notes, more...)
	for _, p := range productions.All() {
		body, err := w3cChoice(p.At("choice"))
		if err != nil {
			return nil, fmt.Errorf("in %s: %w", p.At("start.name.~").Str(), err)
		}
		own, next := w3cNotes(p.At("~").Str())
		rules = append(rules, ebnfRule{p.At("start.name.~").Str(), body, append(notes, own...)})
		notes = next
	}
	last := &rules[len(rules)-1]
	last.notes = append(last.notes, notes...)
	return rules, nil
}

// w3cNotes are the comments in the text of a rule, and those after it, on
// lines of their own, which go with the next.
func w3cNotes(text string) (own, next []string) {
	end := len(strings.TrimRightFunc(w3cPieces.ReplaceAllStringFunc(text, func(s string) string {
		if m := w3cPieces.FindStringSubmatch(s); m[1] != "" || m[2] != "" {
			return strings.Repeat(" ", len(s))
		}
		return s
	}), unicode.IsSpace))
	for _, at := range w3cPieces.FindAllStringSubmatchIndex(text, -1) {
		switch {
		case at[4] >= 0: // [VC: …] is about the rule it follows
			own = append(own, text[at[4]:at[5]])
		case at[2] >= 0 && at[0] >= end && strings.Contains(text[end:at[0]], "\n"):
			next = append(next, text[at[2]:at[3]])
		case at[2] >= 0:
			own = append(own, text[at[2]:at[3]])
		}
	}
	return own, next
}

func w3cChoice(c *scalar.SV) (ebnfNode, error) {
	var branches ebnfAlt
	for _, s := range c.At("sequence").AV().All() {
		var parts ebnfSeq
		for _, t := range s.At("term").AV().All() {
			n, err := w3cItem(t.At("item"))
			if err != nil {
				return nil, err
			}
			if t.At("less").Defined() {
				less, err := w3cItem(t.At("less"))
				if err != nil {
					return nil, err
				}
				n = ebnfLess{n, less}
			}
			parts = append(parts, n)
		}
		branches = append(branches, oneOr(parts))
	}
	return oneOr(branches), nil
}

// oneOr is nodes, or the one node in it.
func oneOr[S ~[]ebnfNode](nodes S) ebnfNode {
	if len(nodes) == 1 {
		return nodes[0]
	}
	return nodes
}

func w3cItem(i *scalar.SV) (n ebnfNode, err error) {
	switch {
	case i.At("name").Defined():
		n = ebnfName(i.At("name.~").Str())
	case i.At("string").Defined():
		n = ebnfText([]rune(i.At("string.text.~").Str()))
	case i.At("code").Defined():
		r, err := w3cCode(i.At("code"))
		if err != nil {
			return nil, err
		}
		n = ebnfText{r}
	case i.At("link").Defined():
		n = ebnfLink(i.At("link.url.~").Str())
	case i.At("set").Defined():
		set := ebnfSet{not: i.At("set.not.~").Str() != ""}
		for _, r := range i.At("set.range").AV().All() {
			first, err := w3cChar(r.At("first"))
			if err != nil {
				return nil, err
			}
			last := first
			if r.At("last").Defined() {
				if last, err = w3cChar(r.At("last")); err != nil {
					return nil, err
				}
			}
			if last < first {
				return nil, fmt.Errorf("the range %s goes backwards", r.At("~").Str())
			}
			set.ranges = append(set.ranges, [2]rune{first, last})
		}
		n = set
	default:
		if n, err = w3cChoice(i.At("choice")); err != nil {
			return nil, err
		}
	}
	for _, count := range i.At("count.~").Str() {
		switch count {
		case '?':
			n = ebnfRepeat{n, 0, 1}
		case '*':
			n = ebnfRepeat{n, 0, -1}
		case '+':
			n = ebnfRepeat{n, 1, -1}
		}
	}
	return n, nil
}

func w3cChar(c *scalar.SV) (rune, error) {
	if c.At("code").Defined() {
		return w3cCode(c.At("code"))
	}
	return []rune(c.At("~").Str())[0], nil
}

func w3cCode(c *scalar.SV) (rune, error) {
	n, err := strconv.ParseUint(c.At("hex.~").Str(), 16, 32)
	if err != nil || n > unicode.MaxRune || !utf8.ValidRune(rune(n)) {
		return 0, fmt.Errorf("%s isn't a character", c.At("~").Str())
	}
	return rune(n), nil
}

// Writing Raku.

// ebnfSource writes the source of a grammar.
type ebnfSource struct {
	rules   []ebnfRule
	defined map[string]*ebnfRule
	names   map[string]string // what each name in the EBNF is in Raku
	notes   []string          // for the rule being written
}

// The longest line of the source, before its alternatives are put on lines
// of their own.
const ebnfSourceWidth = 80

func (w *ebnfSource) source(name string) string {
	undefined := w.nameAll()
	var b strings.Builder
	b.WriteString(`# A place to start, written from EBNF by FromEBNF, for you to edit.
#
# Each rule is a regex, which tries every way of matching, as EBNF means it.
# Make one a token, which is quicker, if it never has to give back what it
# has matched, or a rule, which is a token, if spaces may come between its
# parts. <name> keeps what it matches, and <.name> doesn't.
`)
	var missing, builtin []string
	for _, n := range undefined {
		if r := builtins.rules[w.names[n]]; r != nil {
			builtin = append(builtin, n)
		} else {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		b.WriteString("#\n# Used but not defined, so yours to add: " + strings.Join(missing, ", ") + ".\n")
	}
	if len(builtin) > 0 {
		b.WriteString("#\n# Not defined, so Raku's own: " + strings.Join(builtin, ", ") + ".\n")
	}
	fmt.Fprintf(&b, "grammar %s {\n", name)
	if w.defined["TOP"] == nil {
		fmt.Fprintf(&b, "    regex TOP { <%s> }\n", w.names[w.rules[0].name])
	}
	for i, r := range w.rules {
		w.notes = nil
		body := w.unloop(r)
		text, _ := w.write(body)
		name := w.names[r.name]
		if name != r.name {
			w.note("%s in the EBNF.", r.name)
		}
		if (i > 0 || w.defined["TOP"] == nil) && (i == 0 || len(r.notes)+len(w.notes) > 0) {
			b.WriteByte('\n')
		}
		for _, note := range slices.Concat(r.notes, w.notes) {
			// Whatever ends a line in Raku ends a comment.
			for line := range linesOf(note) {
				b.WriteString(strings.TrimRight("    # "+strings.TrimSpace(line), " ") + "\n")
			}
		}
		line := fmt.Sprintf("    regex %s { %s }", name, text)
		if alt, ok := body.(ebnfAlt); ok && utf8.RuneCountInString(line) > ebnfSourceWidth {
			line = fmt.Sprintf("    regex %s {\n%s\n    }", name, w.lines(alt))
		}
		b.WriteString(line + "\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// lines writes alternatives over as many lines as they need.
func (w *ebnfSource) lines(alt ebnfAlt) string {
	var lines []string
	line := "       "
	for i, n := range alt {
		s := w.branch(n)
		if i > 0 {
			s = "| " + s
		}
		if strings.TrimSpace(line) != "" && utf8.RuneCountInString(line+" "+s) > ebnfSourceWidth {
			lines = append(lines, line)
			line = "       "
		}
		line += " " + s
	}
	return strings.Join(append(lines, line), "\n")
}

// linesOf is the lines of a note, ended by anything that ends one in Raku.
func linesOf(note string) iter.Seq[string] {
	note = strings.ReplaceAll(strings.TrimSpace(note), "\r\n", "\n")
	return strings.Lines(strings.Map(func(r rune) rune {
		if isVSpace(r) {
			return '\n'
		}
		return r
	}, note))
}

func (w *ebnfSource) note(format string, args ...any) {
	if s := fmt.Sprintf(format, args...); !slices.Contains(w.notes, s) {
		w.notes = append(w.notes, s)
	}
}

// taken are the names that mean something else between < and >, or that a
// match has for itself.
var taken = append([]string{"sym", "before", "after"}, reserved...)

// notInName is what a name in EBNF can have and one in Raku can't: a hyphen
// comes only before a letter.
var notInName = regexp.MustCompile(`[^\pL\p{Nd}_]([^\pL_]|$)`)

// nameAll gives each name used one that Raku can have, and returns those
// that aren't defined, in order.
func (w *ebnfSource) nameAll() (undefined []string) {
	var all []string
	add := func(n string) {
		if !slices.Contains(all, n) {
			all = append(all, n)
		}
	}
	for _, r := range w.rules {
		add(r.name)
	}
	for _, r := range w.rules {
		eachEBNF(r.body, func(n ebnfNode) {
			if name, ok := n.(ebnfName); ok {
				add(string(name))
			}
		})
	}
	used := map[string]bool{"TOP": true}
	give := func(name, as string) {
		free := as
		for i := 2; used[free] && name != "TOP"; i++ {
			free = fmt.Sprintf("%s_%d", as, i)
		}
		used[free] = true
		w.names[name] = free
	}
	inRaku := func(name string) string {
		s := strings.ReplaceAll(name, ".", "-")
		for notInName.MatchString(s) {
			s = notInName.ReplaceAllString(s, "_$1")
		}
		if slices.Contains(taken, s) {
			s += "_"
		}
		return s
	}
	for _, changed := range []bool{false, true} { // so that a name that can stay does
		for _, name := range all {
			if as := inRaku(name); (as != name) == changed {
				give(name, as)
			}
		}
	}
	for _, name := range all {
		if w.defined[name] == nil {
			undefined = append(undefined, name)
		}
	}
	return undefined
}

// eachEBNF calls f with n and every node in it.
func eachEBNF(n ebnfNode, f func(ebnfNode)) {
	f(n)
	switch n := n.(type) {
	case ebnfSeq:
		for _, c := range n {
			eachEBNF(c, f)
		}
	case ebnfAlt:
		for _, c := range n {
			eachEBNF(c, f)
		}
	case ebnfRepeat:
		eachEBNF(n.item, f)
	case ebnfLess:
		eachEBNF(n.item, f)
		eachEBNF(n.less, f)
	}
}

// unloop is r's body without the alternatives that start with r itself,
// which a grammar can't have, as it would call itself for ever:
// a ::= a "+" b | b is b ( "+" b )*.
func (w *ebnfSource) unloop(r ebnfRule) ebnfNode {
	branches, ok := r.body.(ebnfAlt)
	if !ok {
		return r.body
	}
	var starts, goesOn ebnfAlt
	loops := false
	for _, b := range branches {
		s, ok := b.(ebnfSeq)
		if !ok {
			s = ebnfSeq{b}
		}
		if len(s) == 0 || s[0] != ebnfNode(ebnfName(r.name)) {
			starts = append(starts, b)
			continue
		}
		loops = true
		if len(s) > 1 { // a ::= a says nothing
			goesOn = append(goesOn, oneOr(s[1:]))
		}
	}
	if !loops || len(starts) == 0 {
		return r.body
	}
	w.note("It started with itself, which a grammar can't, so it's a repeat here.")
	if len(goesOn) == 0 {
		return oneOr(starts)
	}
	return ebnfSeq{oneOr(starts), ebnfRepeat{oneOr(goesOn), 0, -1}}
}

// write is n in Raku's syntax, and how tightly it holds together.
func (w *ebnfSource) write(n ebnfNode) (string, int) {
	switch n := n.(type) {
	case ebnfText:
		return writeText(n), single
	case ebnfName:
		return "<" + w.names[string(n)] + ">", single
	case ebnfSet:
		return writeSet(n), single
	case ebnfSeq:
		if len(n) == 0 {
			return "''", single
		}
		var parts []string
		for _, c := range n {
			s, level := w.write(c)
			if level == loosest {
				s = "[ " + s + " ]"
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, " "), joined
	case ebnfAlt:
		var parts []string
		for _, c := range n {
			parts = append(parts, w.branch(c))
		}
		return strings.Join(parts, " | "), loosest
	case ebnfRepeat:
		s := w.atom(n.item)
		switch {
		case n.min == 0 && n.max == 1:
			return s + "?", repeated
		case n.min == 0 && n.max < 0:
			return s + "*", repeated
		case n.min == 1 && n.max < 0:
			return s + "+", repeated
		case n.max < 0:
			return fmt.Sprintf("%s ** %d..*", s, n.min), repeated
		case n.min == n.max:
			return fmt.Sprintf("%s ** %d", s, n.min), repeated
		}
		return fmt.Sprintf("%s ** %d..%d", s, n.min, n.max), repeated
	case ebnfLess:
		s, level := w.write(n.item)
		less, _ := w.write(n.less)
		if w.isChar(n.item, nil) && w.isChar(n.less, nil) {
			if level == loosest {
				s = "[ " + s + " ]"
			}
			return "<!before " + less + "> " + s, joined
		}
		w.note("Not carried over: %s here shouldn't match what's wholly %s.", s, less)
		return s, level
	case ebnfLink:
		w.note("Yours to write, as it matches nothing: it's defined at %s.", string(n))
		return "<!>", joined // in brackets, it can be repeated
	}
	panic(fmt.Sprintf("grammar: no such EBNF: %T", n))
}

func (w *ebnfSource) branch(n ebnfNode) string {
	s, _ := w.write(n)
	return s
}

func (w *ebnfSource) atom(n ebnfNode) string {
	s, level := w.write(n)
	if level != single {
		s = "[ " + s + " ]"
	}
	return s
}

// isChar reports whether n always matches one character. In is the rules
// it's in already.
func (w *ebnfSource) isChar(n ebnfNode, in []ebnfName) bool {
	switch n := n.(type) {
	case ebnfText:
		return len(n) == 1
	case ebnfSet:
		return true
	case ebnfLess:
		return w.isChar(n.item, in) && w.isChar(n.less, in)
	case ebnfAlt:
		return !slices.ContainsFunc(n, func(c ebnfNode) bool { return !w.isChar(c, in) })
	case ebnfName:
		r := w.defined[string(n)]
		return r != nil && !slices.Contains(in, n) && w.isChar(r.body, append(in, n))
	}
	return false
}

// writeText writes text in quotes, with any character that couldn't be read
// by its number.
func writeText(rs []rune) string {
	if slices.ContainsFunc(rs, obscure) {
		if len(rs) == 1 {
			return fmt.Sprintf(`\x[%X]`, rs[0])
		}
		var b strings.Builder
		for _, r := range rs {
			switch {
			case obscure(r):
				fmt.Fprintf(&b, `\x[%X]`, r)
			case strings.ContainsRune(`"\$@%&{`, r):
				b.WriteString(`\` + string(r))
			default:
				b.WriteRune(r)
			}
		}
		return `"` + b.String() + `"`
	}
	return rakuLit(rs)
}

// obscure reports whether r, by itself, couldn't be seen for what it is.
func obscure(r rune) bool { return unseen(r) || unicode.Is(unicode.M, r) }

// writeSet writes a character class.
func writeSet(n ebnfSet) string {
	if !n.not && len(n.ranges) == 1 && n.ranges[0] == [2]rune{0, unicode.MaxRune} {
		return "."
	}
	var parts []string
	for _, r := range n.ranges {
		// One that NFC changes, as the source is read in it, needs its number.
		plain := func(r rune) bool {
			return isASCIIDigit(r) || unicode.Is(unicode.Latin, r) && nfc(string(r)) == string(r)
		}
		switch {
		case r[0] != r[1] && plain(r[0]) && plain(r[1]):
			parts = append(parts, string(r[0])+".."+string(r[1]))
		case r[0] != r[1]:
			parts = append(parts, fmt.Sprintf(`\x[%X]..\x[%X]`, r[0], r[1]))
		case r[0] == ' ' || obscure(r[0]):
			parts = append(parts, fmt.Sprintf(`\x[%X]`, r[0]))
		case strings.ContainsRune(`[]\-#.`, r[0]):
			parts = append(parts, `\`+string(r[0]))
		default:
			parts = append(parts, string(r[0]))
		}
	}
	set := "<[" + strings.Join(parts, " ") + "]>"
	if n.not {
		set = "<-" + set[1:]
	}
	return set
}
