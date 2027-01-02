package grammar

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/nukopian/scalar"
)

// Rule parameters: token field($label, $sep = ':') { … }, called as
// <field('Salary')>, as in Raku. A rule's parameters are variables its body
// can use, as those it declares are; see vars.go.

// param is one of a rule's parameters.
type param struct {
	name     string
	optional bool // $name?, or one with a default
	def      val  // its default, or nil
}

// arg is a value a variable holds as a rule matches: v, whose text is rs.
// An optional parameter with no argument, or a capture that didn't match,
// has none, and ok is false.
type arg struct {
	rs []rune
	v  any
	ok bool
}

// val is a value as a grammar writes one: a string or a number, a
// variable, a capture, or a string with those in it.
type val interface {
	eval(st *state, c *capList, sc *scope) arg // c are the captures so far, of sc
	String() string
}

type (
	textVal struct{ arg }         // 'text', or 24
	varVal  struct{ name string } // $name, or $*NAME, whose name is *NAME
	capVal  struct{ key string }  // $<name>, or $0
	joinVal struct{ parts []val } // "$name: "
)

func (v textVal) eval(*state, *capList, *scope) arg { return v.arg }

func (v textVal) String() string {
	if _, ok := v.v.(string); ok {
		return rakuLit(v.rs)
	}
	return string(v.rs)
}

func (v varVal) eval(st *state, _ *capList, _ *scope) arg { return st.vars.get(v.name) }

func (v varVal) String() string { return "$" + v.name }

// eval is what the capture matched. As in Raku, one that can be made more than once
// is its matches with a space between each two, so none at all are an empty text. One
// that sc can't make is from outside the ( … ) that it's used in.
func (v capVal) eval(st *state, c *capList, sc *scope) arg {
	if sc.many[v.key] {
		var all []string
		for ; c != nil; c = c.next {
			if c.key == v.key {
				all = append(all, string(st.in[c.m.from:c.m.to]))
			}
		}
		slices.Reverse(all) // the newest is first
		s := strings.Join(all, " ")
		return arg{rs: []rune(s), v: s, ok: true}
	}
	for ; c != nil; c = c.next {
		if c.key == v.key {
			rs := st.in[c.m.from:c.m.to]
			return arg{rs: rs, v: string(rs), ok: true}
		}
		if c.key == startMark && c.m.sc != nil && !sc.keys[v.key] {
			return v.eval(st, c.m.caps, c.m.sc)
		}
	}
	return arg{}
}

func (v capVal) String() string { return describe(backref(v), false) }

// eval joins the parts; one with no value adds nothing, as in Raku.
func (v joinVal) eval(st *state, c *capList, sc *scope) arg {
	var b strings.Builder
	for _, p := range v.parts {
		b.WriteString(string(st.there(p.eval(st, c, sc)).rs))
	}
	return text(b.String()).arg
}

func (v joinVal) String() string {
	var b strings.Builder
	b.WriteByte('"')
	var text []rune // what there is since the last value
	write := inQuotes
	for _, p := range v.parts {
		if t, ok := p.(textVal); ok {
			text = append(text, t.rs...)
			continue
		}
		b.WriteString(write(text) + p.String())
		text, write = nil, afterValue
	}
	b.WriteString(write(text))
	b.WriteByte('"')
	return b.String()
}

func text(s string) textVal {
	s = nfc(s)
	return textVal{arg{rs: []rune(s), v: s, ok: true}}
}

// valueOf is x, given from Go, as a value: a string, a number, or a Node
// that says what text to pass: Var, Backref, Lit, or a Seq of them.
func valueOf(x any) val {
	switch x := x.(type) {
	case nil:
		return textVal{}
	case string:
		return text(x)
	case lit:
		return text(string(x.rs))
	case backref:
		return capVal(x)
	case *textOf:
		return x.v
	case seq:
		var j joinVal
		for _, n := range x {
			v := valueOf(n)
			if in, ok := v.(joinVal); ok {
				j.parts = append(j.parts, in.parts...)
			} else {
				j.parts = append(j.parts, v)
			}
		}
		return j
	case Node:
		panic("grammar: only a Var, a Backref, a Lit or a Seq of them can be passed to a rule, as only text can")
	case bool:
		panic("grammar: true and false can't be passed to a rule, as only text and numbers can")
	case *scalar.SV:
		if !x.Defined() {
			return textVal{}
		}
		if x.Ref() != "" {
			panic("grammar: a list or a match can't be passed to a rule, as only text and numbers can: pass a match's text, as m.At(\"~\")")
		}
		return text(x.Str())
	}
	sv := scalar.Value(x)
	if sv.Ref() != "" {
		panic(fmt.Sprintf("grammar: a %T can't be passed to a rule, as only text and numbers can", x))
	}
	return textVal{arg{rs: []rune(nfc(sv.Str())), v: x, ok: true}}
}

func valuesOf(xs []any) []val {
	if len(xs) == 0 {
		return nil
	}
	vs := make([]val, len(xs))
	for i, x := range xs {
		vs[i] = valueOf(x)
	}
	return vs
}

// capsIn appends the captures v reads.
func capsIn(v val, out []capVal) []capVal {
	switch v := v.(type) {
	case capVal:
		return append(out, v)
	case joinVal:
		for _, p := range v.parts {
			out = capsIn(p, out)
		}
	}
	return out
}

// capsOfValues is the captures read by the values in n: what it passes to rules and to
// code assertions, its strings, and what it gives its variables.
func capsOfValues(n Node) (caps []capVal) {
	var vals []val
	walk(n, func(n Node) {
		switch n := n.(type) {
		case *textOf:
			vals = append(vals, n.v)
		case *myVar:
			vals = append(vals, n.v)
		case *call:
			vals = append(vals, n.args...)
		case *code:
			vals = append(vals, n.args...)
		}
	})
	for _, v := range vals {
		caps = capsIn(v, caps)
	}
	return caps
}

// varsIn appends the names of the variables v reads.
func varsIn(v val, out []string) []string {
	switch v := v.(type) {
	case varVal:
		return append(out, v.name)
	case joinVal:
		for _, p := range v.parts {
			out = varsIn(p, out)
		}
	}
	return out
}

// textOf matches a value's text: $label, or "$label: ".
type textOf struct{ v val }

// Var is $name in a rule that takes a parameter of that name, or declares
// a variable; see Params and My. Var("*CUR") is the dynamic variable $*CUR.
// It matches the variable's value as text, whatever characters are in it,
// or ignoring case inside IgnoreCase. A variable with no value matches
// nothing. Var can also be passed on to another rule; see CallWith.
func Var(name string) Node { return &textOf{varVal{strings.TrimPrefix(name, "$")}} }

func (n *textOf) match(st *state, pos int, c *capList, e env, k cont) bool {
	a := st.there(n.v.eval(st, c, e.sc))
	ok := a.ok && pos+len(a.rs) <= st.end
	for i := 0; ok && i < len(a.rs); i++ {
		ok = runeEq(st.in[pos+i], a.rs[i], e.ci)
	}
	if !ok {
		if st.tr != nil && st.startedAt(pos) == "" {
			st.failAs(pos, n.expected(a, e.ci))
			return false
		}
		st.fail(pos, n, e)
		return false
	}
	return k(pos+len(a.rs), c)
}

// expected says what n was looking for, for a failure report: the text,
// and how the grammar writes it.
func (n *textOf) expected(a arg, ci bool) string {
	if !a.ok {
		return n.v.String() + ", which has no value"
	}
	return describe(lit{a.rs}, ci) + " (" + n.v.String() + ")"
}

// paramsOf is a rule's body with its parameters, for add, which keeps them
// on the rule.
type paramsOf struct {
	inner  Node
	params []param
}

func (n *paramsOf) match(*state, int, *capList, env, cont) bool {
	panic("grammar: Params is for the whole body of a rule, given to Token or Regex")
}

// CallWith is <name(…)>: it calls a rule that takes parameters, with a
// value for each, and captures its match under its name, as Call does. A
// value is a string, a number, or a Var, a Backref or a Lit, or a Seq of
// them, whose text is passed. Named captures it under another name.
func CallWith(name string, args ...any) Node {
	return &call{name: name, id: ruleID(name), capture: true, args: valuesOf(args)}
}

// SilentWith is <.name(…)>: CallWith, without capturing the match.
func SilentWith(name string, args ...any) Node {
	return &call{name: name, id: ruleID(name), args: valuesOf(args)}
}

// takes says how many arguments r takes, for an error, and whether n is
// one of them.
func (r *rule) takes(n int) (string, bool) {
	least := 0
	for _, p := range r.params {
		if !p.optional {
			least++
		}
	}
	most := len(r.params)
	ok := n >= least && n <= most
	switch {
	case most == 0:
		return "takes none", ok
	case least == most:
		return "takes " + strconv.Itoa(most), ok
	case least == 0:
		return "takes up to " + strconv.Itoa(most), ok
	}
	return fmt.Sprintf("takes %d to %d", least, most), ok
}

// wrongArgs is what's wrong with calling r with n arguments, or "".
func (r *rule) wrongArgs(n int) string {
	what := strconv.Itoa(n) + " arguments"
	if n == 1 {
		what = "1 argument"
	}
	if r.proto {
		if n == 0 {
			return ""
		}
		return fmt.Sprintf("<%s> with %s, but it's a proto, and Raku doesn't pass a proto's arguments on to its variants", r.name, what)
	}
	takes, ok := r.takes(n)
	if ok {
		return ""
	}
	return fmt.Sprintf("<%s> with %s, but it %s", r.name, what, takes)
}

// matchWith matches a call to r, which has variables. Its body sees them
// in place of the caller's, which are put back for what follows the call,
// and r's own again if matching backtracks into it.
func (n *call) matchWith(st *state, pos int, c *capList, e env, k cont, r *rule) bool {
	callers := st.vars
	mine := newVars(r, callers)
	for i, v := range n.args {
		mine.args[i] = v.eval(st, c, e.sc)
	}
	st.vars = mine
	for i := len(n.args); i < len(r.params); i++ {
		if d := r.params[i].def; d != nil {
			mine.args[i] = d.eval(st, nil, emptyScope) // it can use the ones before it
		}
	}
	after := func(p int, cc *capList) bool {
		own := st.vars // with what its body declared
		st.vars = callers
		if k(p, cc) {
			return true
		}
		st.vars = own
		return false
	}
	var ok bool
	if st.trace != nil && traced(r) {
		ok = n.matchTraced(st, pos, c, e, after, r)
	} else {
		ok = n.run(st, pos, c, e, after, r)
	}
	if !ok {
		st.vars = callers
	}
	return ok
}

// looksOut reports whether a value in n, a group's whose scope is sc, reads a capture
// from outside it.
func looksOut(n Node, sc *scope) bool {
	return slices.ContainsFunc(capsOfValues(n), func(c capVal) bool { return !sc.keys[c.key] })
}

// seen is what checkValues knows of the captures at a point in a scope:
// those made so far and those of them that a value can read, and the same of those made
// outside the ( ... ) it's in. hidden is whether a block has run in the ( ... ), after
// which none of those outside can be, and inner whether the last was in another inside it.
type seen struct {
	made, ready   map[string]bool
	outside, open map[string]bool
	hidden, inner bool
}

// or is what's seen where either a or b led to.
func (a seen) or(b seen) seen {
	return seen{with(a.made, b.made), both(a.ready, b.ready), with(a.outside, b.outside), both(a.open, b.open), a.hidden || b.hidden, a.inner || b.inner}
}

// blockRan is s once a block has run in the scope: everything made in it is ready, and
// nothing outside.
func (vc *valueCheck) blockRan(s seen) seen {
	if vc.blocks {
		s.open, s.hidden, s.inner = nil, true, false
	}
	s.ready = with(s.made, nil)
	maps.DeleteFunc(s.ready, func(key string, _ bool) bool { return vc.mixed[key] })
	return s
}

// past is s after n, a ( ... ) or a lookaround. A block in it was for its own captures, so
// nothing is ready after it until another runs.
func (vc *valueCheck) past(n Node, s seen) seen {
	if vc.blocks && runsBlock(n) {
		s.ready, s.open, s.hidden, s.inner = nil, nil, true, true
	}
	return s
}

// runsBlock reports whether a {} or a code assertion is in n, which is when Raku sets $/.
func runsBlock(n Node) bool {
	found := anyCode(n)
	walk(n, func(n Node) { found = found || n == Node(aBlock) })
	return found
}

func with(m map[string]bool, more map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	for k := range more {
		out[k] = true
	}
	return out
}

// valueCheck checks the values in a rule's body: that the variables they
// read are its parameters, or declared before, and that the captures have
// been made.
//
// In Raku, a rule's $/, which $<name> reads, is brought up to date only
// when a block runs, so <q> \w+ <close($<q>)> passes nothing, and
// <q> \w+ {} <close($<q>)> is how it's written. Without the {}, Raku says
// nothing, and the match fails; blocks has that reported. It's off for a
// grammar built in Go, which has no {}.
//
// The $/ is that of the scope the block ran in, so a ( ... ) reads what was ready
// outside it until a block runs in it.
type valueCheck struct {
	names  *declared
	sc     *scope
	blocks bool

	// own is what the ( ... ) or the lookaround it's in captures, and mixed those of a
	// lookaround that can't be read in it: a list, or one that's captured outside too. A
	// lookaround has no scope to tell them apart; see capVal.eval.
	own, mixed map[string]bool
}

// declared are the names of a rule's variables, at a point in its body,
// and of the dynamic ones used by then that aren't its own.
type declared struct{ own, others []string }

func (vc *valueCheck) capture(s *seen, key string) {
	s.made = with(s.made, map[string]bool{key: true})
	s.ready, s.open = with(s.ready, nil), with(s.open, nil)
	delete(s.open, key)
	if vc.blocks {
		delete(s.ready, key)
	} else {
		s.ready[key] = !vc.mixed[key]
	}
}

func (vc *valueCheck) use(s seen, v val) {
	for _, name := range varsIn(v, nil) {
		if !slices.Contains(vc.names.own, name) {
			if !isDynamic(name) {
				panic(undeclared(name))
			}
			vc.names.others = append(vc.names.others, name)
		}
	}
	for _, c := range capsIn(v, nil) {
		switch {
		case s.ready[c.key]:
		case s.open[c.key]:
		case vc.mixed[c.key] && (s.made[c.key] || s.outside[c.key]):
			panic(fmt.Sprintf("grammar: %s is captured more than once, in a lookaround or outside it too, so it can't be used there: "+
				"capture it once, as $<all>=[ … ] does, with a name that's used nowhere else", c))
		case s.made[c.key] && s.inner:
			panic(fmt.Sprintf("grammar: %s isn't ready to use here, as in Raku: put another {} before here, as the last was in a ( … ) or a lookaround", c))
		case s.made[c.key]:
			panic(fmt.Sprintf("grammar: %s isn't ready to use here, as in Raku: put {} between its capture and here", c))
		case s.outside[c.key] && vc.own[c.key]:
			panic(fmt.Sprintf("grammar: %s is captured outside the ( … ) or lookaround it's used in, and in it too: give one another name", c))
		case s.outside[c.key] && s.hidden:
			panic(fmt.Sprintf("grammar: %s is captured outside the ( … ) or lookaround it's used in, and isn't there after a {} or an assertion, as in Raku: "+
				"use it before that, or use [ … ]", c))
		case s.outside[c.key]:
			panic(fmt.Sprintf("grammar: %s isn't ready to use here, as in Raku: put {} between its capture and the ( … ) or lookaround it's used in", c))
		default:
			panic(fmt.Sprintf("grammar: %s isn't captured before it's used", c))
		}
	}
}

func undeclared(name string) string {
	return fmt.Sprintf("grammar: $%s isn't declared: a rule's variables are its parameters, as in token field($%s) { … }, "+
		"and those it has declared before, as :my $%s = 'x'; does", name, name, name)
}

// walk checks n, given what's seen before it, and returns what's seen
// after.
func (vc *valueCheck) walk(n Node, s seen) seen {
	switch n := n.(type) {
	case *goal:
		return vc.walk(n.seq(), s)
	case *alt, first:
		var out seen
		for i, b := range children(n) {
			if after := vc.walk(b, s); i == 0 {
				out = after
			} else {
				out = out.or(after)
			}
		}
		return out
	case *Quant:
		after := vc.walk(n.item, s)
		if n.sep != nil || n.max != 1 {
			// What an item leaves, the next one starts with, once the separator has
			// matched. A third would start with no less than that.
			again := after
			if n.sep != nil {
				again = vc.walk(n.sep, again)
			}
			if n.trailing {
				after = after.or(again)
			}
			after = after.or(vc.walk(n.item, again))
		}
		if n.min == 0 {
			after = after.or(s) // it may not have run
		}
		return after
	case *group:
		inner := &valueCheck{names: vc.names, sc: n.sc, blocks: vc.blocks, own: n.sc.keys, mixed: with(vc.mixed, nil)}
		maps.DeleteFunc(inner.mixed, func(key string, _ bool) bool { return n.sc.keys[key] })
		open := with(s.ready, s.open)
		for key := range n.sc.keys {
			delete(open, key)
		}
		inner.walk(n.inner, seen{outside: with(s.made, s.outside), open: open, hidden: s.hidden})
		s = vc.past(n.inner, s)
		key := n.name
		if key == "" {
			key = vc.sc.posKey[n]
		}
		vc.capture(&s, key)
	case *named:
		s = vc.walk(n.inner, s)
		vc.capture(&s, n.name)
	case *call:
		for _, v := range n.args {
			vc.use(s, v)
		}
		if n.capture {
			vc.capture(&s, n.name)
		}
		for _, alias := range n.aliases {
			vc.capture(&s, alias)
		}
	case *look:
		// What it captures is its own, and dropped; what was ready outside
		// is until a block runs in it.
		alone, called := newScope(n.inner), map[string]string{}
		for g, key := range alone.posKey {
			called[key] = vc.sc.posKey[g] // its groups are numbered on from those before it
		}
		inner := &valueCheck{names: vc.names, sc: vc.sc, blocks: vc.blocks, own: map[string]bool{}, mixed: with(vc.mixed, nil)}
		for was := range alone.keys {
			key := cmp.Or(called[was], was)
			inner.own[key] = true
			if alone.many[was] || vc.sc.keys[key] || s.made[key] || s.outside[key] {
				inner.mixed[key] = true
			}
		}
		inner.walk(n.inner, seen{ready: s.ready, outside: with(s.made, s.outside), open: s.open, hidden: s.hidden})
		s = vc.past(n.inner, s)
	case *textOf:
		vc.use(s, n.v)
	case *myVar:
		if n.v != nil {
			vc.use(s, n.v)
			if !isDynamic(n.name) && slices.Contains(varsIn(n.v, nil), n.name) {
				panic(fmt.Sprintf("grammar: $%s can't be given a value made from its own, as Raku says: only a dynamic variable can", n.name))
			}
		}
		vc.names.declare(n.name)
	case *code:
		s = vc.blockRan(s) // its own, so everything made is ready in it, and after it
		for _, v := range n.args {
			vc.use(s, v)
		}
	case anchor:
		if n == aBlock {
			s = vc.blockRan(s)
		}
	case *paramsOf:
		panic("grammar: Params is for the whole body of a rule, given to Token or Regex")
	case patterns:
		// Compiled alone, so they have no variables.
	default:
		for _, c := range children(n) {
			s = vc.walk(c, s)
		}
	}
	return s
}

func both(a, b map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		if b[k] {
			out[k] = true
		}
	}
	return out
}

// checkValues panics if a value in body, a rule's, reads a variable or a
// capture that isn't there.
func checkValues(body Node, params []param, blocks bool) {
	uses := false
	walk(body, func(n Node) {
		switch n := n.(type) {
		case *textOf, *paramsOf, *myVar:
			uses = true
		case *call:
			uses = uses || len(n.args) > 0
		case *code:
			uses = uses || len(n.args) > 0
		}
	})
	if uses {
		vc := &valueCheck{names: &declared{}, sc: newScope(body), blocks: blocks}
		for _, p := range params {
			if p.def != nil {
				vc.use(seen{}, p.def)
			}
			vc.names.own = append(vc.names.own, p.name)
		}
		walk(body, func(n Node) {
			if my, ok := n.(*myVar); ok && slices.ContainsFunc(params, func(p param) bool { return p.name == my.name }) {
				panic(fmt.Sprintf("grammar: $%s is a parameter, so it can't be declared again", my.name))
			}
		})
		vc.walk(body, seen{})
	}
}
