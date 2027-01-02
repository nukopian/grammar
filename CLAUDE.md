# Working on grammar

@../claude-practice/PRACTICE.md

The shared practice above, from
[nukopian/claude-practice](https://github.com/nukopian/claude-practice),
covers planned work, the roadmap, change records, branches, commits,
releases, wash-ups, documents and secrets. These are grammar's own rules
on top of it; where they differ, these win. grammar is developed by Iain
Campbell with Claude (see the README's Acknowledgements), and keeps in
step with scalar (`../scalar/CLAUDE.md`), so the repositories read alike
and work moves between them easily.

## What grammar is for

It pulls structured facts out of messy text, such as job titles, pay and
working hours, with Raku-style grammars and synonym word lists, in Go.
It was built for job postings, where a language model extracts metadata
well but at a cost for every posting, and much of what it extracts
follows rules. Matches come back as scalar values, so `At`, `Or` and `To`
work on them, and `To` hands them on to typed Go. A grammar declared with
`Native()`, or a call such as `ParseNative`, gives native matches instead:
plain Go values, sooner, which `At` and `To` read too.

Prefer clear, forgiving APIs and good error messages over speed, unless a
measurement shows a real cost.
## Raku is the baseline

- **Where Raku has a feature, match Raku's behaviour.** When the Go and
  Raku results differ, Raku is right, unless the difference is listed
  under "Differences from Raku" in the reference. Raise any new difference
  with Iain before building it, and document it there, with when it
  matters.
- **Raku can be wrong, and has been.** Where Iain judges that it is,
  grammar differs on purpose, and says so plainly: the row gives what each
  does, when it matters, why, and a command that shows it, and names Rakudo
  2025.11, so that it's in DESIGN.md's list too.
- **Check what Raku does before writing an expected output.** Ask it
  directly, such as
  `raku -e 'grammar G { token TOP { a .*? b } }; say G.parse("aab")'`,
  then add the case to `rakuCases` in `raku_test.go`. Rakudo 2025.11 is
  the reference build.
- **Where grammar goes beyond Raku**, as with word lists' canonical
  values, `FoldCase`, `JoinedSpacing` and `Plurals`, or `Re` taking
  Perl-style regexes, say so in the reference, and keep a Raku-compatible
  form matching as Raku does.
- **Naming follows Go's convention,** as in scalar: Go names for the API
  (`Compile`, `FindAll`, `ParseErr`), Raku's spelling inside the grammar
  syntax.

Why: grammar brings Raku's grammars to Go. Faithfulness to Raku makes it
predictable for anyone who knows Raku, and the documented differences
make it honest for everyone else.
## Tests

- `TestMatchesRaku` and `TestCapsMatchRaku` run the same cases through
  Rakudo and compare: the match trees, and the captures in order.
  `TestExhaustiveMatchesRaku` runs them with `:ex`, less those in
  `exhaustiveDiffers`, each with why.
  `TestTourMatchesRaku` and `TestRecipesMatchRaku` run
  the how-to's tour and recipes in Raku and grammar, and
  `TestSyntaxInGoMatchesRaku` its table of the syntax in Go.
  `TestLayoutsMatchRaku` checks grammar compiles the same layouts of
  rules on a line as Raku. `TestRakuParallels` runs each Raku program in
  the how-to's "Coming from Raku" in Rakudo, and checks it prints what
  its Go recipe, the one its `<!-- raku: ExampleX -->` marker names,
  prints; a recipe whose name ends `_raku…` needs one. `TestReferenceMatchesRaku` runs the grammars of the
  reference's examples, and `TestAssumptionsMatchRaku` each row of its
  "What you might assume", and `TestDifferencesFromRaku` each row of its
  "Differences from Raku", in both languages: a new difference needs a
  row and a case in `rakuDifferences`. `TestSweepMatchesRaku` makes grammars from every pair of
  the pieces of Raku's syntax, and compares a sample, and `TestThreePiecesMatchRaku` from
  three at once, for whether what's in a repeat is kept: run all of both
  (`scripts/sweep.sh`) after a change to how matching or the syntax behaves, and
  before a release. `TestRakuSyntaxMatchesRaku` has every piece of Raku's
  syntax, in `rakuSyntax`, with what to write instead of each that isn't
  supported, from which the reference's table is made (`-update`). CI fails if any of them skipped or Raku wasn't compared. They skip without `raku` on the
  PATH; say so when you're relying on one that skipped. Any change to how
  matching behaves starts with a case there, and Raku saying what's right.
- Fuzz targets: `FuzzCompile`, `FuzzEBNF`, `FuzzFromEBNF`, `FuzzLookbehind`,
  `FuzzMatch`, `FuzzWords` and `FuzzPlainNumbers`. Run the relevant one after changing the code it covers, for example
  `go test -run '^$' -fuzz '^FuzzMatch$' -fuzztime 60s`. A failure it
  finds is written to `testdata/fuzz`: commit it, so it's checked from
  then on.
- Speed-ups sit behind a switch, as `skipStarts` does for `Find` and
  `fastPaths` for the matcher, with a test that runs with it on and off
  and compares the results, as `FuzzMatch`, `starts_test.go` and
  `fastpath_test.go` do, and a planted bug to show the comparison would
  notice a difference. Those that try every Raku case's
  grammar take its own texts and a share of the others (`someTexts`), as
  every grammar on every text outgrew CI, which runs the four slowest
  beside the rest, each in a process of its own.
- grammar supports Go 1.25 and later, as `go.mod` says, as scalar does.
  Don't use newer standard-library features unless raising the minimum is
  a deliberate decision.
- grammar requires a tagged version of scalar. A git-ignored `go.work`
  joins `../scalar`, so local changes to it show up at once, as in
  job-meta. Check with `GOWORK=off` before committing a scalar bump or
  tagging grammar, so the tests run against the scalar `go.mod` asks for,
  not your local one; that's also how to test on Go 1.25, as `go.work`
  names the Go that made it.
- Run `gofmt -l .`, `go vet ./...` and `go test ./...` before every
  commit. CI (`.github/workflows/test.yml`) runs the same on every push:
  on Linux with Rakudo, govulncheck and staticcheck, failing unless the
  Raku tests ran; on macOS and Windows with `-short`; and 30 seconds of
  each fuzz target.
- The race detector runs on a push only for the tests that start
  goroutines, which `scripts/race.sh` names, and `TestRaceScript` fails if
  one is missing. `scripts/race.sh all` runs every test with it, as
  `.github/workflows/race.yml` does every Monday, and it's a step of each
  release. Run it too after changing what searches share, such as a cache.
- govulncheck also runs every Monday on `main`
  (`.github/workflows/vuln.yml`), so a vulnerability published after a
  release is found, and GitHub's Dependabot alerts, secret scanning and
  push protection are on. The README's Security section tells users
  this: keep it true when any of these change.
  [MAINTAINING.md](docs/MAINTAINING.md#security-checks) has the commands.

## Documents

- The documents: `README.md` (what grammar is, a synopsis, why it exists,
  what's in it and when not to use it), `docs/HOWTO.md` (a guided tour
  that builds a pay grammar step by step, recipes, and a regex beside a
  grammar) and `docs/REFERENCE.md` (each feature in depth, what you
  might assume, testing against Raku, and the gaps), with `docs/DESIGN.md` (its parts, rules and decisions), `CHANGELOG.md` (what each release changed),
  `docs/changes/` (`ROADMAP.md`, what grammar means to do next, and why,
  which `TestRoadmap` checks, and a record of each planned change: the plan,
  and what happened) and `docs/MAINTAINING.md` (branches, releases, the git
  and GitHub work done by hand, and how the matcher works and is fast) beside them.
- The how-to is the one guide, which replaced the examples and the
  phrasebook (roadmap 2026-0033 to 2026-0036; the
  [record](docs/changes/2026-0033-a-tested-tour.md) has the decisions).
  Its whole programs are files in `testdata/howto/`, which
  `TestHowtoPrograms` runs with `go run`, comparing code and output with
  the guide's. The two Participle programs, `participle` for pay and
  `query` for a query language, are modules of their own there, so
  grammar's users never fetch Participle; their benchmarks hold the
  guide's and the reference's numbers against it, with Participle's
  generated lexer as well as its usual one, and a scalar bump needs a
  `GOWORK=off go mod tidy` in each folder. Its tour runs from the Markdown: `TestTourMatchesRaku`
  runs each step with the tour's program, whose `run` and `show` are
  `tour_test.go`'s, compares the output, and runs the step in Raku. Its
  recipes are Example functions in `example_howto_test.go`, or a file
  of their own when one needs a type, as `example_actions_test.go` and
  `example_tonative_test.go` do, shown whole as pkg.go.dev shows it; each
  file is in `howtoRecipeFiles`
  and `recipeFiles`. `TestHowtoRecipes` keeps them in step with the
  guide, each followed by its whole program, folded away, with the
  imports and shared declarations it needs, which `TestRecipePrograms`
  builds; a reader should never have to hunt for code a recipe uses, and `TestRecipesMatchRaku` runs their grammars in Raku on the
  texts `recipeTexts` gives: a new recipe needs an entry there.
  `TestEveryNameInARecipe` and `TestEverySyntaxShown` count what the
  recipes cover, against lists of what's not yet covered that only
  shrink, and are empty: a new exported name or piece of syntax needs a
  recipe. Run the tests with `-update` to rewrite the guide from the
  code. The recipes are the package's examples on pkg.go.dev too.
- The reference's code blocks are Example functions in
  `example_reference_test.go`, for edges no recipe in the guide shows;
  where one does, link to it. `TestReferenceExamples` keeps them in step
  (`-update` rewrites the reference), and each needs an entry in
  `referenceTexts`. `reference_coverage_test.go` checks that every
  exported name and piece of syntax has a place in the reference, each
  feature's section links to a recipe, and what it names and links to
  exists. Its not-yet lists only shrink, and are empty: a new exported
  name, piece of syntax or feature needs a place there.
- Examples use job-posting text, such as pay, hours and titles, as the
  postings put it, unless an example needs something neutral.
- "Gaps and possible additions" in the reference lists what grammar doesn't
  do yet, when you'd need it, what it would take, and the effort, for a
  future reader with only the package as context. Keep it current: add a
  gap when one's found, and remove it when it's closed.
- `docs/DESIGN.md` is what the parts are, what depends on what, and what's
  been decided. **It has to be true, always,** so it says only what
  something keeps true: a fact written from the code, a rule a test holds,
  or a decision, dated, with why and what holds it. Anything else is left
  out, as is what isn't settled. `TestDesign` fails when the code has moved
  on: `-update` rewrites the page, and the diff is a change to the design,
  so read it, and say in the commit why. Only Iain's decisions go under
  Decisions. A change that doesn't fit the page changes the page, or isn't
  made. Read it before a change to the code's structure or its API.
  Its parse is drawn by running `testdata/design` with a watched copy of the
  source (`go run -overlay`), and its concepts from the types: `steps`,
  `concepts` and `makers`, in `design_drawn_test.go`, choose what's drawn, and
  the first sentence of each one's comment goes on the page.
- `internal/docref` is a copy of scalar's, kept identical, byte for byte.
  Change it in one repository and copy the change to the other in the
  same session. job-meta has a copy too, but its code has been frozen
  since 2026-10-26, so it's left as it is.
- Compile Markdown snippets to check them, using a temporary test file
  that you delete afterwards.
- The PDFs (see the practice) are built by Iain by hand, never by Claude
  unless he asks, and never committed here: module downloads would carry
  them.

Why: the documents are how people learn the package, its author
included, and gaps found by reading them have led to real features.

## How changes are made here

- **New work leaves the code as well organised as it found it.** Iain's
  rule, 2027-01-02, for every item on the roadmap. Before building one, read
  `docs/DESIGN.md` and write in the record's plan which part each piece
  belongs to. If it has no natural place, or would need a rule there
  loosened, such as `tangledLinks` raised, stop and ask Iain. A rule about
  matching goes in one place, not in each node that needs it. Before it
  ships, the record says what it did to the design: the links, the size of the files it
  touched, and anything that had to be changed in several places.
- **Benchmarks:** `BenchmarkParse`, `BenchmarkFindAll` and the others.
  Reverted ideas and their numbers go in the reference's gaps.
- **Wash-ups** re-run the Raku differential tests to show nothing else
  changed, and reread `docs/DESIGN.md`, as the practice asks.
- **Dogfooding:** grammar is used in jdc-lab's `internal/sections`, and
  was in job-meta's programs until job-meta's code was frozen on
  2026-10-26, at grammar v0.3.0. A fix is checked by reworking jdc-lab's
  code against this checkout, its output unchanged.
- **The other repositories** whose `TODO.md` this one hands tasks to,
  and checks at a release, are scalar's and jdc-lab's, both on `develop`.
- **`TestChangelogUnreleased`** checks the CHANGELOG's Unreleased
  section, and `TestChangelogUpgrading` that each release ends with
  Upgrading, as the practice asks. What a line there says to write instead
  goes in `TestUpgradingAdvice`. [MAINTAINING.md](docs/MAINTAINING.md) has the release steps
  and the git and GitHub work done by hand.
