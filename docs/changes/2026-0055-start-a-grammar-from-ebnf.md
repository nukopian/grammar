# 2026-0055. Start a grammar from EBNF

**Status:** shipped in v0.11.0

**Decisions:** D1 settled: it writes source to edit, not a grammar. D2
settled: `FromEBNF(name, ebnf string) (string, error)`. D3 settled: the W3C's
EBNF, with room for others. D4 settled: every rule is a `regex`. D5 settled:
direct left recursion is rewritten. D6 settled: what can't be carried over is
a comment where it comes, and never dropped.

**Origin:** roadmap 2026-0055

**Started:** 2026-12-29

**Finished:** 2026-12-29

## Decisions

Iain asked on 2026-12-29 for sensible starting positions, that don't stop it
growing beyond the W3C's EBNF later. All six were settled that day.

- [x] **D1.** What does it give? The source of a grammar, in Raku's syntax, as
  text. EBNF leaves out what a grammar needs decided, such as where spaces
  may go, so the result has to be edited, and a `*Grammar` can't be. The
  source also shows someone who knows EBNF how grammar writes the same thing.
  `Compile` takes it from there.
- [x] **D2.** What is it called? `FromEBNF(name, ebnf string) (string, error)`,
  beside the method `EBNF`. The name is the grammar's, which EBNF has no place
  for. Options can be added after these later without breaking a call, for
  another notation or for `token`s rather than `regex`es.
- [x] **D3.** Which EBNF? The W3C's, as `EBNF` prints it and as the
  specifications of XML and XPath have it, with their rule numbers and
  `[VC: …]` notes. The others, such as ISO's and the RFCs' ABNF, write the same
  few things in other ways. So reading and writing are kept apart, with a
  small tree between them that no notation owns: another notation is another
  reader. An option would choose it, and the W3C's would stay the default.
- [x] **D4.** Is each rule a `token`, a `rule` or a `regex`? A `regex`, as it
  tries every way of matching, which is what EBNF means. A `token` never goes
  back, so `[a-z]* "a"` as one matches nothing, with no error to say so. A
  `regex` can be slow, and the source's first lines say when to change it to
  a `token` or a `rule`.
- [x] **D5.** What of left recursion, `sum ::= sum "+" n | n`, which grammar
  refuses? A rule that starts with itself is rewritten as a repeat, which
  allows the same texts, with a comment. One that gets back to itself through
  another rule is left, and `Compile` names it.
- [x] **D6.** What of the rest?
  - Names grammar can't have, such as `xml.name`, `a-1` or `from`, are changed,
    with a comment.
  - A name that's used and not defined is listed at the top. `Compile` refuses
    it, unless it's one of Raku's own, such as `digit`.
  - The first rule is where a parse starts, so `TOP` calls it.
  - `a - b`, any `a` that isn't a `b`, is a lookahead where both are one
    character long, and exact. Otherwise it's `a`, with a comment that says
    what to leave out.
  - Comments are kept, above the rule they were in.

## What is known

Found on 2026-12-29, before any plan:

- **The tests have most of a reader.** `ebnf_test.go` reads what `EBNF`
  prints, with a grammar of the notation, and builds a matcher from it. It
  refuses what `EBNF` never prints, such as `a - b`.
- **grammar's syntax has no `\x[41]`,** a character by its number, outside
  double quotes. Raku has it in a rule and in a character class, and EBNF's
  sets are full of them: `[#x10000-#xEFFFF]`. Left as the characters
  themselves, such a set can't be read.

## The plan

**What:** `FromEBNF`, which turns rules in the W3C's EBNF into a grammar's
source.

**Why:** a format's specification often gives its grammar in EBNF, and someone
who knows EBNF can start from that rather than from a blank page.

**Steps:**

1. Take `\x41` and `\x[41]` in a rule and in a class, as Raku does, in a commit
   of its own.
2. Write the reader, itself a grammar, which gives a tree, and the writer,
   which makes source of a tree and knows nothing of the notation.
3. Check it both ways round: what `EBNF` prints for a regex, read back, must
   match the same texts. Do the same with rules from XML's specification, and
   compile and run some of the source in Raku.
4. Fuzz it: it never panics, and what it writes compiles, unless a rule isn't
   defined or is left-recursive.
5. Add a recipe to the guide, a section to the reference, and lines to the
   README and the CHANGELOG.

**Done when:** rules copied from XML's specification become a grammar that
matches what they should, `EBNF`'s output reads back, nothing in the EBNF is
dropped without a comment, and the guide and reference cover it.

## What happened

`FromEBNF` is in `fromebnf.go`: a reader for the W3C's notation, a small tree,
and a writer that knows nothing of the notation. `\x41` and `\x[41]` went in
first, in 358d1d8.

**Against Done when:**

- **Rules copied from XML's specification** become a grammar that compiles as
  it's written: 18 rules, for an element and what's in it. It takes and refuses
  the 14 texts it should.
- **`EBNF`'s output reads back.** For 37 regexes, the grammar made from it
  matches the same of 1,365 short texts as the regex did. What's printed for
  each Raku case's grammar compiles, but for those that start with a variable,
  which is a comment in the EBNF, and so are then left-recursive.
- **Nothing is dropped without a comment,** but for the rules' numbers. A
  test holds the source for a grammar with every kind of change in it.
- **Raku runs the source too:** XML's, the names' and nine of the regexes' are
  among the Raku cases.

**Found on the way:**

- **`EBNF` could print a range that ends at a surrogate,** `#xDFFF`, which isn't
  a character, and printed the rule for `.` twice. `FromEBNF` refused the
  first. Both are fixed.
- **grammar drops the empty match of a limited repeat,** such as `<a>?` where
  `a` matches no text, and Raku keeps it. Raku's run of XML's grammar found
  it. It changes what a match holds, so it wasn't changed here. It was fixed
  later the same day, and the Raku case for XML now has it.
- **A `[VC: …]` note on a line of its own** was first given to the rule after
  it, as a comment there is.

- **A test of failure reports assumed too much.** The new Raku cases gave
  `TestTrackLateChangesNothing` a text on which tracking failures throughout
  calls an action for a branch `Parse` never tries. `ParseErr` calls as many as
  `Parse` does, which the test now checks.

Nine planted bugs are each caught. `FuzzFromEBNF` ran twice, for 40 and 30
seconds, about 680,000 texts, and found nothing.

**Changes from the plan:** none.

**Left:** other notations, which are now a gap in the reference, with what each
would take.
