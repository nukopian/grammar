package grammar

import (
	"math/rand"
	"regexp"
	"slices"
	"strings"
)

// swNode is a piece of a rule, which can write itself as source and make a
// text that it ought to match.
type swNode interface {
	src(sp func() string) string
	text(r *rand.Rand) string
	empty() bool // may match no text
	names(add func(string))
}

type swAtom struct {
	name, s string
	texts   []string
	zero    bool // matches no text: can't be quantified
	null    bool // may match none
}

func (a *swAtom) src(func() string) string { return a.s }
func (a *swAtom) text(r *rand.Rand) string { return a.texts[r.Intn(len(a.texts))] }
func (a *swAtom) empty() bool              { return a.zero || a.null }
func (a *swAtom) names(add func(string))   { add(a.name) }

// swJoin is source of several parts, one after another.
func swJoin(sp func() string, parts ...string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			gap := sp()
			if gap == "" && swMerges(out, p) {
				gap = " "
			}
			out += gap
		}
		out += p
	}
	return out
}

var swEndsName = regexp.MustCompile(`([@$:]!?\*?\w+|[+*?][?!:]? ?|\d)$`)

func swMerges(a, b string) bool {
	if b == "" {
		return false
	}
	c := b[0]
	word := c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	if word && swEndsName.MatchString(a) {
		return true
	}
	return strings.HasSuffix(a, "$") || strings.HasSuffix(a, "^") && c == '^' || strings.HasSuffix(a, ">") && c == '>' ||
		(c == ':' || c == '?' || c == '!') && !strings.HasSuffix(a, "]") || strings.HasSuffix(a, "&") || strings.HasSuffix(a, ")") && c == '>' || strings.HasSuffix(a, "%") && c == '%'
}

type swSeq []swNode

func (s swSeq) src(sp func() string) string {
	var parts []string
	for _, n := range s {
		parts = append(parts, n.src(sp))
	}
	return swJoin(sp, parts...)
}
func (s swSeq) text(r *rand.Rand) string {
	out := ""
	for i, n := range s {
		if i > 0 && r.Intn(3) == 0 {
			out += " "
		}
		out += n.text(r)
	}
	return out
}
func (s swSeq) empty() bool {
	for _, n := range s {
		if !n.empty() {
			return false
		}
	}
	return true
}
func (s swSeq) names(add func(string)) {
	for _, n := range s {
		n.names(add)
	}
}

// swInfix is two parts with an operator between.
type swInfix struct {
	op   string
	a, b swNode
}

func (n *swInfix) src(sp func() string) string { return swJoin(sp, n.a.src(sp), n.op, n.b.src(sp)) }
func (n *swInfix) text(r *rand.Rand) string {
	if r.Intn(2) == 0 {
		return n.a.text(r)
	}
	return n.b.text(r)
}
func (n *swInfix) empty() bool            { return n.a.empty() || n.b.empty() }
func (n *swInfix) names(add func(string)) { add(n.op); n.a.names(add); n.b.names(add) }

// swWrap is a part with brackets or the like round it.
type swWrap struct {
	name, open, close string
	in                swNode
	zero              bool // matches no text
}

func (n *swWrap) src(sp func() string) string {
	gap := sp()
	if strings.HasSuffix(n.open, "before") || strings.HasSuffix(n.open, "after") {
		gap = " "
	}
	end := sp()
	if s := n.in.src(sp); n.close == ">" {
		return n.open + gap + s + " " + n.close
	} else {
		if gap == "" && swMerges(n.open, s) {
			gap = " "
		}
		return n.open + gap + s + end + n.close
	}
}
func (n *swWrap) text(r *rand.Rand) string {
	if n.zero {
		return ""
	}
	return n.in.text(r)
}
func (n *swWrap) empty() bool            { return n.zero || n.in.empty() }
func (n *swWrap) names(add func(string)) { add(n.name); n.in.names(add) }

func swGroup(n swNode) swNode { return &swWrap{name: "[ ]", open: "[", close: "]", in: n} }
func swCap(n swNode) swNode   { return &swWrap{name: "( )", open: "(", close: ")", in: n} }

// swNamed is $<z>= before a part.
type swNamed struct {
	name string
	in   swNode
}

func (n *swNamed) src(sp func() string) string { return "$<" + n.name + ">=" + n.in.src(sp) }
func (n *swNamed) text(r *rand.Rand) string    { return n.in.text(r) }
func (n *swNamed) empty() bool                 { return n.in.empty() }
func (n *swNamed) names(add func(string))      { add("$<z>="); n.in.names(add) }

// swMod is a modifier before the rest.
type swMod struct {
	s  string
	in swNode
}

func (n *swMod) src(sp func() string) string { return n.s + " " + n.in.src(sp) }
func (n *swMod) text(r *rand.Rand) string {
	t := n.in.text(r)
	if r.Intn(2) == 0 {
		return strings.ToUpper(t)
	}
	return t
}
func (n *swMod) empty() bool            { return n.in.empty() }
func (n *swMod) names(add func(string)) { add(n.s); n.in.names(add) }

// swQuant is a part repeated.
type swQ struct {
	s      string
	lo, hi int
	many   bool // no maximum
}

var swQuants = []swQ{
	{"?", 0, 1, false}, {"*", 0, 3, true}, {"+", 1, 3, true}, {"??", 0, 1, false}, {"*?", 0, 3, true}, {"+?", 1, 3, true},
	{"?!", 0, 1, false}, {"*!", 0, 3, true}, {"+!", 1, 3, true}, {"?:", 0, 1, false}, {"*:", 0, 3, true}, {"+:", 1, 3, true},
	{" ** 2", 2, 2, false}, {" ** 1..2", 1, 2, false}, {" ** 0..2", 0, 2, false}, {" ** 1..*", 1, 3, true}, {" ** 0", 0, 0, false},
	{" **? 1..2", 1, 2, false}, {" **! 1..2", 1, 2, false}, {" **: 1..2", 1, 2, false}, {" **? 0..*", 0, 3, true}, {":", 1, 1, false},
}

// swGives has a repeat written with a !, so that it can give back: 1 for one with
// %%, and 2 for any.
var swGives int

type swQuant struct {
	in    swNode
	q     swQ
	sepOp string // "", % or %%
	sep   swNode
}

func (n *swQuant) src(sp func() string) string {
	q := n.q.s
	if swGives > 1 || swGives == 1 && n.sepOp == "%%" {
		switch {
		case strings.HasPrefix(q, " ** "):
			q = " **! " + q[4:]
		case strings.HasPrefix(q, " **: "):
			q = " **! " + q[5:]
		case len(q) == 1 && q != ":":
			q += "!"
		case len(q) == 2 && q[1] == ':':
			q = q[:1] + "!"
		case q == ":":
			q = ""
		}
	}
	out := n.in.src(sp)
	gap := sp()
	if gap == "" && q != ":" && swMerges(out, "") {
		gap = " "
	}
	out += gap + strings.TrimLeft(q, " ")
	if n.sepOp != "" {
		gap := sp()
		if strings.HasSuffix(q, "*") && gap == "" {
			gap = sp()
		}
		out += gap + n.sepOp + swGap(sp, n.sep.src(sp))
	}
	return out
}
func swGap(sp func() string, s string) string {
	return sp() + s
}
func (n *swQuant) text(r *rand.Rand) string {
	k := n.q.lo + r.Intn(n.q.hi-n.q.lo+1)
	out := ""
	for i := range k {
		if i > 0 {
			if r.Intn(6) == 0 {
				out += " "
			}
			if n.sepOp != "" {
				out += n.sep.text(r)
				if r.Intn(6) == 0 {
					out += " "
				}
			}
		}
		out += n.in.text(r)
	}
	if n.sepOp == "%%" && r.Intn(2) == 0 {
		out += n.sep.text(r)
	}
	return out
}
func (n *swQuant) empty() bool { return n.q.lo == 0 || n.in.empty() }
func (n *swQuant) names(add func(string)) {
	add(strings.TrimSpace(n.q.s))
	if n.sepOp != "" {
		add(n.sepOp)
		n.sep.names(add)
	}
	n.in.names(add)
}

// swGoal is a ~ b c.
type swGoal struct{ a, b, c swNode }

func (n *swGoal) src(sp func() string) string {
	return swJoin(sp, n.a.src(sp), "~", n.b.src(sp), n.c.src(sp))
}
func (n *swGoal) text(r *rand.Rand) string { return swSeq{n.a, n.c, n.b}.text(r) }
func (n *swGoal) empty() bool              { return n.a.empty() && n.b.empty() && n.c.empty() }
func (n *swGoal) names(add func(string))   { add("~"); n.a.names(add); n.b.names(add); n.c.names(add) }

var swAtoms = []*swAtom{
	{name: "letter", s: "a", texts: []string{"a"}},
	{name: "letters", s: "ab", texts: []string{"ab"}},
	{name: "''", s: "'b'", texts: []string{"b"}},
	{name: "' '", s: "'b c'", texts: []string{"b c"}},
	{name: `""`, s: `"a\x62"`, texts: []string{"ab"}},
	{name: "empty ''", s: "''", texts: []string{""}, null: true},
	{name: ".", s: ".", texts: []string{"a", "b", "1", "é"}},
	{name: `\d`, s: `\d`, texts: []string{"1", "2"}},
	{name: `\D`, s: `\D`, texts: []string{"a", "-"}},
	{name: `\w`, s: `\w`, texts: []string{"a", "b", "1", "_"}},
	{name: `\W`, s: `\W`, texts: []string{"-", " "}},
	{name: `\s`, s: `\s`, texts: []string{" ", "\n"}},
	{name: `\S`, s: `\S`, texts: []string{"a", "-"}},
	{name: `\h`, s: `\h`, texts: []string{" ", "\t"}},
	{name: `\v`, s: `\v`, texts: []string{"\n"}},
	{name: `\n`, s: `\n`, texts: []string{"\n"}},
	{name: `\N`, s: `\N`, texts: []string{"a", "b"}},
	{name: `\t`, s: `\t`, texts: []string{"\t"}},
	{name: `\-`, s: `\-`, texts: []string{"-"}},
	{name: `\x`, s: `\x61`, texts: []string{"a"}},
	{name: `\x[ ]`, s: `\x[61,62]`, texts: []string{"ab"}},
	{name: `\X`, s: `\X61`, texts: []string{"b", "1"}},
	{name: "<[ ]>", s: "<[ab]>", texts: []string{"a", "b"}},
	{name: "<[..]>", s: "<[a..c 1]>", texts: []string{"a", "c", "1"}},
	{name: "<-[ ]>", s: "<-[a]>", texts: []string{"b", "1"}},
	{name: "<+ ->", s: "<[a..c]-[b]>", texts: []string{"a", "c"}},
	{name: "<+name>", s: "<+alpha+digit>", texts: []string{"a", "1"}},
	{name: "<+rule>", s: "<+u+[a]>", texts: []string{"a", "1"}},
	{name: "<:L>", s: "<:L>", texts: []string{"a", "b", "é"}},
	{name: "<:!L>", s: "<:!L>", texts: []string{"1", "-"}},
	{name: "^", s: "^", texts: []string{""}, zero: true},
	{name: "$", s: "$", texts: []string{""}, zero: true},
	{name: "^^", s: "^^", texts: []string{"", "\n"}, zero: true},
	{name: "$$", s: "$$", texts: []string{"", "\n"}, zero: true},
	{name: "<<", s: "<<", texts: []string{""}, zero: true},
	{name: ">>", s: ">>", texts: []string{""}, zero: true},
	{name: "«", s: "«", texts: []string{""}, zero: true},
	{name: "»", s: "»", texts: []string{""}, zero: true},
	{name: "{}", s: "{}", texts: []string{""}, zero: true},
	{name: "<?>", s: "<?>", texts: []string{""}, zero: true},
	{name: "<!>", s: "<!>", texts: []string{""}, zero: true},
	{name: "<?{ }>", s: "<?{ yes($/) }>", texts: []string{""}, zero: true},
	{name: "<!{ }>", s: "<!{ no($/) }>", texts: []string{""}, zero: true},
	{name: "<?before>", s: "<?before \\w>", texts: []string{""}, null: true},
	{name: "<!before>", s: "<!before b>", texts: []string{""}, null: true},
	{name: "<?after>", s: "<?after a>", texts: []string{"", "a"}, null: true},
	{name: "<!after>", s: "<!after b>", texts: []string{""}, null: true},
	{name: "<?name>", s: "<?alpha>", texts: []string{""}, null: true},
	{name: "<!name>", s: "<!u>", texts: []string{""}, null: true},
	{name: "<name>", s: "<u>", texts: []string{"1", "2"}},
	{name: "<name> token", s: "<w>", texts: []string{"a", "ab"}},
	{name: "<name> empty", s: "<e>", texts: []string{"", "a"}, null: true},
	{name: "<name> regex", s: "<r>", texts: []string{"a", "aa"}},
	{name: "<name> rule", s: "<s>", texts: []string{"b c", "b c "}},
	{name: "<name> captures", s: "<m>", texts: []string{"1,"}},
	{name: "<name> proto", s: "<y>", texts: []string{"a", "ab"}},
	{name: "<.name>", s: "<.u>", texts: []string{"1"}},
	{name: "<alias=name>", s: "<x=u>", texts: []string{"1"}},
	{name: "<alias=.name>", s: "<x=.u>", texts: []string{"1"}},
	{name: "<name( )>", s: "<p('b')>", texts: []string{"b"}},
	{name: "<name: >", s: "<p: 'b'>", texts: []string{"b"}},
	{name: "<ws>", s: "<.ws>", texts: []string{"", " "}, null: true},
	{name: "<alpha>", s: "<alpha>", texts: []string{"a", "_"}},
	{name: "<punct>", s: "<punct>", texts: []string{"-", ","}},
	{name: "@list", s: "@l", texts: []string{"a", "ab", "b c"}},
	{name: "<@list>", s: "<@pl>", texts: []string{"aa", "1b"}},
	{name: "(a)", s: "(\\w)", texts: []string{"a", "1"}},
	{name: "$<q>=", s: "$<q>=\\d", texts: []string{"1"}},
	{name: "$<q>=( )", s: "$<q>=(a)", texts: []string{"a"}},
	{name: "$<q>", s: "$<k>=a $<k>", texts: []string{"aa"}},
	{name: "$0", s: "(b) {} $0", texts: []string{"bb"}},
	{name: ":my", s: ":my $v = 'b'; $v", texts: []string{"b"}},
}

func swUnit(a *swAtom) bool { // one atom to the syntax, so it can be quantified and named
	return a.name != "$<q>" && a.name != "$0" && a.name != ":my" && !strings.HasPrefix(a.name, "$<q>=")
}

// swPairs is every pair of atoms in every place, every atom with every
// quantifier, and so on.
func swPairs(yield func(form string, n swNode)) {
	lit := &swAtom{name: "letter", s: "c", texts: []string{"c"}}
	q := func(s string) swQ {
		for _, q := range swQuants {
			if q.s == s {
				return q
			}
		}
		panic(s)
	}
	unit := func(a *swAtom) swNode {
		if swUnit(a) {
			return a
		}
		return swGroup(a)
	}
	for _, a := range swAtoms {
		for _, b := range swAtoms {
			yield("A B", swSeq{a, b})
			yield("[A|B]", swSeq{swGroup(&swInfix{"|", a, b}), lit})
			yield("A|B", &swInfix{"|", a, b})
			yield("[A||B]", swSeq{swGroup(&swInfix{"||", a, b}), lit})
			yield("A&B", &swInfix{"&", a, b})
			yield("A&&B c", swSeq{swGroup(&swInfix{"&&", a, b}), lit})
			yield("<?before A> B", swSeq{&swWrap{name: "<?before>", open: "<?before", close: ">", in: a, zero: true}, b})
			yield("<!before A> B", swSeq{&swWrap{name: "<!before>", open: "<!before", close: ">", in: a, zero: true}, b})
			yield("A <?after B>", swSeq{a, &swWrap{name: "<?after>", open: "<?after", close: ">", in: b, zero: true}})
			yield("(A) B", swSeq{swCap(a), b})
			yield("$<z>=A B", swSeq{&swNamed{"z", unit(a)}, b})
			yield("$<z>=[A B]", &swNamed{"z", swGroup(swSeq{a, b})})
			yield("$<z>=(A B)", &swNamed{"z", swCap(swSeq{a, b})})
			if swUnit(a) && swUnit(b) {
				yield("A~B c", &swGoal{a, b, lit})
				yield("c~A B", &swGoal{lit, a, b})
			}
			if !a.zero && !(a.null && b.empty()) {
				yield("A+%B", &swQuant{unit(a), q("+"), "%", unit(b)})
				yield("A*%%B c", swSeq{&swQuant{unit(a), q("*"), "%%", unit(b)}, lit})
				yield("$<z>=A+%B", &swNamed{"z", &swQuant{unit(a), q("+"), "%", unit(b)}})
			}
			if !a.empty() || !b.empty() {
				yield("[A B]+", &swQuant{swGroup(swSeq{a, b}), q("+"), "", nil})
				yield("(A B)* c", swSeq{&swQuant{swCap(swSeq{a, b}), q("*"), "", nil}, lit})
			}
		}
		if a.zero {
			continue
		}
		comma := &swAtom{name: "''", s: "','", texts: []string{","}}
		for _, qq := range swQuants {
			if a.null && qq.many {
				continue
			}
			for _, sep := range []string{"", "%", "%%"} {
				if qq.s == ":" && sep != "" {
					continue
				}
				var s swNode = comma
				u := unit(a)
				yield("Aq", &swQuant{u, qq, sep, s})
				yield("Aq A", swSeq{&swQuant{u, qq, sep, s}, a})
				yield("(A)q", &swQuant{swCap(a), qq, sep, s})
				yield("[A]q", &swQuant{swGroup(a), qq, sep, s})
				yield("$<z>=Aq", swSeq{&swNamed{"z", &swQuant{u, qq, sep, s}}, lit})
				yield("$<z>=(A)q", swSeq{&swNamed{"z", &swQuant{swCap(a), qq, sep, s}}, lit})
				yield("$<z>=[A]q", swSeq{&swNamed{"z", &swQuant{swGroup(a), qq, sep, s}}, lit})
				yield("[$<z>=A]q", &swQuant{swGroup(&swNamed{"z", u}), qq, sep, s})
				yield("<?after Aq>", swSeq{u, &swWrap{name: "<?after>", open: "<?after", close: ">", in: &swQuant{u, qq, sep, s}, zero: true}})
			}
		}
	}
	for _, m := range []string{":i", ":!i", ":r", ":!r", ":s", ":!s"} {
		for _, a := range swAtoms {
			yield("M A A", &swMod{m, swSeq{a, a}})
			yield("[M A] A", swSeq{swGroup(&swMod{m, a}), a})
			yield("A M A", swSeq{a, &swMod{m, a}})
			yield("M A|A", &swMod{m, &swInfix{"|", a, lit}})
			if !a.empty() {
				for _, qq := range swQuants {
					yield("[M Aq] A", swSeq{swGroup(&swMod{m, &swQuant{unit(a), qq, "", nil}}), a})
				}
			}
		}
	}
	for _, q1 := range swQuants {
		for _, q2 := range swQuants {
			for _, a := range []*swAtom{swAtoms[0], swAtoms[9], swAtoms[49], swAtoms[52]} {
				in := &swQuant{a, q1, "", nil}
				yield("Aq Aq", swSeq{in, &swQuant{a, q2, "", nil}})
				yield("Aq%[Bq]", &swQuant{a, q1, "%", swGroup(&swQuant{lit, q2, "", nil})})
				if q1.lo > 0 || !q2.many {
					yield("[Aq]q", swSeq{&swQuant{swGroup(in), q2, "", nil}, a})
					yield("(Aq)q", &swQuant{swCap(in), q2, "", nil})
				}
			}
		}
	}
}

// swRandom is a tree of pieces put together at random.
func swRandom(r *rand.Rand, depth int) swNode {
	if depth == 0 {
		return swAtoms[r.Intn(len(swAtoms))]
	}
	sub := func() swNode { return swRandom(r, r.Intn(depth)) }
	unit := func(n swNode) swNode {
		if a, ok := n.(*swAtom); ok && swUnit(a) && !a.zero {
			return n
		}
		if r.Intn(3) == 0 {
			return swCap(n)
		}
		return swGroup(n)
	}
	switch r.Intn(13) {
	case 0, 1, 2:
		return swSeq{sub(), sub()}
	case 3:
		return swSeq{sub(), sub(), sub()}
	case 4, 5, 6:
		q := swQuants[r.Intn(len(swQuants))]
		n := sub()
		for q.many && n.empty() {
			n = sub()
		}
		out := &swQuant{in: unit(n), q: q}
		if r.Intn(3) == 0 && q.s != ":" {
			out.sepOp = []string{"%", "%%"}[r.Intn(2)]
			sep := sub()
			if a, ok := sep.(*swAtom); ok && a.zero {
				sep = swAtoms[2]
			}
			out.sep = unit(sep)
		}
		return out
	case 7:
		return swGroup(&swInfix{[]string{"|", "||", "&", "&&"}[r.Intn(4)], sub(), sub()})
	case 8:
		return swGroup(&swInfix{[]string{"|", "||"}[r.Intn(2)], &swInfix{[]string{"|", "&", "&&"}[r.Intn(3)], sub(), sub()}, sub()})
	case 9:
		if r.Intn(2) == 0 {
			return swCap(sub())
		}
		return &swNamed{"z", unit(sub())}
	case 10:
		look := []string{"<?before", "<!before", "<?after", "<!after"}[r.Intn(4)]
		return &swWrap{name: look + ">", open: look, close: ">", in: sub(), zero: true}
	case 11:
		return swGroup(&swMod{[]string{":i", ":!i", ":r", ":!r", ":s", ":!s"}[r.Intn(6)], sub()})
	}
	return &swGoal{unit(sub()), unit(sub()), unit(sub())}
}

// swMake turns a node into cases: each kind of rule, with spaces and without.
func swMake(n swNode, seed int64, kinds []string, spaces []int) []swCase {
	var out []swCase
	for _, k := range kinds {
		for _, s := range spaces {
			r := rand.New(rand.NewSource(seed))
			sp := func() string { return "" }
			if s == 1 {
				sp = func() string { return " " }
			} else if s == 2 {
				sp = func() string { return []string{"", " "}[r.Intn(2)] }
			}
			var ins []string
			for range 7 {
				t := n.text(r)
				if t != "" && r.Intn(4) == 0 {
					rs := []rune(t)
					i := r.Intn(len(rs))
					switch r.Intn(3) {
					case 0:
						rs = slices.Delete(rs, i, i+1)
					case 1:
						rs = slices.Insert(rs, i, rs[i])
					default:
						rs = slices.Insert(rs, i, ' ')
					}
					t = string(rs)
				}
				if !slices.Contains(ins, t) {
					ins = append(ins, t)
				}
			}
			c := swCase{Kind: k, Body: n.src(sp), Inputs: ins}
			if s != 2 {
				swGives = 1
				c.Gives = append(c.Gives, [2]string{k, n.src(sp)})
				if k == "rule" || strings.Contains(c.Body, ":s ") {
					swGives = 2
					c.Gives = append(c.Gives, [2]string{k, n.src(sp)}, [2]string{"regex", ":s " + n.src(sp)})
				}
				swGives = 0
			}
			out = append(out, c)
		}
	}
	return out
}
