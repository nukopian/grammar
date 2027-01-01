package grammar

import (
	"fmt"
	"slices"
	"strings"
)

// A grammar's nodes, parameters and arguments written in Raku's syntax, for the
// comments of an EBNF and for a railroad diagram. The text in them is written by
// quote.go.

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

// rakuText is n in Raku syntax.
func rakuText(n Node) string { return rakuWriter{}.text(n) }

// rakuWriter writes a node in Raku syntax, at some place in a pattern.
type rakuWriter struct {
	// inOrder is whether it's in a branch after a ||, and in no brackets there, where a
	// word list is tried in order and not by its longest phrase; see words.inOrder.
	inOrder bool
}

// count is n's quantifier: +, ** 2..5 % ','. After it, or before a count, comes
// what says how much it gives back: ?, ! or, if it's possessive, a colon.
func (w rakuWriter) count(n *Quant, possessive bool) string {
	var s, frugal string
	if n.frugal {
		frugal = "?"
	} else if n.gives {
		frugal = "!"
	} else if possessive {
		frugal = ":"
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
		sep := w.atom(n.sep)
		switch unguarded(n.sep).(type) {
		case *call, *group:
			if strings.HasPrefix(sep, "$<") {
				sep = "[ " + sep + " ]" // Raku takes a name there, and grammar doesn't
			}
		}
		s += " " + sep
	}
	return strings.TrimPrefix(s, " ")
}

// atom is n in Raku syntax, in brackets unless it's one atom.
func (w rakuWriter) atom(n Node) string {
	switch n := n.(type) {
	case lit, class, words, patterns, re, *call, symText, *look, *code, *textOf, backref, *group, anchor:
		return w.text(n)
	case *mode:
		if n.ci == nil && n.ratchet == nil {
			return w.atom(n.inner)
		}
	case seq:
		if len(n) == 1 {
			return w.atom(n[0])
		}
	}
	return "[ " + rakuText(n) + " ]"
}

// text is n in Raku syntax.
func (w rakuWriter) text(n Node) string {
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
	case words:
		switch {
		case n.inOrder && !w.inOrder:
			return "[ || " + describe(n, false) + " ]"
		case w.inOrder && !n.inOrder:
			return "[ " + describe(n, false) + " ]"
		}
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
		if inner, ok := unguarded(n.inner).(seq); ok && len(inner) == 0 {
			return map[bool]string{false: "<?>", true: "<!>"}[n.neg]
		}
		sign, way := "?", "before "
		if n.neg {
			sign = "!"
		}
		if n.behind {
			way = "after "
		}
		if c, ok := unguarded(n.inner).(*call); ok && n.rule {
			return "<" + sign + strings.TrimPrefix(w.text(c), "<.")
		}
		end := ">"
		if endsInLook(n.inner) {
			end = " >" // >> would be the end of a word
		}
		return "<" + sign + way + rakuText(n.inner) + end
	case seq:
		return list(" ", func(c Node) string {
			switch c.(type) {
			case *Quant, commit, *named, *myVar:
				return w.text(c)
			}
			return w.atom(c)
		})
	case *goal:
		return w.atom(n.open) + " ~ " + w.atom(n.close) + " " + w.atom(n.inner)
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
			in := w
			if i > 0 {
				in.inOrder = choiceKind(n) == 0 // an & or a | ends it
			}
			if goesOn || choiceKind(c) < choiceKind(n) {
				b.WriteString("[ " + rakuText(c) + " ]")
			} else {
				b.WriteString(in.text(c))
			}
		}
		return b.String()
	case *Quant:
		return w.repeat(n, false)
	case *group:
		s := "( " + rakuText(n.inner) + " )"
		if n.name != "" {
			s = "$<" + n.name + ">=" + s
		}
		return s
	case *named:
		if s, ok := unguarded(n.inner).(seq); ok && len(s) == 1 { // one ( … ) or <p>, whose brackets matter; see quantified
			return "$<" + n.name + ">=[ " + rakuText(s) + " ]"
		}
		return "$<" + n.name + ">=" + w.atom(n.inner)
	case commit:
		if q, ok := unguarded(n.inner).(*Quant); ok && !q.frugal && !q.gives {
			return w.repeat(q, true)
		}
		return w.atom(n.inner) + ":"
	case *mode:
		return adverbs(n) + w.text(n.inner)
	}
	return describe(n, false) // a list, a regex, a backreference, a variable, a code assertion or :my
}

// repeat is n in Raku syntax, possessive or not.
func (w rakuWriter) repeat(n *Quant, possessive bool) string {
	count := w.count(n, possessive)
	if strings.HasPrefix(count, "**") {
		count = " " + count
	}
	inner := unguarded(n.item)
	if one, ok := inner.(seq); ok && len(one) == 1 || matchesNothing(inner) {
		// One in brackets is kept, where without them it may not be; see stepLoose.
		// And Raku won't repeat an anchor but in brackets.
		return "[ " + rakuText(n.item) + " ]" + count
	}
	item := w.atom(n.item) // not before, or each level of brackets is written twice
	switch c := inner.(type) {
	case *call, *group:
		named := strings.HasPrefix(item, "$<")
		if call, ok := c.(*call); named && (n.trailing || ok && len(call.aliases) > 2) {
			// With %%, or in front of brackets, the name is for all of the text.
			item = "[ " + item + " ]"
		}
	}
	return item + count
}

// endsInLook reports whether the last thing that rakuText writes of n is a lookaround
// with a pattern in it.
func endsInLook(n Node) bool {
	switch n := n.(type) {
	case *look:
		in, empty := n.inner.(seq)
		return !n.rule && !(empty && len(in) == 0)
	case seq, conj, *alt, first:
		c := children(n)
		return len(c) > 0 && endsInLook(c[len(c)-1])
	case *goal:
		return endsInLook(n.inner)
	case *mode:
		return endsInLook(n.inner)
	case *named:
		return endsInLook(n.inner)
	case *Quant:
		return n.sep != nil && endsInLook(n.sep)
	case commit:
		return endsInLook(n.inner)
	}
	return false
}

// unguarded is n without what's put round it when a :my is in it, which isn't written.
func unguarded(n Node) Node {
	for {
		m, ok := n.(*mode)
		if !ok || m.ci != nil || m.ratchet != nil {
			return n
		}
		n = m.inner
	}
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
