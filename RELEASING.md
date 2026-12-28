# Releasing

## 1. Release model

Releases are published by `.github/workflows/release.yml`. The workflow can run
from a matching tag or from `workflow_dispatch`, and it invokes GoReleaser
through the Nix `cd` development shell.

Prefer tag-based releases. Use the manual workflow only when the intended
release ref and GoReleaser inputs are clear.

## 2. Pre-release checklist

After the reviewed changes land on `main`, start with a clean working tree.

```sh
git switch main
git pull --ff-only origin main
git status --short --branch
git log -1 --oneline
```

Continue only if HEAD is the reviewed commit on origin/main, CI passed,
and there are no local changes.

Run the local checks:

```sh
nix fmt
nix flake check --print-build-logs
nix build --print-build-logs
nix develop '.#ci' --command go test ./...
nix develop '.#ci' --command govulncheck ./...
nix develop '.#ci' --command gitleaks detect --verbose --redact
nix develop '.#cd' --command goreleaser check
```

For docs changes, dogfood the built formatter before the final checks:

```sh
./result/bin/mdfmt --write README.md CONTRIBUTING.md AGENTS.md RELEASING.md
```

Confirm `README.md`, `CONTRIBUTING.md`, and this file contain no machine-local
absolute paths.

## 3. Tag release

Check for local changes after the checks.

```sh
git status --short
```

If the output is empty, replace `vX.Y.Z` with the requested version.
Push only if tag creation succeeds.

```sh
git tag vX.Y.Z
git push --no-follow-tags origin refs/tags/vX.Y.Z
```

If the push fails, check the remote tag and workflow run before retrying.
Never move or delete a published tag.

## 4. Manual release

Select the existing release tag in the Actions UI. Branch runs skip release
publication. [nix-overlay](https://github.com/i9wa4/nix-overlay) checks for
stable releases daily and updates the packaged binaries in its own PR.

## 5. Version metadata

The Nix package version comes from the current ref when it is a semantic
version tag. Otherwise it falls back to a development version based on the git
revision.

GoReleaser injects the release tag and short commit through linker flags.
The Nix source build also injects version and commit metadata. Both
`mdfmt version` and `mdfmt --version` print one line. A release prints
`mdfmt vX.Y.Z`. A Go install with tagged module metadata also reports the tag.
A development build prints `mdfmt dev (<short-commit>)` when the build records
a commit. A Go install with a canonical Git pseudo-version and a module
checksum can also report its short commit. A build without revision metadata
prints `mdfmt dev (unknown)`.

## 6. Expected artifacts

GoReleaser follows `.goreleaser.yaml`. The current release archives build the
configured `markdown-formatter` binary for darwin and linux on amd64 and arm64,
include `README.md` and `LICENSE`, and publish a checksums file.

After the workflow succeeds, check that the tag resolves to the reviewed
full commit SHA and confirm the commit signature. For an immutable release,
verify its attestation with `gh release verify vX.Y.Z`. Compare each downloaded
archive against `checksums.txt` and the GitHub asset digest. On each supported
host, run `version` and `--version` from the corresponding archive binary and
check that both print `mdfmt vX.Y.Z`.
