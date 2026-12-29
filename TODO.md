# To do

## Settle what `:` after a bracket does

**From:** grammar's session, 2026-12-29 (grammar 753e5a3139c65367c45afcf6901a64ae104664ef)
**Waiting on:** Iain's decision, below

Raku can still go back into a bracket with a `:` after it, where grammar
can't: `[ a+ ]: ab` matches "aab" in Rakudo 2025.11, and doesn't here. It was
found while comparing `Exhaustive` with Raku's `:ex` (roadmap 2026-0054).

What's known, from `"aab".match(…)` in Raku:

- **It matches,** so the `:` did nothing, for `[ a+ ]: ab`, `[ a* ]: ab`,
  `[ a a? ]: ab` and `[(a+)]: ab`.
- **It doesn't match,** as here, for `a+: ab`, `(a+): ab`, and brackets that
  hold alternatives: `[ a | aa ]: ab`, `[ aa || a ]: ab` and
  `[ b | a+ ]: ab`.

**To decide:** match Raku, or list it as a difference. Recommended: list it.
A `:` that sometimes does nothing looks like a fault of Rakudo's, not
something a grammar would rely on, and matching it would make `:` harder to
explain.

**Steps, to list it:** a row under "Differences from Raku" in
`docs/REFERENCE.md`, and its case in `rakuDifferences`
(`differences_raku_test.go`). **To match Raku:** the `commit` nodes made in
`quantifier` (`syntax.go`), with the forms above added to `rakuCases`
(`raku_test.go`).

**Done when** `TestDifferencesFromRaku` or `TestMatchesRaku` covers it.
