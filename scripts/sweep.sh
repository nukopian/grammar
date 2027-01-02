#!/bin/sh
# Runs all of the sweep: grammars made from every pair of the pieces of Raku's
# syntax, and from three at once where a repeat may keep what's in it, and
# ones that pass on what they capture, each matched here and in Rakudo; and
# text with every character that has to be escaped, as an error message writes
# it. CI runs a sample of it. It takes about 40 minutes the first time.
# Rakudo's answers are kept in the folder it's given, so that running it again
# with the same folder takes about three minutes, which is how to check a
# change to the matcher. Run it before each release, as docs/MAINTAINING.md
# says.
#
#   scripts/sweep.sh ~/.cache/grammar-sweep
set -eu
keep=${1:?"give it a folder to keep Rakudo's answers in"}
mkdir -p "$keep"
keep=$(cd "$keep" && pwd)
cd "$(dirname "$0")/.."
command -v raku > /dev/null || { echo "sweep.sh: raku isn't installed" >&2; exit 1; }

tests=$(mktemp -d)
trap 'rm -rf "$tests"' EXIT
go test -c -o "$tests/sweep" .
failed=0
for part in $(seq 1 24); do
	if "$tests/sweep" -test.v -test.run '^Test(SweepMatches|ThreePiecesMatch|ValuesMatch)Raku$' -test.timeout 30m -sweep "$part/24" -sweepkeep "$keep" > "$tests/out" 2>&1 &&
		! grep -q -- '--- SKIP' "$tests/out"; then
		echo "$part of 24: $(grep -o '[0-9]* of [0-9]* arrangements.*' "$tests/out")"
	else
		failed=1
		echo "$part of 24 failed:"
		cat "$tests/out"
	fi
done
if "$tests/sweep" -test.v -test.run '^Test(QuotedTextMatchesRaku|RulesReadBack|ClassesReadBack)$' -sweep all > "$tests/out" 2>&1 && ! grep -q -- '--- SKIP' "$tests/out"; then
	echo "quoted text, and rules as they're written: the same"
else
	failed=1
	cat "$tests/out"
fi
exit $failed
