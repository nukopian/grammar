---
last-id: 2026-0063
---

# Roadmap

What grammar means to do, and why. The [CHANGELOG](../../CHANGELOG.md) says
what it has done, and the [README](../../README.md) what it is now. Each item
that's planned has a [change record](README.md) beside this page, with its
decisions and how it went, and the reference's
[Gaps and possible additions][gaps] has the detail behind it: when you'd need
it, what it would take, and the effort.

What's being worked on is under Now. What's meant to be done is in three lanes,
by its priority, from 1, the most urgent, to 9, and an idea may never be done at
all. An item keeps its id, such as 2026-0007, as it moves, and when it ships it
leaves here for the CHANGELOG. The
[rules](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#the-roadmap)
are the shared practice's, and `TestRoadmap` checks those that a test can.

Each item says what it serves:

- **debugging:** seeing why a grammar matches what it does, or doesn't;
- **Raku:** doing more of what Raku's grammars do, as Raku does it;
- **word lists:** matching synonym data as it's written;
- **speed:** parsing and searching at high volumes;
- **handing on:** taking a grammar that has settled to other tools;
- **learning:** picking grammar up from scratch, with every example
  tested, so that the documents can be trusted;
- **design:** knowing what grammar's parts are and why, so that a change
  can be held against it.

## Now

Nothing.

## High priority

### 2026-0063. Native calls that say why, and a native `Split`

**Serves:** speed

**Priority:** H (1)

**Size:** M (3)

**What:** native forms of `ParseErr`, `SubparseErr`, `FindErr`, `FindAllErr` and
`Split`.

**Why:** a native match is much the quicker to get, but the calls that say why
there isn't one give only scalar data, so a program that wants both has to go
back to it.

**Done when:** each gives the same matches and the same errors as the scalar
call, on every case in `rakuCases`. Their names end in `Native`, as
`ParseErrNative`. The decisions are in 2026-0061's
[record](2026-0061-a-grammar-says-which-match-it-gives.md).

### 2026-0062. A native match read by path

**Serves:** speed

**Priority:** H (2)

**Size:** M (3)

**What:** `At` on a native match, which reads the paths that scalar's `At` does
and gives scalar data, made only for what the path ends at; `TextOr`, for a
default after `Get`; and a `Get` that panics for `~`, `from`, `to` and `made`,
which no capture can be called.

**Why:** reading a path in one go, and carrying on when part of it is missing, is
what makes scalar data forgiving. A native match has only a `Get` for each step.

**Done when:** a path gives the same on both kinds of match, for every capture
and made value in `rakuCases`, and `CheckPath` holds for both. The decisions are
in 2026-0061's [record](2026-0061-a-grammar-says-which-match-it-gives.md).

### 2026-0061. A grammar says which match it gives

**Serves:** speed

**Priority:** H (3)

**Size:** M (3)

**Depends on:** 2026-0062 and 2026-0063

**What:** a grammar can be declared native, and its `Parse`, `Find` and the rest
then give a native match. `ParseScalar` and the others join `ParseNative`, for a
call that says which it wants. A grammar that says nothing gives scalar data, as
now.

**Why:** a grammar is nearly always read one way throughout, and now each call
has to say so again.

**Done when:** a native grammar gives native matches from every call, works
wherever an ordinary one does, and the guide says what to look for when
declaring one. `To` and `ToAll` take either kind of match. The decisions are in its
[record](2026-0061-a-grammar-says-which-match-it-gives.md).

## Medium priority

### 2026-0057. A lookbehind that stops at its place

**Serves:** Raku

**Priority:** M (5)

**Size:** M (3)

A word list, a `token` or an alternation in a lookbehind can run past the
place it looks back from, and then it doesn't match there: `<!after @unit>`
lets through what it should stop. Raku stops at the place. It changes the core
of the matcher, so it's to be measured, and tested against Raku, in a change
of its own.

## Low priority

Nothing.

## Ideas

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

[gaps]: ../REFERENCE.md#gaps-and-possible-additions
