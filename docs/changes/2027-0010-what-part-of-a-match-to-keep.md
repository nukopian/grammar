# 2027-0010. `<( … )>`, which says what part of a match to keep

**Status:** open

**Decisions:** D1 settled: a search carries on from the end of all that was matched, as in Raku.

**Origin:** roadmap 2027-0010

## Background

In Raku, `<(` and `)>` mark where a match begins and ends. The rest of the rule still has to match, and is left out.
With `token amount { '£' <( \d+ )> 'k' }`, "£30k" is matched and the text of `amount` is "30".

## Decisions

- [x] **D1.** Where does a search carry on from, after a match that ends early? Where Raku's `:g` does, on 2027-01-02, as
  recommended. That's the end of everything that was matched, with the part that's left out. In Rakudo 2025.11,
  `"aaaa" ~~ m:g/ <( a )> a /` matches at 0 and at 2. If it carried on from the `)>`, it would match at 1 too.
