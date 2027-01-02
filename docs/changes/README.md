# Change records

How each planned change to grammar went: the plan as it was written,
then what happened. The [CHANGELOG](../../CHANGELOG.md) says what
changed for users, and links here; a record keeps the thinking behind
it, for anyone looking back, including whoever plans the next change.

What's still to be done is on the [roadmap](ROADMAP.md), beside these.

The [practice](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#change-records)
has the rules for a record: when it's opened, that its questions are settled
before work starts, and that the plan isn't edited after. A record is named for
its id, from the same sequence as the roadmap's, and then the change. Those
opened before 2026-11-09 were named for the day work started, and were renamed
to their ids. They're public, on `main` and in every release, like the rest of
`docs/`, so nothing personal goes in them.

## The template

```markdown
# 2026-0007. Title

**Status:** open | in progress | unreleased | shipped in v0.4.0 | dropped

**Decisions:** D1 settled: the answer, in a few words. D2 open: the question, in a few words. | None.

**Origin:** roadmap 2026-0007 | a TODO task from scalar's session (scalar <commit>)

**Depends on:** 2026-0003, if anything

**Started:** 2026-10-26, in <commit>

**Finished:** 2026-10-27

## Decisions

- [x] **D1.** The question? The answer, on 2026-10-26, and why.
- [ ] **D2.** A question still open? The options, and the
  recommendation.

## The plan

The plan as it was when work started, word for word: Serves, What,
Why, What's known, Steps, Done when.

## What happened

- **Outcome:** against Done when.
- **Changes from the plan,** and why.
- **Measurements,** and how they were taken.
- **Tried and reverted,** with the numbers.
- **What's left,** linked to its gap or roadmap item.

## Taking it up

Where a program that uses grammar has to change: what to look for, what
changed, what to write instead or how to keep the old behaviour, and how to
check it. In full, for someone who has only this page and may come to it
several releases later. The CHANGELOG's Upgrading has the short form.
```

## Records

Newest first.

- [A clean-up of how repeats are matched](2027-0016-how-repeats-are-matched.md) (roadmap 2027-0016), open
- [Wash-up since v0.18.0](2027-0015-wash-up-since-v0.18.0.md), shipped in v0.18.1
- [A limit's panic says where it was reached](2027-0013-a-limits-panic-says-where.md) (roadmap 2027-0013), shipped, unreleased
- [A recipe for changing a word list while a program runs](2027-0012-changing-a-word-list-while-running.md) (roadmap 2027-0012), shipped, unreleased
- [Ignoring accents, with `:m`](2027-0011-ignoring-accents.md) (roadmap 2027-0011), open
- [`<( … )>`, which says what part of a match to keep](2027-0010-what-part-of-a-match-to-keep.md)
  (roadmap 2027-0010), open
- [Raku's other spellings](2027-0009-rakus-other-spellings.md) (roadmap 2027-0009), open
- [Limits that belong to a call, not the whole program](2027-0008-limits-that-belong-to-a-call.md)
  (roadmap 2027-0008), shipped, unreleased
- [A second clean-up: matching doesn't need the speed-ups](2027-0007-matching-without-the-speed-ups.md)
  (roadmap 2027-0007), shipped in v0.18.1
- [Wash-up since v0.17.1](2027-0006-wash-up-since-v0.17.1.md), shipped in v0.18.0
- [Wash-up since v0.17.0](2027-0005-wash-up-since-v0.17.0.md), shipped in v0.17.1
- [Wash-up since v0.16.0](2027-0004-wash-up-since-v0.16.0.md), shipped in v0.17.0
- [Every pair of Raku's syntax, compared with Raku](2027-0003-every-pair-of-raku-syntax.md)
  (split from roadmap 2026-0072), shipped in v0.17.0
- [One visual language for railroad diagrams](2027-0002-one-visual-language-for-diagrams.md)
  (roadmap 2027-0002), shipped in v0.17.1
- [Passing on any capture](2027-0001-passing-on-any-capture.md) (roadmap 2027-0001), shipped, unreleased
- [Wash-up since v0.15.0](2026-0079-wash-up-since-v0.15.0.md), shipped in v0.16.0
- [A second name on a call has the call's captures](2026-0078-a-second-name-on-a-call.md)
  (roadmap 2026-0078), shipped in v0.16.0
- [Wash-up since v0.14.0](2026-0077-wash-up-since-v0.14.0.md), shipped in v0.15.0
- [A token goes back into brackets that hold `:!r`](2026-0075-a-token-goes-back-into-brackets.md)
  (roadmap 2026-0075), shipped in v0.15.0
- [Wash-up since v0.13.2](2026-0074-wash-up-since-v0.13.2.md), shipped in v0.14.0
- [A first clean-up of how the code is organised](2026-0072-a-first-clean-up.md)
  (roadmap 2026-0072), shipped in v0.18.0
- [Railroad diagrams](2026-0056-railroad-diagrams.md) (roadmap 2026-0056), shipped in v0.14.0
- [CI's race tests take less time](2026-0071-quicker-race-tests-in-ci.md)
  (roadmap 2026-0071), shipped in v0.14.0
- [Wash-up since v0.13.1](2026-0070-wash-up-since-v0.13.1.md),
  shipped in v0.13.2
- [A quick phrase check for long lists](2026-0069-a-quick-phrase-check-for-long-lists.md)
  (roadmap 2026-0069), shipped in v0.13.2
- [Wash-up since v0.13.0](2026-0068-wash-up-since-v0.13.0.md),
  shipped in v0.13.1
- [Turn away a line without its phrases sooner](2026-0067-turn-away-a-line-sooner.md)
  (roadmap 2026-0067), shipped in v0.13.1
- [`GoRe`, a regex from Go's own library](2026-0065-a-regex-from-gos-own-library.md)
  (roadmap 2026-0065), open
- [Wash-up since v0.12.0](2026-0066-wash-up-since-v0.12.0.md)
  (a `TODO.md` task), shipped in v0.13.0
- [A lookbehind that stops at its place](2026-0057-a-lookbehind-that-stops-at-its-place.md)
  (roadmap 2026-0057), shipped in v0.13.0
- [Wash-up since v0.11.0](2026-0064-wash-up-since-v0.11.0.md),
  shipped in v0.12.0
- [A native match read by path](2026-0062-a-native-match-read-by-path.md)
  (roadmap 2026-0062), shipped in v0.12.0
- [Native calls that say why, and a native `Split`](2026-0063-native-calls-that-say-why.md)
  (roadmap 2026-0063), shipped in v0.12.0
- [A grammar says which match it gives](2026-0061-a-grammar-says-which-match-it-gives.md),
  with the decisions for 2026-0062 and 2026-0063 (roadmap 2026-0061), shipped in v0.12.0
- [A parse and the main concepts, drawn](2026-0060-a-parse-and-the-main-concepts-drawn.md)
  (roadmap 2026-0060), shipped in v0.12.0
- [A design page that can't go out of date](2026-0059-a-design-page-that-cant-go-out-of-date.md)
  (roadmap 2026-0059), shipped in v0.12.0
- [Wash-up since v0.10.2](2026-0058-wash-up-since-v0.10.2.md)
  (a `TODO.md` task), shipped in v0.11.0
- [Start a grammar from EBNF](2026-0055-start-a-grammar-from-ebnf.md)
  (roadmap 2026-0055), shipped in v0.11.0
- [Print a grammar as EBNF](2026-0053-print-a-grammar-as-ebnf.md)
  (roadmap 2026-0053), shipped in v0.11.0
- [Every way a pattern can match](2026-0054-every-way-a-pattern-can-match.md)
  (roadmap 2026-0054), shipped in v0.11.0
- [A search skips to its next start sooner](2026-0051-a-search-skips-to-its-next-start.md)
  (roadmap 2026-0051), shipped in v0.10.2
- [Structured parsing against Participle](2026-0050-structured-parsing-against-participle.md)
  (roadmap 2026-0050), shipped in v0.10.2
- [Parsing leaves an action's own data alone](2026-0049-parsing-leaves-an-actions-data-alone.md)
  (roadmap 2026-0049), shipped in v0.10.1
- [Structs filled from a native match](2026-0046-structs-from-a-native-match.md)
  (roadmap 2026-0046), shipped in v0.10.0
- [Native code assertions](2026-0048-native-code-assertions.md)
  (roadmap 2026-0048), shipped in v0.10.0
- [`ParseErr` tracks failures only once there is one](2026-0047-parseerr-tracks-lazily.md)
  (roadmap 2026-0047), shipped in v0.10.0
- [Native matches and actions](2026-0045-native-matches-and-actions.md),
  with the decisions for 2026-0046 to 2026-0048 (roadmap 2026-0045),
  shipped in v0.10.0
- [Forms of a word in word lists](2026-0011-forms-of-a-word.md) (roadmap
  2026-0011), shipped in v0.9.0
- [Each branch's declarative prefix](2026-0020-each-branchs-declarative-prefix.md),
  with the decisions for 2026-0021 and 2026-0022 (roadmap 2026-0020),
  shipped in v0.9.0
- [`:my` and dynamic variables](2026-0044-dynamic-variables.md)
  (roadmap 2026-0044, shipped in v0.8.0)
- [Rule parameters](2026-0043-rule-parameters.md)
  (roadmap 2026-0043, shipped in v0.8.0)
- [Rule parameters and dynamic variables](2026-0008-rule-parameters-and-dynamic-variables.md),
  the decisions (roadmap 2026-0008), split into 2026-0043 and 2026-0044
- [A rejected search allocates nothing](2026-0027-a-rejected-search-allocates-nothing.md)
  (roadmap 2026-0027, shipped in v0.7.0)
- [Rules in character classes](2026-0042-rules-in-character-classes.md)
  (roadmap 2026-0042, shipped in v0.7.0)
- [Line endings as Raku has them](2026-0041-line-endings-as-raku-has-them.md)
  (roadmap 2026-0041, shipped in v0.7.0)
- [The reference as the map](2026-0039-the-reference-as-the-map.md)
  (roadmap 2026-0039 and 2026-0040, shipped in v0.7.0)
- [A grammar or a parser generator](2026-0038-a-grammar-or-a-parser-generator.md)
  (roadmap 2026-0038), shipped in v0.6.0
- [A tested tour](2026-0033-a-tested-tour.md)
  (roadmap 2026-0033 to 2026-0036), shipped in v0.6.0
- [A search anchored at the start tries only there](2026-0032-anchored-search.md)
  (roadmap 2026-0032), shipped in v0.5.6
- [Phrase needs](2026-0026-phrase-needs.md)
  (roadmap 2026-0026), shipped in v0.5.6
- [Rejecting a text that can't hold a match](2026-0023-rejecting-a-text-that-cant-hold-a-match.md)
  (roadmap 2026-0023), shipped in v0.5.5
- [Keep each rule's starts, not only the last one searched for](2026-0030-keep-each-rules-starts.md),
  shipped in v0.5.3
- [A faster matcher](2026-0025-a-faster-matcher.md)
  (roadmap 2026-0025), shipped in v0.5.2
- [Building only what a code assertion reads](2026-0024-building-only-what-a-code-assertion-reads.md)
  (roadmap 2026-0024), shipped in v0.5.1
- [Code assertions](2026-0003-code-assertions.md)
  (roadmap 2026-0003), shipped in v0.5.0
- [Find skipping positions for regex terminals](2026-0010-find-skipping-positions-for-regex-terminals.md)
  (roadmap 2026-0010), shipped in v0.4.4
- [Failure reports from Find and FindAll](2026-0004-failure-reports-from-find-and-findall.md)
  (roadmap 2026-0004), shipped in v0.4.4
- [Fewer closures in the matcher](2026-0009-fewer-closures-in-the-matcher.md)
  (roadmap 2026-0009), shipped in v0.4.3
- [A trace of a parse](2026-0001-a-trace-of-a-parse.md)
  (roadmap 2026-0001), shipped in v0.4.2
- [A word list's value in a rule with more in it than the list](2026-0029-list-value-beside-lookarounds.md),
  shipped in v0.4.1
- [Name the quantified group in $<k>=( … )?, as Raku does](2026-0028-named-quantified-groups.md),
  shipped in v0.4.0
- [Match paths checked against the grammar](2026-0016-match-paths-checked-against-the-grammar.md)
  (roadmap 2026-0016), shipped in v0.4.0
- [Overlapping matches without the nested ones](2026-0014-overlapping-matches-without-nested.md)
  (roadmap 2026-0014), shipped in v0.3.2
- [Every phrase in a text, overlaps included](2026-0013-every-phrase-overlaps-included.md)
  (roadmap 2026-0013), shipped in v0.3.2
- [Rules whose canonical isn't a phrase](2026-0012-rules-whose-canonical-isnt-a-phrase.md)
  (roadmap 2026-0012), shipped in v0.3.1
- [Limit errors that say where](2026-0002-limit-errors-that-say-where.md)
  (roadmap 2026-0002), shipped in v0.2.4
