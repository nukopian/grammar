# Design

What grammar's parts are, what depends on what, and what's been decided. It's
for anyone about to change grammar, or curious about how it's put together. To
use it, start with the [how-to guide](HOWTO.md); for how the matcher works from
the inside, see [Changing the matcher](MAINTAINING.md#changing-the-matcher).

This page says only what something keeps true:

- **A fact is written from the code.** The diagram and the tables below aren't
  drawn by hand, and `TestDesign` fails when the code no longer gives them.
- **A rule is held by a test,** which fails when the code breaks it. Where the
  code doesn't keep to one yet, the exceptions are listed, and the list only
  shrinks.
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
| **Syntax** | Reading a grammar written in Raku's syntax, and making its nodes. | `syntax.go`, `uniprops.go` |
| **Grammar** | A grammar and its rules, the calls that parse and search with one, and turning a match into scalar data, with its actions. | `grammar.go` |
| **Matcher** | The nodes, how each one matches, and what a match in progress knows. | `node.go`, `params.go`, `vars.go`, `assert.go`, `lookbehind.go`, `prefix.go`, `nfc.go`, `lines.go` |
| **Lists** | Words and patterns that come from data. | `words.go`, `patterns.go` |
| **Searching** | Ruling out a text, or a place in one, without matching. | `starts.go`, `needs.go`, `phrases.go` |
| **Results** | Reading a match, and making Go values from one. | `match.go`, `caps.go`, `values.go`, `into.go`, `checkpath.go` |
| **EBNF** | A grammar to EBNF, and back. | `ebnf.go`, `fromebnf.go` |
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
  p4["Searching"]
  p5["Results"]
  p6["EBNF"]
  p7["Trace"]
  p0 --> p1
  p0 <--> p2
  p0 <--> p3
  p0 --> p7
  p1 <--> p2
  p1 <--> p3
  p1 <--> p4
  p1 <--> p5
  p1 <--> p7
  p2 <--> p3
  p2 <--> p4
  p2 <--> p5
  p2 <--> p7
  p4 --> p3
  p5 --> p3
  p5 --> p4
  p6 --> p0
  p6 --> p1
  p6 --> p2
  p6 --> p3
  p6 --> p7
```
<!-- /design:parts -->

The same, file by file:

<!-- design:files -->
| File | Uses |
|---|---|
| `assert.go` | `grammar.go`, `match.go`, `node.go`, `params.go`, `syntax.go`, `vars.go` |
| `caps.go` | `grammar.go` |
| `checkpath.go` | `grammar.go`, `node.go`, `patterns.go` |
| `ebnf.go` | `assert.go`, `grammar.go`, `node.go`, `params.go`, `patterns.go`, `trace.go`, `vars.go`, `words.go` |
| `fromebnf.go` | `ebnf.go`, `grammar.go`, `nfc.go`, `node.go`, `params.go`, `syntax.go` |
| `grammar.go` | `assert.go`, `lines.go`, `match.go`, `needs.go`, `nfc.go`, `node.go`, `params.go`, `patterns.go`, `starts.go`, `trace.go`, `vars.go`, `words.go` |
| `into.go` | `grammar.go`, `match.go`, `node.go`, `values.go`, `words.go` |
| `lines.go` | `node.go` |
| `lookbehind.go` | `assert.go`, `grammar.go`, `node.go`, `patterns.go`, `starts.go`, `vars.go`, `words.go` |
| `match.go` | `caps.go`, `grammar.go`, `needs.go`, `nfc.go`, `node.go`, `words.go` |
| `needs.go` | `grammar.go`, `nfc.go`, `node.go`, `patterns.go`, `phrases.go`, `starts.go`, `words.go` |
| `nfc.go` | nothing |
| `node.go` | `assert.go`, `grammar.go`, `lines.go`, `lookbehind.go`, `match.go`, `nfc.go`, `params.go`, `patterns.go`, `prefix.go`, `starts.go`, `trace.go`, `vars.go`, `words.go` |
| `params.go` | `assert.go`, `grammar.go`, `nfc.go`, `node.go`, `patterns.go`, `syntax.go`, `trace.go`, `vars.go` |
| `patterns.go` | `grammar.go`, `nfc.go`, `node.go`, `syntax.go`, `words.go` |
| `phrases.go` | `grammar.go`, `node.go`, `patterns.go`, `words.go` |
| `prefix.go` | `assert.go`, `grammar.go`, `node.go`, `starts.go`, `trace.go`, `vars.go`, `words.go` |
| `starts.go` | `assert.go`, `grammar.go`, `needs.go`, `node.go`, `patterns.go`, `phrases.go`, `vars.go`, `words.go` |
| `syntax.go` | `assert.go`, `grammar.go`, `nfc.go`, `node.go`, `params.go`, `patterns.go`, `prefix.go`, `trace.go`, `uniprops.go`, `vars.go`, `words.go` |
| `trace.go` | `grammar.go`, `node.go` |
| `uniprops.go` | nothing |
| `values.go` | `grammar.go` |
| `vars.go` | `grammar.go`, `node.go`, `params.go`, `syntax.go` |
| `words.go` | `assert.go`, `grammar.go`, `nfc.go`, `node.go`, `prefix.go`, `syntax.go`, `vars.go` |
<!-- /design:files -->

Go lets the files of one package use each other freely, so nothing but this
page says whether they should.

## The rules

### No more files join the tangle

These files each depend on all the others in the group, directly or through
another, so none can be moved without the rest:

<!-- design:tangled -->
17 of the 24 files: `assert.go`, `caps.go`, `grammar.go`, `lines.go`, `lookbehind.go`, `match.go`, `needs.go`, `node.go`, `params.go`, `patterns.go`, `phrases.go`, `prefix.go`, `starts.go`, `syntax.go`, `trace.go`, `vars.go`, `words.go`.
<!-- /design:tangled -->

A file may leave the group, and none may join it. `TestDesignRules` holds the
list. Some of it is as it should be: a rule calls a node, and a node calls a
rule. The rule doesn't say that the tangle should go, only that it doesn't
grow.

### A speed switch is one that a test turns off

A speed-up mustn't change a result. Most are behind a switch, which a test turns
off to compare the results with it and without. `TestDesignRules` fails for a
switch that no test sets, or that has no comment to say what it does. These are
all of them:

<!-- design:switches -->
| Switch | In | What it does |
|---|---|---|
| `namedReads` | `assert.go` | has an assertion that names the captures it reads build only those |
| `trackLate` | `grammar.go` | has ParseErr and SubparseErr match without tracking failures first, as most texts match and tracking makes a parse take half as long again |
| `boundLookbehind` | `lookbehind.go` | has a lookbehind try only the places its pattern could start |
| `skipNeeds` | `needs.go` | has a search reject a text without a character that every match needs |
| `fastPaths` | `node.go` | has the matcher skip machinery that can't change the result |
| `countEmpties` | `node.go` | has a limited repeat count its empty items rather than try each |
| `skipPhrases` | `phrases.go` | has a search reject a text without any phrase of a word list that every match needs |
| `prefixTables` | `prefix.go` | has an alternation keep the order it works out for some text, to use again, as a table of the automaton's states |
| `skipStarts` | `starts.go` | has a search pass over places where no match can start |
<!-- /design:switches -->

A few speed-ups have no switch, and are compared in another way, as
`TestStartsTableChangesNothing` does. What each gained is in
[How the matcher is fast](MAINTAINING.md#how-the-matcher-is-fast).

## Decisions

### Raku decides how a pattern matches, unless it's wrong

**Decided:** 2026-10-19, and that Raku can be wrong on 2026-12-29.
**Held by:** `TestMatchesRaku`, `TestCapsMatchRaku` and
`TestExhaustiveMatchesRaku`; and for the exceptions,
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
- A branch that Raku loses sight of is still tried.
- A literal counts only towards a prefix it's in.
- An alternation straight after `~` picks by longest prefix too.
- A quantifier in a `rule` or a `token` never gives anything back.
- A frugal list that may be empty matches its first item.
- A `regex` that takes arguments, or declares variables, can be backtracked into.
- A `:` after a bracket always keeps what the bracket matched.
- A check inside `( … )` sees the group as it is now.
- A variable in a lookbehind is read forwards.
- A frugal count keeps to its maximum.
- A negated escape can be added to a character class.
- A set under `:i` has its own characters in it.
- A literal under `:i` folds case a character at a time.
<!-- /design:rakudo -->

### A match is the same whichever way it's read

**Decided:** 2026-12-28.
**Held by:** `TestNativeMatchesScalar`, `TestToNativeMatchesTo` and
`TestNativeAssertionsAgree`.

A match can be read as scalar data or as plain Go values, and both give the
same captures, text and made values. The first came first, and suits finding
out what's there. The second is much quicker, and suits a grammar that has
settled. The [record](changes/2026-0045-native-matches-and-actions.md) has why
the second was added beside the first.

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
- [2026-0058. Wash-up since v0.10.2](changes/2026-0058-wash-up-since-v0.10.2.md)
<!-- /design:washups -->

If you're reviewing grammar, whether you're a person or a model, read this page
and the code first, and form your own view. Then read the wash-ups, starting
with what their checks didn't cover. Read the other way round, a record tells
you what to think, and you're there to find what it missed. A finding that this
page is wrong is as useful as one about the code.
