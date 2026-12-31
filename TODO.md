# To do

One task, and it waits on Iain. Now is empty in the
[roadmap](docs/changes/ROADMAP.md).

## Finish the wash-up since v0.12.0

**From:** grammar's session, 2026-12-30 (grammar 640a9dc4994dc7e7ab38c491d09f140775128c05)
**Waiting on:** a review of F19's fix, then Iain, for Copilot's.

The audit and its fixes are done, and Iain has kept all three Ideas. The
[record](docs/changes/2026-0066-wash-up-since-v0.12.0.md) has it all. Two things are
left:

1. **A fresh review of F19's fix,** `ratchetPaused` in `node.go`, by a session that
   didn't write it. Iain asked for it on 2026-12-31 (D3). If it changes the code, that
   change is reviewed too.
2. **Copilot's review,** which Iain runs himself, once the first is done. It has read
   the record and the CHANGELOG, and led to F16. It couldn't see this file, so it
   hasn't answered the two questions put to it, which need the code, on `develop`:

- "In `node.go`, `once` clears `state.behind`, and `lookFrom` sets `state.end`
  and `state.behind` for a lookbehind's pattern. Compare every node's `match` in
  `node.go`, `words.go`, `patterns.go` and `params.go`. Is there one that reads
  `st.in` past `st.end` when it takes text, or that keeps only one match where
  `st.behind` is true and `e.ratchet` is false? Give a grammar and a text that
  show it."
- "In `prefix.go`, `prefixer.quant` ports `quant` from NQP's
  `src/QRegex/NFA.nqp`, and adds `p.last(before)`. Is there an alternation where
  a branch that could match is left out by `ranker.order`, outside a lookbehind?
  Give a grammar and a text for which `|` finds no match and `||` finds one."

A finding is checked by running it. One that's right is fixed, with a test, and
that change reviewed by a session that didn't write it.

**Done when:** both are settled, and the record says so: its Reviewed by, its status,
now "in progress", as "unreleased", and its Finished date. Delete this file in the
commit that does that.

The release after it is v0.13.0, a minor one, on Iain's word. Ask before tagging or
changing any setting. `main`'s protection wants the macOS job itself: see [When
something goes wrong](docs/MAINTAINING.md#when-something-goes-wrong).
