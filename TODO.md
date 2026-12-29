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

**Found already,** by asking the questions given to Copilot about the same
changes (2026-12-29, at 636a6812333cee901f55585a4241c96d1588a1f2). Each was
reproduced, and none is fixed:

1. **A limited repeat of something that can be empty can reach a limit on a
   text it used to match.** Since b2f38ea each empty match is kept, up to the
   maximum. `regex TOP { [ a* ] ** 0..100000 }` on `""` or `"aaa"` panics with
   DepthLimitError from `Parse`, where f7d6d72 matched in 10 µs and Raku matches.
   A failure is worse, as every count is tried: `[ a? ] ** 0..30 b` on twelve
   a's, and `[ [ a? ] ** 0..8 ] ** 0..8 c` on `""`, reach StepLimit, where
   f7d6d72 said no at once. Raku is as slow on the last (25 s). As a token, the
   first is well at 100,000 and too deep at 1,000,000 with `ParseErr`. An empty
   match past the minimum leads nowhere new, so perhaps the rest could be counted
   and not tried, keeping the captures Raku gives.
2. **A `#` comment ends only at `\n`** (`ws` in `syntax.go`, and the check for
   an empty statement). Raku also ends one at `\r`, `\v`, `\f`, U+0085, U+2028
   and U+2029. So `FromEBNF`, which splits a note only at `\n`, writes source
   that grammar compiles and Raku refuses, or reads as another rule: try
   `a ::= "a" /* x`, a carriage return, `token b { z } */`. Both want fixing.
3. **`\x[212A]`, the Kelvin sign, never matches,** bare or in a set, as the
   text is put in NFC, which makes it K, and the character isn't. `<-[\x[212A]]>`
   matches K, wrongly. `\x[212B]` in a set, and any other character NFC changes,
   is the same. In quotes, or written as itself, it's right, as in Raku.
4. **Three differences from Raku in sets, neither listed nor settled:** `:i
   <[ß]>` matches ß here and not in Raku, though `:i ß` does in both; Raku drops
   an added `[\X41]`, as in `<[B] + [\X41]>`; and `<[b é] + [\W] + upper>` loses
   b and é in Raku. They look like Raku's faults, so perhaps rows in Differences.

Nothing was wrong in 6,300 random grammars, each tried on 341 short texts: the
fast paths and starts on and off agree, what `EBNF` prints allows all that the
grammar matches, and `FromEBNF`'s source matches what its EBNF does. Those
grammars don't reach `phrases.go`, `needs.go` or word lists much, so look there.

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
