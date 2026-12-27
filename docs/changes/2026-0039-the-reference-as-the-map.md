# 2026-0039 and 2026-0040. The reference as the map

This record carries two roadmap items, split from one: 2026-0039, the
tests that check the reference, and 2026-0040, its rewrite, section by
section. 2026-0040 has no record of its own.

**Status:** shipped in v0.7.0, 2026-0039 and 2026-0040 both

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

**What's known,** found on 2026-12-27, reading the reference against the
tests:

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

## What happened

### 2026-0039: the tests, 2026-12-27

- **Outcome:** done, against its Done when. `example_reference_test.go`
  has eleven examples, made from the reference's code blocks, and the
  other blocks are links to the guide's recipes.
  `TestReferenceExamples` keeps them in step, `TestReferenceMatchesRaku`
  runs their grammars in Raku, but for those whose word lists go beyond
  Raku's, and `TestReferenceCodeRuns` fails for a block that isn't an
  example, and runs or checks the two shell commands.
- **The differences:** 14 rows, 11 of them run in both languages. The
  three that aren't run in Raku are `Caps`'s order, which changes from
  run to run there, repeats of nothing, which loop for ever, and
  `Trace`, as `Grammar::Tracer` isn't part of Rakudo. Every row that was
  run proved true as written.
- **A row that was no difference:** `<alias=name>` captures under both
  names in Raku too, as the row itself said. It's in "What you might
  assume" now.
- **Coverage at this point,** before the rewrite: every piece of syntax
  has a place in the reference. The new tests found eleven exported names
  with none (`Grammar.Name`, `IsRole`, `New`, the types and so on), and
  eleven sections that link to no recipe. They went on
  `referenceNamesNotYet` and `referenceLinksNotYet`, and 2026-0040, below,
  gave each its place: both lists are now empty.
- **More than the plan:** `TestReferenceResolves` checks that every test
  the reference names exists, as well as every link, since two examples
  it named had gone unnoticed. Both are now links to the guide or gone.
- **Each check was shown to notice a difference,** with a fault planted
  in a copy of the repository: an output, an untested block, a Raku sub
  that differed from its Go, either side of a difference, a row with no
  case, a name, a piece of syntax and a link removed, a dead link, a
  test that doesn't exist, and a name on a not-yet list that has a
  place.
- **What's left:** "What you might assume" says each of its rows
  behaves the same in Raku, and nothing checks that. It's for 2026-0040.

### 2026-0040: "Writing a grammar", 2026-12-27

- **The section is rewritten,** in D1's register, each part opening with
  what it is before the tables. The one long table of what goes inside a
  rule is now seven, by what the pieces do, each linked to its recipes.
  Unicode properties and conjunctions, which sat under "Calling rules
  and capturing", are with them. "Grammars built in Go" is new, and
  gives `New`, `Node`, `Quant`, `Name` and `IsRole` a place.
- **Its claims were checked in Raku first:** 32 new cases in `rakuCases`
  cover what the section says of each piece. All matched.
- **Two differences found that weren't listed,** by checking claims the
  draft made: a line ends only at `\n` here, where Raku takes `\r\n` and
  the rest, so `$$` doesn't match before a Windows line ending; and a
  character class can't hold a rule of the grammar's own. Both are rows
  now, with cases in `rakuDifferences`. Whether to close either is
  Iain's to decide. The line endings became idea 2026-0041, the same day.
- **Coverage at this point:** five names have no place, and six sections link to no
  recipe.

### 2026-0040: "Word lists" and "Pattern lists", the same day

- **Both are rewritten.** "Word lists" was one run of bold paragraphs,
  and is now parts with headings of their own: canonical values, adding
  phrases, options, reading a list back and changing one. Two new
  examples show when a rule gets a list's value, and what each option
  changes, with it and without.
- **A claim that wasn't true:** the reference said the cost of
  `JoinedSpacing` was within noise. Measured again, five runs each,
  finding a phrase in a sentence took 1.86 µs with it and 1.67 µs
  without, by the medians, with 18 allocations against 16. It says so
  now.
- **Coverage at this point:** one name, `Option`, has no place, and six sections
  link to no recipe.

### 2026-0040: "Roles" and "The match", the same day

- **Both are rewritten,** "The match" starting with what a match is, for
  someone who doesn't know scalar, and with reading text and captures in
  order now ahead of `CheckPath`. Three new examples show what a match
  holds, parents that share a parent, and an accented letter typed two
  ways. Three cases more in `rakuCases` check what "Roles" says.
- **Another difference that wasn't listed:** a capture can't be called
  `from`, `to` or `made`, which Raku allows. It's a row now, with a case.
- **The section on accented letters links to no recipe,** as the guide
  has none and it's how text is read, not a feature to use. It's in
  `noRecipe`, which says so, and its example is in the reference.
- **The draft was wrong twice,** and probing caught it: that a role
  can't be parsed with, and that a capture inside a longer one comes
  after it from `Caps`.
- **Coverage at this point:** `Option` has no place, and "Mistakes in grammars"
  links to no recipe.

### 2026-0040: "Parsing", the same day

- **Rewritten,** with a part of its own for options, which gives `Option`
  a place, the last exported name without one.
- **Speed is split, as D3 says.** The reference keeps what makes a
  grammar fast or slow, as seven things to do or expect, with a table of
  figures. How each speed-up was made, word for word, is now
  MAINTAINING.md's "How the matcher is fast", beside "Where things are".
  `TestReferenceResolves` checks that document too, as it names most of
  the tests.
- **The figures were measured again.** The old section set a search with
  skipping, 28 µs, against one without, 1.6 ms, but the second was from
  before the matcher was made faster. With skipping turned off today,
  it's 194 µs, against 26 µs with it: about seven times, not nearly
  sixty.
- **The error naming a reserved capture** changed from run to run, found
  writing "The match". It's fixed, with a test that failed first.
- **Coverage at this point:** every name has a place, and "Mistakes in grammars"
  links to no recipe.

### 2026-0040: "Errors", the same day

- **Rewritten,** opening with which call answers which question, with
  `ParseError`'s fields and the two limits in tables, and three new
  tested examples: a bracket never closed, which attempt a search
  reports, and what `Compile` says of five mistakes. How much stack a
  level takes is now MAINTAINING.md's "The depth limit", as D3 did for
  speed.
- **Two claims were wrong.** The old section said a failed lookaround
  isn't reported: it is, as what it looked for, and only what's inside
  is left out. And the default `StepLimit` was said to be about a
  second's work, from before the matcher was made faster: four runaway
  grammars took 0.32 to 0.69 s on an Apple M2. The guide and the code's
  comments said so too, and now say about half a second. The comments
  also left out that `FindErr` and `FindAllErr` return a limit's error.
- **A gap found:** a missing space isn't reported, so "upto 5" against
  `rule TOP { up to <n> }` gives only "expected something else", at
  column 1. It went into the reference's gaps, and was fixed the same
  day, with Iain's agreement: it's now "expected space", at column 3. No
  other report in the tests changed.
- **Coverage at this point:** every name and piece of syntax has a place, and every
  feature's section links to a recipe: the not-yet lists are empty. What's
  left is a lighter pass over the opening table, the differences, the
  tests and the gaps.

### 2026-0040: the last pass, the same day

- **Outcome:** done, against its Done when. The not-yet lists are empty,
  and every section is in D1's register.
- **"What you might assume" is tested.** It said each row behaves the
  same in Raku, and nothing checked. `TestAssumptionsMatchRaku` does now,
  with 34 claims from its ten rows, in both languages. All were true. A
  fault planted on Raku's side was noticed.
- **"Testing against Raku"** is a table of which test runs what. **The
  gaps** have what's about speed in a table of its own, and no longer name
  programs a reader can't place, or an idea dropped since. The numbers of
  what was tried and reverted stay, as D3 says.
- **CI timed out** on the commit for "Parsing", at `go test`'s ten
  minutes. Four tests run every Raku case's grammar on every case's text,
  so the cases added for this rewrite cost more than their number: the
  race run had crept from about six minutes. CI now runs those four
  beside the rest, each in its own process, with nothing left out. Here,
  that took three minutes.

[voice]: https://github.com/nukopian/claude-practice/blob/main/VOICE.md
