# 2026-0033. A tested tour: one guide in place of the how-to, the examples and the phrasebook

**Status:** shipped in v0.6.0

**Decisions:** D1 settled: the tour runs from the Markdown, recipes are
Example functions. D2 settled: recipes replace the per-function
examples. D3 settled: a list in the test enforces syntax coverage. D4
settled: Raku beside the tour and recipes; plain Go only in "A regex or
a grammar?". D5 settled: nine layers, pay as the tour's thread. D6
settled: "you", present tense, contractions. D7 settled: scalar waits.
D8 settled: one layer a session, old documents retired last. D9
settled: building grammars in Go goes in layer 5.

**Origin:** roadmap 2026-0033, which carries this record for the
guide's four items: 2026-0033, 2026-0034, 2026-0035 and 2026-0036. The
reference's rewrite, roadmap 2026-0037, follows them.

**Started:** 2026-12-13, on `develop`, from a066925

## Decisions

All settled on 2026-12-13, in discussion.

- [x] **D1.** How is each recipe tied to a test? Both ways, each where
  it suits. The tour builds one grammar step by step, so it runs from
  the Markdown: each step shows the whole grammar, the Go around it is
  shown once, and an output block follows each step. A test reads the
  steps in order, runs each grammar through that Go, and compares the
  output; `-update` fills the output blocks in. The standalone recipes
  are Go `Example` functions, and `docref` checks that each code block
  in the guide matches its function, as it checks
  EXAMPLES.md (since retired) now. Why: a tour that builds step by step
  can't be split into Example functions, which each stand alone, without
  hiding the earlier steps from the reader; standalone recipes gain from
  being Examples, which `go test` runs and pkg.go.dev shows.
- [x] **D2.** What happens to the 109 per-function examples? The recipes
  replace them, each named for the function it's filed under, such as
  `ExampleGrammar_FindAll_pay`, with its heading in the guide matching.
  `TestEveryFeatureHasExample` becomes "every exported name is called
  in some recipe", a stronger promise than "every name has an example
  named for it". Why: EXAMPLES.md's 11,000 words exist to show every
  function off, and recipes do that better; a function no sensible
  recipe uses is worth questioning. The change to `docref` is copied to
  scalar's, which must stay identical.
- [x] **D3.** Is the grammar syntax's coverage enforced, as well as the
  Go API's? Yes: a list in the test, one entry per syntax feature, each
  with a name and a pattern that finds it in a grammar (`<?after` for
  lookbehind, say). The test scans every tour step's and recipe's
  grammar, and fails for a feature that none shows, unless it's on a
  skip list. Its first draft comes from the reference's headings. Why:
  the guide is to act as a guarantor that grammar works as described,
  so that a reader's time is safe to spend; a feature it doesn't show is
  a feature it can't vouch for. The same list can check the reference's
  coverage when it's rewritten (roadmap 2026-0037).
- [x] **D4.** What becomes of the phrasebook's Raku and plain Go
  columns? Raku stays, and grows: the tour's steps and the Raku section
  are run in Rakudo as well, as `TestMappingMatchesRaku` runs the
  phrasebook now, and the section links each difference to the
  reference's "Differences from Raku". Plain Go appears only in "A regex
  or a grammar?", which keeps the phrasebook's most telling plain Go
  versions, tested, and the rest go. Why: checking against Raku is what
  lets the guide promise Raku's grammar language, faithfully; plain Go
  beside every row was a third version of each task to keep, and says
  most where the question is whether a grammar is worth it.
- [x] **D5.** How is the guide laid out? In layers, from someone new to
  grammars to someone who knows Raku:
  0. Why a grammar: a posting, the result, and the promise that every
     example in the guide is tested.
  1. The tour: one grammar built step by step on pay, from a number to
     the full result, checked against Raku at each step.
  2. Building blocks: standalone recipes for the syntax.
  3. Getting values out: actions, and scalar's `At`, `Or` and `To` into
     typed Go.
  4. Real postings: hours, titles, sections and shared rules.
  5. When it won't match: failures, traces and error messages.
  6. Speed and limits.
  7. Coming from Raku: the parallels, tested, with links to the
     differences.
  8. A regex or a grammar?: with plain Go, honest both ways.

  Why pay: it's grammar's home ground and visibly beyond a regex ("£30k",
  "30,000–35,000 per annum", "up to £40k plus bonus", "£15.50/hr"), so
  each step adds a shape worth adding.
- [x] **D6.** What voice? [VOICE.md][voice]'s, addressed to the reader
  as "you", in the present tense, with contractions used freely: warm,
  accessible and engaging, in plain English. Why: the guide is for
  someone learning from scratch, and should read as an invitation, not
  a specification. The reference's register is settled when it's
  rewritten.
- [x] **D7.** Does scalar follow? Not yet: once this guide has landed
  and its author is happy with it. scalar's roadmap keeps an idea
  pointing here. Only the `docref` change lands in both now, as it must.
- [x] **D8.** How is the work staged? One layer a session, each
  committed with its tests passing, as its own roadmap item's work:
  2026-0033 the harness, layer 0 and the tour; 2026-0034 layers 2 and
  3; 2026-0035 layers 4 to 6; 2026-0036 layers 7 and 8, then the old
  documents retired. The guide stays `docs/HOWTO.md`, so links to it
  keep working. Why: the work is too large for one item or one session,
  and each stage leaves the repository whole.
- [x] **D9.** Where are grammars built in Go shown? In layer 5, beside
  when a grammar won't match, settled 2026-12-13, after layer 4 left
  most of the uncovered names (`New`, `Seq`, `Lit`, `Proto`, `Sym`,
  `Does` and the rest) with no layer of their own. Why: a grammar built
  in Go is checked only when first used, unless `Check` checks it
  sooner, so building one and finding its mistakes belong together; and
  2026-0036 can't retire the examples until every name is in a recipe.

[voice]: https://github.com/nukopian/claude-practice/blob/main/VOICE.md

## The plan

**Serves:** learning

**What:** one guide, `docs/HOWTO.md`, that tours what grammar can do in
recipes that are all tested: a tour that builds a pay grammar step by
step for someone new to grammars, then standalone recipes for every
feature, then the parallels with Raku, then when to use a regex
instead. It does what EXAMPLES.md and the
phrasebook, RAKU.md, do now, and they go. The guide is the tour;
the [reference](../REFERENCE.md) is the map, and is rewritten after
(roadmap 2026-0037).

**Why:** the how-to, the examples and the phrasebook each teach part of
grammar, in three places, and only two of them are tested: the how-to's
code is compiled by hand. A single guide, every example in it run on
every push, tells a reader how to use grammar and shows that it works
as described, so their time is well spent. Recipes that cover every
feature reinforce the package's tests as well as its documents.

**What's known:**

- The how-to is 2,300 words, its code checked by hand. EXAMPLES is
  11,000 words, generated from 109 Example functions in
  `example_*_test.go` by `docref`, which `TestReference` and
  `TestEveryFeatureHasExample` check. The phrasebook is 1,400 words,
  each row run by `TestMappingMatchesRaku` in Raku, grammar and plain
  Go.
- `internal/docref` is a copy of scalar's, kept identical byte for
  byte.
- Every example has to earn its place: one a regex would do as well
  goes, or moves to "A regex or a grammar?" to make exactly that point.
  The tour opens by showing where it's going, so its early, simple
  steps read as foundations.
- A claim in the guide's prose, such as "this one is faster" or "this
  fails on X", comes with output the test checks, or stays out.

**Steps:**

1. 2026-0033: the tour's test (steps in order, run through the shown
   Go and through Rakudo, output compared, `-update` to fill in);
   `docref` checking recipe code blocks against Example functions, and
   coverage by use, copied to scalar; the syntax list, with every
   feature on the skip list. Then layer 0 and the tour.
2. 2026-0034: layers 2 and 3, taking features off the skip list.
3. 2026-0035: layers 4 to 6.
4. 2026-0036: layers 7 and 8; then, with nothing left on the skip list
   but what's been decided against, EXAMPLES.md, RAKU.md and the
   per-function examples no recipe replaced are deleted, the CLAUDE.md
   and README rules about them rewritten, and every link updated.

**Done when:** `docs/HOWTO.md` is the only guide; every exported name is
called in a recipe and every syntax feature shown, but those decided
against; every tour step, recipe and Raku comparison runs in CI;
EXAMPLES.md and RAKU.md are gone, and no link points to them.

## What happened

### 2026-0033: the harness and the pay tour, 2026-12-13

- **Outcome:** done, against its Done when. `TestTourMatchesRaku` runs
  the tour's six steps with the guide's Go, compares their output, and
  runs each in Rakudo, where every match tree, positions included,
  matched grammar's; CI requires it to pass with Raku compared.
  `docref` gained `CheckRecipes`, which keeps a recipe's code and
  output in the guide in step with its Example function, and
  `CheckCalled`, which counts an exported name covered once a recipe
  calls it; both copied to scalar. `TestEverySyntaxShown` checks 50
  pieces of syntax against the tour and the recipes. The guide opens
  with why a grammar, showing the finished result first, then the tour,
  whose last step, from text to numbers, is the first recipe,
  `ExampleTo_pay`.
- **Coverage now:** 4 of 91 exported names are called in a recipe
  (`MustCompile`, `Actions`, `Grammar.FindAll` and `To`), and 14 of the
  50 pieces of syntax are shown. The rest are on `recipesNotYet` and
  `syntaxNotYet`, for 2026-0034 to 2026-0036 to clear.
- **Changes from the plan:** the tour ends at the how-to's existing
  `Pay` grammar, rule for rule, so the recipes not yet rewritten, which
  use it, still work; the guide defines `Pay` and `PayActions` for them
  before the recipes, checked by hand like them, until they're
  rewritten. The old "Every pay figure in a posting" recipe is the
  tour's last step now, and went. The guide says plainly that the
  recipes after the tour are checked by hand for now, so its promise
  that everything runs as a test claims no more than is true.
- **The tour's Go** is `tour_test.go`'s, between `// tour:start` and
  `// tour:end`, and the test fails if the guide's copy differs, so the
  code a reader copies is the code that ran. Its `show` prints each
  capture by name, indented, leaving out positions.
- **Each check was shown to notice a difference,** with a fault planted
  and then removed: a wrong output in a step, a Raku search that
  overlapped its matches, the guide's Go differing from the test's, a
  recipe changed without the guide, and a feature shown but still on
  the skip list. Each syntax pattern is checked against a sample of its
  own, and against the others' samples, which caught the call pattern
  `<\w+>` finding the `<k>` of `$<k>`.
- **After review, the same day:** the guide never showed a whole
  program, with the grammar written into it, and took Go for granted.
  It now opens with "Your first program": setting up a module, then a
  complete program, each part explained for someone new to Go. The
  tour's Go is a whole program too, imports and all. Both are files in
  `testdata/howto/`, which `TestHowtoPrograms` runs with `go run`,
  comparing their code and output with the guide's; the tour's program
  must hold `tour_test.go`'s `run` and `show`, so the steps run with the
  code a reader copies. Its first version passed with the tour's program
  block left empty, as it looked only for a program followed by an
  output; it now fails unless every program marker has its code. The
  setup steps were followed by hand in an empty folder, against the
  published v0.5.6, and the first program ran as the guide says. Step 7
  explains its Go too: the map of actions, the functions written in
  place, the struct, `To`'s type argument and its error.
- **Found on the way:** grammar keeps an aliased capture,
  `<min=money>`, under `money` as well, as Raku does; the tour says so
  where it first shows, at step 5.

### 2026-0034: building blocks, 2026-12-13

- **Outcome so far:** layer 2 is written; layer 3, values, isn't yet,
  so 2026-0034 stays in Now. "Building blocks" has nineteen recipes,
  each a piece of syntax on a job a regex does badly. Syntax coverage
  went from 14 of 50 to 44, and the API's from 4 of 91 to 13. What's
  left of the syntax is roles, protos, several parents and `does`, for
  layer 4's shared rules, and `<?name>`.
- **Recipes run in Raku too,** which the plan didn't say:
  `TestRecipesMatchRaku` takes each recipe's grammars from its source
  and compares every match with Raku's on the texts it searches, a code
  assertion's sub written in Raku beside it. One recipe is skipped,
  saying why: its word list folds case and has canonical values, which
  Raku's arrays don't. Each grammar was tried in Raku before its
  expected output was written, as CLAUDE.md asks, and two were changed
  for what Raku showed: a postcode pattern too strict to show `**`, and
  "37.5 hours", whose pattern found "5 hours" until it allowed a
  decimal.
- **A bug found in grammar:** `#` inside a character class was read as
  a comment, so `<[+#]>`, for C#, failed to compile, and `<[ a # b ]>`
  matched only a. Raku reads it as the character. A case in
  `rakuCases` failed first; the class parser now skips only spaces.
  `FuzzCompile` ran 60 seconds after, finding nothing.
- **A weakness in the coverage check:** `CheckCalled` matched methods by
  name alone, so `g.Name()` on a Grammar counted `WordList.Name` and
  `PatternList.Name` as called. It now type-checks the examples, so a
  method counts only on its own type; copied to scalar.
- **Two syntax patterns missed what was there:** a positional capture
  needed a space after its bracket, and pattern lists' patterns weren't
  scanned. Both fixed, and each pattern still finds its sample and no
  other's.
- **Each new check was shown to notice a difference:** a `|` changed to
  `||` in Go only made `TestRecipesMatchRaku` fail.

### 2026-0034: values, the same day

- **Outcome:** done when "the two layers are written, and the features
  they show are off the skip list": both are. "Getting values out" has
  five recipes: reading a match with `At` and `Or`, actions as methods,
  `Values` and `To` into a struct, `ToAll` into a slice, and `Caps` and
  `Chunks`. Each runs in Raku too. The API's coverage went from 13 of
  91 names to 18; the syntax's stayed at 44 of 50.
- **Actions as methods need a type,** which an Example function can't
  hold, so that recipe is a file of its own, `example_actions_test.go`,
  shown whole, as pkg.go.dev shows a whole-file example. docref's
  `CheckRecipes` learned to show one, with a test; copied to scalar.
  The checks now read a list of recipe files rather than one.
- **A reader's surprise, kept in the recipe:** a capture inside a
  repeat, such as `<arrangement>` in `[ … ]+`, is a list even when it
  matched once, so `To` refuses a `string` field for it. Raku's match
  has the same shape. The recipe uses `[]string`, and says why.
- **The old recipes' `PayActions`** went from their shared setup, as no
  old recipe uses it now.

### 2026-0035: real postings, the same day

- **Layer 4 is written;** layers 5 and 6 aren't yet, so 2026-0035 stays
  in Now. "Real postings" has seven recipes: job titles, checking a
  word list, rates from a synonym store, working hours with a proto,
  cutting a description into sections, sections with their headings,
  and rules shared between grammars. Three replace the old hand-checked
  recipes on synonym stores, sections and roles; the one left, for when
  a grammar won't match, is layer 5's.
- **Every piece of syntax on the list is now shown,** 50 of 50: roles,
  `does`, several parents, protos and their variants, and `<!name>`
  came in this layer. The API's coverage went from 18 of 91 names to
  33. What's left is mostly building grammars in Go (`New`, `Seq`,
  `Lit` and the rest), which no layer in D5 covered; D9 puts it in
  layer 5.
- **The Raku check learned roles:** it reads a recipe's roles as well as
  its grammars, compiles them, and doesn't search with them. Raku ran
  the roles, `does` and `is … is` as grammar did.
- **Each word-list option in the titles recipe earns its place:** taking
  out `WholeWords` or `ExactAcronyms` changes the output, and the
  first draft, with "Java Developer" alone in the list, would have
  claimed a difference `WholeWords` didn't make. "Java" went into the
  list so it does. `LooseSpacing` turned out to be what matches
  "Front-End"; `JoinedSpacing` alone matches "frontend" but not a
  hyphen.
- **Two recipes aren't run in Raku,** saying why in the guide: the
  titles and the rates, whose lists' options and canonical values go
  beyond Raku's arrays.

### 2026-0035: failures and grammars in Go, the same day

- **Layer 5 is written,** as D9 set it: "When a grammar won't match",
  with four recipes on the tour's pay grammar (`ParseErr` and its
  fields, `FindErr` and the rest, `CheckPath`, `Trace`), and "Grammars
  built in Go", with four more (the pay grammar built with `New`,
  `Check`'s mistakes, roles, protos and `Extend`, and a table of the
  syntax in Go). They replace the last of the old hand-checked recipes,
  so every recipe in the guide is now tested. Layer 6, speed and
  limits, is left, and with it the 11 names still uncalled: the
  limits' errors, `Overlap`, `Outermost`, `Pos`, `Rule`, `Re`,
  `MapOnly`, `NewPatternList`, `PatternList.Name` and
  `WordList.AddRule`. The API's coverage went from 33 of 91 to 80.
- **Each grammar built in Go is checked against the same grammar as
  text,** in the recipe, with `Diff`, and the text is run in Raku. A
  planted difference in each showed as "false". The table's rows are
  run in Raku by a test of their own, `TestSyntaxInGoMatchesRaku`, as
  they aren't whole grammars in the source; CI requires it.
- **docref learned two things,** copied to scalar: a recipe marker may
  name a shared constant, so the guide shows `payGrammar` once, checked
  like the rest; and `CheckCalled` counts an error type's `Error` as
  called when an example names the type, as printing the error calls
  it. `TestPayGrammarIsTheTours` keeps the constant the tour's last
  grammar, which the tour runs in Raku.
- **A difference from Raku, found and not yet decided:** Raku won't take
  `regex TOP { … } token num { … }` on one line, wanting a newline or
  `;` after a rule's closing brace, while grammar accepts it. The table
  was first written on one line, which Raku refused. It isn't in the
  reference's differences. Raised with Iain, who chose to reject it, as
  Raku does: grammar now wants a new line, `;` or `}` after the `}` that
  ends a rule, proto, grammar or role, and `TestLayoutsMatchRaku`
  checks it takes and refuses the same 17 layouts as Raku. 15 braces in
  the package's own tests needed a `;`; jdc-lab and job-meta had none.

### 2026-0035: speed and limits, the same day

- **Outcome:** done when "the three layers are written, and the features
  they show are off the skip list": they are, and both lists are empty.
  Every exported name is called in a recipe, 91 of 91, and every piece
  of syntax on the list is shown, 50 of 50. The guide's last layers,
  Raku and "A regex or a grammar?", and retiring the old documents, are
  2026-0036.
- **Layer 6** has four recipes: runaway matches with `StepLimit` and
  `DepthLimit`, overlapping matches with `Overlap` and `Outermost`,
  `Rule` and `Pos`, and regexes you already have, in a pattern list or
  `Re`. A fifth, `MapOnly` with `AddRule`, went into real postings, as
  it's about headings rather than speed.
- **Speed is claimed only with the reference's measurements,** linked,
  as a recipe's output can't show time. The runaway recipe shows its fix
  instead: the same grammar written with tokens fails at once, with an
  ordinary reason, which the draft's prose had only asserted.
- **Pattern lists take Raku's syntax, not Perl's:** the first draft gave
  `NewPatternList` Perl-style patterns, which it refused, rightly. Only
  `Re` takes Perl's. The guide's prose says which is which.
- **Not compared with Raku:** the runaway recipe, as Raku has no limits,
  and the headings, whose list maps phrases to values. The overlap
  recipe's grammar is compared without `Overlap`, as the harness searches
  as `FindAll` does by default.

### 2026-0036: coming from Raku, the same day

- **Layer 7 is written;** layer 8 and retiring the old documents are
  left, so 2026-0036 stays in Now. "Coming from Raku" pairs a Raku
  program with Go doing the same for eight tasks, from parse, subparse
  and match to `:rule` and `:pos`, and ends on where grammar differs,
  linked to the reference.
- **The Raku is run, not only shown,** which the phrasebook's test did
  in a table of its own: `TestRakuParallels` runs each Raku program in
  the guide in Rakudo, after a shared prelude (the tour's posting and
  pay grammar, which the test checks are the ones the Go uses), and
  requires it to print exactly what its Go recipe prints. A recipe
  whose name ends `_raku…` must have one. Dropping `:v` from the Raku
  split made it fail. The actions parallel reuses layer 3's Go recipe.
- **Plain Go is left out here,** as D4 says, for layer 8.
- **A slip found in the recipes:** `WordList.Add`'s first argument is
  the canonical value, and the rest are its synonyms, so
  `Add("in this role you will", "you will need")` made one phrase mean
  the other. Two layer-6 recipes and the syntax table did that; nothing
  showed, as they print what matched, not what it means. Each now adds
  its phrases one at a time.

### 2026-0036: a regex or a grammar, the same day

- **Layer 8 is written,** so every layer of D5 is. "A regex or a
  grammar?" does six jobs with Go's `regexp` and with a grammar, each
  printing both: a job reference, where the regex wins and the guide
  says so; pay; `|` taking the longest alternative, where a regex takes
  the first; lists; synonyms and a map; and phrases that overlap. Its
  hand-checked table went with the old section.
- **Honest both ways, with output:** on the pay texts the two agree
  number for number; on "£45k – 55,000 pa", missing a `£`, the regex
  matches "£45k" without a word, and `ParseErr` says where the text
  stopped making sense.
- **Left for 2026-0036:** retiring EXAMPLES.md, RAKU.md and their tests
  and rules, and the per-function examples no recipe replaced.
- **A claim checked before it was made:** the draft said Raku would
  recurse "until it ran out of stack" on a left-recursive rule. Rakudo
  was still running a minute later, with no error, so the guide says
  that instead.

### 2026-0036: the old documents retired, the same day

- **Done when is met:** the guide is the one guide. `docs/EXAMPLES.md`,
  `docs/RAKU.md`, the five per-function example files (112 examples),
  `raku_mapping_test.go` and its `TestMappingMatchesRaku`,
  `TestEveryFeatureHasExample` and `TestReference` are gone. Nothing was
  lost: `TestEveryNameInARecipe` already showed every exported name
  called in a recipe, and the phrasebook's tasks are in "Coming from
  Raku" and "A regex or a grammar?", tested as it was.
- **One example moved rather than went:** the README's synopsis is the
  title example, which was tested as `Example_titles`. It's now the
  recipe "A title, part by part", in Real postings, and the README links
  there.
- **"Pay, both ways" shows `payGrammar`,** at Iain's suggestion, so the
  grammar sits above the regex it's compared with, kept in step with the
  constant by `TestHowtoRecipes`.
- The rules in `CLAUDE.md`, the README's and reference's links,
  `MAINTAINING.md`, CI's Raku check, `.gitattributes` and the PDF script
  no longer name the old documents. `internal/docref` keeps its
  `CheckExamples` and `CheckDoc`, as scalar's copy uses them and the two
  stay identical.

### Wash-up, the same day

Everything since v0.5.6 was audited, with the guide read from start to
end as a newcomer would: someone who may be new to grammars, to Go, and
to Raku and Perl. Nothing was found in the code; CI passed on every
commit, the tests and both fuzz targets ran clean (a minute each of
`FuzzCompile` and `FuzzMatch`), and the line rule's change to the
parser read correctly. The findings were in the guide, most serious
first:

1. **A recipe couldn't be run as shown.** Each is the inside of `main`,
   and the reader was told to work out the imports, which `go run` only
   hints at, and some recipes used `payGrammar` or `RangeActions`,
   declared hundreds of lines away. Each recipe now ends with its whole
   program in a `<details>` block: `docref`'s `program` builds it from
   the example, taking the imports its code uses and the declarations
   of its file it needs, a type's methods with it; `CheckPrograms`, run
   by `TestRecipePrograms`, vets every one, and an unused import planted
   in the generator made it fail. "Actions" in "Coming from Raku" shows
   its Go beside its Raku, rather than linking back.
2. **Words a newcomer wouldn't know:** Raku itself was never said to be
   a programming language; Perl's `s///`, "a Perl regex", Elasticsearch
   and Solr were named as if known; `$/`, undef, "a hash", `S`'s `"gr"`,
   struct tags and `defer` went unexplained, and `Defined` was used
   before it was explained. Each is now explained where it first
   appears.
3. **Leftovers:** "a phrasebook" for the syntax table, after the
   phrasebook was retired, and a doubled blank line.

`internal/docref` was copied to scalar, which doesn't use recipes, so
the two stay identical. 2026-0037 was brought up to date with how the
guide was made, so a session can start it from the roadmap alone.
