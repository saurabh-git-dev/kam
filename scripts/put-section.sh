#!/usr/bin/env bash
# Puts the text from stdin into a file as a named part, in place of the part it wrote before. The rest of the file, such as
# what a person typed into a release, stays: bash scripts/put-section.sh NAME FILE < text
set -euo pipefail
start="<!-- $1 -->" end="<!-- /$1 -->"
text=$(cat)
rest=$(tr -d '\r' < "$2" | awk -v s="$start" -v e="$end" '$0 == s { skip = 1 } !skip { print } $0 == e { skip = 0 }')
{
	[ -z "$rest" ] || printf '%s\n\n' "$rest"
	printf '%s\n%s\n%s\n' "$start" "$text" "$end"
} > "$2"
