# Contributing

## 1. Local workflow

Use the Nix development shell for repository work:

```sh
nix develop
```

Run the focused local checks before committing:

```sh
nix fmt
nix flake check --print-build-logs
nix build --print-build-logs
```

For a fast Go-only loop while editing formatter behavior, use:

```sh
nix develop '.#ci' --command go test ./...
```

Stage newly added files before running the full flake check. The pre-commit
check surface is part of `nix flake check`, and staged files make the local
result match the CI workflow more closely.

## 2. Formatter development

`mdfmt` is the preferred public CLI. The default formatter pipeline runs
heading numbering, heading spacing normalization, and pipe table alignment.

Useful local commands:

```sh
go test ./...
nix build --print-build-logs
./result/bin/mdfmt --write README.md CONTRIBUTING.md AGENTS.md RELEASING.md
```

Use `--no-heading-numbering` when checking spacing and table formatting without
renumbering headings. Keep behavior decisions that affect Markdown output in
`docs/behavior-decisions.md`.

## 3. Nix and CI

The flake owns the Go toolchain, formatter checks, release tooling, and CI
entry points. The module's minimum supported Go version and the Nix build
toolchain are separate policies.

Nix builds, development shells, CI and releases use Go 1.27 from the locked
nixpkgs-unstable revision. Patch updates come from that revision. Update it with
`nix flake update nixpkgs` and review the other package changes too.
The `go` directive in `go.mod` sets the minimum supported version. Nix shells
set `GOTOOLCHAIN=local` to prevent automatic compiler downloads.

The flake supports Apple Silicon and both Linux architectures. Intel Mac
users can install the release binary.

Dependabot update policy:

- `.github/dependabot.yml` checks GitHub Actions and Nix monthly, with a
  seven-day cooldown for version updates. GitHub Actions has separate groups for
  version and security updates; Nix inputs share one group.
- Security updates do not follow the schedule. Keep Dependabot security updates
  enabled in the repository settings.

The primary CI workflow is `.github/workflows/ci.yml` with workflow name `ci`.
It runs Nix checks, Nix build, Go vulnerability checks, and secret scanning.
`AGENTS.md` is the source of truth for agent guidance, and `CLAUDE.md` points
Claude-compatible tooling to it.

## 4. Commit expectations

Use conventional commit messages such as `docs: update release guide` or
`fix(formatter): preserve fenced code blocks`. Keep docs, behavior changes,
workflow changes, and dependency changes separated when the review surface is
meaningfully different.

Do not include machine-local absolute paths in commits, public docs, issues, or
pull request text. Use repo-relative paths such as `README.md` and
`.github/workflows/ci.yml`.

## 5. Releases

See [Releasing](RELEASING.md). Run the pre-release checklist
there before creating a release tag or using the manual release workflow.
