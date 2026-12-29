# 2026-0062. A native match read by path

**Status:** in progress

**Decisions:** in 2026-0061's
[record](2026-0061-a-grammar-says-which-match-it-gives.md): D6, a path reads the
same on both kinds of match; D8, it gives scalar data, made only for what it ends
at; D9, scalar's `Or` after a path, and `TextOr` after `Get`; and D12, `Get`
refuses the names a match keeps for itself.

**Origin:** roadmap 2026-0062

**Started:** 2026-12-29, from 032b319

## The plan

**Serves:** speed

**What:** `At` and `TextOr` on a native match, and a `Get` that panics for `~`,
`from`, `to` and `made`.

**Why:** reading a path in one go, and carrying on when part of it is missing, is
what makes scalar data forgiving. A native match has only a `Get` for each step.

**What's known:** `scalar.AtSteps` reads a path into its steps, as `CheckPath`
uses it, so the two can't read one differently. A capture that can match more
than once is a list, even when it matched once or not at all, and the match knows
which those are. A sketch took 93 ns for a piece of text, where `Get` took 43.

**Steps:**

1. `At` walks the steps through the native match, and makes scalar data for
   the text, place, made value, capture or list it ends at. Anything past a made
   value is scalar's to read.
2. `TextOr`, and the panic in `Get`, naming the method to use. `All` has the
   same names to refuse.
3. Compare `At` on a native match with `At` on scalar data in
   `TestNativeMatchesScalar` and `FuzzMatch`: every path the match has, and those
   that aren't there, are malformed, or index a list from its end or past it.
   Plant differences to see them noticed.
4. Measure it against `Get`, and against `Parse` and `At`. Keep the steps of
   paths read before only if parsing them shows as a cost.
5. A recipe, with a `*string` field for a capture that may be missing; the
   reference, its gap closed; the CHANGELOG, with Upgrading; and the design page.

**Done when:** a path gives the same on both kinds of match, for every capture
and made value in `rakuCases`, and `CheckPath` holds for both.
