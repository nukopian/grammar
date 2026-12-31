---
last-id: 2026-0072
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

### 2026-0056. Railroad diagrams

**Serves:** learning, handing on

**Priority:** M (4)

**Size:** M (3)

A railroad diagram draws a rule as a track: you follow it from left to right, and each fork
is a choice. grammar would draw its own rules this way, with no other software to install,
only Go packages at most. Today it can print its rules as EBNF, the notation that
specifications use, and a separate tool, RR, can draw that.

It would draw text first, for a terminal or a comment, and then SVG, a picture for a web
page, from the same layout. The hard part is wrapping a rule that's too long for one line.

`DiagramText` and `DiagramSVG` draw the rules that `EBNF` prints, with a box of its own kind
for each part that EBNF can't say. Both are 80 characters wide unless an option says
otherwise. Its [record](2026-0056-railroad-diagrams.md) has the decisions and the plan.

**Done when:** every rule of the guide's pay grammar and of the Raku test cases can be drawn
both ways, a long rule wraps, and the guide has a recipe with a diagram that a test checks.

## High priority

### 2026-0072. A first clean-up of how the code is organised

**Added:** 2026-12-31

**Serves:** design

**Priority:** H (2)

**Size:** M (3)

grammar's code has grown in layers, one feature at a time, and nobody has yet stood back and
asked whether it's still arranged well. This looks at the layers, and shortlists a few changes
that would make them more coherent: code to move, code to rework, and interfaces to improve.
Now is the time to change an interface, as only two programs use grammar, and both can be
changed to match.

It's kept to a few changes on purpose. More clean-ups follow, each an item of its own, until one
finds nothing worth doing.

**Questions:**

- **D1. Which changes are on the shortlist?** Recommended: Claude reads the code against
  [DESIGN.md](../DESIGN.md) and proposes three to five, each with what it improves, what it
  would break and how much work it is, and Iain chooses.
- **D2. How is an interface changed?** Recommended: as the practice says, with the old name kept
  for one minor release and marked `Deprecated:`, so that a program can take up the version
  first and change its code after.

**Done when:** the chosen changes are made, with every search giving the same results and no
benchmark slower; the tests, DESIGN.md and the other documents describe the new arrangement; and
both programs that use grammar are changed to match, with their output the same.

## Medium priority

Nothing.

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

It was measured on 2026-12-31 in jdc-lab, which reads job postings, before being
planned, and there it would save next to nothing:

- **Making runes is 1.5 percent of the time** its sieve takes over 6,000 postings,
  where grammar is 44 percent. In its pipeline, over 29,597, reading the text is 1.4
  percent and grammar 7.
- **It searches a line at a time,** about 100 characters, and not a whole posting, as
  the benchmark does.
- **Three searches in four never make any,** as the text is seen first to have nothing
  that the grammar needs. 2026-0067 made that check quicker.

So it's for a program that searches long texts for something rare. Take it up when
there is one, and profile that program first.

### 2026-0065. `GoRe`, a regex from Go's own library

**Added:** 2026-12-30

**Size:** M (3)

A node beside `Re` for a pattern that Go's `regexp` matches: `Re` uses regexp2,
which can do more, and can run away. In a first measurement, `(?:\w+\s?)+;` took
regexp2 1.3 ms to fail on 22 characters, and Go's 1.1 µs. For ordinary patterns
there was little in it, so it's for patterns you can't vouch for, and regexes a
Go program already has. A grammar that doesn't use it wouldn't change.

- **It has no lookarounds or backreferences,** and its `\w`, `\b`, `\d` and `\s`
  are ASCII, so `\w+` stops at the "é" of "café", and `\s` misses a no-break
  space. They'd stay as Go has them, and be documented.
- **It would take the pattern as text,** not a `*regexp.Regexp`: grammar has to
  compile forms of its own, and can't tell whether one was set to `Longest`.
- **The text on either side looked like the hard part, and isn't.** Go's `regexp`
  can't start partway through a text and see what came before, but its `\b` and `^`
  look only one character back, so it can be started there.

Its [record](2026-0065-a-regex-from-gos-own-library.md) has what's been decided. One
question is open, D1: whether to build it before a program needs it.

[gaps]: ../REFERENCE.md#gaps-and-possible-additions
