# 2026-0075. A token goes back into brackets that hold `:!r`

**Status:** shipped in v0.15.0

**Decisions:** D1 settled: it waits until the whole fault can be mended. D2 settled: `a+?` inside `&`
is mended with it. D3 settled: `:` after brackets stays as it
is, which is a difference from Rakudo that the reference already had.

**Origin:** roadmap 2026-0075

**Started:** 2026-12-31, from 8370014

**Finished:** 2026-12-31

## Background

A token keeps the first way that each of its parts matches, and never goes back for another. `:!r`
turns that off, up to the end of its brackets. In Raku, what comes after the brackets can then send
the token back into them, so `token TOP { [ :!r a+ ] a }` matches "aa": `a+` takes both letters, and
gives one back. In grammar it can't, so this doesn't match. v0.13.2 has this fault.

## Decisions

- [x] **D1.** Does it wait until the whole fault can be mended, with the brackets that the parser
  drops and `:` after brackets included? Yes, on 2026-12-31, as recommended. Otherwise what `:!r`
  does would depend on what's in the brackets, which is harder to explain than either.
- [x] **D2.** Is `a+?` inside `&` mended with it? Yes, on 2026-12-31, as recommended. The same
  function decides it, and Raku is clear about it.
- [x] **D3.** Does `:` after brackets do as Rakudo does? No, on 2026-12-31, as recommended. `:` after a
  part of a `regex` stops the regex going back into it. D1 took `[ :!r a+ ]: a` for part of this fault,
  and it's a different matter: in Rakudo 2025.11, `:` does nothing after most brackets, in a `regex` too.
  Raku's design document, Synopsis 5, says that it should, as brackets are one atom, and a regex that
  relies on `[ ... ]:` to fail quickly could become very slow. The reference already had this among its
  differences from Raku, with the same reasons and a test, which was missed when the question was asked.

## The plan

**Serves:** Raku

**What:** inside a token, `:!r` in brackets should let the token go back into those brackets and try
another way of matching what's there, as it does in Raku. It doesn't. It's to be mended after
v0.14.0, which has the fault, as v0.13.2 does.

**Why:** a token keeps the first way that each of its parts matches, and never goes back for another.
`:!r` turns that off, up to the end of its brackets. It's how you'd let one part of a token give
something back without making the whole rule a `regex`, and in grammar it does nothing for what comes
after the brackets:

| The body of `token TOP` | Text | Raku | grammar |
|---|---|---|---|
| `[ :!r a+ ] a` | aa | matches | doesn't |
| `$<x>=[ :!r a+ ] a` | aa | matches | doesn't |
| `[ :!r [ab\|a] c? ] b` | ab | matches | doesn't |
| `[ :!r [ab\|a] ] b` | ab | matches | doesn't |
| `[ :!r a & [ab\|a] ] .*` | ab | matches | doesn't |
| `[ :!r a+ ]: a` | aa | matches | doesn't |
| `[ a+? & \w+? ] b` | aab | matches | doesn't |
| `:!r a+ a` | aa | matches | matches |
| `[ :!r ab \| a ] b` | ab | doesn't | doesn't |
| `( :!r a+ ) a` | aa | doesn't | doesn't |
| `[ :!r a+ ]? a` | aa | doesn't | doesn't |

Raku is Rakudo 2025.11. This command asks it about the first row:

```sh
raku -e 'grammar G { token TOP { [ :!r a+ ] a } }; say G.parse("aa")'
```

Nothing tells you that this has happened: the grammar compiles, and a text that should match doesn't.
Until it's mended, put `:!r` outside the brackets, where it covers what follows too, or make the rule
a `regex`.

**How it was found:** by a check in the wash-up of v0.14.0 ([record](2026-0074-wash-up-since-v0.13.2.md)),
which printed random lookaheads and read them back as grammars. One had `:!r` before `&`, and matched
differently with brackets in another place. `&` turned out to have nothing to do with it. The Raku
tests had missed it, as the only one of their cases with `:!r` has nothing after the brackets.

**The cause:** in `node.go`, `step` matches one part of a token. It keeps the part's first match, unless
`extendable` says that the part can be asked for more. `extendable` says so only for a repeat that takes
as little as it can, such as `a+?`, and doesn't ask whether `:!r` is over the part. It also doesn't look
inside `&`, which is the seventh row.

**What's been tried,** on 2026-12-31, in a copy that wasn't kept. `extendable` was made to say yes for a
`:!r` that isn't straight over a choice, and to look inside `&`. Of 40 grammars tried in both languages,
28 gave a different answer from Raku's before the change, and 6 after it. None matched where Raku didn't.
The whole test suite passed. Those left are of two kinds:

- **Brackets that the parser drops.** Raku goes back into `[ :!r [ab|a] ]` and not into
  `[ :!r ab | a ]`. In grammar's tree, both are a `:!r` over a choice, as brackets that only
  group aren't kept. The parser would have to keep that these were there. The same goes for a side of
  `&` that is only a choice in brackets.
- **`:` after the brackets,** as in the sixth row.

**What to watch for:**

- **The speed-ups.** `fastPaths` in `node.go`, and what `starts.go`, `needs.go` and `lookbehind.go`
  work out, assume that a token keeps its first match. The tests that turn each speed-up on and off
  need grammars with `:!r` in brackets, and `FuzzMatch` leaves `:!r` out today.
- **Tokens that get slower.** A token with `:!r` in brackets will try more ways, as it was asked to.
  Others should take the same number of steps as before, which has to be measured.
- **Grammars that change.** A text that didn't match may now match, or be split into its captures
  differently. The CHANGELOG's Upgrading needs a line for it, opening "Behaves differently".

**Steps:**

1. Put the table's grammars in `rakuCases`, and see the right ones fail.
2. Compare random grammars that have `:!r` in brackets with Raku, a few hundred at a time in one Raku
   program, to learn what sends a token back and what doesn't before deciding how to write it.
3. Have the parser keep that a choice was in brackets of its own, where `:!r` is over it.
4. Change `extendable`, and whatever else step 2 shows.
5. Check each speed-up on and off with `:!r` in brackets, and let `FuzzMatch` make such grammars.
6. Count the steps that ordinary grammars take, before and after, and run the benchmarks.
7. Take the gap out of the reference, and write the CHANGELOG's lines, Upgrading's included.
8. Rehearse on both programs that use grammar.

**Done when:** every row above is a case in `rakuCases` and gives what Raku gives, as do random grammars
with `:!r` in brackets, compared with Raku; the speed-ups change nothing for them; a grammar without
`:!r` or `&` takes the same steps as in v0.14.0; and the gap is gone from the reference.

## What happened

- **Outcome:** what's under `:!r` in brackets now gives way to what comes after them, as in Raku, and
  so does `a+?` on a side of `&`. Every row of the table does as Raku does but the one with `:`, which
  stays different on purpose (D3).
- **The change is a few lines in `extendable`,** and the parser didn't have to change. The plan took
  `[ :!r [ab|a] ]` and `[ :!r ab | a ]` for the same tree. They aren't: the parser puts the `:!r` round
  the whole choice in the first, and on each branch in the second. The mend that was tried first had
  left out every choice straight under `:!r`, which is why it missed those.
- **Raku's rule** turned out to be simple. A token commits to a choice, a repeat, a capture and a call,
  each by itself. It never commits to brackets, `&`, `~` or `$<name>=[ ]` as such.
- **Compared with Raku:** 24 grammars were added to `rakuCases`, and `TestRandomRatchetMatchesRaku`
  makes 300 random ones on every run. On v0.14.0's matcher, both tests fail. In a longer run, 6,000
  random grammars on 14 texts each, about 84,000 parses, never differed from Raku in what matched. Six
  of those parses differed in their captures, for a fault that has nothing to do with `:!r`: see What's
  left.
- **Speed:** for every case in the Raku tests, the steps taken are the same as with v0.14.0's matcher,
  but for the grammars with `:!r` in brackets and the one with `+?` beside `&`. `BenchmarkParse` and
  `BenchmarkFindAll` take the same time.
- **Fuzzing:** `FuzzMatch` now makes grammars with `:!r`, on texts of up to ten characters, and found
  nothing in 70 seconds. It checks that the speed-ups change nothing.
- **The programs that use grammar:** neither has `:!r` or `&` in a grammar, and all their tests pass on
  the new code. jdc-lab's whole output is compared before the release, as always.
- **What's left:** `$<x>=[ (a) ]` captures `$<x>` and, in Raku, `$0` as well. grammar gives only `$<x>`,
  if there's nothing else in the brackets. v0.14.0 does this too. It was mended just after, as roadmap
  2026-0076.
- **Put right before the release:** the wash-up, [2026-0077](2026-0077-wash-up-since-v0.14.0.md), found that
  a repeat which needs two items or more could go back into one it had matched, and that Raku doesn't
  commit to the last branch of `||`. So Raku's rule above is right for `|` and not for that branch, and
  the longer run described above should have shown it.
