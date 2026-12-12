# 2026-0026. Phrase needs

**Status:** in progress

**Decisions:** None.

**Origin:** roadmap 2026-0026

**Started:** 2026-12-12, in `experiment/2026-0026-phrase-needs`

## The plan

As the roadmap had it:


**Serves:** speed

**Size:** M (3)

**What:** needs as strings as well as characters, so that `Find` and
the rest reject a text with none of the phrases every match needs: a
word list needs one of its phrases' first words, a literal itself, in
any case under `:i` or `FoldCase`, and an alternation the union of its
branches'. The text is checked for them before it's read into runes, as
needs of characters are (roadmap 2026-0023).

**Why:** a word list's needs are only its phrases' first letters,
which most lines of prose hold, so jdc-lab still checks by hand for a
phrase's first word, or a day's first letters, before its pattern and
schedule grammars; those checks save about 30% of its time (2026-11-08).
Schedule's check may not be matched: it passes a line only if it has a
digit, a day's first three letters, or "M", "F" and "-" all present,
for "M - F", and an alternation needs the union of its branches', so
that branch could weaken Schedule's needs to a single common letter or
"-". Pattern's word list should gain fully.

**Done when** jdc-lab's `MayHold` check for its pattern grammar can go,
and its check for its schedule grammar only if that grammar's needs stay
as sharp as the check (an "M - F" branch's needs kept sharp, or the
check kept, and why), each measured with jdc-lab's
`BenchmarkFindSamples`, with its output unchanged, not assumed; behind
a switch with a differential test and a planted bug; and the
reference's gap is gone.


**What's known now (2026-12-12):** jdc-lab's sieve, which places an
ad's lines, asks each line about its cues: grammars of a word list of
phrases, a pattern list, or both, searched with `Find`. Profiled over
3,000 ads, those searches were 1.34 s of the sieve's 3.40 s (39%); there
were 718,049 of them, over 63,851 distinct lines, and 98% found nothing.
Each cue can start at almost any letter, and needs one of almost any
letter, so each search tries almost every position. Matching phrases
was 0.17 s of it; most of the rest was trying each position.

A phrase's first word is often a common one in the lab's cues ("to find
out more", "we'd love to hear from you", "if you"), which almost every
line holds. So each phrase will need its longest word instead, which,
like the first, every match of it holds.

**Steps:**

1. Work out phrase needs beside the character needs, as `needs.go`
   does: a literal of two characters or more needs itself; a word list
   needs, for each of its phrases (plurals included), the phrase's
   longest word, a run of characters between spacing; a sequence the
   best of its items' needs; an alternation, a pattern list and a
   repeat as character needs do. Under `:i` or `FoldCase`, in any case.
2. Answer only for ASCII text, as `rejects` does: NFC leaves it as it
   is, and its case folds within ASCII. A phrase with a character that
   isn't ASCII can't match ASCII text, so it adds nothing; a literal
   that isn't ASCII, under `:i`, needs nothing, as the Kelvin sign
   matches "k".
3. Check the text for any of them in one pass, by their first
   character, in `rejects`, after the character needs.
4. Behind a switch, `skipPhraseNeeds`, with `TestNeedsChangeNothing`
   run both ways and a planted bug to show it would notice; a
   benchmark of a word list over lines of prose.
5. Measure with jdc-lab's sieve over 3,000 ads, its output unchanged
   byte for byte, and its `BenchmarkFindSamples` with `MayHold`'s
   checks for the pattern and schedule grammars, and without.

## What happened
