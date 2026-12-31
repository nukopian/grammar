---
last-id: 2026-0075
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

### 2026-0075. A token goes back into brackets that hold `:!r`

**Added:** 2026-12-31

**Serves:** Raku

**Priority:** H (1)

**Size:** M (3)

**What:** inside a token, `:!r` in brackets should let the token go back into those brackets and try
another way of matching what's there, as it does in Raku. It doesn't. It's to be mended after
v0.14.0, which has the fault, as v0.13.2 does.

**Why:** a token keeps the first way that each of its parts matches, and never goes back for another.
`:!r` turns that off, up to the end of its brackets. It's how you'd let one part of a token give
something back without making the whole rule a `regex`, and in grammar it does nothing for what comes
after the brackets:

| The body of `token TOP` | Text | Raku | grammar |
|---|---|---|---|
| `[ :!r a+ ] a` | aa | matches | doesn't |
| `$<x>=[ :!r a+ ] a` | aa | matches | doesn't |
| `[ :!r [ab\|a] c? ] b` | ab | matches | doesn't |
| `[ :!r [ab\|a] ] b` | ab | matches | doesn't |
| `[ :!r a & [ab\|a] ] .*` | ab | matches | doesn't |
| `[ :!r a+ ]: a` | aa | matches | doesn't |
| `[ a+? & \w+? ] b` | aab | matches | doesn't |
| `:!r a+ a` | aa | matches | matches |
| `[ :!r ab \| a ] b` | ab | doesn't | doesn't |
| `( :!r a+ ) a` | aa | doesn't | doesn't |
| `[ :!r a+ ]? a` | aa | doesn't | doesn't |

Raku is Rakudo 2025.11. This command asks it about the first row:

```sh
raku -e 'grammar G { token TOP { [ :!r a+ ] a } }; say G.parse("aa")'
```

Nothing tells you that this has happened: the grammar compiles, and a text that should match doesn't.
Until it's mended, put `:!r` outside the brackets, where it covers what follows too, or make the rule
a `regex`.

**How it was found:** by a check in the wash-up of v0.14.0 ([record](2026-0074-wash-up-since-v0.13.2.md)),
which printed random lookaheads and read them back as grammars. One had `:!r` before `&`, and matched
differently with brackets in another place. `&` turned out to have nothing to do with it. The Raku
tests had missed it, as the only one of their cases with `:!r` has nothing after the brackets.

**The cause:** in `node.go`, `step` matches one part of a token. It keeps the part's first match, unless
`extendable` says that the part can be asked for more. `extendable` says so only for a repeat that takes
as little as it can, such as `a+?`, and doesn't ask whether `:!r` is over the part. It also doesn't look
inside `&`, which is the seventh row.

**What's been tried,** on 2026-12-31, in a copy that wasn't kept. `extendable` was made to say yes for a
`:!r` that isn't straight over a choice, and to look inside `&`. Of 40 grammars tried in both languages,
28 gave a different answer from Raku's before the change, and 6 after it. None matched where Raku didn't.
The whole test suite passed. Those left are of two kinds:

- **Brackets that the parser drops.** Raku goes back into `[ :!r [ab|a] ]` and not into
  `[ :!r ab | a ]`. In grammar's tree, both are a `:!r` over a choice, as brackets that only
  group aren't kept. The parser would have to keep that these were there. The same goes for a side of
  `&` that is only a choice in brackets.
- **`:` after the brackets,** as in the sixth row.

**What to watch for:**

- **The speed-ups.** `fastPaths` in `node.go`, and what `starts.go`, `needs.go` and `lookbehind.go`
  work out, assume that a token keeps its first match. The tests that turn each speed-up on and off
  need grammars with `:!r` in brackets, and `FuzzMatch` leaves `:!r` out today.
- **Tokens that get slower.** A token with `:!r` in brackets will try more ways, as it was asked to.
  Others should take the same number of steps as before, which has to be measured.
- **Grammars that change.** A text that didn't match may now match, or be split into its captures
  differently. The CHANGELOG's Upgrading needs a line for it, opening "Behaves differently".

**Questions:**

- **D1. Does it wait until the whole fault can be mended,** the dropped brackets and `:` included?
  Recommended: yes, as otherwise what `:!r` does would depend on what's in the brackets, which is
  harder to explain than either.
- **D2. Is `a+?` inside `&` mended with it?** Recommended: yes, as it's the same function and Raku is
  clear about it.

**Done when:** every row above is a case in `rakuCases` and gives what Raku gives, as do random grammars
with `:!r` in brackets, compared with Raku; the speed-ups change nothing for them; a grammar without
`:!r` or `&` takes the same steps as in v0.14.0; and the gap is gone from the reference.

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

### 2026-0073. A command that documents a grammar

**Added:** 2026-12-31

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

[gaps]: ../REFERENCE.md#gaps-and-possible-additions
