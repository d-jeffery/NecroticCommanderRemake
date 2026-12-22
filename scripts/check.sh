#!/bin/sh
# Runs every check a change must pass before it is released: formatting, go vet,
# staticcheck, and the tests with a coverage floor. CI runs it before
# publishing; run it locally the same way:
#
#	sh scripts/check.sh
#
# On Linux without a display, run it under xvfb-run, because packages that
# import Ebitengine open a window as their tests start.
set -eu

# Change with care: staticcheck must support the Go version in go.mod.
staticcheck_version=v0.8.2

# The coverage floor, in percent, for the packages that can be tested without
# a window.
min_coverage=90

# Packages that need a window to draw, and so have no tests. Their code is left
# out of the coverage total. Game rules belong elsewhere, where tests reach
# them.
windowed='NecroticCommander/internal/app/
NecroticCommander/internal/render/
NecroticCommander/cmd/
NecroticCommander/main.go'

failed=0
fail() {
	echo "check: $*" >&2
	failed=1
}

echo '--- gofmt'
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	fail "not gofmt-formatted (run 'gofmt -w .'):"
	echo "$unformatted" | sed 's/^/  /' >&2
fi

echo '--- go vet'
go vet ./... || fail 'go vet found problems'

echo '--- staticcheck'
go run "honnef.co/go/tools/cmd/staticcheck@$staticcheck_version" ./... ||
	fail 'staticcheck found problems'

echo '--- go test'
profile=$(mktemp)
trap 'rm -f "$profile" "$profile.windowless"' EXIT
if go test -coverprofile="$profile" ./...; then
	# The profile's first line names the mode; the rest are blocks of code,
	# each starting with its file's import path.
	echo "$windowed" | sed 's/^/^/' | grep -v -f - "$profile" >"$profile.windowless"
	total=$(go tool cover -func="$profile.windowless" | awk '/^total:/ { sub("%", "", $3); print $3 }')
	echo "coverage, without the windowed packages: $total% (at least $min_coverage% needed)"
	if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
		echo "Coverage, without the windowed packages: **$total%** (at least $min_coverage% needed)" >>"$GITHUB_STEP_SUMMARY"
	fi
	if [ -n "${GITHUB_OUTPUT:-}" ]; then
		echo "coverage=$total" >>"$GITHUB_OUTPUT" # for the README's badge
	fi
	if ! awk -v t="$total" -v m="$min_coverage" 'BEGIN { exit !(t >= m) }'; then
		fail "coverage $total% is below $min_coverage%"
	fi
else
	fail 'tests failed'
fi

if [ "$failed" -ne 0 ]; then
	echo 'check: FAILED' >&2
	exit 1
fi
echo 'check: all passed'
