# Releases

A person decides when there is a new version. Pushing to main or merging a pull request only runs tests.

## Make a release

1. On GitHub, open **Releases → Draft a new release**. Type the new version as its tag, such as `v0.2.0`, keep `main` as the target,
   and press **Save draft**.
2. Open **Actions → Release notes → Run workflow**. It writes the notes into the draft from the commits since the last stable
   version. Its summary also says which version fits those commits.
3. Read the draft and change what you like. Your own words above the notes stay when you run step 2 again; changes inside the
   notes do not.
4. Press **Publish release**. This builds the image. If you skipped step 2, it writes the notes as well. A draft never does, and GitHub starts nothing by itself for one.

The build stops before it makes anything when the tag is not a version, or when the checks did not pass for that commit. It
waits for checks that are still running. Then it builds for amd64 and arm64, starts each image with an empty database, and only gives
the image its tags when both work. If a step fails, fix the cause and press **Re-run failed jobs**.

To write the notes of a published release again, run **Release notes** with its version.

### Build although the checks failed

For the rare case that the tests are wrong and the version is not, such as a test that fails now and then:

1. Publish the release as usual. Its build stops at the checks.
2. Open **Actions → Release → Run workflow**, choose the release's tag under **Use workflow from**, tick **Skip checks**, and run it.

Only the tests are skipped. The tag still has to be a version, its release has to be published, and the image has to start. The
run's summary says who skipped them.

## Versions

| Tag | Image tags of `ghcr.io/saurabh-git-dev/kam` |
|---|---|
| `v1.2.3` | `1.2.3`, `1.2` and `latest`. A fix for an older version does not take `latest` |
| `v1.3.0-alpha.1`, `v1.3.0-beta.1` | Only their own version. Tick **Set as a pre-release** |

A breaking change raises the first number, a `feat` the second, and a `fix` or `perf` the third. While kam is at 0.x, a breaking
change raises the second. The notes of a stable version include what its alphas and betas had.
[The commit skill](../.claude/skills/commit/SKILL.md) has the format of commit messages.

## What runs when

| Workflow | When | What |
|---|---|---|
| `checks.yml` | Every pull request and push to main | Formatting, and the Go, database, API and web app tests. For a pull request, its commit messages too |
| `nightly.yml` | Every night, if main changed since the last run | The browser tests in `ui/e2e` |
| `release-notes.yml` | By hand, or by `release.yml` when a release has no notes | The notes of a release |
| `release.yml` | A release is published, or by hand for a published release | The image |
| `pages.yml` | Push to main | The public site and the demo |

After the first release, open the package on GitHub once and check that it is public: **Package settings → Change visibility**.

go-semantic-release and its plugins have fixed versions and checksums in `scripts/install-semantic-release.sh`.
