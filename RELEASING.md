# Releasing

## 1. Release model

Releases are published by `.github/workflows/release.yml`. The workflow can run
from a matching tag or from `workflow_dispatch`, and it invokes GoReleaser
through the Nix `cd` development shell.

Prefer tag-based releases. Use the manual workflow only when the intended
release ref and GoReleaser inputs are clear.

## 2. Pre-release checklist

Start from the commit that should be released and verify the worktree is clean:

```sh
git status --short
```

Run the local checks:

```sh
nix fmt
nix flake check --print-build-logs
nix build --print-build-logs
nix develop .#ci --command go test ./...
nix develop .#ci --command govulncheck ./...
nix develop .#ci --command gitleaks detect --verbose --redact
nix develop .#cd --command goreleaser check
```

For docs changes, dogfood the built formatter before the final checks:

```sh
./result/bin/mdfmt --write README.md CONTRIBUTING.md AGENTS.md RELEASING.md
```

Confirm `README.md`, `CONTRIBUTING.md`, and this file contain no machine-local
absolute paths.

## 3. Tag release

Start from a clean checkout of the reviewed `main` commit after CI passes.
Set `tag` to the requested version (`vX.Y.Z`). Push only that annotated tag.

```sh
(
  set -eu
  tag=''
  : "${tag:?Set tag to the requested version}"
  test -z "$(git status --porcelain)"
  git fetch --no-tags origin refs/heads/main
  commit=$(git rev-parse HEAD)
  test "$commit" = "$(git rev-parse FETCH_HEAD)"
  git tag -a "$tag" -m "$tag" "$commit"
  git push --no-follow-tags origin "refs/tags/$tag:refs/tags/$tag"
)
```

If the push fails, check the remote tag and workflow run before retrying.
Never move or delete a published tag.

## 4. Manual release

Select the existing release tag in the Actions UI. Branch runs skip release
publication. For stable tags, check the draft PR that updates the prebuilt
Nix hashes against the release checksums.

## 5. Version metadata

The Nix package version comes from the current ref when it is a semantic
version tag. Otherwise it falls back to a development version based on the git
revision.

GoReleaser injects version, commit, date, and tree-state metadata through
linker flags. The CLI exposes the result through:

```sh
mdfmt version
```

## 6. Expected artifacts

GoReleaser follows `.goreleaser.yaml`. The current release archives build the
configured `markdown-formatter` binary for darwin and linux on amd64 and arm64,
include `README.md` and `LICENSE`, and publish a checksums file.

After the workflow succeeds, verify the GitHub Release contains the expected
archives and checksums. Download one archive if needed and confirm the binary
runs `version`.
