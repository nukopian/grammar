# 2026-0066. Wash-up since v0.12.0

**Status:** shipped in v0.13.0

**Decisions:** D1 settled: mend the `token` in a lookbehind that kept another branch,
before the release. D2 settled: the order of its branches is the whole text's.
D3 settled: a lookahead in a lookbehind matches as it does anywhere else.

**Origin:** a `TODO.md` task from grammar's own session, 2026-12-30 (grammar
1d9c8596f5036a09b5ee277eebbf278ec8963427)

**Scope:** `v0.12.0..c81c478`, nearly all of it 2026-0057, and what the checks
on it met elsewhere (F6).

**Started:** 2026-12-30, from c81c4784097c27e633e0aa46752d317838c38b94

**Finished:** 2026-12-31

## Decisions

- [x] **D1.** A `token` called from a lookbehind could keep another branch than it
  does elsewhere, where a lookahead in one sees past the place (F16). Release
  v0.13.0 with it, or mend it first? Mend it, with a fresh review, on 2026-12-30.
  Claude had recommended releasing, as only made up cases seemed to show it. Asked
  what that would cost, it tried ordinary ones, and `\d+ <?before '%'> | \d` went
  wrong too.
- [x] **D2.** Which text gives the order of an alternation's branches in a
  lookbehind: the whole of it, as in v0.12.0, or only up to the place, but for what
  a lookahead sees? The whole, on 2026-12-31, as Claude recommended. What a `token`
  takes elsewhere then settles which branch it keeps, as the reference says. It gives
  up `<?after ^ <t>>` being true after the "ab" of "abc", with
  `token t { ab | a [ b c ]? }`, which v0.12.0 hadn't either.
- [x] **D3.** Does a lookahead written in a lookbehind find any way, as the rest of it
  does, or keep its first match, as it would elsewhere and did in v0.12.0 (F19)? As
  elsewhere, both `<?before …>` and `<!before …>`, on 2026-12-31, as Claude
  recommended. It gives up `<?after ^ <?before @w bcd> \w+>` being true after "abcd",
  with "a" and "ab" in the list, which no release has had. Writing them out, as
  `<?before :!r [ a | ab ] bcd>`, gives that back. `:!r` alone doesn't, as this said
  at first: a list has one match, but straight in a lookbehind.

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
- **F6. An alternation read a backreference or a variable in a branch as Raku
  doesn't.** In Raku each is a call to a method, which ends a branch's prefix in a
  way of its own. So `[ [ $<x>=a $<x> ] ** 0..3 b | c ]` left out the branch that
  matches "b", since v0.9.0, and `[ [ a $v ]? {} . . | \w \w ]` tried the wrong
  one first, since v0.8.0. **Got through because:** the Raku cases for prefixes had
  such a repeat only without a maximum, and none with a variable. The first was
  found by `FuzzLookbehind`, in the grammar it compares with. **Fixed three
  times.** 7a0a83b mended what was seen, by linking the repeat to what follows it,
  and put some branches too high, as the first review found. 76f5ca1 had the cause,
  the call, and kept a link that was no longer needed: with a separator, as in
  `[ b \w | [ \w \w <!before x> ] ** 1..2 % ',' a ]`, "baa" stopped matching, as the
  second found. Now `quant`, in `prefix.go`, is Raku's own, read from NQP's
  `NFA.nqp`, with cases in `rakuCases`. Where a repeat's item ends with a `{}` or a
  lookahead, Rakudo can stop with "Invalid to edge 0 in NFA statelist", and there
  the branch is tried last (`TestPrefixPastRepeat`). The third review found that it
  wasn't in a `rule`, as in `[ x | [ about ] ** 0..2 \d+ ]` on "5", which no release
  since v0.9.0 matches, and gave the condition that mends it.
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

The independent review of e6e2fda found the rest. F11 is in no release, F12 is in
v0.12.0.

- **F11. An alternation in a lookbehind left out a branch that starts with a
  lookahead,** where the place comes just after: `<?after a [ <?before b> | c ]>`
  in "ab" was never true, and nor was one that calls such a `token` or proto. The
  order is worked out from the text up to the place, and a lookahead sees past it.
  v0.12.0 had it right. **Got through because:** the patterns made up at random had
  no lookaheads. **Fixed** in `ranker.order`, for all three, which also took the
  place of `alt.matchEach` (`TestLookbehindTriesEveryBranch`, and
  `TestLookbehindAtRandom` has lookaheads now).
- **F12. A pattern list missed a pattern that matches only with a word list at
  less than its longest,** though the reference says it finds every way. With "per"
  and "per annum" in the list, and `@unit ' annum'` in a pattern, it wasn't found
  after "per annum". **Got through because:** the tests' patterns had no word
  lists. **Fixed** in `patterns.match` (`TestLookbehindPatternOfShorterPhrase`).
- **F13. The CHANGELOG didn't say that a lookbehind can now reach `DepthLimit`,**
  as `<?after x [ \w+ ' '? ]*>` does 90,000 characters after the "x". **Fixed:**
  it's under Upgrading, with `:r` for it.
- **F14. Seven planted bugs that no test caught:** `:i` lost on the way into a
  lookbehind, or mixed between two regexes, a letter's cases left to regexp2, a
  variable or a backreference that runs past the place, and a pattern list's
  captures. **Fixed** with `TestLookbehindReachesEveryPiece`.

The second review, of 76f5ca1, found F6's last part, and:

- **F15. `$<a>=[<alpha>]` ended a branch's prefix,** as `$<a>=<alpha>` does in Raku
  and it doesn't, so that `[ $<a>=[<alpha>] 1 {} | \w ]` took the second branch of
  "a1". Since v0.9.0. **Got through because:** the two capture the
  same, so they were read into the same node. **Fixed** with `boxed`, in `node.go`
  (`AltBox` in `rakuCases`).

Copilot, reading this record and the CHANGELOG, asked what was to be done about the
`token` under Left. It ran nothing.

- **F16. A `token` called from a lookbehind could keep another branch than
  elsewhere,** where a lookahead in one sees past the place. With
  `token t { \d+ <?before '%'> | \d }`, `<?after ^ <t>>` was false after the "25" of
  "25%", and with `token t { a <?before bc> | ab }` it was true after the "ab" of
  "abc". v0.12.0 had both right. The order of the branches was worked out from the
  text up to the place, lookaheads and all. **Got through because:** it was known,
  and left on purpose as a limit that only made up cases met, which nobody had
  checked. The patterns made up at random kept lookaheads out of such a `token`.
  **Fixed** in `prefix.go`: what's in a lookahead reads to the end of the text, and
  the rest to the place (`TestLookbehindTokenKeepsItsBranch`,
  `TestLookbehindTokenOrderStops` and `TestLookbehindTokenOrderAtRandom`).

The review of that fix, at 8b31c0c, found:

- **F17. F16's fix missed what a prefix goes on to from inside a lookahead,** by way
  of a `{}` or a space, or in a rule that the `token` calls. With
  `token t { \d | [ <?before \d > | '$' ] <.ws> \d \d }`, `<?after ^ <t>>` was still
  false after the "45" of "456". It could read past the place too, where a prefix
  went on from somewhere else. v0.12.0 had the first right. **Got through because:**
  the fix marked the pieces of a pattern, and one piece can be reached both by way
  of a lookahead and without. **Fixed** at d632082 by going by how it was reached,
  and then by F18 (`TestLookbehindTokenOrderPastItsEnd`).

The review of that, at d632082, found the code right and the rule wrong:

- **F18. A `.*?` or a `+?` was counted only to the place, though a lookahead beside it
  was counted past it.** With `token t { '£' .*? k | '£' \d+ <?before k ' to' > }`,
  `<?after ^ <t>>` was false after the "£40k" of "£40k to £50k", which `t` takes, and
  v0.12.0 had it right. A `.*?` counts as far as it could go, which is further than
  it takes. **Got through because:** the tests' account of the rule was the same as
  the code's, so they agreed, and none of the patterns made up at random had a `.*?`.
  **Fixed** by taking the order from the whole text (D2), which took out nearly all
  of what F16 and F17 had added.

The review of b6c1fa3, by a session that wrote none of it, found that code right, and
something older:

- **F19. A lookahead written in a lookbehind found any way to match, and so `<!before
  …>` failed where it shouldn't.** In a `token`, `'£' <!before \w+ k >` matches in
  "£40k", and `<?after '£' <!before \w+ k > >` wasn't true there. Since 342360c, and
  with a list since 14b8105, against what the reference says; v0.12.0 had it right.
  **Got through because:** nothing tried it, and then F2's fix, e6e2fda, did it on
  purpose, with a test that asked for it, and only `<?before …>` was thought of, where
  more ways to match is more matches. For `<!before …>` it's fewer. The patterns made up
  at random had lookaheads for one character, which matches one way. **Fixed** in
  `look.match` (D3; `TestLookbehindLookaheadAsElsewhere` and
  `TestLookbehindLookaheadAtRandom`, which asks each lookahead the same with no
  lookbehind round it).
- **F20. The documents promised too much.** The reference said that a `token` called
  from a lookbehind keeps the match it would keep with none, but a branch can have less
  text to take before the place, and match there, as Checks has it. The CHANGELOG said
  that `<!after …>` lets nothing through, and Upgrading only that a lookbehind can be
  true where it wasn't. **Got through because:** the numbers were put under Checks, and
  not where a reader would need them. **Fixed**, with an example
  (`TestLookbehindTokenOrderStops`), and `TestLookbehindTokenAtRandom` holds how
  seldom it is.

The review of F19's fix, at e32f3c2, found that the code needed no change, and:

- **F21. F20's fix still promised too much,** and D3 and F19 here each said something
  that wasn't so, put right above. The CHANGELOG had the `token` that misses its place
  need a lookahead or a `<.ws>`, and it needs neither: `token t { \d+ | [ \d+ ' to '
  \d+ ]? \d }` takes the "40" of "40 to 50", and `<?after ^ <t>>` isn't true there. The
  reference offered `:!r` without saying that it leaves a list or a `Re` as it is. **Got
  through because:** each was written from the cases in hand, and not tried on others.
  **Fixed**, with rows in `TestLookbehindTokenOrderStops` and
  `TestLookbehindLookaheadAsElsewhere`.
- **F22. No test had an `:i` round a lookahead in a lookbehind,** so a bug planted there
  passed the whole suite. **Got through because:** the author's 16 planted bugs were in
  what the fix had changed, and not beside it. **Fixed** in the same test, and in
  `promises`.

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
  random grammar and a text, against v0.12.0: the same matches, and the same number
  of steps but for seven, which have a `$<x>` in a branch (F6).
- **That a state used again for another text keeps where a regex was last read
  back to.** **By reading only:** `done` resets all of the state but what's named.

## Tried and reverted

- **A slice for a repeat's failures, not a map,** to make F7 less: 0.6 percent
  quicker over nine lookbehinds, which is noise. The time goes on the tries.
- **F6, with the branch tried last, as a last resort:** it matched, but Raku has
  it tie with the others. **And with what follows going on only from none of the
  repeat:** that lost "aa" to another branch, where Raku has the repeat first.

- **F19, with a second field in `env`** for whether what's around a lookbehind keeps
  its first match: right, and every grammar took about 1.6 percent longer, as `env`'s
  comment says that a field does. A third value for the field it has costs nothing.

## Left

- **F7's cost,** in the reference's [gaps](../REFERENCE.md#engineering).
- **A `Re` that repeats a repeat, `(?:\w+ ?)+`, beside a literal can run past
  `scalar.RegexTimeout`,** which it didn't when it kept its first match. That's
  what finding every way costs, so it's under Upgrading, with `(?>…)` for it. It's
  no longer asked where the lookbehind has nowhere to start.
- **A `Re` with a `(?>…)` and an assertion, beside a class,** is given the whole
  text, as F4 needs, so it reads far more: ``After(Re(`(?>[^.]+)\b`))`` and then a
  character, over 4,000 characters of prose, went from 2.5 seconds to past
  `StepLimit`. It was too slow to use before, and `[^.]` has no need of the `(?>…)`.
- **A repeat of nothing that takes text can count for more than in Raku,** in every
  release tried: in the reference's [gaps](../REFERENCE.md#engineering).
- **The Ideas,** 2026-0052, 2026-0056 and 2026-0065: Iain kept all three, on
  2026-12-30.

- **A lookahead in a lookbehind can divide a text in 2ⁿ ways again,** as
  `<!before [ \w+ ' '? ]+ '!'>` does in a `regex`: 262,144 steps for 16 letters, as in
  v0.12.0, and as with no lookbehind round it. In a `token` it takes one way.

## Checks

- **Tests:** the whole suite, with every comparison with Rakudo 2025.11 run and
  none skipped; staticcheck, govulncheck and vet.
- **Fuzzing:** `FuzzLookbehind` and `FuzzMatch` for 60 seconds, and the other five
  for 25. F6 and F10 came from it, and nothing else. After the review's fixes,
  `FuzzLookbehind`, `FuzzMatch` and `FuzzCompile` for 50 seconds, twice, with nothing.
- **Planted bugs:** 33, 15 in F1 to F5's fixes and 18 in the rest. The first tests
  missed eight of them, besides the review's seven (F14). All have a test now but
  two, which change no result.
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
- **Against Rakudo 2025.11, for F6 and F15:** 2,100 grammars made up at random,
  of repeats, lookaheads, variables, captures and calls in an alternation, each on
  11 texts. Of the 17,506 places where Rakudo answered, 17,456 are the same now,
  17,217 were at 76f5ca1 and 17,188 in v0.12.0. No place that v0.12.0 had right is
  wrong now, and none that matched stopped matching where Rakudo gave no answer.
- **The branch a `token` keeps in a lookbehind, for F16 to F18:** 60,000 grammars
  made up at random, of lookaheads, repeats, lists and calls in an alternation, on
  five texts each. Where the `token` matched, 187,826 times, a lookbehind that calls
  it ought to be true just after. It wasn't 1,468 times at 640a9dc, 22 at d632082 and
  17 now, where a branch or a repeat that comes first has less text to take before the
  place, and still matches. v0.12.0 never missed: it did 130 times by this count, but
  each is where the `token` itself takes something else now (F6), and the places
  are today's. A second generator, with `.*?`, lists, protos and `:!r`, gave 217 at
  640a9dc, 92 at 8b31c0c, 95 at d632082 and 9 now, of 147,942, and none in v0.12.0.
- **A lookahead in a lookbehind, for F19:** 80,000 made up at random, on four texts
  each, are true just where they are with no lookbehind, for `<?after …>` and
  `<!after …>`. On b6c1fa3 the test fails at once. Of 16 bugs planted in the fix, 15
  were caught by the lookbehind tests, and the other, in what's tried again for a
  failure report, by `TestTrackLateChangesNothing`. Nothing outside a lookbehind moved, over
  56,224 results and their steps, and the benchmarks are level.
- **Outside a lookbehind, for the same:** 12,000 more grammars, on four texts each,
  with the tables on and off, give what they did at 640a9dc, byte for byte: results,
  captures, errors and steps. The benchmarks take the same time. Of eight bugs
  planted in the fix, seven are caught, and the other changes no result.
- **Dogfooding:** at 640a9dc, and again at e32f3c2, jdc-lab's pipeline over 29,597 ads
  gives what it does on v0.12.0, but for the names of its folders and its timings, and
  its tests pass. So do those of another program that uses grammar. Its longest took a
  fifth more time at first, while the review had the machine busy. Run side by side,
  v0.12.0 and 76f5ca1 took 359 seconds each.
- **Design:** [DESIGN.md](../DESIGN.md) reread. Every decision still stands, F6
  among them: a difference from Raku that isn't in the table is a bug. `prefix.go`
  now depends on `params.go`, to know a variable. No exception to a rule went.
- **Reviewed by:** two sessions of Claude's that wrote none of it, in copies. The
  first looked three times: up to e6e2fda, 76f5ca1 and 436fdb5. F11 to F15 and what
  was wrong with F6's fixes are its findings. What it made up at random, 480,000
  lookbehinds at 7.4 million places, found nothing else. It suggested the last
  fix, so the second session reviewed that, at 640a9dc: 3,200 more grammars against
  Rakudo, and 920,000 with `|` against `||`. The code needed no change, and the
  CHANGELOG two lines.
  Then F16 to F19's fixes, at 8b31c0c, d632082, b6c1fa3 and e32f3c2, each by a session
  that hadn't written it. The last found nothing wrong with the code: it compared a
  lookahead in a lookbehind with the same one outside, 1,087,200 times, by a generator
  of its own, and 650,000 results with no such lookahead with those before the fix.
  Copilot read this record, and then the code, and ran nothing. The first led to F16.
  In the second it looked for a piece of a lookbehind that takes text past the place or
  drops a match, and for a branch that `|` leaves out and `||` finds. It found neither,
  and says that this isn't proof that there's none.
- **CI:** every job passed at d275fdf, GitHub's own macOS among them. Its code is
  640a9dc's, where all passed but macOS, which had no runner. Every job passed at
  b6c1fa3 and e32f3c2 too, the last change to the code. At 3165a44, tests and documents
  after it, all did but macOS, which had no runner, and `scripts/macos-check.sh` passed.

## Lessons

- **More ways to match is fewer matches, under a `!`.** F19's test asked only about
  `<?before …>`. Whatever loosens a pattern has to be tried inside a `<!before …>` and
  a `<!after …>` too.
- **A limit that's left on purpose needs what it costs beside it.** F16 was written
  down as one that only made up cases met, and nobody had tried an ordinary one. It
  took a minute, once somebody asked.
- **A test that restates the rule can't say the rule is wrong.** F16's and F17's
  fixes each passed a test at random that held the same mistake. What found it was
  asking what the reference promises: that a `token` keeps the match it would keep
  with no lookbehind.
- **A fix for what was seen isn't a fix for the cause.** F6's first fix made the
  failing case pass, and agreed with Rakudo on 1,496 more, all made up by the
  session that wrote it. The second did too. Raku's own source had the answer from
  the start, and reading it took a minute.
- **Patterns made up at random find only what they're made of.** F2, F3 and F6 were
  within reach of the first ones, and F11 wasn't, for want of a lookahead. When a
  node is added, it belongs in `lookGen` too.
- **One rule in one place.** F2 and F11 each came from putting the same rule in
  several nodes and missing one. `once` and `ranker.order` now hold them.
