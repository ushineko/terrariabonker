# Validation Report — the Linux installers, the Arch package, and sudo without -E

**Date**: 2026-12-24 12:15
**Commit**: uncommitted (working tree on `main` at 0cee1e1); to be released as v0.45.3
**Status**: PASSED on Linux; the release's CI run is pending the push.
**Scope**: spec 053's Linux half — `packaging/arch/PKGBUILD`, `LICENSE`, the Makefile's
`release` and `pkg-arch`, the build workflow's Linux installer step, `install.sh` and
`uninstall.sh` — and the elevation path it uncovered: `internal/proc` (Elevate),
`internal/paths` (the home under sudo), `internal/gui` (the launcher and the sudo probe).
Nothing that reads or writes the game changed.

## History

The Linux half was written on 2026-10-12 and left uncommitted while spec 054 released
0.45.1 and 0.45.2 from another checkout. It was carried onto `main` at 0cee1e1 on
2026-12-24; `.tag`, `fynstall.yaml` and `pkgver` went to 0.45.3, the number the
maintainer chose.

## What changed

- Linux installers from `fynstall.yaml`, carried by `make release` and the workflow; an
  Arch package (`make pkg-arch`); `install.sh` installs a tarball's prebuilt programs,
  and it and `uninstall.sh` refuse to touch an installer's copy.
- The CLI elevates with `sudo <path>`, not `sudo -E`; as root under sudo its files are in
  the invoking user's home from the password database, not HOME. The window launches
  `sudo -n <cli>` and judges sudo by running that, not `sudo -n true`.
- Version 0.45.2 to 0.45.3.

## Measured against a real system

In spec 053, "What was measured": every pair of install methods in both orders, which
CLI each window drives, the launcher entry and icon (by the maintainer), and sudo's
matching with temporary rules (removed afterwards). Finding: the README's rule refused
every run, because `sudo -E` needs SETENV; after the fix the same rule, unchanged,
elevates the CLI and the window's worker.

## Phase 3: Tests

| Where | Command | Result |
| --- | --- | --- |
| CachyOS | `make test` | every package with tests `ok` |
| CachyOS | `make lint` | 0 issues (after wrapping the uid lookup's error, wrapcheck) |
| CachyOS | `makepkg` `check()` | the same suite, `ok` |

New tests: `TestTheArchPackageCarriesTheReleaseVersion` (`internal/buildinfo`);
`TestUnderSudoTheHomeIsTheInvokingUsersNotHOME`, `TestOutsideSudoTheHomeIsHOME`
(`internal/paths`); `TestElevationIsPlainSudoOnThisProgram` (`internal/proc`);
`TestTheCLIRunsUnderPlainNonInteractiveSudo`, `TestARuleForTheCLIAloneIsPasswordlessSudo`,
`TestASudoThatRefusesTheCLIIsNotReady` (`internal/gui`, a fake `sudo` on PATH that allows
one command, as a NOPASSWD rule does).

Mutation check — 4 mutants, all killed: the home taken from HOME under sudo; `-E` back
in Elevate; `-E` back in the window's launcher; the probe back to `sudo -n true`.

The tests encode behaviour (which directory, which argv sudo receives, what counts as
ready), not structure. Windows: `privilegeReady` took a parameter there too; the
packages without cgo cross-build for Windows here, and CI builds the window on Windows.

## Phase 4: Code quality

`homeDir` in `internal/paths` and `lookupID` in `internal/proc/giveback.go` both look a
uid up in the password database. Two three-line wrappers in packages that do not import
each other, each a seam for its own tests; not merged. Comments that described `sudo -E`
were updated where they would now be wrong. Status: PASSED

## Phase 5: Security review

- **Dependency scan**: govulncheck v1.8.0 — 0 vulnerabilities in called code (2 in
  imported packages, 2 in required modules, none reachable). No dependency changed.
- **Secrets**: none in the diff.
- **Subprocesses**: one new, explicit argv — `sudo -n <resolved CLI> --version`.
  Elevate's argv lost `-E`.
- **Privilege**: the change narrows it. A root process no longer inherits its caller's
  environment, and no longer takes its state directory from it; recommending SETENV,
  which would have handed the caller that choice, was rejected. `SUDO_UID` is set by
  sudo; a caller who could set it to another user's uid already holds an unrestricted
  rule.
- **Network**: no new calls.

Status: PASSED

## Phase 5.5: Release safety

Additive packaging. The elevation change is code-only: rollback is reverting the commit
or installing 0.45.2. A user with a blanket rule sees no difference; one with the README's
rule goes from failing to working. Status: PASSED

## Overall

All gates passed on Linux. Pending: the v0.45.3 tag's CI run (both installer jobs and the
release assets), which closes spec 053's last two criteria.
