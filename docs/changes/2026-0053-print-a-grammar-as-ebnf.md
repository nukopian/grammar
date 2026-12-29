# 2026-0053. Print a grammar as EBNF

**Status:** shipped in v0.11.0

**Decisions:** D1 settled: the W3C's EBNF. D2 settled: `EBNF()`, `TOP` first
and then in order of use. D3 settled: a `rule`'s spaces are left out, with a
comment. D4 settled: a comment in place, in Raku's syntax. D5 settled: a word
list's first 20 phrases.

**Origin:** roadmap 2026-0053

**Started:** 2026-12-29

**Finished:** 2026-12-29

## Decisions

- [x] **D1.** Which EBNF? There are several, and they don't agree.
  The W3C's, on 2026-12-29, as in the XML specification. It has character
  classes, such as `[a-z]`, which a grammar of text needs, and comments, for
  what it can't say. RR, a railroad diagram generator, reads it. The one
  Participle prints, and its diagram tool reads, has no character classes, as
  Participle's lexer deals with those. Go's own has none either.
- [x] **D2.** What is the method, and which rules does it print?
  `func (g *Grammar) EBNF() string`, on 2026-12-29. It prints `TOP` first, then
  each rule it leads to, in the order they are first used, those from roles
  and parents included, and any left over after them. Nothing is parsed, so it
  takes no options.
- [x] **D3.** What of the spaces a `rule` allows between its parts? Each is a
  call to `<.ws>`, and printing them all would bury the rest. On
  2026-12-29: leave them out, and say so in a comment on the rule.
- [x] **D4.** What of the things EBNF has no way to say: lookarounds,
  backreferences, code assertions, anchors, variables, and that a `token`
  never gives anything back? On 2026-12-29: a comment in its place, in Raku's
  syntax, such as `/* <!before \d> */`, so nothing is dropped without a word.
  A `token` needs no comment, as most rules are one: a line at the top says
  that EBNF shows what may match, not which way is tried first.
- [x] **D5.** How much of a word list is printed? It can hold thousands of
  phrases. On 2026-12-29: the list is a rule of its own, with its first 20
  phrases as alternatives, and a comment that says how many more there are.

## What it might look like

A sketch, written by hand before any code, with every recommendation taken:

```ebnf
/* grammar Pay. EBNF shows what may match, not which way is tried first. */
TOP    ::= money ( sep money )? period? /* spaces allowed between the parts */
money  ::= "£" digit+ ( "," digit+ )* "k"? /* <!before \d> */
sep    ::= "-" | "–" | "to"
period ::= "per annum" | "per hour" | "a day" /* and 12 more in @periods */
digit  ::= [0-9] /* and other scripts' digits: \d */
```

## What is known

Found on 2026-12-29, before any plan:

- **Only a walk over the rules is needed.** Matching isn't touched, so nothing
  can get slower or match differently. The failure reports have a function
  that writes a node as the grammar would (`describe`), but only its first
  part.
- **A character class keeps its text, not its ranges.** It is a test of one
  character, with the source it was written as, so `<[a..z]>` has to be
  turned into `[a-z]` from that text, or the parser made to keep the ranges.
  Classes made of others, such as `<+alpha - [x]>`, may be best as comments.
- **Some names need changing.** A proto's variant, `period:sym<hour>`, isn't a
  name in the W3C's EBNF.

## The plan

**What:** `EBNF`, which returns a grammar's rules in the W3C's EBNF.

**Why:** a grammar is reviewed by people who don't read Raku, and drawn by
tools that don't either. EBNF is what both read.

**Steps:**

1. Write the printer in a file of its own, `ebnf.go`, as a walk over the
   rules. The matcher isn't touched.
2. Ask a class about every character to find its ranges, rather than have the
   parser keep them: it works for any class, however it was written, `Class`'s
   included.
3. Write the W3C's notation as a grammar, and parse with it what's printed for
   every grammar in the tests, checking that every name used is defined.
4. Turn what's printed back into a matcher, and check that it takes every text
   the grammar does, where no comment says otherwise. Plant bugs in the
   printer to show that the comparison notices.
5. Add a recipe to the guide, a section to the reference, and lines to the
   README and the CHANGELOG.

**Done when:** every grammar in the tests prints, a program that reads the
notation accepts what's printed, nothing a rule holds is left out without a
comment, and the guide and reference cover it.

## What happened

`EBNF` prints a grammar as the plan said, in `ebnf.go`. The matcher wasn't
touched.

**Against Done when:**

- **Every grammar in the tests prints.** `Compile` was made, for one run, to
  print every grammar the tests compile and read the result back. Of 1,013,
  1,010 were read. Two failed only because their tests lower `StepLimit`,
  which stopped the reading. The other had no rules, which the reader refused
  and now takes.
- **A program that reads the notation accepts it, but that program is ours.**
  The tests have a grammar of the W3C's notation, written in grammar, and
  check that every name used is defined, once. RR itself hasn't been run on
  what's printed, as it isn't installed here.
- **Nothing is left out without a comment.** What's printed is turned back
  into a matcher, which must allow every text that the Raku cases' grammars
  match: 480 texts. 102 of the grammars have a comment that stands for text,
  such as a backreference, so they're only read, not compared. For 37 regexes,
  it must also allow no others, of the 1,365 texts of up to five of four
  characters.
- **The guide has a recipe and the reference a section.**

**Found on the way:**

- The comparison first missed five of nine planted bugs, as it skipped nearly every
  text with a "£" in it, and the Raku cases have few of the shapes that went
  wrong. The 37 regexes were added for that, and all nine are caught.
- In a set, a letter after a character's number is read as part of it, as in
  `[#x2DA-Z]`, so the numbers go last. The Raku cases found this.
- `FuzzEBNF`, a new fuzz target, found two more: a rule called `T'A`, which
  isn't a name in EBNF, and a `/*/` in a comment, which ended it early. It
  then ran for 50 seconds, about 550,000 grammars, and found nothing.

**Changes from the plan:** none in the design. Finding a class's ranges means
asking about 1.1 million characters, so those of `\d`, `\w` and the like are
kept once found, which took the comparison from 5.7 seconds to 1.3.

**Left:** drawing the diagrams, which stays a gap in the reference.
