# To do

## Keep the empty match of a limited repeat, as Raku does

**From:** grammar's session, 2026-12-29 (grammar 358d1d843764b7bdd356c351e337f8c973532798, work uncommitted)
**Waiting on:** Iain: it changes what a match holds

**What:** `token TOP { <a>? }; token a { b* }` on "" gives an `a` of "" in
Raku, and no `a` in grammar. It's the same for `<a> ** 0..2`, `<a> ** 1..3`,
`(b*)?` and `[ <a> ]?`, and for `<a>* % ','`, whose first `<a>` is dropped.
Which texts match is the same: only the captures differ. The reference
doesn't list it.

**Why:** where the two differ, Raku is right. Found by running XML's
grammar, as `FromEBNF` writes it, in both: `CharData?` with `[^<&]*`.

**What's known:** `Quant.iter` and `Quant.take`, in `node.go`, refuse an item
that matched no text once there are enough, so that `<a>*` ends. Raku has no
such guard, and loops for ever on `<a>*` and `<a>+`, which is listed as a
difference and should stay. It's needed only with no maximum, and with a
separator only after the first item. **A program can notice:** `m.At("a")` is
then defined and empty, where it was undef, so an `Or` after it does nothing.

**Steps:** add the shapes above to `rakuCases`, with a `regex` and a `token`
of each, leaving out those Raku never returns from. Relax the guard in both
places. Take out the change to `CharData` in `fromebnf_test.go`'s `init`. Say
so in the CHANGELOG, in bold, as captures change. Rework jdc-lab against the
checkout and compare its output.

**Done when:** every shape gives Raku's captures, and jdc-lab's output is
unchanged or its differences are understood.
