---
last-id: 2026-0071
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

### 2026-0071. CI's race tests take less time

**Added:** 2026-12-31

**Serves:** speed

**Priority:** H (1)

**Size:** S (2)

`go test -race` took 12 and 14 minutes of CI on v0.13.2's code, on the two versions of
Go, where the whole suite takes about 80 seconds on a Mac without the race detector.
Every push waits for it, and so does every release. Four tests are most of the work,
`FastPaths`, `PrefixTables`, `Needs` and `Starts`: each runs every Raku case's grammar with
a speed-up on and off, and compares. They mostly search from one goroutine, where the race
detector has little to find, so they could run without it, still in full and on both
versions, while everything else keeps it.

**Questions:**

- **D1. Do the four run without the race detector?** Recommended: yes, if it's measured to
  save several minutes. What's lost is a race that only they would have met, and the tests
  that search from several goroutines at once keep the detector.
- **D2. Should they still run with it now and then,** as on Mondays beside govulncheck?
  Recommended: yes, as it costs nobody a wait.

**Done when:** the slowest job's time is measured before and after, every test still runs on
both versions of Go on every push, and the documents say which run with the detector.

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

### 2026-0056. Railroad diagrams

**Added:** 2026-12-29

**Size:** M (3)

A grammar drawn as railroad diagrams by grammar itself, with no other software
to install: Go packages at most. It works from the tree that `FromEBNF` reads:
as text first, for a terminal or a comment, then as SVG from the same layout.
Wrapping a long rule is the hard part, and what EBNF can't say needs a note in
the diagram.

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
