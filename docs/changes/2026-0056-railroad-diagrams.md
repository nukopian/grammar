# 2026-0056. Railroad diagrams

**Status:** open

**Decisions:** D1 settled: two methods, `DiagramText` and `DiagramSVG`. D2 settled: the
rules that `EBNF` prints. D3 settled: a box of its own kind for the
parts that EBNF can't say. D4 open: how wide a diagram can be. D5 open:
whether text and SVG are done together.

**Origin:** roadmap 2026-0056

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
- [ ] **D4.** How wide can a diagram be? Recommended: 80 characters, with an option to change
  it. A longer rule carries on along a second track below the first.
- [ ] **D5.** Are text and SVG done together? Recommended: yes, as one item, text first. If the
  SVG turns out to be a lot of work, it becomes an item of its own.
