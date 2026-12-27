# 2026-0008. Rule parameters and dynamic variables

**Status:** split into 2026-0043 and 2026-0044, and retired

**Decisions:** all settled on 2026-12-27, as recommended. D1: two items.
D2: a value is a string, a number, a variable, a capture or an
interpolated string. D3: code assertions take variables as arguments. D4:
a capture passed without `{}` is a compile error. D5: mistakes are compile
errors, but for a missing `$*X`. D6: Go can supply both. D7: the names in
Go. D8: `<$x>`, `** {$n}`, named and typed parameters, arrays and
assignment are left out.

**Origin:** roadmap 2026-0008. It was split, as D1 says, into
[2026-0043](2026-0043-rule-parameters.md), rule parameters, and
2026-0044, `:my` and dynamic variables, which has a record of its own once
work on it starts. This one keeps the decisions for both.

## Decisions

All settled on 2026-12-27, each as recommended.

- [x] **D1.** Is it one item or two? Settled: two, each M (3), with
  2026-0008 retired. First parameters, which bring variables, values and
  the stack they live on. Then `:my`, for both `$x` and `$*X`, which adds
  a way to declare them and looks them up through the rules that called.
  Each is useful alone, and the first proves the cost before the second
  is built on it.
- [x] **D2.** What can a value be, in a call or after `:my … =`?
  Settled: a quoted string, a number, a variable, a capture
  (`$<q>`, `$0`), and a double-quoted string with variables in it, as
  `<list("$indent  ")>`, which is what indentation needs. A variable in
  a rule matches its value as literal text, as in Raku, so "a+" matches
  "a+". This changes what `"a$c"` means in an existing grammar: it's the
  text `$c` today, and an undeclared variable in Raku. Any other Raku
  expression is an error, as other code is now.
- [x] **D3.** How does a code assertion see variables? Settled: only
  as arguments, `<?{ atMost($/, $max) }>`, which is the same source in
  Raku with a `sub atMost($/, $max)`. A Raku sub could read `$*MAX` for
  itself; a Go function has nowhere to read it from, so it's passed too.
- [x] **D4.** What if a capture is passed without an empty block before
  it? In Raku, `<q> \w+ <close($<q>)>` fails, as `$/` isn't up to date
  until a block runs: `<q> \w+ {} <close($<q>)>` matches. Settled:
  accept `{}`, and make leaving it out a compile error that says to add
  it. The other choices are to match nothing, as Raku does, which is a
  trap, or to work without it, which is a grammar that fails in Raku.
- [x] **D5.** When is a mistake reported? Raku reports each as it
  matches. Settled: too many or too few arguments is a compile error,
  as a missing rule is, and so is a `$x` that isn't declared. A `$*X`
  can't be known until the parse, as Go may supply it (D6), so it's
  reported as a limit is: `Parse` panics, and `ParseErr` returns an error
  naming it and the rule.
- [x] **D6.** Can Go supply values? Settled: yes, both, as options:
  arguments for the rule a parse starts at, Raku's `:args`, and dynamic
  variables, as a `my $*CUR` around Raku's `.parse` is. That's what lets
  one compiled grammar serve each currency.
- [x] **D7.** What are the names in Go? Settled: `Args("£")` and
  `With("CUR", "£")` for the options; `CallWith("amount", …)`,
  `Var("cur")`, `Params(body, "cur")` and `My("CUR", value)` for grammars
  built in Go; and `AssertionWith(name, fn)`, whose function also takes
  the arguments. `Assertion` stays as it is.
- [x] **D8.** What's left out? Recommended, each an error that says so:
  - `<$x>`, a pattern in a variable, which would be compiled as it
    matches. Pattern lists do most of it, and Rakudo 2025.11 itself
    refuses it for a parameter or a `:my $x`, taking only `<$*X>`.
  - `x ** {$n}`, named parameters (`:$cur`), types (`Str $cur`), and
    arrays, which word lists cover. Each could follow if it's wanted.
  - Assigning in a block, `{ $*CUR = ~$0 }`. Raku doesn't undo it when it
    backtracks, so it leaves values from paths the parse gave up. `:my
    $*CUR = ~$<cur>`, after the capture, does the usual job.

## What's known

**What it's for.** A rule that takes the label, so that each field of a
posting doesn't need a rule of its own:

```raku
grammar Posting {
    token TOP { <field('Salary')> \n <field('Hours', '=')> }
    token field($label, $sep = ':') { $label $sep \h* $<value>=[\N+] }
}
```

It also gives lists nested by indentation, a limit that differs from call
to call, and one grammar for each currency. Nothing in jdc-lab needs it
today, so it serves Raku, and dogfooding would have to find it a use.

**What Raku does,** asked of Rakudo 2025.11 on 2026-12-27:

- Defaults (`$sep = ':'`), optional parameters (`$c?`) and `<field:
  'a', 'b'>` work, as do arguments in lookarounds, aliases and `rule`s.
  A variable takes a quantifier, and follows `:i`.
- An extension's version of a rule has its own parameters, and a call
  with the wrong number dies.
- A proto doesn't pass its arguments to its candidates, which die. A
  dynamic variable reaches them, so that's the way to do it.
- A dynamic variable is seen by every rule called while the rule that
  declared it runs, and no longer once it has returned: after `<a>`,
  where `a` declares `$*C`, `$*C` is the caller's again. An inner
  declaration hides an outer one.
- In a `|`, a variable ends the declarative prefix: `[ ab | $c ]`, with
  `$c` as "abc", takes "ab" of "abcd", where grammar would take the
  longest. That's the difference already listed for `|`, as for a
  backreference, and 2026-0020 would close it.

**What grammar does today.** `:my`, parameters and arguments are compile
errors, but `token TOP { $c }` compiles, as `$` and then `c`, which can
never match, with nothing said. Raku says `$c` isn't declared. This
closes that.

**How it would be built:**

- The variables in force are a linked list on `state`, never changed once
  made. A call to a rule that has parameters or a `:my` puts a new one in
  front. What follows the call runs inside it, so the caller's list is
  put back for that, and the rule's own again if the match backtracks
  into it. Rules with neither pay for one check.
- That's the design measured on 2026-11-02 at 0.2%, within noise. A
  pointer on `env`, passed to every node, cost 2.1%, and widening `env`
  for code assertions cost 5 to 15%
  ([record](2026-0003-code-assertions.md)).
- A `$x` is looked up by its rule as well as its name, so a rule can't
  see its caller's. A `$*X` is looked up by name alone.
- What a rule can start with, and needs, is worked out once for each
  grammar, so a variable there counts as "anything", and so does one that
  could be empty. That makes a search for a rule that starts with one
  slower, as it can't skip ahead.
- Every switch over the nodes needs the new ones, as for code
  assertions, and `Trace` and failure reports show the value: "expected
  'Salary' ($label)".

## The plan

Each item's record has its own.
