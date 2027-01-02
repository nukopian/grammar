---
last-id: 2027-0008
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

### 2027-0007. A second clean-up: matching doesn't need the speed-ups

**Added:** 2027-01-01

**Serves:** design

**Priority:** M (4)

**Size:** L (5)

22 of the 34 files depend on each other in a circle, so none of them can be read, tested or changed without the rest. Five of those
are there to make grammar quicker, and the code that matches has come to know about them. This gives each file one job, so that
it no longer has to. It mustn't make anything slower, which comes before the design, and nothing that a grammar matches changes.
Its [record](2027-0007-matching-without-the-speed-ups.md) has the plan, the decisions and how it's going.

## High priority

### 2027-0008. Limits that belong to a call, not the whole program

**Added:** 2027-01-02

**Serves:** speed

**Priority:** H (2)

**Size:** M (3)

`StepLimit` and `DepthLimit` stop a match that would run for too long, or recurse too deeply. Both are
package variables, so there's one setting for the whole program. Any package can change it for all the
others, a strict limit for text from strangers also applies to text you trust, and changing either while
another goroutine is matching is a data race. The documentation can only say to set them at startup.

Options would set them for one call, beside `Pos` and `Rule`. A call that doesn't give one would use the
variable, so programs that set the variables today would carry on as they are.

**Done when** two goroutines can match with different limits at once, with the race detector on; a limit
given to a call gives the same result and the same error as the variable set to that number; no benchmark
is slower than in the release before; and the reference and the how-to show the options first.

Its questions, each to settle before work starts:

- **D1. Should a limit be set for a call, a grammar or both?** Recommended: a call only. It's where the
  other options are, and a limit on a grammar would need rules for what a grammar that extends it gets.
- **D2. What should the options be called?** Recommended: `MaxSteps(n)` and `MaxDepth(n)`, as an option
  can't share a variable's name in Go, and these say what they do.
- **D3. What happens to the variables?** Recommended: keep them as the defaults, and don't deprecate them.
  A program that wants one setting for everything still has a use for them.

### 2027-0001. Passing on any capture

**Added:** 2027-01-01

**Serves:** Raku

**Priority:** H (3)

**Size:** S (2)

A rule can be given a capture's text, as in `<close($<q>)>`, but not that of a capture made more than
once, as in `<q>+`, nor of one from outside the `( … )` that it's used in. Each is an error when the grammar
compiles, which says what to write. Raku joins the first's matches with spaces, and passes the second as it
is. The sweep, [2027-0003](2027-0003-every-pair-of-raku-syntax.md), left this, as nobody is given a wrong answer, there are easy ways round, and
taking them later would break nothing.

**Done when** both are passed on as Raku does, with cases that run in both languages; the errors and the
documents no longer say that they can't be; and no benchmark is slower than in the release before.

One question, to settle before work starts:

- **D1. Should a capture made more than once be joined with spaces, as Raku does?** Recommended: yes, as
  Raku is what grammar follows. It can surprise, as "ab" matched by `<q>+` is passed on as "a b", so the
  reference would say so.

## Medium priority

Nothing.

## Low priority

Nothing.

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

[gaps]: ../REFERENCE.md#gaps-and-possible-additions
