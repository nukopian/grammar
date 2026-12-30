# 2026-0062. A native match read by path

**Status:** shipped in v0.12.0

**Decisions:** in 2026-0061's
[record](2026-0061-a-grammar-says-which-match-it-gives.md): D6, a path reads the
same on both kinds of match; D8, it gives scalar data, made only for what it ends
at; D9, scalar's `Or` after a path, and `TextOr` after `Get`; and D12, `Get`
refuses the names a match keeps for itself.

**Origin:** roadmap 2026-0062

**Started:** 2026-12-29, from 032b319

**Finished:** 2026-12-29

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

## What happened

- **Outcome:** done as planned. `TestNativeAtMatchesScalar` reads 16,800 matches
  from `rakuCases` by every path each has, and by 13 paths on from each, there or
  not. Whatever a path gives is the same on both kinds of match: its data, its
  kind, what `Or` and `Exists` say of it, and that reading on from it makes
  nothing. `FuzzMatch` does the same, and as the paths are the same,
  `CheckPath` holds for both.
- **Measurements,** on an Apple M2, 2026-12-29 (`BenchmarkMatchAt`):

  | Reading | Time | Allocations |
  |---|---|---|
  | one piece of text, by a native `At` | 107 ns | 3 |
  | the same, by `Get` | 41 ns | 0 |
  | the same, by `At` on scalar data | 55 ns | 0 |
  | parsing pay, then four pieces, by `Parse` and `At` | 5.5 µs | 84 |
  | the same, by `ParseNative` and `At` | 2.4 µs | 31 |
  | the same, by `ParseNative` and `Get` | 2.2 µs | 19 |

- **Paths already read are kept,** as measuring said they should be: working out
  a path's steps each time made a read 310 ns and 12 allocations, and the parse
  3.3 µs. At most 4,096 are kept, as scalar does, so paths built from data can't
  fill the memory.
- **Changes from the plan:** a step that isn't there was to give the undef that no
  match gives. Scalar's own undef for one answers `Exists`, where that panics, so
  a missing step is now read from an empty hash or list, as scalar reads it. A
  test of something else found it, and the comparison now asks `Exists` too.
- **Suspected, and not so:** that filling a struct with a field called `from` or
  `made` would now panic, as it reads captures through `All`. It goes by the
  captures' names, not the fields', so it never asks for either.
- **Planted differences:** eight, and two were missed. One changes nothing, as an
  index has no name for a capture to have. The other let `At` turn off
  autovivification in the data an action keeps, which goroutines may share;
  `TestNativeAtKeepsTheirData` is there for it now.
- **Size:** M (3) was nearer an S (2). It took well under an hour.
- **What's left:** nothing here. Declaring a grammar native is 2026-0061, which
  has nothing left to wait for.
