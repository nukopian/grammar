# To do

## Settle three differences from Raku in how repeats are read

**From:** grammar's session, 2026-12-29 (grammar f7d6d72811532c6040af0d8b511c92f92d925635, work uncommitted)
**Waiting on:** Iain: whether each follows Raku or is listed as a difference

Found with Rakudo 2025.11, while matching how a limited repeat keeps an empty
match. None is in the reference's Differences from Raku.

1. **A list that may be empty takes a separator alone.** `a* %% ','`,
   `a? %% ','` and `a ** 0..3 %% ','` each match "," in Raku, in a `token` or
   a `regex`, and don't here. In `Quant.iter`, `node.go`, the trailing
   separator is tried only after an item. **It changes which texts match.**
2. **A count always makes a list.** `<a> ** 0..1` and `<a> ** 1` give an array
   in Raku, and a single capture here, as `scope.count` in `grammar.go` goes by
   the maximum. `<a>?` gives a single one in both. A `Quant` would have to
   know that it was a count.
3. **A frugal count is `a **? 0..2` in Raku.** Here it's `a ** 0..2?`, which
   Raku refuses, and `**?` is an error. `**!` is the greedy one.
   `parser.quantifier`, in `syntax.go`, reads them, and `rakuCount`, in
   `ebnf.go`, writes them.

**Recommended:** follow Raku in all three, with the old spelling in the third
refused by an error that gives the new one.

**Steps:** for each, add cases to `rakuCases`, change it, and say so in the
CHANGELOG, in bold where a grammar's matches change. For any that's kept, add a
row to Differences from Raku and a case to `rakuDifferences`. Then compare
jdc-lab's output with `go run ./cmd/pipeline run`, with `GOWORK` naming a
`go.work` that uses the old grammar for the run before: `pipeline` builds the
programs it runs, so its own binary says nothing of which grammar they use.

**Done when:** each agrees with Raku or is listed.

## Wash up everything since v0.10.2

**From:** grammar's session, 2026-12-29 (grammar f7d6d72811532c6040af0d8b511c92f92d925635, work uncommitted)
**Waiting on:** nothing, though the task above is best settled first, as its
fixes would need washing up too

**What:** the audit the practice asks for before a release, of
`git log v0.10.2..develop`. Iain asked for it in a session of its own.

**What's new, and where to look hardest:**

- `EBNF`, in `ebnf.go`, and `FromEBNF`, in `fromebnf.go` (2026-0053 and
  2026-0055). Both are large and a day old. Neither's output has been given to
  another program that reads EBNF: RR isn't installed, so ask before getting it.
  `EBNF` asks a class about every character, which takes a few milliseconds a
  class, and its printer has two writers of Raku syntax beside it, `rakuText`
  and `ebnfSource`, that might share more.
- `Exhaustive`, in `grammar.go` and `node.go` (2026-0054), with its count of
  steps for each match kept.
- `\x41`, `\x[41]` and `\X41` in a rule and a set, in `syntax.go`, and how `:i`
  treats them. The set's case folding was rewritten for it.
- Three changes to what a grammar matches or captures: a limited repeat keeps
  an empty match, a `rule`'s repeat with a separator takes the spaces after it,
  and `:` after a bracket is a listed difference.
- `TestTrackLateChangesNothing` was relaxed: it now allows fewer action calls
  than when failures are tracked throughout, if they're as many as `Parse`
  makes.

**Steps:** as the practice's Wash-ups and [MAINTAINING.md](docs/MAINTAINING.md)
say: save the outputs and benchmarks first, on v0.10.2 and on `develop`, as
no benchmark has been run since the last three of those changes. Reproduce each
finding, rank them, and write a failing test before each fix. Compare jdc-lab's
output, as the task above says how. Check the README's account of where the
project stands. Prune the roadmap's Ideas with Iain: 2026-0052 and 2026-0056.

**Done when:** the findings are fixed or recorded, the worst are in the
CHANGELOG, and nothing else moved. Then ask Iain about the release, which this
file has to be gone for.
