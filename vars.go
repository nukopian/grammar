package grammar

import (
	"fmt"
	"slices"
	"strings"
)

// Variables: those a rule declares, with :my $x = …, and dynamic ones,
// $*CUR, which the rules it calls can use too, as in Raku.
//
// The variables in force are on the state, in a vars, which is never
// changed once a rule's body has started: a call makes one for the rule it
// calls, holding the caller's, and a :my puts a changed copy in its place.
// So going back to how things were, when a match backtracks, takes only a
// pointer.
//
// In a rule with a :my, a node that fails leaves the state's vars as it
// found them, and one that matches leaves them as they were at the end of
// its match. Most nodes know nothing of this: a token commits to a match,
// and if what follows then fails, nothing in it is told. So guarded wraps
// those a :my is in, with one that puts the vars back. Doing it in the nodes
// themselves cost every grammar 1 to 5% (measured 2026-12-27); this costs
// only a rule with a :my.

// vars are a rule's variables as it matches: the parameters first, then
// those it declares. outer are those of the rules that called it.
type vars struct {
	names []string
	args  []arg
	outer *vars
}

// isDynamic reports whether name, a variable's without its $, is a dynamic
// one's: *CUR.
func isDynamic(name string) bool { return strings.HasPrefix(name, "*") }

// newVars are r's variables as it's called, none with a value yet. A
// dynamic one hides a caller's from here, as in Raku.
func newVars(r *rule, callers *vars) *vars {
	return &vars{names: r.vars, args: make([]arg, len(r.vars)), outer: callers}
}

// notThere is the value of a dynamic variable that no rule being matched
// has: its name. As in Raku, it can be passed on, but not used.
type notThere string

// get is the value of the variable called name: the rule's own, or, if
// it's dynamic, that of the nearest rule calling this one that has it.
func (v *vars) get(name string) arg {
	for ; v != nil; v = v.outer {
		if i := slices.Index(v.names, name); i >= 0 {
			return v.args[i]
		}
		if !isDynamic(name) {
			break
		}
	}
	if isDynamic(name) {
		return arg{v: notThere(name)}
	}
	return arg{}
}

// set is v with a in the variable called name, which is the rule's own.
func (v *vars) set(name string, a arg) *vars {
	args := slices.Clone(v.args)
	args[slices.Index(v.names, name)] = a
	return &vars{v.names, args, v.outer}
}

// there is a, unless it's of a dynamic variable that isn't there, when it
// panics with a *VariableError.
func (st *state) there(a arg) arg {
	if !a.ok {
		if name, missing := a.v.(notThere); missing {
			e := &VariableError{Grammar: st.g.name, Name: "$" + string(name)}
			e.Rule, e.Offset, e.Line, e.Column = st.limitPlace()
			panic(e)
		}
	}
	return a
}

// VariableError says a rule used a dynamic variable, such as $*CUR, that
// no rule being matched declares, and that With didn't give. As with
// StepLimitError, Parse, Subparse, Find, FindAll and Split panic with it,
// and ParseErr, SubparseErr, FindErr and FindAllErr return it. It can't be
// found when the grammar compiles, as the rules that call one that uses a
// variable may differ, and so may the options.
type VariableError struct {
	Grammar string
	Name    string // such as $*CUR

	// Rule is the rule that used it, and where in the text its match
	// started. It's empty, and the place 0, in a panic, unless the match was
	// traced.
	Rule   string
	Offset int // characters (runes) from the start of the text
	Line   int // from 1
	Column int // from 1, in characters
}

func (e *VariableError) Error() string {
	return fmt.Sprintf("grammar %s: %s isn't there%s: declare it in a rule that calls the one that uses it, "+
		"as :my %s = 'x'; does, or give it with With(%q, …)",
		e.Grammar, e.Name, limitWhere(e.Rule, e.Line, e.Column), e.Name, strings.TrimPrefix(e.Name, "$*"))
}

// myVar is :my $name = v; or, with v nil, :my $name;.
type myVar struct {
	name string
	v    val
}

func (n *myVar) String() string {
	if n.v == nil {
		return ":my $" + n.name + ";"
	}
	return ":my $" + n.name + " = " + n.v.String() + ";"
}

// My is :my $name = value; in a rule: it declares a variable, which the
// rest of the rule can use, as Var(name). It matches no text. My("*CUR",
// value) declares a dynamic one, $*CUR, which every rule called from there
// can use too, as Var("*CUR"), until this one has matched. A value is as
// CallWith's are; with nil, the variable has none.
//
//	g.Token("prices", Seq(My("*CUR", "£"), Plus(Call("price"))))
//	g.Token("price", Seq(Var("*CUR"), Plus(Digit)))
func My(name string, value any) Node {
	name = strings.TrimPrefix(name, "$")
	if !isWordName(strings.TrimPrefix(name, "*")) {
		panic(fmt.Sprintf("grammar: %q isn't a variable's name", name))
	}
	if value == nil {
		return &myVar{name: name}
	}
	return &myVar{name, valueOf(value)}
}

func (n *myVar) match(st *state, pos int, c *capList, e env, k cont) bool {
	if n.v == nil {
		return k(pos, c) // it has no value yet, or keeps the one it has, as in Raku
	}
	before := st.vars
	st.vars = before.set(n.name, n.v.eval(st, c))
	if k(pos, c) {
		return true
	}
	st.vars = before
	return false
}

// guarded is n, a rule's body, with each node a :my is in wrapped in a mode
// that puts the variables back when it fails. What follows a frugal repeat
// is wrapped too, as a token takes one more item, and tries it again, when
// it fails.
func guarded(n Node) Node {
	if !hasMy(n) {
		return n
	}
	if _, ok := n.(*myVar); ok {
		return n // it puts them back itself
	}
	var kids []Node
	for _, kid := range children(n) {
		kids = append(kids, guarded(kid))
	}
	switch g := n.(type) {
	case *group:
		return &mode{guard: true, inner: &group{inner: kids[0], sc: newScope(kids[0]), name: g.name, code: g.code}}
	case *Quant:
		q := *g
		q.item, q.vars = kids[0], true
		if g.sep != nil {
			q.sep = kids[1]
		}
		return &mode{guard: true, inner: &q}
	case *alt:
		return &mode{guard: true, inner: &alt{branches: kids, vars: true}}
	case seq:
		for i := len(kids) - 2; i >= 0; i-- {
			if rest := seq(slices.Clone(kids[i+1:])); extendable(kids[i]) && slices.ContainsFunc(rest, hasMy) {
				kids = append(kids[:i+1], &mode{guard: true, inner: rest})
			}
		}
	}
	return &mode{guard: true, inner: rebuilt(n, kids)}
}

func hasMy(n Node) bool {
	if _, ok := n.(*myVar); ok {
		return true
	}
	return slices.ContainsFunc(children(n), hasMy)
}

// matchVars is alt's match where a :my is in it: each branch starts with
// the variables as they were, and the one chosen leaves its own.
func (n *alt) matchVars(st *state, pos int, c *capList, e env, k cont) bool {
	type cand struct {
		b    Node
		end  int
		caps *capList
		vars *vars
	}
	before := st.vars
	var cands []cand
	for _, b := range n.branches {
		if p, cc, ok := once(b, st, pos, c, e); ok {
			cands = append(cands, cand{b, p, cc, st.vars})
			st.vars = before
		}
	}
	slices.SortStableFunc(cands, func(a, b cand) int { return b.end - a.end })
	if e.ratchet {
		if len(cands) == 0 {
			return false
		}
		st.vars = cands[0].vars
		return k(cands[0].end, cands[0].caps) // guarded puts them back if it fails
	}
	for _, cd := range cands {
		if cd.b.match(st, pos, c, e, k) {
			return true
		}
	}
	return false
}

// With gives the grammar a dynamic variable for this match, as a my $*CUR
// around Raku's .parse does: g.Parse(text, With("CUR", "£")) has $*CUR be
// "£" in every rule, but where one that's matching declares its own. The
// value is a string or a number. Give With once for each variable.
func With(name string, value any) Option {
	name = strings.TrimPrefix(strings.TrimPrefix(name, "$"), "*")
	if !isWordName(name) {
		panic(fmt.Sprintf("grammar: With(%q, …) isn't a variable's name", name))
	}
	v, ok := valueOf(value).(textVal)
	if !ok {
		panic("grammar: With takes a string or a number")
	}
	return func(o *options) { o.vars = &vars{[]string{"*" + name}, []arg{v.arg}, o.vars} }
}

// varNames are the names of the variables of a rule: its parameters, then
// those its body declares, each once. It's nil if there are none.
func varNames(params []param, body Node) []string {
	var names []string
	for _, p := range params {
		names = append(names, p.name)
	}
	walk(body, func(n Node) {
		if my, ok := n.(*myVar); ok && !slices.Contains(names, my.name) {
			names = append(names, my.name)
		}
	})
	return names
}

// declare adds a variable the rule declares, which Raku won't have it do
// once it has used a caller's of the same name.
func (d *declared) declare(name string) {
	if slices.Contains(d.own, name) {
		return
	}
	if slices.Contains(d.others, name) {
		panic(fmt.Sprintf("grammar: $%s is used before it's declared: a rule's own can't follow its caller's, as Raku says", name))
	}
	d.own = append(d.own, name)
}

// Reading them.

// varName reads a variable's name, $x or $*X, as x or *X, if one is next.
func (p *parser) varName() (string, bool) {
	at := p.i
	if p.eat("$") {
		star := ""
		if p.eat("*") {
			star = "*"
		}
		if !p.eof() && isAlpha(p.src[p.i]) {
			return star + p.ident(), true
		}
	}
	p.i = at
	return "", false
}

// atMy reports whether a :my comes next.
func (p *parser) atMy() bool {
	return p.peek(":my") && (p.i+3 >= len(p.src) || !isWord(p.src[p.i+3]) && p.src[p.i+3] != '-')
}

// my reads :my $x = 'a'; or :my $x;, and the space after it, which matches
// nothing, even in a rule. As in Raku, the last ; in a rule or a group can
// be left out.
func (p *parser) my() Node {
	if p.pattern {
		p.fail("a pattern in a list can't declare a variable")
	}
	p.eat(":my")
	p.ws()
	name, ok := p.varName()
	if !ok {
		p.fail(":my here declares one variable, $name or $*NAME: typed ones, arrays and hashes aren't supported")
	}
	n := &myVar{name: name}
	p.ws()
	if p.eat("=") {
		n.v = p.value() // before it's declared, so it can't use itself
		p.ws()
	}
	if !p.hasParam(name) {
		p.mys = append(p.mys, name)
	}
	if !p.eat(";") && !p.eof() && !p.peek("}") && !p.peek("]") && !p.peek(")") {
		p.fail("expected ; after %s", strings.TrimSuffix(n.String(), ";"))
	}
	p.ws()
	if p.peek("**") || p.peek("?") || p.peek("*") || p.peek("+") {
		p.fail(":my matches no text, so it can't be repeated, as Raku says: \"Can only quantify a construct that produces a match\"")
	}
	return n
}
