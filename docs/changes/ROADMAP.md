---
last-id: 2026-0078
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

### 2026-0078. A second name on a call has the call's captures

**Added:** 2026-12-31

**Serves:** Raku

**Priority:** H (1)

**Size:** XS (1)

`<q=p>` calls the rule `p` and names what it matched `q` as well. `$<z>=<q=p>` gives it a third name.
In Raku, `z` then has p's captures and its made value, as `q` and `p` do. In grammar, up to v0.15.0 at
least, `z` is the text only. The wash-up [2026-0077](2026-0077-wash-up-since-v0.14.0.md) found it. Iain
decided on 2026-12-31 that grammar does as Raku does here, unless there's a good reason that it can't,
which would be documented. It comes before 2026-0072, which moves the code it's in, and has a release of
its own.

`Named`, in `node.go`, gives a name to a call that has none, and the call then keeps its captures under
both. For a call that has one already, it keeps only the text. The fix can change what a program gets
without an error, as a string filled from `z` would have the made value in place of the text, so
Upgrading needs a line for it.

**Done when:** `$<z>=<q=p>`, `$<z>=<q=.p>` and `$<z>=[ <q=p> ]` are cases in `rakuCases` and give what Raku
gives; and native matches, `CheckPath` and `Alias` in Go agree.

### 2026-0072. A first clean-up of how the code is organised

**Added:** 2026-12-31

**Serves:** design

**Priority:** H (2)

**Depends on:** 2026-0078

**Size:** L (5)

grammar's code has grown in layers, one feature at a time, and nobody has yet stood back and
asked whether it's still arranged well. This looks at the layers, and shortlists a few changes
that would make them more coherent: code to move, code to rework, and interfaces to improve.
Now is the time to change an interface, as few programs use grammar.

It starts with a sweep, before any code is moved: random grammars that use all the syntax grammar
shares with Raku, run in both, until every difference is mended or is listed in "Differences from Raku".
Wash-ups only look at what has changed since the last release, so faults as old as v0.1.0 have been
turning up one at a time. The sweep finds them together, and its test then guards the moves.

It starts once 2026-0078 is released, and stands alone: nothing else is worked on beside it, and it has a
release of its own.

It's kept to a few changes on purpose. More clean-ups follow, each an item of its own, until one
finds nothing worth doing.

Its [record](2026-0072-a-first-clean-up.md) has the five changes that are to be made, and the questions, which are
all settled. It also says what a program that uses grammar has to change, in enough detail for one
that takes it up much later. When an interface changes, an old name is deprecated only where it's
worth it, and the seven that this replaces are removed.

**Done when:** a long run of the sweep finds no difference from Raku that isn't listed; the chosen
changes are made, with every search giving the same results and no benchmark slower; no test is weaker;
the tests, DESIGN.md and the other documents describe the new arrangement; and programs that use
grammar work on it, with their output the same. Everything that a change affects is made good before
the next one starts, or the change is undone.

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
