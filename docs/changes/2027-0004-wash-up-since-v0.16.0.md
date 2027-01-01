# 2027-0004. Wash-up since v0.16.0

**Status:** shipped in v0.17.0

**Scope:** `v0.16.0..1ab18c9`, and the commits of this wash-up after it. The code in it is
[2027-0003](2027-0003-every-pair-of-raku-syntax.md)'s, which makes grammar match as Raku does in many places where it didn't.

**Started:** 2027-01-01, from 1ab18c9

**Finished:** 2027-01-01

## Background

"The sweep" is a test that makes grammars from every pair of the pieces of Raku's syntax, and compares what each
matches here and in Rakudo 2025.11, the compiler that Raku programs run on. What it found was mended, so this
release changes what some grammars match, and refuses some that it used to take.

The danger in that is a grammar that worked in v0.16.0 and now doesn't, with nothing in the CHANGELOG to say so. So
this wash-up looks for those above all.

Some words used below:

- A **token** keeps the first way each of its parts matches, and never goes back for another. A **regex** goes back. A
  **rule** is a token in which spaces in the pattern match spaces in the text.
- An **extension** is a grammar that adds to another or changes it, as `grammar B is A { … }` does.
- A **pattern list**, written `<@name>`, is a list of patterns of which the longest match is taken. A **word list**,
  `@name`, is the same for plain phrases.
- A repeat with a `?` after it, as `a+?`, takes as few as it can. One with a `!`, as `a+!`, takes as many as it can, and may
  give some back.

## Findings

F3 is in v0.15.0 and v0.16.0. The other faults in the code are in the work being checked, so no release has them. F10 to F12 are from a
second, a third and a fourth review, each of the fixes for what the one before it found.

- **F1. Extensions first used at the same moment could match wrongly, and go on doing so.** An extension with its own
  `alpha` has the rules it inherits read again, the first time it's used, so that `<+alpha>` in them calls that one. Two
  extensions of the same grammar, first used in two goroutines at once, shared a list of which adverbs, such as `:i`, were
  in force. So one could read a rule as if the other's `:i` were on in it, and keep what it read.
  - **Reproduce it with:** `TestExtensionsReadRulesAtOnce`, in which "Cx" was matched by a rule that has only a small
    "c", and "Yx" wasn't by one that has `:i`.
  - **Cause:** the parser that reads a rule again starts as a copy of the first one, and a copy of a slice in Go
    shares what the slice holds.
  - **Got through because:** the test of several goroutines used one extension, and not several.
  - **Fixed by** giving each reading a list of its own. The test fails without that, and runs with the race detector on every push.
- **F2. Some repeats took twice as long to fail for each letter added.** A token can now go back into what's in a repeat with a
  `?` or a `!`, as Raku can, so a text can be divided in very many ways, and each was tried. `token { <r>+? c }`, with `r` as
  `regex { a+ }`, reached the limit on steps with a few dozen a's. v0.16.0 tried one way, and took no time.
  - **Cause:** the change was checked for what it matched, and not for the work it took on a text that fails.
  - **Got through because:** the sweep's texts have up to eight letters, and the benchmarks have no such repeat.
  - **Fixed by** remembering each place that a repeat failed from, and trying it once. That was there already, for a repeat with a maximum of
    something that can match nothing. F11 has what this missed. `<r>+? c` now takes 29 ms to fail on 1,024 a's, where v0.16.0 took a hundredth of
    a millisecond. `TestStepsOfRepeatsThatGoBack` has 27 such repeats, those of F11 in it, each with a limit on its steps.
  - **What's still slower** than in v0.16.0 is in the CHANGELOG, as a **Slower** line, with how to avoid it. It's the cost of trying what Raku
    tries. The worst is a repeat whose captures a backreference or a code assertion reads, as how it got to a place
    then matters, and nothing can be remembered: 20 a's take 0.3 seconds.
- **F3. In a token, a list whose first item matched no text stopped there,** and never looked for a separator. So
  `token { [ a?? ]* % ',' b }` didn't match ",b", and Raku does.
  - **Since:** v0.15.0, which changed how a token keeps what's in a list. v0.11.0 to v0.14.0 matched it, and v0.10.2 didn't.
  - **Cause:** the loop stops at an item that matches nothing, as the rest would be the same. After the first item that isn't so,
    as a separator comes before the second and not before the first.
  - **Got through because:** the test that would have caught it makes patterns at random, and made few with both a separator and a
    repeat with a `?`. It was found when that test was given more kinds of repeat, to check F2. In 18,000 made-up grammars it
    then found no other difference.
  - **Fixed by** going on after the first item. Nine cases are compared with Raku.
- **F4. `&&'a'`, `&&(a)`, `&&[a]`, `&&\w` and `&&@l` were refused,** and work in Raku and in v0.16.0. Only `&&b`, with a letter
  straight after, should be.
  - **Cause:** Raku never matches a single `&` before those, and the same was assumed of `&&`.
  - **Got through because:** the sweep writes operators with a space on each side.
  - **Fixed by** refusing only a letter. A single `&` before the others is taken too, as it was in v0.16.0. That differs from Raku,
    which we think is wrong there, so it's a row in "Differences from Raku".
- **F5. A `:my` in a repeat's brackets made a token keep the choice beside it.** `token { [ :my $v = 'x'; a || ab ]+? c }` didn't
  match "abc", though it matched without the `:my`, and does in Raku. v0.16.0 didn't match either.
  - **Cause:** a part of a rule that sets a variable is wrapped in another that puts it back, and the new code didn't look inside that.
  - **Got through because:** it takes three things together, and the sweep tries every two. It was found by hand, while checking that F2's
    fix was safe with variables.
  - **Fixed by** looking inside. Fourteen cases are compared with Raku.
- **F6. What an error said to write instead was wrong in a `rule`.** For `<ident>` it said `<alpha> \w*`, where the space matches a space
  in the text. Eight pieces of advice had such a space. And for `<same>` it said `<?after (.)> $0`, which never matches.
  - **Got through because:** the advice was run in Raku only in a token, and some of it not at all.
  - **Fixed by** taking the spaces out, and running what it says in a token and a rule, in Raku and here, for all but the five pieces that are
    replaced by something other than a pattern.
- **F7. The CHANGELOG's Upgrading left things out.** It said that a word list changes straight after a `||`, and it does anywhere in
  the branch. It said to write `<?>` for an empty branch, which after a `|` never matched and now would. It didn't say that a `!` can lose a
  match as well as find one, nor that anything is slower. And for `@list:<name>` it said to add a space, which in a rule matches a space.
  - **Got through because:** each line was written from the example that led to the change, and not from what the code does.
  - **Fixed by** rewriting them, here and in 2027-0003, with each old and new form run on v0.16.0 and on this.
- **F8. Four bugs planted in the new code weren't noticed by any test:** a list of whole words after a `||` looking inside words, a name
  on a choice in a repeat with a `?`, the order of a rule's variants in an extension, and the `!` of a repeat in `EBNF`'s output. The code was
  right each time. Each has a test now, which fails with the bug planted again.
- **F9. Three differences from Raku weren't written down.** `\h` takes U+180E in Raku, `\w` takes 21 numbers that
  no character has, and `<-:C>` isn't quite `<print>`. The first two are a row in "Differences from Raku", and the last is beside the advice.

- **F10. Brackets inside a repeat's brackets were not kept in a token.** `token { [ [ a || ab ] ]+? c }` matched "abc", and doesn't in
  Raku or in v0.16.0. Raku lets what follows go back into what's repeated, and the inner brackets are kept as they would be anywhere else.
  - **Cause:** brackets that only group leave nothing behind when a grammar is read, so two pairs looked like one. And the first
    branches of a `||` weren't kept in such a repeat either.
  - **Got through because:** the sweep puts the pieces of syntax together in twos, and this is a repeat, a pair of brackets and a choice.
  - **Fixed by** noting where one pair of brackets is all that's in another. `TestNestedRepeatsMatchRaku` now compares 600 grammars that are
    three deep with Raku. 4,200 were compared when it was written, and none differed.
  - **The third review** found that it was still so with an adverb before the inner pair, as in `[ :!s [ a || ab ] ]+? c`, as `:s` and `:!s` leave
    nothing behind either. An adverb is now passed over, before the pair or after it, and 16 cases are compared with Raku.
- **F11. The fix for F2 missed some repeats, and the fix for F5 made another.** A repeat with a `:my` in its brackets took twice as long to fail
  for each letter, since F5's fix. So did a repeat in a `regex` of a call to a rule with a pattern list in it, or with one as its separator.
  40 a's reached the limit on steps.
  - **Cause:** a repeat that sets a variable remembered no failures, as what follows might use the variable. And only the repeat's own
    parts were searched for a pattern list.
  - **Got through because:** F2's fix was tested on the cases that had been reported, and F5's for what it matched and not for the work it took.
  - **Fixed by** remembering each failure with the values of the variables, and by following calls.
  - **The third review** found that the first of these then took 1.7 seconds on 1,000 a's, and stayed under the limit on steps, as each step did
    more. A failure was kept with the number of items before it, and in a repeat with no maximum that number makes no difference. Now it's left
    out, and the same takes 3 ms. A repeat of a choice without a `:my` is quicker too, at 1 ms. `TestStepsGrowWithTheLength` has four such repeats.
  - **The fourth review** found that a repeat with a minimum above one, as `<r> **? 8 c`, still took far longer for each letter added. Below its
    minimum a repeat can't end, so a failure there says nothing about a repeat with more items, and none was kept. Now it's kept for exactly as
    many items. 400 a's take 74 ms.
  - **Then every combination was tried,** rather than the cases reported: 22 repeats, with and without separators, of 14 things in 19 kinds of
    brackets, in a token and a regex. That's 42,720 grammars, each on 12, 24 and 48 letters that fail, here and in v0.16.0. At 48 letters or fewer,
    2,624 reached 400,000 steps in v0.16.0, and 1,422 do now. (`StepLimit` is ten million, so these are fewer than a program would allow.) Only 18 do now and didn't then. All of them are a repeat of `\w+ && [ <@name> ]`
    in a regex, where the time grows with the cube of the length. With `a+` in place of the pattern list, v0.16.0 already took at least that; the list it
    didn't go back into. That's the cost of matching as Raku does, and the CHANGELOG says so.
  - **The fifth review** was of that last fix, and asked for no change to the code. It found that the CHANGELOG overstated what those 18 take, which is
    corrected. It also found that a step costs more where failures are kept by count: with a minimum of 1,500, `[ a || aa ] **! 1500..* c` takes
    1.5 seconds to fail on 3,000 a's, and 8.6 seconds with a `:my` in the brackets, where v0.16.0 took a few milliseconds at most. With a minimum of
    20, 9,000 a's take 3 ms, and 0.2 seconds. It's left, as a minimum in the hundreds on such a repeat is rare, and the time doesn't double
    with each letter.
- **F12. Two more planted bugs weren't noticed:** remembering failures for `Exhaustive`, which would lose matches, and ignoring the variables.
  `TestFailuresThatMatter` fails with either. Of 12 that the third review planted, one more wasn't noticed that matters, and is covered too.

## Suspected and cleared

- **The kept failures of F2 might hide a match,** if a variable set in the repeat were different the second time.
  - **Checked by:** running 18,000 made-up grammars with the failures kept and not, and comparing what matched, the captures and the
    reports. The second review ran 253,000 more comparisons of its own. Once F11 was fixed, 18,000 more were run, in a third of which the
    repeat sets a variable that what follows can read, and 21,000 more once the last of the fixes was in. The third review ran 1.04 million, and
    the fifth 453,949, with every kind of minimum. None differed.
- **An extension might read a rule wrongly in one goroutine too.** The review tried each kind of rule, and found nothing.
- **Random grammars might crash it.** The review made 540,000, and none did. It looked at a sample of those that
  matched differently from v0.16.0, and each was a change that the CHANGELOG has.
  - **Not covered:** native grammars with an extension, diagrams, and Go 1.25.

## Tried and reverted

None.

## Left

- **A repeat whose captures are read,** and one that calls a `regex` with a repeat inside a repeat, are slow to fail. It's a gap in
  the reference, with what it would take.

## Checks

The code that matches was last changed in 22297fe. Only documents have changed since.

- **Tests:** the whole suite passes, with the results compared with Raku's, and `go vet`, `gofmt` and staticcheck find nothing. Its first run
  went over Go's limit of ten minutes, while the other checks here shared the computer. On its own it took seven.
- **Against Raku:** all of the sweep and all 58,590 grammars of `TestThreePiecesMatchRaku` pass.
- **Race detector:** `scripts/race.sh all`, which runs every test with it, passed.
- **Fuzzing:** `FuzzMatch` found nothing in 60 seconds. `FuzzCompile` and `FuzzEBNF` found nothing in 60 seconds each on e87c05d, before the last fixes.
- **Speed:** `BenchmarkParse`, `BenchmarkFindAll` and the others took 0.9 percent longer than in v0.16.0, which is within what varies from one run to
  the next, with the same memory. They were run before the fourth review's fix, which changes only repeats that go back.
- **Rehearsal:** jdc-lab's tests passed, and its pipeline's whole output, over 29,597 postings, was the same as with v0.16.0.
- **Design:** [DESIGN.md](../DESIGN.md) was reread. Every decision still stands.
- **Secrets and vulnerabilities:** gitleaks found nothing in the whole history, and govulncheck found nothing.
- **Reviewed by:** five sessions of Claude's that wrote none of the code, each in a copy of its own. The fifth looked at 22297fe, and asked for
  no change to the code.
- **CI:** it has to pass on the commit that's tagged, which is this record's last.

## Lessons

- **Some faults need three pieces of syntax together, and the sweep takes two.** These did:

  | The repeat | What was round the piece | The piece | Finding |
  |---|---|---|---|
  | a list in a token | a separator | one that can match no text | F3 |
  | one with a `?` or a `!`, in a token | a `:my` in the same brackets | a choice | F5 |
  | the same | brackets of its own | a choice | F10 |
  | one in a regex | a rule that calls it, or a separator | a pattern list | F11, for the time it took |

  Each has a repeat, something round the piece that decides whether its match is kept, and a piece that can match in more
  than one way. Every three in the syntax would take days, so `TestThreePiecesMatchRaku` has every combination of those
  three kinds of thing: 58,590 grammars. What differs from Raku is in "Differences from Raku" already.
- **A fix is checked for the work it takes, on a text that fails,** and not only for what it matches. F2 and F11 were both
  changes that matched as Raku does.
- **A finding is an example of a fault, and not the whole of it.** F11 took three reviews, as each fix was for the cases that had been reported, and the
  next review found one beside them. Trying every combination took six minutes. It should have been done after the first.
