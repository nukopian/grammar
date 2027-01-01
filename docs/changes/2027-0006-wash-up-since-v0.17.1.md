# 2027-0006. Wash-up since v0.17.1

**Status:** in progress

**Scope:** `v0.17.1..5b08758`, and this wash-up's commits after it. One change is in it, the clean-up,
[2026-0072](2026-0072-a-first-clean-up.md).

**Started:** 2027-01-01, from 5b08758

**Finished:**

## Background

The clean-up is five changes to how grammar's code is arranged. Two split large files, and keep what matches a text apart
from what reads a grammar. The third puts all that writes Raku's syntax, such as the text that an error message quotes, in
one place. The fourth is a test that no part of the code has forgotten a kind of node, which is what a grammar is made of.
The fifth replaces twelve functions for code assertions with five.

Each change had a review and a wash-up of its own before the next one was pushed, and what they found, F1 to F27, is in the
clean-up's record. This one looks at the five together, and compares them with v0.17.1.

## Findings

