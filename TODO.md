# To do

Work for a later session, with enough to do it cold. Each task is
removed in the commit that completes it, and this file with the last
one; it never reaches `main`.

## Merge 2026-0032 and 2026-0026 into develop, and release them

**From:** jdc-lab's session, 2026-12-12 (jdc-lab ede3f17ac506e771e8df7b8284b9e39706b8d1d5)
**Waiting on:** nothing

**What:** two experiment branches, each done, tested and measured, with
its record finished, its CHANGELOG line and the reference updated:

- `experiment/2026-0032-anchored-search` (f668dac094d83a8db07b472da94517989029e256):
  a search for a grammar whose every match starts with `^` tries only
  the start of the text. `BenchmarkFindAnchored` −27%; jdc-lab's sieve
  −7.5%.
- `experiment/2026-0026-phrase-needs` (62707db84ad596a955715f5052e13e24de2ec3ac):
  phrase needs, so a search rejects a text holding none of the words
  every match needs. `BenchmarkFindPhrases` −84%; jdc-lab's sieve
  −22%, and its full runs −8% in wall and CPU time.

Both merged: the sieve −27%, full runs −9%, with every output of the
lab's unchanged. The figures, each branch alone and both together, are
in each record's What happened.

**Why:** jdc-lab's sieve dogfoods grammar; these were its two largest
costs in grammar, found by profiling it.

**Steps:**

1. Review each branch: `git diff develop...experiment/2026-0032-anchored-search`,
   and the same for 2026-0026.
2. Merge 2026-0032, then 2026-0026, each with `git merge --no-ff`.
   The second conflicts in three files:
   - `starts.go`: `ruleStartsOf` takes both fields, and is made with
     keys, as both add one:

     ```go
     type ruleStartsOf struct {
     	s        *starts
     	empty    bool
     	needs    *starts      // see needsOf; nil: none
     	phrases  *phraseNeeds // see phrasesOf; nil: none
     	anchored bool         // every match starts with ^; see anchorFinder
     }
     ```

     ```go
     	r := ruleStartsOf{s: s, empty: empty, needs: g.needsOf(rule), phrases: g.phrasesOf(rule),
     		anchored: (&anchorFinder{g: g, rules: map[string]bool{}}).rule(rule)}
     ```

   - `CHANGELOG.md`: keep both lines under Unreleased.
   - `ROADMAP.md`: each branch removes its item from Now, which is left
     with "Nothing yet."

   This merge was tried on 2026-12-12: `go test` passed on it, and the
   lab's measurements of both together were taken from it.
3. `go test -race ./...`, and `FuzzMatch` for a few minutes, on the
   merge; push `develop`, and check CI.
4. Release, as docs/MAINTAINING.md's Making a release has it: a minor
   patch release, v0.5.6, as neither breaks anything (needs, roadmap
   2026-0023, came in v0.5.5 the same way); ask Iain before tagging. Each
   record's status becomes "shipped in" the version.
5. Delete both branches, here and on GitHub.
6. jdc-lab's `TODO.md` has a task to take up the release, waiting on
   it: tell Iain it can now be done.

**Done when** both are in a release, the branches are gone, and this
task is removed.
