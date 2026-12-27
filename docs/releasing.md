# Releasing Faircopy

Every public workspace package shares one version. Releases run through
`.github/workflows/publish.yml` on GitHub-hosted runners using npm trusted
publishing; no long-lived npm token is needed.

The workflow only stages packages. Nobody can install a version until a maintainer
approves it with two-factor authentication, on the package page on npmjs.com or
from a terminal with npm 11.15 or later:

```sh
npm stage list @faircopy/core
npm stage approve <stage-id>
```

Every public package needs its own approval. Approve them in the order the run
summary lists them, which puts dependencies first. To check a tarball first, run
`npm stage download <stage-id>` and compare its SHA-512 with the run summary. The
Git tag and GitHub release exist before approval.

Before adding a public package, publish its first version from an authorized npm
maintainer account, then configure its npm **Trusted Publisher** for GitHub Actions:

- Organization: `omniaura`
- Repository: `faircopy`
- Workflow filename: `publish.yml`
- Environment: `npm`
- Allowed actions: `npm stage publish` only

Then set the package's publishing access to require two-factor authentication and
disallow tokens. The `npm` GitHub environment accepts runs from `main` only.

The preflight exchanges the workflow's OIDC identity for each public package
before semantic-release tags or stages anything. Missing packages and publisher
mismatches stop the workflow with links to their npm settings. A successful
exchange verifies authentication; it cannot guarantee that every later stage
will succeed or make a multi-package release atomic.

CI runs `pnpm build`, `pnpm typecheck`, and `pnpm test`. The test command includes
isolated release-script regressions that mock the registry and `npm pack`; those
tests never publish packages or use real credentials.

## Recovery modes

Run these from the repository's default branch:

```sh
# Check all package publishers without tagging or staging.
gh workflow run publish.yml --repo omniaura/faircopy --ref main -f mode=preflight

# Retry semantic-release after a preflight failure, before any tag was created.
gh workflow run publish.yml --repo omniaura/faircopy --ref main -f mode=release

# Complete an existing partial release at the committed workspace version.
gh workflow run publish.yml --repo omniaura/faircopy --ref main -f mode=resume
```

`resume` packs the version committed on main and stages it, skipping versions that
are already live. If only the `stage` job failed, re-run that job instead: it reuses
the tarballs from the same run. npm refuses a version that is already staged, so a
retry reports those packages as failed. Check them with `npm stage list` and approve
them. If you reject a version, land another `fix:` commit to release the next one.

After approving, verify that all public packages exist at the intended version and
that their `latest` tags agree. Exercise the installed CLI's `--version` and lint
behavior. A Git tag, GitHub release, successful upload, or package's first appearance
alone does not establish that the whole release is available. Website consumers
must update their lockfile and deploy before the playground uses the new rules.
