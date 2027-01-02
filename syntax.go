package grammar

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Compile compiles grammars and roles written in Raku syntax, and returns
// the last one declared:
//
//	role Money {
//	    token money  { '£' \s? <amount> }
//	    ...
//	}
//	grammar Pay does Money {
//	    token TOP    { <min=money> [ <.sep> <max=money> ]? <period>? }
//	    token period { \s* <.per> \s* <unit> }
//	    token unit   { @units }
//	    ...
//	}
//
// The source can refer by name to what's declared earlier in it, and to
// uses: grammars to extend (is), roles to compose (does), and word lists to
// match (@units). The syntax is a subset of Raku's; the reference,
// docs/REFERENCE.md, lists what's in it.
func Compile(src string, uses ...Use) (g *Grammar, err error) {
	p := &parser{src: []rune(nfc(src)), grammars: map[string]*Grammar{}, lists: map[string]*WordList{},
		patterns: map[string]*PatternList{}, checks: map[string]*assertion{}}
	for _, u := range uses {
		switch u := u.(type) {
		case interface{ ordinary() *Grammar }: // a grammar, declared native or not
			g := u.ordinary()
			p.grammars[g.name] = g
		case *WordList:
			p.lists[u.name] = u
		case *PatternList:
			p.patterns[u.name] = u
		case *assertion:
			p.checks[u.name] = u
		}
	}
	defer func() {
		if r := recover(); r != nil {
			pe, ok := r.(parseError)
			if !ok {
				panic(r)
			}
			g, err = nil, pe
		}
	}()
	for {
		g = p.declaration()
		if err := g.Check(); err != nil {
			return nil, err
		}
		p.grammars[g.name] = g
		p.ws()
		if p.eof() {
			return g, nil
		}
	}
}

// MustCompile is Compile, panicking if src doesn't compile. Use it for
// grammars in the program, in package-level variables, so that a bad one
// fails as soon as the program starts.
func MustCompile(src string, uses ...Use) *Grammar {
	g, err := Compile(src, uses...)
	if err != nil {
		panic(err.Error())
	}
	return g
}

// NewPatternList compiles patterns into a list called name, which is how
// Raku syntax refers to it: <@name>. It reports the first pattern that
// doesn't compile, where Raku would fail only when matching it.
func NewPatternList(name string, patterns ...string) (*PatternList, error) {
	return newPatternList(name, patterns, nil)
}

// newPatternList is NewPatternList, with the built-in rules in own called, where a
// class would test for them.
func newPatternList(name string, patterns []string, own map[string]bool) (*PatternList, error) {
	l := &PatternList{name: name, patterns: patterns}
	for _, pat := range patterns {
		n, tests, err := compilePattern(pat, own)
		if err != nil {
			return nil, fmt.Errorf("pattern list %s: pattern %q: %w", name, pat, err)
		}
		l.nodes = append(l.nodes, n)
		l.scopes = append(l.scopes, newScope(n))
		l.tests = append(l.tests, tests...)
	}
	return l, nil
}

// MustPatternList is NewPatternList, panicking if a pattern doesn't compile.
func MustPatternList(name string, patterns ...string) *PatternList {
	l, err := NewPatternList(name, patterns...)
	if err != nil {
		panic(err.Error())
	}
	return l
}

// compilePattern reads one pattern as the body of a regex, and gives the built-in rules
// its classes test for, but for those in own, which they call.
func compilePattern(pat string, own map[string]bool) (n Node, tests []string, err error) {
	p := &parser{src: []rune(nfc(pat)), grammars: map[string]*Grammar{}, lists: map[string]*WordList{}, pattern: true, own: own}
	defer func() {
		if r := recover(); r != nil {
			pe, ok := r.(parseError)
			if !ok {
				panic(r)
			}
			err = pe
		}
	}()
	n = p.regex()
	if !p.eof() {
		p.fail("unexpected %q", string(p.src[p.i]))
	}
	n, _ = distinct(n, map[*group]bool{}, "")
	walk(n, func(m Node) {
		if _, ok := m.(symText); ok {
			p.fail("<sym> is only for a rule named name:sym<…>")
		}
	})
	return n, p.tests, nil
}

type parseError struct {
	line, col int
	msg       string
}

func (e parseError) Error() string {
	return fmt.Sprintf("grammar: line %d, column %d: %s", e.line, e.col, e.msg)
}

type parser struct {
	src      []rune
	i        int
	assert   int // depth of <?before ...> and friends, where > ends the regex
	grammars map[string]*Grammar
	lists    map[string]*WordList
	patterns map[string]*PatternList
	checks   map[string]*assertion

	// adv holds, for each group being parsed, innermost last, the adverbs
	// that cover the rest of it: an adverb covers the rest of its group,
	// later alternatives included, as in Raku. sigs does the same for
	// :sigspace, which changes how the source is read rather than how the
	// text is matched.
	adv  []*mode
	sigs []bool

	// sig is whether whitespace in the source is significant here, as it
	// is in a rule, or after :s; see sequence.
	sig bool

	// single is whether the next atom is just one character of a bare
	// word, as after $<x>= and as a separator, which Raku binds to one
	// letter; see atom.
	single bool

	// declares is the names of the rules the source declares, once
	// builtinClass has looked.
	declares map[string]bool

	// tests are the built-in rules that classes in the rule being read test for, and
	// own those they're to call, for a rule that's read again; see rule.tests.
	tests []string
	own   map[string]bool

	// newline is set by a \n or \N in a character class; see crlf.
	newline bool

	// params are the parameters of the rule being read, and mys the names
	// of the variables it has declared so far with :my. They're all it can
	// use, but for dynamic ones.
	params []param
	mys    []string

	// pattern is whether a pattern list's pattern is being read, which has
	// no rule for a :my to be in.
	pattern bool

	// adverb is whether an adverb such as :i was just read, which may have
	// nothing after it. An empty pattern is otherwise an error.
	adverb bool

	// inOrder is whether what's being read is a branch straight after a ||, whose
	// word lists are then tried in order. Brackets, and the tighter operators, end it.
	inOrder bool

	// last is where the brackets that were read last are in the source, and double whether
	// they have nothing in them but other brackets, as in [ [ a || b ] ], whose inner
	// pair leaves nothing in the nodes to show that it was there.
	last   span
	double bool

	// nothing is the atom just read, as written, if it matches no text and
	// isn't in brackets, so can't be quantified; see quantifier.
	nothing string
}

func (p *parser) fail(format string, args ...any) {
	line, col := 1, 1
	for _, r := range p.src[:min(p.i, len(p.src))] {
		if r == '\n' {
			line, col = line+1, 1
		} else {
			col++
		}
	}
	panic(parseError{line, col, fmt.Sprintf(format, args...)})
}

func (p *parser) eof() bool { return p.i >= len(p.src) }

func (p *parser) peek(s string) bool {
	rs := []rune(s)
	return p.i+len(rs) <= len(p.src) && slices.Equal(p.src[p.i:p.i+len(rs)], rs)
}

func (p *parser) eat(s string) bool {
	if p.peek(s) {
		p.i += len([]rune(s))
		return true
	}
	return false
}

func (p *parser) expect(s string) {
	p.ws()
	if !p.eat(s) {
		p.fail("expected %s", s)
	}
}

// space skips whitespace and # comments, as ws does, and reports whether
// there were any, for :sigspace.
func (p *parser) space() bool {
	start := p.i
	p.ws()
	return p.i > start
}

// ws skips whitespace and # comments, which mean nothing in a Raku regex,
// except under :sigspace.
func (p *parser) ws() {
	for !p.eof() {
		switch r := p.src[p.i]; {
		case unicode.IsSpace(r):
			p.i++
		case r == '#' && p.embedded():
		case r == '#':
			for !p.eof() && !isVSpace(p.src[p.i]) { // as in Raku, not only at \n
				p.i++
			}
		default:
			return
		}
	}
}

// span is from one place in the source to another.
type span struct{ from, to int }

// skipped is where the next thing to match after i is, past what may leave nothing in the
// nodes: space, comments, an operator before the first branch, and adverbs such as :!s.
func (p *parser) skipped(i int) int {
	q := *p
	for q.i = i; ; {
		q.ws()
		switch {
		case q.i < len(q.src) && (q.src[q.i] == '|' || q.src[q.i] == '&'):
			q.i++
		case q.i+1 < len(q.src) && q.src[q.i] == ':' && (isWord(q.src[q.i+1]) || q.src[q.i+1] == '!'):
			for q.i += 2; q.i < len(q.src) && (isWord(q.src[q.i]) || q.src[q.i] == '(' || q.src[q.i] == ')'); {
				q.i++
			}
		default:
			return q.i
		}
	}
}

// embedded skips a comment in brackets, #`( … ), which ends at the bracket that
// closes it, and reports whether there was one.
func (p *parser) embedded() bool {
	if !p.peek("#`") || p.i+2 >= len(p.src) {
		return false
	}
	open := p.src[p.i+2]
	closer, ok := map[rune]rune{'(': ')', '[': ']', '{': '}', '<': '>', '«': '»', '｢': '｣'}[open]
	if !ok {
		return false
	}
	n := 1 // brackets to start it, as it can have several: #`(( … ))
	for p.i+2+n < len(p.src) && p.src[p.i+2+n] == open {
		n++
	}
	opener, end := strings.Repeat(string(open), n), strings.Repeat(string(closer), n)
	depth := 0
	for i := p.i; ; {
		switch rest := p.src[min(p.i, len(p.src)):]; {
		case len(rest) < n:
			p.i = i
			p.fail("a comment that starts #`%s needs a %s to end it", opener, end)
		case p.eat(opener):
			depth++
		case p.eat(end):
			if depth--; depth == 0 {
				return true
			}
		default:
			p.i++
		}
	}
}

// spaces skips whitespace only, where a # is a character rather than a
// comment, as inside a character class.
func (p *parser) spaces() {
	for !p.eof() && unicode.IsSpace(p.src[p.i]) {
		p.i++
	}
}

func (p *parser) ident() string {
	p.ws()
	start := p.i
	for !p.eof() {
		r := p.src[p.i]
		switch {
		case isAlpha(r), p.i > start && isDigit(r):
		case (r == '-' || r == '\'') && p.i > start && p.i+1 < len(p.src) && isAlpha(p.src[p.i+1]):
		case r == ':' && p.peek("::") && p.i > start:
			p.i++
		default:
			if p.i == start {
				p.fail("expected a name")
			}
			return string(p.src[start:p.i])
		}
		p.i++
	}
	if p.i == start {
		p.fail("expected a name")
	}
	return string(p.src[start:p.i])
}

// keyword reports whether the next word is kw, and skips it if so.
func (p *parser) keyword(kw string) bool {
	p.ws()
	if p.peek(kw) {
		end := p.i + len([]rune(kw))
		if end == len(p.src) || !isWord(p.src[end]) && p.src[end] != '-' {
			p.i = end
			return true
		}
	}
	return false
}

// declaration reads a grammar or a role.
func (p *parser) declaration() *Grammar {
	var role bool
	switch {
	case p.keyword("grammar"):
	case p.keyword("role"):
		role = true
	default:
		p.fail("expected grammar or role")
	}
	name := p.ident()
	var parents, roles []*Grammar
	for {
		switch {
		case !role && p.keyword("is"):
			parent := p.named()
			if parent.role {
				p.fail("%s is a role: use does", parent.name)
			}
			if slices.Contains(parents, parent) {
				p.fail("grammar %s already has parent %s", name, parent.name)
			}
			parents = append(parents, parent)
			continue
		case p.keyword("does"):
			r := p.named()
			if !r.role {
				p.fail("%s is a grammar, not a role: use is", r.name)
			}
			roles = append(roles, r)
			continue
		}
		break
	}
	g := p.newGrammar(name, parents)
	g.role = role
	p.rules(g)
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); ok {
				p.fail("%s", strings.TrimPrefix(msg, "grammar "+name+": "))
			}
			panic(r)
		}
	}()
	g.Does(roles...)
	return g
}

// newGrammar makes the grammar a declaration declares, extending parents,
// or Raku's built-in rules if there are none, failing as Extend panics.
func (p *parser) newGrammar(name string, parents []*Grammar) (g *Grammar) {
	if len(parents) == 0 {
		return New(name)
	}
	defer func() {
		if r := recover(); r != nil {
			msg, ok := r.(string)
			if !ok {
				panic(r)
			}
			p.fail("%s", msg)
		}
	}()
	return parents[0].Extend(name, parents[1:]...)
}

// named reads the name of a grammar or role, declared earlier or passed to
// Compile.
func (p *parser) named() *Grammar {
	name := p.ident()
	g, ok := p.grammars[name]
	if !ok {
		p.fail("no grammar or role %s: declare it earlier in the source, or pass it to Compile", name)
	}
	return g
}

// rules reads the rules of a grammar or role, between its braces.
func (p *parser) rules(g *Grammar) {
	p.expect("{")
	for {
		p.ws()
		if p.eat("}") {
			break
		}
		var ratchet, sig bool
		if p.keyword("proto") {
			p.ws()
			if !p.keyword("token") && !p.keyword("regex") && !p.keyword("rule") {
				p.fail("expected token, regex or rule after proto")
			}
			pname := p.ident()
			if _, dup := g.rules[pname]; dup {
				p.fail("%s is declared twice", pname)
			}
			if p.peek("(") {
				p.fail("a proto can't take parameters, as Raku doesn't pass its arguments on to its variants")
			}
			if !p.protoBody() {
				p.fail("a proto's body is {*}: its variants are rules named %s:sym<…>", pname)
			}
			p.protect(pname, func() { g.Proto(pname) })
			p.statementEnd("proto " + pname)
			p.ws()
			p.eat(";")
			continue
		}
		switch {
		case p.keyword("token"):
			ratchet = true
		case p.keyword("regex"):
		case p.keyword("rule"):
			ratchet, sig = true, true // a rule is a token with :sigspace
		default:
			p.fail("expected token, regex or rule")
		}
		rname := p.ident() + p.symSuffix()
		if _, dup := g.rules[rname]; dup {
			p.fail("%s is declared twice", rname)
		}
		start := p.i
		p.add(g, rname, p.ruleBody(rname, sig), ratchet)
		if p.tests != nil {
			again := *p // as it is now, for what the source can name
			r := g.rules[rname]
			r.tests = p.tests
			r.again = func(own map[string]bool) *rule {
				p := again
				p.i, p.own, p.tests = start, own, nil
				p.adv, p.sigs = nil, nil // or rules read at once would share what these hold
				return g.newRule(rname, p.ruleBody(rname, sig), ratchet)
			}
		}
		p.statementEnd("rule " + rname)
		p.ws()
		p.eat(";")
	}
	kind := "grammar"
	if g.role {
		kind = "role"
	}
	p.statementEnd(kind + " " + g.name)
	p.ws()
	p.eat(";")
}

// ruleBody reads the rest of a rule, after its name: its parameters, and what's between
// its braces.
func (p *parser) ruleBody(name string, sig bool) Node {
	p.ws()
	p.params, p.mys, p.tests = nil, nil, nil
	if p.eat("(") {
		p.signature()
	}
	p.expect("{")
	p.sig = sig
	body := p.regex()
	p.sig = false
	p.expect("}")
	p.protect(name, func() { checkValues(body, p.params, true) })
	if p.params != nil {
		body = &paramsOf{body, p.params}
		p.params = nil
	}
	return body
}

// statementEnd checks what follows the } that ends a rule, a proto or a
// declaration, named by what: as in Raku, the line must end there, or a
// ; or } come next, with only spaces and a # comment between.
func (p *parser) statementEnd(what string) {
	for i := p.i; i < len(p.src); i++ {
		switch r := p.src[i]; {
		case isVSpace(r):
			return
		case r == ';' || r == '}' || r == '#': // a # comment runs to the end of the line
			return
		case unicode.IsSpace(r):
		default:
			p.i = i
			p.fail("put a new line or ; after the } that ends %s, as Raku needs", what)
		}
	}
}

// add adds a rule to g, turning a mistake that add panics on, such as a
// capture with a reserved name, into a syntax error.
func (p *parser) add(g *Grammar, name string, body Node, ratchet bool) {
	p.protect(name, func() { g.add(name, body, ratchet) })
}

// protect runs f, which adds rule name to a grammar, failing as the
// grammar panics.
func (p *parser) protect(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); ok {
				p.fail("in %s: %s", name, strings.TrimPrefix(msg, "grammar: "))
			}
			panic(r)
		}
	}()
	f()
}

// protoBody reads a proto's body, { * }, and reports whether it was one.
func (p *parser) protoBody() bool {
	for _, part := range []string{"{", "*", "}"} {
		p.ws()
		if !p.eat(part) {
			return false
		}
	}
	return true
}

// symSuffix reads a variant's :sym<…> or :sym«…» after its proto's name,
// if there is one, and returns it.
func (p *parser) symSuffix() string {
	if !p.peek(":sym<") && !p.peek(":sym«") {
		return ""
	}
	start := p.i
	p.i += len(":sym")
	closer := ">"
	if p.eat("«") {
		closer = "»"
	} else {
		p.eat("<")
	}
	for !p.eof() && !p.peek(closer) {
		p.i++
	}
	if p.eof() || p.i == start+len(":sym")+1 {
		p.fail("a :sym needs a name between its brackets, as in :sym<hour>")
	}
	p.expect(closer)
	return string(p.src[start:p.i])
}

// regex is a whole regex, or the inside of a group: alternatives, each a
// sequence.
func (p *parser) regex() Node {
	p.adv = append(p.adv, nil)
	p.sigs = append(p.sigs, p.sig)
	outer, inOrder := p.sig, p.inOrder
	p.inOrder = false
	defer func() {
		p.inOrder = inOrder
		p.adv = p.adv[:len(p.adv)-1]
		p.sigs = p.sigs[:len(p.sigs)-1]
		p.sig = outer
	}()
	p.lead("||")
	branches := []Node{p.conjs()}
	for p.ws(); p.eat("||"); p.ws() {
		p.inOrder = true
		branches = append(branches, p.conjs())
	}
	if len(branches) == 1 {
		return branches[0]
	}
	return first(branches)
}

// The operators between branches, loosest first, as in Raku: ||, &&, |,
// then &.

// lead skips an operator before the first of the branches it joins, as Raku
// does, with nothing before it: [ | a | b ].
func (p *parser) lead(op string) {
	p.ws()
	if p.eat(op) {
		p.afterAnd(op)
		p.inOrder = op == "||" || op == "|" && p.inOrder || op == "&" && p.inOrder
	}
}

// afterAnd checks what comes after an operator. Raku reads &b as the name of a
// function, so an & needs a space there. Without one, it refuses &( and &[ too, and
// never matches an & before anything else, but those can only mean one thing here.
func (p *parser) afterAnd(op string) {
	if strings.HasPrefix(op, "&") && !p.eof() && isAlpha(p.src[p.i]) {
		p.fail("put a space after %s: Raku reads &%c as the start of a function's name", op, p.src[p.i])
	}
}

// conjs reads branches joined by &&.
func (p *parser) conjs() Node {
	p.lead("&&")
	branches := []Node{p.alts()}
	for p.ws(); p.eat("&&"); p.ws() {
		p.afterAnd("&&")
		p.inOrder = false
		branches = append(branches, p.alts())
	}
	if len(branches) == 1 {
		return branches[0]
	}
	return conj(branches)
}

// alts reads branches joined by |.
func (p *parser) alts() Node {
	p.ws()
	if !p.peek("||") {
		p.lead("|")
	}
	branches := []Node{p.tightConjs()}
	for p.ws(); p.peek("|") && !p.peek("||"); p.ws() {
		p.i++
		p.inOrder = false
		branches = append(branches, p.tightConjs())
	}
	if len(branches) == 1 {
		return branches[0]
	}
	return newAlt(branches)
}

// tightConjs reads branches joined by &.
func (p *parser) tightConjs() Node {
	p.ws()
	if !p.peek("&&") {
		p.lead("&")
	}
	branches := []Node{p.branch()}
	for p.ws(); p.peek("&") && !p.peek("&&"); p.ws() {
		p.i++
		p.afterAnd("&")
		p.inOrder = false
		branches = append(branches, p.branch())
	}
	if len(branches) == 1 {
		return branches[0]
	}
	return conj(branches)
}

// branch is one alternative of a group. Adverbs from earlier in the group
// cover it.
func (p *parser) branch() Node {
	adv := p.adv[len(p.adv)-1]
	p.sig = p.sigs[len(p.sigs)-1]
	n := p.sequence()
	if adv != nil {
		n = &mode{inner: n, ci: adv.ci, ratchet: adv.ratchet}
	}
	return n
}

// sequence reads terms one after another. Under :sigspace, whitespace
// after a term matches whitespace in the text: it becomes <.ws>, as in
// Raku. Whitespace at the start of a sequence (of a rule, a group or an
// alternative) never does.
func (p *parser) sequence() Node {
	var items []Node
	bracketed := false // the last item was in brackets
	p.ws()
	if p.atSequenceEnd() && !p.adverb {
		p.fail("there's nothing here to match, which Raku refuses: write <?> or '' for no text")
	}
	p.adverb = false
	for {
		if p.atSequenceEnd() {
			break
		}
		if p.commitColon() {
			p.fail("a : on its own stops backtracking into the atom before it, and there's no atom before this one")
		}
		if p.atMy() {
			items = append(items, p.my())
			continue
		}
		if p.peek(":") {
			m, sig := p.adverbs()
			if sig != nil {
				p.sig = *sig
				p.sigs[len(p.sigs)-1] = *sig
			}
			p.ws()
			// They cover the rest of this sequence, and the rest of the group.
			top := &p.adv[len(p.adv)-1]
			merged := &mode{}
			if *top != nil {
				*merged = **top
			}
			if m.ci != nil {
				merged.ci = m.ci
			}
			if m.ratchet != nil {
				merged.ratchet = m.ratchet
			}
			*top = merged
			p.adverb = true
			m.inner = p.sequence()
			if m.ci == nil && m.ratchet == nil {
				items = append(items, m.inner) // only :s, which is done with
			} else {
				items = append(items, m)
			}
			break
		}
		p.ws()
		before := bracketed
		bracketed = p.peek("[")
		term := p.spacedTerm()
		if p.eat("~") {
			// Goal matching: open ~ close inner is open inner close, each
			// with the space that followed it in the source.
			p.ws()
			if p.atSequenceEnd() {
				p.fail("~ needs a closer and something to go between, as in '(' ~ ')' <inner>")
			}
			p.single = true // of letters in a row, each part is one, as in Raku
			close := p.spacedTerm()
			if p.atSequenceEnd() || p.peek("~") {
				p.fail("~ needs something to go between the brackets, as in '(' ~ ')' <inner>")
			}
			p.single = true
			term = Goal(term, close, p.spacedTerm())
			p.single = false
		}
		if len(items) > 0 {
			// Literals in a row are one to Raku, but not one in brackets of
			// its own, as in [ab] c, which prefixer.concat must see.
			last := &items[len(items)-1]
			_, wasLit := literalText(*last)
			if _, isLit := literalText(term); wasLit && isLit {
				if before {
					*last = seq{*last}
				}
				if bracketed {
					term = seq{term}
				}
			}
		}
		items = append(items, term)
	}
	return Seq(items...)
}

// atSequenceEnd reports whether the sequence being read ends here: at the
// end of the source, a branch's | or &, a group's closing ] or ), the end
// of the rule, or the > that ends a lookaround, which >>, a word boundary,
// isn't, as in Raku.
func (p *parser) atSequenceEnd() bool {
	return p.eof() || p.peek("|") || p.peek("&") || p.peek("]") || p.peek(")") || p.peek("}") ||
		p.assert > 0 && p.peek(">") && !p.peek(">>")
}

// spacedTerm reads a quantified term and, in a rule, the space after it.
func (p *parser) spacedTerm() Node {
	sig := p.sig // as it is where the whitespace after the term is
	p.ws()
	block := p.peek("{")
	term, spaced := p.quantified()
	if spaced && sig && !block { // a space after {} means nothing, as in Raku
		return Seq(term, Silent("ws"))
	}
	return term
}

// adverbs reads :i, :r, :s and the like: a mode for the caller to fill in,
// and :s or :!s, if given, which the parser applies itself.
func (p *parser) adverbs() (*mode, *bool) {
	m := &mode{}
	var sig *bool
	for p.ws(); !p.atMy() && p.eat(":"); p.ws() {
		on, number := !p.eat("!"), false
		if on && !p.eof() && isASCIIDigit(p.src[p.i]) {
			on, number = p.number() > 0, true // :0i is :!i, and :1i is :i
		}
		name := p.ident()
		if on && !number && p.peek("(") {
			if n, ok := p.adverbNumber(); ok {
				on = n > 0 // and so are :i(0) and :i(1)
			}
		}
		switch name {
		case "i", "ignorecase":
			m.ci = &on
		case "r", "ratchet":
			m.ratchet = &on
		case "s", "sigspace":
			sig = &on
		case "our", "let", "temp", "state", "constant":
			p.fail(":%s isn't supported: declare a variable with :my", name)
		case "m", "ignoremark":
			p.fail(":%s, to ignore accents, isn't supported: write each letter it could be, as in <[eé]>", name)
		case "dba":
			p.fail(":dba isn't supported, and only names a rule in Raku's errors: leave it out")
		default:
			p.fail("unknown adverb :%s", name)
		}
	}
	return m, sig
}

// adverbNumber reads the number after an adverb, as the 0 of :i(0), if there's
// one there. Anything else in brackets is a group, as in Raku.
func (p *parser) adverbNumber() (n int, ok bool) {
	at := p.i
	p.eat("(")
	if !p.eof() && isASCIIDigit(p.src[p.i]) {
		if n = p.number(); p.eat(")") {
			return n, true
		}
	}
	p.i = at
	return 0, false
}

// quantified reads a term: an atom, perhaps named or quantified. It
// reports whether whitespace follows the term, which matters under
// :sigspace.
func (p *parser) quantified() (Node, bool) {
	var capName string
	if p.eat("$<") {
		name := p.captureName()
		// $<name> = …, with or without spaces, is a capture; on its own, a
		// backreference, whose spaces are left for quantifier to read, as
		// they matter in a rule.
		after := p.i
		p.ws()
		if !p.eat("=") {
			p.i = after
			n, spaced, _ := p.quantifier(Backref(name), false)
			return n, spaced
		}
		capName = name
		p.single = true
	}
	var atom Node
	p.ws()
	bracket := p.peek("[") // [ @list ] is the list, but captures as a group
	if capName != "" && p.peek("$<") {
		// $<r>=$<q>: a backreference, captured.
		p.eat("$<")
		atom = Backref(p.captureName())
		p.single = false
	} else {
		at := p.i
		atom = p.atom()
		if !bracket && matchesNothing(atom) {
			p.nothing = strings.TrimSpace(string(p.src[at:p.i]))
		}
	}
	n, spaced, straight := p.quantifier(atom, bracket)
	switch {
	case capName == "":
	case !bracket && straight && namesEach(atom):
		// As in Raku, $<k>=( … )*, $<k>=<name>*, $<k>=@list*, $<k>=<@list>*,
		// $<k>=$name* and $<k>=$0* name each match, and the quantifier repeats the
		// named capture; on anything else, as $<k>=[ … ]*, the quantifier
		// is inside the capture.
		n = nameEach(capName, n)
	default:
		switch n.(type) {
		case *group, *call:
			if bracket {
				// $<x>=[ ( … ) ] and $<x>=[ <p> ] are two captures, with $<x> the
				// text only; $<x>=( … ) and $<x>=<p> are $<x> with what's inside.
				n = seq{n}
			}
		}
		n = Named(capName, n)
	}
	return n, spaced
}

// captureName reads the name in $<name>, and the > after it. Raku takes a space
// there as part of the name, so it's an error here.
func (p *parser) captureName() string {
	p.tight("$<")
	name := p.ident()
	p.tight("$<" + name)
	p.expect(">")
	return name
}

// tight checks that no space comes next, where Raku gives one another meaning.
func (p *parser) tight(after string) {
	if !p.eof() && (unicode.IsSpace(p.src[p.i]) || p.src[p.i] == '#') {
		p.fail("a space can't come after %s", after)
	}
}

// matchesNothing reports whether n is an atom Raku won't quantify, as it
// matches no text: an anchor, <?>, <!> or a code assertion. Lookarounds,
// which also match no text, may be.
func matchesNothing(n Node) bool {
	switch n := n.(type) {
	case anchor, *code:
		return true
	case *look:
		inner, ok := n.inner.(seq)
		return ok && len(inner) == 0
	}
	return false
}

// nameEach is n, an atom with any quantifier after it, with the atom named.
func nameEach(name string, n Node) Node {
	switch n := n.(type) {
	case commit:
		return commit{nameEach(name, n.inner)}
	case *Quant:
		q := *n
		q.item = Named(name, q.item)
		return &q
	}
	return Named(name, n)
}

// namesEach reports whether $<k>= before atom names each of its matches,
// with a quantifier straight after it repeating the named capture, as it does in
// Raku for a ( … ) group, a call, a word list, a pattern list, a variable or
// a backreference.
func namesEach(atom Node) bool {
	switch atom := atom.(type) {
	case *group:
		return atom.name == ""
	case *call, words, patterns, backref, *textOf:
		return true
	}
	return false
}

// quantifier reads any quantifier after atom, and reports whether
// whitespace follows. Under :sigspace, as in Raku, whitespace between an
// atom and its quantifier is part of what's repeated (a + is [a <.ws>]+),
// whitespace before a % comes after the whole repeat (a+ % b is
// [a+ % b] <.ws>), and whitespace after a separator is part of the separator.
//
// It also reports whether what's repeated is the atom alone, and all that's
// matched is the repeat. That isn't so after such whitespace, or with %%, which can
// match a separator after the last. A name before the atom is then for the whole
// text, as in Raku.
func (p *parser) quantifier(atom Node, bracket bool) (n Node, spaced, straight bool) {
	sig, double := p.sig, p.double
	nothing := p.nothing
	p.nothing = ""
	spaced, straight = p.space(), true
	if p.peek("::") {
		p.fail("::, ::: and the like aren't supported, as Rakudo doesn't support them either: use : after an atom, or a token")
	}
	if p.commitColon() {
		// atom: never gives back what it first matched, as in a token.
		p.eat(":")
		p.colonMode()
		if spaced && sig {
			atom, straight = Seq(atom, Silent("ws")), false
		}
		return commit{atom}, p.space(), straight
	}
	if !p.peek("**") && !p.peek("?") && !p.peek("*") && !p.peek("+") {
		return atom, spaced, true
	}
	if nothing != "" {
		p.fail("%s matches no text, so it can't be repeated, as Raku says: \"Can only quantify a construct "+
			"that produces a match\"", nothing)
	}
	if spaced && sig {
		atom, straight = Seq(atom, Silent("ws")), false
	}
	var q *Quant
	var mode rune // of a count: ? for frugal, : for possessive, ! for greedy, which can give back
	switch {
	case p.eat("**"):
		p.ws()
		switch { // Raku has these before the count
		case p.eat("?"):
			mode = '?'
		case p.eat("!"):
			mode = '!'
		case p.eat(":"):
			mode = ':'
		}
		p.ws()
		if p.peek("{") {
			p.fail("a count from code, ** { … }, isn't supported: write the numbers")
		}
		lo, hi := p.count()
		for _, late := range []string{"?", "!", ":"} {
			if p.peek(late) {
				p.fail("%s goes before a count, as in **%s 0..2", late, late)
			}
		}
		q = Repeat(atom, lo, hi)
	case p.eat("?"):
		q = Opt(atom)
	case p.eat("*"):
		q = Star(atom)
	case p.eat("+"):
		q = Plus(atom)
	}
	frugal := mode == '?' || !q.counted && p.eat("?")
	possessive := mode == ':' || !frugal && !q.counted && p.eat(":")
	if possessive {
		p.colonMode()
	}
	// +! takes all it can, and may then give some back, even in a token.
	q.gives = mode == '!' || !frugal && !possessive && !q.counted && p.eat("!")
	if bracket && (frugal || q.gives) {
		switch atom.(type) {
		case *call, patterns, *group, *named:
			q.item = seq{atom} // what's in brackets is kept, where the same without isn't; see stepLoose
		default:
			if double {
				q.item = seq{atom} // and a choice in brackets of its own
			}
		}
	}
	spaced = p.space()
	if trailing := p.eat("%%"); trailing || p.eat("%") {
		p.single = true
		p.ws()
		block := p.peek("{")
		if at := p.i; p.peek("$<") {
			p.eat("$<")
			name := p.captureName()
			if p.ws(); p.peek("=") {
				p.fail("a separator with a name isn't supported here: put it in brackets, as in %% [ $<%s>=… ]", name)
			}
			p.i = at
		}
		sep := p.atom()
		if p.quantifierAt(p.i) || p.commitColon() {
			p.ws()
			p.fail("a separator that's repeated isn't supported here: put it in brackets, as in %% [ b+ ]")
		}
		if p.space() && sig && !block {
			sep = Seq(sep, Silent("ws"))
		}
		if trailing {
			q, straight = q.SepTrailing(sep), false
		} else {
			q = q.Sep(sep)
		}
	}
	if frugal {
		q = q.Frugal()
	}
	if possessive {
		return commit{q}, spaced, straight
	}
	return q, spaced, straight
}

// colonMode fails at the ? or ! that Raku allows after a :.
func (p *parser) colonMode() {
	if p.peek("?") || p.peek("!") {
		p.fail(":%c isn't supported: write +%c or *%c for a repeat, and nothing after an atom", p.src[p.i], p.src[p.i], p.src[p.i])
	}
}

// notAName checks that what follows a variable isn't what Raku takes for more of its
// name, as it does :<…> and :[…].
func (p *parser) notAName(name string) {
	for _, more := range []string{":<", ":[", ":«"} {
		if p.peek(more) {
			p.fail("put %s in brackets, as [%s]:, as Raku reads %s%s as part of the variable's name", name, name, name, more)
		}
	}
}

// commitColon reports whether a : comes next on its own, as in [ a | ab ]:
// or <w> : x, which stops backtracking into the atom before it, rather
// than starting an adverb such as :i or :!r, which has its name straight
// after the colon, as in Raku.
func (p *parser) commitColon() bool {
	if !p.peek(":") || p.peek("::") {
		return false
	}
	if p.i+1 >= len(p.src) {
		return true
	}
	next := p.src[p.i+1]
	return !unicode.IsLetter(next) && !isASCIIDigit(next) && next != '_' && next != '!'
}

// quantifierAt reports whether a quantifier follows position at, after any
// whitespace.
func (p *parser) quantifierAt(at int) bool {
	saved := p.i
	defer func() { p.i = saved }()
	p.i = at
	p.ws()
	return p.peek("**") || p.peek("?") || p.peek("*") || p.peek("+")
}

// count reads how many a ** is for: 2, 1..3, 1..*, ^3 for up to 2, or 1^..^4 for
// more than 1 and less than 4.
func (p *parser) count() (lo, hi int) {
	switch {
	case p.eat("^"):
		if p.peek("*") {
			p.fail("** ^* is any number, which Raku wants written as *")
		}
		hi = p.number() - 1
	default:
		lo = p.number()
		spaced := p.i
		for spaced < len(p.src) && unicode.IsSpace(p.src[spaced]) {
			spaced++
		}
		if spaced > p.i && spaced+1 < len(p.src) && p.src[spaced] == '.' && p.src[spaced+1] == '.' {
			p.fail("a count can't have spaces in it, as Raku says: write %d..3", lo)
		}
		above := p.eat("^")
		if !p.eat("..") {
			if above {
				p.fail("%d^ needs a .. after it, as in ** %d^..4", lo, lo)
			}
			return lo, lo
		}
		if above {
			lo++
		}
		if p.eat("*") {
			return lo, -1
		}
		p.tight("..")
		below := p.eat("^")
		if hi = p.number(); below {
			hi--
		}
	}
	if hi < lo {
		p.fail("empty range %d..%d can't be a quantifier", lo, hi)
	}
	return lo, hi
}

// digits reads the number of a capture, as the 0 of $0.
func (p *parser) digits() string {
	start := p.i
	for !p.eof() && isASCIIDigit(p.src[p.i]) {
		p.i++
	}
	n, err := strconv.Atoi(string(p.src[start:p.i]))
	if err != nil {
		p.fail("%s is too large a number", string(p.src[start:p.i]))
	}
	return strconv.Itoa(n)
}

// number reads a whole number, written as Raku lets one be: 12, 1_000, 0xC,
// 0o14 or 0b1100.
func (p *parser) number() int {
	start := p.i
	base, digits := 10, "0123456789"
	for prefix, b := range map[string]int{"0x": 16, "0o": 8, "0b": 2, "0d": 10} {
		if p.peek(prefix) && p.i+2 < len(p.src) && strings.ContainsRune("0123456789abcdefABCDEF"[:min(b, 16)+6*(b/16)], p.src[p.i+2]) {
			base, digits = b, "0123456789abcdefABCDEF"[:b+6*(b/16)]
			p.i += 2
			break
		}
	}
	for !p.eof() && (strings.ContainsRune(digits, p.src[p.i]) || p.src[p.i] == '_' && p.i > start &&
		p.i+1 < len(p.src) && p.src[p.i-1] != '_' && strings.ContainsRune(digits, p.src[p.i+1])) {
		p.i++
	}
	if start == p.i {
		p.fail("expected a number")
	}
	written := string(p.src[start:p.i])
	plain := strings.ReplaceAll(written, "_", "")
	if base != 10 || strings.HasPrefix(plain, "0d") {
		plain = plain[2:]
	}
	n, err := strconv.ParseInt(plain, base, 32)
	if err != nil {
		p.fail("%s is too large a number", written)
	}
	return int(n)
}

// A rakuForm is Raku syntax that isn't supported, by how it starts, and what to
// write instead. The reference's table of it has them all.
type rakuForm struct{ start, instead string }

// rakuAtoms are those that start an atom.
var rakuAtoms = []rakuForm{
	{"‘", "‘ … ’ isn't supported: write ' … '"},
	{"‚", "‚ … ’ isn't supported: write ' … '"},
	{"“", "“ … ” isn't supported: write \" … \""},
	{"„", "„ … ” isn't supported: write \" … \""},
	{"｢", "｢ … ｣ isn't supported: write ' … ', with \\\\ for a backslash"},
	{"<(", "<( … )>, which marks what counts as the match, isn't supported: name that part, as in $<it>=[ … ]"},
	{")>", "<( … )>, which marks what counts as the match, isn't supported: name that part, as in $<it>=[ … ]"},
	{"@<", "@<name>=, for a list however many there are, isn't supported: write $<name>= and a count, as in $<name>=( … ) ** 1"},
	{"%<", "%<name>= isn't supported, and nor is it in Raku: write $<name>="},
	{`\c`, "\\c isn't supported: write the character, or its number, as in \\x[2014]"},
	{`\C`, "\\C isn't supported: write <-[…]>, or \\X and the character's number"},
	{`\o`, "\\o isn't supported: write the number in hexadecimal, as in \\x41"},
	{`\O`, "\\O isn't supported: write the number in hexadecimal, as in \\X41"},
	{`\f`, "\\f isn't supported: write \\x0C"},
	{`\F`, "\\F isn't supported: write \\X0C"},
	{`\0`, "\\0 isn't supported: write \\x00"},
}

// rakuAssertions are those that start after a <.
var rakuAssertions = []rakuForm{
	{"|", "<|w>, the edge of a word, isn't supported: write << or >>"},
	{"!|", "<!|w>, anywhere but the edge of a word, isn't supported: write <!before <<><!before >>>"},
	{"~~", "<~~>, the whole rule again, isn't supported: call the rule by its name"},
	{"&", "<&name>, a regex from outside the grammar, isn't supported: make it a rule, and write <name>"},
	{"::", "<::(…)>, a rule chosen as the text is matched, isn't supported: write | between calls to each"},
	{".@", "<.@name> isn't supported: write <@name>, which captures nothing"},
}

// unsupported fails if one of forms comes next.
func (p *parser) unsupported(forms []rakuForm) {
	for _, f := range forms {
		if p.peek(f.start) {
			p.fail("%s", f.instead)
		}
	}
}

func (p *parser) atom() Node {
	single := p.single
	p.single = false
	p.ws()
	if p.eof() {
		p.fail("unexpected end of grammar")
	}
	p.unsupported(rakuAtoms)
	switch r := p.src[p.i]; {
	case r == '\'' || r == '"':
		v := p.quoted()
		if t, ok := v.(textVal); ok {
			return lit{t.rs}
		}
		return &textOf{v}
	case p.eat("["):
		from := p.i - 1
		n := p.regex()
		p.double = p.skipped(from+1) == p.last.from && p.skipped(p.last.to) == p.i
		p.expect("]")
		p.last = span{from, p.i}
		return n
	case p.eat("("):
		n := p.regex()
		p.expect(")")
		return Capture(n)
	case p.eat("."):
		return AnyChar
	case p.eat(`\x`):
		caseMatters := false // to :i, as in Raku
		return &mode{inner: lit{composed(p.numbered())}, ci: &caseMatters}
	case p.eat(`\`):
		start := p.i - 1
		p.newline = false
		in := p.escape()
		raku, desc := &rakuClass{crlf: p.crlf(in)}, string(p.src[start:p.i])
		if r := p.src[start+1]; !isWord(r) {
			raku.lit = []rune{r}
			if obscure(r) {
				desc = byNumber(r)
			}
		}
		if p.src[start+1] == 'X' {
			raku.inCI = in
		}
		return class{in: in, desc: desc, raku: raku}
	case p.eat("^^"):
		return LineStart
	case p.eat("^"):
		return Start
	case p.peek("$") && p.i+1 < len(p.src) && unicode.IsDigit(p.src[p.i+1]):
		p.eat("$")
		n := p.digits()
		after := p.i
		if p.ws(); p.peek("=") {
			p.fail("$%s=, which gives a capture its number, isn't supported: write ( … ), or a name, as in $<name>=[ … ]", n)
		}
		p.i = after
		return Backref(n)
	case p.eat("$$"):
		return LineEnd
	case p.peek("$") && !p.peek("$<"):
		if v := p.dollar(); v != nil {
			return &textOf{v}
		}
		p.eat("$")
		return End
	case p.eat("$"):
		return End
	case p.eat("<<"), p.eat("«"):
		return WordStart
	case p.eat(">>"), p.eat("»"):
		return WordEnd
	case p.eat("<"):
		return p.assertion()
	case p.eat("@"):
		name := p.ident()
		l, ok := p.lists[name]
		if !ok {
			p.fail("no word list @%s: pass it to Compile", name)
		}
		p.notAName("@" + name)
		return words{l: l, inOrder: p.inOrder}
	case isWord(r):
		// A run of letters is one literal, so a failure report names the
		// whole word. Raku matches it a letter at a time, which matches the
		// same text, except where it binds to one letter: the last, before
		// a quantifier (ab* is a b*), and the first, after $<x>= or as a
		// separator.
		start, end := p.i, p.i+1
		if !single {
			for end < len(p.src) && isWord(p.src[end]) {
				end++
			}
			if end-start > 1 && p.quantifierAt(end) {
				end--
			}
		}
		p.i = end
		return Lit(string(p.src[start:end]))
	case p.eat("{"):
		// An empty block does nothing, but in Raku has what's captured so
		// far ready to pass; see valueCheck.
		p.ws()
		if !p.eat("}") {
			p.fail("code blocks aren't supported, but for an empty one, {}: use actions")
		}
		return aBlock
	case r == '%':
		p.fail("%% needs a quantifier before it, as in <item>+ %% ','")
	}
	p.fail("%q must be quoted, as '%c', or escaped, as \\%c", p.src[p.i], p.src[p.i], p.src[p.i])
	return nil
}

// quoted reads a string. One in double quotes can have variables in it,
// and captures, as in Raku.
func (p *parser) quoted() val {
	q := p.src[p.i]
	p.i++
	var b strings.Builder
	var parts []val
	for {
		if p.eof() {
			p.fail("unterminated string")
		}
		r := p.src[p.i]
		if q == '"' && p.subscripted() {
			p.fail(`Raku reads %c as the start of a variable or a function here: put a \ before it`, r)
		}
		if q == '"' && r == '{' {
			p.fail(`code in a string, "{ … }", isn't supported: put a \ before a { that's to match itself`)
		}
		if q == '"' && r == '$' {
			if v := p.interpolated(); v != nil {
				if b.Len() > 0 {
					parts = append(parts, text(b.String()))
					b.Reset()
				}
				parts = append(parts, v)
				continue
			}
		}
		p.i++
		switch {
		case r == q:
			if parts == nil {
				return text(b.String())
			}
			if b.Len() > 0 {
				parts = append(parts, text(b.String()))
			}
			return joinVal{parts}
		case r == '\\' && !p.eof():
			e := p.src[p.i]
			p.i++
			switch {
			case q == '"' && e == 'n':
				b.WriteRune('\n')
			case q == '"' && e == 't':
				b.WriteRune('\t')
			case e == q || e == '\\' || q == '"' && !isWord(e):
				b.WriteRune(e)
			case q == '"':
				p.stringEscape(e, &b)
			default:
				b.WriteRune('\\')
				b.WriteRune(e)
			}
		default:
			b.WriteRune(r)
		}
	}
}

// subscripted reports whether what comes next in a string is what Raku puts a
// value in for: a list with a subscript, as in "@a[0]", or a function's call, as
// in "&f(1)". With neither, a name after one of those marks is text there.
func (p *parser) subscripted() bool {
	mark := p.src[p.i]
	if mark != '@' && mark != '%' && mark != '&' || p.i+1 >= len(p.src) || !isAlpha(p.src[p.i+1]) {
		return false
	}
	at := p.i
	defer func() { p.i = at }()
	p.i++
	p.ident()
	if p.methodCall() {
		return true
	}
	return !p.eof() && strings.ContainsRune("[<{(«", p.src[p.i])
}

// stringEscape writes what \ and then e, a word character, mean in double
// quotes, as in Raku. One that Raku doesn't have is an error there too.
func (p *parser) stringEscape(e rune, b *strings.Builder) {
	if i := strings.IndexRune("r0eabf", e); i >= 0 {
		b.WriteByte("\r\x00\x1b\a\b\f"[i])
		return
	}
	if e == 'c' || e == 'o' {
		p.fail(`\%c isn't supported: write the character, or its number in hexadecimal, as in \x[2014]`, e)
	}
	if e != 'x' {
		p.fail(`\%c isn't an escape in double quotes: write \\%c for a backslash, or use single quotes`, e, e)
	}
	b.WriteString(string(p.numbered()))
}

// composed is rs in NFC, as the text is: the Kelvin sign, 212A, is a K there.
func composed(rs []rune) []rune { return []rune(nfc(string(rs))) }

// numbered reads the numbers of the characters after a \x: 41, or [41, 42].
func (p *parser) numbered() (rs []rune) {
	hex := func() {
		start := p.i
		for !p.eof() && isHexDigit(p.src[p.i]) {
			p.i++
		}
		n, err := strconv.ParseUint(string(p.src[start:p.i]), 16, 32)
		if err != nil || !utf8.ValidRune(rune(n)) {
			p.fail(`\x needs a character's number in hexadecimal, as \x41 or \x[41, 42]`)
		}
		rs = append(rs, rune(n))
	}
	if !p.eat("[") {
		hex()
		return rs
	}
	for {
		p.ws()
		hex()
		p.ws()
		if !p.eat(",") {
			break
		}
	}
	p.expect("]")
	return rs
}

func isHexDigit(r rune) bool {
	return isASCIIDigit(r) || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F'
}

// interpolated reads the variable or the capture a $ in a string in double
// quotes starts, or is nil if it's only a $. Raku reads what looks like a
// subscript or a method call after it as one, which can't be done here.
func (p *parser) interpolated() val {
	if p.peek("$/") {
		p.fail(`$/ in a string isn't supported: write \$/ for the text`)
	}
	v := p.dollar()
	if v == nil {
		return nil
	}
	if p.methodCall() || p.peek("[") || p.peek("<") || p.peek("{") || p.peek("«") || p.peek("(") {
		p.fail(`Raku reads %c after %s in a string as part of it: put a \ before it`, p.src[p.i], v)
	}
	return v
}

// methodCall reports whether what comes next is what Raku reads in a string
// as a method call or a subscript on the variable before it: .name(…), with
// more names before the brackets or an operator such as ^ or ?, or .[…]. A
// name with no brackets is text there.
func (p *parser) methodCall() bool {
	at := p.i
	defer func() { p.i = at }()
	for p.eat(".") {
		if p.eof() {
			return false
		}
		if strings.ContainsRune("[<{(«", p.src[p.i]) {
			return true
		}
		if strings.ContainsRune("^?&+*", p.src[p.i]) {
			p.i++
		}
		if p.eof() || !isAlpha(p.src[p.i]) {
			return false
		}
		p.ident()
		if p.peek("(") {
			return true
		}
	}
	return false
}

// escape reads what follows a backslash, as a class of one or more
// characters. Any other punctuation is itself, as \- and \] are.
func (p *parser) escape() func(rune) bool {
	if p.eof() {
		p.fail("unterminated escape")
	}
	r := p.src[p.i]
	if unicode.IsSpace(r) {
		p.fail(`\ before a space isn't a space, as Raku says: write ' ' for one, or \s`)
	}
	p.i++
	classes := map[rune]func(rune) bool{
		'd': isDigit, 'w': isWord, 's': isSpace, 'h': isHSpace, 'v': isVSpace,
		'n': isVSpace, 't': func(r rune) bool { return r == '\t' },
		'r': func(r rune) bool { return r == '\r' }, 'e': func(r rune) bool { return r == 0x1b },
	}
	if f, ok := classes[unicode.ToLower(r)]; ok {
		p.newline = p.newline || r == 'n' || r == 'N'
		if unicode.IsUpper(r) {
			return not(f)
		}
		return f
	}
	if r == 'X' {
		rs := p.numbered()
		if len(rs) > 1 {
			p.fail(`\X takes one character's number, as \X41`)
		}
		if c := composed(rs); len(c) == 1 {
			rs = c
		}
		return func(c rune) bool { return c != rs[0] }
	}
	if isWord(r) {
		p.fail(`\%c isn't supported`, r)
	}
	return func(c rune) bool { return c == r }
}

// crlf reports whether in, a class just read, takes \r\n whole: one
// written with \n, or <-[\N]>, that has both. Others, such as \s, take it a
// character at a time.
func (p *parser) crlf(in func(rune) bool) bool {
	return p.newline && in('\r') && in('\n')
}

// assertion reads what follows a <.
func (p *parser) assertion() Node {
	if !p.eof() && unicode.IsSpace(p.src[p.i]) {
		p.fail("< a b >, a list of words to match, isn't supported: write [ a | b ], or pass a grammar.WordList to Compile")
	}
	p.unsupported(rakuAssertions)
	switch {
	case p.peek("[") || p.peek("-") || p.peek("+") || p.peek(":"):
		n := p.classExpr()
		p.expect(">")
		return n
	case p.peek("?before") || p.peek("!before") || p.peek("?after") || p.peek("!after"):
		neg := p.eat("!")
		p.eat("?")
		behind := p.keyword("after")
		if !behind {
			p.keyword("before")
		}
		p.assert++
		n := p.regex()
		p.assert--
		p.expect(">")
		return newLook(n, neg, behind)
	case p.peek("?{") || p.peek("!{"):
		return p.code()
	case p.peek("?") || p.peek("!"):
		neg := p.eat("!")
		p.eat("?")
		p.tight(string(p.src[p.i-1]))
		if p.eat(">") {
			// <?> always matches, and <!> never does.
			return &look{inner: seq(nil), neg: neg}
		}
		if p.peek("before") || p.peek("after") || p.peek("?") || p.peek("!") || !p.eof() && !isAlpha(p.src[p.i]) {
			p.fail("only a rule's name can come after <? or <! here: for anything else, write <?before …> or <!before …>, as in <?before <[a..z]>>")
		}
		name := p.ident()
		if p.peek("=") {
			p.fail("a name in a lookahead isn't supported: write the rule's name alone, or $<%s>=[ … ] inside <?before …>", name)
		}
		args := p.args()
		p.endCall(name)
		return &look{inner: &call{name: name, id: ruleID(name), args: args}, neg: neg, rule: true}
	}
	if p.eat("@") {
		name := p.ident()
		p.expect(">")
		if l, ok := p.patterns[name]; ok {
			p.tests = append(p.tests, l.tests...)
			if p.own != nil {
				l, _ = newPatternList(l.name, l.patterns, p.own) // it compiled before
			}
			return patterns{l}
		}
		if _, ok := p.lists[name]; ok {
			p.fail("@%s is a word list, of phrases to match as text, with @%s; <@%s> is for a grammar.PatternList", name, name, name)
		}
		p.fail("there's no pattern list @%s: pass a grammar.PatternList to Compile", name)
	}
	if p.peek("$") || p.peek("{") {
		p.fail("<%c…>, a pattern made as the text is matched, isn't supported: a variable, $name, matches its value as text, "+
			"and a grammar.PatternList has patterns that are data", p.src[p.i])
	}
	silent := p.eat(".")
	if silent {
		p.tight("<.")
	}
	name := p.ident()
	if name == "sym" && !silent && p.peek(">") {
		p.expect(">")
		return Sym()
	}
	if variant := name + p.symSuffix(); variant != name {
		// Raku reads this as a call to the proto, the :sym<…> ignored,
		// which is never what it looks like.
		p.fail("<%s> calls the proto, not the variant, in Raku: write <%s>, or call the variant's rules by names of their own", variant, name)
	}
	if silent && p.peek("=") {
		p.fail("<.%s=…>, a name that isn't kept, isn't supported: write <.…> without it", name)
	}
	c := &call{name: name, capture: !silent}
	if !silent && p.eat("=") {
		c.aliases, c.capture = []string{name}, !p.eat(".")
		p.tight("<" + name + "=")
		if !p.eof() && !isAlpha(p.src[p.i]) {
			p.fail("<%s=…> takes only a rule's name here: for anything else, write $<%s>=<…>", name, name)
		}
		c.name = p.ident()
		if p.peek("=") {
			p.fail("<%s=%s=…>, a second name, isn't supported: write $<%s>=<%s=…>", name, c.name, name, c.name)
		}
	}
	c.id = ruleID(c.name)
	c.args = p.args()
	p.endCall(c.name)
	return c
}

// endCall reads the > that ends a call of a rule. Raku reads what follows a space
// there as a regex to pass to the rule.
func (p *parser) endCall(name string) {
	if p.src[p.i-1] != '>' && !p.eof() && unicode.IsSpace(p.src[p.i]) {
		p.fail("a space can't come after <%s: Raku passes what follows it to %s as a regex, which isn't supported", name, name)
	}
	p.expect(">")
}

// code reads a code assertion, <?{ name($/) }> or <!{ name($/) }>, after
// the <. Raku code can't run here, so the only code it takes is a call of
// a Go function passed to Compile as an Assertion.
func (p *parser) code() Node {
	neg := p.eat("!")
	p.eat("?")
	start := p.i - 2 // the <
	p.expect("{")
	p.ws()
	at := p.i
	name := ""
	if !p.eof() && isAlpha(p.src[p.i]) {
		name = p.ident()
	}
	p.ws()
	ok := name != "" && p.eat("(")
	p.ws()
	ok = ok && p.eat("$/")
	p.ws()
	var args []val
	for ok && p.eat(",") {
		args = append(args, p.value())
		p.ws()
	}
	ok = ok && p.eat(")")
	p.ws()
	if !ok || !p.eat("}") {
		p.i = at
		p.fail("a code assertion here can only call a Go function with the match, as <?{ name($/) }>, or " +
			"with values after it, as <?{ name($/, $max) }>, the function passed to Compile as grammar.Assertion(\"name\", fn)")
	}
	p.expect(">")
	a, found := p.checks[name]
	if !found {
		written := string(p.src[start:p.i])
		p.i = start
		p.fail("there's no function %s for %s: pass grammar.Assertion(%q, fn) to Compile", name, written, name)
	}
	if len(args) > 0 && !a.takesValues() {
		p.i = start
		p.fail("%s takes only the match: to give it values too, pass Compile grammar.Assertion(%q, fn) with a func(*scalar.SV, ...*scalar.SV) bool, "+
			"or a func(grammar.Match, ...string) bool", name, name)
	}
	return &code{name: name, asked: a.asked, args: args, neg: neg}
}

// anyPart is any character, after a lookahead.
var anyPart = []classPart{{in: func(rune) bool { return true }}}

// builtinClasses are the built-in rules that match one character, which a
// character class can test for without a call.
var builtinClasses = map[string]func(rune) bool{
	"alpha": isAlpha, "digit": isDigit, "space": isSpace, "upper": unicode.IsUpper,
	"lower": unicode.IsLower, "punct": unicode.IsPunct, "alnum": func(r rune) bool { return isAlpha(r) || isDigit(r) },
}

// builtinClass is the test for a name in a character class, or nil if it's
// a rule to call: one that isn't built in, or that this source, or a
// grammar passed to Compile, has its own version of.
func (p *parser) builtinClass(name string) func(rune) bool {
	f := builtinClasses[name]
	if f == nil || p.own[name] {
		return nil
	}
	for _, g := range p.grammars {
		if r := g.lookup(name); r != nil && traced(r) {
			return nil
		}
	}
	if p.declares == nil {
		p.declares = map[string]bool{}
		for _, m := range declaration.FindAllStringSubmatch(string(p.src), -1) {
			p.declares[m[1]] = true
		}
	}
	if p.declares[name] {
		return nil
	}
	p.tests = append(p.tests, name)
	return f
}

// declaration finds the rules a source declares. One in a comment or a
// string only means a built-in rule is called, to the same effect.
var declaration = regexp.MustCompile(`\b(?:token|rule|regex)\s+(\w+)`)

// classExpr reads a character class: [ ... ] sets, properties, and names of
// rules, joined with + and -, as in <[a..z] - [aeiou]>, <-[\n]>, <+alpha
// +[-]> or <+vowel +[0..9]>. As in Raku, a class that starts with a name
// starts with a sign, so that <alpha> stays a call.
//
// Up to the first rule that must be called, it's one class, whose inCI
// folds the case of its [ ... ] sets but not of its properties or named
// classes, as Raku does. From there it's built as Rakudo builds it: +
// is another branch, taken if what's before it doesn't match, and - a
// lookahead for what mustn't be there.
func (p *parser) classExpr() Node {
	start := p.i
	p.newline = false
	var f, fci func(rune) bool // the class so far, and it under :i
	var n Node                 // what it's become, once there's a rule in it
	var parts []classPart      // what Raku makes of the class so far; see prefixer.class
	var between []span         // where the spaces and comments between its parts are
	ws := func() {
		from := p.i
		p.ws()
		between = append(between, span{from, p.i})
	}
	asClass := func(f, fci func(rune) bool, from, to int, parts []classPart) Node {
		if len(parts) == 1 && !parts[0].fate {
			parts = nil // it's the class
		}
		return class{in: f, desc: "<" + p.classText(from, to, between) + ">", raku: &rakuClass{inCI: fci, crlf: p.crlf(f), parts: parts}}
	}
	for {
		end := p.i
		ws()
		sign := '+'
		switch {
		case p.eat("+"):
		case p.eat("-"):
			sign = '-'
		case n != nil:
			return n
		case f != nil:
			return asClass(f, fci, start, end, parts)
		}
		ws()
		if n != nil {
			p.newline = false // a class of its own from here
		}
		at := p.i
		var g, gci func(rune) bool
		var called Node
		part := classPart{fate: true}
		kind, first, property := oneTest, f == nil && n == nil, false
		switch {
		case p.eat("["):
			g, gci, kind = p.set()
			part.fate = sign == '-' && kind == manyTests
			if part.in, part.inCI = g, gci; sign == '-' {
				part.in, part.inCI = not(g), not(gci)
			}
		case p.eat(":"):
			g = p.property()
			gci = g
			property = true
		default:
			name := p.ident()
			if g = p.builtinClass(name); g == nil {
				called = Silent(name)
			}
			gci = g
			part = classPart{in: g, inCI: g}
			if sign == '-' {
				part.fate = true
			} else if name != "alpha" {
				part.call = name
			}
		}
		if n == nil && called == nil {
			f, fci = combine(f, g, sign), combine(fci, gci, sign)
			switch {
			case !first && (sign == '-' || kind == notEscape):
				// To take a part away, or add \W, Raku looks ahead first.
				parts = []classPart{{fate: true, then: parts}}
			case first && sign == '-' && part.fate && !property:
				part.then = anyPart
				fallthrough
			default:
				parts = append(parts, part)
			}
			continue
		}
		if n == nil && f != nil {
			n = asClass(f, fci, start, end, parts)
		}
		if called == nil {
			called = asClass(g, gci, at, p.i, []classPart{part})
		}
		switch {
		case sign == '-' && n == nil:
			n = Seq(NotBefore(called), AnyChar)
		case sign == '-':
			n = Seq(NotBefore(called), n)
		case n == nil:
			n = called
		default:
			n = Alt(n, called)
		}
	}
}

// classText is the character class written between two places in the source, without its
// < and >, as it's shown: on one line, and with any character that can't be seen, or a
// mark with no letter before it, by its number. between is where the spaces and comments between
// its parts are, each of which becomes one space.
func (p *parser) classText(from, to int, between []span) string {
	var b strings.Builder
	space, apart := false, true // apart from what a mark could be on
	for i := from; i < to; {
		if len(between) > 0 && between[0].from <= i {
			space = space || i < between[0].to
			i, between = max(i, between[0].to), between[1:]
			continue
		}
		r := p.src[i]
		i++
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		apart = apart || space
		space = false
		escaped := r == '\\' && i < to
		if escaped {
			r = p.src[i]
			i++
		}
		switch {
		case (unseen(r) || apart && joins(r)) && unicode.SimpleFold(r) == r: // by its number, :i wouldn't apply to it
			b.WriteString(byNumber(r))
			apart = true
			continue
		case escaped:
			b.WriteByte('\\')
		}
		b.WriteRune(r)
		apart = !takesMark(r)
	}
	return b.String()
}

// combine adds g to the class f, or takes it away, by sign; f is nil at
// the start of a class.
func combine(f, g func(rune) bool, sign rune) func(rune) bool {
	switch {
	case f == nil && sign == '-':
		return not(g)
	case f == nil:
		return g
	case sign == '-':
		return func(r rune) bool { return f(r) && !g(r) }
	}
	return func(r rune) bool { return f(r) || g(r) }
}

// folded is f ignoring case: a character is in it if any case of it is in f.
func folded(f func(rune) bool) func(rune) bool {
	return func(r rune) bool {
		if f(r) {
			return true
		}
		for c := unicode.SimpleFold(r); c != r; c = unicode.SimpleFold(c) {
			if f(c) {
				return true
			}
		}
		return false
	}
}

// property reads a Unicode property after its colon: Lu, !Lu (not Lu),
// Letter, Latin, or Script<Latin>.
func (p *parser) property() func(rune) bool {
	neg := p.eat("!")
	p.tight("<:")
	name := p.ident()
	var f func(rune) bool
	var ok bool
	if looseName(name) == "script" && p.eat("<") {
		script := p.ident()
		p.expect(">")
		if f, ok = unicodeScript(script); !ok {
			p.fail("there's no Unicode script %s, as in <:Script<%s>>: see Go's unicode.Scripts", script, script)
		}
	} else if f, ok = unicodeProperty(name); !ok {
		p.fail("there's no Unicode property %s, as in <:%s>: use a category (Lu, Letter), a script (Latin) or a binary property (White_Space, Alpha)", name, name)
	}
	if neg {
		return not(f)
	}
	return f
}

// set reads the inside of [ ... ]: characters, ranges such as a..z, and
// escapes, with whitespace ignored. A # is a character here, as in Raku,
// not the start of a comment: <[+#]> matches either.
//
// It gives the set under :i too, which folds the case of everything in it but
// a character by its number, \x[41], outside a range. It also says what Raku
// makes of it.
func (p *parser) set() (in, inCI func(rune) bool, kind setKind) {
	var parts, partsCI []func(rune) bool
	add := func(f, ci func(rune) bool) { parts, partsCI = append(parts, f), append(partsCI, ci) }
	tests, chars := 0, 0
	for first := true; ; first = false {
		p.spaces()
		if p.eof() {
			p.fail("unterminated character class")
		}
		if p.eat("]") {
			break
		}
		if p.peek("-") && !first {
			at := p.i
			p.i++
			if p.spaces(); !p.peek("]") {
				p.i = at
				p.fail(`a range is written with .., as in <[a..z]>: for a - of its own, write \-, or put it first or last`)
			}
			p.i = at
		}
		var lo rune
		numbered := false
		if c, ok := p.escapedInSet(); ok {
			lo = c
		} else if p.eat(`\x`) {
			rs := p.numbered()
			// The last may start a range, whose ends are as written.
			p.spaces()
			if last := len(rs) - 1; p.atRange() {
				if last > 0 {
					p.fail(`a range starts at one character, as \x[41]..\x[5A]`)
				}
				rs = append(composed(rs[:last]), rs[last])
			} else {
				rs = composed(rs)
			}
			for _, r := range rs[:len(rs)-1] {
				chars = 1
				is := func(c rune) bool { return c == r }
				add(is, is)
			}
			lo, numbered = rs[len(rs)-1], true
		} else if p.eat(`\`) {
			switch e := p.src[min(p.i, len(p.src)-1)]; {
			case strings.ContainsRune("dsw", e):
				tests++
			case strings.ContainsRune("DSW", e):
				tests++
				kind = notEscape
			case unicode.IsUpper(e):
				tests++
			default:
				chars = 1
			}
			ci := folded
			if p.peek("X") {
				ci = func(f func(rune) bool) func(rune) bool { return f }
			}
			f := p.escape()
			add(f, ci(f))
			if p.spaces(); p.atRange() {
				p.fail("a range starts and ends at one character, which an escape such as \\d isn't")
			}
			continue
		} else {
			lo = p.src[p.i]
			p.i++
		}
		p.spaces()
		if p.atRange() {
			p.eat("..")
			p.spaces()
			var hi rune
			if c, ok := p.escapedInSet(); ok {
				hi = c
			} else if p.eat(`\x`) {
				rs := p.numbered()
				if len(rs) > 1 {
					p.fail(`a range ends at one character, as \x[41]..\x[5A]`)
				}
				hi = rs[0]
			} else {
				if p.eat(`\`) && !p.eof() {
					if e := p.src[p.i]; strings.ContainsRune("bBcCoOfF0", e) {
						p.fail(`\%c isn't supported`, e)
					}
					p.fail("a range starts and ends at one character, which an escape such as \\d isn't")
				}
				if p.eof() {
					p.fail("unterminated character class")
				}
				hi = p.src[p.i]
				p.i++
			}
			if hi < lo {
				p.fail("the range %c..%c is the wrong way round", lo, hi)
			}
			f := func(r rune) bool { return r >= lo && r <= hi }
			add(f, folded(f))
			tests++
			continue
		}
		chars = 1
		is := func(r rune) bool { return r == lo }
		if numbered {
			add(is, is)
		} else {
			add(is, folded(is))
		}
	}
	if tests+chars > 1 {
		kind = manyTests
	}
	anyOf := func(parts []func(rune) bool) func(rune) bool {
		return func(r rune) bool {
			return slices.ContainsFunc(parts, func(f func(rune) bool) bool { return f(r) })
		}
	}
	return anyOf(parts), anyOf(partsCI), kind
}

// escapedInSet reads a \ and what follows it in a set, if that's one character: one
// that isn't a letter, even a space; \t, \r or \e; or a letter that means nothing after
// a \, which is itself in a set, though outside one it's an error, as in Raku.
func (p *parser) escapedInSet() (r rune, ok bool) {
	if !p.peek(`\`) || p.i+1 >= len(p.src) {
		return 0, false
	}
	r = p.src[p.i+1]
	var next rune
	if p.i+2 < len(p.src) {
		next = p.src[p.i+2]
	}
	switch {
	case strings.ContainsRune("xX", r) && (next == '[' || isHexDigit(next)), strings.ContainsRune("dDwWsShHvVnNTREbBfFoOcC0", r):
		return 0, false
	case r == 't':
		r = '\t'
	case r == 'r':
		r = '\r'
	case r == 'e':
		r = 0x1b
	}
	p.i += 2
	return r, true
}

// atRange reports whether a .. that makes a range comes next in a set. With only
// the ] after it, it's two full stops, as in Raku.
func (p *parser) atRange() bool {
	if !p.peek("..") {
		return false
	}
	at := p.i
	defer func() { p.i = at }()
	p.i += 2
	p.spaces()
	return !p.peek("]")
}

// setKind is what Raku makes of a set, [ ... ], in a character class: a test
// of one character, or of several in turn, as each range and each escape
// such as \d is one, and the characters on their own are one more.
type setKind int

const (
	oneTest setKind = iota
	manyTests
	notEscape // one test, \D, \S or \W
)
