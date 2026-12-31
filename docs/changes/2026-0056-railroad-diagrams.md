# 2026-0056. Railroad diagrams

**Status:** in progress

**Decisions:** D1 settled: two methods, `DiagramText` and `DiagramSVG`. D2 settled: the
rules that `EBNF` prints. D3 settled: a box of its own kind for the
parts that EBNF can't say. D4 settled: text is 80 characters wide, with an option to change
it. D5 settled: text and SVG are done together, text first. D6 settled: SVG has the same
width and option as text.

**Origin:** roadmap 2026-0056

**Started:** 2026-12-31, on the branch `experiment/2026-0056-railroad-diagrams`

## Background

A railroad diagram draws a rule of a grammar as a track. You follow it from left to right:
each fork is a choice, and a loop back is a repeat. Many language specifications use them, as
they can be read without learning a notation.

grammar can already print its rules as EBNF, the notation that the W3C's specifications use,
with its `EBNF` method. A separate tool, RR, turns that into diagrams. With this change
grammar would draw them itself, with no other software to install.

## Decisions

- [x] **D1.** What does a program call? Two methods beside `EBNF`, on 2026-12-31:
  `DiagramText`, which draws with characters, for a terminal or a comment, and `DiagramSVG`,
  which draws a picture for a web page. Each gives a string. Claude had recommended `Diagram`
  for the first, and Iain chose `DiagramText`.
- [x] **D2.** What is drawn? The same rules that `EBNF` prints, in the same order, with one
  diagram for each, on 2026-12-31, as recommended, so that the two never disagree.
- [x] **D3.** What about the parts that EBNF can't say, such as a lookbehind or a code
  assertion? A box of its own kind, holding the part as it's written in the grammar, on
  2026-12-31, as recommended, so that nothing is left out quietly.
- [x] **D4.** How wide can a text diagram be? 80 characters, with an option to change it, on
  2026-12-31, as recommended. A longer rule carries on along a second track below the first.
- [x] **D5.** Are text and SVG done together? Yes, as one item, text first, on 2026-12-31, as
  recommended. If the SVG turns out to be a lot of work, it becomes an item of its own.
- [x] **D6.** How wide can an SVG diagram be? As wide as text: the same option, counted in
  characters, and the same 80 to start with, on 2026-12-31, as recommended. Iain asked this
  when settling D4. Both kinds then wrap a rule in the same place. 80 characters is about 700 pixels, which fits the text column of
  most web pages, and the picture shrinks to fit a narrower one. The other way was a width in
  pixels for SVG alone, which would have needed a second option, and could have wrapped a rule differently
  from its text.

## The plan

**Serves:** learning, handing on

**What:** two methods of a grammar, `DiagramText` and `DiagramSVG`, that draw each rule that
`EBNF` prints as a railroad diagram, with an option for how wide a diagram may be.

**Why:** a diagram can be read by someone who knows neither Raku nor EBNF. Drawing one today
needs a separate tool.

**Steps:**

1. Have `EBNF`'s printer mark which of its comments are a part of the grammar that EBNF can't
   say, such as `<!before \d>`, and which only explain, such as "in any case". The first kind
   goes in a box on the track, and the second beside the rule's name. What `EBNF` prints stays
   the same.
2. Read the printed EBNF back into a tree. `FromEBNF` has a reader, but it doesn't keep where a
   comment was, so this needs a small one of its own.
3. Lay the tree out on a grid of characters, wrapping a sequence that's too wide for its line.
   Draw the grid as text, and show Iain the look of it before going on.
4. Draw the same grid as SVG.
5. Test that every rule of every Raku test case can be drawn both ways, within the width unless
   a single part is wider than that by itself, and that following a diagram's track gives
   back the rule it was drawn from. Plant bugs to show that the tests notice.
6. Add a recipe to the guide, and a section to the reference, and say so in the CHANGELOG, the
   README and DESIGN.md.

**Done when:**

- every rule of the guide's pay grammar and of the Raku test cases can be drawn both ways;
- a rule that's too long wraps, within the width that was asked for;
- every part of a rule is in its diagram, those that EBNF can't say included;
- `EBNF` prints what it did;
- the guide has a recipe with a diagram that a test checks.
