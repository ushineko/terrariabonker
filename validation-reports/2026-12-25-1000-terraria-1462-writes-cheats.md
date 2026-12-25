# Validation Report: Terraria 1.4.6.2 under wine-mono, writes and cheats (spec 055 phases B and C)

**Date**: 2026-12-25 10:00
**Commit**: branch `feat/1462-player-stats`, released as v0.47.0
**Status**: PASSED on Linux. Spec 055 COMPLETE.
**Scope**: every write feature and every cheat on the 1.4.6.2 wine-mono entry, each enabled
after its own live check with the maintainer, then the entry made a full writer.

## What changed

- `layout`: `SpawnFields.Generation`; the 1.4.6.2 entry gains its anchors (`reset_block`,
  `reset_minions`, `place`, `pylon_place`) and in-place cheats (mining, reach, max_minions,
  fast_place, pylons). It names its own injection set, and ends as `Writes: true`.
- `patch`: a `mono1462` injection set. It is mono's set with five anchors re-cut
  (`borders_movement`, `player_teleport`, `trigger_ping`, `inventory_scan`,
  `equip_benefits`), and inventory_accs and auto_use rebuilt with 1.4.6.2 field offsets.
  The stub builders take those offsets as parameters, and `Injection.ReleaseItem` carries
  the auto-use release word.
- `service`: an NPC spawn raises the slot's generation byte, which 1.4.6.2 checks. Item
  templates come from the game's sample table. Changing only an item's use animation now
  takes effect.
- README: 1.4.6.2 supported on Linux; Requirements and Version safety updated.
- `.tag`, `fynstall.yaml` and `packaging/arch/PKGBUILD` are at 0.47.0.

## Measured against the live game

Each criterion in spec 055 records its own check: what was done, what was read back, and
what the maintainer saw. That covers 8 write features and 15 cheats. Infinite mana was
skipped by the maintainer; it writes the statMana field that the player-stats check
confirmed. Each cheat was turned off afterwards and its original bytes read back. The E2E
table in the spec records the closing run: `version`, `status`, `inventory`, `build-check`
(supported, known-good, 15 ok), `patch status`, and the control panel, which the
maintainer checked by toggling cheats in play.

## Phase 3: Tests

| Where | Command | Result |
| --- | --- | --- |
| CachyOS | `make test` | every package `ok` |
| CachyOS | `make lint` | 0 issues |
| CachyOS | `GOOS=windows go build` (all but the GUI) and `go test -c` (patch, service, layout) | builds |

New tests:
- **Layout:** `TestThe1462CheatsAreTheConfirmedOnes` and `TestThe1462EntryWritesWhatWasChecked`.
- **Patch:** `TestThe1462SetIsMonosButForTheRecut`, `TestEvery1462InjectionGoesOnAndComesOff`
  (10 injections) and `TestThe1462StubsBakeTheirOwnFields`.
- **Service:** `TestASpawnRaisesTheSlotsGeneration` and the template-source tests.

The gate test's 1.4.6.2 case now expects every write to pass. Its old contract, an entry
that writes only some features, is kept on a derived entry.

**Mutation checks:** four changes to the 1.4.6.2 stub offsets each made exactly one test
fail.

The GUI cannot be cross-built for Windows here, because it needs cgo. That is a known
limit, and this change does not touch the GUI.

## Phase 4: Code quality

- The stub builders were parameterised rather than copied. The 1.4.5.8 builders call them
  with their old constants, and the 1.4.5.8 tests are unchanged.
- No dead code was left behind: the probes were throwaway programs, and each was deleted
  after use.

## Phase 5: Security

- **Dependencies:** none changed. `govulncheck` v1.11.0 (go1.27.5) reports 0
  vulnerabilities in called code.
- **Diff review:** no secrets, no new subprocess calls and no network calls.
- **Writes:** every write still passes the gate (`RequireWritable` or `RequireCompatible`),
  and the cheat bytes are verified against `Orig` before they are patched.

## Phase 5.5: Release safety

To undo the change, revert it, or set the entry's `Writes` back to false, which makes
1.4.6.2 read-only again. The 1.4.5.8 entries and the Windows entry are unchanged. A cheat
whose anchor fails to match is reported as unavailable by `build-check` rather than
patched.

## Known gaps

- 1.4.6.2 on Windows (.NET Framework) is not supported; it needs its own spec.
- During the ore-extract check, the watcher reported one extraction twice. The spec notes
  this as unexplained.
