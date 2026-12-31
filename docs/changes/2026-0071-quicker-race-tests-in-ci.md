# 2026-0071. CI's race tests take less time

**Status:** shipped in v0.14.0

**Decisions:** D1 settled: a push uses the race detector only for the tests that use several
goroutines. D2 settled: the whole suite runs with it every Monday, and before a release.

**Origin:** roadmap 2026-0071

**Started:** 2026-12-31, from e09d6ea1bf2140f46fe5942ab2199efe00e8720b

**Finished:** 2026-12-31

## Background

Go's race detector, `go test -race`, finds places where two goroutines use the same memory
at once without taking turns, which can corrupt it. It watches every read and write, so
tests take several times as long with it. It can only find something when a test runs more
than one goroutine.

CI is what GitHub runs on every push: the tests on Linux with the oldest and newest Go that
grammar supports, and on macOS and Windows, with other checks. Work can't be released until
it has finished.

## Decisions

- [x] **D1.** Which tests run with the race detector on every push? Only those that use
  several goroutines, on 2026-12-31, as recommended. Every test still runs on every push, on
  both versions of Go, but without the detector.
  - The question was first whether four slow tests should run without it: `FastPaths`,
    `PrefixTables`, `Needs` and `Starts`. Claude had said that those four were most of the
    work. CI's log showed that they weren't, so Iain was asked again with the right figures.
- [x] **D2.** When does the whole suite run with the race detector? Every Monday, and before
  each release, on 2026-12-31, as recommended. A race could be in code that nobody expected
  to be used from two goroutines, and this is what would find it.

## What's known

**In CI,** the last six runs on `develop` before this took 14 to 20 minutes for the slower of
the two Linux jobs. The step that runs `go test -race` was 12 to 18 minutes of it. In the
run for v0.13.2's release, that step had two parts, side by side:

| Part | Go 1.25 | Newest Go |
|---|---|---|
| The four slow tests, each in a process of its own | 2 to 3.5 minutes | 2 to 3.5 minutes |
| All the other tests, in one process | 15.4 minutes | 15.5 minutes |

**On an Apple M2,** the other tests were run by themselves, with and without the detector:

| Tests | Without the detector | With it |
|---|---|---|
| All 448 of them | 1 minute 43 seconds | 10 minutes 56 seconds |
| `TestNativeMatchesScalar`, the slowest | 9 seconds | 89 seconds |
| 11 that share data between goroutines | not timed | 4 seconds |

- **The time is spread out.** The ten slowest tests are two thirds of it, so moving a few
  tests to processes of their own wouldn't be enough.
- **Nearly all of those tests use one goroutine.** They compare two ways of getting the same
  result, one after the other.

## The plan

**Serves:** speed

**What:** on a push, run every test without the race detector, and then those that use
several goroutines again with it. Run the whole suite with it every Monday, and before a
release.

**Why:** every push waits for CI, and so does every release.

**Steps:**

1. Write a script, `scripts/race.sh`, that names the tests that use several goroutines and
   runs them with the detector, or runs the whole suite with it. CI and a person use the same
   one.
2. Add a test that reads the tests' source, finds each one that starts a goroutine, and fails
   if the script doesn't name it. Plant a mistake to show that it notices.
3. Change the push's Linux jobs to run the suite without the detector, and then the script.
4. Add a workflow that runs the whole suite with the detector every Monday, and can be
   started by hand.
5. Measure a real CI run, and compare it with the ones before.
6. Say in MAINTAINING, CLAUDE.md and the README which tests run with the detector and when,
   and add the full run to the release steps.

**Done when:**

- the slower Linux job takes less than half the time it did;
- every test still runs on both versions of Go on every push, compared with Raku;
- a planted race in a test that uses several goroutines fails the push's run;
- a test that starts a goroutine and isn't in the script fails the suite;
- the documents say what runs when.

## What happened

**Outcome:** the slower of the two Linux jobs takes 3.5 minutes. In the six
runs before, it took between 15.6 and 21.5. The plan's figure, 14 to 20, was from an earlier
set of runs. Everything under Done when is met.

These are from CI's run for 49035b4, the first to finish with the change, beside the last six
runs without it:

| Job | The six runs before | With the change |
|---|---|---|
| Linux, the newest Go | 13.9 to 21.5 minutes | 3.5 minutes |
| Linux, Go 1.25 | 13.3 to 20.2 minutes | 3.1 minutes |
| macOS | 2.3 to 3.5 minutes | 3.4 minutes |
| Windows | 3.5 to 6.3 minutes | 6.2 minutes |
| Fuzzing | 4.0 to 4.1 minutes | 4.1 minutes |

- **A push now waits for the slowest of these, about 6 minutes.** That's the Windows job, which
  this didn't change.
- **In the Linux jobs,** running every test takes a little over 2 minutes, and running 14 of
  them again with the race detector takes 14 to 25 seconds, most of it building.
- **Every test still runs on both versions of Go,** and CI still fails if a test that compares
  with Raku was skipped.
- **Two mistakes were made on purpose, and both were caught.** A new test that started a
  goroutine, and wasn't in the script, failed `TestRaceScript`. A race put into
  `TestStartsSharedAcrossRules` failed `scripts/race.sh`.
- **The whole suite passes with the race detector,** by `scripts/race.sh all` on an Apple M2,
  in 11.5 minutes.

**Changes from the plan:**

- **14 tests start goroutines, not 11.** The other three also run Raku. One of them starts its
  goroutine in a function that it calls, so the check follows those calls. The
  [wash-up](2026-0074-wash-up-since-v0.13.2.md) had it follow methods and variables too.
- **The tests that run Raku run once in each job.** They used to run a second time, to check that
  none was skipped. Now the first run's output is checked, which saves about a minute.
- **Installing Rakudo is a step of its own,** in `.github/actions/rakudo`, as two workflows need
  it.

**What's left:** the run every Monday hasn't been tried in CI, as GitHub only starts a new
workflow once it's on `main`. Start it by hand after the next release, with
`gh workflow run race.yml --ref develop`, and see that it passes.
