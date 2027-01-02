#!/bin/sh
# Runs tests with Go's race detector, which finds goroutines that use the same
# memory at once without taking turns. It takes several times as long as running
# them without, so CI runs only the first of these on every push.
#
#	scripts/race.sh      the tests that start goroutines: a few seconds
#	scripts/race.sh all  every test: about 11 minutes on an Apple M2
#
# CI runs the second every Monday (.github/workflows/race.yml), and it's run
# before each release, as docs/MAINTAINING.md says.
set -eu
cd "$(dirname "$0")/.."

# Every test that starts a goroutine, itself or in a function it calls, one a
# line. TestRaceScript fails if one is missing or needn't be here.
shared='
TestActionsKeepTheirData
TestClassesCallAnExtensionsRules
TestDifferencesFromRaku
TestEveryCharacterMatchesRaku
TestExtensionsReadRulesAtOnce
TestJoinedSpacingLongRuns
TestKnownPathsBounded
TestListSwappedWhileSearching
TestLimitsAtOnce
TestMadeDataShared
TestMatchesReadAtOnce
TestNestedRepeatsMatchRaku
TestNativeAtKeepsTheirData
TestParamsBacktrackAndShare
TestPrefixesTogether
TestQuotedTextMatchesRaku
TestRakuParallels
TestRakuSyntaxMatchesRaku
TestRulesReadBack
TestStartsSharedAcrossRules
TestStatesShared
TestSweepMatchesRaku
TestThreePiecesMatchRaku
TestTourMatchesRaku
TestValuesMatchRaku
TestVariablesShared
'

command -v raku > /dev/null ||
	echo "race.sh: raku isn't installed, so the tests that compare with it will pass without doing so" >&2

case "${1:-}" in
"")
	names=$(echo $shared | tr ' ' '|')
	exec go test -race -count=1 -v -run "^($names)\$" .
	;;
all) ;;
*)
	echo "usage: scripts/race.sh [all]" >&2
	exit 2
	;;
esac

dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
go test -race -c -o /dev/null . # built once, not by each of these

# The four slowest tests turn a switch for the whole package, so each has a
# process of its own beside the rest.
slow="FastPaths PrefixTables Needs Starts"
skip=$(echo "$slow" | tr ' ' '|')
pids=
for t in $slow; do
	go test -race -count=1 -timeout 30m -v -run "^Test${t}ChangeNothing\$" . > "$dir/$t.txt" 2>&1 & pids="$pids $!"
done
go test -race -count=1 -timeout 30m -skip "^Test($skip)ChangeNothing\$" ./... > "$dir/rest.txt" 2>&1 & pids="$pids $!"
failed=0
for pid in $pids; do wait "$pid" || failed=1; done
cat "$dir/rest.txt"
for t in $slow; do
	cat "$dir/$t.txt"
	grep -q -- "^--- PASS: Test${t}Change" "$dir/$t.txt" || failed=1
done
[ "$failed" = 0 ] && echo "passed" || echo "FAILED"
exit "$failed"
