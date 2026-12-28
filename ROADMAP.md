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
commits is 2026-0007. Last id: 2026-0048.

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

### 2026-0045. Native matches and actions

**Serves:** speed. **Size:** L (5)

**What:** a match read straight from the positions the matcher found, as
plain Go values, with scalar data built only when it's asked for, and
actions that are given one. `Parse`, `At`, `To` and today's actions stay
as they are.

**Why:** building scalar data is most of what `Parse` does, and actions
need it. In a prototype, parsing pay into a struct took 2.2 µs, where
grammar takes 12.5 today and Participle 5.5, with 2026-0046 and what
2026-0047 saves included.

**Done when** both routes give the same results on every Raku case,
today's calls are no slower, and the comparison with Participle has been
measured again.

Its questions are settled. The
[record](docs/changes/2026-0045-native-matches-and-actions.md) has the
answers, with what's been measured, for this item and the three after it.

### 2026-0048. Native code assertions

**Serves:** speed. **Size:** M (3)

**Depends on:** 2026-0045, and ships with it

**What:** a code assertion, `<?{ pay($/) }>`, whose function is given a
native match, beside today's, which is given scalar data.

**Why:** an assertion builds the match so far as scalar data each time
it's reached. jdc-lab's grammars use two, so without this the native route
can't be tried there in full, and jdc-lab is a critical test of it.

**Done when** both forms agree on every case with an assertion, and
jdc-lab's two, reworked on this checkout, give the same output, with the
time each way measured.

### 2026-0046. Structs filled from a native match

**Serves:** speed. **Size:** M (3)

**Depends on:** 2026-0045

**What:** a call that parses a text straight into a struct, by the rules
`To` has, from made values, canonical values or text.

**Why:** `To` first reduces a match to scalar values, then reads those
into the struct, about 1.6 µs of a pay parse.

**Done when** it gives what `To` gives wherever `To` gives a value, and
the comparison with Participle has been measured again. D6 in
2026-0045's [record](docs/changes/2026-0045-native-matches-and-actions.md)
has the one exception.

### 2026-0047. `ParseErr` tracks failures only once there is one

**Serves:** speed. **Size:** S (2)

**What:** `ParseErr` and `SubparseErr` match as `Parse` and `Subparse` do,
and match again, tracking failures, only if the text doesn't match, as
`FindErr` does.

**Why:** tracking takes a third of a pay parse, 12.5 µs against 8.4, even
when the text matches. Programs gain without changing a line.

**Done when** the matches and errors are the same as before, and the
benchmarks show the gain, and what failures cost. D7 in 2026-0045's
[record](docs/changes/2026-0045-native-matches-and-actions.md) has why
that's a fair price.

## Later

Nothing yet.

## Ideas

An idea is a heading with its id, the date it was added, its size, and
a line or two on what and why. Each wash-up prunes them: each is kept,
promoted to Later or Next with its id, or dropped.

No ideas yet.

[gaps]: docs/REFERENCE.md#gaps-and-possible-additions
