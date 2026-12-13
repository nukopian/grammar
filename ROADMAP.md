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

### 2026-0033. A tested tour: the harness and the pay tour

**Serves:** learning

**Size:** L (5)

**What:** the first of four items that turn the how-to, the examples
and the phrasebook into one guide, `docs/HOWTO.md`, whose every example
runs in CI. This one builds the tests: the tour's steps run in order,
in grammar and in Rakudo, their output compared; recipe code blocks
checked against Example functions, with coverage counted by use; and a
list of syntax features that the guide must show. Then it writes the
guide's opening and its tour, which builds a pay grammar step by step.
The [record](docs/changes/2026-0033-a-tested-tour.md) has the settled
decisions and the plan for all four.

**Why:** grammar is taught in three places, and the how-to's code is
checked only by hand. One guide, tested throughout, teaches grammar
from scratch and shows that it works as described.

**Done when** the tour's test, the recipe checks and the syntax list
run in CI, `docref`'s change is copied to scalar, and the guide has its
opening and tour.

### 2026-0034. A tested tour: building blocks and values

**Serves:** learning

**Size:** L (5)

**Depends on:** 2026-0033

**What:** the guide's standalone recipes for the grammar syntax, and
for getting values out with actions and scalar's `At`, `Or` and `To`,
as Example functions that replace the per-function examples they
cover. See the [record](docs/changes/2026-0033-a-tested-tour.md).

**Why:** these are most of what EXAMPLES shows now, and most of the
syntax list.

**Done when** the two layers are written, and the features they show
are off the syntax list's skip list.

### 2026-0035. A tested tour: postings, failures and speed

**Serves:** learning

**Size:** M (3)

**Depends on:** 2026-0033

**What:** the guide's recipes for real postings (hours, titles,
sections, shared rules), for when a grammar won't match, and for speed
and limits. See the [record](docs/changes/2026-0033-a-tested-tour.md).

**Why:** these take a reader from knowing the features to using them
on real text, and to fixing a grammar that fails.

**Done when** the three layers are written, and the features they show
are off the skip list.

### 2026-0036. A tested tour: Raku, regexes, and the old documents retired

**Serves:** learning, Raku

**Size:** M (3)

**Depends on:** 2026-0034, 2026-0035

**What:** the guide's parallels with Raku, tested in Rakudo and linked
to the reference's differences, and "A regex or a grammar?" with plain
Go. Then EXAMPLES.md, RAKU.md and any example no recipe replaced go,
with the rules about them and every link to them. See the
[record](docs/changes/2026-0033-a-tested-tour.md).

**Why:** once the guide does what the examples and phrasebook did,
keeping them would be two copies to drift.

**Done when** the guide is the only one, every exported name and syntax
feature is shown but those decided against, and no link points to the
old documents.

### 2026-0037. The reference as the map

**Serves:** learning

**Size:** L (5)

**Depends on:** 2026-0036

**What:** rewrite the reference to sit beside the guide: the guide is
the tour, and the reference the map, each feature in depth, linking to
the recipes that show it. Its register, and whether the syntax list
checks its coverage too, are settled when its record is opened. It may
need splitting then.

**Why:** the reference was written beside the how-to and the examples;
once the guide replaces both, its role changes.

**Done when** its record's plan is met.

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
