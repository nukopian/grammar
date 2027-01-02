# 2027-0016. A clean-up of how repeats are matched

**Status:** open

**Decisions:** D1 settled: a way of matching a repeat is taken out only if it saves nothing.

**Origin:** roadmap 2027-0016, suggested by the [wash-up since v0.18.0](2027-0015-wash-up-since-v0.18.0.md)

## Background

A repeat is a part of a rule that can match several times, such as `x+` or `x ** 2..5`. grammar has five ways to match
one, and chooses between them by what's repeated and where. Some are there to be quick in a common case, and some to
match as Raku does where a repeat can give back what it took.

## Decisions

- [x] **D1.** Should a way of matching be taken out if it saves only a little? No, unless nothing gets slower, on
  2027-01-02, as recommended. Each one is measured first, and those that save nothing are taken out. Nothing may
  get slower, which comes before having fewer of them.
