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
commits is 2026-0007. Last id: 2026-0044.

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

### 2026-0043. Rule parameters

**Serves:** Raku

**Size:** M (3)

**Split from:** 2026-0008

A rule that takes arguments, as Raku's do: `token field($label) { … }`,
called as `<field('Salary')>`. One rule then serves every labelled field,
a list nested by indentation, or a limit that differs from call to call.
Its [record](docs/changes/2026-0043-rule-parameters.md) has the plan.

## Next

### 2026-0044. `:my` and dynamic variables

**Serves:** Raku

**Size:** M (3)

**Split from:** 2026-0008. **Depends on:** 2026-0043

**What:** `:my $x = …` in a rule, and `:my $*CUR = …`, which every rule
it calls can see, as in Raku, with `With("CUR", "£")` to supply one from
Go.

**Why:** a value that many rules need, such as a currency, without
passing it through each one between. Protos need it too, as Raku doesn't
pass their arguments on.

**Done when** both work as Raku's do, with cases in the Raku tests, a
dynamic variable that isn't there is an error that says so, and the
reference's gap is gone. The decisions are settled, in
[2026-0008's record](docs/changes/2026-0008-rule-parameters-and-dynamic-variables.md).

## Later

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

None yet.

[gaps]: docs/REFERENCE.md#gaps-and-possible-additions
