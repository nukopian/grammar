package grammar

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Reading what Raku's syntax says of a rule's variables: its parameters, the
// arguments a call passes, the values that either can have, and :my. What they
// do as a rule matches is in params.go and vars.go.

// Params gives the rule whose body is n parameters, written as Raku
// writes them, without the brackets:
//
//	g.Token("field", Params(Seq(Var("label"), Var("sep"), Plus(Word)), "$label, $sep = ':'"))
//
// Var matches a parameter's value in n, and CallWith calls the rule with
// arguments. A parameter written $name? can be left out, as can one with a
// default. It panics if the parameters can't be read.
func Params(n Node, params string) Node {
	p := &parser{src: []rune(nfc(params + ")"))}
	defer func() {
		if r := recover(); r != nil {
			if pe, ok := r.(parseError); ok {
				panic(fmt.Sprintf("grammar: parameters %q: %s", params, pe.msg))
			}
			panic(r)
		}
	}()
	p.signature()
	if !p.eof() {
		p.fail("unexpected %q", string(p.src[p.i:len(p.src)-1]))
	}
	return &paramsOf{n, p.params}
}

const notAParam = "a parameter here is $name or $*name, with ? after it if it can be left out, or = and a value: " +
	"named (:$name), typed and array ones aren't supported"

// signature reads a rule's parameters, after the (, into p.params.
func (p *parser) signature() {
	p.params = []param{}
	for {
		p.ws()
		if p.eat(")") {
			return
		}
		name, ok := p.varName()
		if !ok {
			p.fail(notAParam)
		}
		q := param{name: name}
		if p.hasParam(q.name) {
			p.fail("$%s is declared twice", q.name)
		}
		q.optional = p.eat("?")
		p.ws()
		if !q.optional && p.eat("=") {
			q.def, q.optional = p.value(), true
			if caps := capsIn(q.def, nil); len(caps) > 0 {
				p.fail("%s can't be a default, as nothing is captured before the rule starts", caps[0])
			}
			p.ws()
		}
		if n := len(p.params); n > 0 && p.params[n-1].optional && !q.optional {
			p.fail("$%s must come before the parameters that can be left out, as Raku needs", q.name)
		}
		p.params = append(p.params, q)
		if !p.eat(",") && !p.peek(")") {
			p.fail(notAParam)
		}
	}
}

func (p *parser) hasParam(name string) bool {
	return slices.ContainsFunc(p.params, func(q param) bool { return q.name == name }) || slices.Contains(p.mys, name)
}

// args reads a call's arguments, after the rule's name: (…), or : and what
// comes before the >. It's nil if there are none.
func (p *parser) args() []val {
	if (p.peek("(") || p.peek(":")) && isSpace(p.src[p.i-1]) {
		p.fail("a call's arguments come straight after its name, with no space, as Raku needs")
	}
	closer := ")"
	if !p.eat("(") {
		if !p.eat(":") {
			return nil
		}
		closer = ">"
	}
	var out []val
	for {
		p.ws()
		if p.peek(closer) {
			break
		}
		out = append(out, p.value())
		p.ws()
		if !p.eat(",") && !p.peek(closer) {
			p.fail("expected , or %s after an argument", closer)
		}
	}
	if closer == ")" {
		p.eat(")")
	}
	return out
}

// value reads a value, for an argument or a default.
func (p *parser) value() val {
	p.ws()
	if p.eof() {
		p.fail("unexpected end of grammar")
	}
	switch r := p.src[p.i]; {
	case r == '\'' || r == '"':
		return p.quoted()
	case r == '~':
		// Its text, which is "" when there's nothing there, as Raku's is.
		p.i++
		p.ws()
		if p.peek("$") {
			if v := p.dollar(); v != nil {
				return joinVal{[]val{v}}
			}
		}
	case r == '$':
		if v := p.dollar(); v != nil {
			return v
		}
	case isASCIIDigit(r), r == '-' && p.i+1 < len(p.src) && isASCIIDigit(p.src[p.i+1]):
		return p.numeral()
	}
	p.fail("a value here is a string, a number, a variable ($name) or a capture ($<name> or $0): other Raku code isn't supported")
	return nil
}

func isASCIIDigit(r rune) bool { return r >= '0' && r <= '9' }

// numeral reads a whole number or a decimal, whose text is the number's as
// Raku writes it, so 1.50 is "1.5".
func (p *parser) numeral() val {
	start := p.i
	p.eat("-")
	digits := func() {
		for !p.eof() && isASCIIDigit(p.src[p.i]) {
			p.i++
		}
	}
	digits()
	whole := true
	if p.peek(".") && p.i+1 < len(p.src) && isASCIIDigit(p.src[p.i+1]) {
		whole = false
		p.i++
		digits()
	}
	s := string(p.src[start:p.i])
	if !p.eof() && (isWord(p.src[p.i]) || p.src[p.i] == '.') {
		p.fail("a number here is a whole one or a decimal, such as 24 or 1.5")
	}
	if whole {
		if n, err := strconv.Atoi(s); err == nil {
			return valueOf(n)
		}
		p.fail("%s is too large a number: quote it", s)
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || len(s) > 16 {
		p.fail("%s has too many digits: quote it", s)
	}
	n := valueOf(f).(textVal)
	n.rs = []rune(strconv.FormatFloat(f+0, 'f', -1, 64)) // + 0, as -0.0 is "0"
	return n
}

// dollar reads what a $ starts: a variable, or a capture. It's nil, with
// nothing read, if the $ starts neither.
func (p *parser) dollar() val {
	at := func(i int) rune {
		if p.i+i < len(p.src) {
			return p.src[p.i+i]
		}
		return utf8.RuneError
	}
	switch next := at(1); {
	case isAlpha(next):
		p.eat("$")
		start := p.i - 1
		name := p.ident()
		if !p.hasParam(name) {
			p.i = start
			p.fail("%s", strings.TrimPrefix(undeclared(name), "grammar: "))
		}
		p.notAName("$" + name)
		return varVal{name}
	case next == '*' && isAlpha(at(2)):
		p.eat("$*")
		name := p.ident()
		p.notAName("$*" + name)
		return varVal{"*" + name}
	case next == '<' && isAlpha(at(2)):
		p.eat("$<")
		name := p.ident()
		p.expect(">")
		return capVal{name}
	case isASCIIDigit(next):
		p.eat("$")
		return capVal{p.digits()}
	}
	return nil
}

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
