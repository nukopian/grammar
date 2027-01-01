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

## Findings

None yet. The review is under way.
