# 2026-0078. A second name on a call has the call's captures

**Status:** shipped in v0.16.0

**Decisions:** D1 settled: grammar does as Raku does.

**Origin:** roadmap 2026-0078, found by the wash-up [2026-0077](2026-0077-wash-up-since-v0.14.0.md)

**Started:** 2026-12-31

**Finished:** 2027-01-01

## Background

In a grammar, `<p>` calls the rule named `p`, and captures what it matched under the name `p`. A call can
be given more names. `<q=p>` captures the same match as `q` and as `p`, `<q=.p>` captures it as `q` only,
and `$<z>=` in front of either adds the name `z`.

A match has captures of its own, which are those made inside the rule. It can also have a made value, such
as "year" where a word list found "yr".

## Decisions

- [x] **D1.** Should `z`, in `$<z>=<q=p>`, have p's captures and made value, as in Raku? Yes, on
  2026-12-31: grammar does as Raku does, unless there's a good and documented reason that it can't.
  There isn't one here.

## The plan

`Named`, in `node.go`, gives a name to a call that has none, and the call then keeps its captures under
both. For a call that has one already, it keeps only the text. Let a call have any number of names, and
give each of them the whole match.

**Done when:** `$<z>=<q=p>`, `$<z>=<q=.p>` and `$<z>=[ <q=p> ]` are cases in `rakuCases` and give what Raku
gives; and native matches, `CheckPath` and `Alias` in Go agree.

## What happened

- **Outcome:** done as planned. The cases are `NameCall` to `NameCall12` in `rakuCases`. The three forms
  give what Raku gives, as do native matches, `CheckPath`, and `Named` round an `Alias` in Go.
- **Found on the way, and mended with it:**
  - A quantifier after such a call, as in `$<z>=<q=p>+`, was taken as part of what `z` names, so `z` was
    one text. In Raku, `z` is named once for each match, so it's a list.
  - A call given the same name twice, as in `<p=p>` or `$<p>=<p>`, made a list of two matches. In Raku it
    makes one match.
- **How it was checked:** 720 random grammars, whose calls had up to three names, with and without
  brackets, quantifiers and alternatives, were run in Raku and in grammar. They matched 2,087 texts between
  them, and there was no difference.
- **What that missed:** none of those grammars put `%%` after a name, or a space before a quantifier in a
  `rule`. Raku then gives `z` all of the text, and this change gave it a list. The wash-up
  [2026-0079](2026-0079-wash-up-since-v0.15.0.md) found it and mended it, before the release.
- **Speed:** `BenchmarkParse` and `BenchmarkFindAll` are no slower than in v0.15.0, and use the same memory.

## Taking it up

This is for a program that moves from v0.15.0 or before. It covers this change and the wash-up's, as they
shipped together. A program that has none of the forms below needs no change. In your grammars, look for
`>=<` with an `=` before the next `>`, for a call named after its own rule, and for `$<name>=` with `%%`, or
a space and then a quantifier, after what it names. In Go, look for `Named(` round `Alias(`, `AliasOnly(` or
another `Named(`, and for `Alias` with the same name twice.

### `$<z>=<q=p>` and `$<z>=<q=.p>`

- **What changed:** `z` was the text only. It now has p's captures and its made value, as `q` has.
- **What you'd see:** where `p` finds "yr" in a word list and makes "year", a string filled from `z` was
  "yr" and is now "year", with no error. Where `p` has captures of its own, `z` is no longer plain text, so
  filling a string from it is an error, and the text is at `At("z.~")`.
- **To keep the old behaviour:** put the call in brackets, `$<z>=[<q=p>]`. In a `rule`, leave no space
  inside the brackets. A space there matches the space in the text, so `z` would be "yr " and not "yr". In
  Go, it's `Named("z", Seq(Alias("q", "p"), Seq()))`.

### `$<z>=<q=p>+`, and `*`, `?` or `**` in place of `+`

- **What changed:** `z` was one match, of all the text that the repeat took. With `+`, `*` or `**`, it's now
  a list, with a match for each time `p` matched. With `?`, it's one match, or missing if `p` didn't match,
  where it was an empty match.
- **What you'd see:** code that reads `z` as one match finds a list. `$<z>` later in the grammar can match
  something else: after `$<z>=<q=p>+ % ','`, it matches the last item only, where it matched the whole
  list. After `$<z>=<q=p>?`, it no longer matches if `p` didn't.
- **What won't compile:** `$<z>` passed to a rule, as in `<r($<z>)>`, or put in a string, as in `"$<z>"`. A
  list can be used for neither.
- **To keep the old behaviour:** put the call and its quantifier in brackets, `$<z>=[<q=p>+]`. In a `rule`
  with a separator, leave no space before the `%` either: `$<z>=[<q=p>+% ',']`.

### `<p=p>`, `$<p>=<p>`, `$<z>=<z=p>` and `$<p>=<q=p>`

- **What changed:** the name that's given twice was a list, with the same match in it twice. It's now that
  one match.
- **What you'd see:** `At("p[0]")` and a path such as "p.0.amount" find nothing.
- **What doesn't change:** where `p` can match more than once for another reason, as in `$<p>=<p>+`, it's
  still a list, with each match in it twice, as in Raku.
- **What to write instead:** `At("p")`, and "p.amount". The second name does nothing, so `<p>` alone gives
  the same. There's no way to keep the list of two.

### `$<z>=<p>+ %% ','`, and `$<z>=<p> +` in a `rule`

- **What changed:** `z` was a list, with a match for each time `p` matched. It's now one match, of all the
  text, with the separators and spaces in it. `p` has the list, as it did. The same goes for `*`, `?` and
  `**`, and for `$<z>=( … )`, `$<z>=@list` and `$<z>=$0` in place of the call.
- **What you'd see:** code that reads `z` as a list finds one match.
- **With `?`, `z` was never a list.** It was the match, with its captures and made value, and was missing if `p`
  didn't match. It's now the text only, and always there. In `rule { $<z>=<p> ? … }`, a string filled from
  `z` was "year", for the text "yr", and is now "yr ", with the space after it, and with no error.
- **With `$<z>=( … )`,** the matches are under a number, as if it had no name, so the numbers of the `( … )`
  after it go up by one. Change them later in the grammar too: `$0` that meant the next `( … )` is now this
  one's list. If it's passed to a rule, as in `<r($0)>`, the grammar won't compile.
- **What doesn't change:** a quantifier straight after what's named, with `%` or no separator, as in
  `$<z>=<p>+ % ','`. A call with two names, as in `$<z>=<q=p>+ %% ','`, was one match before, and still is.
- **To keep the old behaviour:** put the name in the brackets, and the quantifier straight after them. With
  `%%`, leave no space inside the brackets: `[$<z>=<p>]+ %% ','`. In a `rule`, where the space was before the
  quantifier, move it inside them: `[ $<z>=<p> ]+`.

### How to check it

`CheckPath` says when a path can't be there, as "z.0" can't when `z` is one match. Compare the output of
your program on both versions, as some of these give no error.
