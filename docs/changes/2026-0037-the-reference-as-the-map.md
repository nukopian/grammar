# 2026-0037. The reference as the map

**Status:** open

**Decisions:** D1 open: the reference's register. D2 open: one item or
two. D3 open: where the history of speed goes. D4 open: how the
differences from Raku are tested. D5 open: which code blocks stay.

**Origin:** roadmap 2026-0037, following the guide's rewrite
([record](2026-0033-a-tested-tour.md))

## Decisions

- [ ] **D1.** What register is the reference in? This is open questions
  1 and 2 in the practice's [VOICE.md][voice], for references in
  general, so the answer goes there too. Recommended: the present tense,
  contractions as free as in the guide, and "you" for what the reader
  does or chooses ("write a `regex`, if you need it to backtrack"), with
  the feature as the subject for what it does ("a `token` never gives
  anything back"). The reference mostly reads so already, and a reader
  moving between it and the guide would notice a change of voice. The
  other choice is the essay's register: no "you", few contractions.
- [ ] **D2.** Is it one item or two? The roadmap says to split it if the
  plan is bigger than L, and it is: the reference is about 17,800 words.
  Recommended: two, each with a new id, and 2026-0037 retired. First the
  tests, M (3): every code block run, the differences run in both
  languages, coverage checked both ways, with not-yet lists. Then the
  rewrite, L (5), which depends on it and empties the lists section by
  section, as the guide's layers did.
- [ ] **D3.** Where does the history of speed go? The Speed section is
  about 1,900 words, most of it on how each fast path was made, what it
  measured before and after, and which test checks it. Someone using
  grammar needs what makes a grammar fast or slow, and the figures now.
  Recommended: keep those, and move the rest, with "Where things are"
  from the gaps, to [MAINTAINING.md](../MAINTAINING.md), as they're for
  whoever changes the matcher. The gaps stay, with the numbers of ideas
  that were reverted.
- [ ] **D4.** How are the differences from Raku tested? The roadmap says
  each row links to its case in `rakuCases`, but those cases must match
  Raku, so a difference can't be one. Recommended: a table of its own,
  `rakuDifferences`, with a case for each row that can be shown: what
  Raku gives, what grammar gives, and both run, so that a row fails when
  either side changes. A row that can't be shown says why, such as the
  repeats on which Raku loops for ever. The rows that only add to Raku,
  such as `CheckPath`, move to a short list of additions, each linked to
  its recipe.
- [ ] **D5.** Which code blocks stay? Of the 19 Go blocks, some repeat a
  recipe in the guide, and some show an edge no recipe does.
  Recommended: link to the recipe for the first, and make the second
  short Example functions in `example_reference_test.go`, checked by
  `docref.CheckRecipes`, each with its whole program folded away, as in
  the guide. `docref` then needs no change, and stays the same as
  scalar's.

[voice]: https://github.com/nukopian/claude-practice/blob/main/VOICE.md

## What's known

Found on 2026-12-27, reading the reference against the tests:

- It names two examples that went with the old documents:
  `ExampleTrace_failure`, under Trace, and "the `StepLimitError`
  example", under Runaway matches. Every other test, benchmark and
  fuzz target it names exists.
- It names programs a reader can't place: `titleeval`, `payeval`,
  `grammarrules` and `grammarsections`.
- The guide, the README, the roadmap and five change records link to
  twelve of its headings. Those anchors stay, or their links change in
  the same commit.
