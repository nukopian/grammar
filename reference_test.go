package grammar

import (
	"testing"

	"github.com/nukopian/grammar/internal/docref"
)

// referenceGroups are the example files, in the order and under the
// headings they appear under in docs/EXAMPLES.md.
var referenceGroups = []docref.Group{
	{File: "example_test.go", Title: "A worked example"},
	{File: "example_grammar_test.go", Title: "Writing grammars"},
	{File: "example_parse_test.go", Title: "Parsing and matches"},
	{File: "example_node_test.go", Title: "Building rules in Go"},
	{File: "example_words_test.go", Title: "Word lists"},
}

// Every exported function and method has an example.
func TestEveryFeatureHasExample(t *testing.T) { docref.CheckExamples(t, referenceGroups) }

// docs/EXAMPLES.md is what the examples generate. To update it:
//
//	go test -run TestReference -update
func TestReference(t *testing.T) { docref.CheckDoc(t, "docs/EXAMPLES.md", referenceGroups) }

// howtoRecipeFiles hold the recipes in docs/HOWTO.md: example_howto_test.go
// most of them, and a file of its own for each recipe shown whole.
var howtoRecipeFiles = []string{"example_howto_test.go", "example_actions_test.go"}

// docs/HOWTO.md shows each recipe in howtoRecipeFiles as it's
// written, with what it prints. To update the guide after changing one:
//
//	go test -run TestHowtoRecipes -update
func TestHowtoRecipes(t *testing.T) {
	docref.CheckRecipes(t, "docs/HOWTO.md", howtoRecipeFiles...)
}

// Every exported function and method is called in a recipe, but those
// not yet: each recipe that calls one takes it off this list, which only
// shrinks (roadmap 2026-0033 to 2026-0036).
func TestEveryNameInARecipe(t *testing.T) {
	docref.CheckCalled(t, recipesNotYet, howtoRecipeFiles...)
}

var recipesNotYet = []string{
	"After", "Alias", "AliasOnly", "Alt", "Assert", "AssertNot", "Backref",
	"Before", "Call", "Capture", "Class", "Compile", "Conj",
	"DepthLimitError_Error", "ExactAcronyms", "First", "Goal",
	"Grammar_Check", "Grammar_CheckPath", "Grammar_Does", "Grammar_Extend",
	"Grammar_FindAllErr", "Grammar_FindErr", "Grammar_IsRole",
	"Grammar_ParseErr", "Grammar_Proto", "Grammar_Regex", "Grammar_Split",
	"Grammar_SubparseErr", "Grammar_Token", "IgnoreCase", "JoinedSpacing",
	"Lit", "LooseSpacing", "MapOnly", "Named", "New", "NewPatternList",
	"NewRole", "NotAfter", "NotBefore", "Opt", "Outermost", "Overlap",
	"ParseError_Error", "PatternList_Name", "Plurals", "Plus", "Pos",
	"Quant_Frugal", "Quant_Sep", "Quant_SepTrailing", "Ratchet", "Re",
	"Repeat", "Rule", "Seq", "Silent", "Star", "StepLimitError_Error", "Sym",
	"Trace", "WholeWords", "WordList_AddRule", "WordList_AddRules",
	"WordList_Ambiguous", "WordList_Canonical", "WordList_Canonicals",
	"WordList_Len", "WordList_Name", "WordList_Phrases", "WordLists", "Words",
}
