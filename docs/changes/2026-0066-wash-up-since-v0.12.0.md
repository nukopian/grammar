# 2026-0066. Wash-up since v0.12.0

**Status:** in progress

**Decisions:** None.

**Origin:** a `TODO.md` task from grammar's own session, 2026-12-30 (grammar
1d9c8596f5036a09b5ee277eebbf278ec8963427)

**Scope:** `v0.12.0..c81c478`, nearly all of it 2026-0057, and what the checks
on it met elsewhere (F6).

**Started:** 2026-12-30, from c81c4784097c27e633e0aa46752d317838c38b94

## Findings

F1 to F5 are in no release. F6 has been in each since v0.9.0, and F10 since
v0.11.0.

- **F1. A lookbehind could run past `StepLimit` where v0.12.0 took microseconds,**
  because of an assertion somewhere else in its rule. A repeat keeps where it has
  failed unless something reads its captures, and anything in the rule counted as
  reading them, though a lookbehind's are dropped. Since 342360c. Reproduce it
  with: `<?{ f($/) }> <!after [ \w+ ' '? ]+ x '!'>` after 40 letters and a "!".
  **Got through because:** `TestLookbehindFailsSoon` had lookbehinds alone in
  their rule. **Fixed** with `lookParts`
  (`TestLookbehindFailsSoonBesideReaders`).
- **F2. A `token` called from a lookbehind could keep another match than it keeps
  anywhere else,** if it called a `regex` with a list or a `Re` in it, and so could
  a `:` or `:r` there, and a proto. 14b8105 mended the order of branches, but not
  the branches' own shorter phrases. With "a" and "ab" in the list, and
  `regex r { [ @w bcd || abc ] }`, `token t { <r> }` keeps "abc" of "abcd", but in
  `<?after <t> d>` kept "abcd", so it wasn't true. v0.12.0 had it right. **Got
  through because:** `TestLookbehindCallsInOrder` tried five regexes, none of
  them with something after the list. **Fixed** in `once`, where every piece that
  keeps one match goes, and not in each of them
  (`TestLookbehindKeepsAsElsewhere`).
- **F3. A lookbehind with a `Re` that has a balancing group, or refers back as
  `\<x>` or `\'x'`, was never true.** Such a regex can't be read backwards, and
  `readsBack` knew only `\k` and `\1` to `\9`. Since 342360c, though `<!after …>`
  is what it matters for, as it let everything through. **Got through because:**
  the list was written from memory, and not from regexp2's parser. **Fixed** in
  `readsBack` (`TestLookbehindReReadForwards`). A `(?(x)…)` was cut short at the
  place too, though it looks ahead for an x.
- **F4. A `(?>…)` beside a class gave back,** though the reference said that it
  doesn't: ``After(Seq(Re(`(?>a+)`), a class of "a", Lit("b")))`` was true after
  "aaab". It was asked for shorter matches by giving it a shorter text. Since
  6af0fdc. **Got through because:** the tests had `(?>…)` only beside literals,
  which go another way. **Fixed** in `within` (`TestLookbehindReReadForwards`).
- **F5. A `token`'s `Re` with an assertion kept its longest match that ends by the
  place, and not the first it prefers,** where its own first runs past. Since
  342360c. **Got through because:** the tests' regexes had one such match, or
  preferred the longest. **Fixed** in `re.end`, which also asks once now, and not
  once for each length (`TestLookbehindKeepsAsElsewhere`).
- **F6. An alternation left out a branch that could match,** if it started with a
  repeat with a maximum whose item reaches a backreference or a lookahead after
  taking some text, and the text had none of it: `[ [ $<x>=a $<x> ] ** 0..3 b | c ]`
  didn't match "b". Since v0.9.0. **Got through because:** the Raku cases for
  prefixes had such a repeat only without a maximum. It was found by
  `FuzzLookbehind`, in the grammar it compares with. **Fixed** in `quant`, in
  `prefix.go`, with four cases in `rakuCases`. Rakudo itself stops with "Invalid
  to edge 0 in NFA statelist" on some with a lookahead, which grammar matches.
- **F7. The CHANGELOG said that a lookbehind takes "about a tenth" longer,** for a
  list and then spaces, and gave a large figure only for a `Re`. Lookbehinds with
  neither take up to ten times what they did (Checks has them). **Got through
  because:** the benchmarks had two lookbehinds, a character, and a class and
  spaces. **Not fixed,** as finding every way is what was decided (D4). The
  CHANGELOG now says so, and that `:r` brings back what v0.12.0 did.
- **F8. Nothing compared lookbehinds of any shape with an answer worked out
  another way.** `FuzzMatch` makes some, and checks only that the calls agree
  with each other, so it couldn't have found F2 to F5. **Fixed** with
  `TestLookbehindAtRandom` and `FuzzLookbehind`, in CI, which find F2 and F3 on the
  code as it was, and F6 besides.
- **F9. MAINTAINING named a `lastRegex` that isn't in the code,** and the
  CHANGELOG had five bullets on lookbehinds and seven lines under Upgrading, for
  what's one change with one cure. **Got through because:** the documents grew a
  round at a time. **Fixed:** two bullets, and three lines, with `:r` in place of a
  cure for each piece.
- **F10. `FromEBNF` wrote a grammar that doesn't compile** where something defined
  at a link is repeated, as in `a ::= "b" [http://x]?`, which becomes `<!>?`.
  **Got through because:** it takes a link and a repeat together, which no example
  has, and `FuzzFromEBNF` hadn't come upon. It did in this wash-up's run.
  **Fixed** in `fromebnf.go` (`TestFromEBNFRepeatsALink`).

## Suspected and cleared

- **That regexp2 reads some other regex wrongly backwards,** as lazy repeats,
  inline options, anchors and lookarounds might be. **Checked by:** 40,000 regexes
  made up at random, those with no assertion against Go's own `regexp` and the
  rest against regexp2 reading forwards, over every stretch of four texts, 3.6
  million in all: the same. **Not covered:** `(?x)`, Unicode classes, and
  right-to-left text.
- **That the time-out seen once while measuring was a pattern running away.** It
  was the machine. regexp2 reads a clock that a goroutine sets every 100 ms, so a
  process held up for longer finds its deadline passed. **Checked by:** a regex
  alone, with no grammar: none in 3.4 million matches, and 12 when the process was
  stopped 12 times for a quarter of a second. Any `Re`, in any release, can do it.
- **That something with no lookbehind changed.** **Checked by:** 12,000 pairs of a
  random grammar and a text, against v0.12.0: the same matches, in the same number
  of steps, with every fix here in. None of them has what F6 is about.
- **That a state used again for another text keeps where a regex was last read
  back to.** **By reading only:** `done` resets all of the state but what's named.

## Tried and reverted

- **A slice for a repeat's failures, not a map,** to make F7 less: 0.6 percent
  quicker over nine lookbehinds, which is noise. The time goes on the tries.
- **F6, with the branch tried last, as a last resort:** it matched, but Raku has
  it tie with the others. **And with what follows going on only from none of the
  repeat:** that lost "aa" to another branch, where Raku has the repeat first.

## Left

- **F7's cost,** in the reference's [gaps](../REFERENCE.md#engineering).
- **A `Re` that repeats a repeat, `(?:\w+ ?)+`, beside a literal can run past
  `scalar.RegexTimeout`,** which it didn't when it kept its first match. That's
  what finding every way costs, so it's under Upgrading, with `(?>…)` for it. It's
  no longer asked where the lookbehind has nowhere to start.

## Checks

- **Tests:** the whole suite, with every comparison with Rakudo 2025.11 run and
  none skipped; staticcheck, govulncheck and vet.
- **Fuzzing:** `FuzzLookbehind` and `FuzzMatch` for 60 seconds, and the other five
  for 25. F6 and F10 came from it, and nothing else.
- **Planted bugs:** 15 in F1 to F5's fixes. The first tests missed six, of which
  one changes no result, and the other five have a test now.
- **Against the last release:** lookbehinds at every place of an 850-character
  posting, on an Apple M2, by the medians of three runs or more. With `:r`, they
  give what v0.12.0 did.

  | Lookbehind | v0.12.0 | Now | With `:r` |
  |---|---|---|---|
  | `<!after \d+ [ ',' \d+ ]*>` | 2.12 ms | 9.04 ms | 2.24 ms |
  | `<!after @h \s*>` | 100 µs | 208 µs | 128 µs |
  | `<!after @h \s ** 0..3>` | 15.6 µs | 23.6 µs | 17.7 µs |
  | `<?after '(' \w+ [ \s \w+ ]* >` | 514 µs | 2,330 µs | 584 µs |
  | `<!after @h [ \s+ \w+ ] ** 0..5 >` | 116 µs | 689 µs | 142 µs |
  | `<?after [ \w+ \s* ]+ ':' \s* >` | 33 ms | 324 ms | 35 ms |

  The package's own benchmarks take what they did, but for the unbounded
  `BenchmarkLookbehind`, from 13.9 ms to 2.4.
- **Against Rakudo 2025.11, for F6:** which branch is chosen, in 96 alternations
  about it and 1,400 made up at random: the same in all that Rakudo answers, but
  for 76 of the 1,400 that it doesn't.
