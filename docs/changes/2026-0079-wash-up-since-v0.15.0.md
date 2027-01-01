# 2026-0079. Wash-up since v0.15.0

**Status:** shipped in v0.16.0

**Scope:** `v0.15.0..fe133e5`, and the commits of this wash-up after it. The only code in it is
[2026-0078](2026-0078-a-second-name-on-a-call.md)'s, which gives a name in front of a call what the call
captured.

**Started:** 2026-12-31, from fe133e5

**Finished:** 2027-01-01

## Background

In a grammar, `<p>` calls the rule `p`, and captures what it matched as `p`. `<q=p>` captures it as `q` too,
and `$<z>=` in front of either adds the name `z`.

A quantifier, such as `+`, repeats what's before it. `%` after it gives a separator that goes between the
matches, and `%%` lets one follow the last match as well. In a `rule`, a space in the grammar matches
space in the text, and in a `token` it means nothing.

When a name is in front of something that's repeated, it can go on each match, which makes a list, or on
all of the text, which makes one match.

## Findings

F1 to F4 are the outside review's. F5 was found by planting bugs, and by the same review.

- **F1. With `%%`, or a space before the quantifier in a `rule`, a name went on each match, and in Raku it
  goes on all of the text.** `$<z>=<p>+ %% ','` and, in a `rule`, `$<z>=<p> +` made `z` a list. For a call with
  two names, such as `$<z>=<q=p>+ %% ','`, v0.15.0 did as Raku does, and fe133e5 stopped doing so, which was
  never released. For a call with one name, a `( … )`, a list or a backreference, it was in v0.15.0 and
  before.
  - **Reproduce it with:** `token TOP { $<z>=<p>+ %% ',' }; token p { a }` on "a,a".
  - **Cause:** Rakudo puts the name on each match only if what's repeated is the call itself. A space makes
    it the call and the space, and `%%` adds the last separator after the repeat. grammar chose by what was
    named, and never looked at what came after it.
  - **Got through because:** no case in `rakuCases` had a name with either form, and nor did the random
    grammars made for 2026-0078. They were written from the same idea of the rule as the code was.
  - **Fixed in** `quantified` and `quantifier`, in `syntax.go`. `NameAll` to `NameAll14` in `rakuCases` hold
    it. A grammar made in Go, where the name can be put on each match with `%%`, is printed with
    brackets, which mean that in Raku too.
- **F2. The record of 2026-0078 said that nothing fails to compile, and something does.** A grammar that
  passes `$<z>` to a rule, after `$<z>=<q=p>+`, compiled in v0.15.0. Now `z` is a list, which can't be
  passed. That's as it should be, and Upgrading now says so.
  - **Got through because:** the advice was tried on grammars that match, and none of them passed `z` on.
- **F3. The advice for keeping the old behaviour was wrong in a `rule`.** It said to write `$<z>=[ <q=p> ]`.
  In a `rule`, the space before the `]` matches the space in the text, so `z` ends with it. It's now
  `$<z>=[<q=p>]`, which is right everywhere.
  - **Got through because:** `TestUpgradingAdvice` tried it in a `token` only. It has both now.
- **F4. A call with three names was printed as `$<k>=$<z>=<q=p>`, which grammar can't read.** Only Go can make
  one. It's printed in brackets now, as it was in v0.15.0.
- **F5. Three planted bugs got past the tests.** The code was right, and nothing held it: that a call's
  last name can be passed to a rule, that a repeat knows when it's read later, and that `Named` doesn't
  change a call it's given. `NameCall13` and `TestNamedAlias` hold them now.

- **F6. What the documents first said about F1 was wrong in four places.** The second review found these, and
  nothing wrong in the code.
  - A name given twice was said to have each match once. Where the name is a list, it has each twice.
  - With `?`, in F1's two forms, `z` loses its made value and takes in a space, with no error. Nothing said so.
  - The advice for `%%` had spaces inside its brackets, which count in a `rule`. That's F3 again.
  - A number that now means a list can't be passed to a rule, so such a grammar won't compile.
  - **Got through because:** the advice was tried in the kind of rule each line was about, and not in both.
    `TestUpgradingAdvice` has each of these now, and its old forms were run on v0.15.0.

## Suspected and cleared

- **That the change takes more work for grammars that don't name calls.** `BenchmarkParse` and
  `BenchmarkFindAll` were no slower than v0.15.0, with the same memory. The review ran 12,000 matches of
  grammars that do name calls: 429,402 steps in all, where v0.15.0 took 428,754, and it saw no steep rise.
  - **Not covered:** the steps of grammars that don't name calls.
- **That a named `<ws>` beside a word list could pass for plain space.** A bug was planted in `wordsIn` so that
  it would, and no test failed.
  - **Checked by:** running `$<z>=[ @list <q=.ws> ]` with the bug and without. The result is the same.
  - **Not covered:** why it is the same.

## Tried and reverted

None.

## Left

- **In a `rule`, a name in front of a list makes Raku ignore the space before the `%`,** and grammar doesn't.
  `rule { $<z>=<u>+ % ',' <u> }` matches "1,2 3" in grammar and not in Raku. It's in every release, and was in
  none of the documents, one of which said that spaces count exactly as in Raku. Iain decided on 2027-01-01
  that grammar stays as it is, as we think that Raku is wrong: with the same name written `<z=u>`, it does
  match. It's now a row in "Differences from Raku", with a test in both languages, and "Spaces in rules" and the
  guide say it too. The decision is D8 in the [clean-up's record](2026-0072-a-first-clean-up.md).
- **Five small differences that the second review met,** in what Raku matches or in how a grammar is printed. They
  are listed under D6 in the same record, for the sweep, which comes next. Four are in v0.15.0 and before. The
  fifth is new: a call with three names, which only Go can make, is printed in a way that makes one of them a
  text and not a list. It changes what's shown, and nothing that matches.
- **In a `rule` with a separator, `$<z>=[<q=p>+% ',']` can match a little more than `$<z>=<q=p>+% ','` did in
  v0.15.0,** as the space after the separator then counts after the repeat too. `$<z>` straight after it is a
  case. The review found a difference in 89 of 4,400 comparisons.

## Checks

The code that matches was last changed in 91befe7. Only tests and documents have changed since.

- **CI:** passed at 4fc5738, on Linux with Rakudo and on Windows, with the fuzzing and the scan for secrets.
  91befe7 had failed for the formatting of one test file, which the commit after it mended. GitHub had no macOS
  machine to run that job on, so the whole suite was run on a Mac by hand.
- **Tests:** the whole suite passes on that code, with the results compared with Raku's, and `go vet`, `gofmt`
  and staticcheck find nothing. In one run `TestLookbehindFindsAnyWayRe` went over its limit of 100 ms, while
  three other long jobs ran on the same computer. Alone, it passed five times in five, in the time it
  takes in v0.15.0, and the whole run then passed. 13 bugs were put in on purpose. The tests caught nine, and F5
  and the printing test in `TestNamedAlias` cover three of the others. The last changes nothing that was seen.
- **Against Raku:** the second review made 7,918 comparisons of names in front of everything that can be
  named. 91befe7 differed on 378, and v0.15.0 on 1,410. Those it read were differences that the reference
  lists, or the older ones under Left. It didn't explain every one.
- **Race detector:** `scripts/race.sh all`, which runs every test with it, passed at 91befe7.
- **Fuzzing:** `FuzzMatch` found nothing in 60 seconds.
- **Against v0.15.0:** `BenchmarkParse` and `BenchmarkFindAll` take the same time and memory. Over 11,520 matches,
  91befe7 took 211,462 steps and v0.15.0 took 211,455.
- **Rehearsal:** on the code of 91befe7, the tests of jdc-lab's 35 packages passed, and its pipeline's whole
  output, over 29,597 postings, was the same as with v0.15.0. It uses none of the forms that changed.
- **Design:** [DESIGN.md](../DESIGN.md) was reread. Every decision still stands, and its list of where grammar
  doesn't follow Rakudo has one more row.
- **Secrets and vulnerabilities:** gitleaks found nothing in the whole history, and govulncheck found nothing.
- **Reviewed by:** a session of Claude's that wrote none of the code, in a copy of its own. It looked at
  fe133e5, and then at 91befe7, where it asked for no change to the code. F6's corrections came after it.

## Lessons

- **Random grammars find only what their author thought to vary.** Those for 2026-0078 agreed with Raku
  720 times out of 720, and the fault was in a form they never made. The review's were made by a session
  that hadn't written the code, and found it. The sweep in 2026-0072 has to start from the whole of the
  syntax, and not from what's being changed.
- **Advice is tried in a `token` and in a `rule`,** as a space means something else in each.
