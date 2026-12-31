package grammar

import "github.com/nukopian/scalar"

// NativeGrammar is a grammar whose own calls give native matches: its Parse,
// Find and the rest give what ParseNative, FindNative and the rest do, a Match.
// Native makes one from a grammar, once, where it's declared.
//
// Everything else is the ordinary grammar's, which it holds: Name, CheckPath,
// EBNF and the diagrams, and the calls that say which match they give, such as
// ParseScalar. Other grammars can extend it, given to Compile. The ones that
// build a grammar, such as Token and Extend, give an ordinary one, so Native
// comes last.
type NativeGrammar struct{ *Grammar }

// Native gives g as a grammar whose Parse, Find and the rest give native matches:
//
//	var Hours = grammar.MustCompile(src).Native()
//
//	m := Hours.Parse(text) // a Match, as Hours.ParseNative(text) gives
//
// It's the same grammar, with the same rules, and not a copy, so g is as it
// was, and gives scalar data still.
func (g *Grammar) Native() *NativeGrammar { return &NativeGrammar{g} }

// ParseScalar is Parse, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) ParseScalar(text string, opts ...Option) *scalar.SV {
	return g.Parse(text, opts...)
}

// SubparseScalar is Subparse, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) SubparseScalar(text string, opts ...Option) *scalar.SV {
	return g.Subparse(text, opts...)
}

// FindScalar is Find, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) FindScalar(text string, opts ...Option) *scalar.SV {
	return g.Find(text, opts...)
}

// FindAllScalar is FindAll, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) FindAllScalar(text string, opts ...Option) *scalar.AV {
	return g.FindAll(text, opts...)
}

// ParseErrScalar is ParseErr, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) ParseErrScalar(text string, opts ...Option) (*scalar.SV, error) {
	return g.ParseErr(text, opts...)
}

// SubparseErrScalar is SubparseErr, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) SubparseErrScalar(text string, opts ...Option) (*scalar.SV, error) {
	return g.SubparseErr(text, opts...)
}

// FindErrScalar is FindErr, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) FindErrScalar(text string, opts ...Option) (*scalar.SV, error) {
	return g.FindErr(text, opts...)
}

// FindAllErrScalar is FindAllErr, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) FindAllErrScalar(text string, opts ...Option) (*scalar.AV, error) {
	return g.FindAllErr(text, opts...)
}

// SplitScalar is Split, for a call that says which match it gives. A grammar
// that's been declared native has it too.
func (g *Grammar) SplitScalar(text string, opts ...Option) *scalar.AV {
	return g.Split(text, opts...)
}

// Parse is ParseNative: a Grammar's Parse, giving a Match.
func (g *NativeGrammar) Parse(text string, opts ...Option) Match {
	return g.ParseNative(text, opts...)
}

// Subparse is SubparseNative: a Grammar's Subparse, giving a Match.
func (g *NativeGrammar) Subparse(text string, opts ...Option) Match {
	return g.SubparseNative(text, opts...)
}

// Find is FindNative: a Grammar's Find, giving a Match.
func (g *NativeGrammar) Find(text string, opts ...Option) Match {
	return g.FindNative(text, opts...)
}

// FindAll is FindAllNative: a Grammar's FindAll, giving each match as a Match.
func (g *NativeGrammar) FindAll(text string, opts ...Option) []Match {
	return g.FindAllNative(text, opts...)
}

// ParseErr is ParseErrNative: a Grammar's ParseErr, giving a Match.
func (g *NativeGrammar) ParseErr(text string, opts ...Option) (Match, error) {
	return g.ParseErrNative(text, opts...)
}

// SubparseErr is SubparseErrNative: a Grammar's SubparseErr, giving a Match.
func (g *NativeGrammar) SubparseErr(text string, opts ...Option) (Match, error) {
	return g.SubparseErrNative(text, opts...)
}

// FindErr is FindErrNative: a Grammar's FindErr, giving a Match.
func (g *NativeGrammar) FindErr(text string, opts ...Option) (Match, error) {
	return g.FindErrNative(text, opts...)
}

// FindAllErr is FindAllErrNative: a Grammar's FindAllErr, giving each match as a Match.
func (g *NativeGrammar) FindAllErr(text string, opts ...Option) ([]Match, error) {
	return g.FindAllErrNative(text, opts...)
}

// Split is SplitNative: a Grammar's Split, giving the pieces as strings.
func (g *NativeGrammar) Split(text string, opts ...Option) []string {
	return g.SplitNative(text, opts...)
}
