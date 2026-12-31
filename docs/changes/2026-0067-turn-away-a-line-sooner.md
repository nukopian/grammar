# 2026-0067. Turn away a line without its phrases sooner

**Status:** shipped in v0.13.1

**Decisions:** D1 settled: look for every phrase at once, with a table. D2 settled: the
limit of 512 phrases stays. D3 settled: it's done now.

**Origin:** roadmap 2026-0067

**Started:** 2026-12-31, on the branch `experiment/2026-0067-turn-away-a-line-sooner`,
from 930c4aaa48612c420b5ced1a53f36cc1a4d18fcf

**Finished:** 2026-12-31

## Decisions

- [x] **D1.** Which way? The table, on 2026-12-31, as recommended. One is to look for
  every phrase at once, with a table that says, for each character, how much of any
  phrase has been read so far (Aho and Corasick's method). The other keeps today's loop,
  and tries a phrase only where its first two letters are there. The table saves more,
  and takes the same time however many phrases there are. It's about 50 lines and a
  table for each grammar, 1 to 53 KB in jdc-lab, where two letters is about 15 lines and
  2 KB. Today's loop is kept for a list so short that it's quicker, and for a phrase
  whose case matters, which the table finds in any case and the loop then checks.
- [x] **D2.** Does the limit on phrases stay? Yes, on 2026-12-31, as recommended. A list
  that needs more than 512 phrases isn't checked for at all, as it would have taken too
  long. The table wouldn't, so the limit could go up, and such a list would gain the
  most. But a table for thousands of phrases is large, and working out which phrases are
  needed compares each with every other. So a higher one is measured after, and is an
  idea of its own if it pays.
- [x] **D3.** Is it done now? Yes, at Medium priority, M (4), on 2026-12-31, as
  recommended. It's small, it changes no results, and a real program gains 8 percent
  from it.

## What's known

Measured on 2026-12-31 on an Apple M2, in copies, with jdc-lab's sieve. Its first 1,000
postings ask the check 373,655 times, of 46 sets of phrases, about lines of 89
characters on average, and it turns away 70 percent of them.

| | Each time it's asked | Gives today's answers |
|---|---|---|
| Today | 420 ns | |
| Two letters first | 172 ns | yes, all 373,655 |
| Every phrase at once | 115 ns | yes, all 373,655 |
| Jumping ahead by the shortest phrase's length | 206 ns | yes, all 373,655 |

- **The whole sieve takes 8 percent less CPU time** with every phrase at once, from 1.52
  to 1.40 ms a posting, by the means of five runs of each, one after the other. It gets
  through 10 percent more postings a second.
- **The more phrases, the more it saves.** For the 38 phrases of one cue it goes from 677
  ns to 137, and for the 97 openings from 350 to 68. For a list of one or two there's
  little in it either way. One list with a single phrase, of a few characters, took more
  than twice as long: 68 ns today, and 162 ns with the table.
- **`BenchmarkFindPhrases` took 10 percent longer** with the table, 43.4 µs where it takes
  39.4 today, with six phrases. The check alone took 78 ns, where it takes 72 today, which
  doesn't account for it all, so that has to be understood before it ships.
- **What a phrase need is doesn't change,** nor when the check is made. Only ASCII text
  is answered for, and `skipPhrases` turns it off, which `TestPhrasesChangeNothing` and
  `TestNeedsChangeNothing` use.

## The plan

**Serves:** speed

**What:** look for all of a search's phrase needs at once, going through the text once
with a table, where today each phrase is tried wherever its first letter is.

**Why:** the check is 10 percent of the time jdc-lab's sieve takes, and a trial brought
that down to about 3.

**Steps:**

1. Take the baseline: `BenchmarkFindPhrases` and the other searches, and the sieve.
2. Add the table in `phrases.go`, behind a switch of its own, `phraseTables`, and a test
   that it says what the loop does, over phrases and texts made up at random, and over
   every Raku case's. Plant bugs to show that the test notices.
3. Find out why `BenchmarkFindPhrases` took longer, and which lists the loop is better
   for.
4. Measure the sieve again, and compare its output.
5. Say in MAINTAINING how it works, in the CHANGELOG what it saves, and in DESIGN.md
   the switch.

**Done when:**

- the sieve's saving is there again, measured the same way, with its output unchanged;
- no benchmark of grammar's is slower, `BenchmarkFindPhrases` among them;
- the table gives today's answers over phrases and texts made up at random, with
  phrases that overlap, that are one in another, and whose case matters, and a planted
  bug shows that the comparison would notice.

## What happened

**Outcome:** shipped, with two of the three things under Done when met, and one not.

- **The sieve's saving is there.** Over 3,000 postings it takes 8.2 percent less CPU
  time, from 1.516 to 1.392 ms a posting, by the means of five runs of each, one after
  the other. jdc-lab's pipeline gives the same output over 29,597 postings.
- **One benchmark is slower.** `BenchmarkFindPhrases` takes 10 percent longer on the
  lines it had, 331 to 364 ns a line. Only part of that is understood: see below.
- **The table gives the loop's answers** on 373,655 real checks, on phrases and texts
  made up at random, and on every Raku case's phrases. Ten bugs were planted, and the
  tests caught all ten. `FuzzMatch` and `FuzzWords` found nothing.

**Why the benchmark misled.** It searched six lines, over and over, and the
processor learns six lines: it guesses which way each branch goes, and the old loop is
mostly branches. The loop's check took 62 ns a line on them, and 214 on 8,000 lines
that were all different, where the table's took 61 and 97. Real lines are different, so
the benchmark now has both, as `repeated` and `varied`. On `varied` the whole search
takes 8 percent less, 826 to 758 ns a line.

**That doesn't explain the 10 percent.** On the six lines the check alone takes 61 ns with
the table, and took 62 ns with the loop, and yet the whole search takes 33 ns longer. On the
varied lines the table saves 117 ns in the check, but only 68 ns in the whole search. So 30
to 50 ns a line is being lost somewhere outside the check, and it isn't known where. The review of the wash-up after this found that
(2026-0068); this record had said that the processor's learning was all of it.

**Changes from the plan:**

- **The loop isn't kept for short lists,** as D1 had it. With one phrase it goes either
  way, by no more than about 32 ns a line, where the trial's table had
  taken 94 more: a full stop went from 64 to 96 ns, "off" from
  64 to 40 and "sponsor" from 212 to 239. No rule drawn from a list's length got them
  all right. The loop is kept for phrases whose case matters beside others whose case
  doesn't, and for a table that would have over 65,535 entries.
- **The first search after a list changes takes longer,** as the table has to be made again.
  So does a grammar's first search. The searches that follow are quicker, by 9 percent with 40
  phrases and by 24 percent with 400. The first search was measured with two sets of phrases,
  in microseconds. The job titles are from the wash-up's review, as the phrases first
  measured here were too much alike:

  | Phrases | How many | v0.13.0 | With the table |
  |---|---|---|---|
  | Much alike | 4 | 8.3 | 9.1 |
  | | 40 | 22 | 25 |
  | | 400 | 308 | 324 |
  | Job titles | 4 | 8.0 | 9.9 |
  | | 40 | 26 | 38 |
  | | 400 | 282 | 305 |

**The other benchmarks don't move.** With v0.13.0 and this run in turn, eight times,
none of the rest moved by more than about 1 percent, either way.

**The documents' figures,** measured again on 2026-12-31, medians of eight. v0.12.0
was run beside the others, as the documents' own figures are from other days, and a
computer isn't the same every day.

| Benchmark | In the documents | v0.12.0 | v0.13.0 | With the table |
|---|---|---|---|---|
| `BenchmarkParse` | 4.8 µs | 4.92 | 5.02 | 5.02 |
| `BenchmarkFindAll` | 17 µs | 17.4 | 17.6 | 17.5 |
| `BenchmarkFindRe` | 21 µs | 20.5 | 20.6 | 20.6 |
| `BenchmarkFindProse` | 274 µs | 277 | 285 | 284 |
| the same, without needs | 441 µs | 435 | 444 | 443 |
| `BenchmarkFindLines` | 0.36 ms | 0.362 | 0.368 | 0.370 |
| `BenchmarkLookbehind`, with a limit | 0.16 ms | 0.159 | 0.159 | 0.158 |
| the same, without | 2.5 ms | 13.97 | 2.42 | 2.41 |
| `BenchmarkActions`, text | 5.1 µs | 5.39 | 5.40 | 5.39 |
| the same, a hash | 5.5 µs | 5.79 | 5.87 | 5.85 |
| the same, hashes in one | 6.6 µs | 6.94 | 6.99 | 6.95 |
| the same, a table of 1,000 keys | 37 µs | 40.3 | 40.3 | 40.3 |
| `BenchmarkAssert` | 1.07 ms | 1.087 | 1.103 | 1.105 |
| `BenchmarkAssertReads` | 0.70 ms | 0.705 | 0.713 | 0.711 |
| `BenchmarkAssertNative` | 0.32 ms | 0.322 | 0.328 | 0.330 |
| `BenchmarkListJoined` | 1.92 µs | 1.83 | 1.85 | 1.87 |
| `BenchmarkListExact` | 1.68 µs | 1.61 | 1.62 | 1.63 |
| `BenchmarkNFC` | 1.2 ns a byte | 0.74 | 0.74 | 0.74 |

- **Quicker than documented:** checking for NFC, by about 40 percent; and word lists,
  by 3 percent. v0.12.0 is as quick today, so these were already so, or are the day.
- **Slower than documented:** the actions, by 5 to 9 percent, and a pay parse, by about
  5. v0.12.0 accounts for most of it, so most of it is the day too.
- **v0.13.0 is a little slower than v0.12.0,** by 1 to 3 percent on about half of these,
  the most on `BenchmarkFindProse`. The wash-up before it said that they took what they
  did. It's small, but it goes one way. 2026-0068 has most of why.
- **v0.13.0's own gain stands:** a lookbehind without a limit takes a sixth of the time.
- **Against Participle nothing changes hands.** Both moved by 3 percent or less.

**What's left:** the limit of 512 phrases, which D2 leaves to be measured, with the
table's own, which about 300 different words can reach (2026-0068); and where the
30 to 50 ns a line outside the check go.
