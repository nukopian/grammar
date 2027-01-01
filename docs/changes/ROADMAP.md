---
last-id: 2027-0004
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

### 2026-0072. A first clean-up of how the code is organised

**Added:** 2026-12-31

**Serves:** design

**Priority:** H (2)

**Size:** L (5)

grammar's code has grown in layers, and nobody has yet asked whether it's still arranged well. Five
changes to the code put that right, and none of them changes what a grammar matches. It started with a
comparison of the whole of the syntax with Raku, the [sweep](2027-0003-every-pair-of-raku-syntax.md), which did change that,
so it's released first, as v0.17.0. The clean-up then stands alone, with a release of its own. Its
[record](2026-0072-a-first-clean-up.md) has the plan, the decisions and how it's going.

## High priority

Nothing.

## Medium priority

Nothing.

## Low priority

### 2027-0002. One visual language for railroad diagrams

**Added:** 2027-01-01

**Serves:** learning

**Priority:** L (7)

**Size:** S (2)

Settle what each mark in a railroad diagram means, in text and in SVG, so that a long rule is as easy to
follow as a short one:

- **A filled disc** is the beginning or the end of a complete rule, and nothing else.
- **A single arrow** shows where a rule that's too long for its row carries on along the next.
- **A small arrow** on a repeat's way back shows its direction, where that makes it clearer.
- **Ordinary track has no arrows,** as it always goes from left to right.

Since v0.14.0, the discs are drawn like this already, and ordinary track has no arrows. A row that carries
on and a repeat's way back have the same arrow, on a line that runs back to the left. So a reader has to work
out which of the two it is, and that's hardest in a long rule.

**Done when** the reference lists the marks and what each means, text and SVG both follow it, a wrapped row
can't be taken for a repeat, and `TestDiagramsSayWhatEBNFDoes` still reads every diagram back as its rule.

Two questions are open:

- **D1.** Where does a wrapped row's arrow go? Recommended: at the right-hand end of the row, pointing right,
  with the next row starting at the left and no line drawn between the two. Nothing then runs backwards
  but a repeat, which is what tells them apart.
- **D2.** Which repeats have an arrow? Recommended: all of them, as now, but smaller in the SVG. Without one, a way
  back looks like a branch, and a rule for when to leave it out would be one more thing to learn.

## Ideas

### 2026-0073. A command that documents a grammar

**Added:** 2026-12-31

**Priority:** L (7)

**Size:** L (5)

A command, `grammar`, for someone who has written a grammar and wants to explain it to others.
These are its parts, the most useful first:

- **Keeping a document in step with the code.** A marker in a Markdown file names a grammar, and the
  command puts its railroad diagrams or its EBNF below. An option only checks, and fails if the
  document is out of date, for CI to run. grammar's own guide is kept in step in much this way.
- **A page for a whole grammar,** as HTML or Markdown: each rule's diagram, its source, the comment
  that describes it and links to the rules it calls. Raku has a form of comment for describing a
  rule, `#|`, which this could follow.
- **Examples that are checked.** Sample texts for a rule, with what each one matched, which fail
  when one stops matching.
- **Quick looks at a terminal:** a grammar in a file drawn, printed as EBNF, checked or traced, and a
  first grammar written from EBNF.

The hard part is reaching the grammar. Most are strings in a Go program, with word lists and
assertions that exist only in Go, so a command that reads grammar files would miss them. It could
build a small program that imports the package and asks the grammar to draw itself, which is simple
for an exported one and harder for others. Nothing has been tried yet, and that's what to try first.

### 2026-0065. `GoRe`, a regex from Go's own library

**Added:** 2026-12-30

**Priority:** L (8)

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

### 2026-0052. A search looks for its start before making runes

**Added:** 2026-12-28

**Priority:** L (9)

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

### 2027-0001. Passing on any capture

**Added:** 2027-01-01

**Size:** S (2)

A rule can be given a capture's text, as in `<close($<q>)>`, but not that of a capture made more than
once, as in `<q>+`, nor of one from outside the `( … )` that it's used in. Each is an error when the grammar
compiles, which says what to write. Raku joins the first's matches with spaces, and passes the second as it
is. The sweep, [2027-0003](2027-0003-every-pair-of-raku-syntax.md), left this, as nobody is given a wrong answer, there are easy ways round, and
taking them later would break nothing.

[gaps]: ../REFERENCE.md#gaps-and-possible-additions
