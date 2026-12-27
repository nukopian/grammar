# 2026-0043. Rule parameters

**Status:** in progress

**Decisions:** settled in [2026-0008's record](2026-0008-rule-parameters-and-dynamic-variables.md),
which has what Raku does too.

**Origin:** roadmap 2026-0043, split from 2026-0008

**Started:** 2026-12-27, on the branch `experiment/2026-0043-rule-parameters`,
from `develop`

## The plan

**Serves:** Raku

**What:** `token field($label, $sep = ':') { $label $sep … }`, called as
`<field('Salary')>` or `<field: 'Salary', '='>`; `$c?` for one that can
be left out; `$label` matching its value as text, and in `"$indent  "`;
`{}`, an empty block; `<?{ atMost($/, $max) }>`; `Args`, for the rule a
parse starts at; and the same in grammars built in Go.

**Why:** one rule for every labelled field, a list nested by indentation,
or a limit that differs from call to call.

**Steps:**

1. Work on a branch, so that `develop` stays as it is until this pays.
   Keep the benchmarks from before.
2. The cases in `rakuCases` first, with Raku saying what's right.
3. The variables in force, a list on the state, put back for what follows
   a call. Then the nodes: a variable, an interpolated string, a call with
   arguments, and a rule's parameters, in every switch over the nodes.
4. The parser: signatures, arguments, variables, `{}`, and the errors D4,
   D5 and D8 ask for, `token TOP { $c }` among them.
5. `Args`, and the builder's `CallWith`, `Var`, `Params` and
   `AssertionWith`.
6. `FuzzCompile` and `FuzzMatch` taught the syntax, and random grammars
   compared with Raku.
7. Benchmarks: grammars without parameters as fast as before, within
   noise. If they aren't, the design changes or the branch is dropped.
8. A recipe in the guide, the reference, the differences, the gap and the
   CHANGELOG.

**Done when** each form matches as Raku's does, with cases in the Raku
tests; the mistakes D4, D5 and D8 name are errors that say what to do;
grammars without parameters are no slower; and the documents have it.

## What happened

