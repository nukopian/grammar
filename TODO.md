# To do

Two tasks, for a new session, in this order. Iain asked for both on 2026-12-29:
a wash-up, and then a release. No feature is half done, and Now is empty in the
[roadmap](docs/changes/ROADMAP.md).

## Wash up everything since v0.11.0

**From:** grammar's session, 2026-12-29 (grammar d92c15fb0dce1b8ff375cc0eb620a16cacf694d0)
**Waiting on:** nothing

**What:** audit `v0.11.0..develop` for crashes, correctness, inconsistency,
inefficiency and slop, as Wash-ups in the practice asks, and keep a record. Read
`../claude-practice/templates/wash-up.md` first.

**The record** is `docs/changes/2026-0064-wash-up-since-v0.11.0.md`: it takes the
next id, so change `last-id` in ROADMAP.md to 2026-0064 in the same commit, and
add its line to `docs/changes/README.md`. The last one,
[2026-0058](docs/changes/2026-0058-wash-up-since-v0.10.2.md), is worth reading for
what its checks didn't cover, but after the code.

**What changed.** How a pattern matches wasn't meant to: none should match
differently from v0.11.0. In the matcher's files only comments changed, and the
switch `startsTable` went, as no test turned it off. What did change:

- **2026-0063:** `ParseErrNative`, `SubparseErrNative`, `FindErrNative`,
  `FindAllErrNative` and `SplitNative`. `parseErr`, `findErr` and `split` in
  `grammar.go` were reworked to be shared, so the scalar calls changed inside too.
- **2026-0062:** `At` and `TextOr` on a `Match`, in `match.go`, and a panic from
  `Get` and `All` for `~`, `from`, `to` and `made`.
- **2026-0061:** `NativeGrammar`, `Native` and the nine calls ending in `Scalar`, in
  `native.go`; `To` and `ToAll` made generic, and moved to `into.go`; and
  `Compile` taking a native grammar.
- **2026-0059 and 2026-0060:** the design page and its tests, `design_test.go`,
  `design_drawn_test.go` and `testdata/design`. The roadmap's new layout, and
  `internal/docref/roadmap.go`.

**Where to look first.** Nobody but the session that wrote it has reviewed any of
this. These are what it knows it didn't check:

- The native calls with a `Trace`: no test compares what they write, or that
  they write it once.
- `FuzzMatch` compares `ParseErrNative`, `At` and the rest, but never a
  `NativeGrammar`. `TestNativeGrammarCalls` does, on one small grammar.
- `TestNativeAtMatchesScalar` uses native actions, or the case's own. A scalar
  action that writes to the match it's given hasn't been tried: does `At` on a
  native match see the change, as `At` on what `Parse` gives does?
- `knownPaths` in `match.go` keeps the paths that `At` has read, up to 4,096, for
  every grammar together. A program that builds more paths than that from data
  empties it again and again. Its cost hasn't been measured.
- `Compile` now takes any type that embeds a `*Grammar`. Before, such a type
  compiled as a `Use` and was ignored.
- `Split` makes two more allocations than in v0.11.0, as it adds its pieces one at a
  time. It measured no slower, on one short text.
- The guide's [Declaring a grammar native](docs/HOWTO.md#declaring-a-grammar-native)
  has a table of what compiles for both kinds of match and differs. It came from
  a search of the methods both have. Is it all of them, now that `At`, `To` and
  `ToAll` take both?
- The API now has 20 more names for 2026-0061 alone. Do the reference's tables
  still read well to someone new?

**How:**

1. Save v0.11.0's outputs first, and compare: the results and errors of every
   call, the benchmarks (`BenchmarkParse`, `BenchmarkFindAll`, `BenchmarkToNative`,
   `BenchmarkParseErr`; `BenchmarkMatchAt` is new, and `FindErr` and `Split` have
   none), and Raku's tests, which show nothing else moved.
2. Reproduce each finding before reporting it, rank them, and write a failing test
   before each fix. Plant bugs too: for 2026-0062 and 2026-0063 they found a gap
   in the tests each time.
3. Run every fuzz target for a minute.
4. Reread [DESIGN.md](docs/DESIGN.md): does each decision still stand? "A grammar
   says which match it gives" was written on the day it was built.
5. Prune the Ideas with Iain: list them by id, and he keeps, promotes or drops
   each. Check the README's account of where grammar stands.
6. Have the wash-up's own fixes reviewed by a session that didn't write them,
   before the release.

**Done when:** the record is finished, with its checks green, and the review of
the fixes changes nothing. Then delete this task in the commit that finishes it.

## Release v0.12.0

**From:** grammar's session, 2026-12-29 (grammar d92c15fb0dce1b8ff375cc0eb620a16cacf694d0)
**Waiting on:** the wash-up above, and Iain's word before the tag

**What:** the steps are in
[Making a release](docs/MAINTAINING.md#making-a-release). It's v0.12.0 and not
v0.11.1, as Upgrading in the CHANGELOG has a line that won't compile and one that
behaves differently.

**What's known:**

- **The records to mark as shipped** are 2026-0059 to 2026-0063 and the wash-up's:
  `grep -n 'unreleased$' docs/changes/*.md` lists them.
- **The CHANGELOG's Unreleased section** opens with three lines about documents.
  The native calls are what matters to a user, so put them first, and sum the
  release up in its first sentence.
- **The rehearsal** is still to do. jdc-lab, and another program that uses
  grammar, which Iain will point to, compile as they are on
  `d92c15f`, and their tests pass. Their whole output hasn't been compared
  with v0.11.0's. For jdc-lab that's `pipeline compare`.
- **macOS runners** were scarce on 2026-12-29: CI's macOS job was cancelled on
  several commits, with "not acquired by Runner", and then ran again from
  9bf39778cfe1a29176798ccdc77401fe285b7666 on. If it happens at the release, `scripts/macos-check.sh` runs the
  same checks here, on a fresh clone, and passed on
  d92c15fb0dce1b8ff375cc0eb620a16cacf694d0. `main`'s protection wants the job
  itself: see [When something goes wrong](docs/MAINTAINING.md#when-something-goes-wrong),
  and ask Iain before changing any setting.
- **This file has to be gone** before the release. Delete it with this task, in the
  commit that writes the CHANGELOG's entry.

**After the tag,** add a task to jdc-lab's `TODO.md`, committed and pushed there at
once. It takes up v0.12.0 in one commit, with its output the same, and then
declares its grammars native, a grammar at a time, each in a commit of its own.
The guide's "Declaring a grammar native" has what to look for. Then tell Iain
which tasks in scalar's and jdc-lab's `TODO.md` were waiting on this release.

**Done when:** v0.12.0 is tagged on `main`, GitHub's release is made, and the
module proxy serves it.
