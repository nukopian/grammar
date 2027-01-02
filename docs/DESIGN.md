# Design

What grammar's parts are, what depends on what, and what's been decided. It's
for anyone about to change grammar, or curious about how it's put together. To
use it, start with the [how-to guide](HOWTO.md); for how the matcher works from
the inside, see [Changing the matcher](MAINTAINING.md#changing-the-matcher).

This page says only what something keeps true:

- **A fact is written from the code.** The diagrams and the tables below aren't
  drawn by hand, and `TestDesign` fails when the code no longer gives them.
- **A rule is held by a test,** which fails when the code breaks it. Where the
  code doesn't keep to one yet, the page says how far off it is, and that can only
  get better.
- **A decision says when it was made, and why.** A test can hold the code to
  one, but can't show that it was the right one. That's for us to argue, and
  changing our minds means changing this page.

What isn't settled isn't here. If you want to know something that's missing,
it may not have been decided.

## The parts

Every source file belongs to one part. What belongs in a part is a decision,
and new code goes where it fits or changes the table.

| Part | What belongs in it | Files |
|---|---|---|
| **Syntax** | Reading a grammar written in Raku's syntax, and making its nodes. | `syntax.go`, `readvars.go`, `uniprops.go` |
| **Grammar** | A grammar and its rules, the calls that parse and search with one, and the errors they give. | `grammar.go`, `options.go`, `calls.go`, `errors.go` |
| **Matcher** | The nodes, how each one matches, how its text is quoted, and what a match in progress knows. | `node.go`, `quant.go`, `call.go`, `re.go`, `params.go`, `vars.go`, `assert.go`, `chars.go`, `nfc.go`, `lines.go`, `quote.go` |
| **Lists** | Words and patterns that come from data. | `words.go`, `patterns.go` |
| **Planning** | What's worked out from a grammar to save a match from trying things, and the search that puts it to use: which texts and places can't hold a match, the order to try an alternation's branches in, and where a lookbehind could start. | `scan.go`, `starts.go`, `needs.go`, `phrases.go`, `prefix.go`, `lookbehind.go` |
| **Results** | Turning a match into scalar data, with its actions, reading one, and making Go values from it. | `build.go`, `match.go`, `caps.go`, `values.go`, `into.go`, `checkpath.go` |
| **EBNF** | A grammar to EBNF, and back, and drawn as diagrams. | `ebnf.go`, `raku.go`, `diagram.go`, `fromebnf.go` |
| **Trace** | Showing a parse as it goes. | `trace.go` |

## What depends on what

An arrow goes from a part to one it uses: its code names something that the
other declares. An arrow at both ends is two parts that use each other.

<!-- design:parts -->
```mermaid
flowchart TD
  p0["Syntax"]
  p1["Grammar"]
  p2["Matcher"]
  p3["Lists"]
  p4["Planning"]
  p5["Results"]
  p6["EBNF"]
  p7["Trace"]
  p0 --> p1
  p0 --> p2
  p0 --> p3
  p0 --> p7
  p1 <--> p2
  p1 <--> p3
  p1 <--> p4
  p1 <--> p5
  p1 <--> p7
  p2 <--> p3
  p2 <--> p5
  p2 <--> p7
  p4 --> p2
  p4 --> p3
  p4 --> p7
  p5 --> p3
  p6 --> p0
  p6 --> p1
  p6 --> p2
  p6 --> p3
  p6 --> p5
  p6 --> p7
```
<!-- /design:parts -->

The same, file by file:

<!-- design:files -->
| File | Uses |
|---|---|
| `assert.go` | `build.go`, `grammar.go`, `match.go`, `node.go`, `params.go`, `vars.go` |
| `build.go` | `grammar.go`, `match.go`, `node.go`, `words.go` |
| `call.go` | `grammar.go`, `node.go`, `params.go`, `trace.go`, `vars.go`, `words.go` |
| `calls.go` | `build.go`, `call.go`, `errors.go`, `grammar.go`, `lookbehind.go`, `match.go`, `nfc.go`, `node.go`, `options.go`, `prefix.go`, `scan.go`, `trace.go`, `words.go` |
| `caps.go` | `build.go` |
| `chars.go` | nothing |
| `checkpath.go` | `build.go`, `call.go`, `grammar.go`, `node.go`, `options.go`, `patterns.go` |
| `diagram.go` | `ebnf.go`, `grammar.go`, `quote.go` |
| `ebnf.go` | `call.go`, `grammar.go`, `node.go`, `patterns.go`, `quant.go`, `quote.go`, `raku.go`, `readvars.go`, `trace.go`, `words.go` |
| `errors.go` | `lines.go` |
| `fromebnf.go` | `build.go`, `calls.go`, `ebnf.go`, `grammar.go`, `lines.go`, `nfc.go`, `quote.go`, `readvars.go`, `syntax.go` |
| `grammar.go` | `assert.go`, `build.go`, `call.go`, `nfc.go`, `node.go`, `params.go`, `patterns.go`, `quant.go`, `re.go`, `vars.go`, `words.go` |
| `into.go` | `build.go`, `grammar.go`, `match.go`, `node.go`, `values.go`, `words.go` |
| `lines.go` | nothing |
| `lookbehind.go` | `assert.go`, `call.go`, `chars.go`, `grammar.go`, `node.go`, `patterns.go`, `quant.go`, `re.go`, `starts.go`, `vars.go`, `words.go` |
| `match.go` | `build.go`, `caps.go`, `grammar.go`, `node.go`, `words.go` |
| `needs.go` | `call.go`, `chars.go`, `grammar.go`, `node.go`, `patterns.go`, `quant.go`, `starts.go`, `words.go` |
| `nfc.go` | nothing |
| `node.go` | `assert.go`, `build.go`, `call.go`, `chars.go`, `errors.go`, `grammar.go`, `lines.go`, `match.go`, `nfc.go`, `params.go`, `patterns.go`, `quant.go`, `quote.go`, `re.go`, `trace.go`, `vars.go`, `words.go` |
| `options.go` | `build.go`, `grammar.go`, `node.go`, `params.go`, `vars.go` |
| `params.go` | `assert.go`, `call.go`, `grammar.go`, `nfc.go`, `node.go`, `patterns.go`, `quant.go`, `quote.go`, `trace.go`, `vars.go` |
| `patterns.go` | `grammar.go`, `node.go` |
| `phrases.go` | `grammar.go`, `needs.go`, `node.go`, `words.go` |
| `prefix.go` | `assert.go`, `call.go`, `chars.go`, `grammar.go`, `lookbehind.go`, `node.go`, `params.go`, `quant.go`, `re.go`, `starts.go`, `trace.go`, `vars.go`, `words.go` |
| `quant.go` | `assert.go`, `call.go`, `grammar.go`, `node.go`, `params.go`, `patterns.go`, `vars.go` |
| `quote.go` | nothing |
| `raku.go` | `assert.go`, `call.go`, `node.go`, `params.go`, `patterns.go`, `quant.go`, `quote.go`, `re.go`, `syntax.go`, `vars.go`, `words.go` |
| `re.go` | `nfc.go`, `node.go` |
| `readvars.go` | `nfc.go`, `node.go`, `params.go`, `syntax.go`, `vars.go` |
| `scan.go` | `call.go`, `chars.go`, `grammar.go`, `needs.go`, `nfc.go`, `phrases.go`, `starts.go` |
| `starts.go` | `assert.go`, `call.go`, `chars.go`, `grammar.go`, `node.go`, `patterns.go`, `quant.go`, `re.go`, `vars.go`, `words.go` |
| `syntax.go` | `assert.go`, `call.go`, `grammar.go`, `lines.go`, `nfc.go`, `node.go`, `params.go`, `patterns.go`, `quant.go`, `quote.go`, `readvars.go`, `trace.go`, `uniprops.go`, `words.go` |
| `trace.go` | `call.go`, `grammar.go`, `node.go`, `quote.go` |
| `uniprops.go` | nothing |
| `values.go` | `build.go` |
| `vars.go` | `errors.go`, `grammar.go`, `node.go`, `params.go`, `quant.go` |
| `words.go` | `assert.go`, `call.go`, `grammar.go`, `nfc.go`, `node.go`, `quant.go`, `vars.go` |
<!-- /design:files -->

Go lets the files of one package use each other freely, so nothing but this
page says whether they should.

## How a parse goes

This program parses a rate of pay:

<!-- design:program -->
```go
// The parse that docs/DESIGN.md draws: a rate of pay, with an action that
// takes the pound sign off each amount, and one that puts the two together.
package main

import (
	"fmt"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

var pay = grammar.MustCompile(`
grammar Pay {
    token TOP    { <amount> '-' <amount> }
    token amount { '£' \d+ }
}`)

var actions = map[string]func(*scalar.SV) any{
	"amount": func(m *scalar.SV) any { return m.At("~").String()[len("£"):] },
	"TOP": func(m *scalar.SV) any {
		return m.At("amount.0.made").String() + " to " + m.At("amount.1.made").String()
	},
}

func main() {
	m := pay.Parse("£30-£40", grammar.Actions(actions))
	fmt.Println(m.At("made"))
}
```

It prints `30 to 40`.
<!-- /design:program -->

Here's what grammar does for its one call to `Parse`. It isn't a sketch: the
test runs this program with a copy of grammar whose functions say when they
start, and draws what they said. Read it from the top. Each arrow is one
function calling another, and its column is the part of grammar the function
is in. An arrow back to its own column is a part calling itself, and a rule's
name after a step is the rule the step is for.

<!-- design:parse -->
```mermaid
sequenceDiagram
  participant you as Your program
  participant p1 as Grammar
  participant p2 as Matcher
  participant p5 as Results
  you->>p1: Grammar.Parse
  p1->>p1: Grammar.prepare
  p1->>p2: nfc
  p1->>p1: Grammar.newState
  p1->>p1: Grammar.runState
  p1->>p2: call.match TOP
  p2->>p2: call.match amount
  p2->>p2: call.captured amount
  p2->>p2: call.match amount
  p2->>p2: call.captured amount
  p2->>p2: call.captured TOP
  p1->>p5: state.result
  p5->>p5: builder.build
  p5->>p5: actions.call amount
  p5->>p5: actions.call amount
  p5->>p5: actions.call TOP
  p1->>p1: Grammar.done
```
<!-- /design:parse -->

Look for where the actions are: after all the matching, once the whole text has
matched. A grammar with a code assertion is the exception, as an assertion that
reads a match has its actions run first. That's one of the
[differences from Raku](REFERENCE.md#differences-from-raku), which says when it
matters.

Between a call to a rule and the calls inside it, the nodes of the rule's body
do the work: a literal, a sequence, a repeat. They aren't drawn, to keep the
picture small. [Changing the matcher](MAINTAINING.md#changing-the-matcher) has how
they fit together.

The steps drawn, and the ones that the other calls take:

<!-- design:steps -->
| Step | In | What the code says of it |
|---|---|---|
| `Grammar.Parse` | `calls.go` | matches the whole of text, as Raku's .parse does, and returns the match, or undef if text doesn't match |
| `Grammar.ParseNative` | `calls.go` | is Parse, giving a Match |
| `Grammar.Find` | `calls.go` | returns the first match anywhere in text, or undef |
| `Grammar.FindNative` | `calls.go` | is Find, giving a Match, as ParseNative does |
| `Grammar.ParseErr` | `calls.go` | is Parse, but when the text doesn't match it also returns a \*ParseError, saying where the parse got furthest and what it expected there |
| `Grammar.prepare` | `options.go` | applies opts, and panics if Check finds a problem, as a bad regex panics in scalar |
| `nfc` | `nfc.go` | returns s in NFC, and s itself if it's valid UTF-8 in NFC already, which it checks without copying |
| `Grammar.read` | `scan.go` | returns text in NFC, as runes, for a search for rule, or false if it can't hold a match, by the rule's needs |
| `Grammar.newState` | `calls.go` | starts a match over in, with the limits given, or those in force now for one that isn't |
| `Grammar.scanner` | `scan.go` | starts a scan of in for a match of rule |
| `Grammar.runState` | `calls.go` | matches the rule asked for at one place in the text, and gives its match, or nil if it doesn't match there |
| `call.match` | `call.go` | finds the rule that n names, and matches it |
| `call.captured` | `call.go` | is c with the match of r added, as the call captures it |
| `state.result` | `build.go` | is m as scalar data, or undef if there's no match |
| `builder.build` | `build.go` | is m as scalar data, and the matches in it |
| `actions.call` | `build.go` | calls rule's action with m, and reports whether it has one |
| `state.native` | `build.go` | is m as a Match, once its actions have run |
| `builder.runActions` | `build.go` | runs the actions for m and the matches in it, innermost first, and keeps what they make on the matches |
| `newParseError` | `errors.go` | says where a parse got furthest, and what it expected there |
| `Grammar.done` | `calls.go` | is finished with st, a state from newState, and keeps it for the grammar's next search |
<!-- /design:steps -->

The other ways in share most of the steps, and differ at the ends. These were
watched in the same way, with the same grammar:

<!-- design:ways -->
| Call | Its steps, in the order each first runs |
|---|---|
| `Parse` | `Grammar.prepare`, `nfc`, `Grammar.newState`, `Grammar.runState`, `call.match`, `call.captured`, `state.result`, `builder.build`, `Grammar.done` |
| `ParseNative`, with a native action | `Grammar.prepare`, `nfc`, `Grammar.newState`, `Grammar.runState`, `call.match`, `call.captured`, `state.native`, `builder.runActions`, `Grammar.done` |
| `Find` | `Grammar.prepare`, `Grammar.read`, `nfc`, `Grammar.newState`, `Grammar.scanner`, `Grammar.runState`, `call.match`, `call.captured`, `state.result`, `builder.build`, `Grammar.done` |
| `FindNative`, with a native action | `Grammar.prepare`, `Grammar.read`, `nfc`, `Grammar.newState`, `Grammar.scanner`, `Grammar.runState`, `call.match`, `call.captured`, `state.native`, `builder.runActions`, `Grammar.done` |
| `Find`, in a text that can't hold a match | `Grammar.prepare`, `Grammar.read` |
| `ParseErr` | `Grammar.prepare`, `nfc`, `Grammar.newState`, `Grammar.runState`, `call.match`, `call.captured`, `state.result`, `builder.build`, `Grammar.done` |
| `ParseErr`, when the text doesn't match | `Grammar.prepare`, `nfc`, `Grammar.newState`, `Grammar.runState`, `call.match`, `call.captured`, `Grammar.done`, `newParseError` |
<!-- /design:ways -->

## The main concepts

Each box is a Go type, and each arrow is in the code. A solid arrow is a field,
with its name: what it's from holds what it's to, or a function that's given
it. A dotted one is either "is a", for a type that's one kind of another, or the
name of a function that's given the first and gives back the second.

<!-- design:concepts -->
```mermaid
flowchart TD
  c0["grammar"]
  c1["rule"]
  c2["node"]
  c3["call to a rule"]
  c4["word list"]
  c5["pattern list"]
  c6["code assertion"]
  c7["capture"]
  c8["match"]
  c9["actions"]
  c10["native match"]
  c11["scalar data"]
  c12["native grammar"]
  c0 -->|"parents, mro"| c0
  c0 -->|"rules"| c1
  c1 -->|"body"| c2
  c1 -->|"words"| c4
  c1 -->|"variants, again"| c1
  c3 -.->|"is a"| c2
  c5 -->|"nodes"| c2
  c6 -->|"native, withNative"| c10
  c6 -->|"fn, with"| c11
  c6 -.->|"is a"| c2
  c7 -->|"next"| c7
  c7 -->|"m"| c8
  c8 -->|"words"| c4
  c8 -->|"caps"| c7
  c9 -->|"natives"| c10
  c9 -->|"funcs"| c11
  c10 -->|"m"| c8
  c12 -->|"Grammar"| c0
  c4 -.->|"Words"| c2
  c3 -.->|"state.ruleOf"| c1
  c1 -.->|"call.captured"| c7
  c8 -.->|"state.native"| c10
  c8 -.->|"state.result"| c11
```
<!-- /design:concepts -->

<!-- design:types -->
| Concept | Type | In | What the code says of it |
|---|---|---|---|
| grammar | `Grammar` | `grammar.go` | is a set of named rules, and the grammars it extends, if any |
| rule | `rule` | `grammar.go` | is a node with a name, and how it's to be matched |
| node | `Node` | `node.go` | is one piece of a grammar |
| call to a rule | `call` | `call.go` | is a node that matches another rule, by its name |
| word list | `WordList` | `words.go` | is a list of words and phrases, each with a canonical value |
| pattern list | `PatternList` | `patterns.go` | is a list of patterns, each a regex in Raku syntax, for \<@name> to match, as Raku's \<@array> does |
| code assertion | `code` | `assert.go` | is a node that asks a Go function whether the match can go on |
| capture | `capList` | `node.go` | is the captures made so far in one scope, newest first |
| match | `mnode` | `node.go` | is a finished match of a rule or a capture group |
| actions | `actions` | `build.go` | are a set of action functions, keyed by rule name (from a map) or by method name (from a value's methods), looked up once |
| native match | `Match` | `match.go` | is a match as plain Go values, as ParseNative and the other calls ending in Native give it, and as a native action is given it (see Actions) |
| scalar data | `scalar.SV` | [scalar](https://github.com/nukopian/scalar) | another module's, so its own documentation has it |
| native grammar | `NativeGrammar` | `calls.go` | is a grammar whose own calls give native matches |
<!-- /design:types -->

## The rules

### The tangle only gets smaller

The files of a group here each depend on all the others in it, directly or through
another, so none can be moved without the rest:

<!-- design:tangled -->
14 of the 37 files: `assert.go`, `build.go`, `call.go`, `caps.go`, `grammar.go`, `match.go`, `node.go`, `params.go`, `patterns.go`, `quant.go`, `re.go`, `trace.go`, `vars.go`, `words.go`.

2 of the 37 files: `readvars.go`, `syntax.go`.

There are 77 links within them, where a link is one file using what another declares.
<!-- /design:tangled -->

The number of links may only fall, and `TestDesignRules` holds it. The
list of files isn't a rule: splitting one makes it longer and nothing worse, while
a new link between two that are there already leaves it as it was, and is one more
thing to know before changing either. Some of it is as it should be: a rule calls a
node, and a node calls a rule. The rule doesn't say that the tangle should go, only
that it doesn't grow.

### Nothing that matches needs Raku's syntax

The Syntax part reads a grammar's source and makes its nodes. Once they're made,
there's nothing more to read, so the code of the parts that match a text, search
one or give the result names nothing in it. (A character class does keep a
function that the Syntax part made for it, and calls it.) Only EBNF uses it, as
`FromEBNF` reads the EBNF it's given with a grammar of its own, which is written in
that syntax. `TestDesignRules` fails if any other part does.

### Nothing that matches needs what makes it quick

The Planning part works out, from a grammar, what saves a match from trying things,
and it has to know every kind of node to do so. The code that matches names nothing
in it, so that either can be read, or changed, without the other. Only the calls
that parse and search use it: they pass over what it rules out, and hand the matcher
a `helper`, which it asks about an alternation or a lookbehind. Each answer is kept
until a grammar changes, and is a type of the matcher's own, which it reads as it goes:
asking again at each place in a text was tried, and was slower. Matching does need one of the answers, the order
of a `|`'s branches, which is Raku's and decides which one matches; the rest only save
time. `TestDesignRules` fails if any other part uses this one.

### Every kind of node is considered everywhere

A grammar is made of nodes, of two dozen kinds, and some of the code does one thing
for some kinds and another for the rest, such as what works out the characters a
match can start with. Go doesn't say when a kind is missing there. So
`TestEveryKindIsConsidered` fails for a switch on the kind of a node that leaves
one out, unless a row in `kinds_test.go` names the kind and says why that's right.
Adding a kind means looking at each of them.

### A speed switch is one that a test turns off

A speed-up mustn't change a result. Most are behind a switch, which a test turns
off to compare the results with it and without. `TestDesignRules` fails for a
switch that no test sets, or that has no comment to say what it does. These are
all of them:

<!-- design:switches -->
| Switch | In | What it does |
|---|---|---|
| `namedReads` | `assert.go` | has an assertion that names the captures it reads build only those |
| `trackLate` | `calls.go` | has ParseErr and SubparseErr match without tracking failures first, as most texts match and tracking makes a parse take half as long again |
| `skipNeeds` | `needs.go` | has a search reject a text without a character that every match needs |
| `fastPaths` | `node.go` | has the matcher skip machinery that can't change the result |
| `prefixTables` | `node.go` | has an alternation keep the order it works out for some text, to use again, as a table of an automaton's states |
| `boundLookbehind` | `node.go` | has a lookbehind try only the places its pattern could start |
| `skipPhrases` | `phrases.go` | has a search reject a text without any phrase of a word list that every match needs |
| `phraseTables` | `phrases.go` | has a text checked for all of a search's phrases at once, by a phraseTable |
| `countEmpties` | `quant.go` | has a limited repeat count its empty items rather than try each |
| `skipStarts` | `starts.go` | has a search pass over places where no match can start |
<!-- /design:switches -->

A few speed-ups have no switch, and are compared in another way, as
`TestStartsTableChangesNothing` does. What each gained is in
[How the matcher is fast](MAINTAINING.md#how-the-matcher-is-fast).

## Decisions

### Raku decides how a pattern matches, unless it's wrong

**Decided:** 2026-10-19, and that Raku can be wrong on 2026-12-29.
**Held by:** `TestMatchesRaku`, `TestCapsMatchRaku`,
`TestExhaustiveMatchesRaku`, and `TestSweepMatchesRaku`, which compares every pair of the
pieces of Raku's syntax; and for the exceptions,
`TestDifferencesFromRaku`.

Where Raku has a feature, grammar matches as Raku does, so that anyone who
knows Raku can predict it, and so that an odd case has an answer that isn't
ours to invent. The reference build is Rakudo 2025.11.

**Raku isn't always right.** Its build has faults, and does some things that
nobody seems to have meant. Where we judge that it's wrong, grammar may do
something else on purpose, and the exception has to be easy to find: a row in
[Differences from Raku](REFERENCE.md#differences-from-raku) with what each of
them does, when it matters and why, and a test that runs it in both languages.
An exception that isn't in the table is a bug here, not a judgement on Raku.

These are the rows where what Rakudo 2025.11 does is what grammar doesn't
follow. Not all of them are faults: each row says what we know. The rest of the
table is what grammar hasn't got, or does in its own way.

<!-- design:rakudo -->
- An `&` needs a space after it only before a letter.
- A branch that Raku loses sight of is still tried.
- A `\|` in a `token` or a `rule` keeps its branch, with or without brackets of its own.
- A literal counts only towards a prefix it's in.
- A word list is part of a branch's prefix.
- An alternation straight after `~` picks by longest prefix too.
- A quantifier in a `rule` or a `token` never gives anything back.
- A name in front of a list doesn't change which spaces count in a `rule`.
- A frugal list that may be empty matches its first item.
- What a `{}` saw is forgotten when the match goes back past it.
- A `regex` that takes arguments, or declares variables, can be backtracked into.
- A `:` after a bracket always keeps what the bracket matched.
- A check inside `( … )` sees the group as it is now.
- A lookaround with a name in front is still a lookaround.
- A `$` is the end of the text whatever comes after it.
- `<-[]>` is any character.
- A pattern list ignores case where the grammar says to.
- A `regex` can go back into every pattern list in it.
- A few things are taken here that Raku won't compile.
- A variable, a word list, a rule or a lookahead in a lookbehind is read forwards.
- A lookbehind finds any way its pattern can end there.
- A frugal count keeps to its maximum.
- A negated escape can be added to a character class.
- A set under `:i` has its own characters in it.
- What counts as a letter or a space is what Unicode says.
- A literal under `:i` folds case a character at a time.
<!-- /design:rakudo -->

### A match is the same whichever way it's read

**Decided:** 2026-12-28.
**Held by:** `TestNativeMatchesScalar`, `TestNativeAtMatchesScalar`,
`TestToNativeMatchesTo` and `TestNativeAssertionsAgree`.

A match can be read as scalar data or as plain Go values, and both give the
same captures, text and made values. The first came first, and suits finding
out what's there. The second is much quicker, and suits a grammar that has
settled. The [record](changes/2026-0045-native-matches-and-actions.md) has why
the second was added beside the first.

### A grammar says which match it gives, and scalar data is what it gives if not

**Decided:** 2026-12-29.
**Held by:** `TestNativeGrammarIsNative` and `TestNativeGrammarCalls`.

A grammar is nearly always read one way throughout, so it says which once, where
it's declared: `Native()` gives a grammar whose calls all give native matches. One
that says nothing gives scalar data, which is the more forgiving, and what a
grammar needs while it's being worked out. It's a type of its own, so that the
compiler finds the code that has to change. A call that gives scalar data has to
have a form that ends in `Scalar` and one that ends in `Native`, both working on
either kind of grammar, or a native one would give scalar data without a word. The
[record](changes/2026-0061-a-grammar-says-which-match-it-gives.md) has the
decisions.

### A diagram draws what `EBNF` prints

**Decided:** 2026-12-31.
**Held by:** `TestDiagramsSayWhatEBNFDoes` and `TestDiagramBoxes`.

`DiagramText` and `DiagramSVG` draw the rules that `EBNF` prints, in the same
order, and read them from what it writes, so the two never disagree. A part
of a rule that EBNF can't say, and puts in a comment, is in a box on the track. A
comment that only explains, such as "in any case", is beside the rule's name. Since 2027-01-01 each mark
means one thing: a `←` is on a repeat's way back and a `→` is where a rule carries on along the next row, at the end of one and the start of the other, so that one
can't be taken for the other ([record](changes/2027-0002-one-visual-language-for-diagrams.md)). The first [record](changes/2026-0056-railroad-diagrams.md)
has the other decisions.

### Clear and forgiving comes before fast

**Decided:** 2026-10-19.
**Held by:** no test: it's a judgement, made each time.

An API that's easy to use, and an error that says what's wrong, are worth more
than speed, unless a measurement shows a real cost. grammar is for finding out
whether rules can do a job, and that's when mistakes are made.

### Go's names in Go, and Raku's in a grammar

**Decided:** 2026-10-19.
**Held by:** no test: it's for whoever names something.

The API follows Go's convention, as in `FindAll` and `ParseErr`, and what's
inside a grammar is spelt as Raku spells it. Each is then what its reader
expects.

## Where the evidence is

This page says what's so now. How it came to be so is kept beside it, and
each kind of record answers a different question:

- **Why was it done this way?** The [change records](changes/README.md) have
  the plan for each change, its decisions, what happened, and what was tried and
  put back.
- **What's been looked for already, and what wasn't?** The records of the
  wash-ups, the audits before a release. Each has what was found, why nothing
  caught it sooner, what was suspected and cleared, and what those checks
  didn't cover.
- **What's known to be missing?** The reference's
  [Gaps and possible additions](REFERENCE.md#gaps-and-possible-additions).

These are the wash-ups that have a record:

<!-- design:washups -->
- [2027-0015. Wash-up since v0.18.0](changes/2027-0015-wash-up-since-v0.18.0.md)
- [2027-0006. Wash-up since v0.17.1](changes/2027-0006-wash-up-since-v0.17.1.md)
- [2027-0005. Wash-up since v0.17.0](changes/2027-0005-wash-up-since-v0.17.0.md)
- [2027-0004. Wash-up since v0.16.0](changes/2027-0004-wash-up-since-v0.16.0.md)
- [2026-0079. Wash-up since v0.15.0](changes/2026-0079-wash-up-since-v0.15.0.md)
- [2026-0077. Wash-up since v0.14.0](changes/2026-0077-wash-up-since-v0.14.0.md)
- [2026-0074. Wash-up since v0.13.2](changes/2026-0074-wash-up-since-v0.13.2.md)
- [2026-0070. Wash-up since v0.13.1](changes/2026-0070-wash-up-since-v0.13.1.md)
- [2026-0068. Wash-up since v0.13.0](changes/2026-0068-wash-up-since-v0.13.0.md)
- [2026-0066. Wash-up since v0.12.0](changes/2026-0066-wash-up-since-v0.12.0.md)
- [2026-0064. Wash-up since v0.11.0](changes/2026-0064-wash-up-since-v0.11.0.md)
- [2026-0058. Wash-up since v0.10.2](changes/2026-0058-wash-up-since-v0.10.2.md)
<!-- /design:washups -->

If you're reviewing grammar, whether you're a person or a model, read this page
and the code first, and form your own view. Then read the wash-ups, starting
with what their checks didn't cover. Read the other way round, a record tells
you what to think, and you're there to find what it missed. A finding that this
page is wrong is as useful as one about the code.
