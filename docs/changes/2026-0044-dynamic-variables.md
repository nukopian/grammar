# 2026-0044. `:my` and dynamic variables

**Status:** shipped, unreleased

**Decisions:** settled in [2026-0008's record](2026-0008-rule-parameters-and-dynamic-variables.md),
which has some of what Raku does too.

**Origin:** roadmap 2026-0044, split from 2026-0008

**Finished:** 2026-12-27

**Started:** 2026-12-27, on the branch `experiment/2026-0044-dynamic-variables`,
from `develop`

## The plan

**Serves:** Raku

**What:** `:my $x = …` in a rule, and `:my $*CUR = …`, which every rule
it calls can see, as in Raku, with `With("CUR", "£")` to supply one from
Go.

**Why:** a value that many rules need, such as a currency, without
passing it through each one between. Protos need it too, as Raku doesn't
pass their arguments on.

**What's known,** asked of Rakudo 2025.11 on 2026-12-27, beyond what
2026-0008's record has:

- A rule has one set of variables, whatever group they're declared in:
  one declared in a `[ … ]`, a `( … )` or a `<?before …>` is there after
  it.
- A dynamic variable hides the caller's from the start of the rule that
  declares it, though it has no value until the `:my` is reached.
- `:my $*C` twice in a rule is one variable, with a warning. `:my $x;`,
  with no value, leaves the one it has.
- `:my` doesn't make captures ready: `<q> :my $x = $<q>;` needs a `{}`.
- `~$<q>` is the text, or "" if there's no capture, where `$<q>` is then
  nothing.
- A space after a `:my …;` in a `rule` matches nothing; one before it is
  as after any atom.
- A `$*X` that isn't there can be passed on or assigned. Using it dies.
- Backtracking past a `:my` doesn't undo it, so `[ a :my $x = 'x'; z || a ]
  "[$x]"` matches "a[x]", from the branch that failed.
- A parameter can be dynamic too: `token a($*C)`.

**Steps:**

1. Work on a branch, with the benchmarks from before.
2. The cases in `rakuCases`, with Raku saying what's right.
3. The variables in force stay a list that's never changed, each now
   holding its caller's, for a `$*X` to be looked up through. A `:my` puts
   a changed copy in its place. Whatever commits to a match and then fails
   puts back the one it started with.
4. The parser: `:my`, `$*X` wherever `$x` goes, and errors for what's left
   out.
5. `With`, and the builder's `My`; an error for a `$*X` that isn't there.
6. The fuzz tests, and random grammars compared with Raku.
7. Benchmarks: grammars without variables as fast as before.
8. Recipes, the reference, the differences, the gap and the CHANGELOG.

**Done when** both work as Raku's do, with cases in the Raku tests, a
dynamic variable that isn't there is an error that says so, and the
reference's gap is gone.

## What happened

- **Outcome:** done, against its Done when. 31 grammars in `rakuCases`
  match as Raku's do, and the gap is gone.
- **Random grammars were compared with Raku:** 1,600, with variables
  declared, hidden, passed on and read three rules deep. About 1,090 of
  them matched something, and none differed.
- **Grammars without variables are as fast as before,** within noise, on
  seven benchmarks, six runs each. The first version wasn't: `Parse` was 5%
  slower and searches 1 to 3%, as every node that commits to a match put
  the variables back if what followed failed. Now only the nodes with a
  `:my` in them do, each wrapped as its rule is added. The two versions gave
  the same on about 230,000 random matches, once that comparison had found a
  mistake in the second.
- **The tests were tested:** each line that puts variables back was taken
  out in turn. Several went unnoticed at first, so harder cases were added,
  until taking out any of the 11 makes a test fail.
- **A new difference:** Raku doesn't undo a `:my` when it backtracks past
  it; grammar does. Iain settled on keeping it so, on 2026-12-27. A value
  left by a branch that failed is one no part of the match set, so a rule
  can match on it with nothing to show why: `[ '£' :my $*PER = 'year'; <n> k
  || '£' <n> ] <per>` matches "£300 a year" in Raku. D8 left out assigning
  in a block for the same reason.
- **What copying Raku would take:** by reading the code, not by trying it,
  changing the variable in place, and taking out what puts it back, about
  an S (2). It would cost grammars without variables nothing. `|` would
  still differ, as grammar tries every branch where Raku picks by
  declarative prefix, so 2026-0020 to 2026-0022 would have to come first.
  The speed-ups aren't an obstacle: the one that skips a `|`'s branches is
  already off where a `:my` is in them.
- **A fault in Rakudo 2025.11 isn't copied:** when it backtracks into a
  `regex`, the variables that rule declared have lost their values. It's
  the one 2026-0043 found with arguments, and is listed with it.
- **Changes from D7:** a dynamic variable's name has its `*` in Go,
  `My("*CUR", …)` and `Var("*CUR")`, as a rule can have a `$CUR` too.
  `With("CUR", …)` needs none, as it gives only dynamic ones.
- **More than was planned:** a dynamic parameter, `token f($*CUR)`; `~$<q>`
  as a value; and `*VariableError`, the error D5 asks for.
- **What's left:** the gap for more kinds of parameter and variable.
- **The wash-up before v0.8.0** found that searching for a list's phrases
  had slowed by 5 percent, which the benchmarks here missed. It was the
  check for a `:my` in `mode`'s match, which every grammar with an adverb
  or a pattern list goes through. Its path is now a method of its own,
  and the search is as fast as in v0.7.0.
