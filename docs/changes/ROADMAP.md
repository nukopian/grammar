---
last-id: 2027-0014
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

Two options, `MaxSteps` and `MaxDepth`, would set them for one call, beside `Pos` and `Rule`. A call that doesn't give one would use the
variable, so programs that set the variables today would carry on as they are.

**Done when** two goroutines can match with different limits at once, with the race detector on; a limit
given to a call gives the same result and the same error as the variable set to that number; no benchmark
is slower than in the release before; and the reference and the how-to show the options first.

Its [record](2027-0008-limits-that-belong-to-a-call.md) has what's been decided. No question is open.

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

Its [record](2027-0001-passing-on-any-capture.md) has what's been decided. No question is open.

## Medium priority

### 2027-0009. Raku's other spellings

**Added:** 2027-01-02

**Serves:** Raku

**Priority:** M (4)

**Size:** M (3)

Raku has several ways to write things that grammar can already match, and grammar takes only one of each. The
rest are errors that say what to write instead. Those that published grammars use are to be taken. All of them are listed under
[Raku syntax that isn't here](../REFERENCE.md#raku-syntax-that-isnt-here). Taking them would let more of the
grammars that are written for Raku be pasted in as they are. They are:

- **Text and characters:** the other quotes, such as `‘x’` and `｢x｣`; `< x y >` for any of some words; `\o101`, `\f`,
  `\0` and `<[\b]>`; and `\c[65]`, a character by its number in decimal.
- **Named rules:** `<blank>`, `<cntrl>`, `<graph>`, `<print>`, `<xdigit>`, `<ident>`, `<wb>`, `<ww>`, `<same>` and
  `<at(3)>`, with `<|w>` and `<|c>`.
- **Shorter forms:** `<?[…]>` and `<![…]>`, `<?.name>` and its kin, `x+:?` and `x+:!`, and `<~~>`.

Characters by name, such as `\c[EM DASH]`, aren't among them, as every program would carry a large table of names.

**Done when** each matches as it does in Rakudo, alone and beside every other piece of syntax in the sweep; what
prints a grammar, as EBNF or a diagram, takes them; and no benchmark is slower than in the release before. The reference
describes each one, its list of Raku syntax that isn't here no longer has them, and each form still in it says why it wasn't added, whether it could be, and what that
would take.

Its [record](2027-0009-rakus-other-spellings.md) has what's been decided. No question is open.

### 2027-0010. `<( … )>`, which says what part of a match to keep

**Added:** 2027-01-02

**Serves:** Raku

**Priority:** M (4)

**Size:** M (3)

In Raku, `<(` and `)>` mark where a match begins and ends, and the rest of the rule is matched and left out. With
`token amount { '£' <( \d+ )> 'k' }`, "£30k" is matched and the text of `amount` is "30". In grammar it's an error. What to
write instead is a name for that part, or a lookbehind and a lookahead round it, and both are longer and harder to read.

The hard part is that a match's text has always been everything it went past. Here they differ, so whatever reads
where a match ended has to be told which it means: the rule that carries on after it, a search looking for the next
match, and `Split`.

**Done when** it matches as Rakudo does, in `TOP` and in a rule that's called, with either mark alone, and in
a repeat; native matches and scalar ones agree; `Find`, `FindAll` and `Split` say in the reference what they do with it; and no
benchmark is slower than in the release before. The reference describes `<( … )>`, and its list of Raku syntax that isn't here no
longer has it.

Its [record](2027-0010-what-part-of-a-match-to-keep.md) has what's been decided. No question is open.

### 2027-0011. Ignoring accents, with `:m`

**Added:** 2027-01-02

**Serves:** Raku

**Priority:** M (4)

**Size:** M (3)

`:m`, or `:ignoremark`, makes `resume` match "résumé", as `:i` makes it match "RESUME". Job postings write such
words both ways. In grammar it's an error, and each letter has to be written with what it could be, as `<[eé]>`.

It changes which characters a match can start with and what it needs, so each part that works those out ahead has to know of
it, as it does of `:i`. A difference there would lose matches without a word.

Word lists are to have an option for it too, beside `FoldCase`.

**Done when** it matches as Rakudo does, with `:i` and without, for literals, classes, variables and
backreferences; a comparison with each speed-up turned off shows no difference; and no benchmark is slower than in
the release before. The reference describes `:m` and the word lists' option, which goes under "Additions to Raku" too, and its list
of Raku syntax that isn't here no longer has `:m`.

Its [record](2027-0011-ignoring-accents.md) has what's been decided. One question is open, D3: what the word lists'
option is called.

## Low priority

### 2027-0012. A recipe for changing a word list while a program runs

**Added:** 2027-01-02

**Serves:** learning

**Priority:** L (7)

**Size:** XS (1)

A word list can't be changed while a search is using it. A service that runs for weeks, and takes in new synonyms as it goes,
needs another way: build a new list and a new grammar, and swap them in for the old ones in one step. Go's
`atomic.Pointer` does that, and grammar needs no change for it. The reference says so in its gaps, in a line, and the
how-to has nothing.

**Done when** the how-to has a recipe for it, whose program is run by a test, with the race detector on, while searches go on
in other goroutines; and the reference links to it where it describes word lists, and its gaps no longer have the
row.

### 2027-0013. A limit's panic says where it was reached

**Added:** 2027-01-02

**Serves:** debugging

**Priority:** L (8)

**Size:** S (2)

When `ParseErr` or `FindErr` reaches `StepLimit` or `DepthLimit`, its error names the rule that was being matched and the
place in the text. When `Parse` or `Find` does, it panics, and the panic names only the grammar and the limit. Keeping track of the rule in every
match was tried on 2026-10-26, and undone, as it made every match slower, a parse by 2.3 percent.

`FindErr` has another way. It searches as usual, and only when something goes wrong does it search again, keeping track. The
calls that panic could do the same, so a match that reaches no limit would pay nothing. It's easiest done after
2027-0008, which changes how the limits are given.

**Done when** every call that panics at a limit says where, as those that return an error do, and no benchmark of a match
that reaches no limit is slower than in the release before. The reference says that the panics give the place, and its gaps no longer
have the row.

One question, to settle before work starts:

- **D1. Is it worth taking up to twice as long to give up?** A call that reaches the limit would do its work again, which is about
  half a second more with the default limit, and would run its code assertions again. Recommended: measure it first, and
  take it if it's no more than that, as a program that has reached a limit has already gone wrong.

### 2027-0014. `:i` matches a few rare letters it misses

**Added:** 2027-01-02

**Serves:** Raku

**Priority:** L (9)

**Size:** XS (1)

Under `:i`, a literal is compared a character at a time. A few letters are one character in one case and two in the
other, such as `ẙ`, whose capital is a Y and then a ring. So `:i 'ẙ'` doesn't match `Y̊`. Word lists take such letters apart to compare
them, and do match. No such letter is in English, or in most of Europe's languages.

It's best done with 2027-0011, which has to take letters apart to ignore their accents.

**Done when** a literal under `:i` matches these letters both ways round, as a word list does; and no benchmark is slower than in the
release before. The reference no longer has this as something grammar gets wrong. Its row in "Differences from Raku" says instead that grammar
matches them both ways round, and Rakudo 2025.11 only one.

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
