# 2027-0001. Passing on any capture

**Status:** open

**Decisions:** D1 settled: a capture made more than once is joined with spaces, as Raku does.

**Origin:** roadmap 2027-0001

## Background

A rule can take a value, and the rule that calls it can pass it text that has already been matched, as in
`<close($<q>)>`. The same text can be put in a string, as in `"$<q>"`. Two kinds of capture can't be used in
either way yet: one that's made more than once, as `<q>+` does, and one from outside the `( … )` that it's used in.

## Decisions

- [x] **D1.** Should a capture made more than once be joined with spaces, as Raku does? Yes, on 2027-01-02, as
  recommended, as Raku is what grammar follows. It can surprise: where `<q>+` matched "ab", a letter at a time,
  what's passed on is "a b". The reference will say so. This is for a string too, as Raku does the same there:
  `<q>+ "-" {} "$<q>"` matches "ab-a b" in Rakudo 2025.11, and not "ab-ab".
