package grammar

import (
	"testing"

	"github.com/nukopian/grammar/internal/docref"
)

// howtoRecipeFiles hold the recipes in docs/HOWTO.md: example_howto_test.go
// most of them, and a file of its own for each recipe shown whole.
var howtoRecipeFiles = []string{"example_howto_test.go", "example_actions_test.go", "example_tonative_test.go"}

// docs/HOWTO.md shows each recipe in howtoRecipeFiles as it's
// written, with what it prints. To update the guide after changing one:
//
//	go test -run TestHowtoRecipes -update
func TestHowtoRecipes(t *testing.T) {
	docref.CheckRecipes(t, "docs/HOWTO.md", howtoRecipeFiles...)
}

// Each example's whole program, as the guide and the reference show it,
// builds: its imports and the declarations it needs are all there.
func TestRecipePrograms(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program for every recipe")
	}
	docref.CheckPrograms(t, append([]string{referenceExampleFile}, howtoRecipeFiles...)...)
}

// referenceExampleFile holds the examples in docs/REFERENCE.md.
const referenceExampleFile = "example_reference_test.go"

// docs/REFERENCE.md shows each example in referenceExampleFile as it's
// written, with what it prints. To update it after changing one:
//
//	go test -run TestReferenceExamples -update
func TestReferenceExamples(t *testing.T) {
	docref.CheckRecipes(t, "docs/REFERENCE.md", referenceExampleFile)
}

// Every exported function and method is called in a recipe, but those
// not yet: each recipe that calls one takes it off this list, which only
// shrinks (roadmap 2026-0033 to 2026-0036).
func TestEveryNameInARecipe(t *testing.T) {
	docref.CheckCalled(t, recipesNotYet, howtoRecipeFiles...)
}

var recipesNotYet = []string{} // every name is called in a recipe: keep it so
