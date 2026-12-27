# 2026-0043. Rule parameters

**Status:** shipped, unreleased

**Decisions:** settled in [2026-0008's record](2026-0008-rule-parameters-and-dynamic-variables.md),
which has what Raku does too.

**Origin:** roadmap 2026-0043, split from 2026-0008

**Finished:** 2026-12-27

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

- **Outcome:** done, against its Done when. 29 grammars in `rakuCases` match
  as Raku's do, and `TestParamErrors` has what 50 mistakes say.
- **Grammars without parameters are about as fast as before,** on seven
  benchmarks, six runs each: five are within noise, and two searches,
  `FindProse` and `FindPhrases`, are about 1% slower. jdc-lab's pipeline
  gives the same output over 29,597 ads, in the same time. The first
  version was worse: `Parse` was
  4.4% slower, from a function call added between a rule call and its
  body. It's written out twice instead.
- **Random grammars were compared with Raku:** about 1,765, with parameters
  passed from rule to rule, and none differed. The first two attempts
  proved nothing, as a planted bug went unnoticed: one was cut short, and
  the other's grammars hardly used what they were passed. The third's texts
  are made from the parameters, and the same bug showed in 97 of 400.
  Raku looped for ever on two, which repeat something empty.
- **Two faults in Rakudo 2025.11 aren't copied,** and are listed as
  differences. It dies when it backtracks into a `regex` that takes
  arguments, as it calls it again without them. And it reads a variable
  in a lookbehind backwards, so `<?after $c>` finds "ab" when `$c` is
  "ba".
- **Found on the way:** `$<k>=$<q>+` captured once, not once for each match;
  and `"\$"` kept its backslash. Both are fixed. `"{ … }"` is text, where
  Raku runs it, which wasn't listed as a difference and is now.
- **More names than D7 lists:** `SilentWith`, for `<.name(…)>`, and
  `AssertWith` and `AssertNotWith`, as a function in a grammar built in Go
  has no other way to be given a variable. `Params` takes the parameters as
  Raku writes them, `"$label, $sep = ':'"`, so defaults needed no name.
- **Stricter than D4:** a capture made more than once can't be passed, nor
  one from outside the `( … )` it's used in. Raku allows both, joining the
  first's matches with spaces. Each is an error that says so, and a row in
  the reference's differences.
- **Left-recursion:** a variable counts as matching something, or nested
  brackets, `$open [ <nest($open)> | \w ]*`, would be refused. A rule given
  an empty string can so call itself for ever, and stops at `DepthLimit`.
- **What's left:** `:my` and dynamic variables, 2026-0044.
- **The wash-up before v0.8.0** found four faults in this, none released. A
  slice or a match given to `Args`, or to anything else that takes a value,
  was passed as "ARRAY(0x…)", so the match failed and nothing said why; it
  panics now, and says what to pass. `"$x.b.c()"`, `"$x.^b()"` and `"$x.[0]"`
  were text, where Raku calls or indexes; they're errors, as `"$x.b()"` was.
  `<f ('a')>`, with a space, was taken, where Raku refuses it. And `-0.0` was
  passed as "-0", where Raku has "0".
