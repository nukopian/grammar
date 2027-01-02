package grammar

import (
	"io"
	"strings"
)

// tracer writes a trace; see Trace. depth is how far the trace is indented: the rules
// that haven't matched yet. A rule that has matched stays at its caller's
// depth when matching backtracks into it, so the rules it calls as it
// tries again are traced beside it, as Raku's tracer traces them.
type tracer struct {
	w     io.Writer
	depth int
	b     strings.Builder
}

func (t *tracer) line(s string) {
	t.b.Reset()
	t.b.WriteString(strings.Repeat("|  ", t.depth))
	t.b.WriteString(s)
	t.b.WriteByte('\n')
	io.WriteString(t.w, t.b.String())
}

// matched prints a rule's match of text, cut, as Grammar::Tracer cuts it,
// to fit 60 characters less three for each level of depth.
func (t *tracer) matched(text []rune) {
	n := 60 - 3*t.depth
	if n <= 0 {
		t.line("* MATCH")
		return
	}
	if len(text) > n {
		text = text[:n]
	}
	t.line("* MATCH " + asRakuPrints(text))
}

// traced reports whether r is traced: built-in rules aren't, as Raku's
// aren't methods Grammar::Tracer wraps.
func traced(r *rule) bool { return builtins.rules[r.name] != r }

// matchTraced is call.match with r traced: its name on entry, and
// whether it matched once its body has.
func (n *call) matchTraced(st *state, pos int, c *capList, e env, k cont, r *rule) bool {
	t := st.trace
	t.line(r.name)
	t.depth++
	done := false
	ok := n.run(st, pos, c, e, func(p int, cc *capList) bool {
		if !done {
			done = true
			t.depth--
			t.matched(st.in[pos:p])
		}
		return k(p, cc)
	}, r)
	if !done {
		t.depth--
		t.line("* FAIL")
	}
	return ok
}
