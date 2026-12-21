#!/usr/bin/env bash
# Checks that commit messages follow .claude/skills/commit/SKILL.md. Run in Git Bash from the repo root with a range:
# bash scripts/check-commits.sh origin/main..HEAD
range="${1:-origin/main..HEAD}"
commits=$(git rev-list --no-merges "$range") || exit 1
format='^(feat|fix|perf|revert|docs|refactor|test|style|build|ci|chore)(\([a-z0-9-]+\))?!?: [^ ].*$'
bad=0
for commit in $commits; do
	line=$(git log -1 --format=%s "$commit")
	why=""
	if [[ ! "$line" =~ $format ]]; then
		why="needs the form type(scope): what changed"
	elif [ ${#line} -gt 100 ]; then
		why="is longer than 100 characters"
	elif [[ "$line" =~ \([A-Z][A-Z0-9]+-[0-9]+ ]] || git log -1 --format=%b "$commit" | grep -q '^Refs:'; then
		why="names an item"
	fi
	[ -z "$why" ] || { echo "${commit:0:8} $why: $line"; bad=1; }
done
[ $bad = 0 ] && echo "$(echo "$commits" | grep -c .) commit messages are fine." || { echo "See .claude/skills/commit/SKILL.md"; exit 1; }
