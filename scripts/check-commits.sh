#!/usr/bin/env bash
# Checks that commit messages follow .claude/skills/commit/SKILL.md. Run in Git Bash from the repo root with a range:
# bash scripts/check-commits.sh origin/main..HEAD
# The commit-msg hook in .githooks runs it with --message and the file of the message being written.
format='^(feat|fix|perf|revert|docs|refactor|test|style|build|ci|chore)(\([a-z0-9-]+\))?!?: [^ ].*$'

# Says what is wrong with a message, given its first line and the rest. Says nothing when it is fine.
wrong() {
	if [[ ! "$1" =~ $format ]]; then
		echo "needs the form type(scope): what changed"
	elif [ ${#1} -gt 100 ]; then
		echo "is longer than 100 characters"
	elif [[ "$1" =~ \([A-Z][A-Z0-9]+-[0-9]+ ]] || grep -q '^Refs:' <<<"$2"; then
		echo "names an item"
	fi
}

if [ "$1" = --message ]; then
	# A merge keeps the message git wrote for it, as the range check skips merges.
	[ -e "$(git rev-parse --git-path MERGE_HEAD)" ] && exit 0
	# Everything from the scissors line down is the diff of commit -v, and lines with # are git's notes.
	message=$(sed '/^# -\{24\} >8 -\{24\}$/,$d' "$2" | grep -v '^#' | sed '/./,$!d')
	line=$(head -n 1 <<<"$message")
	why=$(wrong "$line" "$(tail -n +2 <<<"$message")")
	[ -z "$why" ] && exit 0
	echo "The commit message $why: $line"
	echo "See .claude/skills/commit/SKILL.md"
	exit 1
fi

range="${1:-origin/main..HEAD}"
commits=$(git rev-list --no-merges "$range") || exit 1
bad=0
for commit in $commits; do
	line=$(git log -1 --format=%s "$commit")
	why=$(wrong "$line" "$(git log -1 --format=%b "$commit")")
	[ -z "$why" ] || { echo "${commit:0:8} $why: $line"; bad=1; }
done
[ $bad = 0 ] && echo "$(echo "$commits" | grep -c .) commit messages are fine." || { echo "See .claude/skills/commit/SKILL.md"; exit 1; }
