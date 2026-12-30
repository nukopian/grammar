# 2026-0059. A design page that can't go out of date

**Status:** shipped in v0.12.0

**Decisions:** D1 settled: three kinds of statement, each with what keeps it
true. D2 settled: a page of its own, `docs/DESIGN.md`. D3 settled: Mermaid,
drawn from the code. D4 settled: Raku decides, but it can be wrong.

**Origin:** roadmap 2026-0059

**Started:** 2026-12-29, from dc5341b

**Finished:** 2026-12-29

## Decisions

Settled by Iain on 2026-12-29, but for D2, which followed from them.

- [x] **D1.** What may the page say? Only what something keeps true: a fact,
  which is written from the code; a rule, which a test holds the code to, with
  today's exceptions in a list that only shrinks; and a decision, dated, with
  why, which is changed on the page when we change our minds. Anything else
  is left out, as a design page that's wrong is worse than none.
- [x] **D2.** Where does it go? In a page of its own. MAINTAINING says how
  the matcher works, for someone about to change it, after branches and
  commits, and names 8 of the 24 source files.
- [x] **D3.** What are the diagrams made with? Mermaid, which is plain text
  and which GitHub draws. One that shows the code's structure is written from
  the code by the test, as the guide's recipes are, and never by hand.
- [x] **D4.** Is Raku always right? No. It decides how a pattern matches, but
  where we judge that it's wrong, grammar may differ, on purpose. Each such
  case has to be easy to find, with what each does, when it matters and why.

## The plan

**Serves:** design

**What:** `docs/DESIGN.md`, with grammar's parts and what belongs in each, a
diagram of what depends on what, the same by file, the rules about that, and
the decisions that are already in force.

**Why:** the tests say the code does what was written, and the guide and the
reference that it does what was promised. Nothing says what the parts are
meant to be, so nothing can be held against it, or changed when we change our
minds. An outsider can learn to use grammar, but has to read the code to learn
how it's put together.

**What's known:** the package is 24 source files in one folder. By which file
names something that another declares, 17 of them form one group, where each
depends on all the others, directly or not. Go allows that, so nothing has
ever complained.

**Steps:**

1. A test that works out what each file uses from the code, with `go/types`,
   and writes the diagram and the table with `-update`.
2. The page, with each source file in exactly one part.
3. A rule that the group of 17 can lose files and never gain one.
4. The decisions, each naming the tests that hold it, which have to exist.
5. A planted bug for each check, to show that it would notice.
6. The page's place in the README, CLAUDE.md, MAINTAINING and the wash-up.

**Done when:** the page is there, each check has been seen to fail when it
should, and a change to the code's structure can't pass the tests without the
page changing too.

## What happened

- **Outcome:** done as planned. `docs/DESIGN.md` has eight parts, a diagram and
  a table of files written from the code, two rules and four decisions.
  `TestDesignChecksNotice` keeps the planted bugs: a file that joins the tangle
  or leaves it, a new use of one file by another, a switch no test turns off, a
  file in no part or in two, and a decision with no date, or held by a test that
  doesn't exist.
- **Changes from the plan:** the speed switches were added, as a table and a
  rule, and so was a list of where the differences from Raku are with what
  Rakudo 2025.11 does, taken from the reference, so that D4's exceptions are
  easy to find. The page also says where the evidence is, for a reviewer from
  outside, and links to each wash-up's record. Iain asked for that while it was
  being built.
- **Found on the way:** `startsTable`, one of ten speed switches, was never
  turned off by a test, though its comment said that it was. What it guards is
  tested another way, by `TestStartsTableChangesNothing`, so the switch was
  taken out. No result changes.
- **Not covered:** whether a part's description is a good one, and whether what's
  in a part belongs there. A test knows only that each file is in one. Nor does
  a test see a use that goes through an interface or a function value: it counts
  against the file that declares the type.
- **What's left:** 2026-0060, a parse and the main concepts, drawn.
