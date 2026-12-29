# 2026-0058. The wash-up since v0.10.2

**Status:** shipped in v0.11.0

**Decisions:** D1 settled: a backreference after a repeated capture follows
Raku. D2 settled: a lookbehind that runs past its place waits, as 2026-0057.
D3 settled: what looks like Rakudo's fault is listed with care. D4 settled:
the release is v0.11.0, once CI passes on every platform.

**Origin:** a `TODO.md` task from grammar's own session, 2026-12-29

**Started:** 2026-12-29

## Decisions

All were settled by Iain on 2026-12-29.

- [x] **D1.** Should `$<x>` after `<x>+` match all of them, as in Raku, or the
  last? As in Raku, as a change of meaning, with repeated captures tested.
- [x] **D2.** Is a lookbehind that runs past its place mended now? No: it
  changes the core of the matcher, so it's roadmap 2026-0057.
- [x] **D3.** Are the differences that look like Rakudo's faults listed? Yes,
  each with a command that shows it, and without claiming that it's wrong.
- [x] **D4.** What is the release? v0.11.0, as matches and captures change. It
  waits for CI on the candidate itself, macOS and Windows included. A cancelled
  job is missing evidence, neither a pass nor a failure.

## The plan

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

**Steps:** as the practice's Wash-ups and [MAINTAINING.md](../MAINTAINING.md)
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

## What happened

**The first pass** (67f88ff) mended the four findings above, and found more:

- `ExactAcronyms` with folding let spacing be left out, since v0.1.0.
- `Canonical` didn't know "NHSTrust".
- `EBNF` wrote some sets as a rule's number, and lost the separator of a
  repeated `<.ws>`.
- A lookbehind over `x ** 0 %% sep` didn't look back past the separator.
- Three places in the prefix tables had no test that noticed a planted bug.

It listed five differences from Raku, not the six its message says. cdb7c19
closed one, D1's.

**The release candidate failed on Windows,** as five earlier runs had, from
before v0.10.2 on. It's [golang/go#81238](https://github.com/golang/go/issues/81238),
set off by a test that printed a nil pointer (af3ecb5).

**A second session reviewed 8fee57e to af3ecb5** and found four things. Each was
reproduced:

1. **The counting of empty items was off for a whole grammar** if any rule in it
   read a capture. `<a> ** 0..12 '!'` then reached `StepLimit`, and
   `<a> ** 0..100000` reached `DepthLimit`, on texts that v0.10.2 answered at
   once. It's now asked of each repeat. A backreference, an argument, or a
   variable's value reads only its own rule's captures, by name. A code
   assertion is given its rule's match, and the rules' that calls. Where one of
   those could read the repeat, each is still tried, which the reference's gaps
   and the CHANGELOG say.
2. **`EBNF` wrote `<[1é]>` and `<[١٢]>` as rule numbers,** as it looked for ASCII
   digits and letters, and `FromEBNF` reads any script's. It now asks the same
   question.
3. **`<[\x[958]]>` matches half of its character,** as that's two in NFC. So does
   the character typed in a set, in v0.10.2 too. It's listed, under "Positions
   count runes": mending it means matching by graphemes.
4. **`<a> ** 0..3000 b`, with `a` as `a??`, reached `StepLimit`.** Each count
   tried again what a higher one had shown to fail. It now starts below those,
   and answers in 20 ms.

**CI then found a fifth,** as a test took 3 seconds where it was allowed 2. One
limited repeat inside another was 50 to 100 times slower than in v0.10.2, which
was slow there already: `[ <w> ** 0..12 ] ** 0..12 '!'`, with `w` as
`\w* \W?`, on "Go, Raku and" took 0.9 million steps then and over 30 million
in be2b74b. A repeat kept what had failed only once it had met an empty item. It
now does from its first, and takes 78 thousand. The test now counts steps, not
seconds.

The tests missed the first because no grammar in them read a capture outside
the repeat's own rule. The made-up grammars now have readers of each kind: in the
rule, in one that calls it, in one it calls, and in one apart. Of five bugs
planted in the new code, four were caught. The fifth starts one count lower than
it needs to, and changed nothing in about 1,300 grammars.

**Measured** on an Apple M2, against v0.10.2, by benchstat over six runs in turn:
parsing pay takes 1 to 4 percent longer, and `ParseErr` on a text that fails, 8
percent. Most of that came with the changes to follow Raku. The review's fixes
cost nothing that could be measured. jdc-lab's output over 29,597 ads is the
same as with v0.10.2.

**What's left:** 2026-0057, and the slow repeats in the reference's gaps.
