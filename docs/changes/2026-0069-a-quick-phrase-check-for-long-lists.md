# 2026-0069. A quick phrase check for long lists

**Status:** shipped in v0.13.2

**Decisions:** D1 settled: it's worth doing. D2 settled: the table's size is the only
limit, 262,144 entries. D3 settled: the limit doesn't depend on how much memory there
is. D4 settled: rules that need the same phrases share a table. D5 settled: entries are
32 bits. D6 settled: past the limit there's no check.

**Origin:** roadmap 2026-0069

**Started:** 2026-12-31, on the branch
`experiment/2026-0069-a-quick-phrase-check-for-long-lists`, from
cb71a6ed7a176d007b426cdf55e89d6a6c652a45

**Finished:** 2026-12-31

## Decisions

- [x] **D1.** Is it worth doing? Yes, on 2026-12-31, as recommended. It's more than a missed gain. A list
  that needs about 340 to 512 phrases is slower today than with no check at all, by
  about a third, and has been since before the table.
- [x] **D2.** What sets the limit? The size of the table alone, 262,144 entries, on
  2026-12-31, as recommended, which is 1 MB. It covers every list below that gained 10 percent or more. The
  512 phrases go, as the table's size says the same thing better.
- [x] **D3.** Should the limit depend on how much memory there is, as Iain asked? No, on
  2026-12-31, as Claude advised.
  Memory isn't what the gain runs out of: past 1 MB a list holds so many short words
  that few lines are turned away, however large a table it's given. Go's library doesn't
  say how much memory is free, only what `GOMEMLIMIT` is set to, which is mostly
  nothing. And the same program would be quick on one computer and slow on another, or
  from one day to the next, with nothing to show why. If a program ever runs short, a
  setting that it chooses is better: `StepLimit` is one already.
- [x] **D4.** Do rules that need the same phrases share a table? Yes, on 2026-12-31, as
  recommended, and it has to come with D2. Each rule keeps its own today, so 300 rules over a list of 250
  words keep 32 MB. With a limit of 1 MB they could keep 300.
- [x] **D5.** Are entries 32 bits, or stay 16 with a second kind of table for long
  lists? 32 for all, on 2026-12-31, as recommended. It takes the same time, and small tables double, from
  1 to 2 KB for 4 phrases and 13 to 26 for 40. Counting rows, and not entries, would keep
  to 16 bits, but takes about 40 percent longer for each character.
- [x] **D6.** What happens past the limit? No check, on 2026-12-31, as recommended, as past 512 phrases
  now. Looking for them one at a time is what makes D1's lists slow. That loop stays for
  what it's still needed for, a phrase whose case matters.

## What's known

Measured on 2026-12-31 on an Apple M2, in a copy, with the limits lifted. The lists are
job titles from the UK's and the US's occupational indexes and places from job postings,
the first so many of each in a random order, with `FoldCase` and `WholeWords`. The text
is 4,000 lines of real postings, all ASCII. Times are for a search of a line, in
nanoseconds, the best of four.

**What a table would do,** where there's a limit now or not:

| List | Phrases | Needed | Table | Lines turned away | No check | With a table |
|---|---|---|---|---|---|---|
| UK titles | 300 | 216 | 36,018 | 62% | 2,896 | 1,761 |
| | 1,000 | 561 | 90,016 | 44% | 3,161 | 2,533 |
| | 3,000 | 756 | 120,096 | 13% | 3,269 | 3,266 |
| | 24,211 | 916 | 125,265 | 3% | 2,771 | 2,866 |
| US titles | 300 | 213 | 44,795 | 61% | 2,925 | 1,828 |
| | 1,000 | 591 | 114,080 | 44% | 3,203 | 2,603 |
| | 3,000 | 1,206 | 210,272 | 34% | 3,395 | 3,028 |
| | 30,000 | 3,558 | 541,030 | 13% | 3,697 | 3,664 |
| Places | 300 | 274 | 45,360 | 96% | 2,732 | 354 |
| | 1,000 | 810 | 122,960 | 84% | 2,871 | 1,006 |
| | 3,000 | 1,695 | 251,424 | 28% | 3,049 | 2,750 |
| | 5,143 | 2,180 | 293,322 | 25% | 3,050 | 2,868 |

- **The gain is in the middle.** Up to a few hundred phrases there's a table already,
  and past about 3,000 most lines hold one of the short words that the list has by then.
  Between them it's 10 to 65 percent.
- **A table hardly ever costs anything.** The check took 19 to 127 ns a line, for a
  search of about 3,000. The worst, on 24,211 titles, was 3 percent.

**What today's limits do to a list in between:**

| List | Phrases | Needed | Now | No check | With a table |
|---|---|---|---|---|---|
| UK titles | 600 | 384 | 2,293 | 3,063 | 2,318 |
| | 700 | 433 | 3,997 | 3,074 | 2,382 |
| | 800 | 474 | 4,118 | 3,147 | 2,448 |
| US titles | 450 | 311 | 2,132 | 3,008 | 2,124 |
| | 500 | 339 | 3,580 | 3,053 | 2,338 |
| | 800 | 511 | 4,288 | 3,113 | 2,500 |
| Places | 450 | 394 | 824 | 2,802 | 824 |
| | 500 | 432 | 3,088 | 2,763 | 822 |
| | 600 | 513 | 2,848 | 2,860 | 834 |

- **Just past the table's limit, the check is worse than none,** by 12 to 38 percent. The
  loop then takes 1 to 3 µs a line by itself. v0.13.0 and before had the loop for every
  list, so it isn't new.
- **Working out what's needed can be quick.** Comparing each phrase with every other
  took 668 ms for 30,000 titles. Looking up each piece of a phrase among the rest took 5,
  and gave the same phrases. For 300 titles, comparing took about 0.46 ms, and looking up
  took 0.10 ms in one run and 0.28 in another, so a rule's first search would gain too.
- **Making the table is quick:** 0.3 to 0.6 ms for 1,000 to 3,000 phrases.

No program that uses grammar is known to have a list this long: jdc-lab's largest has 97
phrases. But job titles and places are what grammar is for, and the lists are real.

**Not measured:** memory in a program with many rules, how a shared table is found again,
text that isn't job postings, and lists without `FoldCase`.

## The plan

**Serves:** speed

**What:** give any list a table that fits in 1 MB, share it between the rules that need
the same phrases, and check for nothing where it doesn't fit.

**Why:** long lists of titles and places are what grammar is for. Searches for them would
take 10 to 65 percent less time, and some take longer today than with no check.

**Steps:**

1. Take the 512 phrases out, and set the limit on the table's entries, now 32 bits each.
   A set that would need more has no needs, so that where a match needs one of two sets,
   the one that fits is used.
2. Find the phrases that hold another without comparing each with every other, and give
   the same phrases as today. It has to give up on a list of 50,000 as soon as it does.
3. Share a table between the rules of a grammar that need the same phrases, and keep it
   when another grammar or list changes, as it's still the same.
4. Test each: what's needed against the old way, at random; that a list just inside the
   limit has a table and one just past it has no check; that rules share; and that a
   changed list isn't answered from an old table. Plant bugs to show that they notice.
5. Measure the lists above again, a rule's first search, the memory of 300 rules over one
   list, every benchmark, and jdc-lab's sieve, with v0.13.1 beside.
6. Say so in MAINTAINING, the reference and the CHANGELOG.

**Done when:**

- no list in the tables above is more than 3 percent slower than with no check, and those
  that gained there gain as much;
- a rule's first search is no slower than in v0.13.1 for 4, 40 and 400 job titles;
- 300 rules over one list of 250 words keep less than the 32 MB they do now;
- no benchmark is slower, and jdc-lab's output is the same;
- every search gives what it did, over the Raku cases and grammars made up at random.

## What happened

**Outcome:** everything under Done when is met, except for one list, the 5,143 places, which
gained 6 percent in the trial and gains nothing now. The first version met the plan too, but
made some kinds of list slower that nobody had measured. The wash-up's
[reviews](2026-0070-wash-up-since-v0.13.1.md) found those, and what follows is about the
version that was released.

- **Long lists gain what the trial said they would.** The table has the time to search one
  line, in nanoseconds: with no phrase check, with v0.13.1's, and with this one. Its last two
  columns have the time a rule's first search takes, in microseconds, which is also what the
  first search takes after the list changes:

  | List | Phrases | No check | v0.13.1 | Now | First, v0.13.1 | First, now |
  |---|---|---|---|---|---|---|
  | UK titles | 4 | 938 | 251 | 255 | 7.5 | 8.0 |
  | | 40 | 2,396 | 746 | 746 | 38.5 | 30.4 |
  | | 450 | 3,001 | 1,989 | 2,015 | 1,137 | 254 |
  | | 700 | 3,130 | 4,041 | 2,429 | 2,285 | 379 |
  | | 1,000 | 3,211 | 3,183 | 2,598 | 3,213 | 526 |
  | | 24,211 | 2,883 | 2,805 | 2,913 | 10,906 | 6,194 |
  | US titles | 800 | 3,149 | 4,282 | 2,556 | 3,107 | 506 |
  | | 3,000 | 3,460 | 3,450 | 3,103 | 3,116 | 1,532 |
  | | 44,779 | 3,662 | 3,675 | 3,710 | 13,753 | 17,458 |
  | Places | 500 | 2,823 | 3,144 | 843 | 1,435 | 299 |
  | | 1,000 | 2,918 | 2,911 | 1,026 | 1,819 | 591 |
  | | 3,000 | 3,074 | 3,017 | 2,832 | 2,161 | 1,495 |
  | | 5,143 | 3,137 | 3,082 | 3,082 | 2,401 | 3,520 |

- **No list is more than 3 percent slower than with no check.** The 5,143 places have no
  check now, as their table would need 293,322 entries, which is over the limit.
- **The first search is as quick as in v0.13.1 for 4 titles,** to within half a microsecond,
  and quicker for 40. With hundreds of titles it takes between a sixth and a third of the
  time.
- **The first search is slower with thousands of phrases that don't fit in a table.** v0.13.1
  gave up as soon as a list needed more than 512 phrases. Now up to three lengths of phrase
  are tried first, which can take up to five times as long. With 20,000 ids of 36 letters it
  took 6 ms in v0.13.1, and takes 17 ms now. With 50,000 dictionary words it took 7 ms, and
  takes 34 ms now.
- **300 rules over 250 titles use much less memory.** They kept 24 MB in v0.13.1, and keep
  0.3 MB now. Working them out made 120 MB of garbage, and makes 82 MB now.
- **No benchmark is slower,** over eight runs of each version in turn, those against
  Participle included. The documents' speed figures had been measured the same day, and still
  hold. jdc-lab's lists are short, so its sieve takes the same 1.4 ms a posting as before,
  and its pipeline gives the same output for 29,597 postings.
- **Every search gives the same results as before,** over the Raku cases. The quicker way of
  working out which phrases are needed also gives the same phrases as comparing each with
  every other, over 3,000 random sets. 19 bugs were put in on purpose, and the tests caught
  them all. `FuzzWords` and `FuzzMatch` found nothing.

**Changes from the plan:**

- **Phrases whose case matters have a table of their own,** beside the table for the other
  phrases, and the text is read once with both. So no phrase is looked for by itself any
  more, and the loop that D6 meant to keep for them is gone.
- **Only the start of a long phrase is looked for:** its first 32 characters, or its first 16
  or 8 if the table would be too large otherwise. D6 was decided from measurements of short
  words. With long phrases, 80 sentences were enough to have no table, and so no check. With
  100 sentences to look for, a line took 0.94 µs in v0.13.1, and takes 0.17 µs now.
- **The phrases that are needed are worked out with a tree,** and the work stops as soon as the
  tree is too large. The first version looked up each piece of a phrase among the others,
  which took 2 seconds for 5,000 ids of 20 to 400 letters.
- **After a change, a rule keeps its old table only until it's next searched for,** in case
  the same table can be used again. The first version kept a copy of every rule's table until
  the next change.

**What's left:**

- **Rules whose phrases differ even slightly each have a table of their own.** 300 rules that
  need the same 1,000 words, and one more word each, keep about 200 MB. No program is known
  that does this.
- **A list whose table would be larger than 1 MB has no check.** It would gain little from one,
  as most lines hold one of its words.
- **A text that holds only the start of a long phrase is no longer skipped.** When looking for
  one long URL, a line with another URL that starts with the same 32 characters took 0.2 µs in
  v0.13.1, and takes 0.6 µs now. With several hundred long phrases that start with common
  words, only the first 8 characters are looked for, and many lines hold those: when looking
  for 300 made-up sentences, a line took 1.6 µs, and takes 2.3 µs now.
