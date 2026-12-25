# Spec 055: Terraria 1.4.6.2 under wine-mono

## Status: COMPLETE

Phase A (reads) released in v0.46.0. Phases B (writes) and C (cheats) released in v0.47.0:
with every write and cheat checked in play, the entry is a full writer (`Writes: true`).

> **Note**: This work has no associated issue tracker ticket (personal utility).

Terraria updated to **1.4.6.2** (Steam build 27049944). Every number this program holds
was derived on 1.4.5.8, and the program already refuses the new build as incompatible.
This spec is a new wine-mono entry for 1.4.6.2. It lands in stages, reads first, so that
nothing writes to a live save on a number that has not been checked against the game.

The Windows (.NET Framework) entry is a follow-up spec: its numbers have to be measured
on Windows with `cmd/clrfields`. Until then, 1.4.6.2 on Windows is incompatible: every
write is refused unless the maintainer forces it, as for any build the numbers were not
derived on.

## Context

### What moved (measured 2026-12-24, wine-mono 11.3.0, `cmd/monofields` against the live game)

| Class | Change |
| --- | --- |
| Entity, Projectile, Recipe | unchanged |
| Player | every field +0x10 (statLife 0x738 → 0x748). Offsets from statLife hold; offsets from the object start do not: position and direction from statLife, `locate.StatLifeFromObj`, every Player displacement in JIT code. `selectedItem` is gone: a 20-byte `selectedItemState` struct sits at 0xB0. |
| Item | every field −8 from somewhere past 0x1C (type 0x6C → 0x64, accessory 0x7D → 0x75, prefix 0x15C → 0x154). References end at 0x1C as before. |
| NPC | type, damage, defense, color, boss and netID unchanged; lifeMax 0x170 → 0x17C, active 0x1CB → 0x7C, townNPC 0x214 → 0x1F4. References now run 0x44–0x7B (were 0x44–0x6F). Same 168 instance fields as 1.4.5.8. |
| Main statics | maxTilesX 0x5A8, worldName 0x680, tile 0x9C0, npc 0x9D4, projectile 0x9E0, recipe 0xA8C, player 0xAA0, npcFrameCount 0xC54 |

`cmd/monofields --dump` now prints each field's static/instance flag and MonoType kind,
which is what says which fields are references.

### What the cheats look like on 1.4.6.2 (`build-check`, read-only)

Five anchors match nothing: `reset_block` (mining, reach), `reset_minions`
(max_minions), `inventory_scan` (inventory_accs), `borders_movement` (auto_use). The ten
that match cannot be trusted as they are: patterns, overwrites and stub bodies embed field
displacements that moved (`equip_benefits` tests `item.accessory` at +0x7D, now +0x75;
`player_teleport` stores to Player+0xBF4 and +0x468; `inventory_accs` overwrites a read
of `item.type` at +0x6C; auto-use writes Player+0x3FC and uses control fields at
0x672/0x67F; teleport computes the Player object as `life − 0x738`).

### Where numbers live that are not in the entry today

- Main's static offsets are package constants read by tiles, npcscan, projectile,
  recipes, world and locate.
- `locate.StatLifeFromObj` (0x738), used by the local-player read and the teleport stub.
- The write gate compares the build with one global `version.KnownVersion`, not with the
  selected entry's builds. Moving it to 1.4.6.2 would let the .NET Framework entry, whose
  numbers are 1.4.5.8's, write on 1.4.6.2.
- The injections are one global set (`patch.Injections`), not per entry.

## Requirements

### Phase A: the entry, reads only

1. A wine-mono entry for 1.4.6.2+27049944, with every number from the table above, and
   the 1.4.5.8 entry kept unchanged for 1.4.5.8.
2. Main's static offsets and the Player object's statLife offset become entry data; every
   reader takes them from the entry it is given.
3. The build gate judges the running build against the selected entry's builds. A build
   the selected entry does not list is incompatible for it.
4. The new entry reads: player, inventory, local player, tiles, projectiles, content,
   recipes. It writes nothing, and has no cheats.

### Phase B: writes, one feature at a time

5. Each write feature enabled only after a live check with the maintainer: player stats,
   item fields, buffs, fishing gear, selling, item templates (copy bounds 0x1C–0x138),
   projectile edit, NPC spawn (copy spans checked against the object stride in Main.npc).

### Phase C: cheats, one at a time

6. A 1.4.6.2 anchor and cheat set, and an injection set of its own. Each cheat is added
   only after its match is disassembled, its overwrite and stub re-derived, and the
   maintainer has confirmed it in play.

## Acceptance Criteria

Phase A
- [x] `layout` has a 1.4.6.2 wine-mono entry whose numbers are pinned as literals in a
      test, with their provenance (`monofields`, 2026-12-24):
      `TestThe1462EntryIsWhatTheRuntimeReported`, `TestThe1462EntryStartsReadOnly`.
- [x] No reader outside `internal/layout` uses a Main static constant or `StatLifeFromObj`;
      each takes it from the entry (tiles, projectile, npcscan, recipes, world, locate,
      teleport). The 1.4.5.8 entry's values are unchanged (`TestEveryOffsetIsWhatItWas`,
      `TestTheMonoPlayerFieldsAreTheConstants`; the frozen digest moved only by the new
      entry and the two new fields).
- [x] The build gate is per entry: 1.4.6.2 under wine-mono is compatible (and read-only);
      1.4.6.2 under .NET Framework is incompatible, refused unless forced; 1.4.5.8 under
      either is still compatible (`TestTheBuildIsJudgedAgainstItsRuntimesNumbers`,
      `TestAgainstTheSelectedEntrysBuilds`, `TestSelect`).
- [x] Against the live game, read-only: `status` names the player through the local-player
      read, `inventory` lists the slots, `compendium` reads item and NPC templates,
      `extract-recipes` (run in a scratch directory) walks the book, and the tile reader
      reports the world size.
- [x] `build-check` on 1.4.6.2 reports no cheat as available.
- [x] `make test` and `make lint` pass; `monofields --verify` agrees with the new entry.

Phase B (each enabled only after its live check; nothing ships until B and C are done)
- [x] Player stats (`set-hp`, `set-mana`, `set-max-hp`, `set-max-mana`, `godmode`), checked
      2026-12-24: HP 100 → 50 shown on the heart bar; mana 20 → 5 then regenerated by the
      game one point at a time on the same field; max HP 100 → 120 shown as 6 hearts and put
      back; max mana 20 → 40 shown as 2 stars and put back; godmode for 60 s held the heart
      bar through hits (15 restores). Infinite mana skipped by the maintainer: it holds the
      statMana field confirmed above.
- [x] Item fields (`set-item` field edits on an item of the same type; `fast-mining` and
      `long-reach` write the same fields in bulk), checked 2026-12-24: acorn stack 5 → 20;
      Copper Shortsword damage 5 → 10 in the tooltip; Copper Pickaxe pick 35 → 100% and use
      time 14 → 4, mining faster; shortsword auto-reuse on, swinging while held; shortsword
      swing 13 → 40 alone, three stabs per click (40 ÷ 13, as burst weapons do); pickaxe tile
      boost −1 → 20, mining well beyond normal reach; Ash Wood Breastplate defense 1 → 6 in
      the tooltip. Each was put back. A swing given alone had never been written
      (`set-item --use-anim`, the item editor); fixed in 0ab102f.
- [x] Buffs (`fishing-buffs`, `potions`), checked 2026-12-24: the arrays read as 44 slots;
      `fishing-buffs --power --watch` held buff 121 in slot 0 for 30 rounds while the game
      counted its time down, and the Fishing icon showed. `potions` makes the same write
      with the buff type taken from the potion's own `buffType` field.
- [x] Fishing gear (`fishing`: rod power, the kit, bait top-up, restore), checked 2026-12-24
      by screenshot: `--power 50` raised the Reinforced (15) and Fiberglass (30) rods to 50
      ("50% fishing power") and the kit gave 30 Master Bait ("50% bait power") from its
      sample; `--restore` put the rods back to 15 and 30 (tooltip "30%"); a bait stack cut
      to 5 was topped back to 30 by `--watch`. Giving through the kit now needs the template
      write (12e8c81).
- [x] Selling (`sell`, into the inventory and into the bank), checked 2026-12-24 by
      screenshot: with no Piggy Bank in the world (the tile scan agreed) a Sunfury sold for
      2 gold 50 silver into the inventory (a new 2-gold stack from its sample, silver 4 →
      54); with a Money Trough carried a second sold into the bank, which read 2 gold and
      50 silver in its 40 slots and showed them when the trough was opened in the game.
      `sell --dry-run` is gated on the selling write as before.
- [x] Item templates (`give`, a type change, a modifier; copy bounds 0x1C–0x138), checked
      2026-12-24 by screenshot, after the sample-table fix below: a given Wood Fishing Pole
      matches its sample word for word from 0x1C to 0x160 and shows "5% fishing power";
      Wood → Reinforced (15%) and Wood → Fiberglass (30%, green name) by type change;
      Legendary on the Copper Shortsword (6 damage, 9% crit, +20% damage, +8% speed), then
      hovered until 280 edited copies sat in the heap, the lowest of them edited, and the
      modifier cleared back to 5 damage, 4% crit, weak knockback. A modifier does not
      change rarity or value, here or on any build: noted, not changed.
- [x] Projectile edit (`projectile-tick`, `projectile-of`), checked 2026-12-24 by
      screenshot: the Copper Shortsword fires projectile 938 (read from its sample); held at
      `938:scale=4` for 4 s while stabbing (auto-reuse on for the check and off after), 125
      field writes over 298 sweeps, and the stab drawn at several times its size.
- [x] NPC spawn (object 0x298, copy spans), checked 2026-12-24: a Blue Slime spawned 8
      tiles behind the player from the game's template (type 1, AI 1, life 25/25, 24×18),
      the maintainer saw it, and a town NPC killed it shortly after. 1.4.6.2 adds a
      one-byte `generation` on NPC (0x0CB) that the game raises each time a slot is
      filled; the spawn copied the template's 0 over it. It is now left out of the copy
      and raised by one (wrapping), and a second spawn into reused slot 12 read
      generation 4, net 1, life 25/25, whoAmI 12.

Phase C (cheats; scan of 1.4.5.8's anchors on 2026-12-24: `reset_block`, `reset_minions`,
`borders_movement`, `equip_benefits`, `inventory_scan`, `player_teleport` match nothing;
the rest match once, `trigger_ping` twice, `trydrop` four times)
- [x] mining (`reset_block` +12), checked 2026-12-24: Player's fields moved +0x10, so
      ResetEffects' anchor carries wereWolf 0x876, rulerGrid 0x880, rulerLine 0x881 and the
      pickSpeed store is `fstp [edi+0x8E8]`; one match, disassembled. On: the store became
      `fstp st(0)` and nops, pickSpeed held 0.2, and the maintainer mined much faster.
      Off: the original bytes back, and pickSpeed read 1.0.
- [x] reach (`reset_block` +0, `mov [edi+0xA08], 0`), checked 2026-12-24: on, the store
      became ten nops and blockRange held 20; the maintainer placed blocks far away. Off:
      the original bytes back, and blockRange read 0.
- [x] max_minions (`reset_minions`: maxMinions 0x408, maxTurrets 0xA70; one match),
      checked 2026-12-24: at value 5 the immediate read 5 and the maintainer had five baby
      slimes from a Slime Staff; off, the immediate read 1 again.
- [x] fast_place (`place`: byte-identical to 1.4.5.8, one match), checked 2026-12-24: on,
      the clamp read `mov edi,4` and five nops and the maintainer placed much faster; off,
      the original ten bytes back.
- [x] pylons (`pylon_place`: byte-identical to 1.4.5.8, one match), checked 2026-12-24: with
      the cheat off a second Underworld Pylon (5652, new in 1.4.6) was refused; on, the hook
      began `xor eax,eax; ret` and it placed; off, `55 8B EC` back.
- [x] A 1.4.6.2 injection set (`patch/injections_mono1462.go`, `Injections: "mono1462"`),
      each anchor matched and disassembled in the running game, 2026-12-24. Nine of
      mono's patterns match as they are; re-cut: `borders_movement` (slotsMinions is
      gone; the tail is now `whoAmI == Main.myPlayer`), `player_teleport` (0xC04 = 100,
      0x474 = 4: not every Player field moved +0x10), `trigger_ping` (a trailing
      `netMode == 1` test, the bare tail matching a second method), `inventory_scan`
      (inventory 0xE4), `equip_benefits` (accessory 0x75). `trydrop` matches four
      CommonDrop-shaped methods, all with the displaced bytes loot expects. The
      inventory-accessory stub bakes Item.accessory 0x75 and type 0x64, the auto-use
      stub controlUseItem 0x682 and releaseUseItem 0x68F, and its displaced store
      numMinions 0x40C. No cheat of the set is a write the entry makes until it is
      confirmed below.
- [x] spawn_rate (`get_spawn_rate` +0x1EAA, unchanged), checked 2026-12-24: at 20, beside
      the town only critters spawned (the game spawns no hostiles in town at any rate);
      150-odd tiles away, hostiles (Lava Slimes) rose to 20 and held at 20. Off, the
      epilogue `8D 65 F4 5E 5F` back.
- [x] loot (`trydrop`, four sites, all hooked), checked 2026-12-24: at 100, the one
      spawned Hellbat killed (of three) dropped a Magma Stone and every Lava Slime killed
      dropped a Slime Staff, both rare drops normally. Off, `8B 4E 10 89 4C 24 04` back at all four.
- [x] pickup (`grabitems` +0, unchanged), checked 2026-12-24 by input and inventory reads:
      24 acorns thrown with T and walked away from stayed on the ground over 4 s; at 10x
      they were back in slot 4 within 3 s. Off, `89 45 AC 8D 45 B0` back.
- [x] tool_reach (`getranges` +0xCA, unchanged), checked 2026-12-24: at 30 the
      maintainer mined blocks far away. Off, `8D 65 F4 5E 5F` back.
- [x] smart_cursor (`smart_cursor` +69, unchanged; box fields 0x28..0x3C), checked
      2026-12-24: with reach and tool reach at 75 no stutter showed even without it (in
      the underworld, few candidate tiles), so the check is that the clamp does not break
      the search: at 10, smart cursor worked near and far. Off, all three sites back.
- [x] vanity_accs (`equip_apply` +7 and +27, `equip_benefits` +48 re-cut), checked
      2026-12-24: Hermes Boots in a vanity slot gave normal speed with the cheat off; on,
      the stub was hooked, both bounds read 0x14, and the maintainer sprinted. Off, the
      displaced bytes and both bounds (0x0A) back.
- [x] inventory_accs (`inventory_scan` +22 re-cut; stub with accessory 0x75, type 0x64),
      checked 2026-12-24: Hermes Boots carried in the inventory (slot 26) gave the
      maintainer a sprint, the game running on. Off, `8B 00 8B 40 64` back.
- [x] ore_extract (`grabitems_call` +21, `pick_tile` as call target, both unchanged),
      checked 2026-12-24: 10 Iron Ore placed as a clump; with the injection on and
      `extract --watch` running, one block mined by hand took the rest (median 0.02 s a
      tile), all 10 ore back in the inventory and the game healthy. Off, `89 04 24 8B C0`
      back. The injection must be on before `extract --watch` (it says so); a first
      watcher with `--rounds 1200` ran out in seconds, before the block was mined.
- [x] auto_use (`borders_movement` +5 re-cut; displaced numMinions 0x40C; stub writes
      controlUseItem 0x682, release word 0x68F), checked 2026-12-24: the arena's release
      word read 0x68F; armed five times half a second apart with the shortsword held, the
      stub's counter went 0 → 5 and the maintainer saw five stabs. Off, the 13 bytes
      `8B 45 08 C7 80 0C 04 00 00 00 00 00 00` back.
- [x] teleport (`trigger_ping` +0 tightened, `player_teleport` −0x32 re-cut), checked
      2026-12-24: a double-click on the fullscreen map teleported the maintainer to the
      ping (into lava, as it happened). Off, `8B 4D 08 89 4C 24 04` back.
- [x] With all of the above checked, the entry writes everything (`Writes: true`, no
      feature list): `TestThe1462EntryWritesWhatWasChecked`; the gate test's 1.4.6.2 case
      now expects every write to pass, and the partly-writing contract stays tested on a
      derived entry. `make test`, `make lint` and the Windows cross-build pass.

Seen during phase C, not explained:
- `extract --watch` reported the one clump twice, "9 of 9 tiles mined" at (4219, 2252)
  and at (4219, 2251), for a clump of 10 with one mined by hand. Nothing was lost or
  doubled (10 ore back). The detection is the watcher's own Go code, shared by every
  build: likely two tiles counted as broken in one round.

Found during phase B, fixed:
- **Templates came from the first item of a type in the heap** (all mono builds). The game
  clones an item each time it is hovered for its tooltip, and the collector moves objects,
  so after an edit and a hover the first copy was an edited one: clearing a Legendary
  modifier left the sword at 6 damage and use time 12. Templates now come from
  `ContentSamples.ItemsByType` (a Dictionary<int, Item>, one pristine item per type):
  its static slot is found once by the table's first rows and the dictionary before it,
  and the dictionary and item are read through it on every use. Measured on 1.4.6.2
  (static block at the slot 8 bytes after `NpcsByNetId`, counts 762 / 1137 / 6196);
  assumed for 1.4.5.8, which can no longer be run here. No sample is a refusal. The CLR
  entry keeps the heap scan and is noted for the Windows follow-up.

Found during phase B, not yet fixed:
- **An item in the world can differ from the game's own sample.** The Ash Wood set is
  2/3/2 in `ContentSamples` (and in the catalog, which read the same table), while the
  crafted breastplate in this "Don't dig up" world has 1 and its tooltip shows 1. Most
  likely the seed's item variants, applied in the world and not to the samples built at
  start-up. A given or retyped item gets the sample's numbers.

## Phase A results (2026-12-24, 1.4.6.2+27049944, wine-mono 11.3.0)

| Check | Result |
| --- | --- |
| `version` | 1.4.6.2 / 27049944, exact |
| `status` | "tbonker2", HP 100/100, mana 20/20, world "Fertile Hernia of Demonite" 8400×2400 |
| `inventory` | 59 slots; copper shortsword, pickaxe, axe in 0–2, slot 49 as the game shows |
| `compendium --refresh` | 6195 items, 759 NPCs; spot checks (Copper Pickaxe pick 35, King Slime 2000 HP boss, Guide town) match the game |
| `extract-recipes` | 3603 recipes, 35 stations; identical to the 1.4.5.8 book in `data/recipes.json` |
| `vein` | the player's tile (4197, 2248), and a probe reading position through the entry put the player at (4198, 2248) |
| `build-check` | read-only; every cheat "has no code site under wine-mono 1.4.6.2 yet" |
| `monofields --verify` | all offsets agree with the "wine-mono 1.4.6.2" entry; the 1.4.5.8 entry reports 63 mismatches on this build |

`monofields --verify` now derives what it checks from a layout entry (`--entry`, default
the newest wine-mono one) instead of a hand copy, which was 1.4.5.8's when 1.4.6.2 came.

Mutation checks: putting the tiles, world-size, recipe or world-name read back on the 1.4.5.8
constant fails a test. The projectile and NPC array reads do not fail one: both fall back to
scanning Main's static block when the pinned slot misses, so the offset only spares the scan.
The teleport stub's object offset (0x738 in 1.4.5.8) is covered when teleport becomes a
1.4.6.2 write in phase C.

## Risks & Assumptions

- **Rollback**: revert, or set the 1.4.6.2 entry's `Writes` back to false, which makes it
  read-only again. The 1.4.5.8 entry is untouched.
- **A read with a wrong number is safe; a write is not.** Hence reads first, and each write
  feature after its own live check.
- **Field offsets from the runtime are authoritative; machine code is not derived from
  them.** An anchor that still matches may be matching different code, so none is carried
  over unchecked.
- **The NPC object size was measured from the stride.** The last named field ends at 0x238,
  but consecutive objects in Main.npc are 0x298 apart (186 of 200 gaps) and 0x238–0x297 was
  zero in all 201 slots, 9 active. The entry says 0x298. Spawning stays off until phase B
  checks a copy in play.
- **Shared code**: the gate change touches every write path; the tests cover both runtimes.

## E2E Test Plan

Environment: the maintainer's machine, Terraria 1.4.6.2 under Proton, a world loaded.

| Step | Expected | AC |
| --- | --- | --- |
| `terrariabonker version` | 1.4.6.2, compatible | gate |
| `terrariabonker status` | the character by name, HP and mana | live reads |
| `terrariabonker inventory` | the slots as the game shows them | live reads |
| `terrariabonker build-check` | runtime supported, build known-good, all 15 cheats ok | phase C |
| `terrariabonker patch status` | every cheat listed, none on | phase C |
| The control panel | opens, shows the character, no build question, cheats toggle | phase B, C |

Results, 2026-12-25, built from the release branch: `version` reported 1.4.6.2+27049944,
exact; `status` named "tbonker2" with HP 100/100 and mana 20/20; `inventory` listed 59
slots; `build-check` reported wine-mono-11.3.0 supported, recognised and known-good, with
all 15 cheats ok; `patch status` listed them all off. The maintainer opened the control
panel: it showed the character, asked nothing, and cheats toggled on and off in play.
Every write and cheat had its own live check before this (the phase B and C criteria).

### Prod visibility

Not applicable: a local tool with no server side.
