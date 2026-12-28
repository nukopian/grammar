// A query language for searching jobs, parsed two ways, with Participle and
// with grammar: the same queries, the same trees, and some broken queries.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
	"github.com/nukopian/grammar"
)

const query = `FIND jobs
WHERE (remote = true OR location = "Southampton") AND salary >= 45000
SORT BY salary DESC
LIMIT 20`

var broken = []string{
	"FIND",
	"FIND jobs WHERE salary >=",
	"FIND jobs WHERE (remote = true",
	"FIND jobs WHERE salary => 45000",
	"FIND jobs LIMIT many",
	"FIND jobs LIMIT 20 SORT BY salary",
}

// Participle first cuts the text into tokens with a lexer. Keywords come
// before identifiers, so that one can't be a field's name.
var queryLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "Keyword", Pattern: `(?i)\b(?:FIND|WHERE|AND|OR|SORT|BY|ASC|DESC|LIMIT|TRUE|FALSE)\b`},
	{Name: "Ident", Pattern: `[A-Za-z_]\w*`},
	{Name: "Number", Pattern: `\d+(?:\.\d+)?\b`},
	{Name: "String", Pattern: `"[^"]*"`},
	{Name: "Op", Pattern: `[<>!]=|[=<>]`},
	{Name: "Bracket", Pattern: `[()]`},
	{Name: "Whitespace", Pattern: `\s+`},
})

// Then its grammar is the tree's own types, each field's tag saying what it
// matches.
type pQuery struct {
	Find  string `parser:"'FIND' @Ident"`
	Where *pAny  `parser:"( 'WHERE' @@ )?"`
	Sort  *pSort `parser:"( 'SORT' 'BY' @@ )?"`
	Limit *int   `parser:"( 'LIMIT' @Number )?"`
}

type pAny struct {
	Any []*pAll `parser:"@@ ( 'OR' @@ )*"`
}

type pAll struct {
	All []*pTerm `parser:"@@ ( 'AND' @@ )*"`
}

type pTerm struct {
	Group *pAny  `parser:"  '(' @@ ')'"`
	Test  *pTest `parser:"| @@"`
}

type pTest struct {
	Field string `parser:"@Ident"`
	Op    string `parser:"@Op"`
	Value pValue `parser:"@@"`
}

type pValue struct {
	Text   *string  `parser:"  @String"`
	Number *float64 `parser:"| @Number"`
	Bool   *pBool   `parser:"| @( 'TRUE' | 'FALSE' )"`
}

type pSort struct {
	Field string `parser:"@Ident"`
	Desc  bool   `parser:"( @'DESC' | 'ASC' )?"`
}

// pBool is a literal true or false: a bool field alone says whether
// something was there.
type pBool bool

func (b *pBool) Capture(values []string) error {
	*b = pBool(strings.EqualFold(values[0], "true"))
	return nil
}

var queryParser = participle.MustBuild[pQuery](
	participle.Lexer(queryLexer),
	participle.Elide("Whitespace"),
	participle.CaseInsensitive("Keyword"),
	participle.Map(unquote, "String"),
)

// unquote takes the quotes off a string token.
func unquote(t lexer.Token) (lexer.Token, error) {
	t.Value = t.Value[1 : len(t.Value)-1]
	return t, nil
}

func withParticiple(text string) (*pQuery, error) {
	return queryParser.ParseString("", text)
}

// The same with grammar.

// grammar has no lexer: the rules say what the words are too. A rule
// allows space where its pattern has some.
var queryGrammar = grammar.MustCompile(`
grammar Query {
    rule TOP      { :i <.ws> FIND <find=name> [ WHERE <where=any> ]? [ SORT BY <sort> ]? [ LIMIT <limit=whole> ]? }
    rule any      { :i [ <any=all> ]+ % [ OR ] }
    rule all      { :i [ <all=term> ]+ % [ AND ] }
    rule term     { '(' <group=any> ')' | <test> }
    rule test     { <field=name> <op> <value> }
    token value   { :i '"' <text> '"' | <number> | <bool> }
    rule sort     { :i <field=name> [ <desc> | ASC ]? }
    token desc    { :i DESC }
    token op      { <[<>!]> '=' | <[=<>]> }
    token text    { <-["]>* }
    token number  { \d+ [ '.' \d+ ]? }
    token whole   { \d+ }
    token bool    { :i true | false }
    token name    { <!keyword> <[A..Za..z_]> \w* }
    token keyword { :i [ FIND | WHERE | AND | OR | SORT | BY | ASC | DESC | LIMIT | TRUE | FALSE ] » }
}`)

// The tree's types name the captures that fill them.
type gQuery struct {
	Find  string
	Where *gAny
	Sort  *gSort
	Limit *int
}

type gAny struct{ Any []*gAll }

type gAll struct{ All []*gTerm }

type gTerm struct {
	Group *gAny
	Test  *gTest
}

type gTest struct {
	Field, Op string
	Value     gValue
}

type gValue struct {
	Text   *string
	Number *float64
	Bool   *bool
}

type gSort struct {
	Field string
	Desc  bool
}

// DESC in the text is true in the tree.
var queryActions = grammar.Actions(map[string]func(grammar.Match) any{
	"desc": func(grammar.Match) any { return true },
})

func withGrammar(text string) (*gQuery, error) {
	m := queryGrammar.ParseNative(text, queryActions)
	if !m.Defined() {
		_, err := queryGrammar.ParseErr(text)
		return nil, err
	}
	q, err := grammar.ToNative[gQuery](m)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func main() {
	p, err := withParticiple(query)
	if err != nil {
		log.Fatal(err)
	}
	g, err := withGrammar(query)
	if err != nil {
		log.Fatal(err)
	}
	pay := g.Where.Any[0].All[1].Test // the second of the two joined by AND
	fmt.Println(pay.Field, pay.Op, *pay.Value.Number, "sorted by", g.Sort.Field, "limit", *g.Limit)
	fmt.Println("the same tree from both:", asJSON(p) == asJSON(g))

	for _, text := range broken {
		_, errP := withParticiple(text)
		_, errG := withGrammar(text)
		fmt.Printf("%s\n  Participle: %v\n  grammar:    %v\n", text, errP, errG)
	}
}

func asJSON(tree any) string {
	out, err := json.Marshal(tree)
	if err != nil {
		log.Fatal(err)
	}
	return string(out)
}
