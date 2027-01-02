# 2027-0015. Wash-up since v0.18.0

**Status:** shipped in v0.18.1

**Scope:** `v0.18.0..9e120c9`, and this wash-up's commits after it. One change is in it, the second clean-up,
[2027-0007](2027-0007-matching-without-the-speed-ups.md).

**Started:** 2027-01-02, from 9e120c9

**Finished:** 2027-01-02

## Background

Part of grammar's code matches a text, and part makes that quicker, such as by working out which characters a match can
start with, so that a search skips the rest. The code that matches had come to depend on the second part. The clean-up
moved things so that it doesn't, and wasn't to make anything slower. Nothing that a grammar matches was meant to change.

The clean-up was reviewed four times before this began, and what those reviews found is in its own record. So this
looks for what they left: the documents, the security checks, the programs that use grammar, and how the code's shape is changing.

## Findings

- **F1. The guide and the reference compared grammar with Participle using old figures.** They were from grammar v0.13.0. None was
  more than 3 percent out, and no conclusion drawn from them was wrong. But a query language's nested query makes
  184 allocations, where they said 179.
  - **Since:** v0.17.0, in which repeats came to match as Raku's do. v0.16.0 makes 179 allocations, and v0.17.1, v0.18.0
    and this make 184.
  - **Got through because:** those benchmarks are in modules of their own, so "run every benchmark" in the release steps didn't run
    them. Iain asked whether they were up to date, which is how it was found.
  - **Fixed in** this record's commit. All the figures were measured again, and the release steps now run these benchmarks too.

## Suspected and cleared

- **This release might be what slowed the query language.**
  - **Checked by:** timing its four queries on v0.18.0 and on this, with each program's functions put in eight different orders in
    memory. All four are level. One order alone had shown two of them about 1 percent slower.
- **A search for `'aq' || 'bq' || \d 'q'` might be slower than in v0.18.0.** The fourth review measured 1.0 to 1.8 percent, on English
  text of 500 to 8,000 characters that has no match. It was level on a longer text, and quicker on a shorter one.
  - **Checked by:** a profile, which puts 96 percent of the time in a function that hasn't changed since v0.18.0. Where the
    linker puts a function in memory can account for a difference of this size.
  - **Not covered:** that the place in memory is the cause wasn't proved.

## Tried and reverted

None.

## Left

Nothing that was found.

## Design health

This is the first wash-up to have this section, so it looks back over the eleven before it.

- **Figures:**

  | | v0.17.1 | v0.18.0 | Now |
  |---|---|---|---|
  | Files of code, without the tests | 26 | 34 | 37 |
  | Lines in them | 17,053 | 17,384 | 17,497 |
  | The largest file | `node.go`, 3,272 | `syntax.go`, 2,148 | `syntax.go`, 2,206 |
  | Functions of more than 80 lines | 11 | 11 | 11 |
  | Files that each depend on all the others, the largest group | not counted | 22 | 14 |
  | Links between files in such groups | not counted | 160 | 77 |

  The tangle is half what it was. `syntax.go` has grown for two releases running, by 45 lines and then 58. The second came from moving
  the reading of pattern lists to where the rest of the syntax is read.
- **Where the findings were:** none was in the code. Of the eleven wash-ups before, three had serious faults in how repeats match, those for
  v0.11.0, v0.15.0 and v0.17.0.
- **Hard to work on:** `quant.go`, which matches repeats, was read from end to end for this.
  - Noting where an optional item starts, for the errors that say why a match failed, is written out in four functions. That an item which matches no
    text can't repeat for ever is written in three. A change to either has to be made in each.
  - About a quarter of the file doesn't match anything. It works out which captures a grammar reads, by going through all of its
    rules, as the code in Planning does for searches.
  - `iter` and `counting` do nearly the same thing. They're apart because joining them made every repeat about 6 percent
    slower, as the code says, so that stays unless a way is found that costs nothing.
- **Suggested:** a clean-up of how repeats are matched, [roadmap 2027-0016](ROADMAP.md). Repeats have been at fault in three
  wash-ups, which is what the practice asks for. Iain made it medium priority, 4, on 2027-01-02.

## Checks

- **CI:** passed at a568530, the last commit that changed the code, on Linux with Rakudo, macOS and Windows, with 30 seconds of each fuzz target. It
  has to pass on the commit that's tagged too, which is this record's last. An earlier run, at 479bbc6, didn't finish, as GitHub had no macOS
  machine to give it.
- **Tests:** the whole suite passes, and `go vet`, `gofmt` and staticcheck find nothing. So does the whole sweep, of grammars made from every
  pair of the pieces of Raku's syntax and a sample of every three, compared with Rakudo 2025.11.
- **Race detector:** every test passed with it.
- **Fuzzing:** each of the seven targets for 60 seconds, which found nothing.
- **Against the last release:** none of grammar's benchmarks is slower than in v0.18.0, and they're 4.4 percent faster on average. The
  clean-up's record has the details.
- **Rehearsal:** two programs that use grammar were built on a568530's code, with nothing changed in either. Their tests passed, their whole
  output was the same as on v0.18.0, and they took the same time.
- **Design:** [DESIGN.md](../DESIGN.md) was reread, and three sentences that the clean-up had left behind were corrected, in 66863e4. Its
  decisions still stand.
- **Secrets and vulnerabilities:** gitleaks found nothing in the whole history, and govulncheck found nothing.
- **Reviewed by:** a session of Claude's that wrote none of the code, in a copy of its own. Its fourth look was at a568530, and it found nothing
  to mend. This wash-up changed no code after that.

## Lessons

- **A benchmark in a module of its own gets left out.** The wash-up for v0.12.0 learned this from the same benchmarks, in its F9, and
  wrote it down, but nothing made the next one run them. They're in the release steps now.
- **A record is only read by someone who goes looking.** Repeats had been at fault in three wash-ups, and none of them said so, as each
  looked at its own findings.
