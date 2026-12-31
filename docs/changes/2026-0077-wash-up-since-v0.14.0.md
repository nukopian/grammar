# 2026-0077. Wash-up since v0.14.0

**Status:** shipped in v0.15.0

**Scope:** `v0.14.0..36a38b2`, and the commits of this wash-up after it. The code in it is 2026-0075's, which
lets a token go back into brackets that hold `:!r`, and 2026-0076's, which gives `$<x>=[ (a) ]` both its
captures.

**Started:** 2026-12-31, from 36a38b2

**Finished:** 2026-12-31

## Background

A token keeps the first way that each of its parts matches, and never goes back for another. `:!r`
turns that off, up to the end of its brackets. In v0.14.0, what came after the brackets couldn't send the
token back into them, as it can in Raku. `extendable`, in `node.go`, is the function that says which
parts of a token can be matched another way, and it's what changed.

In Raku, `$<x>=[ (a) ]` captures what's in the brackets as `$<x>`, and what's in the parentheses as
`$0`. In v0.14.0 it captured only `$<x>`, so the captures after it had the wrong numbers.

`Quant`, also in `node.go`, matches a repeat, such as `x+` or `x ** 2..5`. What it repeats is its item.
A repeat is frugal if it takes as few items as it can, as `x+?` does, and greedy if not.

## Findings

F1 was found twice: by planting a bug that the tests didn't notice, and by the first outside review. F2
was found by comparing random grammars with Raku, and by the same review. F3 and F4 are the review's.

- **F1. A repeat could go back into an item it had already matched.** In a token, `[ :!r a+ ] ** 2` on
  "aa" matched, by having the first `a+` give an "a" to the second. In Raku and in v0.14.0 it doesn't
  match. It could also take very long to fail: `[ :!r a+ ] ** 26` on 25 a's took 30 steps in v0.14.0,
  and in 7d43ff3 it reached the limit of 10 million steps, which is a panic. New in 7d43ff3, so never
  released. An older form of it was in every release since v0.1.0: `[ \w+? ] ** 2 % ','` matched "ab,c",
  by having the first `\w+?` take more.
  - **Reproduce it with:** `token TOP { [ :!r a+ ] ** 2 }` on "aa".
  - **Cause:** Rakudo's compiler, `QASTRegexCompilerMAST.nqp`, shows that a greedy repeat in a token
    commits to each item, with the separator before it, once both have matched. grammar left that to
    `step`, which doesn't commit to something that can be matched another way.
  - **Got through because:** no test had a repeat that needed two items or more, of something that can
    match in more than one way. With a minimum of none
    or one, a repeat that can't have another item simply stops, so it never has to go back.
  - **Fixed by** `Quant.keep`, which such repeats now use. `KeepItem` to `KeepItem15` in `rakuCases` and
    `TestKeptItems` hold it, and `TestRandomRatchetMatchesRaku` now makes repeats of two and more.
  - **Still slow:** a frugal repeat, which Raku doesn't have keep its items, can take as long to fail:
    `[ :!r a+ ] **? 26` on 25 a's reaches the limit. Upgrading says so.
- **F2. A token never went back to the last branch of `||`, and Raku does.** `[ b || a+? ] c` on "aac"
  matches in Raku and didn't in grammar, in every release since v0.1.0. The reference's new paragraph on
  `:!r`, written for 2026-0075, said that a token keeps any choice, which was wrong for this one.
  - **Reproduce it with:** `token TOP { [ b || a+? ] c }` on "aac".
  - **Cause:** Rakudo commits to each branch but the last. It may not be meant, as the order of the
    branches then matters in a second way, but Raku is the baseline, and grammar now does the same.
  - **Got through because:** `TestRandomRatchetMatchesRaku` makes 300 grammars, and the first that shows
    this is the 375th. The record of 2026-0075 says that a longer run never differed in what matched. The
    review couldn't repeat that result, and nor does the longer run made for this record.
  - **Fixed in** `first.match` and `extendable`. `BackLast` to `BackLast9` hold it.
- **F3. Upgrading left out part of what 2026-0076 changes.** With `$<x>=[ ( $<lo>=… ) ]`, `lo` moves from
  `x` to `0`, so that `At("x.lo")` gives nothing, and nothing says so. The line gave only the new number.
  It says both now, and `TestUpgradingAdvice` has the case.
- **F4. Upgrading said that a text could newly match, and not that it could stop matching.** In
  `[ :!r a+ ] a || aab` on "aab", the first branch failed in v0.14.0, so the second matched. Now the first
  matches "aa", and the "b" is left over. Raku does the same. The line says so now.
- **F5. Two rows of "Differences from Raku" were too narrow.** Rakudo loses count in a frugal repeat such
  as `**? 2` when it goes back into any item, not only into one that matched no text. And in a `rule`, a
  choice in brackets with a space after it backtracks there, as a repeat does.
- **F6. Two tests checked less than they seemed to.** Nothing would have said if the random grammars
  stopped matching anything, so `TestRandomRatchetMatchesRaku` now fails if under a tenth of the texts
  match. And nothing held that a token goes back through `~`, which `BackTilde` and `BackTilde2` now do.
- **F7. `$<x>=[ <p> ]` gave p's captures to `x`.** In Raku, `x` is the text only, and `p` has them. In
  every release since v0.1.0, grammar read it as `$<x>=<p>`, which gives them to both. It's the same
  fault as 2026-0076's, with a call where that had `( … )`. The first review found it, and Iain asked for
  it to be mended now.
  - **Reproduce it with:** `token TOP { $<x>=[ <p> ] }; token p { (a+) }` on "aa", and read `x.0`.
  - **Cause:** the parser dropped brackets that had only one thing in them.
  - **Got through because:** 2026-0076's fix and its tests looked at `( … )` alone, and not at what else
    can be alone in brackets.
  - **Fixed in** `quantified`, in `syntax.go`. `BoxCall` to `BoxCall9` hold it. A field that told the two
    forms apart when working out a prefix, `boxed`, was no longer needed, and is gone.
- **F8. Four statements about these fixes were wrong or left something out.** Upgrading didn't say that
  `$<x>=[ <p> ]` loses p's made value, so that a string gets "yr" for "year" without an error. It didn't say
  that a separator in a repeat of two or more is kept too. The CHANGELOG said that grammars without `:!r`
  or `&` take the same steps, which F1's and F2's fixes had made untrue. And the reference's example of
  Rakudo losing count was only true of a pattern written between slashes. The second review found them,
  and all four are put right. The two rows that F5 widened had no test of the new part, and now have.

## Suspected and cleared

- **That the new code is slower for grammars that use none of this.** Each repeat now asks whether it has to
  keep its items.
  - **Checked by:** `BenchmarkParse` and `BenchmarkFindAll`, six runs each on v0.14.0 and on ebe2440, one
    after the other on an Apple M2. Both take the same time, memory and allocations: 5.04 µs and 17.6 µs.
  - **Not covered:** 75bed48 wasn't timed. It changes only how a grammar is compiled.
- **That turning off the lookbehind's rule in `Quant.keep` matters.** It sets `st.behind` to false, as `once`
  does, so that what it keeps is what it would keep anywhere else. Taking the line out fails no test.
  - **Checked by:** taking the line out and running the tests, once here and once in the second review.
  - **Not covered:** it isn't proved that there's no such case, so the line stays.

## Taking it up

What a program has to change to move from v0.14.0 to v0.15.0, for someone who has only this page. It
covers 2026-0075, 2026-0076 and this wash-up. Nothing here stops a program from compiling, and nothing
says when a grammar is affected, so each has to be looked for. `$<x>` stands for any name.

| Look for, in a grammar | What changed | What to do |
|---|---|---|
| `$<x>=[ ( … ) ]`, with nothing else in the brackets | It's two captures: `$<x>`, the text only, and a numbered one with what's captured inside. In v0.14.0 it was `$<x>` alone. | Write `$<x>=( … )` to keep what it did. Or read the numbered one, and add one to the number of each `( … )` after it, in the grammar and in the Go. |
| `$<x>=[ <p> ]`, with nothing else in the brackets | `x` is the text only. In v0.14.0 it also had what `p` captured, and its made value, such as a word list's canonical one. | Write `$<x>=<p>` to keep what it did, or `$<x>=<.p>` for `$<x>=[ <.p> ]`. Or read `p` in place of `x`: `At("p.amount")` for `At("x.amount")`, and `At("p.made")` for `At("x.made")`. |
| `:!r` anywhere but at the start of a rule, and `Ratchet(x, false)` in Go | What comes after the brackets can have what's in them give something back. | Move what's in the brackets to a token of its own to keep what it did: `token some { :!r a+ }`, called as `<.some>`. |
| `+?`, `*?` or `??` on a side of `&` or `&&`, in a token or a rule | What comes after can have it take more. | Move that side to a token of its own. |
| `+?`, `*?`, `??` or `:!r` in the last branch of `\|\|`, in a token or a rule | The same. | Move that branch to a token of its own. |
| `[ … ] ** 2` or more, in a token or a rule, with a `+?`, `*?` or `??` in the brackets or in its separator | An item that has matched is kept, and the separator before it, so the next can't have them take more. | Put the repeat in brackets with `:!r`: `[ :!r [ \w+? ] ** 2 % ',' ]`. |

- **The first two are the ones to look for with most care,** as a capture that isn't there reads as nothing,
  and not as an error. `CheckPath` gives an error for a path that no match can have. Filling a struct from
  `x` with `To` or `ToNative` is an error too. Filling a string from it isn't: it gets the text that was
  matched, where it used to get the made value.
- **In the other four, a text can match that didn't, stop matching, or be divided differently.** They only
  matter where one part of the pattern could match in more than one way.
- **To check it:** run the program on both versions, on the same texts, and compare its whole output.
- **jdc-lab** has none of these. Its tests pass on this release, and its whole output is the same.

## Left

- **A `|` with no brackets of its own, beside `&&` or in the last branch of `||`.** Rakudo can go back into
  it, and into one with brackets it can't. It looks unintended. Iain decided on 2026-12-31 to leave
  grammar as it is, which keeps the branch either way, and to say so in full: it's a row in "Differences
  from Raku", and in the reference's section on alternatives. `TestDifferencesFromRaku` runs it in both.
- **`$<z>=<q=p>`, a name given to a call that has a name already.** In Raku, `z` has p's captures. In
  grammar, it's the text only, in v0.14.0 and now. The second review found it. It's for Iain to decide.

## Checks

The code that matches was last changed in 75bed48. Only tests and documents have changed since.

- **CI:** passed at 75bed48, on Linux with Rakudo, on macOS and on Windows, with the fuzzing and the scan
  for secrets.
- **Tests:** the whole suite passes on that code, with the results compared with Raku's, and `go vet`,
  `gofmt` and staticcheck find nothing. 25 bugs were put in on purpose, one at a time. The tests caught
  20 of the 24 that ran. Three of the others change nothing that can be seen, and the fourth is the
  lookbehind's rule, above. The last one didn't compile.
- **Against Raku:** 336,000 parses, of 24,000 random grammars with `:!r` in brackets on 14 texts each, never
  differed, after F2's fix. The second review's own grammars differed only where this page or the reference
  says, in those it traced.
- **Race detector:** `scripts/race.sh all`, which runs every test with it, passed at 75bed48.
- **Fuzzing:** `FuzzMatch` found nothing in 60 seconds, at 75bed48.
- **Against v0.14.0:** `BenchmarkParse` and `BenchmarkFindAll` take the same time. The second review compared
  about 47,500 results of grammars without `:!r` or `&`. 159 differed: 27 had the new captures, and those it
  read of the rest were F1's older form.
- **Rehearsal:** at 75bed48, the tests of jdc-lab's 35 packages passed, and its pipeline's whole output was
  the same as with v0.14.0.
- **Design:** [DESIGN.md](../DESIGN.md) was reread. Every decision still stands, and its list of where
  grammar doesn't follow Rakudo has one more row.
- **Secrets and vulnerabilities:** gitleaks found nothing in the whole history, and govulncheck found nothing.
- **Reviewed by:** a session of Claude's that wrote none of the code, in a copy of its own. It looked at
  e2ecdc6, and then at ebe2440 and 75bed48. It asked for no change to the code of the last two.

## Lessons

- **Random tests only find what their pieces can make.** The generator had one count, `** 1..2`, so it could
  never show a repeat that needs two. When a rule is about a kind of thing, the generator needs each form
  of it.
- **Rakudo's source answers in minutes what trying cases can't.** Its results for repeats looked
  contradictory until the code showed three separate rules, and one fault.
- **A fix has near relatives.** 2026-0076 mended `( … )` alone in brackets, and a call alone in brackets had
  the same fault. Ask what else reaches the same line.
- **Advice on upgrading is easiest to get wrong where nothing fails.** Each line needs a program that reads
  the result in every way it can be read: by path, as a struct, as a string and by its made value.
