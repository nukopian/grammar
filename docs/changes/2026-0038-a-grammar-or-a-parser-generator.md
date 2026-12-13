# 2026-0038. A grammar or a parser generator: Participle in the guide

**Status:** shipped in v0.6.0

**Decisions:** D1 settled: a section of its own after "A regex or a
grammar?", honest both ways. D2 settled: the Participle program is a
module of its own under `testdata/howto`, so users never fetch it. D3
settled: CI downloads Participle to run it. D4 settled: speed is
measured here, the reference holds the numbers, and the README follows
them.

**Origin:** roadmap 2026-0038, from the wash-up of 2026-12-13

**Started:** 2026-12-13, in 7ae1b84d9d3618572b20b93b2aa5ea19bdfa2e0e

## Decisions

All settled on 2026-12-13, when Iain asked for the approach proposed in
the wash-up to be added and done.

- [x] **D1.** Where does Participle go in the guide? A section of its
  own, "A grammar or a parser generator?", after "A regex or a
  grammar?", doing the same job both ways and printing both. Why:
  anyone choosing a Go parsing tool will meet Participle, the README
  already says it's faster, and a guide that's honest about when a
  regex wins should be as honest here, with output a test checks.
- [x] **D2.** How is Participle kept out of grammar's dependencies? The
  program is a module of its own, `testdata/howto/participle`, with
  its own `go.mod`, which needs grammar through a `replace` to this
  checkout. A nested module is left out of grammar's module zip, so
  `go get` never fetches Participle. Why: a guide's example shouldn't
  cost every user a dependency.
- [x] **D3.** May CI fetch Participle? Yes: `TestHowtoPrograms` runs
  the program, which downloads it, as CI's `go` downloads grammar's
  own modules. Why: an untested comparison is the kind of claim the
  guide promises not to make.
- [x] **D4.** Where do the speed numbers live? They're measured here, by
  a benchmark in the Participle module, with the reference's Speed
  section holding the numbers and how they were taken. The guide links
  there, and the README's "about two and a half times" changes if the
  numbers say so. Why: the figure came from job-meta's comparison,
  whose code is frozen, and nothing here re-checks it.

## The plan

**Serves:** learning, choosing a tool

**What:** a guide section that parses pay with Participle and with
grammar, from job-meta's comparison (`data/scratch/pcompare`), with:

- the Participle program whole, its lexer and tagged structs, and what
  each part is for, for a reader who has never seen Participle;
- the same results from both on the same texts, and both finding pay
  in a posting, where Participle needs a loop of the program's own;
- where each wins: Participle's typed tree, checked when the code
  compiles, and its speed; grammar's search in running text, no lexer
  to design, word lists, lookarounds and Raku's syntax;
- when to hand a settled grammar on, linking the reference's "Handing a
  grammar on".

**Steps:** the module and its program, run by `TestHowtoPrograms`
(which runs a nested module from its own folder); a benchmark beside
it, run, and the numbers in the reference; the section; the README, the
reference, CI, `CLAUDE.md` and the CHANGELOG.

**Done when** the section's program runs as a test in CI, its output
is the guide's, and every claim it makes about speed or behaviour is
one a test or a recorded measurement shows.

## What happened

- **Outcome:** met. The section's program, `testdata/howto/participle`,
  runs in `TestHowtoPrograms`, which now runs a folder with its own
  `go.mod` from that folder, outside any `go.work`; its output is the
  guide's. CI also vets the module and runs its `TestBothAgree`. Each
  claim about behaviour is in the program's output, and each about
  speed in the measurements below.
- **Built from job-meta's comparison** (`data/scratch/pcompare`): its
  lexer and tagged structs, with the tour's grammar on the other side
  in place of job-meta's older one.
- **What the comparison showed that the plan didn't expect:** Participle
  joins the tokens it captures as they are, and the spaces were elided,
  so "per annum" came back as "perannum" until the period got a
  `Capture` method of its own. The guide shows that as one of each
  tool's surprises, beside grammar's period keeping its leading space.
- **Measurements,** on an Apple M2, Go 1.26, Participle v2.1.4, six runs
  each with `-benchmem`, summed up by benchstat: parsing a range, 12.28
  µs ± 1% with grammar against 5.455 µs ± 1% with Participle (267
  allocations against 91); finding pay at the end of a 4 KB posting,
  30.25 µs ± 1% against 11.27 µs ± 0% (279 against 141). That's 2.3
  and 2.7 times, so the README's "about two and a half times" stands.
  The numbers are in the reference's Speed section.
- **Tried and dropped:** job-meta's tuned search, giving the parser 100
  bytes after each `£` rather than the rest of the posting, measured
  11.26 µs ± 2%, the same as without it, so the benchmark was removed
  rather than kept as a tuning the guide would have to explain.
- **Not done:** Participle's own features beyond what the program shows,
  such as its lookahead groups, aren't compared, as nothing here would
  test the claim.
