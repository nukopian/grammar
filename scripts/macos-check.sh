#!/bin/sh
# Runs the checks of CI's macOS job on this Mac, for when GitHub has no
# runner for it: go vet and go test -short, on a fresh clone of a commit
# that's been pushed.
#
#	scripts/macos-check.sh          the commit checked out here
#	scripts/macos-check.sh v0.11.0  another commit, or a tag
#
# The clone comes from GitHub, so that nothing left out of a commit, and no
# go.work, can help it pass. It uses the Go and the macOS that are here, which
# it prints, as they may not be the runner's.
set -eu

[ "$(uname)" = Darwin ] || { echo "this isn't a Mac" >&2; exit 2; }
commit=$(git -C "$(dirname "$0")" rev-parse --verify "${1:-HEAD}^{commit}")
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
git clone -q https://github.com/nukopian/grammar.git "$dir/grammar"
cd "$dir/grammar"
git checkout -q "$commit" || { echo "$commit isn't on GitHub: push it first" >&2; exit 2; }
echo "$commit on macOS $(sw_vers -productVersion), $(go version)"

export GOWORK=off
go vet ./...
go test -short -c -o /dev/null . # built once, not by each of these

# The four slowest tests turn a switch for the whole package, so each has a
# process of its own beside the rest, as in CI's Linux job. So do those that
# run Raku, which the runner hasn't got: they run if it's here.
slow="FastPaths PrefixTables Needs Starts"
skip=$(echo "$slow" | tr ' ' '|')
pids=
go test -short -count=1 -skip "Raku|^Test($skip)ChangeNothing\$" ./... > "$dir/rest.txt" 2>&1 & pids="$pids $!"
go test -short -count=1 -run Raku . > "$dir/raku.txt" 2>&1 & pids="$pids $!"
for t in $slow; do
	go test -short -count=1 -v -run "^Test${t}ChangeNothing\$" . > "$dir/$t.txt" 2>&1 & pids="$pids $!"
done
failed=0
for pid in $pids; do wait "$pid" || failed=1; done
cat "$dir/rest.txt" "$dir/raku.txt"
for t in $slow; do
	grep -- "^--- PASS: Test${t}Change" "$dir/$t.txt" || { cat "$dir/$t.txt"; failed=1; }
done
[ "$failed" = 0 ] && echo "passed" || echo "FAILED"
exit "$failed"
