# 2026-0044. `:my` and dynamic variables

**Status:** in progress

**Decisions:** settled in [2026-0008's record](2026-0008-rule-parameters-and-dynamic-variables.md),
which has some of what Raku does too.

**Origin:** roadmap 2026-0044, split from 2026-0008

**Started:** 2026-12-27, on the branch `experiment/2026-0044-dynamic-variables`,
from `develop`

## The plan

**Serves:** Raku

**What:** `:my $x = …` in a rule, and `:my $*CUR = …`, which every rule
it calls can see, as in Raku, with `With("CUR", "£")` to supply one from
Go.

**Why:** a value that many rules need, such as a currency, without
passing it through each one between. Protos need it too, as Raku doesn't
pass their arguments on.

**What's known,** asked of Rakudo 2025.11 on 2026-12-27, beyond what
2026-0008's record has:

- A rule has one set of variables, whatever group they're declared in:
  one declared in a `[ … ]`, a `( … )` or a `<?before …>` is there after
  it.
- A dynamic variable hides the caller's from the start of the rule that
  declares it, though it has no value until the `:my` is reached.
- `:my $*C` twice in a rule is one variable, with a warning. `:my $x;`,
  with no value, leaves the one it has.
- `:my` doesn't make captures ready: `<q> :my $x = $<q>;` needs a `{}`.
- `~$<q>` is the text, or "" if there's no capture, where `$<q>` is then
  nothing.
- A space after a `:my …;` in a `rule` matches nothing; one before it is
  as after any atom.
- A `$*X` that isn't there can be passed on or assigned. Using it dies.
- Backtracking past a `:my` doesn't undo it, so `[ a :my $x = 'x'; z || a ]
  "[$x]"` matches "a[x]", from the branch that failed.
- A parameter can be dynamic too: `token a($*C)`.

**Steps:**

1. Work on a branch, with the benchmarks from before.
2. The cases in `rakuCases`, with Raku saying what's right.
3. The variables in force stay a list that's never changed, each now
   holding its caller's, for a `$*X` to be looked up through. A `:my` puts
   a changed copy in its place. Whatever commits to a match and then fails
   puts back the one it started with.
4. The parser: `:my`, `$*X` wherever `$x` goes, and errors for what's left
   out.
5. `With`, and the builder's `My`; an error for a `$*X` that isn't there.
6. The fuzz tests, and random grammars compared with Raku.
7. Benchmarks: grammars without variables as fast as before.
8. Recipes, the reference, the differences, the gap and the CHANGELOG.

**Done when** both work as Raku's do, with cases in the Raku tests, a
dynamic variable that isn't there is an error that says so, and the
reference's gap is gone.
