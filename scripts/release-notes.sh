#!/usr/bin/env bash
# Writes the notes of the next release from the commits since the last stable version, and works out that version:
# bash scripts/release-notes.sh SEMANTIC_RELEASE_FOLDER NOTES_FILE VERSION_FILE [TAG]
# TAG is the version the notes are for. It may exist already, and is then not the version before.
# It reads the branch that is checked out, with its whole history and all tags, and changes nothing in git.
set -euo pipefail
tool=$(cd "$1" && pwd) notes="$2" version="$3" tag="${4:-}"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git clone --quiet --no-hardlinks . "$work/repo"
[ -z "$tag" ] || git -C "$work/repo" tag --delete "$tag" > /dev/null 2>&1 || true
cp -r "$tool/.semrel" "$work/repo/"
branch=$(git -C "$work/repo" branch --show-current)
code=0
(cd "$work/repo" && "$tool/semantic-release" --dry --no-ci --ci-condition default --provider git --provider-opt "default_branch=$branch" \
	--commit-analyzer-opt "patch_release_rules=fix,perf,revert" --changelog-generator-opt "emojis=true" \
	--allow-initial-development-versions --version-file --changelog changes.md >&2) || code=$?
if [ $code = 65 ]; then
	echo "Nothing new for the people who use kam." > "$notes"
	: > "$version"
	exit
fi
[ $code = 0 ] || exit $code
cp "$work/repo/.version-unreleased" "$version"
# Only what matters to the people who run kam. That also leaves out commits from before the format was used.
awk '
	/^## / { next }
	/^#### / { keep = / (Breaking Changes|Feature|Bug Fixes|Performance Improvements|Reverts)$/ }
	/^```$/ { fence = !fence; block = fence ? "" : block; if (!fence && keep && block != "") printf "```\n%s```\n", block; next }
	fence { if ($0 != "") block = block $0 "\n"; next }
	keep && !(/^$/ && blank) { print }
	{ blank = /^$/ }
' "$work/repo/changes.md" > "$notes"
[ -s "$notes" ] || echo "Nothing new for the people who use kam." > "$notes"
