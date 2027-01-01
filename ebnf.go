package grammar

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// EBNF returns the grammar's rules in EBNF, the notation of the W3C's
// specifications, such as XML's, for reading, reviewing or documenting a
// grammar, or for a tool that draws railroad diagrams from it:
//
//	TOP   ::= money ( "-" money )?
//	money ::= "£" digit+ "k"?
//	digit ::= [0-9] /* and others beyond ASCII: \d */
//
// TOP comes first, then each rule in the order it's first used, those from
// roles, parents and Raku's built-in rules included, and then any that TOP
// doesn't lead to. A word list is printed as its phrases, up to 20 of them,
// and so is a pattern list.
//
// EBNF says less than a grammar does: which texts may match, but not which
// way is tried first, nor what's never given back. What it can't say at all
// is in a comment where it comes, as the grammar would write it, such as
// /* <!before \d> */ or /* $<quote> */, so a text the rules here allow may
// still not match. The spaces a rule takes between its parts, <.ws>, are
// left out, and a comment on the rule says so.
//
// Raku has nothing like it.
func (g *Grammar) EBNF() string {
	p := g.ebnf(false)
	width := 0
	for _, l := range p.lines {
		if n := utf8.RuneCountInString(l[0]); n <= 20 {
			width = max(width, n)
		}
	}
	var b strings.Builder
	what := "grammar "
	if g.role {
		what = "role "
	}
	fmt.Fprintf(&b, "/* %s: which texts may match, but not which way is tried first */\n", comment(what+g.name))
	for _, l := range p.lines {
		line := strings.TrimRight(fmt.Sprintf("%-*s ::= %s", width, l[0], l[1]), " ")
		if utf8.RuneCountInString(line) > ebnfWidth {
			line = fold(line, strings.Repeat(" ", max(width, utf8.RuneCountInString(l[0]))+3))
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// ebnf writes the grammar's rules, in order, as EBNF and a diagram have them.
// For a diagram, the comments that are parts of the grammar are marked.
func (g *Grammar) ebnf(diagram bool) *ebnf {
	p := &ebnf{g: g, names: map[string]string{}, taken: map[string]bool{}, diagram: diagram}
	var rules []*rule
	for _, name := range g.ruleNames() {
		rules = append(rules, g.lookup(name))
	}
	// Those of the built-in rules are printed only if they're used.
	rules = slices.DeleteFunc(rules, func(r *rule) bool { return builtins.rules[r.name] == r })
	slices.SortStableFunc(rules, func(a, b *rule) int {
		return cmp.Or(-compareBool(a.name == "TOP", b.name == "TOP"), cmp.Compare(g.declared(a.name), g.declared(b.name)))
	})
	// Names are given out here, so that no list or class takes a rule's, and
	// first to the rules that keep their own, so that no other rule does.
	for _, keeps := range []bool{true, false} {
		for _, r := range rules {
			if (readableName(r.name) == r.name) == keeps {
				p.name(r.name)
			}
		}
	}
	for _, r := range rules {
		p.use(r.name)
		for len(p.todo) > 0 {
			next := p.todo[0]
			p.todo = p.todo[1:]
			p.lines = append(p.lines, [2]string{next.name, next.body()})
		}
	}
	p.lines = append(p.lines, p.classes...)
	return p
}

// fold breaks a line before any | outside brackets that would take it past
// ebnfWidth, starting the next with indent.
func fold(line, indent string) string {
	var lines []string
	start, last := 0, 0 // where this line starts, and the last place to break it
	depth := 0
	room := ebnfWidth // on this line: the first has its indent already
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '"', '\'':
			i += 1 + strings.IndexByte(line[i+1:], line[i])
		case '[':
			i += strings.IndexByte(line[i:], ']')
		case '/':
			i += strings.Index(line[i:], "*/") + 1
		case '(':
			depth++
		case ')':
			depth--
		case '|':
			if depth == 0 {
				if last > start && utf8.RuneCountInString(line[start:i]) > room {
					lines = append(lines, strings.TrimRight(line[start:last], " "))
					start, room = last, ebnfWidth-len(indent)
				}
				last = i
			}
		}
	}
	if last > start && utf8.RuneCountInString(line[start:]) > room {
		lines = append(lines, strings.TrimRight(line[start:last], " "))
		start = last
	}
	return strings.Join(append(lines, line[start:]), "\n"+indent)
}

// compareBool is 1 if only a is true, -1 if only b is, and 0 otherwise.
func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// declared is when the rule called name was, to put rules in order: a
// proto's, as the grammar sees it, is made afresh, so it's its own.
func (g *Grammar) declared(name string) uint64 {
	for _, gg := range g.mro {
		if r, ok := gg.rules[name]; ok {
			return r.seq
		}
	}
	return 0
}

// ebnf writes a grammar's rules as EBNF.
type ebnf struct {
	g       *Grammar
	names   map[string]string // what each rule, list or class is called, by its key
	taken   map[string]bool   // the names given
	todo    []production
	queued  []string
	lines   [][2]string // each name, and what it's defined as
	classes [][2]string // the same for character classes, which come last
	spaces  bool        // the rule being written calls <.ws>
	ci      bool        // under :i
	diagram bool        // written to be drawn: see part
}

type production struct {
	name string
	body func() string
}

// The most phrases of a list to print, and ranges of a character class.
const (
	ebnfPhrases = 20
	ebnfRanges  = 12
	ebnfWidth   = 80 // the longest line, before its alternatives are put on lines of their own
)

// How tightly what's written holds together, for where it needs brackets.
const (
	adverbedLast = iota // a | /* :i */ b
	adverbed            // /* :i */ a, which goes on to the end of its brackets
	loosest             // a | b
	joined              // a b
	repeated            // a*
	single              // a, or ( a b )
)

// name is what the rule called key is called in EBNF: itself, but for a
// proto's variant, period:sym<hour>, which is period.hour.
func (p *ebnf) name(key string) string {
	if name, ok := p.names[key]; ok {
		return name
	}
	base, sym, variant := splitSym(key)
	if !variant {
		base = key
	}
	name := readableName(base)
	if variant {
		name += "." + nameOf(sym)
	}
	return p.call(key, name)
}

// readableName is a rule's or a list's name as EBNF can have it. Raku has don't as
// a name, and EBNF doesn't, and Go code can give any text.
func readableName(s string) string {
	s = strings.ReplaceAll(s, "'", "-")
	if ebnfNames.MatchString(s) {
		return s
	}
	if s = nameOf(s); !ebnfNames.MatchString(s) {
		s = "_" + s
	}
	return s
}

// ebnfNames are the names that FromEBNF reads.
var ebnfNames = regexp.MustCompile(`^[\pL_][\pL\p{Mn}\p{Nd}_]*([.-][\pL\p{Mn}\p{Nd}_]+)*$`)

// call gives key the name wanted, or that with a number after it if it's
// taken.
func (p *ebnf) call(key, name string) string {
	free := name
	for i := 2; p.taken[free]; i++ {
		free = name + "-" + strconv.Itoa(i)
	}
	p.taken[free] = true
	p.names[key] = free
	return free
}

// nameOf makes a name of s: its letters and digits, with a hyphen for
// whatever is between them.
func nameOf(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !isASCIIDigit(r) })
	if len(words) == 0 {
		return "other"
	}
	return strings.Join(words, "-")
}

// use is the name of the rule called name, which is written too, if it
// hasn't been.
func (p *ebnf) use(name string) string {
	return p.define("rule "+name, p.name(name), func() string { return p.rule(name) })
}

// define has body written once, under name, and returns name.
func (p *ebnf) define(key, name string, body func() string) string {
	if !slices.Contains(p.queued, key) {
		p.queued = append(p.queued, key)
		p.todo = append(p.todo, production{name, body})
	}
	return name
}

// rule is what the rule called name is defined as.
func (p *ebnf) rule(name string) string {
	r := p.g.lookup(name)
	if r == nil { // only a role, or a grammar Check would refuse, calls one
		return p.part("not in the grammar: " + name)
	}
	s := p.body(func() string {
		if r.proto {
			var names []string
			for _, v := range r.variants {
				names = append(names, p.use(v.name))
			}
			if len(names) == 0 {
				return p.part("a proto with no variants")
			}
			return strings.Join(names, " | ")
		}
		if w, ok := r.body.(words); ok {
			return p.phrases(w.l) // the rule is the list, so it needs no name of its own
		}
		s, _ := p.write(r.body)
		return s
	})
	if len(r.params) > 0 {
		s = join(note("("+paramText(r.params)+")"), s)
	}
	return s
}

// body is what write writes for a production of its own, with a comment if
// it left out any spaces. It comes first, as at the end it would look like
// the last alternative's.
func (p *ebnf) body(write func() string) string {
	p.spaces, p.ci = false, false
	s := write()
	if p.spaces {
		s = join(note("spaces allowed between the parts: <.ws>"), s)
	}
	return s
}

// join puts parts together with spaces, leaving out the empty ones.
func join(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " ")
}

func brackets(s string) string {
	if s == "" {
		return "( )"
	}
	return "( " + s + " )"
}

// comment is s as a comment can hold it, with nothing in it that starts or
// ends one.
func comment(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "/*", "/ *"), "*/", "* /") // in turn, for /*/
}

func note(s string) string { return "/* " + comment(s) + " */" }

// partMark is at either end of what part writes for a diagram: a byte that no
// text has, so that nothing in a grammar can be taken for it.
const partMark = "\xff"

// part is a comment that's a part of the grammar which EBNF can't say, such as
// <!before \d>, and not one that explains. A diagram has it on its track, so
// it's marked for one, and takes as much room as the comment would, as repeat
// goes by the length. Written with note instead, it would be beside the rule's
// name, where nobody would see that the rule has it.
func (p *ebnf) part(s string) string {
	if p.diagram {
		return "    " + partMark + strings.ReplaceAll(s, partMark, "?") + partMark
	}
	return note(s)
}

// write is n in EBNF, and how tightly it holds together.
func (p *ebnf) write(n Node) (string, int) {
	switch n := n.(type) {
	case lit:
		if len(n.rs) == 0 {
			return p.part("''"), joined
		}
		return quoteEBNF(n.rs)
	case class:
		return p.class(n)
	case words:
		return p.define("list "+n.l.name+fmt.Sprintf(" %p", n.l), p.listName(fmt.Sprintf("%p", n.l), n.l.name),
			func() string { return p.phrases(n.l) }), single
	case patterns:
		return p.define("list "+n.l.name+fmt.Sprintf(" %p", n.l), p.listName(fmt.Sprintf("%p", n.l), n.l.name),
			func() string { return p.body(func() string { return p.patterns(n.l) }) }), single
	case *call:
		return p.called(n)
	case seq:
		return p.sequence(n)
	case *goal:
		return p.sequence(n.seq())
	case *alt, first:
		branches := children(n)
		if len(branches) == 1 {
			return p.write(branches[0])
		}
		return p.choice(branches)
	case conj:
		s, level := p.write(n[0])
		if level <= loosest {
			s = brackets(s)
		}
		for _, c := range n[1:] {
			s = join(s, p.part("& "+rakuAtom(c)))
		}
		return s, joined
	case *Quant:
		return p.repeat(n)
	case *group, *named, commit:
		return p.write(children(n)[0])
	case *mode:
		if n.ci == nil || *n.ci == p.ci {
			return p.write(n.inner)
		}
		was := p.ci
		p.ci = *n.ci
		s, level := p.write(n.inner)
		p.ci = was
		if level == loosest || level == adverbedLast {
			s = brackets(s)
		}
		adverb := ":i"
		if !*n.ci {
			adverb = ":!i"
		}
		return join(p.part(adverb), s), adverbed
	}
	// An anchor, a lookaround, a backreference, a variable, a code assertion
	// or a regex.
	return p.part(rakuText(n)), joined
}

// choice writes nodes as alternatives.
func (p *ebnf) choice(nodes []Node) (string, int) {
	var branches []string
	var levels []int
	for _, c := range nodes {
		s, l := p.write(c)
		branches, levels = append(branches, s), append(levels, l)
	}
	// An adverb mustn't seem to go on to the next, unless that opens with its own.
	// Going backwards, as brackets round one are what the one before it meets.
	for i := len(branches) - 2; i >= 0; i-- {
		next := branches[i+1]
		if levels[i] <= adverbed && !strings.HasPrefix(next, p.part(":i")) && !strings.HasPrefix(next, p.part(":!i")) {
			branches[i] = brackets(branches[i])
		}
	}
	level := loosest
	if len(levels) > 0 && levels[len(levels)-1] <= adverbed {
		level = adverbedLast
	}
	return strings.Join(branches, " | "), level
}

// sequence writes nodes one after another.
func (p *ebnf) sequence(nodes []Node) (string, int) {
	var parts []string
	level := single
	for _, c := range nodes {
		s, l := p.write(c)
		if s == "" {
			continue
		}
		if level == adverbed { // there's more after it, so it needs brackets of its own
			parts[len(parts)-1] = brackets(parts[len(parts)-1])
		}
		if l == loosest || l == adverbedLast {
			s, l = brackets(s), single
		}
		parts = append(parts, s)
		level = l
	}
	if len(parts) != 1 && level != adverbed {
		level = joined
	}
	return join(parts...), level
}

// called writes a call to a rule.
func (p *ebnf) called(n *call) (string, int) {
	if n.name == "ws" {
		p.spaces = true
		if r := p.g.lookup("ws"); r != nil && traced(r) {
			p.use("ws") // the grammar's own, so what it takes needs saying
		}
		return "", single
	}
	if r := p.g.lookup(n.name); r != nil && !traced(r) {
		if c, ok := r.body.(class); ok {
			return p.class(c) // a built-in rule, such as <digit>, which is \d
		}
	}
	name := p.use(n.name)
	if len(n.args) > 0 {
		return name + " " + p.part(argText(n.args)), joined
	}
	return name, single
}

// repeat writes a quantified node. EBNF has ?, * and +, so a small number of
// times is written out, and a comment says how many a larger one is.
func (p *ebnf) repeat(n *Quant) (string, int) {
	item, level := p.write(n.item)
	if item == "" { // only <.ws>
		if n.sep == nil || n.max == 1 && !n.trailing || n.max == 0 {
			return "", single
		}
		sep, level := p.write(n.sep) // which still comes between the spaces
		if sep == "" {
			return "", single
		}
		if level != single {
			sep = brackets(sep)
		}
		return sep + "* " + p.part(rakuCount(n)), joined
	}
	if level != single {
		item = brackets(item)
	}
	count := p.part(rakuCount(n))
	if n.max == 0 {
		return p.part(rakuText(n)), joined
	}
	if n.sep != nil && (n.max != 1 || n.trailing) {
		sep, level := p.write(n.sep)
		if level <= loosest {
			sep, level = brackets(sep), single
		}
		s, whole := item, single
		if n.max != 1 {
			s, whole = item+" ( "+join(sep, item)+" )*", joined
		}
		if n.min > 1 || n.max > 1 {
			s += " " + count
		}
		if n.min == 0 {
			if whole != single {
				s = brackets(s)
			}
			s, whole = s+"?", repeated
		}
		if n.trailing && sep != "" { // which can come alone
			if level != single {
				sep = brackets(sep)
			}
			s, whole = s+" "+sep+"?", joined
		}
		return s, whole
	}
	switch {
	case n.min == 0 && n.max == 1:
		return item + "?", repeated
	case n.min == 0 && n.max < 0:
		return item + "*", repeated
	case n.min == 1 && n.max < 0:
		return item + "+", repeated
	case n.min == 1 && n.max == 1:
		return item, single
	}
	if most := max(n.min, n.max); most <= 4 && utf8.RuneCountInString(item) <= 12 {
		parts := slices.Repeat([]string{item}, n.min)
		if n.max < 0 {
			parts[len(parts)-1] += "+"
		}
		for range n.max - n.min {
			parts = append(parts, item+"?")
		}
		return join(parts...), joined
	}
	sign := "+"
	if n.min == 0 {
		sign = "*"
	}
	return item + sign + " " + count, joined
}

// quoteEBNF writes rs as quoted text. A string has no escapes, so one with
// both kinds of quote in it is written in pieces, and a character that
// can't be seen by its number.
func quoteEBNF(rs []rune) (string, int) {
	if len(rs) == 0 {
		return note("''"), joined
	}
	var parts []string
	for len(rs) > 0 {
		if unseen(rs[0]) {
			parts = append(parts, fmt.Sprintf("#x%X", rs[0]))
			rs = rs[1:]
			continue
		}
		quote := '"'
		if rs[0] == '"' {
			quote = '\''
		}
		n := slices.IndexFunc(rs, func(r rune) bool { return r == quote || unseen(r) })
		if n < 0 {
			n = len(rs)
		}
		if quote == '"' && n < len(rs) && rs[n] == '"' {
			// 'say "yes"' is better whole, if it has no ' in it.
			if m := slices.IndexFunc(rs, func(r rune) bool { return r == '\'' || unseen(r) }); m < 0 || m > n {
				quote, n = '\'', m
				if m < 0 {
					n = len(rs)
				}
			}
		}
		parts = append(parts, string(quote)+string(rs[:n])+string(quote))
		rs = rs[n:]
	}
	if len(parts) == 1 {
		return parts[0], single
	}
	return strings.Join(parts, " "), joined
}

// unseen reports whether r is a character that wouldn't be seen, or would
// be taken for a space.
func unseen(r rune) bool { return r != ' ' && !unicode.IsGraphic(r) || r != ' ' && unicode.IsSpace(r) }

// listName is the name for a list's phrases: the list's own.
func (p *ebnf) listName(key, name string) string {
	if given, ok := p.names["list "+key]; ok {
		return given
	}
	return p.call("list "+key, readableName(name))
}

// phrases writes a word list as its phrases, and says how else it matches
// them.
func (p *ebnf) phrases(l *WordList) string {
	all := l.Phrases()
	var also []string
	if more := len(all) - ebnfPhrases; more > 0 {
		also = append(also, fmt.Sprintf("and %d more in @%s", more, l.name))
		all = all[:ebnfPhrases]
	}
	for _, option := range []struct {
		on   bool
		says string
	}{
		{l.fold, "in any case"}, {l.fold && l.acro, "acronyms as written"}, {l.loose, "with any spacing"},
		{l.joined, "with or without the spacing"}, {l.plural, "plurals too"},
		{len(l.forms) > 0, "other forms too"}, {l.whole, "whole words only"},
	} {
		if option.on {
			also = append(also, option.says)
		}
	}
	if len(all) == 0 {
		return p.part("@" + l.name + " has no phrases")
	}
	var out []string
	for _, phrase := range all {
		s, _ := quoteEBNF([]rune(phrase))
		out = append(out, s)
	}
	s := strings.Join(out, " | ")
	if len(also) > 0 {
		s += " " + note(strings.Join(also, ", "))
	}
	return s
}

func (p *ebnf) patterns(l *PatternList) string {
	if len(l.nodes) == 0 {
		return p.part("<@" + l.name + "> has no patterns")
	}
	s, _ := p.choice(l.nodes[:min(len(l.nodes), ebnfPhrases)])
	if more := len(l.nodes) - ebnfPhrases; more > 0 {
		s += " " + note(fmt.Sprintf("and %d more in <@%s>", more, l.name))
	}
	return s
}

// Character classes.

// classNames are the names of classes that have a short one in Raku.
var classNames = map[string]string{
	`\d`: "digit", `\D`: "non-digit", `\w`: "word", `\W`: "non-word", `\s`: "space", `\S`: "non-space",
	`\n`: "newline", `\N`: "non-newline", `\h`: "horizontal-space", `\H`: "non-horizontal-space", `\v`: "vertical-space", `\V`: "non-vertical-space",
	`any character`: "any", `.`: "any",
}

// namedRanges are the ranges of the classes in classNames that have been
// printed, as nearly every grammar has some and they never change.
var namedRanges sync.Map

type classRanges struct {
	ranges [][2]rune
	less   bool
}

// class writes a character class as its ranges. One with many, or that
// Raku has a name for, has a rule of its own, after the grammar's.
//
// A class is a test of one character, so its ranges are found by asking it
// about each, which works for any, however it's written, and takes a few
// milliseconds.
func (p *ebnf) class(n class) (string, int) {
	name := classNames[n.desc]
	key := "class " + n.desc
	if name != "" || strings.HasPrefix(n.desc, "<") {
		if given, ok := p.names[key]; ok {
			return given, single
		}
	}
	var ranges [][2]rune
	var less bool
	if known, ok := namedRanges.Load(n.desc); ok {
		ranges, less = known.(classRanges).ranges, known.(classRanges).less
	} else {
		ranges, less = rangesOf(n.in)
		if name != "" {
			namedRanges.Store(n.desc, classRanges{ranges, less})
		}
	}
	if n.takesCRLF() && name == "" && len(ranges) <= ebnfRanges {
		return brackets("#xD #xA | " + setOf(ranges, less)), single
	}
	if name == "" && len(ranges) <= ebnfRanges {
		if len(ranges) == 0 {
			if less {
				return p.class(AnyChar.(class))
			}
			return p.part(n.desc + ", which matches nothing"), joined
		}
		return setOf(ranges, less), single
	}
	if name == "" {
		if name = "class"; !strings.ContainsAny(n.desc, "[+-!") && strings.HasPrefix(n.desc, "<") {
			name = nameOf(n.desc) // <:Lu>, or <punct>
		}
	}
	name = p.call(key, name)
	if classNames[n.desc] == "" && !strings.HasPrefix(n.desc, "<") {
		delete(p.names, key) // Class's all have the same desc, so each has a rule
	}
	body := classBody(n.desc, ranges, less)
	if n.takesCRLF() {
		body = "#xD #xA | " + body
	}
	p.classes = append(p.classes, [2]string{name, body})
	return name, single
}

// classBody is what a class with a rule of its own is defined as: its ASCII
// characters, if it has any others, and what it is in Raku.
func classBody(desc string, ranges [][2]rune, less bool) string {
	if desc == AnyChar.(class).desc {
		return "[#x0-#x10FFFF] " + note(".")
	}
	if len(ranges) <= ebnfRanges {
		return setOf(ranges, less) + " " + note(desc)
	}
	var ascii [][2]rune
	for _, r := range ranges {
		if r[0] <= unicode.MaxASCII {
			ascii = append(ascii, [2]rune{r[0], min(r[1], unicode.MaxASCII)})
		}
	}
	says := "and others beyond ASCII: "
	if less {
		says = "less others beyond ASCII: "
	}
	if len(ascii) == 0 {
		ascii = ranges[:4]
		says = strings.Replace(says, " beyond ASCII", "", 1)
	}
	return setOf(ascii, less) + " " + note(says+desc)
}

// rangesOf is the characters in takes, as ranges in order, or, with less
// true, those it doesn't take, if it takes most of them. The surrogates,
// which no text has, count as whichever keeps a range whole.
func rangesOf(in func(rune) bool) (ranges [][2]rune, less bool) {
	var yes, no [][2]rune
	var took int
	was := &no
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if r == 0xD800 {
			r = 0xE000
			(*was)[len(*was)-1][1] = r - 1
		}
		is := &no
		if in(r) {
			is = &yes
			took++
		}
		if is != was || len(*is) == 0 {
			*is = append(*is, [2]rune{r, r})
			was = is
		} else {
			(*is)[len(*is)-1][1] = r
		}
	}
	for _, ranges := range [][][2]rune{yes, no} {
		for i := range ranges {
			if ranges[i][1] == 0xDFFF { // it isn't a character, so nothing can end at it
				ranges[i][1] = 0xD7FF
			}
		}
	}
	if took > unicode.MaxRune/2 {
		return no, true
	}
	return yes, false
}

// ruleNumber reports whether a set would be read as the number that
// specifications give a rule, [12] or [12a]: digits, then word characters.
// FromEBNF's digits and word characters are any script's, as Raku's are.
func ruleNumber(set string) bool {
	in := strings.TrimSuffix(strings.TrimPrefix(set, "["), "]")
	rest := strings.TrimLeftFunc(in, isDigit)
	return rest != in && strings.TrimLeftFunc(rest, isWord) == ""
}

// setOf writes ranges in square brackets.
func setOf(ranges [][2]rune, less bool) string {
	s := writeRanges(ranges, less, false)
	if ruleNumber(s) {
		s = writeRanges(ranges, less, true)
	}
	return s
}

// writeRanges writes ranges in square brackets, their digits by number too
// if digits is true.
func writeRanges(ranges [][2]rune, less, digits bool) string {
	coded := func(r rune) bool {
		return digits && isDigit(r) || r <= ' ' || unseen(r) || strings.ContainsRune("[]^-#\\", r) || unicode.Is(unicode.M, r)
	}
	char := func(r rune, code bool) string {
		if code {
			return fmt.Sprintf("#x%X", r)
		}
		return string(r)
	}
	var b strings.Builder
	b.WriteByte('[')
	if less {
		b.WriteByte('^')
	}
	// The numbers go last, as a letter after one would be read as part of it.
	// The notation has no range from a character to a number.
	for _, code := range []bool{false, true} {
		for _, r := range ranges {
			if code != (coded(r[0]) || coded(r[1])) {
				continue
			}
			b.WriteString(char(r[0], code))
			if r[1] > r[0] {
				if r[1] > r[0]+1 {
					b.WriteByte('-')
				}
				b.WriteString(char(r[1], code))
			}
		}
	}
	b.WriteByte(']')
	return b.String()
}

// Raku syntax, for the comments.

func argText(args []val) string {
	var out []string
	for _, a := range args {
		out = append(out, a.String())
	}
	return "(" + strings.Join(out, ", ") + ")"
}

func paramText(params []param) string {
	var out []string
	for _, q := range params {
		s := "$" + q.name
		if q.def != nil {
			s += " = " + q.def.String()
		} else if q.optional {
			s += "?"
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

// rakuCount is n's quantifier: +, ** 2..5 % ','.
func rakuCount(n *Quant) string {
	var s, frugal string
	if n.frugal {
		frugal = "?"
	} else if n.gives {
		frugal = "!"
	}
	switch {
	case n.counted && n.max < 0:
		s = fmt.Sprintf(" **%s %d..*", frugal, n.min)
	case n.counted && n.min == n.max:
		s = fmt.Sprintf(" **%s %d", frugal, n.min)
	case n.counted:
		s = fmt.Sprintf(" **%s %d..%d", frugal, n.min, n.max)
	case n.min == 0 && n.max == 1:
		s = "?" + frugal
	case n.min == 0 && n.max < 0:
		s = "*" + frugal
	default:
		s = "+" + frugal
	}
	if n.sep != nil {
		s += " %"
		if n.trailing {
			s += "%"
		}
		s += " " + rakuAtom(n.sep)
	}
	return strings.TrimPrefix(s, " ")
}

// rakuAtom is n in Raku syntax, in brackets unless it's one atom.
func rakuAtom(n Node) string {
	switch n := n.(type) {
	case lit, class, words, patterns, re, *call, symText, *look, *code, *textOf, backref, *group, anchor:
		return rakuText(n)
	case *mode:
		if n.ci == nil && n.ratchet == nil {
			return rakuAtom(n.inner)
		}
	case seq:
		if len(n) == 1 {
			return rakuAtom(n[0])
		}
	}
	return "[ " + rakuText(n) + " ]"
}

// rakuText is n in Raku syntax.
func rakuText(n Node) string {
	list := func(sep string, atom func(Node) string) string {
		var out []string
		for _, c := range children(n) {
			out = append(out, atom(c))
		}
		return strings.Join(out, sep)
	}
	switch n := n.(type) {
	case lit:
		return rakuLit(n.rs)
	case class:
		if n.desc == AnyChar.(class).desc {
			return "."
		}
		return n.desc
	case anchor:
		return [...]string{aStart: "^", aEnd: "$", aLineStart: "^^", aLineEnd: "$$", aWordStart: "<<", aWordEnd: ">>",
			aNotWithinWord: "<!ww>", aBlock: "{}"}[n]
	case *call:
		name := n.name
		if !n.capture {
			name = "." + name
		}
		if len(n.aliases) > 0 {
			name = n.aliases[0] + "=" + name
		}
		if len(n.args) > 0 {
			name += argText(n.args)
		}
		name = "<" + name + ">"
		for i, alias := range n.aliases[min(1, len(n.aliases)):] {
			if i > 0 {
				name = "[ " + name + " ]" // no more than two can be written
			}
			name = "$<" + alias + ">=" + name
		}
		return name
	case *look:
		if inner, ok := n.inner.(seq); ok && len(inner) == 0 {
			return map[bool]string{false: "<?>", true: "<!>"}[n.neg]
		}
		sign, way := "?", "before "
		if n.neg {
			sign = "!"
		}
		if n.behind {
			way = "after "
		}
		if c, ok := n.inner.(*call); ok && n.rule {
			return "<" + sign + strings.TrimPrefix(rakuText(c), "<.")
		}
		return "<" + sign + way + rakuText(n.inner) + ">"
	case seq:
		return list(" ", func(c Node) string {
			switch c.(type) {
			case *Quant, commit, *named, *myVar:
				return rakuText(c)
			}
			return rakuAtom(c)
		})
	case *goal:
		return rakuAtom(n.open) + " ~ " + rakuAtom(n.close) + " " + rakuAtom(n.inner)
	case conj, *alt, first:
		var b strings.Builder
		branches := children(n)
		for i, c := range branches {
			if i > 0 {
				b.WriteString([...]string{" || ", " | ", " & "}[choiceKind(n)])
			}
			// An adverb would go on to the next, unless that has the same, and
			// what's looser would take it in.
			goesOn := adverbAtEnd(c) && slices.ContainsFunc(branches[i+1:], func(later Node) bool {
				m, ok := c.(*mode)
				return !ok || adverbAtEnd(m.inner) || adverbs(later) != adverbs(c)
			})
			if goesOn || choiceKind(c) < choiceKind(n) {
				b.WriteString("[ " + rakuText(c) + " ]")
			} else {
				b.WriteString(rakuText(c))
			}
		}
		return b.String()
	case *Quant:
		count := rakuCount(n)
		if strings.HasPrefix(count, "**") {
			count = " " + count
		}
		item := rakuAtom(n.item)
		switch n.item.(type) {
		case *call, *group:
			if n.trailing && strings.HasPrefix(item, "$<") {
				item = "[ " + item + " ]" // or, with %%, the name is for all of the text
			}
		}
		return item + count
	case *group:
		s := "( " + rakuText(n.inner) + " )"
		if n.name != "" {
			s = "$<" + n.name + ">=" + s
		}
		return s
	case *named:
		if s, ok := n.inner.(seq); ok && len(s) == 1 { // one ( … ) or <p>, whose brackets matter; see quantified
			return "$<" + n.name + ">=[ " + rakuText(s) + " ]"
		}
		return "$<" + n.name + ">=" + rakuAtom(n.inner)
	case commit:
		if _, ok := n.inner.(*Quant); ok {
			return rakuText(n.inner) + ":"
		}
		return rakuAtom(n.inner) + ":"
	case *mode:
		return adverbs(n) + rakuText(n.inner)
	}
	return describe(n, false) // a list, a regex, a backreference, a variable, a code assertion or :my
}

// choiceKind is how tightly what's in n holds together, as Raku has it: 0 for
// ||, 1 for |, 2 for &, and 3 for anything else.
func choiceKind(n Node) int {
	switch n := n.(type) {
	case first:
		return 0
	case *alt:
		return 1
	case conj:
		return 2
	case *mode: // brackets don't show round what an adverb is over
		return choiceKind(n.inner)
	}
	return 3
}

// adverbs are those that rakuText writes n with, if it's what they're over.
func adverbs(n Node) string {
	m, ok := n.(*mode)
	if !ok {
		return ""
	}
	var s string
	if m.ci != nil {
		s += map[bool]string{true: ":i ", false: ":!i "}[*m.ci]
	}
	if m.ratchet != nil {
		s += map[bool]string{true: ":r ", false: ":!r "}[*m.ratchet]
	}
	return s
}

// adverbAtEnd reports whether rakuText leaves an adverb in force after n.
func adverbAtEnd(n Node) bool {
	switch n := n.(type) {
	case *mode:
		return adverbs(n) != "" || adverbAtEnd(n.inner)
	case conj, *alt, first:
		c := children(n)
		return len(c) > 0 && adverbAtEnd(c[len(c)-1])
	}
	return false
}

// rakuLit is text in quotes: single ones, or, for a character that can't be
// seen, double ones with it escaped.
func rakuLit(rs []rune) string {
	if slices.ContainsFunc(rs, unseen) {
		return rakuQuote(rs)
	}
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(string(rs)) + "'"
}
