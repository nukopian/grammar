# 2026-0067. Turn away a line without its phrases sooner

**Status:** in progress

**Decisions:** D1 settled: look for every phrase at once, with a table. D2 settled: the
limit of 512 phrases stays. D3 settled: it's done now.

**Origin:** roadmap 2026-0067

**Started:** 2026-12-31, on the branch `experiment/2026-0067-turn-away-a-line-sooner`,
from 930c4aaa48612c420b5ced1a53f36cc1a4d18fcf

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
  little in it either way, and one with a single phrase, of a few characters, took more
  than twice as long, 162 ns for 68.
- **`BenchmarkFindPhrases` took 10 percent longer,** 43.4 µs for 39.4, with six phrases.
  The check alone was 78 ns for 72, which doesn't account for it all, so that has to be
  understood before it ships.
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
