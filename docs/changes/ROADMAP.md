---
last-id: 2026-0076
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

### 2026-0076. `$<x>=[ (a) ]` captures `$0` as well as `$<x>`

**Added:** 2026-12-31

**Serves:** Raku

**Priority:** H (1)

**Size:** XS (1)

**What:** in Raku, `$<x>=[ (a) ]` makes two captures: `$<x>`, what the brackets match, and `$0`, what the
parentheses do. grammar makes only `$<x>`, as if the brackets weren't there and it were `$<x>=(a)`.

**Why:** nothing says that a capture is missing, and those after it take the wrong numbers. Of
`token TOP { $<x>=[ (a) ] (b) }`, the "b" is `$1` in Raku and `$0` in grammar. v0.14.0 has this fault.

**What's known:** it happens only where the parentheses are all that's in the brackets, as in `[ (a) ]` or
`[ [ (a) ] ]`. With anything beside them, or a quantifier on them or on the brackets, both captures are
made, and so they are for a rule, as `$<x>=[ <d> ]`. The cause is in `Named`, in `node.go`. It turns a
group with no name into one called `x`, which is right for `$<x>=(a)`. The parser gives it the same group
for `$<x>=[ (a) ]`, as it drops the brackets. It knows that they were there, in `quantified`, in
`syntax.go`, where `bracket` is set, and does this already for a rule in brackets. Neither program that
uses grammar has one like it. This command shows what Raku does:

```sh
raku -e 'grammar G { token TOP { $<x>=[ (a) ] (b) } }; say G.parse("ab")'
```

It was found by comparing random grammars with Raku for 2026-0075. `TestRandomRatchetMatchesRaku`, in
`raku_test.go`, puts something beside whatever `$<x>=[ ]` holds, so as not to meet it.

**Done when:** the forms above are in `rakuCases` and give what Raku gives, the random grammars can have
`$<x>=[ (a) ]`, and the CHANGELOG's Upgrading says what changes for a program that reads the captures.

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

Its [record](2026-0072-a-first-clean-up.md) has the questions, which are all settled, and the five
changes that are to be made. An old name is kept for one minor release when an interface changes.

**Done when:** the chosen changes are made, with every search giving the same results and no
benchmark slower; the tests, DESIGN.md and the other documents describe the new arrangement; and
both programs that use grammar are changed to match, with their output the same.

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
