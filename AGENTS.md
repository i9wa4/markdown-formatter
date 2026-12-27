# AGENTS.md

Follow @CONTRIBUTING.md for setup and checks.

## 1. Project scope

This repository is a Go Markdown formatter project. Keep changes focused on
`mdfmt`, its formatter package, Nix workflow, GitHub Actions, and concise
repository documentation.

## 2. Development rules

- Prefer existing Go, Nix, and GitHub Actions patterns already in the repo.
- Keep public docs and commit messages repo-relative; do not write
  machine-local absolute paths there.
- Stage newly added files before running full Nix checks.
- Run focused checks for the files touched, then run the broader checks when a
  change affects shared formatter behavior or workflow contracts.
- Do not push without an explicit instruction.

## 3. Formatter rules

`mdfmt` is the preferred user-facing CLI. Default formatting includes heading
numbering, heading spacing normalization, and pipe table alignment. Use
`--no-heading-numbering` only when the task explicitly wants spacing and table
formatting without renumbering headings.

Document behavior changes in `docs/behavior-decisions.md` when they affect the
formatter contract.

## 4. Required checks

For docs or workflow changes, run at least:

```sh
nix fmt
nix develop '.#ci' --command go test ./...
```

For release, dependency, Nix, CI, or shared formatter behavior changes, add:

```sh
nix flake check --print-build-logs
nix build --print-build-logs
```

Follow @RELEASING.md only when the user explicitly requests a release.
