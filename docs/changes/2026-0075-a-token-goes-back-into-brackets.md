# 2026-0075. A token goes back into brackets that hold `:!r`

**Status:** open

**Decisions:** D1 settled: it waits until the whole fault can be mended. D2 settled: `a+?` inside `&`
is mended with it.

**Origin:** roadmap 2026-0075

## Background

A token keeps the first way that each of its parts matches, and never goes back for another. `:!r`
turns that off, up to the end of its brackets. In Raku, what comes after the brackets can then send
the token back into them, so `token TOP { [ :!r a+ ] a }` matches "aa": `a+` takes both letters, and
gives one back. In grammar it can't, so this doesn't match. v0.13.2 has this fault.

The [roadmap's item](ROADMAP.md) has what's known: the grammars that differ from Raku, the cause, a
mend that was tried, and what to watch for. It moves here, as the plan, when work starts.

## Decisions

- [x] **D1.** Does it wait until the whole fault can be mended, with the brackets that the parser
  drops and `:` after brackets included? Yes, on 2026-12-31, as recommended. Otherwise what `:!r`
  does would depend on what's in the brackets, which is harder to explain than either.
- [x] **D2.** Is `a+?` inside `&` mended with it? Yes, on 2026-12-31, as recommended. The same
  function decides it, and Raku is clear about it.
