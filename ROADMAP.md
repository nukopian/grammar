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
  tested, so that the documents can be trusted;
- **design:** knowing what grammar's parts are and why, so that a change
  can be held against it.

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
commits is 2026-0007. Last id: 2026-0063.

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

### 2026-0063. Native calls that say why, and a native `Split`

**Serves:** speed

**Size:** M (3)

**What:** native forms of `ParseErr`, `SubparseErr`, `FindErr`, `FindAllErr` and
`Split`.

**Why:** a native match is much the quicker to get, but the calls that say why
there isn't one give only scalar data, so a program that wants both has to go
back to it.

**Done when:** each gives the same matches and the same errors as the scalar
call, on every case in `rakuCases`. Their names end in `Native`, as
`ParseErrNative`. The decisions are in 2026-0061's
[record](docs/changes/2026-0061-a-grammar-says-which-match-it-gives.md).

### 2026-0062. A native match read by path

**Serves:** speed

**Size:** M (3)

**What:** `At` on a native match, which reads the paths that scalar's `At` does
and gives scalar data, made only for what the path ends at; `TextOr`, for a
default after `Get`; and a `Get` that panics for `~`, `from`, `to` and `made`,
which no capture can be called.

**Why:** reading a path in one go, and carrying on when part of it is missing, is
what makes scalar data forgiving. A native match has only a `Get` for each step.

**Done when:** a path gives the same on both kinds of match, for every capture
and made value in `rakuCases`, and `CheckPath` holds for both. The decisions are
in 2026-0061's [record](docs/changes/2026-0061-a-grammar-says-which-match-it-gives.md).

### 2026-0061. A grammar says which match it gives

**Serves:** speed

**Size:** M (3)

**Depends on:** 2026-0062 and 2026-0063

**What:** a grammar can be declared native, and its `Parse`, `Find` and the rest
then give a native match. `ParseScalar` and the others join `ParseNative`, for a
call that says which it wants. A grammar that says nothing gives scalar data, as
now, and no code that works today has to change.

**Why:** a grammar is nearly always read one way throughout, and now each call
has to say so again.

**Done when:** a native grammar gives native matches from every call, works
wherever an ordinary one does, and the guide says what to look for when
declaring one. Whether `To` and `Assertion` can take either match is open, as
D11 in its [record](docs/changes/2026-0061-a-grammar-says-which-match-it-gives.md).

## Later

### 2026-0057. A lookbehind that stops at its place

**Serves:** Raku

**Size:** M (3)

A word list, a `token` or an alternation in a lookbehind can run past the
place it looks back from, and then it doesn't match there: `<!after @unit>`
lets through what it should stop. Raku stops at the place. It changes the core
of the matcher, so it's to be measured, and tested against Raku, in a change
of its own.

## Ideas

An idea is a heading with its id, the date it was added, its size, and
a line or two on what and why. Each wash-up prunes them: each is kept,
promoted to Later or Next with its id, or dropped.

### 2026-0052. A search looks for its start before making runes

**Added:** 2026-12-28

**Size:** L (5)

Reading a text into runes, and checking it's in NFC, is about 7 of the 12 µs
that a native search for pay in a 4 KB posting takes since 2026-0051, and most
of what it allocates. Where every match must start with one of a few
characters, looking for them in the string first would save most of it. But
lookbehinds, anchors, word boundaries, regexes and positions all read the
runes, so the risk is much greater, and it helps fewer grammars.

### 2026-0056. Railroad diagrams

**Added:** 2026-12-29

**Size:** M (3)

A grammar drawn as railroad diagrams by grammar itself, with no other software
to install: Go packages at most. It works from the tree that `FromEBNF` reads:
as text first, for a terminal or a comment, then as SVG from the same layout.
Wrapping a long rule is the hard part, and what EBNF can't say needs a note in
the diagram.

[gaps]: docs/REFERENCE.md#gaps-and-possible-additions
