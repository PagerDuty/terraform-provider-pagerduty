# Releasing

This is for maintainers. Releases are built by GitHub Actions when a version tag is pushed, and the Terraform Registry picks them up from the published GitHub release.

## What a release contains

A release is a tag on a commit on `master`. It includes every change merged before that commit. To put several pull requests in one release, merge all of them, then tag once.

## Versioning

Versions follow `vMAJOR.MINOR.PATCH`.

| What changed | Bump | Example |
|---|---|---|
| Bug fixes or documentation only | Patch | v3.37.0 to v3.37.1 |
| A new resource, data source, or attribute, or a new deprecation warning | Minor | v3.37.0 to v3.38.0 |
| Something removed or renamed, or a change in behavior users depend on | Major | v3.37.0 to v4.0.0 |

- A resource or attribute is marked deprecated in a minor release, for at least one release, before a major version removes it.
- A fix for behavior that never worked can ship in a minor release even if it changes a plan. List it under `BREAKING CHANGES` in the changelog so users see it.
- A security fix can ship in a minor release even if users have to change their configuration. List it under `BREAKING CHANGES` in the changelog and say what to change.
- Major versions are planned ahead and announced before they ship.
- Fixes go into the latest release. Older versions do not get backported fixes.

## Steps

1. Merge the pull requests for this release. Confirm the `test` workflow passed on `master`.
2. Run the acceptance tests for the affected resources against a test account. See [CONTRIBUTING.md](CONTRIBUTING.md#tests).
3. Open a pull request that renames `## Unreleased` in `CHANGELOG.md` to the version and date, for example `## v3.38.0 (Jan 12, 2027)`. Check that every merged pull request a user would notice has an entry. Merge it.
4. Tag that commit and push the tag:

   ```sh
   git checkout master && git pull
   git tag v3.38.0
   git push origin v3.38.0
   ```

5. Watch the `release` workflow under Actions. It takes about seven minutes to build the binaries, sign the checksum file, and create a draft release.
6. Open the draft under Releases. Paste that version's section of `CHANGELOG.md` in as the release notes and publish.
7. Confirm the new version appears on the [Terraform Registry](https://registry.terraform.io/providers/PagerDuty/pagerduty/latest).

Do not tag until everything for the release is merged. Nothing ships until a `v*` tag is pushed, and everything on `master` ships when one is.

## If something goes wrong

### The workflow failed

Read the log for the failed run under Actions. If the failure looks temporary, re-run the job. If the code or the workflow is broken, delete the tag, fix the problem on `master`, and tag the fixed commit.

### The draft is wrong and has not been published

Delete the draft release in the GitHub UI, then delete the tag:

```sh
git push origin --delete v3.38.0
git tag -d v3.38.0
```

### The release is already published

Do not delete it and do not reuse the version number. Users may have it pinned. Fix the problem, ship the next patch version, and say what was wrong in the changelog.
