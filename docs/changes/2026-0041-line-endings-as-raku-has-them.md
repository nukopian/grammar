# 2026-0041. Line endings as Raku has them

**Status:** shipped, unreleased

**Decisions:** D1 settled: the lines follow Raku, and the characters stay
as they are in the text.

**Origin:** roadmap 2026-0041, found rewriting the reference
([record](2026-0039-the-reference-as-the-map.md))

**Started:** 2026-12-27, on `develop`, from 01c879e

**Finished:** 2026-12-27

## Decisions

- [x] **D1.** How closely should lines follow Raku, where `\r\n` is one
  character, and `\r`, vertical tab, form feed, U+0085, U+2028 and U+2029
  end a line too? Settled by Iain on 2026-12-27, as recommended: `\n`,
  `\N`, `^^` and `$$` follow Raku, with `\n` taking `\r\n` whole, but
  `\r\n` still counts as two characters in `from` and `to`, and `.` or
  `\s` matches one of them. Reading it as one would match Raku fully, but
  positions would no longer count the text's own characters, and it
  touches how all text is read.

## The plan

**Why:** on text with Windows line endings, `$$` doesn't match before
`\r\n`, and `\N+` takes in the `\r`, without a word. Scraped postings may
well have them.

**Steps:** ask Raku about each line ending with each of the four; write
the cases as tests that fail; make them pass; replace the row in
"Differences from Raku" with what's left.

**Done when** the four behave as Raku's do on each line ending, checked
in both languages.

## What happened

- **Outcome:** done, against its Done when. `TestLineEndingsMatchRaku`
  runs 23 claims with each of eight line endings, in both languages. 111
  of the 184 failed before the change. Raku agreed with all of them.
- **A second difference, not listed before:** `$$` doesn't match at the
  end of a text that ends with a line ending, in Raku, as the last line
  has ended already. grammar matched there. It follows Raku now.
- **More than the plan:** the line and column in a failure report count
  lines the same way, and what was found stops before a `\r\n`, rather
  than taking in the `\r`.
- **How:** a class written with `\n` that has both `\r` and `\n` in it
  takes the pair whole, so a repeat of one can be two characters wide, and
  isn't given back by width as other classes are. `\s`, `\v` and `.` still
  take one at a time, which is the difference that's left.
