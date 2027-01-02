package grammar

import "sync"

// Calls to rules, and how a call's match is captured.

// call is a node that matches another rule, by its name.
type call struct {
	name    string
	id      int      // the name's number, for ruleOf; see ruleID
	capture bool     // false for <.name>
	aliases []string // <alias=name>, and another for $<name>=<alias=name>
	args    []val    // <name(…)>; see params.go
}

// ruleIDs number rule names as calls to them are made, from 1, so that a
// state can keep the rules it has looked up in a slice; see ruleOf.
var ruleIDs = struct {
	sync.Mutex
	m map[string]int
}{m: map[string]int{}}

// ruleID is name's number, given it the first time it's asked for.
func ruleID(name string) int {
	ruleIDs.Lock()
	defer ruleIDs.Unlock()
	id, ok := ruleIDs.m[name]
	if !ok {
		id = len(ruleIDs.m) + 1
		ruleIDs.m[name] = id
	}
	return id
}

// ruleOf is the rule n calls, as st's grammar sees it. With the fast paths
// on, it's kept on the state, by the name's number, until a grammar
// changes, rather than looked up through the grammar and its parents at
// every call; a state used again for another search keeps them.
func (st *state) ruleOf(n *call) *rule {
	if !fastPaths || n.id == 0 {
		return st.g.lookup(n.name)
	}
	if gen := generation.Load(); st.rulesGen != gen {
		clear(st.rules)
		st.rulesGen = gen
	}
	if n.id < len(st.rules) {
		if r := st.rules[n.id]; r != nil {
			return r
		}
	}
	r := st.g.lookup(n.name)
	if r != nil {
		if n.id >= len(st.rules) {
			st.rules = append(st.rules, make([]*rule, n.id+1-len(st.rules))...)
		}
		st.rules[n.id] = r
	}
	return r
}

// Call is <name>: it matches the rule name and captures it under that name.
func Call(name string) Node { return &call{name: name, id: ruleID(name), capture: true} }

// Silent is <.name>: it matches the rule name without capturing it.
func Silent(name string) Node { return &call{name: name, id: ruleID(name)} }

// Alias is <alias=name>. As in Raku, the match is captured under both names.
func Alias(alias, name string) Node {
	return &call{name: name, id: ruleID(name), capture: true, aliases: []string{alias}}
}

// AliasOnly is <alias=.name>, captured only as alias.
func AliasOnly(alias, name string) Node {
	return &call{name: name, id: ruleID(name), aliases: []string{alias}}
}

// match finds the rule that n names, and matches it.
func (n *call) match(st *state, pos int, c *capList, e env, k cont) bool {
	st.tick()
	st.deeper()
	defer st.shallower()
	r := st.ruleOf(n)
	if r == nil {
		panic("grammar: no rule " + n.name + " in " + st.g.name)
	}
	if r.vars != nil {
		return n.matchWith(st, pos, c, e, k, r)
	}
	if st.trace != nil && traced(r) {
		return n.matchTraced(st, pos, c, e, k, r)
	}
	return n.run(st, pos, c, e, k, r)
}

// run matches a call to r, the rule it names.
func (n *call) run(st *state, pos int, c *capList, e env, k cont, r *rule) bool {
	if r.proto {
		return n.matchProto(st, pos, c, e, k, r)
	}
	ce := env{ratchet: ratchetIf(r.ratchet), sc: r.sc}
	t := st.tr
	if t == nil && r.ratchet && fastPaths {
		// Without finish, which a closure would allocate at every call.
		p, inner, ok := once(r.body, st, pos, start(r.code, pos), ce)
		return ok && k(p, n.captured(c, r, pos, p, inner))
	}
	finish := func(p int, inner *capList) bool {
		return k(p, n.captured(c, r, pos, p, inner))
	}
	if t == nil {
		if r.ratchet {
			p, inner, ok := once(r.body, st, pos, start(r.code, pos), ce)
			return ok && finish(p, inner)
		}
		return r.body.match(st, pos, start(r.code, pos), ce, finish)
	}
	// Tracking failures: keep the rule on the stack while its body
	// matches, and off it while the caller goes on.
	f := frame{r.name, pos}
	t.enter(f)
	if r.ratchet {
		p, inner, ok := once(r.body, st, pos, start(r.code, pos), ce)
		t.leave(f)
		if !ok && r.name == "ws" {
			st.failSpace(pos, r)
		}
		return ok && finish(p, inner)
	}
	matched := false
	ok := r.body.match(st, pos, start(r.code, pos), ce, func(p int, inner *capList) bool {
		matched = true
		t.leave(f)
		res := finish(p, inner)
		t.enter(f)
		return res
	})
	t.leave(f)
	if !matched && r.name == "ws" {
		st.failSpace(pos, r)
	}
	return ok
}

// captured is c with the match of r added, as the call captures it: under its
// name, its aliases, both or neither. The match is from pos to p, and inner are
// its captures.
func (n *call) captured(c *capList, r *rule, pos, p int, inner *capList) *capList {
	m := mnode{rule: r.name, from: pos, to: p, caps: inner, sc: r.sc, words: r.words}
	if r.marked && !hasSpan(inner) {
		m.words = nil // the list was left out, as in @list? <!before ':'>
	}
	rest := n.aliases
	switch {
	case n.capture && len(rest) > 0:
		c, rest = captureTwice(n.name, rest[0], m, c), rest[1:]
	case n.capture:
		return captureAs(n.name, m, c)
	case len(rest) > 0:
		c, rest = captureAs(rest[0], m, c), rest[1:]
	}
	for _, alias := range rest {
		c = &capList{alias, c.m, c}
	}
	return c
}

// captureAs is c with m captured under key. The capture and its match are
// made in one allocation, as they're kept and dropped together.
func captureAs(key string, m mnode, c *capList) *capList {
	x := &struct {
		c capList
		m mnode
	}{capList{key: key, next: c}, m}
	x.c.m = &x.m
	return &x.c
}

// captureTwice is c with m captured under key, then under alias, sharing
// the one match, as <alias=name> does; see builder.
func captureTwice(key, alias string, m mnode, c *capList) *capList {
	x := &struct {
		c, a capList
		m    mnode
	}{m: m}
	x.c = capList{key, &x.m, c}
	x.a = capList{alias, &x.m, &x.c}
	return &x.a
}

// rematch goes on from v, the variant a proto chose, after what follows its
// first match has failed: if v and the caller backtrack, it tries v's other
// matches.
func (n *call) rematch(st *state, pos int, c *capList, e env, k cont, v *rule) bool {
	if v.ratchet || e.ratchet == ratchetOn {
		return false
	}
	f := frame{v.name, pos}
	enter := func() {
		if st.tr != nil {
			st.tr.enter(f)
		}
		if st.trace != nil {
			st.trace.enter(f)
			st.trace.depth++
		}
	}
	leave := func() {
		if st.tr != nil {
			st.tr.leave(f)
		}
		if st.trace != nil {
			st.trace.leave()
			st.trace.depth--
		}
	}
	callers := st.vars
	if v.vars != nil {
		st.vars = newVars(v, callers)
	}
	first := true
	enter()
	ok := v.body.match(st, pos, start(v.code, pos), env{sc: v.sc}, func(p int, inner *capList) bool {
		if first && !st.behind { // where the first way may be another; see once
			first = false
			return false
		}
		own := st.vars
		st.vars = callers
		leave()
		if k(p, n.captured(c, v, pos, p, inner)) {
			enter()
			return true
		}
		enter()
		st.vars = own
		return false
	})
	leave()
	if !ok {
		st.vars = callers
	}
	return ok
}

// matchProto matches a call to a proto: the variants the grammar can see are
// tried in order, as an alternation's branches are, and the first that
// matches wins. As in Raku, the call commits to it: if what follows fails, no
// other variant is tried, though one that's a regex can match another way,
// where the caller backtracks. Its match is the variant's, under the name
// the call captures with, so its action is the variant's.
func (n *call) matchProto(st *state, pos int, c *capList, e env, k cont, r *rule) bool {
	t := st.tr
	f := frame{r.name, pos}
	if t != nil {
		t.enter(f)
	}
	callers := st.vars
	try := func(v *rule) (int, *capList, bool) {
		// The variant's frame is inside the proto's, so a failure report,
		// which names the outermost rule, still names the proto; a limit
		// error names the variant.
		vf := frame{v.name, pos}
		if t != nil {
			t.enter(vf)
		}
		tr := st.trace
		if tr != nil {
			tr.line(v.name)
			tr.enter(vf)
			tr.depth++
		}
		if v.vars != nil {
			st.vars = newVars(v, callers)
		}
		p, inner, ok := once(v.body, st, pos, start(v.code, pos), env{ratchet: ratchetIf(v.ratchet), sc: v.sc})
		st.vars = callers
		if tr != nil {
			tr.leave()
			tr.depth--
			if ok {
				tr.matched(st.in[pos:p])
			} else {
				tr.line("* FAIL")
			}
		}
		if t != nil {
			t.leave(vf)
		}
		return p, inner, ok
	}
	rk := st.ranks(r.body.(*alt), false)
	order := rk.by.order(st, pos)
	if t == nil {
		for _, i := range order {
			if !rk.mayStart(st, i, pos) {
				continue
			}
			if p, inner, ok := try(r.variants[i]); ok {
				return k(p, n.captured(c, r.variants[i], pos, p, inner)) || n.rematch(st, pos, c, e, k, r.variants[i])
			}
		}
		return false
	}
	// For a failure report, every variant is tried, as in alt.matchAll.
	type result struct {
		end   int
		inner *capList
		ok    bool
	}
	results := make([]result, len(r.variants))
	for i, v := range r.variants {
		p, inner, ok := try(v)
		results[i] = result{p, inner, ok}
	}
	t.leave(f)
	for _, i := range order {
		if res := results[i]; res.ok {
			return k(res.end, n.captured(c, r.variants[i], pos, res.end, res.inner)) || n.rematch(st, pos, c, e, k, r.variants[i])
		}
	}
	if r.name == "ws" {
		st.failSpace(pos, r)
	}
	return false
}

// symText is <sym> in a variant's body, until the variant is added, when it
// becomes the variant's sym; see distinct.
type symText struct{}

func (symText) match(st *state, pos int, c *capList, e env, k cont) bool {
	panic("grammar: <sym> is only for a rule named name:sym<…>")
}

// Sym is <sym>: in a rule named name:sym<…>, it matches the text between
// the angle brackets, and captures it as sym, as Raku's does. So
// token period:sym<hour> { 'per ' <sym> } matches "per hour". As in Raku,
// it matches the text exactly, even under :i.
func Sym() Node { return Named("sym", symText{}) }
