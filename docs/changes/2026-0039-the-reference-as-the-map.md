# 2026-0039. The reference as the map

**Status:** in progress

**Decisions:** D1 settled: "you", present tense, contractions as in the
guide. D2 settled: two items, the tests, then the rewrite. D3 settled:
the history of speed moves to MAINTAINING.md. D4 settled: a table of
differences, run in both languages. D5 settled: a link where the guide
has a recipe, a tested example where it doesn't.

**Origin:** roadmap 2026-0037, following the guide's rewrite
([record](2026-0033-a-tested-tour.md)). It was split, as D2 says, into
2026-0039, the tests, and 2026-0040, the rewrite, and retired. This
record carries both.

**Started:** 2026-12-27, on `develop`, from cd59280

## Decisions

All settled on 2026-12-27, each as recommended.

- [x] **D1.** What register is the reference in? This is open questions
  1 and 2, as they then were, in the practice's [VOICE.md][voice], for references in
  general, so the answer goes there too. Settled: the present tense,
  contractions as free as in the guide, and "you" for what the reader
  does or chooses ("write a `regex`, if you need it to backtrack"), with
  the feature as the subject for what it does ("a `token` never gives
  anything back"). The reference mostly reads so already, and a reader
  moving between it and the guide would notice a change of voice. The
  other choice is the essay's register: no "you", few contractions.
- [x] **D2.** Is it one item or two? The roadmap says to split it if the
  plan is bigger than L, and it is: the reference is about 17,800 words.
  Settled: two, each with a new id, and 2026-0037 retired. First the
  tests, M (3): every code block run, the differences run in both
  languages, coverage checked both ways, with not-yet lists. Then the
  rewrite, L (5), which depends on it and empties the lists section by
  section, as the guide's layers did.
- [x] **D3.** Where does the history of speed go? The Speed section is
  about 1,900 words, most of it on how each fast path was made, what it
  measured before and after, and which test checks it. Someone using
  grammar needs what makes a grammar fast or slow, and the figures now.
  Settled: keep those, and move the rest, with "Where things are"
  from the gaps, to [MAINTAINING.md](../MAINTAINING.md), as they're for
  whoever changes the matcher. The gaps stay, with the numbers of ideas
  that were reverted.
- [x] **D4.** How are the differences from Raku tested? The roadmap says
  each row links to its case in `rakuCases`, but those cases must match
  Raku, so a difference can't be one. Settled: a table of its own,
  `rakuDifferences`, with a case for each row that can be shown: what
  Raku gives, what grammar gives, and both run, so that a row fails when
  either side changes. A row that can't be shown says why, such as the
  repeats on which Raku loops for ever. The rows that only add to Raku,
  such as `CheckPath`, move to a short list of additions, each linked to
  its recipe.
- [x] **D5.** Which code blocks stay? Of the 19 Go blocks, some repeat a
  recipe in the guide, and some show an edge no recipe does.
  Settled: link to the recipe for the first, and make the second
  short Example functions in `example_reference_test.go`, checked by
  `docref.CheckRecipes`, each with its whole program folded away, as in
  the guide. `docref` then needs no change, and stays the same as
  scalar's.

## The plan

**Serves:** learning

**Why:** the reference was written beside the old how-to, the examples
and the phrasebook. With the guide in their place, and every one of its
examples run, the reference is the one document whose code isn't
checked, and it repeats what the guide now shows.

**What's known,** found on 2026-12-27, reading the reference against the tests:

- It names two examples that went with the old documents:
  `ExampleTrace_failure`, under Trace, and "the `StepLimitError`
  example", under Runaway matches. Every other test, benchmark and
  fuzz target it names exists.
- It names programs a reader can't place: `titleeval`, `payeval`,
  `grammarrules` and `grammarsections`.
- The guide, the README, the roadmap and five change records link to
  twelve of its headings. Those anchors stay, or their links change in
  the same commit.

**Steps for 2026-0039, the tests:**

1. Each code block becomes a link to the guide's recipe, or an Example
   function in `example_reference_test.go`, checked by
   `docref.CheckRecipes`, its grammars run in Raku as the guide's are. A
   test fails for a block that's neither.
2. `rakuDifferences`: a case for each row of "Differences from Raku",
   run in both languages. The rows that only add to Raku move to a list
   of additions, each linked to its recipe.
3. Coverage: every exported name and every entry in `syntaxFeatures`
   has a place in the reference, and each feature's section links to a
   recipe, with not-yet lists for what doesn't. Every link in the
   reference to a heading resolves.

**Done when,** for 2026-0039, every code block in the reference runs as
a test, each difference is shown in both languages or says why it can't
be, coverage is checked with not-yet lists that only shrink, and each
check has been shown to notice a planted fault.

**Steps for 2026-0040, the rewrite:** section by section, in D1's
register, each opening with a sentence a newcomer can follow; the
history of speed moved, as D3 says; the not-yet lists emptied.

**Done when,** for 2026-0040, the not-yet lists are empty, each term is
explained where it's first used or linked to where the guide explains
it, and nothing the reference says is only in its old form.

[voice]: https://github.com/nukopian/claude-practice/blob/main/VOICE.md
