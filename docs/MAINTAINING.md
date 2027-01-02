# Maintaining

How grammar is kept: its branches, releases, and the git and GitHub work
done by hand, and how its matcher works. It's for whoever maintains it, Iain and Claude now. Every
command can be pasted as it stands. The few that need a value say so on
the line before, and set it in a variable on their first line.

grammar is kept as [scalar](https://github.com/nukopian/scalar) is, and
this guide follows
[scalar's](https://github.com/nukopian/scalar/blob/main/docs/MAINTAINING.md)
step for step, with what's different for grammar: it depends on a tagged
scalar, its differential tests need Rakudo, and jdc-lab, which uses
it, may have tasks waiting on a release.

The repositories sit side by side. grammar uses scalar, and jdc-lab uses
grammar. job-meta used both until its code was frozen on 2026-10-26, at
grammar v0.3.0, so a release no longer bumps it:

```
~/Git/github.com/nukopian/scalar
~/Git/github.com/nukopian/grammar
~/Git/github.com/nukopian/job-meta
~/Git/github.com/nukopian/jdc-lab
```

## Branches

- `develop` is where work happens. Every commit goes there, and CI runs
  on every push to it.
- `main` is the latest release, and nothing else. It moves only when a
  release is made, by a fast-forward to `develop`, and the release's tag
  is on it. Visitors to GitHub see `main`, so its README and docs describe
  what `go get` installs.
- There are no feature branches, for now, but a speculative change may
  be tried on an experiment branch, such as
  `experiment/2026-0026-phrase-needs`. One that pays is rebased onto
  `develop` and fast-forwarded in (`git rebase develop` on the branch,
  then `git merge --ff-only` on `develop`), never merged: `main`'s
  protection refuses a merge commit, so one on `develop` blocks the next
  release. v0.5.6's first try was refused for two, and `develop` was
  rewritten to drop them. CI's `history` job fails a push to `develop`
  that brings one.
- [ROADMAP.md](changes/ROADMAP.md) holds what grammar means to do, and
  [docs/changes/](changes/README.md), where it is, a record of each planned
  change: the plan as it was written, and what happened. Both are public, on
  both branches, and in every release. The practice has the rules, for
  [the roadmap](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#the-roadmap)
  and for
  [change records](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#change-records),
  and they aren't repeated here. `TestRoadmap` checks what a test can.
- `TODO.md`, when there is one, lists work planned for a later session,
  such as the concrete steps of a roadmap item being worked on. Its
  tasks come before the roadmap's items. It's committed on `develop` and
  gone before a release, so it never reaches `main`
  (the [practice](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#planned-work) has the rules). Sessions in scalar and jdc-lab add tasks to it too, so pull and re-read
  it before each commit. Each task opens with **From** (the session that
  added it, the date, and the commit that prompted it, or the last
  commit and "work uncommitted") and **Waiting on** (what it needs first,
  or nothing). A task added to scalar's or jdc-lab's `TODO.md` is
  committed and pushed there at once, after a `git pull --ff-only`, so
  `TODO.md` only ever changes through commits.

`main` is protected on GitHub. Pushes to it need signed commits, a linear
history (no merge commits) and CI passing on every job, and it can't be
force-pushed or deleted. This holds for admins too. To see the settings:

```
gh api repos/nukopian/grammar/branches/main/protection --jq '{signatures: .required_signatures.enabled, linear: .required_linear_history.enabled, checks: .required_status_checks.contexts, force_push: .allow_force_pushes.enabled, admins: .enforce_admins.enabled}'
```

For a fresh clone, or a checkout still on `main`, switch to `develop`:

```
cd ~/Git/github.com/nukopian/grammar
git fetch origin
git switch develop
git pull --ff-only
```

## The local scalar

grammar's `go.mod` asks for a tagged scalar. A git-ignored `go.work`
joins `../scalar` as well, so a change to the local scalar shows up in
grammar at once, before it's released. That's convenient for working
across both, but it means a plain `go test` here tests against the local
scalar, not the one `go.mod` names.

So `GOWORK=off` switches the workspace off, and tests grammar as anyone
who runs `go get` would get it. Use it before committing a scalar bump,
before tagging, and to test on the oldest Go `go.mod` allows, since
`go.work` names the Go that made it:

```
GOWORK=off go test ./...
```

The how-to's two Participle programs, `testdata/howto/participle` and
`testdata/howto/query`, are modules of their own, so grammar's users never
fetch Participle. They need grammar through a `replace` to this checkout, so
a scalar bump here needs one in each too, or `TestHowtoPrograms` fails asking
for it:

```
cd ~/Git/github.com/nukopian/grammar/testdata/howto/participle
GOWORK=off go mod tidy
cd ../query
GOWORK=off go mod tidy
```

Each has a `lexer_generated_test.go`, which Participle's experimental
generator wrote, for the benchmarks. It's made again only when the program's
tokens change. The command is `cmd/participle` in Participle's repository, a
module of its own outside the tagged releases, built from v2.1.4's commit,
`bcbb39153e17f8018257f17aba8eac628d396b64`. `participle gen lexer main --name
Generated` reads the lexer's rules as JSON and writes the Go, which gofmt then
tidies. For pay, two rules are written another way, as the generator gets them
wrong: `generated_test.go` says which, and its test compares the two lexers.

A fresh clone has no `go.work`. To make one:

```
cd ~/Git/github.com/nukopian/grammar
go work init . ../scalar
```

## Every commit

Run these first, and check that each one succeeds. Don't pipe `go test`
through `tail` or `grep` to judge it: the pipe's exit status is the last
command's, and hides a failure.

```
gofmt -l .
go vet ./...
go test ./...
```

The Raku differential tests (`TestMatchesRaku`, `TestCapsMatchRaku`, the
how-to's, and the others with Raku in their names) skip, or compare
nothing, without `raku` on the PATH, and CI fails
if they skip. To see that they ran here, with Rakudo 2025.11, the
reference build:

```
raku --version
go test -v -run 'Raku' . | grep -E -- '--- (PASS|FAIL|SKIP)'
```

That pipe only lists the results: judge pass or fail by the plain
`go test ./...` above.

`TestSweepMatchesRaku` compares a sample of a sweep of Raku's whole syntax: every pair of
its pieces, in nearly forty arrangements, and grammars made at random. After a change to
how matching or the syntax behaves, run all of it, which takes about 40 minutes the first time, and
about three after that, as it keeps Rakudo's answers in the folder it's given:

```
cd ~/Git/github.com/nukopian/grammar && scripts/sweep.sh ~/.cache/grammar-sweep
```

`TestThreePiecesMatchRaku`, which the script runs too, takes three pieces at once: a way of
repeating, something round the piece, and a piece that can match in more than one way. Some
faults need all three, as in `[ [ a || ab ] ]+? c`. When a new one does, add what was missing
to `swAround` or `swWays`, and say so in the wash-up's record. `TestValuesMatchRaku`, which it runs as well,
makes grammars at random that pass on what they capture.

What they leave out is in `swKnown` and `swThreesKnown`, each for a row in the reference's "Differences from
Raku". A new difference is mended, or gets a row, a case in `rakuDifferences` and an entry there.

When a fuzz target finds a failure, it writes the input to
`testdata/fuzz`. Commit it with the fix, so it's checked from then on.

`internal/docref` is identical in scalar and grammar. A change to it
here is copied to scalar in the same session. job-meta's copy is left as
it is, as job-meta's code is frozen. To check the copies match:

```
cd ~/Git/github.com/nukopian
diff -r grammar/internal/docref scalar/internal/docref
```

GitHub sometimes has no macOS runner to give, and CI's macOS job is then
cancelled, with "The job was not acquired by Runner" beside it. That says
nothing about the code. On a Mac, this runs the same checks on a fresh clone
from GitHub, in about a minute, once the commit is pushed:

```
scripts/macos-check.sh
```

It checks the commit that's checked out, or the one it's given, such as
`v0.11.0`. It says which macOS and which Go it used, as they may be newer than
the runner's: it's good evidence, but not the same machine. A macOS job that
ran and failed still has to be looked into.

Commits are signed, and use conventional prefixes (`feat:`, `fix:`,
`docs:`, `test:`, `ci:`, `build:`, `refactor:`, `chore:`), saying why as
well as what. To check the signatures of the last ten (`G` is good, `N` is
none):

```
git log --format='%h %G? %s' -10
```

Add what changed for users to `CHANGELOG.md` under Unreleased, in the same
commit. A change that ships, starts or drops a feature updates
[ROADMAP.md](changes/ROADMAP.md) in that commit too: a shipped item leaves it.

## Changing the matcher

What to know before you change how grammar matches. A change to what
matches starts with a case in `rakuCases`, and Raku saying what's right.
One that's only for speed goes behind a switch, with a test that compares
the results with it on and off.

### Where things are

How the main files work. For every file, the part of grammar it belongs to and
what it depends on, see [Design](DESIGN.md#the-parts):

- **[node.go](../node.go)** has the matcher: one type per kind of node, each
  with a `match` method. Matching is continuation-passing: a node calls
  `k` for each way it can match, and returning false means "try another
  way", which is all backtracking is. `step` is where a token's ratchet
  happens: it commits to a node's first match, except where `extendable`
  says that something inside may match another way: a frugal quantifier,
  which can take more, or what's under `:!r`, which can give something back.
  A new kind of node has to be thought about in about 50 places:
  `TestEveryKindIsConsidered` names each one that leaves it out.
- **[quant.go](../quant.go)** has repeats, and the ways of matching one, from a
  plain loop to one that remembers each place it failed from.
- **[call.go](../call.go)** has calls to rules, and how a call's match is captured.
- **[re.go](../re.go)** has `Re`, a regex that regexp2 matches.
- **[grammar.go](../grammar.go)** has grammars, roles, rule lookup (by name,
  when called, so overriding works), and the capture scopes worked out from
  each rule (`newScope`: which captures are arrays).
- **[options.go](../options.go)** has the options that a call takes, and how a call
  reads them (`prepare`).
- **[calls.go](../calls.go)** has the calls that parse and search:
  those that give scalar data, those that give native matches, and `NativeGrammar`.
  It gives each match its `help`, through which the matcher asks for the order of a
  `|`'s branches, and for where a lookbehind could start, without naming `prefix.go`
  or `lookbehind.go` (`helper`, in `node.go`). What it gives is the
  matcher's own to read, as asking at each place in a text made a lookbehind 24% slower
  ([roadmap 2027-0007's record](changes/2027-0007-matching-without-the-speed-ups.md)).
- **[errors.go](../errors.go)** has the limits on a match's work, and the errors.
- **[build.go](../build.go)** turns matches into scalar data (`build`), and has actions.
- **[params.go](../params.go)** has rules that take arguments: the values
  a call passes, and the variables that match them. A call to such a rule
  (`matchWith`) puts its variables on the state, and the caller's back for
  what follows. `checkValues` checks, as a rule is
  added, that what each value reads is there, and that a capture has had
  the `{}` Raku needs. A call checks only whether its rule has parameters:
  one more function call there cost `Parse` 4%.
- **[vars.go](../vars.go)** has the variables a rule declares, and dynamic
  ones. Those in force are a `vars` on the state, which holds the caller's
  and is never changed once a rule's body has started, so a `:my` puts in a
  changed copy, and backtracking puts back the old one. A node that commits
  to a match is never told that what followed it failed, so `guarded` wraps
  every node with a `:my` in it, as its rule is added, with a `mode` that
  puts the variables back. With that in the nodes themselves, every
  grammar was slower, `Parse` by 5%. `TestVariablesUndone` has each kind of
  node, and planting a mistake in any one place makes it fail.
- **[assert.go](../assert.go)** has code assertions, and the match so far
  they're given (`sofar`), built from the scope's captures since the
  mark `start` put on its capture list where it started. Only a rule,
  group or lookaround with an assertion in it (`hasCode`) has one, so
  other grammars run as they did; where a scope starts isn't in `env`,
  as every field of `env` is passed in a register at every step. An
  assertion that names the captures it reads is given `only` those,
  which `namedReads` switches off for tests to compare.
- **[syntax.go](../syntax.go)** is the Raku-syntax parser: hand-written
  recursive descent that produces the same nodes as the Go builder.
- **[readvars.go](../readvars.go)** is the part of that parser that reads a rule's
  parameters, a call's arguments, and `:my`.
- **[quote.go](../quote.go)** writes text as Raku's syntax has it, for an error
  message, a trace, an EBNF's comments, a diagram and what `FromEBNF` writes.
  Nothing else should escape a character for Raku. `TestQuotedTextReadsBack`
  and `TestQuotedTextMatchesRaku` have grammar and Raku read what it writes.
- **[raku.go](../raku.go)** writes a grammar's nodes in Raku's syntax, for the
  comments in an EBNF and for a diagram.
- **[words.go](../words.go)** has word lists: a trie for exact phrases and one
  for case-folded phrases.
- **[scan.go](../scan.go)** is a search going through a text. It keeps what
  `starts.go`, `needs.go` and `phrases.go` work out from a grammar, and passes over the
  texts and places that they rule out.
- **[chars.go](../chars.go)** has a set of characters, as a table for the ASCII
  ones. What makes a search quick, below, is mostly asking one.
- **[raku_test.go](../raku_test.go)** compares match trees with Raku's. Any
  change to how matching behaves should start with a case there, and Raku
  saying what's right.

### How the matcher is fast

What each speed-up does, what it gained when it was made, and the test
that holds it to the same results. The figures are from the day of each
change, so they don't add up to today's: those are in the reference's
[Speed](REFERENCE.md#speed).

`Find` and `FindAll` work out, from the grammar, every character a match
could start with, and skip positions where none does. A pay grammar can
only start at a `£`, so a search for pay in a 4 KB posting skips almost
everything, and takes about 17.5 µs (`BenchmarkFindAll`); trying the grammar
at every position took 1.6 ms. The characters are kept as a table of the
ASCII ones as well, worked out once, so most positions are a lookup
(`charSet.table`; `TestStartsTableChangesNothing` checks the table says
what the starts do). A search goes from one start to the next in a single
loop, the scan's `next`, with no call for each character, and where a match
can start with only one character, it compares with that (roadmap 2026-0051;
`TestNextStarts` checks it against asking each position alone). Asking at
each position instead, the same search took 27 µs. The starts are worked out once for each rule searched
for, and kept until a grammar changes, so a program that searches one
grammar for several rules in turn, with `Rule`, works each rule's out
once. Until 2026-11-03 only the last rule's were kept, and searching
each line of a rota for four rules in turn (`BenchmarkFindRules`) took
737 µs; it took 335 µs, with 42% fewer allocations, and with needs
(below), 310 µs. A grammar of
common words, which can start almost anywhere, gains less: about twice as fast. A grammar that starts
with `Re` asks regexp2 where the pattern next matches, and skips every
position before it: searching that posting for `Re(£\d[\d,]*(?:k\b)?)`
takes about 17.6 µs (`BenchmarkFindRe`), where trying it at every position
took 440 µs. Where the start can't be worked out, as for a grammar that
can match empty text, or an `Re` pattern that can, or that uses `\G`,
nothing is skipped. The results are the same either way:
`TestStartsChangeNothing` checks that on every Raku case, and
`TestReStartsChangeNothing` on grammars starting with `Re`.

Skipping starts can't help a grammar that can start almost anywhere,
such as pay with an optional currency sign and a space before the
figure, which can start at every space. So `Find`, `FindAll` and `Split`
also work out a set of characters every match holds at least one of, its
needs: a digit, for that pay grammar. A sequence needs what its rarest
item needs, guessed by how many ASCII characters each set holds; an
alternation needs what all its branches do together; a repeat that may
match nothing, a lookaround, a backreference, a regex terminal (`Re`) and
a code assertion need nothing. No match can start after the last needed
character in the text, so no position after it is tried, and a text
with none is rejected without trying the grammar at all. `Find` and
`FindAll` check a text before reading it into runes: an ASCII text as it
is, and any other once it's in NFC, which can compose a needed character
from others. Rejecting one allocates nothing, if the caller only asks
whether there's a match: both are small enough to be inlined, which
`TestRejectedSearchAllocatesNothing` would notice if they grew. A 100-character line of prose with no digit costs about 0.1 µs
(2026-12-31), where it cost 2.6 µs; searching each line of a posting for pay
(`BenchmarkFindProse`) is 38% faster, most of what's left being the
lines that hold pay, and searching a rota's lines for clock times
(`BenchmarkFindRules`) 7%. jdc-lab searches each line of 2,000 ads for facts,
and checks by hand first for a digit, before its pay, hours, postcode
and figure grammars: with needs, those checks still save 8% of its allocations (2.03 against
2.21 million, 2026-12-27), and about 2% of its time, which is within the
noise, as reading an empty array's items allocates it (see
[the gaps](REFERENCE.md#gaps-and-possible-additions)). The needs
are kept with the starts, and the results are the same either way
(`skipNeeds`): `TestNeedsChangeNothing` checks every search, and
`FindErr`'s report, on every Raku case, each also with its digits, its
letters, its punctuation or its spaces taken out.

A word list's needs of characters are weak, the first letters of its
phrases, in every case under `FoldCase`, which most lines of prose
hold. So `Find` and `FindAll` also work out phrase needs: strings every
match holds one of. A literal needs itself; a word list, for each of
its phrases, plurals and other forms included, the phrase's longest
word, which every way of writing it holds, however its spacing is
written; a sequence needs its best item's, guessed by its shortest string; an alternation
and a pattern list all their branches'. A text that holds a needed
character is checked for them too, before it's read into
runes; as only ASCII text is answered for, a phrase with a character
that isn't ASCII adds nothing, and a literal that isn't, under `:i`,
needs nothing, as `ſ` matches "s". All a rule's phrases are looked for at once, in one pass over the
text, with a table (`phraseTable`): each of its rows stands for how much of a
phrase has been read so far, and gives the row to go to for each kind of
character, so a character costs two look-ups, however many phrases there are.
This is Aho and Corasick's method. Phrases to be found in any case have a table,
and those whose case matters another, and one pass reads both.

A rule's tables have at most 262,144 entries, or 1 MB (`maxTable`), which is
enough for about 1,500 different words. `minimal` works out which to look for: it
drops a phrase that holds another, and keeps only the first 32 characters of a
long one, or 16 or 8 where the table would be too large with more
(`phraseLengths`), as a text that holds a phrase holds its start. It builds the
phrases as a tree as it goes, shortest first, and gives up as soon as that's too
large, so a list that's too long costs little more than sorting it. A rule whose phrases don't
fit even so has no phrase needs: by then most lines hold one, and looking for each
by itself takes longer than the search would. Rules of a grammar that need the
same phrases share their tables, and a rule keeps what it had through a change,
until it's next searched for, in case it's the same still.

The table took 8 percent off jdc-lab's sieve (roadmap 2026-0067; the
[record](changes/2026-0067-turn-away-a-line-sooner.md) has where it's slower),
and room for longer lists took 18 percent off a search for 1,000 job titles and
65 off one for 1,000 places (roadmap 2026-0069;
[record](changes/2026-0069-a-quick-phrase-check-for-long-lists.md)).
`TestPhraseTableAtRandom` checks the tables against looking for each phrase,
`TestPhraseTableForManyWords` that a long list has one, and
`phraseTables` turns it off. Before the table, searching lines of prose for a list
of phrases and a pattern list, most lines holding neither
(`BenchmarkFindPhrases`), took 84% less time with phrase needs, with 70% fewer
allocations, and jdc-lab's sieve, which asks each line about its cues
so, 22% less, where 98% of those searches found nothing
([roadmap 2026-0026's record](changes/2026-0026-phrase-needs.md)).
`TestPhrasesChangeNothing` checks lists with each option that changes
how a phrase is written, and `TestNeedsChangeNothing`, which turns both
kinds of needs off, every Raku case (`skipPhrases` turns off these
alone).

An alternation, `|`, and a proto try their branches in the order of their
declarative prefixes, as Raku does, and `prefix.go` finds it as Raku does,
with a finite automaton. `prefixer` builds the states of each rule and
branch step for step as NQP's `QRegex::NFA` does (`src/QRegex/NFA.nqp`),
since where a prefix ends in Raku is whatever that code makes of it,
accidents included. `ranker` then follows every branch's states through the
text at once, and stops as soon as the order can't change, often after one
character. Where that gets to is kept as a table, so most characters cost
one look-up. The tables grow as texts need them, up to `maxPoints` for an
alternation. So only the branch that matches is matched, however many there
are: 20 words that start alike are found 2.4 times as fast as in v0.8.0,
and alternations nested 12 deep in a `regex`, which doubled the work at
each level, nearly 400 times ([roadmap 2026-0020's
record](changes/2026-0020-each-branchs-declarative-prefix.md)).

A word list or a regex terminal takes more than a character at a time, so
where one could match, and it matters whether it does, the order is worked
out for that text alone (`ranker.follow`). That's slower, but rare: a
list's first characters rule it out in most places, and one that matches
where nothing else goes as far is simply first. Where it ended is kept
(`state.listed`), so its phrase isn't looked for again. `follow` uses an
automaton of its own from a pool, not the one the tables grow from, so that
goroutines sharing a grammar don't wait for each other while a list is
matched (`BenchmarkListAmongParallel`). A character beyond ASCII has its
place in a hash table, which one goroutine adds to while others read
(`BenchmarkNewCharacters`).
`TestPrefixTablesChangeNothing` checks the tables against `follow`, with
`prefixTables` off, on every Raku case. `prefixThrough` has a case for each
thing that ends a prefix or doesn't: when a new Rakudo changes one,
`TestMatchesRaku` says so.

A grammar whose every match starts with `^`, as one reading a line's
opening past any bullet does, can start with almost any character, so
its starts skip little. `Find`, `FindAll` and `Split` work out, with the
starts, whether every match starts with `^`, and if so try only the
start of the text: searching lines of prose for such a grammar
(`BenchmarkFindAnchored`) takes 27% less time. `^^` isn't worked out, as
trying only the start of each line cost searches that skip most
positions 5%, wherever the check was made ([roadmap 2026-0032's
record](changes/2026-0032-anchored-search.md)).
`TestAnchorsChangeNothing` checks that the results are the same either
way.

A lookbehind, `<?after …>`, matches its pattern ending where it is, so it
tries starts before that, latest first. It narrows them the same way:
only as far back as its pattern can reach, when that's bounded (`'£'`,
`\d ** 1..3`, a rule that matches a fixed length, a word list without
`LooseSpacing`, as far as its longest phrase), and only where its
pattern can start (`<[.!?:]> \s+` only at punctuation). Before, it tried
every start back to the beginning of the text, so `FindAll` took time in
proportion to the square of the text's length. On a 4 KB text
(`BenchmarkLookbehind`), `<?after '£'> \d+` went from 137 ms to under
1 ms, and the sections grammar's `<?after <[.!?:]> \s+> What` from
425 ms to 40 ms. Unbounded patterns still try every start they could
begin at, so they stay slower: `<!after @hedges \s*>`, unbounded, took
job-meta's hours package past `StepLimit` on a 37 KB text; with
`\s ** 0..3` it takes 66 ms. `TestLookbehindChangesNothing` and `FuzzMatch` check that
the narrowing changes no results.

A lookbehind has to end at its place, so the state has an end, `st.end`, beside
its text, and whatever takes text stops there: a literal, a class, a word list,
a regex, a backreference, a variable, and the look ahead that orders an
alternation's branches. What only looks, an anchor, `midWord` or a lookahead,
reads all of `st.in`. A node that takes text has to use `st.end`:
`TestLookbehindStopsAtItsPlace` has a case for each one that does.

Its pattern is matched without ratchet, so that it finds any way to end at the
place, which `TestLookbehindFindsAnyWay` checks against the same patterns with no
lookbehind. A repeat inside another could then divide a text in 2ⁿ ways before it
fails, so in a lookbehind every repeat keeps where it has failed (`failures`), as
one with a maximum does anywhere, unless something reads what it captured. Only
what's in the lookbehind can (`lookParts`), as its captures are dropped after. And
nothing is tried where the character just before can't be the pattern's last
(`lastAtom`): that took the unbounded half of `BenchmarkLookbehind` from 14.2 ms
to 2.5 ms.

A `Re` finds any way too, though regexp2 gives only its first match, so
`reSpan` asks for the others. `TestLookbehindFindsAnyWayRe` checks it against
regexp2, asked about each stretch of the text.

- **Nothing but `Re`s and literals** is joined into one regex (`asRegex`), and
  regexp2's own `(?<=…)` is asked once at the place. It reads backwards, so a
  pattern that wouldn't match the same that way isn't joined: one with a
  backreference, a balancing group, `(?>…)`, `(?(…)` or `\G` (`readsBack`).
- **A `Re` that comes last** can only end at the place, so that's the one length
  asked for (`markLast`).
- **Any other** is asked for a match of one length after another, by a regex
  with `(?<=\G[\s\S]{n})` after it, or a range in place of the `n`. They're made
  when they're first needed, and each `Re` keeps up to 512 (`maxLengths`).

A word list goes on from its longest phrase, then from each shorter one, and a
pattern list from every match of every pattern, which
`TestLookbehindFindsAnyWayList` and `TestLookbehindFindsAnyWayPatterns` check. A
pattern can have none until a list in it gives a shorter phrase, so it's asked for
every match even where it has no first one.

An alternation tries every branch in a lookbehind (`ranker.order`). The order is
worked out from the whole text, as it is anywhere else, and only what a branch takes
stops at the place. So with `token t { a <?before bc> | ab }`, `t` keeps "a" at the
start of "abc", in a lookbehind too. A branch that's first can have less to take
there: with `token t { ab | a [ b c ]? }`, `t` takes "abc", so `<?after ^ <t>>` isn't
true after the "ab", but after the "a", where "bc" won't fit. That can cost the
place where `t` does end, when a branch or a repeat that `t` would give up on has
less to take before it, and matches: the reference has one, and it's one match in
10,000 to 20,000 of patterns made up at random. Two other rules were tried, the text up to the place for all of a branch, and for all but its lookaheads,
and each had a `token` keep another branch than it does elsewhere
([record](changes/2026-0066-wash-up-since-v0.12.0.md), F16 to F18).
`TestLookbehindTokenKeepsItsBranch`, `TestLookbehindTokenOrderAtRandom` and
`TestLookbehindTokenAtRandom` hold it.

The order comes from the first match of a `Re` or a list, so it can leave out a branch
that goes on only from another, or from a shorter one that stops at the place. Those
left out come after the rest.

What keeps one match, a `token`, a `:` or `:r`, has to keep the one it does
anywhere else, though a regex, a list or a `Re` is in it. So `once`, which commits
to a match, matches as if there were no lookbehind (`state.behind`), but for the
place where text stops. `TestLookbehindKeepsAsElsewhere` checks that, and
`TestLookbehindAtRandom` and `FuzzLookbehind` put all of this together, with
patterns made up at random and a grammar with no lookbehind to say what's right.

A lookahead in a lookbehind goes through `once` too, and has the ratchet of what's
around the lookbehind, which is why `env.ratchet` has a third value,
`ratchetPaused`: off for the lookbehind's pattern, and on again for a lookahead in
it. A field of its own for that slowed every grammar by about 1.6 percent.
`TestLookbehindLookaheadAsElsewhere` and `TestLookbehindLookaheadAtRandom` check it
against the same lookahead with no lookbehind round it.

The matcher has fast paths, which skip machinery that can't change the
result. Inside a token, committing to an atom that can match only one
way, a literal, a class, an anchor, a regex or a backreference, needs no
closure to catch its first match, so the atom is matched directly; and a
greedy repeat of a class or a literal, such as `\d+` or `\s*`, takes as
many as it can and never gives one back, so it runs as a plain loop
rather than through closures and recursion. Together they took a pay
parse from 12.5 µs to 9.3 µs, and a third of its allocations
(`BenchmarkParse`), and `FindAll` on a posting 8%. Two more (2026-10-31)
cut what the matcher allocates. Committing to a rule's body or a branch's
first match keeps the result in a slot on the match's state, reused from
one call to the next, instead of a new closure each time; and a sequence
steps over a run of literals, classes and anchors in a loop. Together
they took a pay parse from 10.5 µs to 8.3 µs, and searching each line of
a posting for facts, as jdc-lab does (`BenchmarkFindLines`), from
1.87 ms to 1.13 ms, with two thirds fewer allocations. The loops take the
same steps and reach the same depths as before, so `StepLimit` and
`DepthLimit` are reached at the same point. All sit behind a switch,
`fastPaths`:
`TestFastPathsChangeNothing` compares every result, failure report and
step count with them on and off, over every Raku case,
`TestFastPathsKeepLimits` does the same under tight limits, and
`FuzzMatch` checks them too.

A third round (2026-11-02) took a pay parse from 8.4 µs to 5.5 µs, with
44% fewer allocations, and `BenchmarkFindLines` from 1.14 ms to
0.39 ms, with 84% fewer; jdc-lab's own searches of postings took half
the time they did. Inside a token, a sequence steps over anything it
commits to in its loop, rules and groups as well as atoms, and a greedy
repeat of anything that commits, such as `[ ',' \d ** 3 ]*`, runs as a
loop. Outside a token, a greedy repeat of a class or a literal, such as
`\s+` in a `regex`, takes as many as it can in a loop, then gives them
back one at a time, longest first, without matching any again: that
took the sections grammar's `<?after <[.!?:]> \s+> What` from 37 ms to
14 ms. A capture and its match are one allocation. And a search keeps
its state for the grammar's next, in a `sync.Pool`, with the slots and
the rules it has looked up, each by a number its name is given, rather
than through the grammar and its parents at every call; so searching
many short texts, as jdc-lab does line by line, sets them up once. These
are behind `fastPaths` too, and take the same steps;
`TestStatesShared` searches one grammar from several goroutines at once,
some stopped by `StepLimit`, and CI runs it with the race detector on
every push.
[Roadmap 2026-0025's record](changes/2026-0025-a-faster-matcher.md) has
each change's numbers, and what was tried and reverted. scalar v0.6.4 then
made a match's hash values in one allocation, which took a pay parse
to 5.0 µs, with 86 allocations rather than 126.

A repeat with a maximum keeps its items that match no text, as Raku does, up
to that maximum, but counts them rather than trying what follows after each
(`emptied`, in `quant.go`), and tries what follows once from each place, however
many ways lead there (`failures`): `[ a? ] ** 0..30 b` on twelve a's would otherwise
reach `StepLimit`, as Raku takes for ever over it. It steps aside where the
number could matter: for `Exhaustive`, and where the items capture and
something could read that (`unreadQuants`): a backreference, an argument or a
`:my` in the same rule, or a code assertion there or in a rule that calls it. `countEmpties` turns it off, and
`TestCountEmptiesChangesNothing` compares the two over made-up patterns.

### The depth limit

Matching recurses, and Go ends the program when a goroutine's stack
passes its limit, 1 GB on 64-bit systems. `DepthLimit`'s default,
250,000 levels, comes from measuring how much stack a level takes, by
running grammars of different shapes until they ran out:

| Shape | Stack a level |
|---|---|
| `token TOP { a* }`, and `'' ** n` | 572 bytes |
| `token TOP { a <TOP>? }` (a rule calling itself) | 685 bytes |
| `regex TOP { [ <x> [ <y> \| <z> ] <.ws> ]* }` | 633 bytes |
| `regex TOP { [ ( ( ( ( 'a' ) ) ) ) ]* }` (nested captures) | 585 bytes |
| `regex TOP { [ 'a' 'b' 'c' 'd' 'e' 'f' 'g' 'h' ]* }` | 1,047 bytes |

Every node that recurses into another counts a level, so no shape can
take much more than the largest of these, and 250,000 levels stay within
about a quarter of the stack. A program that raises Go's limit with
`debug.SetMaxStack` can raise `DepthLimit`, or a call's `MaxDepth`, in proportion. Counting levels
and steps costs nothing measurable (`BenchmarkFindAll`). The fuzzer found
the need for both: `'' ** 2111111` ran out of stack, and a phrase with a
few thousand tabs, in a list with `JoinedSpacing`, took seconds.

## Taking up a new scalar

When grammar needs something new in scalar, release scalar first (its
guide has the steps), then bump grammar to the new tag, without the
workspace. Set scalar's version on the first line:

```
s=v0.5.2
cd ~/Git/github.com/nukopian/grammar
GOWORK=off go get "github.com/nukopian/scalar@$s"
GOWORK=off go mod tidy
GOWORK=off go test ./...
```

Commit it as `build: scalar v0.5.2`, saying what grammar needed from it,
with a line under Unreleased in the change log if users would notice. A
scalar release that grammar doesn't need is left alone: bumping grammar
for it would only make an unreleased change.

## Making a release

A release is a signed, annotated tag on `main`. Before v1, a breaking
change bumps the minor version (v0.1.2 to v0.2.0) and anything else the
patch (v0.1.2 to v0.1.3). Claude asks before tagging.

1. **Check `develop`:** CI is green on its last commit, there's no
   `TODO.md`, ROADMAP.md is current (what shipped is out of it, and Now
   is what's really being worked on, three items at most), the Ideas
   are pruned, the tests pass against the scalar `go.mod` asks for, and
   the history has no secrets. To prune the Ideas, keep those with a
   priority, and list the rest by id: the maintainer keeps, promotes or
   drops each. A promoted idea keeps its id and gains Serves and Priority lines; a dropped one is deleted,
   and the commit message names its id.

   ```
   cd ~/Git/github.com/nukopian/grammar
   git switch develop
   git pull --ff-only
   gh run list --branch develop --limit 1
   if [ -e TODO.md ]; then cat TODO.md; else echo "no TODO.md"; fi
   grep nukopian/scalar go.mod
   GOWORK=off go test ./...
   GOWORK=off scripts/race.sh all
   gitleaks git --redact --no-banner .
   ```

   `scripts/race.sh all` runs every test with the race detector, which CI
   doesn't do on a push: see [The race detector](#the-race-detector). It
   takes about 11 minutes on an Apple M2, so start it early.

   If `TODO.md` is there, its tasks come first: do them, or move a
   feature word for word into ROADMAP.md, or a decision awaiting Iain
   to its item's change record, and delete the file before going on. `go.mod`
   names a scalar tag, such as `v0.5.2`, and never a pseudo-version
   (`v0.5.3-0.2026...`) or a `replace` pointing at `../scalar`.

   Run every benchmark on the last release and on this, with nothing else
   running, and not only the few that a change is about: in v0.18.0's
   clean-up, a failed parse took twice as long, and no usual benchmark
   fails one. This takes about three minutes, and `benchstat` marks what
   moved:

   ```
   last=$(git describe --tags --abbrev=0)
   dir=$(mktemp -d)
   git worktree add --detach "$dir/last" "$last"
   (cd "$dir/last" && GOWORK=off go test -c -o "$dir/old.test" .)
   GOWORK=off go test -c -o "$dir/new.test" .
   for round in 1 2 3 4 5 6; do
     for v in old new; do
       "$dir/$v.test" -test.run '^$' -test.bench . -test.benchtime 0.05s -test.benchmem >> "$dir/$v.txt"
     done
   done
   benchstat "$dir/old.txt" "$dir/new.txt"
   git worktree remove "$dir/last"
   ```

   The benchmarks against Participle are in modules of their own, so those
   commands don't run them. Run them on both versions too, as they're the only
   ones of a query language, and bring the figures in the README, the
   how-to and the reference up to date if they've moved. Compare the medians:

   ```
   for p in participle query; do
     (cd "testdata/howto/$p" && GOWORK=off go test -run '^$' -bench . -benchmem -count 8 -benchtime 0.5s . > "$TMPDIR/$p.txt"; benchstat "$TMPDIR/$p.txt")
   done
   ```

   Then rehearse the release, as the practice says, on each program that
   uses grammar, and compare its whole output before and after. For
   jdc-lab that's `pipeline compare`, as its own guide's
   [Taking up a new grammar](https://github.com/nukopian/jdc-lab/blob/develop/docs/MAINTAINING.md#taking-up-a-new-grammar)
   says.

2. **Turn Unreleased into the release** in [CHANGELOG.md](../CHANGELOG.md):
   rename the heading to the version and date, as in
   `## v0.1.3 (2026-10-22)`, start the entry with a sentence that sums it
   up (it becomes the tag's title), and above it add a new Unreleased
   holding only `Nothing yet.`, never left blank:

   ```markdown
   ## Unreleased

   Nothing yet.

   ## v0.1.3 (2026-10-22)
   ```

   The first change after the release replaces `Nothing yet.` with its
   entry. `TestChangelogUnreleased` fails if Unreleased is blank, or
   holds both. The entry ends with `### Upgrading`, what a program that
   uses grammar has to do, or `Nothing to do.`, and `TestChangelogUpgrading`
   fails without it. Read each line as someone who has only the line: it
   says which kind of change it is, what to look for in their code, and what
   to write instead, which `TestUpgradingAdvice` tries. In each change record whose status is "unreleased", and
   its line in the records' README, put "shipped in" and the version in
   its place, as in "shipped in v0.1.3"; the `grep` lists both, and
   nothing once they're done. Commit (`docs: changes for v0.1.3`), push,
   and wait for CI.

   ```
   cd ~/Git/github.com/nukopian/grammar
   grep -n 'unreleased$' docs/changes/*.md
   ```

3. **Write the tag message from the entry,** and read it. The entry is
   also the GitHub release's notes, and the tag message is the same with
   the version in front. Set the version on the first line:

   ```
   v=v0.1.3
   awk -v h="## $v (" 'index($0, h) == 1 {on = 1; next} /^## / {on = 0} on' CHANGELOG.md | sed '/./,$!d' > "$TMPDIR/notes-$v.txt"
   sed "1s/^/$v: /" "$TMPDIR/notes-$v.txt" > "$TMPDIR/tag-$v.txt"
   cat "$TMPDIR/tag-$v.txt"
   ```

4. **Move `main` and tag it.** First check that every check run on the
   commit has completed successfully. `gh run watch` can report a run
   as passed while one of its jobs is still marked in progress, and
   `main`'s protection refuses the push until it isn't. Each check is
   listed once, from `develop`'s push:

   ```
   cd ~/Git/github.com/nukopian/grammar
   gh api "repos/nukopian/grammar/commits/$(git rev-parse develop)/check-runs" --jq '.check_runs[] | "\(.name) \(.status) \(.conclusion)"'
   ```

   Every line ends `completed success`; if one doesn't, see
   [When something goes wrong](#when-something-goes-wrong). Then the
   merge, which is a fast-forward, so `main` gets exactly the commits CI
   tested on `develop`, with their signatures. Set the version on the
   first line:

   ```
   v=v0.1.3
   git switch main &&
   git pull --ff-only &&
   git merge --ff-only develop &&
   git push origin main &&
   git tag -s "$v" --cleanup=whitespace -F "$TMPDIR/tag-$v.txt" &&
   git push origin "$v" &&
   gh release create "$v" --verify-tag --title "$(git tag -l --format='%(contents:subject)' "$v")" --notes-file "$TMPDIR/notes-$v.txt" &&
   git switch develop
   ```

   The `&&`s stop it at the first command that fails, so a refused push makes
   no tag. It leaves you on `main`: `git switch develop` goes back.

   `main` is pushed before the tag is made: pushed together, a tag goes
   up even when `main`'s protection refuses the branch, as v0.5.6's first
   try's did, and has to be deleted before anyone fetches it.

   `--cleanup=whitespace` keeps the message's `### Upgrading`. Without it, git
   takes a line that starts with `#` for a comment and drops it, as it did from
   v0.12.0's tag.

   The release is the page GitHub shows for the tag, and the newest is
   marked Latest in the repository's sidebar. `go get` reads only the
   tag, so a tag without a release still installs, but GitHub would show
   an older version as the latest. grammar's tags had no releases until
   2026-10-20, when they were added. `--verify-tag` refuses to make a tag
   of its own if the push didn't happen.

   If the merge says it can't fast-forward, `main` has a commit `develop`
   doesn't. Stop and find out why; don't make a merge commit.

5. **Check that the proxy serves it.** The first fetch makes the Go module
   proxy and checksum database record the tag, for good:

   ```
   v=v0.1.3
   GOPRIVATE= GOPROXY=https://proxy.golang.org go list -m "github.com/nukopian/grammar@$v"
   ```

6. **Tell the waiting tasks.** Look in scalar's and jdc-lab's `TODO.md`,
   both on `develop`, for tasks waiting on this release, and tell Iain
   which can now be done. Nothing else tells their sessions it has
   landed:

   ```
   for r in scalar:develop jdc-lab:develop; do
     repo=${r%%:*}; branch=${r#*:}
     git -C ~/Git/github.com/nukopian/$repo fetch -q
     git -C ~/Git/github.com/nukopian/$repo show origin/$branch:TODO.md 2>/dev/null | grep -n -B3 '^\*\*Waiting on:\*\*.*grammar' | sed "s|^|$repo: |"
   done
   ```

## When something goes wrong

- **A bad commit pushed to `develop`:** fix it in a new commit, or revert
  it with `git revert`, and push. Don't force-push: Iain reviews what's
  pushed, and a rewrite moves it under him.
- **A mistake in a pushed commit message:** leave it, and correct it in
  the next release's change log.
- **A bad release:** never move or delete a published tag. The proxy and
  checksum database keep it whatever happens to the repository, and
  anyone's `go.sum` records its hash, job-meta's included. Release a
  fixed version instead. To steer people off the bad one, add a `retract`
  directive to `go.mod` in the fix (`retract v0.1.3 // why`), so `go get`
  skips it and `go list -m -u` warns about it.
- **A commit made on `main` by mistake,** before it's pushed: move it to
  `develop`, and put `main` back. Do this only if `main` hasn't been pushed
  since:

  ```
  git switch develop
  git cherry-pick main
  git branch -f main origin/main
  ```

- **A push to `main` refused:** the protection did its job. Push to
  `develop` instead, or, at a release, wait for CI to pass on the commit.
- **A check stuck "in progress"** after all its steps passed, as
  grammar's Windows job was on 2026-10-22: GitHub never marked it
  complete. Re-run that job alone. This finds every unfinished check on
  `develop`'s commit and re-runs it:

  ```
  cd ~/Git/github.com/nukopian/grammar
  gh api "repos/nukopian/grammar/commits/$(git rev-parse develop)/check-runs" --jq '.check_runs[] | select(.status != "completed") | .details_url' | sed -E 's|.*/runs/([0-9]+)/job/([0-9]+).*|\1 \2|' | while read run job; do gh run rerun "$run" --job "$job"; done
  ```

  Then check the check runs again, as in step 4.
- **`main` refused after the tag went up:** `git push origin main "$v"`
  sends both, so the tag can be published while `main` is refused. Leave
  the tag as it is: it points at the right commit. Fix the check, then
  push `main` to the tagged commit and make the release. Set the version
  on the first line:

  ```
  v=v0.1.3
  cd ~/Git/github.com/nukopian/grammar
  git switch main
  git merge --ff-only "$v"
  git push origin main
  gh release create "$v" --verify-tag --title "$(git tag -l --format='%(contents:subject)' "$v")" --notes-file "$TMPDIR/notes-$v.txt"
  git switch develop
  ```
- **The Raku tests skip, or CI's "Raku tests ran" step fails:** Rakudo is
  missing or broken, so nothing was compared with Raku. Locally, check
  `raku --version` says 2025.11. In CI, the Rakudo step downloads that
  release and checks its SHA-256; if rakudo.org moves it, the step fails
  rather than testing against something else.

## The race detector

Go's race detector finds goroutines that use the same memory at once without
taking turns. It makes the tests take several times as long, and it can only find
something in a test that starts a goroutine. So it runs in two ways:

- **On every push,** for the tests that start goroutines. `scripts/race.sh` names
  them, and takes a few seconds. `TestRaceScript` reads the tests' source, and fails if
  one that starts a goroutine isn't named there.
- **Every Monday on `main`,** for every test, in `race.yml`, and before each release, on
  `develop`. This is what would find a race in code that nobody expected to be used from
  several goroutines. If a run fails, look for `WARNING: DATA RACE` in its log. If it's there,
  fix the race on `develop`, as for any bug, and add a test that starts goroutines and fails
  without the fix. If it isn't, the run failed for another reason, such as Rakudo's download.

To run every test with it in CI, instead of on your own computer:

```
gh workflow run race.yml --ref develop -R nukopian/grammar
```

GitHub only starts a workflow by hand once it's on `main`, so this works from the first
release after v0.13.2. GitHub also turns off scheduled workflows after 60 days without
activity, as the next section says.

## Security checks

These run without anyone starting them, and the README's Security
section tells users about them, so keep the two in step.

- **govulncheck** runs on every push, in `test.yml`, and every Monday on
  `main`, in `vuln.yml`, so that a vulnerability published after a
  release is found. A failed weekly run means a new vulnerability in
  what grammar calls: fix it on `develop` and release, as for any bug.
  GitHub turns off a public repository's scheduled workflows after 60
  days without activity. To check it's still on, and turn it back on:

  ```
  gh workflow list --all -R nukopian/grammar
  gh workflow enable vuln.yml -R nukopian/grammar
  ```

  To run it by hand, on `main`:

  ```
  gh workflow run vuln.yml -R nukopian/grammar
  ```

- **Dependabot alerts** are on, and **Dependabot security updates** are
  off on purpose: they open pull requests against `main`, which moves
  only at a release. An alert is fixed on `develop`, like anything else.
- **Secret scanning and push protection** are on: push protection
  refuses a push with a recognised secret in it, before gitleaks would
  see it.

To see the settings, and any open alerts:

```
gh api repos/nukopian/grammar --jq '.security_and_analysis | to_entries[] | "\(.key) \(.value.status)"'
gh api repos/nukopian/grammar/vulnerability-alerts --silent && echo "Dependabot alerts on"
gh api repos/nukopian/grammar/dependabot/alerts --jq '.[] | select(.state == "open") | "\(.number) \(.security_advisory.summary)"'
gh api repos/nukopian/grammar/secret-scanning/alerts --jq '.[] | select(.state == "open") | "\(.number) \(.secret_type_display_name)"'
```

## Rewriting history

Rarely, history has to change: a file that shouldn't have been committed,
or a package moving out. grammar's own history was rewritten once, when
it left job-meta for this repository; v0.1.0 is its first tag. A rewrite
after a tag is published would leave that tag pointing at commits the
repository no longer has, so it shouldn't happen now.

If it must, it's done in a fresh clone, never in the working checkout,
with `git filter-repo` (`brew install git-filter-repo`). filter-repo
drops signatures, so each commit is then signed again with
`git commit-tree -S`, keeping its author, committer and dates, and the
commit ids that messages quote are rewritten to the new ones.

Before pushing, run gitleaks on the rewritten history, and compare the
final tree with the old one (`git diff old-head new-head` shows nothing
but what was meant to change). Push with `--force-with-lease`, naming the
full hash the remote is expected to be at, and the branch spelled out in
full (`refs/heads/main`), so that nothing else can be overwritten. Claude
writes out that command with the real hash, ready to paste. Lift `main`'s
protection for the push, and put it back straight after.

Moving a package into a repository of its own is described in
[scalar's guide](https://github.com/nukopian/scalar/blob/main/docs/MAINTAINING.md#moving-a-package-into-its-own-repository),
from grammar's own move.

## Visibility

grammar has been public since 2026-10-20. Its whole history is
published, so gitleaks scans all of it, in CI on every push and by hand
before each tag.

## Tools

`go` (the version `go.mod` asks for, or newer), `gh`, `gitleaks`,
Rakudo 2025.11 (as `raku`) for the differential tests, `git-filter-repo`,
and for the PDFs (`scripts/readme-pdf.sh`), `pandoc` and Prince. The
CHANGELOG and change records have no PDF, and the script refuses them:
they're read as Markdown, on GitHub or in an editor.
