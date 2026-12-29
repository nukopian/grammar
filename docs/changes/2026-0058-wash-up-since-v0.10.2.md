# 2026-0058. Wash-up since v0.10.2

**Status:** shipped in v0.11.0

**Decisions:** D1 settled: a backreference after a repeated capture follows
Raku. D2 settled: a lookbehind that runs past its place waits, as 2026-0057.
D3 settled: what looks like Rakudo's fault is listed with care. D4 settled:
the release is v0.11.0, once CI passes on every platform. D5 settled:
the repeats that are slower than in v0.10.2 ship, documented.

**Origin:** a `TODO.md` task from grammar's own session, 2026-12-29

**Scope:** `v0.10.2..d6c640e`, and the tests and documents that came after
it. Lookbehinds that run past their place were left out, as 2026-0057, and so was
drawing `EBNF`'s output with RR, which isn't installed.

**Started:** 2026-12-29, from 636a681

**Finished:** 2026-12-29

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
- [x] **D5.** Do the slower repeats, under Left, ship as they are? Yes,
  documented. The other choice was to hold back b2f38ea, which keeps an empty
  match in a limited repeat, with the counting built on it. That would undo the
  slower nested ones and those whose captures are read, but most of what's now
  quicker too, and not those from 636a681's separator, which can reach
  `StepLimit` too.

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

## Findings

- **F1. A limited repeat of something that can be empty could reach a limit**
  on a text v0.10.2 answered, as each empty match was tried. Since b2f38ea,
  unreleased. `[ a? ] ** 0..30 b` on twelve a's. **Got through because:** its
  tests compared matches with Raku on short texts and small counts, and nothing
  measured the work. **Fixed in** 67f88ff, which counts them
  (`TestEmptiesAreCounted`), but not for every grammar: F2 to F4 are what was
  left.
- **F2. One rule that read a capture turned that counting off for the whole
  grammar,** so `<a> ** 0..12 '!'` reached `StepLimit` again. Since 67f88ff.
  **Got through because:** no grammar in the tests read a capture outside the
  repeat's own rule, and the comparison was with the switch off, where an
  exception is the same on both sides. **Fixed in** be2b74b, which asks it of
  each repeat; `TestCountEmptiesChangesNothing` now has readers of each kind.
- **F3. One limited repeat inside another took 50 to 100 times the steps of
  v0.10.2.** `[ <w> ** 0..12 ] ** 0..12 '!'`, with `w` as `\w* \W?`, took 0.9
  million on "Go, Raku and" and over 30 million in be2b74b. **Got through
  because:** nothing compared the work with the last release's. CI found it,
  as a test's time ran out, and so did the second review. **Fixed in**
  d6c640e, where a repeat remembers what failed from its first item: 78 thousand.
  `TestStepsSinceTheLastRelease` now holds steps against v0.10.2's.
- **F4. `<a> ** 0..3000 b`, with `a` as `a??`, reached `StepLimit`,** as each
  count tried again what a higher one had shown to fail. **Got through
  because:** the tests of high counts had no frugal item. **Fixed in** be2b74b,
  with that case.
- **F5. `ExactAcronyms` with folding let spacing be left out,** so "on call"
  matched "oncall". Since v0.1.0. **Got through because:** its tests
  never tried a phrase with its spacing left out. **Fixed in** 67f88ff (`acronymspacing_test.go`), with
  `Canonical`, which didn't know "NHSTrust".
- **F6. A `#` comment ended only at `\n`,** where Raku ends one at any line
  ending, so a note in EBNF could become a rule in `FromEBNF`'s source. In
  v0.10.2 too. **Got through because:** every test's source used `\n`. **Fixed
  in** 67f88ff (`comments_test.go`).
- **F7. `\x[212A]` never matched,** nor any character that NFC changes. Since
  358d1d8, unreleased. **Got through because:** its tests used characters that
  NFC leaves alone. **Fixed in** 67f88ff, with a case run in Raku.
- **F8. A lookbehind over `x ** 0 %% sep` didn't look back past the
  separator,** so `<?after x a ** 0 %% ','> b` missed "x,b", in v0.10.2 too. **Got through
  because:** 636a681 mended the same mistake for one item, not for none.
  **Fixed in** 67f88ff, with that case.
- **F9. `EBNF` wrote sets that read back as a rule's number,** and lost the
  separator of a repeated `<.ws>`. Since 1ea8734, unreleased. **Got through
  because:** its output was given back to `FromEBNF`, but from no grammar with
  such a set. **Fixed in** 67f88ff
  (`washup_ebnf_test.go`), but only for ASCII: `<[1é]>` and `<[١٢]>` were missed,
  as the check for digits and letters wasn't the one that reads them. **Fixed
  in** be2b74b.
- **F10. The CHANGELOG said that the same texts match, and that one case is
  slower.** Neither was true: `[ [ b ] ** 0..40 ] ** 0..5 % <a>` now matches
  "a", a few texts no longer match, and three kinds of repeat are slower. **Got
  through because:** the first was b2f38ea's own claim, and never tested.
  **Fixed in** the commit with this record, with four cases run in Raku.
- **F11. Differences from Raku that weren't listed:** a frugal count's maximum,
  a negated escape added to a class, a set under `:i`, a lookbehind that runs
  past its place, and a backreference to a repeated capture. **Got through
  because:** no Raku case had them. **Listed in** 67f88ff, whose message says
  six, wrongly; cdb7c19 closed the last (D1). be2b74b listed one more:
  `<[\x[958]]>` matches half of its character.
- **F12. CI ran out of its 20 minutes** from b2f38ea on, as five tests try every
  grammar on every text, and two commits had doubled the texts. **Got through
  because:** nothing watched how their time grew, with the square of the cases. 8fee57e tried each
  text once, and wasn't enough. **Fixed in** 5e8b4d8, where each grammar tries its
  own texts and one in eight of the others. Of 15 bugs planted in the speed-ups,
  that catches 11, and the full test missed the other four too.
- **F13. Three places in the prefix tables had no test** that noticed a planted
  bug: a class that takes `\r\n` whole, a regex that can match at the end, and a
  list that goes further than the rest. They were three of F12's four. **Got
  through because:** no Raku case has them. **Fixed in** 67f88ff
  (`TestPrefixTablesHandOver`). The fourth, a dead branch, is caught by
  `TestListsInOrder`.
- **F14. Windows failed now and then,** in five runs, with no test named. It's
  [golang/go#81238](https://github.com/golang/go/issues/81238), set off by a
  test that printed a nil pointer. **Got through because:** it was taken for the
  runner's fault. **Fixed in** af3ecb5. The jobs also no longer cancel each other,
  which had left macOS untested.
- **F15. `TestNestedMadeCopiedOnce` failed now and then under the race
  detector,** as it counts allocations, and `sync.Pool` then drops some of what
  it's given. Four times the depth takes 4.37 times the allocations without it,
  every time, and 3.8 to 5.2 times with it, where 5 is allowed. Since v0.10.1.
  **Got through because:** it fails about once in a hundred runs: 2 in 240 here,
  and once in CI, on 8f8a4d3. **Fixed in** the commit after that, which leaves
  the count to the runs without the detector, as
  `TestRejectedSearchAllocatesNothing` does.

## Suspected and cleared

- **That counting empty items changes a match, a capture or a report,** as it
  leaves out ways of matching. **Checked by:** comparing with the switch on and
  off over made-up grammars, 13 seeds here, and 28,634 comparisons by the second
  review, with captures read in other rules. Of five bugs planted, four were
  caught; the fifth starts one count low, and changed nothing in about 1,300
  grammars. **Not covered:** texts over nine characters, and grammars that reach
  30,000 steps without it, which can't be compared.
- **That repeats still differ from Raku.** **Checked by:** made-up repeats
  against Rakudo, 30 seeds of 1,120 comparisons each. What differed was already
  listed. **Not covered:** those where Rakudo doesn't finish.
- **That matches lost since v0.10.2 are faults.** Of 48,000 made-up cases, 307
  match in one version and not the other, over 104 grammars. **Checked by:**
  Raku, a process for each grammar: it agrees with the new version on 81, never
  finishes 22, and agrees with v0.10.2 on one. That one is the listed difference
  that Rakudo's `%%` in a token gives back. **Not covered:** the 22.
- **That the Windows crash was grammar's own.** **Checked by:** a breakpoint on
  `runtime.sigpanic`: nothing else in `go test -short` raises a fault. **Not
  covered:** the longer tests.
- **That speed-ups and EBNF go wrong together.** **Checked by:** Copilot's
  questions, with 6,300 made-up grammars on 341 short texts each, at 636a681.
  **Not covered:** `phrases.go`, `needs.go` and word lists, which those grammars
  hardly reach.
- **That `EBNF`'s output is EBNF.** **Checked by:** `FromEBNF`, and by reading
  only. **Not covered:** any other program that reads EBNF.

## Tried and reverted

- **Counting in the same path as every other repeat.** Parsing pay took about 6
  percent longer, and 22 percent more memory, as each step carried more. The
  counting has a path of its own.
- **Remembering failures below a repeat's minimum too.** Of the 48,000 cases, the
  same 6 reached the limit, and as many took four times the steps.

## Left

- **Repeats that take longer to fail than in v0.10.2** (D5), in the reference's
  gaps. One limited repeat inside another, where captures are filled in up to the
  product of the counts: 2 to 19 thousand steps in
  `[ <o> ** 0..12 ] ** 0..12 '!'`, with `o` as `a?`. `%%` after an item that can
  be empty, inside a repeat, which has more ways to match since 636a681: 35 to
  801 thousand in `[ [ a? %% a ]+ ]+ '!'`. And a repeat whose captures are read:
  243 thousand to 11 million in `<w> ** 0..12 '!' $<w>`. No simple fix was
  found.
- **A lookbehind that runs past its place,** as roadmap 2026-0057 (D2).
- **`<[\x[958]]>`,** listed in Differences from Raku, as it needs matching by
  graphemes.
- **`EBNF`'s output in RR,** which needs RR installed.

## Checks

- **CI:** all seven checks passed on d6c640e, first time: Go 1.25 and stable on
  Linux, windows-2025, macos-15, the fuzz targets, the history and the secrets.
  Before it, 8fee57e failed on Go stable and Windows, 5e8b4d8 and af3ecb5 had
  macOS cancelled for want of a runner, 67f88ff and 3edc708 passed, and be2b74b
  failed on Go 1.25 (F3). 8f8a4d3, which brought this record,
  failed on Go stable (F15) and passed the other six. The commit after it changes
  a test and this record, and is to pass too before a tag.
- **Fuzzing:** all six targets for 60 seconds before 67f88ff. `FuzzMatch`,
  `FuzzCompile`, `FuzzEBNF` and `FuzzFromEBNF` again on be2b74b, and `FuzzMatch`
  and `FuzzCompile` on d6c640e, 60 seconds each. Nothing found.
- **Against the last release:** by benchstat over six runs in turn, on an Apple
  M2, parsing pay takes 1 to 4 percent longer, and `ParseErr` on a text that
  fails, 8 percent; most came with the changes to follow Raku. In steps, over
  48,000 made-up cases: 41,772 take the same, 4,457 more and 1,771 fewer; 2,965
  take four times as many or more. 6 reach 4 million that didn't, and 132 no
  longer do. Readers of captures weren't among those; the test has two.
- **Dogfooding:** jdc-lab's pipeline over 29,597 ads, on 67f88ff, be2b74b and
  d6c640e. Its output is the same as with v0.10.2.
- **Reviewed by:** Copilot, whose questions about everything up to 636a681 found
  F1, F6, F7 and part of F11. A second session, 8fee57e to af3ecb5, found F2, F4
  and the rest of F9 and F11; then be2b74b, where it found F3 and F10; then
  be2b74b..130ead0, the wash-up's last fixes, where it found nothing to change in
  the code. It corrected D5's reasons here, at 71833c0.

## Lessons

- **A switch can't show what it leaves alone.** F2 and F3 passed a test that
  compared the counting on and off. Only the last release shows a cliff, so the
  steps are now held against it, and the practice asks for the same.
- **A test of time is a test of the machine.** The new ones count steps.
- **A fix for one case is a question about its neighbours.** F1 took three
  commits, F8 and F9 two each.
- **A claim in the CHANGELOG is a finding waiting to be made,** unless a test
  makes it. "The same texts match" had none.
