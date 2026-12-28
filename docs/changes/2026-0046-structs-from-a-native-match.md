# 2026-0046. Structs filled from a native match

**Status:** shipped in v0.10.0

**Decisions:** settled as D6 in [2026-0045's record](2026-0045-native-matches-and-actions.md):
a field that converts its own text is given the match's.

**Origin:** roadmap 2026-0046

**Depends on:** 2026-0045

**Started:** 2026-12-28, from e5ee1b4, on the branch
`experiment/2026-0046-structs-from-native-matches`

**Finished:** 2026-12-28

## The plan

**Serves:** speed

**What:** `ToNative[T](m)` and `ToAllNative[T](ms)`, which fill a T from a
native match as `To` and `ToAll` do from a scalar one: each capture from its
made value, or else its captures, or else its text. A field whose type has
`UnmarshalText` is given the match's text, even where the match has
captures, which `To` refuses.

**Why:** `To` first reduces a match to scalar values, then reads those into
the struct, about 1.6 µs of a pay parse; and a native match has to be made
scalar for it first.

**Not one call that parses too,** as the roadmap and 2026-0045's sketch,
`Into[Pay](g, text)`, had it. Taking a match, as `To` does, it works with
all four native calls and their options, where the other would need a form
for each.

**What's known:** the rules are scalar's `Decode`, which matches keys to
fields as `encoding/json` does, and converts as Perl does where Perl
wouldn't warn. Its list of a struct's fields isn't exported, so grammar
needs its own. The common cases can be done directly, and anything else
left to `Decode`, on the part of the match concerned, so that the rules
stay scalar's.

**Steps:**

1. The two functions, with errors that say where, as `To`'s do.
2. A test that they give what `To` and `ToAll` give, value or error, over
   many shapes of struct and every Raku case; and what D6 adds. Planted
   bugs, and a fuzz target for the conversions done directly.
3. The comparison with Participle, with the struct filled this way.
4. A recipe, the reference and the CHANGELOG.

**Done when** it gives what `To` gives wherever `To` gives a value, and the
comparison with Participle has been measured again.

## What happened

- **Outcome:** done, against its Done when. `TestToNativeMatchesTo` compares
  `ToNative` and `ToAllNative` with `To` and `ToAll`, value or error, over
  400,000 times: about 50 types, over a grammar made to fill them, with
  actions that return thirty kinds of value, and over every Raku case.
- **Against Participle,** medians on an Apple M2 with Go 1.26:

  | Job | Participle | `ParseErr` or `FindAll`, and `To` | Native, by hand | Native, `ToNative` |
  |---|---|---|---|---|
  | Parse pay into a struct | 5.6 µs, 91 allocations | 8.5 µs, 140 | 2.0 µs, 26 | 2.3 µs, 30 |
  | Find pay in a 4 KB posting | 11.4 µs, 141 | 31.5 µs, 278 | 22.3 µs, 38 | 21.6 µs, 44 |

  The figures by hand are 2026-0045's, from an earlier run. So `ToNative`
  costs about 0.3 µs a parse more than writing the code yourself. Alone, on
  a match with no actions, it takes 0.55 µs where `To` takes 4.3.
- **Planted bugs:** of the first ten, the tests missed three. One was in a
  check that did nothing, that a number has one point, as Go's own reading
  refuses two, so it was taken out. The others needed a list that fills an
  array already filled by another capture, and two embedded structs with
  the same field: both are now cases.
- **Found by the comparison:** `ToAllNative` left a match that isn't one at
  zero without asking the type, where `ToAll` gives a type that reads JSON a
  null. It can only happen with a slice put together by hand.
- **Settled on the way:** a type that reads both JSON and text is given its
  captures as JSON first, as `To` gives them, and the text only if it
  refuses. Otherwise a type `To` fills would have been filled differently.
- **Copied from scalar:** how a struct's fields are listed and matched to
  names, about 80 lines, as scalar doesn't export it. The test compares the
  copy's results with scalar's.
- **Found in the wash-up:** a field of type `Match` was left empty without a
  word; it now keeps its capture.
- **What's left:** nothing planned.
