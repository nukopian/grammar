package grammar_test

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// A grammar is made of nodes, of two dozen kinds, and the code often does one thing
// for some kinds and another for the rest. Go doesn't say when a kind is missing
// from such a switch: it gets whatever comes after. So each switch here has a row in
// leftOut with the kinds that it has no case for, and why that's right for them.
//
// When you add a kind of node, TestEveryKindIsConsidered fails for every switch. For
// each, give the kind a case, or add it to the row if the reason there is true of it
// too. A question about one kind, such as n.(*Quant), isn't a switch, and has no row.

// gone are the kinds that aren't in a rule once it's been added to a grammar:
// newRule takes out the parameters, and puts a variant's own text in place of <sym>.
var gone = []string{"paramsOf", "symText"}

// leftOut has a row for each switch on the kind of a node: the function it's in, with a
// number if it's not the first there, the kinds that it has no case for, and why. One
// with a case for every kind, as describe has, needs no row.
var leftOut = []struct{ place, kinds, why string }{
	{"Grammar.hasWays", "Quant alt anchor backref class code commit conj first goal group lit look mode myVar named patterns seq textOf",
		"it looks in every node there, so only what has more ways of its own, and what's in another rule, needs a case"},
	{"Grammar.lastAtom", "alt anchor backref code conj first look myVar patterns textOf words",
		"what comes last in them isn't one atom, or none is known, so a lookbehind tries every place"},
	{"Grammar.lastAtom 2", "Quant alt backref call class commit conj first goal group lit mode named patterns re seq textOf words",
		"they can match text, so the last of them is where the text ends"},
	{"Grammar.width", "backref re textOf",
		"there's no telling how long their text is"},
	{"Named", "Quant alt anchor backref class code commit conj first goal lit look mode myVar named patterns re seq textOf words",
		"they have no name of their own to change, so they're put in a capture"},
	{"Quant.atomItem", "Quant alt anchor backref call code commit conj first goal group look mode myVar named patterns re seq textOf words",
		"what each matches isn't always one width of text, known without matching it"},
	{"Quant.take", "Quant alt anchor backref call code commit conj first goal group look mode myVar named patterns re seq textOf words",
		"they're matched as any node is, by firstAt"},
	{"adverbAtEnd", "Quant anchor backref call class code commit goal group lit look myVar named patterns re seq textOf words",
		"what's in them is in brackets when it's written, or is a leaf, so an adverb in it ends there"},
	{"anchorFinder.anchored", "backref class code lit look myVar re textOf words",
		"none of them makes a match start where ^ holds, or it isn't known to, so a search tries every place"},
	{"asRegex", "Quant alt anchor backref call class code commit conj first goal group look myVar named patterns textOf words",
		"they aren't a regex or plain text, so the whole can't be one regex"},
	{"atom", "Quant alt backref call code commit conj first goal group look mode myVar named patterns re seq textOf words",
		"they aren't matched by atomAt"},
	{"atomAt", "Quant alt anchor backref call code commit conj first goal group look mode myVar named patterns re seq textOf words",
		"atom says no for all but an anchor, which is what's left"},
	{"canBeEmpty", "class textOf words",
		"a class always matches text; a list hardly ever matches none, and a variable could be empty, but they're taken not to, as the comment there says"},
	{"captures", "Quant alt anchor backref class code commit conj first goal lit look mode myVar patterns re seq textOf words",
		"they make no capture of their own, and what's in them is looked at by itself"},
	{"checkValues", "Quant alt anchor backref class commit conj first goal group lit look mode named patterns re seq words",
		"they read no variable and take no argument, and what's in them is looked at by itself"},
	{"children", "anchor backref call class code lit myVar re textOf words",
		"they have no node in them: a list has words, and a call has only the name of a rule"},
	{"choiceKind", "Quant anchor backref call class code commit goal group lit look myVar named patterns re seq textOf words",
		"they aren't a choice, so they hold together more tightly than one"},
	{"ebnf.write", "anchor backref code look myVar re textOf",
		"EBNF can't say what they match, so each is a comment"},
	{"edge.end", "Quant alt anchor backref call class code commit conj first goal group lit look mode myVar named patterns seq textOf",
		"only a list and a regex are edges that read more than a character"},
	{"endsInLook", "anchor backref call class code group lit myVar patterns re textOf words",
		"none of them ends with a lookaround's own pattern and its >"},
	{"extendable", "alt anchor backref call class code commit group lit look myVar patterns re textOf words",
		"a token keeps what each of them first matched, or they match in one way"},
	{"guarded", "anchor backref call class code commit conj first goal lit look mode myVar named patterns re textOf words",
		"rebuilt puts their guarded children back; a leaf gets here only as a :my, which returns before"},
	{"hasCode", "Quant alt anchor backref call class commit conj first goal lit mode myVar named patterns re seq textOf words",
		"they start no match of their own, so what's in them is looked at"},
	{"keysRead", "Quant alt anchor class code commit conj first goal group lit look mode named patterns re seq words",
		"they read no capture by name, or it's known another way: a code assertion may read any, and anyCode finds it"},
	{"lastAtom.endsAt", "Quant alt anchor backref call code commit conj first goal group look mode myVar named patterns seq textOf words",
		"Grammar.lastAtom never gives one of them"},
	{"leafPhrases", "Quant alt anchor backref call class code commit conj first goal group look mode myVar named patterns re seq textOf",
		"it's given only a literal, a class or a word list, and a class is one character, which is no use as a phrase"},
	{"leftCalls", "alt anchor backref class code commit conj first group lit look mode myVar named patterns re textOf words",
		"they call no rule themselves, and each of their children can start where they do"},
	{"literalText", "Quant alt anchor backref call code commit conj first goal group look mode myVar named patterns re seq textOf words",
		"Raku doesn't count them as literal text"},
	{"looseIn", "Quant anchor backref class code commit conj goal group lit look myVar re seq textOf words",
		"they match in one way, or they're in brackets, which keep what they matched"},
	{"markLast", "Quant alt anchor backref call class code commit conj first goal group lit look myVar named patterns textOf",
		"a list or a regex in one of them tries all its ways as it would elsewhere, which finds the same and is slower"},
	{"matchesNoText", "Quant alt backref call class commit conj first goal group lit mode named patterns re seq textOf words",
		"they can match text"},
	{"matchesNothing", "Quant alt backref call class commit conj first goal group lit mode myVar named patterns re seq textOf words",
		"Raku lets them be repeated, but for :my, which the parser refuses before this"},
	{"nameEach", "alt anchor backref call class code conj first goal group lit look mode myVar named patterns re seq textOf words",
		"they aren't a repeat, so the name is for the whole"},
	{"namesEach", "Quant alt anchor class code commit conj first goal lit look mode myVar named re seq",
		"a name before one of them, when it's repeated, is for all of the text, as in Raku"},
	{"needFinder.need", "anchor backref code look myVar re textOf",
		"they match no text, or nothing is known of it, so a search can't ask for any"},
	{"oneWay", "Quant alt call commit conj first goal group look mode named patterns seq textOf words",
		"they may match in more ways than one. A variable can't, and being left out only makes it a little slower"},
	{"parser.quantified", "Quant alt anchor backref class code commit conj first goal lit look mode myVar named patterns re seq textOf words",
		"a name before one of them is for its text, and makes one capture"},
	{"parser.quantifier", "Quant alt anchor backref class code commit conj first goal lit look mode myVar re seq textOf words",
		"brackets round one of them change nothing when it's repeated, unless it's a choice, which p.double says"},
	{"pathCheck.collect", "Quant alt anchor backref class code commit conj first goal lit mode myVar re seq textOf words",
		"they make no capture of their own, so what's in them is looked at"},
	{"prefixer.node", "Quant anchor backref call code conj first group look myVar named patterns re textOf",
		"the second switch has those that end the run of literals at the start"},
	{"prefixer.node 2", "alt commit conj goal lit mode patterns seq words",
		"the first switch has them, but for a conjunction and a pattern list, which end the prefix"},
	{"rakuWriter.atom", "Quant alt commit conj first goal myVar named",
		"they're more than one thing when they're written, so they need brackets"},
	{"rakuWriter.count", "Quant alt anchor backref class code commit conj first goal lit look mode myVar named patterns re seq textOf words",
		"they aren't written with a name that grammar can't read in a separator, or they get brackets already"},
	{"rakuWriter.repeat", "Quant alt anchor backref class code commit conj first goal lit look mode myVar named patterns re seq textOf words",
		"they aren't written with a name in front, or the name is for all of the text already"},
	{"rakuWriter.text", "backref code myVar patterns re textOf",
		"describe writes them"},
	{"rakuWriter.text 2", "alt anchor backref call class code conj first goal group lit look mode patterns re seq textOf words",
		"each is put in brackets if it needs them, as atom decides"},
	{"rebuilt", "anchor backref call class code group lit myVar patterns re textOf words",
		"they have no children to change, but for a group, which distinct and guarded copy themselves, and a pattern list, whose patterns can't be"},
	{"scope.count", "anchor backref class code lit myVar patterns re textOf words",
		"they capture nothing, and what's in a pattern list is dropped"},
	{"solid", "Quant alt anchor backref call code commit conj first goal group look mode myVar named patterns re seq textOf words",
		"they may match no text, or nothing is known of them, so a repeat counts the empty ones"},
	{"startFinder.add", "backref textOf",
		"they could start with anything, as the comment there says"},
	{"stepLoose", "Quant anchor backref call class code commit conj goal group lit look mode myVar named patterns re seq textOf words",
		"they're matched as any node is, with what looseIn gives"},
	{"valueOf", "Quant alt anchor call class code commit conj first goal group look mode myVar named patterns re words",
		"only what says what text to pass can be given to a rule, and it panics for the rest, saying so"},
	{"valueCheck.walk", "backref class commit conj lit mode re seq words",
		"they use no value themselves, so what's in them is looked at, in order"},
	{"withLists", "Quant alt anchor backref class code commit conj first goal group lit look mode myVar named re seq textOf words",
		"it looks in every node there, so only a pattern list, and a call to a rule that has one, needs a case"},
	{"wordsBody", "alt anchor backref call class code conj first goal group lit look myVar named patterns re seq textOf",
		"what they match isn't a phrase of one list, and nothing else"},
	{"wordsIn", "alt backref class conj first goal group lit named patterns re textOf",
		"they match text of their own, or capture it, so the body isn't one list"},
}

// kindsLeftOut gives, for each switch on the kind of a node, the kinds it has no case
// for, in order.
func kindsLeftOut(pkg *types.Package, info *types.Info, files []*ast.File) map[string][]string {
	node := pkg.Scope().Lookup("Node").Type()
	var kinds []string
	for _, name := range pkg.Scope().Names() {
		t, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if ok && !types.IsInterface(t.Type()) && !slices.Contains(gone, name) &&
			types.Implements(types.NewPointer(t.Type()), node.Underlying().(*types.Interface)) {
			kinds = append(kinds, name)
		}
	}
	out := map[string][]string{}
	for _, f := range files {
		for _, fn := range f.Decls {
			name := "a var in " + f.Name.Name // one that holds a function
			switch d := fn.(type) {
			case *ast.FuncDecl:
				name = d.Name.Name
				if d.Recv != nil {
					recv, _, _ := strings.Cut(types.ExprString(d.Recv.List[0].Type), "[") // needFinder, for needFinder[S]
					name = strings.TrimPrefix(recv, "*") + "." + name
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if v, ok := s.(*ast.ValueSpec); ok {
						name = v.Names[0].Name
					}
				}
			}
			n := 0
			ast.Inspect(fn, func(x ast.Node) bool {
				s, ok := x.(*ast.TypeSwitchStmt)
				if !ok {
					return true
				}
				var asked ast.Expr
				ast.Inspect(s.Assign, func(x ast.Node) bool {
					if a, ok := x.(*ast.TypeAssertExpr); ok && a.Type == nil {
						asked = a.X
					}
					return true
				})
				left := slices.Clone(kinds)
				for _, c := range s.Body.List {
					for _, t := range c.(*ast.CaseClause).List {
						has := strings.TrimPrefix(types.ExprString(t), "*")
						left = slices.DeleteFunc(left, func(k string) bool { return k == has })
					}
				}
				// It's asked of a Node, or of what was one, as in any(n).
				if len(left) == len(kinds) && !types.Identical(info.Types[asked].Type, node) {
					return true
				}
				place := name
				if n++; n > 1 {
					place = fmt.Sprint(name, " ", n)
				}
				out[place] = left
				return true
			})
		}
	}
	return out
}

// checkKinds says how the switches there are differ from the rows.
func checkKinds(asks map[string][]string) []string {
	var wrong []string
	rows := map[string]bool{}
	for _, row := range leftOut {
		rows[row.place] = true
		left, ok := asks[row.place]
		if !ok {
			wrong = append(wrong, fmt.Sprintf("%s no longer asks what kind a node is: take its row out", row.place))
			continue
		}
		listed := strings.Fields(row.kinds)
		for _, k := range left {
			if !slices.Contains(listed, k) {
				wrong = append(wrong, fmt.Sprintf("%s has no case for %s: give it one, or add it to the row, if this is true of it: %s", row.place, k, row.why))
			}
		}
		for _, k := range listed {
			if !slices.Contains(left, k) {
				wrong = append(wrong, fmt.Sprintf("%s has a case for %s, or there's no such kind: take it out of the row", row.place, k))
			}
		}
		if row.why == "" {
			wrong = append(wrong, row.place+" doesn't say why")
		}
	}
	for _, place := range slices.Sorted(maps.Keys(asks)) {
		if !rows[place] && len(asks[place]) > 0 {
			wrong = append(wrong, fmt.Sprintf("%s asks what kind a node is, and has no row: it has no case for %s", place, strings.Join(asks[place], " ")))
		}
	}
	return wrong
}

// TestEveryKindIsConsidered: each switch on the kind of a node has a case for it, or a
// row that says why it needs none.
func TestEveryKindIsConsidered(t *testing.T) {
	src := readSource(t, nil)
	for _, wrong := range checkKinds(src.asks) {
		t.Error(wrong)
	}
	if len(src.asks) < 40 {
		t.Errorf("only %d switches were found", len(src.asks))
	}

	// A new kind, a new switch and a case taken out are each noticed.
	call, err := os.ReadFile("call.go")
	if err != nil {
		t.Fatal(err)
	}
	for what, c := range map[string]struct {
		code string
		want int
	}{
		"a new kind":         {"type planted struct{ anchor }", len(src.asks)},
		"a new switch":       {"func planted(n Node) bool { switch n.(type) { case lit: return true }; return false }", 1},
		"a switch in a var":  {"var planted = func(n Node) bool { switch n.(type) { case lit: return true }; return false }", 1},
		"a switch on an any": {"func planted(n Node) bool { switch any(n).(type) { case lit: return true }; return false }", 1},
	} {
		now := readSource(t, map[string]string{"call.go": string(call) + "\n" + c.code + "\n"})
		if got := len(checkKinds(now.asks)); got != c.want {
			t.Errorf("%s is noticed in %d places, not %d", what, got, c.want)
		}
	}
	quant, err := os.ReadFile("quant.go")
	if err != nil {
		t.Fatal(err)
	}
	fewer := strings.Replace(string(quant), "\tcase *call, patterns:\n\t\te.ratchet", "\tcase *call:\n\t\te.ratchet", 1)
	if got := len(checkKinds(readSource(t, map[string]string{"quant.go": fewer}).asks)); got != 1 {
		t.Errorf("a case taken out is noticed in %d places, not 1", got)
	}
}
