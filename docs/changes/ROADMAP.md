---
last-id: 2027-0007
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

Nothing.

## Medium priority

### 2027-0007. A second clean-up: matching doesn't need the speed-ups

**Added:** 2027-01-01

**Serves:** design

**Priority:** M (4)

**Size:** L (5)

Five files only make grammar quicker: `starts.go`, `needs.go`, `phrases.go`, `prefix.go` and `lookbehind.go`. They work out
where a match could start, what a text must have in it, and which branch to try first. They have to know about the code that
matches. That code has come to know about them too, so neither can be read, tested or changed without the other.

This makes it go one way: the code that matches asks for a shortcut through one small, named place, and works without one.
It's the best target found, by counting. 22 of the 34 files depend on each other in a circle, with 160 links between them,
where a link is one file using another. Only nine links lead from the other files to these five. Without those nine, the
circle is 17 files and 104 links. No other change that was tried on paper came near it. Putting every kind of node in one
file, which looked promising, removed four links.

The rest of the shortlist, to be done only if it pays by itself:

- **The searches in `needs.go`, `phrases.go` and `starts.go` share one walk over a grammar.** Each has its own today, and
  each can go wrong in its own way about a kind of node. It wouldn't cut links, but there'd be less code to get wrong.
- **What reads a pattern list moves to where the rest of Raku's syntax is read.** After the change above, it would leave 15
  files and 89 links.

**It mustn't make anything slower.** Iain set this on 2027-01-01, and it comes before the design. Each link is cut by itself,
and every benchmark is run before and after, for time, memory and the number of steps, as are the programs that use grammar.
A cut that makes any of them slower is undone, and the link stays.

**Done when:** the files that match name nothing in those five, but for links that were kept for speed, and a test holds
that; the number of links in the circle, which a test already stops from rising, is lower; every result is the same, and no benchmark is slower, in grammar or in the programs that use it.

**Questions:**

- **D1.** How does the matching code ask for a shortcut? Recommended: try it on the scanner in `starts.go` first, and measure
  it, before choosing. A call through an interface is the plainest way, but some of these are asked at every place in a text,
  where it might cost too much.
- **D2.** What if one of the nine can't be cut without slowing a match? Settled on 2027-01-01: it stays, and DESIGN.md lists
  it with what cutting it would have cost.
- **D3.** Is the rest of the shortlist part of this? Recommended: decide once the main change is made, and take each only if
  it makes the code smaller or the count lower.
- **D4.** DESIGN.md's rule about the tangle holds both a list of its files and the number of links between them, since
  2027-01-01. Should the number replace the list? Recommended: yes, as
  splitting a file makes the list of files longer, though nothing is more tangled than it was.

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

### 2027-0001. Passing on any capture

**Added:** 2027-01-01

**Size:** S (2)

A rule can be given a capture's text, as in `<close($<q>)>`, but not that of a capture made more than
once, as in `<q>+`, nor of one from outside the `( … )` that it's used in. Each is an error when the grammar
compiles, which says what to write. Raku joins the first's matches with spaces, and passes the second as it
is. The sweep, [2027-0003](2027-0003-every-pair-of-raku-syntax.md), left this, as nobody is given a wrong answer, there are easy ways round, and
taking them later would break nothing.

[gaps]: ../REFERENCE.md#gaps-and-possible-additions
