# Roadmap

What grammar means to do, and why. The [CHANGELOG](CHANGELOG.md) says
what it has done, and the [README](README.md) what it is now. The
reference's [Gaps and possible additions][gaps] has the detail behind
each item: when you'd need it, what it would take, and the effort.

Each item in Now, Next and Later names what it serves:

- **debugging:** seeing why a grammar matches what it does, or doesn't;
- **Raku:** doing more of what Raku's grammars do, as Raku does it;
- **word lists:** matching synonym data as it's written;
- **speed:** parsing and searching at high volumes;
- **handing on:** taking a grammar that has settled to other tools;
- **learning:** picking grammar up from scratch, with every example
  tested, so that the documents can be trusted.

Items come in four groups, the most useful first in each:

- **Now:** being worked on, each with a plan detailed enough to pick up
  cold, in its [change record](docs/changes/README.md); never more than
  three, so that it stays a queue;
- **Next:** decided, but not started;
- **Later:** meant to be done, but not yet planned;
- **Ideas:** might be done, or never; kept so they aren't lost, in a
  line or two, newest last.

Each item has an id, its year and a serial, such as 2026-0007. The year
is when the item was added, and the serial counts from 0001, starting
again each year. An id is given when the item is added, whichever group
it goes in, and is kept as the item moves, so that 2026-0007 means the
same item in a commit message years later. It names the item's change
record, its line in the CHANGELOG ("(roadmap 2026-0007)") and any branch
for it. A `TODO.md` task with a record takes an id from the same
sequence, though it never appears here. Items numbered 1 to 27 before
2026-11-09 kept their numbers as serials, so "roadmap 7" in older
commits is 2026-0007. Last id: 2026-0037.

Each item has a size too, a guess at how much work it is, as a T-shirt
size and its story points: XS 1, S 2, M 3 and L 5. Sizes compare items
with each other; they aren't a measure of time. The reference's Effort
for the gap behind an item guides it. An item bigger than L is split
into items that aren't, each saying what it was split from ("Split
from:"). An item that can't be done before another says so ("Depends
on:"), and is never in a group ahead of it.

An item whose questions aren't all settled says so, and its record
lists them. Work on it starts only once each is settled, or moved to
another item or task.

When an item ships, it leaves here for the CHANGELOG, whose line for it
ends with its id and links to its record. An item that's dropped is
deleted, and the commit that drops it names its id.

## Now

Nothing yet.

## Next

### 2026-0037. The reference as the map

**Serves:** learning

**Size:** L (5)

**What:** rewrite the reference to sit beside the how-to guide, as the
guide was rewritten (roadmap 2026-0033 to 2026-0036; see that
[record](docs/changes/2026-0033-a-tested-tour.md) for how). The guide is
the tour, and the reference the map: each feature in depth, what it
does at the edges, how it differs from Raku, and a link to the recipe
that shows it. What carries over from the guide:

- **Every code block is tested,** as the guide's are. The reference has
  19 Go blocks and 2 Raku blocks, none of them checked today. Go blocks
  become Example functions shown with `<!-- recipe: … -->` markers and
  checked by `docref.CheckRecipes`, or a link to the guide's recipe
  where one already shows it; Raku blocks run in Rakudo, as
  `TestRakuParallels` does.
- **Coverage is enforced both ways:** every exported name and every
  entry in the syntax list of `TestEverySyntaxShown` has a place in the
  reference, and each feature's section links to a recipe in the guide,
  checked by a test, so neither document can quietly fall behind.
- **The same readers:** someone who may be new to grammars, to Go, and
  to Raku and Perl. A term (token, rule, backtracking, a made value) is
  explained where it's first used, or links to where the guide explains
  it, and each section opens with a sentence a newcomer can follow
  before the detail.
- **Its register is settled first,** in the record: whether the reader
  is "you", in the present tense, and how free contractions are, the
  open questions 1 and 2 in the practice's VOICE.md. The guide settled
  them for guides (D6).
- **The differences from Raku keep their cases:** each row links to the
  `rakuCases` entry, or test, that shows it.

**Why:** the reference was written beside the old how-to, the examples
and the phrasebook. With the guide in their place, and every one of its
examples run, the reference is the one document whose code isn't
checked, and it repeats what the guide now shows.

**Done when** every code block in the reference runs as a test, the
coverage test passes with empty not-yet lists, each feature links to a
recipe, and its record's plan is met. If the plan is bigger than L once
the record is opened, the tests and the rewrite become two items.

### 2026-0027. A rejected search allocates nothing

**Serves:** speed

**Size:** S (2)

**What:** `Find` and `FindAll` return without allocating when they
reject a text by its needs (roadmap 2026-0023): today `FindAll` still makes
its empty array, a call with options such as `Outermost` makes those,
and text that isn't ASCII isn't checked at all. Profile a rejected
search's allocations first; the fix may need an empty result from
scalar that can't be changed.

**Why:** jdc-lab still checks by hand for a digit before four of its
grammars, which needs already reject: without those checks, it makes
20% more allocations and 25% more bytes, and takes 2.4% longer
(2.30 against 1.92 million allocations, 478 against 466 ms, on
2026-11-09). If rejection were free, those checks could go.

**Done when** a rejected `Find` and `FindAll`, with an option, allocate
nothing, shown by a benchmark that reports allocations; the reference's
gap is gone; and jdc-lab has a task in its `TODO.md` to measure again
dropping `MayHold`'s checks for a digit, whose steps include reworking
`TestSkipLinesChangeNothing`'s count of lines skipped by every grammar,
which reads `MayHold` for Pay.

## Later

### 2026-0008. Rule parameters and dynamic variables

**Serves:** Raku

**Size:** M (3)

**What:** `token amount($cur)` and `$*CURRENCY`: arguments in the
syntax and on a rule call, and dynamic variables visible to the rules
a rule calls, as in Raku.

**Why:** parsing that depends on context, such as a currency that
changes how amounts read, where inheritance and roles would need a
grammar for each context. Measured on 2026-11-02: a frame pointer on
every call costs 2.1% on every grammar, where a stack on the state,
checked at each call as failure tracking is, costs 0.2%, within noise.
What's open is the design: how a code assertion sees the variables,
and whether `<$var>` interpolation comes with them.

**Done when** both work as Raku's do, with cases in the Raku tests; the
design questions are answered in the reference; and the reference's
gap is gone.

### 2026-0011. Stemming in word lists

**Serves:** word lists

**Size:** M (3)

Make a word's other forms when it's added, as `Plurals` does for
regular plurals, so "visiting" matches a list that has "visit". English
needs a real stemmer, such as Porter's. Synonym data rarely lists every
form, and jdc-lab's word lists, which already lean on `Plurals`, would
gain from it.

### 2026-0020. Each branch's declarative prefix

**Serves:** Raku, speed

**Size:** M (3)

**Split from:** 2026-0007 (true longest-token matching)

Work out the part of each
`|` branch and proto candidate before anything that could backtrack or
run code, as Rakudo does in NQP. Roadmap 2026-0025's branch starts, kept on each
alternation, are its first character.

### 2026-0021. An automaton from the prefixes

**Serves:** Raku, speed

**Size:** L (5)

**Split from:** 2026-0007. **Depends on:** 2026-0020

Build an NFA, then a DFA, from the branches' declarative
prefixes, that says how much of the text each prefix matches.

### 2026-0022. Alternation decided by the automaton

**Serves:** Raku, speed

**Size:** M (3)

**Split from:** 2026-0007. **Depends on:** 2026-0020 and 2026-0021

Try `|` branches and protos in the order the automaton
gives, rather than matching every branch in full. It would close the
cases where `Alt`'s approximation differs from Raku, and speed up large
alternations, protos and nested alternations in a `regex`.

## Ideas

An idea is a heading with its id, the date it was added, its size, and
a line or two on what and why. Each wash-up prunes them: each is kept,
promoted to Later or Next with its id, or dropped.

### 2026-0005. A picture of a grammar

**Added:** 2026-10-26; parked from Next 2026-11-02. **Size:** S (2)

Print a grammar as EBNF, noting where a Raku feature has no EBNF form, and draw
railroad diagrams from it with an existing tool, for documenting,
reviewing and learning a grammar.

### 2026-0018. A Participle dialect

**Added:** 2026-10-31. **Size:** M (3). **Split from:** 2026-0006
(handing a settled grammar to Participle, added 2026-10-25)

A Raku-like syntax
that accepts only what Participle can express, failing at compile
time, saying why, on anything else.

### 2026-0019. A generator for Participle

**Added:** 2026-10-31. **Size:** M (3). **Split from:** 2026-0006.
**Depends on:** 2026-0018

Write Participle structs and a lexer from a dialect grammar (2026-0018)
with `go generate`, checked by running both on the same inputs.

### 2026-0031. A compact match, built into values only when read

**Added:** 2026-11-09. **Size:** L (5)

Record a match as rule ids and start and end positions in one flat
slice, as Go's `regexp` returns submatch indexes, and build scalar
values from it only when asked: `Parse` building them at the edge as
now, `To` filling a struct straight from the positions, and a code
assertion given a cheap view rather than a built match. Behind a switch,
as `fastPaths` is.

Why: building a match's scalar data, a hash, a map, value scalars and a
holder for every match, took about two thirds of `BenchmarkParse`'s
time and nine tenths of its allocations (2026-11-02; the reference's gap
"Building a match's scalar data takes most of a parse"). It came from
asking, on 2026-11-09, whether a fork of grammar without scalar would be
faster: little, where it matters most, as a rejected line in `Find`
builds nothing and matching never touches scalar. The cost is the
result's shape, built eagerly, not the dependency, and changing the
shape inside grammar keeps `At`, `Or`, `To` and Raku's reading of a
match as a tree. Lazy scalar values were rejected before, as `To` reads
every field, so this is a guess: first profile `BenchmarkParse` and a
jdc-lab `Parse` to split matching from building, then prototype `To`
from positions, and measure. A scalar-free core with a thin scalar layer
would follow from it, if a lighter dependency were ever wanted.

[gaps]: docs/REFERENCE.md#gaps-and-possible-additions
