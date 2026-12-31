# 2026-0065. `GoRe`, a regex from Go's own library

**Status:** open

**Decisions:** D1 open: build it now, or wait for a program that needs it? D2 open: its
name. D3 open: the pattern as text, or a `*regexp.Regexp`? D4 open: are `\w`, `\d`,
`\s` and `\b` Go's, or grammar's? D5 open: does it find any way in a lookbehind? D6
open: is it like `Re` in everything else?

**Origin:** roadmap 2026-0065

## Decisions

- [ ] **D1.** Build it now, or wait for a program that needs it? It's for patterns you
  can't vouch for, and for regexes that a Go program already has, and no program that
  uses grammar has asked for either. What has changed is v0.13.0: a `Re` that repeats a
  repeat, beside something else in a lookbehind, can now run past `scalar.RegexTimeout`.
  `(?>…)` mends that where it's met. *Recommended:* settle the rest, and leave it an
  idea until a program needs it. It's M, and now has no hard part.
- [ ] **D2.** What's it called? `GoRe` says whose syntax it takes, and sits beside `Re`.
  `RE2` names the engine it comes from, which fewer people know, and `SafeRe` promises
  too much, as a search can still be slow (see What's known). *Recommended:* `GoRe`.
- [ ] **D3.** Does it take the pattern as text, or a `*regexp.Regexp`? grammar has to
  compile forms of its own from it, for `:i` and for what's on either side. From a
  `*regexp.Regexp` it can get the text back, with `String`, but not whether `Longest`
  was called, so it would match differently without a word. *Recommended:* text, and
  one that's not valid panics, as `Re`'s does. For a regex a program already has, write
  `GoRe(x.String())`.
- [ ] **D4.** Are `\w`, `\d`, `\s` and `\b` Go's, which know only ASCII, or grammar's?
  With Go's, `\w+` stops at the "é" of "café", and `\s` misses a no-break space, which
  postings do use. Changing them would mean rewriting the pattern, and then it
  isn't the regex the program has. *Recommended:* Go's, as they are, with a row in the
  reference: write `[\p{L}\p{N}_]` for a letter of any kind.
- [ ] **D5.** In a lookbehind, does it find any way to end at the place, as everything
  else written there does, or keep its first match? *Recommended:* any way. A
  `<!after …>` that misses one is what v0.13.0 mended, and it's far simpler here than it
  was for `Re` (see What's known).
- [ ] **D6.** Is it like `Re` in everything else? That is: one match at a place, its
  first; the length of that match for the order of a `|`; `:i` from round it; a comment
  in its place in `EBNF`; and Go only, with nothing in the grammar's own syntax.
  *Recommended:* yes, so that a program can put one in place of the other, and only
  the regex's own rules differ.

## What's known

- **The text on either side isn't hard after all.** The roadmap said that it was, as
  Go's `regexp` can't start partway through a text and see what came before. But its
  assertions, `\b`, `^`, `$` and their kin, look only at the one character on each side.
  So it can be given the text from one character early, with `\A(?s:.)` before the
  pattern. To ask whether it matches just the text from one place to another, it's
  given one character more, with `(?s:.)\z` after. That was tried on 2026-12-31 with 17
  patterns, over every stretch of short texts made up at random, 600,000 in all: each
  answer was the one Go gives for the whole text. That's also the whole of a
  lookbehind: `GoRe` needs none of `Re`'s regexes for each length, nor its reading back.
- **It's about as fast as `Re` for an ordinary pattern.** `\d+(?:,\d{3})*` in a line of
  pay, on an Apple M2:

  | | It matches | It doesn't |
  |---|---|---|
  | `Re`, with regexp2 | 300 ns | 74 ns |
  | Go's, reading grammar's characters one by one | 250 ns | 76 ns |
  | Go's, given a string | 108 ns | 39 ns |

  Making the string at each place took 560 ns, so it would have to be made once for a
  text. Reading one by one needs no string, and the reader can give places in grammar's
  own terms.
- **It can't run away at one place,** as its time goes up with the length of the text
  and no faster: `(?:\w+\s?)+;` fails on 22 letters in 4 µs, compiling and all. A search
  still tries it at every place, so over a long text it can take the square of its
  length.
- **`(?i)` in Go matches a few characters that aren't ASCII,** such as the Kelvin sign
  for "k".
