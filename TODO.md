# To do

One task, for a new session. Iain asked for it on 2026-12-30. No feature is half
done, and Now is empty in the [roadmap](docs/changes/ROADMAP.md).

## Wash up everything since v0.12.0

**From:** grammar's session, 2026-12-30 (grammar 1d9c8596f5036a09b5ee277eebbf278ec8963427)
**Waiting on:** CI's jobs, but for macOS, being green on `develop`'s last commit.
All of them were still queued on 2026-12-30 when this was written, for this commit
and the two before it. `gh run list --branch develop` shows them.

**What:** audit `v0.12.0..develop` for crashes, correctness, inconsistency,
inefficiency and slop, as Wash-ups in the practice asks, and keep a record as the
work goes. Read `../claude-practice/templates/wash-up.md` first. The record takes
the next id, 2026-0066 unless the roadmap's `last-id` has moved on.

**What's known:**

- **It's nearly all one item,** 2026-0057, in four rounds: f7ee0ca, 342360c,
  6af0fdc and 14b8105. A lookbehind stops at its place, and finds any way its
  pattern can end there. The
  [record](docs/changes/2026-0057-a-lookbehind-that-stops-at-its-place.md) has
  each round. All of it was written by one session, on one day.
- **Each round found that the one before had left something wrong,** so expect
  more. 14b8105 mended a fault that 6af0fdc made: a `token` called from a
  lookbehind kept another match than it keeps anywhere else.

**Where to look hardest:**

1. **What a lookbehind calls.** `st.behind` stays true inside a `token`, a
   `regex` or a proto that it calls. Compare what each matches there with what it
   matches with no lookbehind, for every kind of node, not only `|`.
2. **Regexes asked by length** (`reSpan`, in `node.go`). `readsBack` finds what
   can't be read backwards by looking for `\k`, `\G`, `(?>`, `(?(` and `\1` to
   `\9`. Is anything missing: a lazy quantifier, an inline option, a balancing
   group, a `(?x)` comment? Regexes joined by `asRegex` share their groups' names
   and numbers.
3. **Time.** Look for a pattern that takes far more steps than on v0.12.0, or runs
   past `StepLimit` where it didn't: a `Re`, a list or a pattern list inside
   repeats, and lookbehinds inside lookbehinds. The CHANGELOG says "over four
   times" and "about four fifths" for the worst that was measured.
4. **`FuzzMatch`** ran for a minute on each round and found nothing. Check that it
   makes lookbehinds with regexes and lists in them, and compares them with
   something. If it doesn't, that's a gap in the tests.
5. **A time-out that wasn't looked into.** While measuring the third round, a
   benchmark of the code before it stopped once with regexp2's "match timeout after
   100ms". It looked like a busy machine, and nobody checked.
6. **The documents.** [Looking behind](docs/REFERENCE.md#looking-behind) grew a
   round at a time. Does it still read as one piece? Do the CHANGELOG's five
   bullets on lookbehinds, and its Upgrading, say it as simply as they could?

**macOS runners:** GitHub often has none to give, and waiting for one has cost
hours. So don't wait:

- After each push, run `scripts/macos-check.sh`. It runs that job's checks here,
  on a fresh clone, in about a minute. It passed on
  1d9c8596f5036a09b5ee277eebbf278ec8963427.
- A macOS job that's queued, or cancelled with "The job was not acquired by
  Runner", says nothing about the code. Note it in the record's Checks beside what
  the script gave, and go on.
- One that ran and failed is a real failure, and stops the wash-up like any other.
- The other jobs have to be green: Linux on both Gos, Windows, fuzz, history and
  secrets.
- At the release, `main`'s protection wants the macOS job itself. See [When
  something goes wrong](docs/MAINTAINING.md#when-something-goes-wrong), and ask
  Iain before changing any setting.

**Then two reviews, before any tag:**

1. **An independent one,** by a session that wrote none of this, as the practice
   asks. It works in a copy, runs the code, compares it with v0.12.0, and reports
   without fixing. It sees the code first and the records after. Iain wants Claude
   to start it. If its findings change the code, that change is reviewed too.
2. **Copilot's,** which Iain runs himself. Give him a precise question or two to
   put to it.

**After it, the release is v0.13.0,** a minor one and not v0.12.1, decided on
2026-12-30. A lookbehind that let something through can now stop it, and the
other way about, with nothing to tell a program's author: the CHANGELOG's
Upgrading has several lines that open with **Behaves differently**. Before v1, a
change like that bumps the minor version. The release is a task of its own, on
Iain's word.

**Done when:** the record is finished, its checks are green, and a review changes
nothing. Delete this file in the commit that finishes it.
