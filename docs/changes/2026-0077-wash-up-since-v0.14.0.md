# 2026-0077. Wash-up since v0.14.0

**Status:** in progress

**Scope:** `v0.14.0..36a38b2`, and the commits of this wash-up after it. The code in it is 2026-0075's, which
lets a token go back into brackets that hold `:!r`, and 2026-0076's, which gives `$<x>=[ (a) ]` both its
captures.

**Started:** 2026-12-31, from 36a38b2

## Background

A token keeps the first way that each of its parts matches, and never goes back for another. `:!r`
turns that off, up to the end of its brackets. In v0.14.0, what came after the brackets couldn't send the
token back into them, as it can in Raku. `extendable`, in `node.go`, is the function that says which
parts of a token can be matched another way, and it's what changed.

In Raku, `$<x>=[ (a) ]` captures what's in the brackets as `$<x>`, and what's in the parentheses as
`$0`. In v0.14.0 it captured only `$<x>`, so the captures after it had the wrong numbers.
