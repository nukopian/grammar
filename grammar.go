// Package grammar brings Raku-style grammars to Go: named rules that call
// each other, parse text into a tree of matches, and hand each match to an
// action that turns it into a value. Matches come back as scalar values, so
// At, Or and To work on them as on any other, unless you ask for native ones,
// which are plain Go values, and sooner: with ParseNative and the calls like
// it, or from every call, by declaring the grammar with Native.
//
// Write a grammar in Raku syntax and Compile it, or build one in Go with
// New, Token, Regex and this package's node functions. Both give the same
// Grammar.
//
// A scalar match is a hash of its captures, by name, with its own text under the
// key "~", as Raku's ~$/ is the text of a match. So m.At("unit") is the
// <unit> match, and m.At("unit.~") the text it matched.
//
// Nothing here is safe for concurrent use while a grammar is being built;
// a finished grammar may be used to parse from several goroutines.
package grammar

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"

	"github.com/nukopian/scalar"
)

// Grammar is a set of named rules, and the grammars it extends, if any.
// Rules are looked up by name when they're called, starting from the
// grammar being parsed with, so a rule in an extension overrides the rule of
// the same name wherever a parent calls it.
type Grammar struct {
	name     string
	parents  []*Grammar
	mro      []*Grammar // where to look for a rule, in order: g, then its parents, by C3
	rules    map[string]*rule
	role     bool
	fromRole map[string]string           // rule name → the role it was composed from
	unread   atomic.Pointer[unreadEntry] // see unread
	checked  atomic.Uint64               // the generation at which Check last passed
	asks     atomic.Bool                 // whether a native code assertion is in a rule, as of checked
	starts   atomic.Pointer[startsEntry]
	protos   sync.Map  // proto name → *ruleEntry
	reread   sync.Map  // *rule → *ruleEntry; see asHere
	afters   sync.Map  // lookKey → *lookInfo, for lookbehinds; see lookbehind.go
	states   sync.Pool // finished states, to search with again; see done
}

// generation counts changes to any grammar's rules, and to any word list's
// phrases. A grammar's Check result, and what a search works out from it,
// stand until it changes, as a grammar's rules include its parents' and its
// roles', and the lists they use.
var generation atomic.Uint64

// rule is a node with a name, and how it's to be matched.
type rule struct {
	name    string
	body    Node
	ratchet bool
	sc      *scope
	words   *WordList // the list the body is, if it's nothing else
	code    bool      // a code assertion is in the body; see start
	params  []param   // nil if it takes none; see params.go
	vars    []string  // its parameters' names and those it declares, or nil; see vars.go

	// A proto, proto token period {*}, has variants: rules named
	// period:sym<…>, base period and sym what's between the brackets. A
	// proto's rule as lookup returns it lists the variants the grammar can
	// see, and its body is an alternation of them, for Check and the like.
	proto    bool
	variants []*rule
	base     string
	sym      string
	seq      uint64 // the order rules were declared in, for ties between variants

	// tests are the built-in rules, such as alpha, that a class in the body tests for
	// without a call, as <+alpha> does, and again reads the rule afresh with those in
	// own called instead. Both are nil if there are none; see asHere.
	tests []string
	again func(own map[string]bool) *rule
}

// ruleSeq numbers rules as they're declared.
var ruleSeq atomic.Uint64

// splitSym splits a variant's name, period:sym<hour> or op:sym«->», into
// its proto's name and its sym.
func splitSym(name string) (base, sym string, ok bool) {
	i := strings.Index(name, ":sym")
	if i <= 0 {
		return "", "", false
	}
	rest := name[i+len(":sym"):]
	for _, q := range [][2]string{{"<", ">"}, {"«", "»"}} {
		if strings.HasPrefix(rest, q[0]) && strings.HasSuffix(rest, q[1]) && len(rest) > len(q[0])+len(q[1]) {
			return name[:i], rest[len(q[0]) : len(rest)-len(q[1])], true
		}
	}
	return "", "", false
}

// New returns an empty grammar called name. Raku's built-in rules, such as
// <ws>, <alpha> and <digit>, are already there.
func New(name string) *Grammar {
	return newGrammar(name, builtins)
}

// Extend returns an empty grammar called name that inherits g's rules, as
// grammar name is g { ... } does. With more grammars, it inherits theirs
// too, as grammar name is g is a is b { ... } does.
//
// A rule is looked up in the new grammar, then its parents, in the order
// Raku looks up a class's methods, C3: each parent before the grammars it
// extends, and parents in the order given. So in a diamond, where L and R
// both extend Base, a grammar that is L is R looks in L, R, then Base, and
// R's version of a rule beats Base's, though L comes first. A grammar's
// own rules, and those of its roles, beat every parent's.
//
// As in Raku, giving a parent twice, giving a role, or giving parents in
// an order that contradicts their own, as is Base is L where L is Base,
// panics.
func (g *Grammar) Extend(name string, more ...*Grammar) *Grammar {
	return newGrammar(name, append([]*Grammar{g}, more...)...)
}

// newGrammar returns an empty grammar called name extending parents, and
// works out the order its rules are looked up in.
func newGrammar(name string, parents ...*Grammar) *Grammar {
	g := &Grammar{name: name, parents: parents, rules: map[string]*rule{}, fromRole: map[string]string{}}
	for i, p := range parents {
		if p.role {
			panic(fmt.Sprintf("grammar %s: %s is a role: use does", name, p.name))
		}
		if slices.Contains(parents[:i], p) {
			panic(fmt.Sprintf("grammar %s already has parent %s", name, p.name))
		}
	}
	mro, err := linearise(g)
	if err != nil {
		panic(fmt.Sprintf("grammar %s: %v", name, err))
	}
	g.mro = mro
	return g
}

// linearise returns g and its ancestors in C3 order, as Raku orders a
// class's: g, then the merge of its parents' orders and the list of its
// parents. The merge takes the first grammar at the head of a list that
// isn't in the tail of any, until all are taken; if none can be taken,
// the parents' orders contradict each other.
func linearise(g *Grammar) ([]*Grammar, error) {
	var lists [][]*Grammar
	for _, p := range g.parents {
		lists = append(lists, slices.Clone(p.mro))
	}
	lists = append(lists, slices.Clone(g.parents))
	out := []*Grammar{g}
	for {
		lists = slices.DeleteFunc(lists, func(l []*Grammar) bool { return len(l) == 0 })
		if len(lists) == 0 {
			return out, nil
		}
		var next *Grammar
		for _, l := range lists {
			inTail := slices.ContainsFunc(lists, func(o []*Grammar) bool { return slices.Contains(o[1:], l[0]) })
			if !inTail {
				next = l[0]
				break
			}
		}
		if next == nil {
			return nil, fmt.Errorf("can't order its parents: their own orders contradict each other (C3)")
		}
		out = append(out, next)
		for i, l := range lists {
			if l[0] == next {
				lists[i] = l[1:]
			}
		}
	}
}

// NewRole returns an empty role called name: a library of rules to compose
// into grammars with Does, as Raku's role is. A role's rules may call rules
// it doesn't have, for the grammars it's composed into to provide.
func NewRole(name string) *Grammar {
	g := New(name)
	g.role = true
	return g
}

// IsRole reports whether g is a role.
func (g *Grammar) IsRole() bool { return g.role }

// Does composes roles into g, as grammar g does role { ... } does: their
// rules become g's own, so they can call g's rules and g's extensions can
// override them. A rule g defines itself, before or after, wins over a
// role's. Two roles with a rule of the same name panic, unless g defines
// that rule itself, as Raku requires.
func (g *Grammar) Does(roles ...*Grammar) *Grammar {
	for _, role := range roles {
		if !role.role {
			panic(fmt.Sprintf("grammar %s: %s is a grammar, not a role; use Extend", g.name, role.name))
		}
		for _, name := range slices.Sorted(maps.Keys(role.rules)) {
			from, composed := g.fromRole[name]
			if _, own := g.rules[name]; own && !composed {
				continue
			}
			if composed && from != role.name {
				panic(fmt.Sprintf("grammar %s: rule %s is in both %s and %s; define it in %s to choose",
					g.name, name, from, role.name, g.name))
			}
			g.rules[name] = role.rules[name]
			g.fromRole[name] = role.name
		}
	}
	generation.Add(1)
	return g
}

// Name returns the grammar's name.
func (g *Grammar) Name() string { return g.name }

// Token adds a rule that doesn't backtrack, as Raku's token does.
func (g *Grammar) Token(name string, body Node) *Grammar { return g.add(name, body, true) }

// Proto declares name a proto, as proto token name {*} does: a family of
// rules, the variants, each named name:sym<…> and added with Token or
// Regex, which extensions and roles can add to without changing the
// grammar that declares it. A call to <name> tries the variants the
// grammar being parsed with can see, its own, its parents' and its
// roles', in the order Alt tries its branches, and takes the first that
// matches. As in Raku, it never tries another after that, even in a regex,
// though a variant that's a regex can match another way there. The match
// is the variant's, captured under name, and the action that runs is the
// variant's: a method named after both, such as PeriodSymHour for
// period:sym<hour>, or in a map, "period:sym<hour>". An extension's variant
// of the same sym replaces its parent's. Sym is <sym>.
func (g *Grammar) Proto(name string) *Grammar {
	if old, ok := g.rules[name]; ok && !old.proto && g.fromRole[name] == "" {
		panic(fmt.Sprintf("grammar %s: %s is a rule already, so it can't be a proto", g.name, name))
	}
	g.rules[name] = &rule{name: name, proto: true, ratchet: true, body: newAlt(nil), sc: newScope(newAlt(nil)), seq: ruleSeq.Add(1)}
	delete(g.fromRole, name)
	generation.Add(1)
	return g
}

// Regex adds a rule that backtracks, as Raku's regex does.
func (g *Grammar) Regex(name string, body Node) *Grammar { return g.add(name, body, false) }

func (g *Grammar) add(name string, body Node, ratchet bool) *Grammar {
	g.rules[name] = g.newRule(name, body, ratchet)
	delete(g.fromRole, name)
	generation.Add(1)
	return g
}

// newRule makes a rule for g, without adding it.
func (g *Grammar) newRule(name string, body Node, ratchet bool) *rule {
	base, sym, variant := splitSym(name)
	if old, ok := g.rules[name]; ok && old.proto && g.fromRole[name] == "" {
		panic(fmt.Sprintf("grammar %s: %s is a proto: its variants are named %s:sym<…>", g.name, name, name))
	}
	sym = nfc(sym)
	var params []param
	if ps, ok := body.(*paramsOf); ok {
		if variant && len(ps.params) > 0 {
			panic(fmt.Sprintf("grammar: %s can't take parameters, as Raku doesn't pass a proto's arguments on to its variants", name))
		}
		body = ps.inner
		if len(ps.params) > 0 {
			params = ps.params
		}
	}
	checkValues(body, params, false)
	body, _ = distinct(body, map[*group]bool{}, sym)
	if !variant {
		walk(body, func(n Node) {
			if _, ok := n.(symText); ok {
				panic(fmt.Sprintf("grammar %s: rule %s has <sym>, which is only for a rule named name:sym<…>", g.name, name))
			}
		})
	}
	body = guarded(body)
	list, body := wordsIn(body)
	return &rule{name: name, body: body, ratchet: ratchet, sc: newScope(body), words: list,
		code: hasCode(body), params: params, vars: varNames(params, body), base: base, sym: sym, seq: ruleSeq.Add(1)}
}

func (g *Grammar) lookup(name string) *rule {
	for _, gg := range g.mro {
		if r, ok := gg.rules[name]; ok {
			if r.proto {
				return g.protoRule(name)
			}
			return g.asHere(r)
		}
	}
	return nil
}

// ruleEntry is a rule made for a grammar from others', and the generation it was
// made at, as it stands until a grammar changes.
type ruleEntry struct {
	gen uint64
	r   *rule
}

// asHere is r, a rule that g has or inherits, as it is when g is what's being parsed
// with. It's r itself, unless a class in it tests for a built-in rule, as <+alpha>
// does, that g has its own version of, which r's own grammar hadn't. As in Raku, the
// class then calls that one.
func (g *Grammar) asHere(r *rule) *rule {
	if r.tests == nil {
		return r
	}
	gen := generation.Load()
	if e, ok := g.reread.Load(r); ok && e.(*ruleEntry).gen == gen {
		return e.(*ruleEntry).r
	}
	here := r
	own := map[string]bool{}
	for _, name := range r.tests {
		if g.overrides(name) {
			own[name] = true
		}
	}
	if len(own) > 0 {
		here = r.again(own)
		here.seq = r.seq
	}
	g.reread.Store(r, &ruleEntry{gen, here})
	return here
}

// overrides reports whether g has a rule of its own, or a parent's, in place of the
// built-in one called name.
func (g *Grammar) overrides(name string) bool {
	for _, gg := range g.mro {
		if _, ok := gg.rules[name]; ok {
			return gg != builtins
		}
	}
	return false
}

// protoRule returns the proto name as g sees it: with every variant in g,
// its parents and its roles, an extension's replacing its parent's of the
// same sym, in the order they were declared. It's kept until a grammar
// changes.
func (g *Grammar) protoRule(name string) *rule {
	gen := generation.Load()
	if e, ok := g.protos.Load(name); ok && e.(*ruleEntry).gen == gen {
		return e.(*ruleEntry).r
	}
	var vs []*rule
	seen := map[string]bool{}
	for _, gg := range g.mro {
		for _, r := range gg.rules {
			if r.base == name && !seen[r.name] {
				seen[r.name] = true
				vs = append(vs, g.asHere(r))
			}
		}
	}
	slices.SortFunc(vs, func(a, b *rule) int { return cmp.Compare(a.seq, b.seq) })
	variants := make([]Node, len(vs))
	for i, v := range vs {
		variants[i] = Silent(v.name)
	}
	calls := newAlt(variants)
	r := &rule{name: name, proto: true, variants: vs, ratchet: true, body: calls, sc: newScope(calls)}
	g.protos.Store(name, &ruleEntry{gen, r})
	return r
}

// rakuBuiltIns are the rules that every grammar has in Raku, and doesn't here, each
// with what to write instead.
var rakuBuiltIns = map[string]string{
	"ident": `<alpha>\w*`, "xdigit": "<[0..9 a..f A..F]>", "blank": `\h`, "cntrl": "<:Cc>",
	"graph": "<+alnum +punct>", "print": "<-:C>, which is nearly the same", "wb": "[<<|>>]", "ww": `<?after \w><?before \w>`,
	"same": `(.)$0 for the two characters`, "at": "", "before": "<?before …>", "after": "<?after …>",
}

// rakuBuiltIn is what to say of a call to name, if Raku has a rule of that name.
func rakuBuiltIn(name string) string {
	instead, ok := rakuBuiltIns[name]
	switch {
	case !ok:
		return ""
	case instead == "":
		return " here, as it does in Raku"
	}
	return " here, as it does in Raku: write " + instead
}

// Check reports the first call to a rule that doesn't exist, or with more
// or fewer arguments than it takes, and the first
// left-recursive rule: one that can call itself again, directly or through
// other rules, before matching any text, and so would recurse for ever. A
// role may call rules it doesn't have, so Check doesn't check roles.
func (g *Grammar) Check() error {
	if g.role {
		return nil
	}
	names := g.ruleNames()
	for _, name := range names {
		var err error
		walk(g.lookup(name).body, func(n Node) {
			c, ok := n.(*call)
			if !ok || err != nil {
				return
			}
			if r := g.lookup(c.name); r == nil {
				err = fmt.Errorf("grammar %s: rule %s calls <%s>, which doesn't exist%s", g.name, name, c.name, rakuBuiltIn(c.name))
			} else if wrong := r.wrongArgs(len(c.args)); wrong != "" {
				err = fmt.Errorf("grammar %s: rule %s calls %s", g.name, name, wrong)
			}
		})
		if err != nil {
			return err
		}
	}
	return g.leftRecursion(names)
}

// asksNatively reports whether a native code assertion is in any of g's
// rules.
func (g *Grammar) asksNatively() bool {
	found := false
	for _, gg := range g.mro {
		for _, r := range gg.rules {
			walk(r.body, func(n Node) {
				c, ok := n.(*code)
				found = found || ok && c.isNative()
			})
		}
	}
	return found
}

// ruleNames returns the names of every rule g has, its parents' included,
// sorted.
func (g *Grammar) ruleNames() []string {
	var names []string
	for _, gg := range g.mro {
		for name := range gg.rules {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// leftRecursion reports a cycle of rules that call each other without
// matching any text in between. It works out which rules can match empty
// text, then which rules each rule can call at the position it starts, and
// looks for a cycle among those calls.
func (g *Grammar) leftRecursion(names []string) error {
	empty := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for _, name := range names {
			if !empty[name] && canBeEmpty(g.lookup(name).body, empty) {
				empty[name], changed = true, true
			}
		}
	}
	const (
		unvisited = iota
		visiting
		visited
	)
	state := map[string]int{}
	var path []string
	var visit func(name string) []string
	visit = func(name string) []string {
		switch state[name] {
		case visiting:
			return append(slices.Clone(path[slices.Index(path, name):]), name)
		case visited:
			return nil
		}
		state[name] = visiting
		path = append(path, name)
		for _, next := range leftCalls(g.lookup(name).body, empty, nil) {
			if cycle := visit(next); cycle != nil {
				return cycle
			}
		}
		path = path[:len(path)-1]
		state[name] = visited
		return nil
	}
	for _, name := range names {
		if cycle := visit(name); cycle != nil {
			return fmt.Errorf("grammar %s: rule %s is left-recursive: %s calls itself again before matching any text",
				g.name, cycle[0], strings.Join(cycle, " → "))
		}
	}
	return nil
}

// canBeEmpty reports whether n can match empty text, given which rules can.
// For a regex, it asks whether the regex can match empty text anywhere,
// such as (?=x) before an x; see reCanBeEmpty.
func canBeEmpty(n Node, empty map[string]bool) bool {
	switch n := n.(type) {
	case lit:
		return len(n.rs) == 0
	case re:
		return n.empty
	case anchor, *look, *code, *myVar, backref:
		return true // a backreference's capture may have matched nothing
	case seq:
		return !slices.ContainsFunc(n, func(c Node) bool { return !canBeEmpty(c, empty) })
	case *goal:
		return canBeEmpty(n.seq(), empty)
	case patterns:
		return slices.ContainsFunc(n.l.nodes, func(c Node) bool { return canBeEmpty(c, empty) })
	case conj:
		// Its branches match the same text, so all or none are empty.
		return !slices.ContainsFunc(n, func(c Node) bool { return !canBeEmpty(c, empty) })
	case *alt, first:
		return slices.ContainsFunc(children(n), func(c Node) bool { return canBeEmpty(c, empty) })
	case *Quant:
		return n.min == 0 || canBeEmpty(n.item, empty) && (n.sep == nil || n.min == 1 || canBeEmpty(n.sep, empty))
	case *call:
		return empty[n.name]
	case *group, *named, *mode, commit:
		return canBeEmpty(children(n)[0], empty)
	}
	// A class, or words. A variable could be empty too, but it's only a
	// guess, and a rule for nested brackets, $open [ <nest($open, $close)> |
	// \w ]* $close, would be called left-recursive for it. One that is, as
	// it's called with nothing, reaches DepthLimit.
	return false
}

// leftCalls appends the rules n can call at the position it starts.
func leftCalls(n Node, empty map[string]bool, out []string) []string {
	switch n := n.(type) {
	case *call:
		return append(out, n.name)
	case *goal:
		return leftCalls(n.seq(), empty, out)
	case seq:
		for _, c := range n {
			out = leftCalls(c, empty, out)
			if !canBeEmpty(c, empty) {
				break
			}
		}
	case *Quant:
		out = leftCalls(n.item, empty, out)
		if n.sep != nil && (n.sepFirst() || canBeEmpty(n.item, empty)) {
			out = leftCalls(n.sep, empty, out)
		}
	default:
		for _, c := range children(n) {
			out = leftCalls(c, empty, out)
		}
	}
	return out
}

func walk(n Node, f func(Node)) {
	f(n)
	for _, c := range children(n) {
		walk(c, f)
	}
}

// StepLimit caps the steps one call of Parse, Subparse, Find, FindAll,
// Split, ParseErr or SubparseErr may take, so that a regex rule that
// backtracks badly can't hang the program on an unexpected text, as
// scalar.RegexTimeout does for scalar's regexes. A step is a repeat taking
// an item, an alternation, a rule call, a lookbehind trying a start, or a
// word list's search for a joined spelling trying a place. Past
// the limit, the call panics with a *StepLimitError; ParseErr, SubparseErr,
// FindErr and FindAllErr return it instead. Zero or less means no limit. Set
// it at startup, before matching.
//
// A step takes 30 to 70ns on an Apple M2, so the default is about half a
// second. The job-posting grammars here take at most a few hundred thousand
// steps a call.
var StepLimit = 10_000_000

// DepthLimit caps how deeply one call of Parse, Subparse, Find, FindAll,
// Split, ParseErr or SubparseErr may recurse. Matching recurses as it
// goes, a level or so for each item matched, so a long enough match, such
// as a* over a few hundred thousand a's, would run out of stack, and Go
// ends the program when that happens, with no chance to recover. Past the
// limit, the call panics with a *DepthLimitError instead, as StepLimit's
// does; ParseErr, SubparseErr, FindErr and FindAllErr return it. Zero or
// less means no limit. Set it at startup, before matching.
//
// Each level takes at most about 1 KB of stack, measured over a range of
// grammars, so the default, 250,000 levels, stays within a quarter of Go's
// default stack limit (1 GB on 64-bit systems), and lets a* or .* match
// about 125,000 characters. A program that raises the stack limit with
// debug.SetMaxStack can raise this too.
var DepthLimit = 250_000

// DepthLimitError says a match recursed past DepthLimit. When it's
// returned, as from ParseErr, it also says where: the rule being matched,
// and where in the text its match started.
type DepthLimitError struct {
	Grammar string
	Limit   int

	// Rule is the rule being matched, such as amount, or amount:sym<range>
	// for a proto's variant. It's empty, and the place 0, in a panic, unless
	// the match was traced: knowing it costs every match a little.
	Rule   string
	Offset int // characters (runes) from the start of the text
	Line   int // from 1
	Column int // from 1, in characters
}

func (e *DepthLimitError) Error() string {
	return fmt.Sprintf("grammar %s: match too deep: gave up after %d levels%s (see DepthLimit)",
		e.Grammar, e.Limit, limitWhere(e.Rule, e.Line, e.Column))
}

// StepLimitError says a match ran past StepLimit. When it's returned, as
// from ParseErr, it also says where: the rule being matched, and where in
// the text its match started. That's the rule to look at first, but the
// steps may have been spent anywhere since the match began.
type StepLimitError struct {
	Grammar string
	Limit   int

	// Rule is the rule being matched, such as amount, or amount:sym<range>
	// for a proto's variant. It's empty, and the place 0, in a panic, unless
	// the match was traced: knowing it costs every match a little.
	Rule   string
	Offset int // characters (runes) from the start of the text
	Line   int // from 1
	Column int // from 1, in characters
}

func (e *StepLimitError) Error() string {
	return fmt.Sprintf("grammar %s: match too long: gave up after %d steps%s (see StepLimit)",
		e.Grammar, e.Limit, limitWhere(e.Rule, e.Line, e.Column))
}

// limitWhere is where a limit error was reached, for its message, or
// nothing when that isn't known.
func limitWhere(rule string, line, column int) string {
	if rule == "" {
		return ""
	}
	return fmt.Sprintf(", in %s from line %d, column %d", rule, line, column)
}

// Option changes how Parse, Subparse, Find and FindAll match.
type Option func(*options)

type options struct {
	rule       string
	actions    *actions
	pos        int  // where to start, in runes of the NFC text
	overlap    bool // Overlap, or Outermost
	outermost  bool // Outermost
	exhaustive bool // Exhaustive
	onNodes    bool // what's made is kept on the matches; see builder
	trace      io.Writer
	args       []val // Args
	vars       *vars // With
}

// Pos starts matching n characters into the text (of its NFC form, as
// grammars match it), as Raku's :pos does: Parse and Subparse match from
// there, Parse still to the end; Find, FindAll and Split search from
// there. What's before is still there for a lookbehind or a word boundary
// to look at, and the match's positions are still the whole text's. A Pos
// past the end matches nothing; one before the start panics.
func Pos(n int) Option { return func(o *options) { o.pos = n } }

// Overlap has FindAll find a match from each position where one starts, as
// Raku's :ov (:overlap) does, rather than going on from the end of the last
// one: in "in this role you will need", a list with "in this role you will"
// and "you will need" finds both. Each is the match Find would find there,
// so at most one starts at each position. The other methods ignore it, as
// Raku's .parse, .subparse and .split take no :ov, and Find's first match
// is the same either way.
func Overlap() Option { return func(o *options) { o.overlap = true } }

// Outermost has FindAll find the matches Overlap finds, less each one
// wholly inside another, so it implies Overlap. In "in this role you will
// need", "you will need" reaches past the end of "in this role you will"
// and is kept; in "Company Profile", "profile" lies inside "company
// profile" and isn't, so it can't outweigh the phrase it's part of. An
// empty match at another's end is inside it. Raku has no such adverb; the
// other methods ignore it, as they do Overlap.
func Outermost() Option {
	return func(o *options) { o.overlap, o.outermost = true, true }
}

// Exhaustive has FindAll find every way of matching from each position where
// one starts, in the order the matcher tries them, as Raku's :ex
// (:exhaustive) does: with regex { a+ }, "aaa" gives "aaa", "aa" and "a"
// from the start, then "aa" and "a", then "a". Overlap gives only the first
// from each. Two ways of matching the same text are two matches, as in Raku,
// and may differ in their captures. A token never gives anything back, so it
// matches in one way from each position, and so does a word list.
//
// The ways can double with each character, as for regex { [ a | a ]+ }, and
// each is kept, so give it short texts, or a grammar with few ways of
// matching. Each counts towards StepLimit by its size, ten steps or more, so
// a search that finds far too many stops there.
//
// The other methods ignore it, as they do Overlap, which it includes.
// Outermost asks for the opposite, so giving both panics. An action runs once
// for each match and capture, though several matches may share a capture.
func Exhaustive() Option { return func(o *options) { o.exhaustive = true } }

// Rule starts the match at the named rule instead of TOP, as :rule does.
func Rule(name string) Option { return func(o *options) { o.rule = name } }

// Actions has a's methods turn matches into values, as :actions does. When
// a rule matches, the method named after it is called with the match, and
// what it returns is the match's made value: rule amount calls Amount, and
// pay-range and pay_range call PayRange. Methods must be
// func(*scalar.SV) any, or native, as below; rules without a method are
// left alone. A map[string]func(*scalar.SV) any, keyed by rule name, works
// too, a map of any other type panics, and nil means no actions. Methods may
// have value or pointer receivers, whether a is a value or a pointer.
//
// A native action, func(grammar.Match) any, is given a Match, which costs
// much less than scalar data, and is best with ParseNative and the other
// native calls. Its map is a map[string]func(grammar.Match) any, and a
// value's methods may be of both forms. Either form works with any call:
// given to Parse, a native action's value is made, as a scalar one's is, and
// given to ParseNative, a scalar action has scalar data built for it alone.
//
// Actions run once the whole match has succeeded, innermost first, so a
// method can read its subrules' made values. For a rule whose body is a word
// list, perhaps beside lookarounds (see WordList), made already holds the
// canonical value when its action runs, and the action may replace it. Raku runs them as each rule
// matches, even for matches it later backtracks out of; that's only
// visible to actions with side effects.
//
// The match has its own copy of a scalar hash or array an action returns, so
// an action can return one it keeps, from several goroutines at once. One
// with autovivification off already is shared, not copied, which suits a
// big table: make it read-only once, before parsing, with
// Autovivify(false).Lock(), as goroutines can't safely read one that isn't
// locked. ParseNative and the other native calls copy nothing.
//
// A scalar action can write to the match it's given, too. What it writes is in
// Parse's match, and seen by the scalar actions above it, but a native match
// doesn't have it. Return a value instead, and it's made either way.
func Actions(a any) Option {
	return func(o *options) {
		o.actions = newActions(a)
		o.onNodes = o.actions != nil && len(o.actions.natives) > 0
	}
}

// Parse matches the whole of text, as Raku's .parse does, and returns the
// match, or undef if text doesn't match.
func (g *Grammar) Parse(text string, opts ...Option) *scalar.SV {
	o, in := g.prepare(opts), []rune(nfc(text))
	if o.pos > len(in) {
		return noMatch()
	}
	st := g.newState(in)
	defer g.done(st)
	return st.result(g.runState(st, o.pos, true, o))
}

// Subparse matches from the start of text, without needing to reach the
// end, as Raku's .subparse does.
func (g *Grammar) Subparse(text string, opts ...Option) *scalar.SV {
	o, in := g.prepare(opts), []rune(nfc(text))
	if o.pos > len(in) {
		return noMatch()
	}
	st := g.newState(in)
	defer g.done(st)
	return st.result(g.runState(st, o.pos, false, o))
}

// Find returns the first match anywhere in text, or undef.
func (g *Grammar) Find(text string, opts ...Option) *scalar.SV {
	// Small enough to be inlined, so that a caller that only
	// asks whether there's a match has the undef on its stack.
	if m := g.find(text, opts); m != nil {
		return m
	}
	m := lockedUndef // as noMatch, which would make this too big
	return &m
}

// find is Find, but nil when there's no match.
func (g *Grammar) find(text string, opts []Option) *scalar.SV {
	o := g.prepare(opts)
	in, ok := g.read(o.rule, text)
	if !ok {
		return nil
	}
	st := g.newState(in)
	defer g.done(st)
	if m := g.findIn(st, o); m != nil {
		return st.result(m)
	}
	return nil
}

// findIn is the first match in st's text, or nil.
func (g *Grammar) findIn(st *state, o options) *mnode {
	sc := g.scanner(o.rule, st.in)
	for from := sc.next(o.pos); from <= sc.last; from = sc.next(from + 1) {
		if m := g.runState(st, from, false, o); m != nil {
			return m
		}
	}
	return nil
}

// FindAll returns every match in text, left to right and not overlapping,
// unless Overlap, Outermost or Exhaustive is given.
func (g *Grammar) FindAll(text string, opts ...Option) *scalar.AV {
	// Small enough to be inlined, as Find is, for the empty array.
	if all := g.findAll(text, opts); all != nil {
		return all
	}
	return &scalar.AV{}
}

// findAll is FindAll, but nil when the text is rejected.
func (g *Grammar) findAll(text string, opts []Option) *scalar.AV {
	o := g.prepare(opts)
	in, ok := g.read(o.rule, text)
	if !ok {
		return nil
	}
	all := scalar.Array()
	st := g.newState(in)
	defer g.done(st)
	g.findAllIn(st, o, func(m *mnode) { all.Push(st.result(m)) })
	return all
}

// findAllIn gives found each match in st's text that FindAll returns, as
// it's found.
func (g *Grammar) findAllIn(st *state, o options, found func(*mnode)) {
	sc := g.scanner(o.rule, st.in)
	if o.exhaustive {
		// Each position's matches are handed on once it has been tried in
		// every way, so no action runs in the middle of matching.
		var ways []*mnode
		st.ways = &ways
		for from := sc.next(o.pos); from <= sc.last; from = sc.next(from + 1) {
			ways = ways[:0]
			g.runState(st, from, false, o)
			for _, m := range ways {
				found(m)
			}
		}
		return
	}
	// end is the furthest end of the matches so far. Overlap's matches
	// come in order of where they start, one from each position, so a
	// match is inside an earlier one exactly when it ends by then.
	end := -1
	for from := sc.next(o.pos); from <= sc.last; from = sc.next(from) {
		m := g.runState(st, from, false, o)
		if m == nil {
			from++
			continue
		}
		if !o.outermost || m.to > end {
			found(m)
		}
		end = max(end, m.to)
		if o.overlap {
			from++
		} else {
			from = max(m.to, from+1)
		}
	}
}

// Split returns the text between the grammar's matches, with each match's
// text in place between them, as Raku's split with :v does: "a, b" split at
// commas is "a", ", ", "b". The pieces are found as FindAll finds matches,
// and there's always text before the first match and after the last, even
// if it's empty. For a match's captures, use FindAll.
func (g *Grammar) Split(text string, opts ...Option) *scalar.AV {
	pieces := scalar.Array()
	rest := g.split(text, opts, func(before, match string) { pieces.Push(before, match) })
	return pieces.Push(rest)
}

// split gives found each match's text, with the text between it and the one
// before, and returns the text after the last. They come in pairs as adding
// each to an array by itself takes another allocation.
func (g *Grammar) split(text string, opts []Option, found func(before, match string)) string {
	o, in := g.prepare(opts), []rune(nfc(text))
	sc := g.scanner(o.rule, in)
	st := g.newState(in)
	defer g.done(st)
	from := min(o.pos, len(in))
	for at := sc.next(from); at <= sc.last; at = sc.next(at) {
		m := g.runState(st, at, false, o)
		if m == nil {
			at++
			continue
		}
		found(string(in[from:m.from]), string(in[m.from:m.to]))
		from = m.to
		at = max(m.to, at+1)
	}
	return string(in[from:])
}

// prepare applies opts, and panics if Check finds a problem, as a bad regex
// panics in scalar. Check's result is kept until a grammar changes.
func (g *Grammar) prepare(opts []Option) options {
	o := options{rule: "TOP"}
	if len(opts) > 0 {
		o = chosen(opts)
	}
	if o.pos < 0 {
		panic(fmt.Sprintf("grammar %s: Pos(%d) is before the start of the text", g.name, o.pos))
	}
	if gen := generation.Load(); g.checked.Load() != gen {
		if err := g.Check(); err != nil {
			panic(err.Error())
		}
		g.asks.Store(g.asksNatively())
		g.checked.Store(gen)
	}
	if o.actions != nil && (o.exhaustive || g.asks.Load()) {
		// A native assertion can read what an action made, and Exhaustive's
		// matches can share captures, whose actions run once.
		o.onNodes = true
	}
	if o.exhaustive && o.outermost {
		panic(fmt.Sprintf("grammar %s: Exhaustive finds every way of matching, and Outermost leaves out matches inside others: give one or the other", g.name))
	}
	r := g.lookup(o.rule)
	if r == nil {
		panic(fmt.Sprintf("grammar %s: no rule %s", g.name, o.rule))
	}
	if r.params != nil || o.args != nil {
		if wrong := r.wrongArgs(len(o.args)); wrong != "" {
			panic(fmt.Sprintf("grammar %s: this starts at %s: give them with Args", g.name, wrong))
		}
	}
	return o
}

// chosen is the options opts choose. Each is given a pointer, so what it
// points to is on the heap: it's kept from call to call, rather than made
// for each, as a program searching line by line makes many.
func chosen(opts []Option) options {
	p := optionSets.Get().(*options)
	*p = options{rule: "TOP"}
	for _, opt := range opts {
		opt(p)
	}
	o := *p
	*p = options{} // keep nothing alive
	optionSets.Put(p)
	return o
}

var optionSets = sync.Pool{New: func() any { return new(options) }}

// newState starts a match over in, with the step and depth limits in force
// now.
func (g *Grammar) newState(in []rune) *state {
	if fastPaths {
		if st, _ := g.states.Get().(*state); st != nil {
			st.in, st.end, st.limit, st.maxDepth = in, len(in), StepLimit, DepthLimit
			return st
		}
	}
	return &state{in: in, end: len(in), g: g, limit: StepLimit, maxDepth: DepthLimit}
}

// done is finished with st, a state from newState, and keeps it for the
// grammar's next search. That way once's slots and runState's call are
// made once for many searches rather than for each, as when searching a
// posting line by line. Everything else is reset, so a state a limit
// stopped in the middle of a match, as done is deferred, is as good as
// new. A state tracking failures or tracing is made for that alone.
func (g *Grammar) done(st *state) {
	if !fastPaths || st.tr != nil || st.trace != nil {
		return
	}
	if st.top != nil {
		st.top.args = nil
	}
	*st = state{g: g, slots: st.slots, top: st.top, topK: st.topK, rules: st.rules, rulesGen: st.rulesGen}
	g.states.Put(st)
}

// runState matches the rule asked for at one place in the text, and gives its
// match, or nil if it doesn't match there.
func (g *Grammar) runState(st *state, from int, whole bool, o options) *mnode {
	if o.trace != nil && st.trace == nil {
		st.trace = &tracer{w: o.trace}
	}
	st.act, st.vars = o.actions, o.vars
	st.onNodes = o.onNodes
	if !fastPaths {
		var m *mnode
		(&call{name: o.rule, capture: true, args: o.args}).match(st, from, nil, env{}, func(p int, c *capList) bool {
			if whole && p != len(st.in) {
				st.fail(p, aEnd, env{})
				return false
			}
			if st.ways != nil {
				return st.keep(c.m)
			}
			m = c.m
			return true
		})
		return m
	}
	// The call and its continuation are made once for the state, not at
	// every position a search tries.
	if st.top == nil || st.top.name != o.rule {
		st.top = &call{name: o.rule, id: ruleID(o.rule), capture: true}
		st.topK = func(p int, c *capList) bool {
			if st.whole && p != len(st.in) {
				st.fail(p, aEnd, env{})
				return false
			}
			if st.ways != nil {
				return st.keep(c.m)
			}
			st.found = c.m
			return true
		}
	}
	st.whole, st.found, st.top.args = whole, nil, o.args
	st.top.match(st, from, nil, env{}, st.topK)
	m := st.found
	st.found = nil
	return m
}

// keep adds m to the ways of matching from a position, for Exhaustive, and
// reports false, as if it hadn't matched, so that the matcher goes on to
// try the next way. A match costs far more memory than a step of the matcher
// does, and there can be millions, so each counts as steps too, about one
// for each 100 bytes it takes as scalar data. Without that, regex { .* } on
// 6,000 characters took 32 GB to reach StepLimit (measured 2026-12-29).
func (st *state) keep(m *mnode) bool {
	st.steps += m.weight()
	if st.limit > 0 && st.steps > st.limit {
		e := &StepLimitError{Grammar: st.g.name, Limit: st.limit}
		if st.tr != nil || st.trace != nil {
			// No rule is being matched now: it's the whole match's.
			e.Rule, e.Offset = m.rule, m.from
			e.Line, e.Column = lineCol(st.in, m.from)
		}
		panic(e)
	}
	*st.ways = append(*st.ways, m)
	return false
}

// weight is how many steps keeping m counts as: ten for it and for each
// match in it, and one for each 100 characters of their text.
func (m *mnode) weight() int {
	w := 10 + (m.to-m.from)/100
	for c := m.caps; c != nil; c = c.next {
		if c.key != listSpan && c.key != startMark {
			w += c.m.weight()
		}
	}
	return w
}

// ParseErr is Parse, but when the text doesn't match it also returns a
// *ParseError, saying where the parse got furthest and what it expected
// there. Working that out means matching the text again, so it costs
// nothing when the text matches, and Parse never does it.
func (g *Grammar) ParseErr(text string, opts ...Option) (*scalar.SV, error) {
	return g.parseErrScalar(text, true, opts)
}

// SubparseErr is Subparse, with a *ParseError when the text doesn't match,
// as ParseErr has.
func (g *Grammar) SubparseErr(text string, opts ...Option) (*scalar.SV, error) {
	return g.parseErrScalar(text, false, opts)
}

func (g *Grammar) parseErrScalar(text string, whole bool, opts []Option) (match *scalar.SV, err error) {
	err = g.parseErr(text, whole, g.prepare(opts), func(st *state, m *mnode) { match = st.result(m) })
	if match == nil {
		match = noMatch()
	}
	return match, err
}

// parseErr gives found the match of text, with the state it was made in, or
// says why there's none. What found makes of the match is the caller's kind.
func (g *Grammar) parseErr(text string, whole bool, o options, found func(*state, *mnode)) (err error) {
	in := []rune(nfc(text))
	defer func() {
		if e := limitErr(recover()); e != nil {
			err = e
		}
	}()
	if o.pos > len(in) {
		e := newParseError(g.name, in, len(in), nil)
		e.From = len(in)
		return e
	}
	// A traced parse is tracked from the start: it's written once, and shows
	// every branch tried, where Parse skips those it can see won't match.
	if trackLate && o.trace == nil && g.untracked(in, whole, o, found) {
		return nil
	}
	// The text doesn't match, or reached a limit: this says why, or where.
	// It could match now, if an assertion's function doesn't always answer
	// the same, and then that's the answer.
	st := g.newState(in)
	st.tr = &tracker{}
	if m := g.runState(st, o.pos, whole, o); m != nil {
		found(st, m)
		return nil
	}
	e := newParseError(g.name, in, st.tr.far, st.tr.exp)
	e.From = o.pos
	return e
}

// trackLate has ParseErr and SubparseErr match without tracking failures
// first, as most texts match and tracking makes a parse take half as long
// again. Tests turn it off to check that it changes no result.
var trackLate = true

// untracked gives found Parse's match, or Subparse's, of in, and reports
// whether there is one: not if a limit was reached. Only matching's limits are
// taken for that: a panic from an action is the caller's.
func (g *Grammar) untracked(in []rune, whole bool, o options, found func(*state, *mnode)) bool {
	st := g.newState(in)
	defer g.done(st)
	m := func() (m *mnode) {
		defer func() {
			if limitErr(recover()) != nil {
				m = nil
			}
		}()
		return g.runState(st, o.pos, whole, o)
	}()
	if m != nil {
		found(st, m)
	}
	return m != nil
}

// limitErr turns running out of steps or depth, recovered from a panic, into
// an error, for the methods that return one; it panics again with anything
// else. It's nil when nothing was recovered.
func limitErr(r any) error {
	switch e := r.(type) {
	case nil:
		return nil
	case *StepLimitError:
		return e
	case *DepthLimitError:
		return e
	case *VariableError:
		return e
	default:
		panic(e)
	}
}

// FindErr is Find, but when nothing is found it also returns a *ParseError
// saying why: of the attempts at each position, the one that got furthest
// past where it started, where it stopped and what it expected there, as
// ParseErr says for a single parse. From says where that attempt started.
// Raku has nothing like it. Working it out means searching the text again,
// so it costs nothing when there's a match, and Find never does it.
func (g *Grammar) FindErr(text string, opts ...Option) (match *scalar.SV, err error) {
	err = g.findErr(text, opts, false, func() bool {
		match = g.find(text, opts)
		return match != nil
	})
	if match == nil {
		match = noMatch()
	}
	return match, err
}

// FindAllErr is FindAll, with FindErr's *ParseError when there are no
// matches at all.
func (g *Grammar) FindAllErr(text string, opts ...Option) (all *scalar.AV, err error) {
	err = g.findErr(text, opts, true, func() bool {
		all = g.findAll(text, opts)
		return all != nil && all.Length() > 0
	})
	if all == nil {
		all = scalar.Array()
	}
	return all, err
}

// findErr runs search, and says why if it finds nothing or reaches a limit.
// all is whether search looks for every match, or only the first.
func (g *Grammar) findErr(text string, opts []Option, all bool, search func() bool) (err error) {
	defer func() {
		if e := limitErr(recover()); e != nil {
			err = g.limitWhere(e, text, opts, all)
		}
	}()
	if search() {
		return nil
	}
	return g.whyNotFound(text, opts)
}

// limitWhere is e, an error for a limit that Find or FindAll reached, with
// the rule and the place it was reached, as ParseErr's has. Find doesn't
// know them, as knowing costs every match a little, so this searches again,
// tracking them, unless e has them already, as when it was traced. It keeps
// e if the second search reaches no limit, as it could if an assertion's
// function doesn't always answer the same.
func (g *Grammar) limitWhere(e error, text string, opts []Option, all bool) (where error) {
	switch e := e.(type) {
	case *StepLimitError:
		if e.Rule != "" {
			return e
		}
	case *DepthLimitError:
		if e.Rule != "" {
			return e
		}
	case *VariableError:
		if e.Rule != "" {
			return e
		}
	}
	defer func() {
		if again := limitErr(recover()); again != nil {
			where = again
		}
	}()
	o, in := g.prepare(opts), []rune(nfc(text))
	o.trace = nil // the first search was traced already
	sc := g.scanner(o.rule, in)
	st := g.newState(in)
	st.tr = &tracker{}
	if all && o.exhaustive { // the ways are tried again, not kept
		st.ways = new([]*mnode)
	}
	for from := sc.next(o.pos); from <= sc.last; from = sc.next(from) {
		if st.ways != nil {
			*st.ways = (*st.ways)[:0]
		}
		m := g.runState(st, from, false, o)
		switch {
		case m == nil || all && o.overlap:
			from++
		case all:
			from = max(m.to, from+1)
		default:
			return e
		}
	}
	return e
}

// whyNotFound searches text again, tracking failures from each position
// where a match could start, and reports the attempt that got furthest past
// its start, the earlier on a tie. Ranking attempts by where in the text
// they stopped, as a single parse is, would favour those that started late;
// pooling their failures, as one tracker over the whole search would, would
// merge two that stop at the same place, such as one expecting <period>
// after "£45k - £55k" and another expecting <sep> after "£55k". An attempt
// that gets nowhere ranks last, so the many positions that fail at once
// don't crowd out the one that nearly matched. If no position could start a
// match, the report is from an attempt at the first.
func (g *Grammar) whyNotFound(text string, opts []Option) *ParseError {
	o, in := g.prepare(opts), []rune(nfc(text))
	o.trace = nil // Find has traced the search already
	if o.pos > len(in) {
		return newParseError(g.name, in, len(in), nil).searched(in, len(in))
	}
	sc := g.scanner(o.rule, in)
	sc.last = len(in) // try past the needs, for the attempt that got furthest
	st := g.newState(in)
	var best *ParseError
	try := func(from int) {
		st.tr = &tracker{far: from}
		g.runState(st, from, false, o)
		if best == nil || st.tr.far-from > best.Offset-best.From {
			best = newParseError(g.name, in, st.tr.far, st.tr.exp).searched(in, from)
		}
	}
	for from := sc.next(o.pos); from <= len(in); from = sc.next(from + 1) {
		try(from)
	}
	if best == nil {
		try(o.pos)
	}
	return best
}

// ParseError says why a parse failed: the furthest point in the text that
// any part of the grammar reached, and what it expected there. That's
// usually where the mistake is, as everything before it matched something.
// From FindErr and FindAllErr, it says the same of one attempt in a search:
// the one that got furthest past where it started.
type ParseError struct {
	Grammar string
	Offset  int // characters (runes) from the start of the text
	Line    int // from 1
	Column  int // from 1, in characters

	// Expected is what would have matched there, as the grammar writes it:
	// <money> for a rule that couldn't start there, 'text', \d, <[a..z]>,
	// @list, end of text.
	Expected []string

	// Found is the text there, to the end of its line and at most 20
	// characters; empty at the end of a line or of the text.
	Found string

	// From is where the attempt reported started, in characters, so
	// Offset less From is how far it got: Pos, or 0, for ParseErr and
	// SubparseErr; for FindErr and FindAllErr, which try every position,
	// where the attempt reported began, which the message gives too.
	From int

	atEnd                bool
	search               bool // from FindErr or FindAllErr, so the message gives From
	fromLine, fromColumn int
}

// newParseError says where a parse got furthest, and what it expected there.
func newParseError(name string, in []rune, at int, expected []string) *ParseError {
	e := &ParseError{Grammar: name, Offset: at, Expected: slices.Clone(expected), atEnd: at >= len(in)}
	e.Line, e.Column = lineCol(in, at)
	rest := in[at:]
	if i := slices.IndexFunc(rest, isVSpace); i >= 0 {
		rest = rest[:i]
	}
	e.Found = string(rest[:min(len(rest), 20)])
	return e
}

// searched marks e as a report from FindErr or FindAllErr, on the attempt
// that started at from.
func (e *ParseError) searched(in []rune, from int) *ParseError {
	e.From, e.search = from, true
	e.fromLine, e.fromColumn = lineCol(in, from)
	return e
}

func (e *ParseError) Error() string {
	// When every expectation is under :i, say so once, at the end.
	items, suffix := e.Expected, ""
	const ci = " (ignoring case)"
	if len(items) > 1 && !slices.ContainsFunc(items, func(s string) bool { return !strings.HasSuffix(s, ci) }) {
		items = slices.Clone(items)
		for i, s := range items {
			items[i] = strings.TrimSuffix(s, ci)
		}
		suffix = ci
	}
	expected := "something else"
	switch n := len(items); n {
	case 0:
	case 1:
		expected = items[0]
	default:
		expected = strings.Join(items[:n-1], ", ") + " or " + items[n-1]
	}
	expected += suffix
	found := strconv.Quote(e.Found)
	switch {
	case e.atEnd:
		found = "end of text"
	case e.Found == "":
		found = "end of line"
	}
	msg := fmt.Sprintf("grammar %s: line %d, column %d: expected %s, found %s", e.Grammar, e.Line, e.Column, expected, found)
	if e.search {
		msg += fmt.Sprintf(" (trying from line %d, column %d)", e.fromLine, e.fromColumn)
	}
	return msg
}

// result is m as scalar data, or undef if there's no match.
func (st *state) result(m *mnode) *scalar.SV {
	if m == nil {
		return noMatch()
	}
	if st.onNodes {
		st.builder().runActions(m)
	}
	// The parse's builder, if something made one already; otherwise one of
	// its own, which needn't outlive this, so costs less.
	b := st.b
	if st.ways != nil {
		// Exhaustive's matches can share captures. Each is built afresh, so
		// that a change to one match doesn't show in another.
		b = &builder{in: st.in, onNodes: st.onNodes, built: map[*mnode]*scalar.SV{}}
	} else if b == nil {
		b = &builder{in: st.in, act: st.act, built: map[*mnode]*scalar.SV{}}
	}
	return b.build(m)
}

// builder returns the parse's builder, made when it's first needed. It's
// one for the parse, so that a match a code assertion has seen is built
// once, and its action runs once, however often it's seen, and whether or
// not it's in the result.
func (st *state) builder() *builder {
	if st.b == nil {
		st.b = &builder{in: st.in, act: st.act, onNodes: st.onNodes, built: map[*mnode]*scalar.SV{}}
	}
	return st.b
}

// noMatch is the undef that means no match. It's locked, so reading
// through it, as m.At("made") does, gives undef and leaves it undef, as
// reading does in Raku, rather than autovivifying it into a hash that
// Defined then reports as a match. Writing into it panics.
func noMatch() *scalar.SV {
	m := lockedUndef
	return &m
}

// lockedUndef is copied for each result, so no two share one.
var lockedUndef = *(&scalar.SV{}).Lock()

// The shape of a match.
//
// A match is a hash. Its text is under "~" (Raku's ~$/; read a capture's
// text as m.At("name.~"), as m.At("name") is its match), and its position
// under "from" and "to", counted in characters (runes). Named captures are
// under their names, positional captures under "0", "1" and so on, and an
// action's value under "made". A capture that may match more than once, by
// being quantified or by appearing twice, is always an array, empty if it
// didn't match; any other capture is a match, or missing if it didn't
// match. That's how Raku decides too.

// reserved are the keys a match uses for itself.
var reserved = []string{"~", "from", "to", "made"}

// builder turns a finished match into scalar data. A match captured under
// two names, as <min=money> is, is built once and shared by both, as Raku's
// $<min> and $<money> are the same match; so its action runs once.
type builder struct {
	in    []rune
	act   *actions
	built map[*mnode]*scalar.SV

	// onNodes says that runActions runs the actions, before anything is
	// built, keeping what they make on the matches for a native call or a
	// native action to read. Without it, build runs them. build doesn't
	// call runActions itself, as Go would then put every builder on the
	// heap.
	onNodes bool
	src     *source // for native actions' matches, made when it's needed
}

// build is m as scalar data, and the matches in it. Autovivification is
// off from the start, so that reading a match creates nothing, as in
// Raku: a capture it hasn't got reads as undef, and isn't added, in an
// action or an assertion too. What's stored in a hash with it off takes
// the setting, and scalar leaves alone what has it off already, as the
// captures here do, so none is set twice.
func (b *builder) build(m *mnode) *scalar.SV {
	var kept []keptMade
	sv := b.buildNode(m, &kept)
	if len(kept) > 0 {
		storeKept(kept)
	}
	return sv
}

// buildNode is build for m and the matches in it, but for what it adds to
// kept, for storeKept. That isn't a field of b, as Go would then put every
// builder's map on the heap.
func (b *builder) buildNode(m *mnode, kept *[]keptMade) *scalar.SV {
	if sv, ok := b.built[m]; ok {
		return sv
	}
	in, act := b.in, b.act
	if b.onNodes {
		act = nil // runActions has run them
	}
	h := scalar.Hash("~", string(in[m.from:m.to]), "from", m.from, "to", m.to).Autovivify(false)
	for _, k := range m.sc.manyKeys {
		h.Set(k, scalar.Array())
	}
	var caps []*capList
	from, to := m.from, m.to // the text a word list's value is looked up from
	for c := m.caps; c != nil; c = c.next {
		if c.key == listSpan {
			from, to = c.m.from, c.m.to
			continue
		}
		if c.key == startMark {
			continue
		}
		caps = append(caps, c)
	}
	for _, c := range slices.Backward(caps) {
		v := b.buildNode(c.m, kept)
		if m.sc.many[c.key] {
			h.Get(c.key).AV().Push(v)
		} else {
			h.Set(c.key, v)
		}
	}
	sv := scalar.Value(h)
	if m.words != nil {
		if values := m.words.Canonical(string(in[from:to])); len(values) > 0 {
			h.Set("made", values[0])
		}
	}
	if act != nil && m.rule != "" {
		if made, ok := act.call(m.rule, sv); ok {
			h.Set("made", quieted(made))
		}
	}
	if m.made.real() {
		switch made := m.made.v.(type) {
		case nil, string, bool, int, float64:
			h.Set("made", made)
		default:
			*kept = append(*kept, keptMade{h, made})
		}
	}
	b.built[m] = sv
	return sv
}

// keptMade is what an action made, kept on its match, and the match's hash
// it's to go into.
type keptMade struct {
	h    *scalar.HV
	made any
}

// storeKept puts what actions made into their matches, once those are all
// built. A native action reads what the ones below it returned, themselves,
// so what it returns can hold theirs, all the way down. Quieted all at once,
// each is copied once; one at a time, the innermost would be copied for
// every match above it.
func storeKept(kept []keptMade) {
	if len(kept) == 1 {
		kept[0].h.Set("made", quieted(kept[0].made))
		return
	}
	all := make([]any, len(kept))
	for i, k := range kept {
		all[i] = k.made
	}
	quiet := scalar.Value(all).Quieted()
	for i, k := range kept {
		k.h.Set("made", quiet.Get(i))
	}
}

// quieted is what an action made, ready to go into a match. Storing it there
// turns its autovivification off, which is a write to data that belongs to
// the action, and that goroutines may share. So what has it on is copied
// first, and what has it off already goes in as it is.
func quieted(made any) any {
	switch v := made.(type) {
	case nil, string, bool, int, float64:
		return v
	case *scalar.SV:
		return v.Quieted()
	}
	return scalar.Value(made).Quieted()
}

// Capture scopes.

// scope is what a rule body or a ( ... ) group can capture: which keys may
// capture more than once, and the number of each positional group in it.
// Raku works these out from the regex, not from what matched, and so does
// newScope.
type scope struct {
	many     map[string]bool
	manyKeys []string
	posKey   map[*group]string
}

var emptyScope = &scope{}

func newScope(body Node) *scope {
	sc := &scope{many: map[string]bool{}, posKey: map[*group]string{}}
	counts, _ := sc.count(body, 0)
	for _, k := range slices.Sorted(maps.Keys(counts)) { // in order, so an error names the same one every time
		n := counts[k]
		if slices.Contains(reserved, k) {
			panic(fmt.Sprintf("grammar: %q is reserved for the match itself, so it can't name a capture", k))
		}
		if n > 1 {
			sc.many[k] = true
			sc.manyKeys = append(sc.manyKeys, k)
		}
	}
	return sc
}

// count returns how many times each key can be captured by n, with 2
// meaning more than once, and the next positional number after n.
func (sc *scope) count(n Node, next int) (map[string]int, int) {
	out := map[string]int{}
	add := func(m map[string]int) {
		for k, v := range m {
			out[k] = min(out[k]+v, 2)
		}
	}
	switch n := n.(type) {
	case *goal:
		// Positional captures are numbered as written, open ~ close
		// inner, as in Raku, though they match as open, inner, close.
		return sc.count(seq{n.open, n.close, n.inner}, next)
	case conj:
		// Every branch's captures are kept, numbered on from one to the
		// next, as in a sequence.
		return sc.count(seq(n), next)
	case seq:
		for _, c := range n {
			var m map[string]int
			m, next = sc.count(c, next)
			add(m)
		}
	case *alt, first:
		// Each branch numbers its positional captures from the same place,
		// and a key captures as often as its busiest branch.
		end := next
		for _, b := range children(n) {
			m, e := sc.count(b, next)
			for k, v := range m {
				out[k] = max(out[k], v)
			}
			end = max(end, e)
		}
		next = end
	case *Quant:
		// What's repeated is a list, and so is its separator's. With ?, neither is,
		// though with %% the separator's is, as Raku has it twice: between the items,
		// and after them.
		for i, c := range children(n) {
			var m map[string]int
			m, next = sc.count(c, next)
			for k, v := range m {
				if n.max != 1 || n.counted || i == 1 && n.trailing {
					v = 2
				}
				out[k] = v
			}
		}
	case *group:
		key := n.name
		if key == "" {
			key = strconv.Itoa(next)
			next++
			sc.posKey[n] = key
		}
		out[key] = 1
	case *named:
		var m map[string]int
		m, next = sc.count(n.inner, next)
		add(m)
		add(map[string]int{n.name: 1})
	case *call:
		if n.capture {
			out[n.name] = 1
		}
		for _, alias := range n.aliases {
			out[alias] = 1 // once, though it's the rule's name too, as in Raku
		}
	case *look:
		sc.count(n.inner, next) // number its groups, but keep none of its captures
	case *mode, commit:
		return sc.count(children(n)[0], next)
	}
	return out, next
}

// Actions.

// actions are a set of action functions, keyed by rule name (from a map) or
// by method name (from a value's methods), looked up once.
type actions struct {
	funcs    map[string]func(*scalar.SV) any
	natives  map[string]func(Match) any
	byMethod bool
	wrong    map[string]reflect.Type // methods of the wrong type, by name
}

func newActions(a any) *actions {
	switch a := a.(type) {
	case nil:
		return nil
	case map[string]func(*scalar.SV) any:
		return &actions{funcs: a}
	case map[string]func(Match) any:
		return &actions{natives: a}
	}
	v := reflect.ValueOf(a)
	if v.Kind() == reflect.Map && v.NumMethod() == 0 && reflect.PointerTo(v.Type()).NumMethod() == 0 {
		// A map type with a name of its own is as good as one without.
		// Any other map would be no actions at all, without a word.
		for _, t := range []reflect.Type{reflect.TypeFor[map[string]func(*scalar.SV) any](), reflect.TypeFor[map[string]func(Match) any]()} {
			if v.CanConvert(t) {
				return newActions(v.Convert(t).Interface())
			}
		}
		panic(fmt.Sprintf("grammar: Actions was given a %T, not a map[string]func(*scalar.SV) any or a map[string]func(grammar.Match) any; "+
			"for actions of both forms, give it a type with a method for each", a))
	}
	if v.Kind() != reflect.Pointer {
		// A pointer has the methods of both receivers, so a value with
		// methods on *T works as well as a *T.
		p := reflect.New(v.Type())
		p.Elem().Set(v)
		v = p
	}
	acts := &actions{
		funcs:    map[string]func(*scalar.SV) any{},
		natives:  map[string]func(Match) any{},
		byMethod: true,
		wrong:    map[string]reflect.Type{},
	}
	for i := range v.NumMethod() {
		name, meth := v.Type().Method(i).Name, v.Method(i)
		switch f := meth.Interface().(type) {
		case func(*scalar.SV) any:
			acts.funcs[name] = f
		case func(Match) any:
			acts.natives[name] = f
		default:
			acts.wrong[name] = meth.Type()
		}
	}
	return acts
}

// of is the action for rule, in the form it was given: one of the two is
// set, or neither if it has none.
func (a *actions) of(rule string) (func(*scalar.SV) any, func(Match) any) {
	key := rule
	if a.byMethod {
		key = methodName(rule)
		if t, ok := a.wrong[key]; ok {
			panic(fmt.Sprintf("grammar: action %s is %s, not func(*scalar.SV) any or func(grammar.Match) any", key, t))
		}
	}
	return a.funcs[key], a.natives[key]
}

// call calls rule's action with m, and reports whether it has one. It's for
// scalar actions: runActions runs any set with a native one.
func (a *actions) call(rule string, m *scalar.SV) (any, bool) {
	f, _ := a.of(rule)
	if f == nil {
		return nil, false
	}
	return f(m), true
}

// builtins are Raku's built-in rules, which every grammar inherits. They're
// built by a variable's initialiser, not init, so that Go builds them before
// any package-level grammar that uses them, even in this package.
var builtins = newBuiltins()

func newBuiltins() *Grammar {
	b := &Grammar{name: "Grammar", rules: map[string]*rule{}}
	b.mro = []*Grammar{b}
	tokens := map[string]Node{
		"ws":    Seq(aNotWithinWord, Star(Space)), // token ws { <!ww> \s* }
		"alpha": class{in: isAlpha, desc: "<alpha>"},
		"digit": Digit,
		"alnum": class{in: func(r rune) bool { return isAlpha(r) || isDigit(r) }, desc: "<alnum>"},
		"upper": class{in: unicode.IsUpper, desc: "<upper>"},
		"lower": class{in: unicode.IsLower, desc: "<lower>"},
		"space": Space,
		"punct": class{in: unicode.IsPunct, desc: "<punct>"},
	}
	for name, body := range tokens {
		b.Token(name, body)
	}
	return b
}
