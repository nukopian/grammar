package main

import "github.com/nukopian/grammar"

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
