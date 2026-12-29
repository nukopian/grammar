# To do

## Wash up everything since v0.10.2

**From:** grammar's session, 2026-12-29 (grammar b2f38ea662427a575c122c1210bb1209b8dacb7a, work uncommitted)
**Waiting on:** nothing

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
- What a grammar matches or captures, changed to follow Raku: a limited repeat
  keeps an empty match, a `rule`'s repeat with a separator takes the spaces
  after it, `a* %% ','` matches a separator alone, a count's captures are a list,
  and `a **? 0..2` replaces `a ** 0..2?`. Each analysis of a repeat (`starts.go`,
  `prefix.go`, `lookbehind.go`, `needs.go`, `leftCalls`) was read for the third,
  and two were wrong, so look there for more. `:` after a bracket and a frugal
  list that may be empty are listed differences.
- `TestTrackLateChangesNothing` was relaxed: it now allows fewer action calls
  than when failures are tracked throughout, if they're as many as `Parse`
  makes.

**Steps:** as the practice's Wash-ups and [MAINTAINING.md](docs/MAINTAINING.md)
say: save the outputs and benchmarks first, on v0.10.2 and on `develop`, as
no benchmark has been run since the last three of those changes. Reproduce each
finding, rank them, and write a failing test before each fix. Compare jdc-lab's
output with `go run ./cmd/pipeline run`, with `GOWORK` naming a `go.work` that
uses the old grammar for the run before: `pipeline` builds the programs it runs,
so its own binary says nothing of which grammar they use. Check the README's account of where the
project stands. Prune the roadmap's Ideas with Iain: 2026-0052 and 2026-0056.

**Done when:** the findings are fixed or recorded, the worst are in the
CHANGELOG, and nothing else moved. Then ask Iain about the release, which this
file has to be gone for.
