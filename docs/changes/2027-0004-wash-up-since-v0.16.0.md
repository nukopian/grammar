# 2027-0004. Wash-up since v0.16.0

**Status:** in progress

**Scope:** `v0.16.0..1ab18c9`, and the commits of this wash-up after it. The code in it is
[2027-0003](2027-0003-every-pair-of-raku-syntax.md)'s, which makes grammar match as Raku does in many places where it didn't.

**Started:** 2027-01-01, from 1ab18c9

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

F1, F2, F4 and F5 are faults in the work being checked, so no release has them. F3 is in v0.15.0 and v0.16.0.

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
    something that can match nothing. `<r>+? c` now takes 29 ms to fail on 1,024 a's, where v0.16.0 took a hundredth of
    a millisecond. `TestStepsOfRepeatsThatGoBack` has 12 such repeats, each with a limit on its steps.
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

## Suspected and cleared

- **The kept failures of F2 might hide a match,** if a variable set in the repeat were different the second time.
  - **Checked by:** running 18,000 made-up grammars with the failures kept and not, and comparing what matched, the captures and the
    reports; and by hand with `:my` in four such repeats. A repeat with a variable in it keeps none.
  - **Not covered:** made-up grammars with a `:my` in the repeat itself.
- **An extension might read a rule wrongly in one goroutine too.** The review tried each kind of rule, and found nothing.
- **Random grammars might crash it.** The review made 540,000, and none did. It looked at a sample of those that
  matched differently from v0.16.0, and each was a change that the CHANGELOG has.
  - **Not covered:** native grammars with an extension, diagrams, and Go 1.25.

## Tried and reverted

None.

## Left

- **A repeat whose captures are read** is slow to fail, as F2 says. It's a gap in the reference, with what it would take.

