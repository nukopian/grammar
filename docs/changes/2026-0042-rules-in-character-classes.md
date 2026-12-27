# 2026-0042. Rules in character classes

**Status:** shipped, unreleased

**Decisions:** None.

**Origin:** a gap in the reference's "Differences from Raku", taken up
with Iain's agreement on 2026-12-27

**Started:** 2026-12-27, on `develop`, from ca77545

**Finished:** 2026-12-27

## The plan

**Why:** a character class takes only built-in rules, such as `<+alpha>`.
A rule of your own in one, as `<+vowel +[0..9]>`, is an error when the
grammar compiles, where Raku takes any rule. A set of characters worth
naming is worth combining with others.

**Steps:** ask Raku what it does with rules in classes; add the cases;
make them pass; replace the row in "Differences from Raku".

**Done when** rules in classes match as Raku's do, checked in both
languages.

## What happened

- **Outcome:** done, against its Done when, with 20 cases in `rakuCases`.
- **How:** a class of sets, properties and built-in names is one test, as
  before, so grammars without a rule in a class run as they did. From the
  first rule on, it's built as Rakudo builds it: `+` is another branch of
  a `|`, so the longest wins, and `-` a lookahead for what mustn't be
  there. So a rule that matches two characters matches both,
  as in Raku.
- **More than the plan:** a grammar with its own `alpha` has it used in
  `<+alpha>`, as in Raku, where the built-in one was used before. That's
  known when the grammar compiles, so one case is left, listed as a
  difference: an extension compiled later, whose own `alpha` isn't used in
  its parent's classes.
- **Found by the wash-up:** at first the parts were tried in the order
  they're written, so `<[a] +two>`, with a `two` that matches "ab",
  matched only the "a" of "ab". Raku takes the longest. Random classes run
  in both languages found it: 2 of 2,400 differed, and none of 4,800 do
  now. The first 16 cases had missed it, as each had the longer part first,
  or parts of one character.
