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

**Done so far,** on 2026-12-30, in the
[record](docs/changes/2026-0064-wash-up-since-v0.11.0.md): the audit, the fixes
(34eb13816c989a1326ed474d8f6d55deb1453b20 and
2cdd586bd4b1dba5e4dbad1cc0697fd7a3993681), fuzzing, the comparison with v0.11.0,
and the Participle figures.

**What's left:**

1. A review of `0c79bb2..develop` by a session that wrote none of it, nor the
   native calls. It reports, and doesn't fix. If it changes the code, that change
   is reviewed too.
2. Prune the Ideas with Iain: 2026-0052 and 2026-0056.
3. CI green on the last commit, macOS included.
4. Finish the record: its status, its Finished date, Reviewed by, and CI.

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
