#!/usr/bin/env bash
# Says which image tags a release gets, one on each line, the version first: bash scripts/release-tags.sh v1.2.3
# It refuses anything but v1.2.3, v1.2.3-alpha.1 and v1.2.3-beta.1. It reads the git tags, so a fix for an older version does
# not become latest.
set -euo pipefail
number='(0|[1-9][0-9]*)'
if [[ ! "$1" =~ ^v($number\.$number)\.$number(-(alpha|beta)(\.$number)?)?$ ]]; then
	echo "\"$1\" is not a version that kam can release. Use v1.2.3, v1.2.3-alpha.1 or v1.2.3-beta.1." >&2
	exit 1
fi
minor="${BASH_REMATCH[1]}"
echo "${1#v}"
[[ "$1" == *-* ]] && exit
newest() { { echo "$1"; git tag --list "$2" | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' || true; } | sort -V | tail -1; }
[ "$(newest "$1" "v$minor.*")" != "$1" ] || echo "$minor"
[ "$(newest "$1" 'v*')" != "$1" ] || echo latest
