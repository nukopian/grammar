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
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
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
	fromRole map[string]string              // rule name → the role it was composed from
	unread   atomic.Pointer[unreadEntry]    // see unread
	checked  atomic.Uint64                  // the generation at which Check last passed
	asks     atomic.Bool                    // whether a native code assertion is in a rule, as of checked
	starts   atomic.Pointer[map[string]any] // what a search for each rule works out, a *ruleStartsOf; see scan.go
	protos   sync.Map                       // proto name → *ruleEntry
	reread   sync.Map                       // *rule → *ruleEntry; see asHere
	afters   sync.Map                       // lookKey → *lookInfo, for lookbehinds; see lookbehind.go
	states   sync.Pool                      // finished states, to search with again; see done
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
	marked  bool      // or is but for what matches no text beside it; see wordsIn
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

// Use is what a grammar's source can refer to by name: a *Grammar or a
// *NativeGrammar, to extend or compose, a *WordList or *PatternList, to match, or an
// Assertion, to call.
type Use interface{ useName() string }

func (g *Grammar) useName() string    { return g.name }
func (g *Grammar) ordinary() *Grammar { return g } // a NativeGrammar has it too, from the grammar it holds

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
	list, body, marked := wordsIn(body)
	return &rule{name: name, body: body, ratchet: ratchet, sc: newScope(body), words: list, marked: marked,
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
	// A class, or words, which match no text only if they're JoinedSpacing and a
	// phrase is all spacing. A variable could be empty too, but it's only a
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

// Capture scopes.

// scope is what a rule body or a ( ... ) group can capture: which keys may
// capture more than once, and the number of each positional group in it.
// Raku works these out from the regex, not from what matched, and so does
// newScope.
type scope struct {
	keys     map[string]bool // every capture it can make
	many     map[string]bool // those it can make more than once
	manyKeys []string
	posKey   map[*group]string
}

var emptyScope = &scope{}

func newScope(body Node) *scope {
	sc := &scope{keys: map[string]bool{}, many: map[string]bool{}, posKey: map[*group]string{}}
	counts, _ := sc.count(body, 0)
	for _, k := range slices.Sorted(maps.Keys(counts)) { // in order, so an error names the same one every time
		n := counts[k]
		if slices.Contains(reserved, k) {
			panic(fmt.Sprintf("grammar: %q is reserved for the match itself, so it can't name a capture", k))
		}
		sc.keys[k] = true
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

// Built-in rules.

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
