---
name: commit
description: How to write a commit message in kam, in the Conventional Commits format that versions and release notes are made from. Use before every git commit.
---

# Commit

```text
feat(people): email a password link

What changed for the people who use kam, and why, when the first line does not say it.
```

1. **First line:** `type(scope): what changed`, in lower case, without a full stop, at most 100 characters. The scope
   is the area it touches, such as `board`, `people`, `pilot`, `api` or `web`. Leave it out when there is no single one.
2. **The type decides the next version and what the release notes list:**

   | Type | For | Next version | In the notes |
   |---|---|---|---|
   | `feat` | Something people can do now | minor | yes |
   | `fix` | Something that was wrong | patch | yes |
   | `perf` | The same, but faster or smaller | patch | yes |
   | `revert` | Taking a commit back | patch | yes |
   | `docs`, `refactor`, `test`, `style`, `build`, `ci`, `chore` | Nothing changes for people | none | no |

3. **A breaking change** has `!` before the colon, such as `feat(api)!: drop the v0 addresses`, and a
   `BREAKING CHANGE:` line that says what to do. It is one when someone who upgrades has to act. While kam is at 0.x,
   it raises the minor version.
4. **`feat`, `fix` and `perf` lines are read by people who run kam.** Say what they notice, not which file changed.
5. **No item keys,** such as `ATL-12` or a `Refs:` line. They mean nothing to people outside the team.
6. **One change per commit.** A fix found on the way is a commit of its own.

`bash scripts/check-commits.sh origin/main..HEAD` checks the messages of a range. The hook in `.githooks` checks each
message as you commit, once `git config core.hooksPath .githooks` has turned it on in your clone. GitHub does not check them.
How a release is made is in [docs/releases.md](../../../docs/releases.md).
