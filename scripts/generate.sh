#!/usr/bin/env bash
# Writes the code that is not in git: the combined migrations and the Go code sqlc makes from each queries folder.
# Every script that builds or tests runs it first. Run in Git Bash from the repo root.
go generate ./... || { echo "Could not generate the code: run go generate ./... and fix what it says." >&2; exit 1; }
