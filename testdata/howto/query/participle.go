package main

import (
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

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

var queryParser = buildParser(queryLexer)

func buildParser(lex lexer.Definition) *participle.Parser[pQuery] {
	return participle.MustBuild[pQuery](
		participle.Lexer(lex),
		participle.Elide("Whitespace"),
		participle.CaseInsensitive("Keyword"),
		participle.Map(func(t lexer.Token) (lexer.Token, error) {
			t.Value = t.Value[1 : len(t.Value)-1]
			return t, nil
		}, "String"),
	)
}

func withParticiple(text string) (*pQuery, error) {
	return queryParser.ParseString("", text)
}
