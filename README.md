# terrariabonker

A live-memory trainer and item editor for **Terraria 1.4.5.8** (Steam appid
105600), on **Linux** (the game running under Proton) and on **Windows**. It
finds your character in the running game, then reads, edits and holds player
stats and inventory items, and switches on cheats that change how the game
behaves. A command line and a GUI control panel do the same things; see
[Requirements](#requirements) for exactly what is supported.

*This edits your own single-player game while it runs. It never opens your
character or world files. The cheats you leave on, your item edits and the sell
list are remembered in the trainer's own settings folder.*

![The Effects section: godmode and infinite mana unticked; a Fishing group with "Rod and bait, and bait that does not run out" ticked, bait kept at 30 and rod power 255, and "Reel in for me" and "and cast" both ticked; Fishing potion effects with Fishing power on and Sonar and Crates off; passive potions on with a minimum stack of 1; and auto-sell on, over a sell list of 156 items. The log below reads "auto-restore: 14 cheats applied"](assets/screenshot-effects.png)

![The Patches section, Build group: global mining speed unticked at 0.2, and ticked below it placement reach at 75 extra tiles, multiple pylons per biome, fast placement set to Hyper, tool and interaction reach at 75 tiles, smart cursor search radius at 20, and the ore extractor set to ores and gems. The footer reads "build 1.4.5.8+24893155 verified"](assets/screenshot-patches.png)

![The Inventory section: the item grid mirroring the in-game layout — a hotbar of ten weapons and tools, the main inventory with stack counts on potions and materials, a coin row of platinum, gold, silver and copper, and the ammo row below. Each slot shows its sprite and a border tinted by rarity](assets/screenshot-inventory.png)

![The Recipes section: a grid of item icons with a "Makes" selector and a filter box, over the whole craftable set. The footer reads "3214 of 3214 item(s)" beside "Re-extract from the game" and "Extract item icons"](assets/screenshot-recipes.png)

![The Compendium section filtered to Boss: a table of Brain of Cthulhu, Deerclops, Duke Fishron, Empress of Light, Eye of Cthulhu, Golem and King Slime, each with its sprite, damage, defense, life and ID. The footer reads "22 of 6954 entries match" beside Give one, Open the wiki and Re-scan from the game](assets/screenshot-compendium.png)

## Table of Contents

- [What it can do](#what-it-can-do)
- [Two kinds of cheat](#two-kinds-of-cheat-value-edits-and-code-patches)
- [Requirements](#requirements)
- [Installation](#installation)
- [Usage (CLI)](#usage-cli)
- [Usage (GUI)](#usage-gui)
- [Version safety](#version-safety)
- [Project layout](#project-layout)
- [Testing](#testing)
- [Safety](#safety)

## What it can do

**Player**

- **Godmode** and **infinite mana** — hold HP and mana at full.
- **Stat edits** — set current and maximum HP and mana.
- **Fast mining** — every pickaxe to Picksaw speed and power, in one click.
- **Long reach** — place blocks further away.

**Items**

- **Grid item editor** — an inventory grid mirroring the in-game layout. Click a slot to
  edit its stack, damage, defense, modifier, auto-reuse, use time, use animation, pickaxe
  power and placement reach. Modifiers are a named dropdown holding only the ones that
  item can take, and a modified item shows its modifier in its name.
- **Place items by name** — click an empty slot, or replace what is in one, by typing an
  item's name or number. All 6,195 items are known, and the item arrives with its own
  stats.
- **Recipe browser** — an icon grid of every craftable item with live search. Click one for
  its ingredients and crafting station, and toggle between how an item is made and what it
  can be used to make. Terraria has no such browser of its own.
- **Compendium** — every item (6,195) and NPC (759) in the game, not just craftable ones.
  Filter by kind or name, and see each entry's sprite, damage, defense, life and rarity,
  with a link to its wiki page. Items can be given to you and NPCs spawned beside you.
  **A boss is spawned the moment you press the button; nothing asks first.**
- **Projectile editor** — change what one weapon's shots do while you play: pass
  through blocks, pierce more enemies, travel faster, be bigger, or last longer.

**Cheats that change how the game behaves**

| | |
| :--- | :--- |
| Global mining speed | every pickaxe swings faster |
| Placement reach | place blocks at a distance, whatever the item |
| Tool + interaction reach | mining, tools, chests, signs and crafting stations all reach further |
| Fast placement | blocks go down as fast as you can click |
| Item pickup range | pull items in from off-screen |
| Spawn rate | more enemies, or none at all |
| Drop-chance floor | make common drops guaranteed, or set a minimum |
| Map-ping teleport | double-click the fullscreen map to warp there |
| Minion cap | raise the summon limit |
| Smart-cursor radius | keep auto-place responsive at long reach |
| Multiple pylons per biome | build a pylon network with several of the same type |
| [Ore extractor](#ore-extractor-vein-mining) | break one ore and the vein goes with it |
| [Vanity accessories](#working-vanity-accessories) | the seven vanity slots grant their effects |
| Accessories from inventory | accessories work without being equipped |
| [Passive potions](#passive-potions) | favorite a potion and its effect stays up |
| [Fishing](#fishing) | a rod, bait that lasts, and fish that bite at once |
| [Fishing potion effects](#fishing) | fishing power, sonar and crates without the potions |
| [Auto-catch](#fishing) | it reels in for you, and casts again |
| [Auto-use](#auto-use) | lets a cheat press your use button |
| [Auto-sell](#auto-sell) | items you pick a list of turn into coins |

### Auto-sell

Pick the items you never want to keep and they turn into coins as you pick them up.

Right-click any item in the **Inventory** section and choose **Add to the sell list**;
right-click it again to take it off. The list is by item, not by slot, so it keeps
working on everything of that kind you find later, and it is remembered between
sessions. Items on the list are marked in the grid with a yellow border. The whole list
is under **Effects**, where several items can be taken off at once — which is the way to
remove something that is sold before you can right-click it.

**Favorite anything you want to keep.** A favorited stack is never sold, even when it is
on the list — alt-click it, the same way you protect a potion. That is the per-stack
override, and it is worth using before you switch this on.

The coins go into your piggy bank when you can reach one — either you are carrying a
Piggy Bank or a Money Trough, or you have one placed in the world you are in. Otherwise
they go into your own inventory, so nothing ends up somewhere you cannot get at. You get
the plain shop rate; there is no shopkeeper involved, so this works in a world with no
town at all.

**Items worth nothing are destroyed, not sold.** Put a worthless junk drop on the list and
it is binned as it arrives; you get no coins for it, because it is worth none. That is
useful on purpose, but it means the sell list is a delete list for anything valueless.

**Selling is permanent.** Once your world saves, the items are gone — there is no undo.
Switch it on under **Effects**, or run `terrariabonker sell --watch`. `terrariabonker sell
--dry-run` tells you what it would sell and sells nothing.

### Passive potions

Alt-click a potion to favorite it and its effect stays up while the potion sits in your
bag. Nothing is drunk and the stack never shrinks.

Only favorited potions count, so the ones you pick up along the way stay inert until you
say otherwise. Set a minimum stack size if you would rather a single spare potion did not
switch anything on. Potions you drink normally are untouched — a passive effect never
shortens one you took yourself.

This one needs the trainer running: close it and the buffs lapse on their own within a
couple of seconds. Find it under **Effects**, or run `terrariabonker potions --watch`.

### Fishing

Switch it on and you get a fishing rod and bait if you have none, and your bait stops
running out — any stack below the number beside the toggle is topped back up as you fish.

It leaves gear you already own alone: your own rod is the one you chose, so it stays.

Some casts come back empty — the line breaks now and then and the bait goes with it. That
is the game, not the cheat, and High Test Fishing Line stops it. Your bait is topped back
up either way.

**Rod power** is the other half. Every rod you carry is raised to the number you set, and
put back to what it was when you switch the cheat off — including after a crash, because
the original is written down rather than remembered. Power is also what makes fish bite:
at 255 they bite roughly once a second, where a starting rod can leave you waiting.

**The fishing potions, without the potions.** Three switches beside the cheat — **Fishing
power**, **Sonar** and **Crates** — hold what those potions grant for as long as they are
ticked. Sonar names what is biting before you reel it in; Crates brings up more crates;
Fishing power adds 15 on top of whatever your rod has.

If you have actually drunk the potion, or you are holding it up with the passive-potions
cheat, that wins: your eight minutes are left alone rather than being cut down to what this
renews on. Untick a switch and the effect fades a couple of seconds later on its own,
exactly as walking away from a campfire does.

**Fish in a lake, not a puddle.** Water smaller than about 300 tiles cuts your fishing
power sharply, and a tiny pond costs you most of it — that is the game's own rule, not
something the trainer can help with. A big lake catches far more than a small one whatever
gear you carry.

**It can fish for you.** Tick **Reel in for me** and every bite is taken the moment it
happens — you cast, it reels. Tick **and cast** as well and it casts again after each catch,
so a single cast from you turns into a session: twenty-odd fish while you do something else.

It stops on its own the moment you put the rod away. Switch to a pickaxe and it will not
press anything; pick the rod back up and cast, and it carries on. There is no toggle to
remember.

Auto-catch needs **Auto-use** switched on under Patches — that is the part that presses the
button, and it ships off. Reeling for you also means the fish, crates and the occasional
angry NPC all arrive faster than you might expect.

Under **Effects**, or `terrariabonker fishing --watch` and `terrariabonker catch --recast`.

### Auto-use

Presses your use button — the same thing a mouse click does — once, on a frame the trainer
picks. On its own it does nothing at all: nothing presses it until another cheat asks, and
today the only one that asks is auto-catch.

It ships switched off, and it is worth saying plainly why: "use the held item" is whatever
you are holding. With a rod it fishes. With a sword it swings, and with a pickaxe it mines.
Auto-catch will not press unless a rod is in your hand, but the switch itself is not
fishing-specific.

Your own clicking is untouched while nothing is arming it.

### Ore extractor (vein mining)

Break one ore block by hand and the rest of that vein goes with it, at whatever range your
reach cheat gives you. It follows the ore you actually broke, so copper touching iron does
not take both, and it will not wander into a separate deposit nearby.

Silt, slush, desert fossils and obsidian are swept by default — obsidian forms where water
runs into lava, so expect the lava that made it to still be there. Gems are opt-in: `--gems`
on the CLI, or **Take gems too** under **Effects** in the panel. Run it with
`terrariabonker extract --watch`, or tick **Ore extractor** under **Patches** in the panel.

**This one is not reversible.** Every other cheat is a memory change you undo by switching
it off; a mined tile is a permanent change to your world.

### Working vanity accessories

Terraria draws seven more accessory slots than it uses. Info accessories like a Depth Meter
have always worked in the vanity column, but wings, boots, defense and damage do nothing
there.

This cheat makes the vanity slots grant their effects too, doubling your usable accessory
slots using slots the game already draws and already saves. Vanity *armour* is unaffected.

A companion cheat, **accessories from inventory**, goes further: accessories anywhere in
your bag grant their effects without being equipped, modifiers included. Both can be on at
once, and the same accessory in two places applies twice.

### Projectile editor

Change what the shots from one weapon actually do. Pick a weapon on the **Projectiles**
tab, and set any of:

- **Pass through blocks** — shots ignore terrain
- **Enemies pierced** — how many enemies one shot goes through, or infinite
- **Extra ticks per frame** — how fast the shot travels
- **Size**
- **Lifetime** — how long a shot lives before it fades

The panel tells you which projectile the weapon fires, and warns you when two weapons share
one, because editing that projectile changes both.

Nothing here is written into your save. Shots are built fresh by the game every time you
fire, so the trainer holds the changes while it runs and the next shot after you close it
is normal again.

Two things worth knowing. **Lifetime is set once per shot rather than held**, because a
shot that can never expire never frees its slot and the game only has room for so many at
once. And lifetime is often the setting you actually want for getting through a wall: some
weapons already ignore terrain but burn through their life very fast while inside it, so
raising the lifetime is what carries them out the other side.

## Two kinds of cheat: value edits and code patches

Some things are just numbers in memory — HP, a stack count, an item's damage. Writing them
is enough.

Others are recalculated by the game every frame, so a written value is overwritten before
you notice. Mining speed, reach and pickup range work that way. Those need the game's own
code changed instead, so the value holds.

Both are the same kind of write to the same place, which is why one tool does both. Where a
cheat sits determines how it behaves: a value edit lasts until the game recomputes it, a
code patch lasts until you switch it off or restart the game.

**Credit:** the pickup-range, spawn-rate, drop-chance and map-ping teleport cheats were
ported from the FearLess Forums **TerrariaReGrind** Cheat Engine table, which targets
1.4.5. The sites were re-derived here for 1.4.5.7/.8. Reverse-engineering credit for those
hooks belongs to the ReGrind authors.

## Requirements

The same Terraria from Steam on both platforms; what differs is what runs it.

| | Windows | Linux |
| :--- | :--- | :--- |
| Terraria | 1.4.5.8 | 1.4.6.2 and 1.4.5.8 (and 1.4.5.7), see [Version safety](#version-safety) |
| The game runs on | .NET Framework 4.8.1 | Proton |
| Tested on | Windows 11 | Arch-based Linux with KDE Plasma (Wayland) |
| Privileges | none | root for the command line, through sudo |
| How to install | a downloaded installer | built from source, or the release tarball |

Single-player only. The game installed natively on Linux (without Proton) is not
supported, and neither is macOS.

### Windows

- Terraria started normally from Steam.
- Developed and tested on Windows 11 with **.NET Framework 4.8.1**, which Windows 11
  includes. Under another .NET Framework version the tool behaves as it does for a game
  version it does not know: it checks every cheat first and tells you what still fits (see
  [Version safety](#version-safety)).
- No administrator rights, to install or to run.

### Linux

- Terraria running under **Proton**. Force it in Steam under Properties → Compatibility.
  The cheats are derived against Proton's **wine-mono** runtime and require it.
- **Passwordless sudo for the control panel.** Reading another process's memory needs
  root. The panel cannot answer a password prompt, so without a NOPASSWD rule the trainer
  and inventory do nothing (the panel says so, and the browser tabs still work). The CLI
  works without a rule, asking for your password in the terminal.

  Add the rule with `sudo visudo`. It has to name the program exactly where your install
  put it:

  | Installed with | Path for the rule |
  | --- | --- |
  | the Arch package | `/usr/bin/terrariabonker` |
  | the installer | `/home/youruser/.local/share/io.ushineko.terrariabonker/bin/terrariabonker` |
  | `install.sh` | `/home/youruser/.local/bin/terrariabonker` |

  ```
  youruser ALL=(root) NOPASSWD: /usr/bin/terrariabonker *
  ```

  With the installer, `~/.local/bin/terrariabonker` is a link, and a rule that names the
  link does not apply. Use the path in the table.

  **Only the package's rule is limited to this program.** `/usr/bin/terrariabonker` belongs
  to root. The other two are files in your home directory, which you, and any program
  running as you, can replace, and sudo then runs the replacement as root without asking.
  A rule for either is passwordless root for your whole account. If that is more than you
  want to grant, install the package, or add no rule and use the CLI from a terminal.

## Installation

### Windows

Download `terrariabonker-<version>-windows-amd64-installer.exe` from the
[latest release](https://github.com/ushineko/terrariabonker/releases/latest) and run it.

It installs for your user only and asks for no administrator: both programs, a Start Menu
entry, and `terrariabonker` and `terrariabonker-gui` by name in any terminal opened
afterwards. The installer is not signed, so Windows SmartScreen may ask before it runs.

- **Upgrading** — close the panel, then run a newer installer. It replaces the installed
  version and keeps your saved cheats and item edits.
- **Removing** — Settings → Apps → TerrariaBonker → Uninstall. Your saved cheats and item
  edits stay, in `%APPDATA%\terrariabonker`; the uninstaller says so.
- **From a terminal or a script** — the release also carries
  `terrariabonker-<version>-windows-amd64-cli-installer.exe`, which asks its questions in the
  terminal. `--yes` accepts the defaults and `--dry-run` lists every change without making
  one.

To build the installers yourself you need Go (1.26 or newer), `make` and a mingw `gcc`
(MSYS2 provides both): `make installer` leaves them in `dist\`.

### Linux

Three ways to install. One is enough; [more than one](#more-than-one-install) also works.

**The installer** — for your user only, no root, nothing to build. Download
`terrariabonker-<version>-linux-amd64-installer` from the
[latest release](https://github.com/ushineko/terrariabonker/releases/latest), then:

```bash
chmod +x terrariabonker-*-linux-amd64-installer
./terrariabonker-*-linux-amd64-installer
```

It puts both programs in `~/.local/share/io.ushineko.terrariabonker`, links
`terrariabonker` and `terrariabonker-gui` into `~/.local/bin`, and adds a launcher entry.

- **Upgrading** — close the panel, then run a newer installer. Your saved cheats and item
  edits stay.
- **Removing** — run `~/.local/share/io.ushineko.terrariabonker/uninstall`. Your saved
  cheats and item edits stay, in `~/.config/terrariabonker`; the uninstaller says so.
- **From a terminal or a script** — the release also carries
  `terrariabonker-<version>-linux-amd64-cli-installer`, which asks its questions in the
  terminal. `--yes` accepts the defaults and `--dry-run` lists every change without making
  one.

**The Arch package** — for Arch, CachyOS and other pacman systems. It installs to
`/usr/bin` for every user, and is the one install whose sudo rule is limited to this
program (see [Requirements](#linux)). Build it from a checkout:

```bash
git clone https://github.com/ushineko/terrariabonker
cd terrariabonker
make pkg-arch
sudo pacman -U packaging/arch/terrariabonker-*.pkg.tar.zst
```

Remove it with `sudo pacman -R terrariabonker`.

**`install.sh`** — from a checkout it builds both programs, which needs Go (1.26 or newer)
and, for the control panel, a C compiler with the OpenGL and X11/Wayland headers: on
Arch/CachyOS `sudo pacman -S go base-devel mesa libx11 libxcursor libxrandr libxinerama
libxi libxkbcommon wayland`. A machine without the headers still gets a working CLI.

```bash
git clone https://github.com/ushineko/terrariabonker
cd terrariabonker
./install.sh
```

A release's `linux-amd64` tarball carries the same script with both programs already
built, so it needs none of that. Either way `terrariabonker`, `terrariabonker-gui`, an icon
and a launcher entry go into `~/.local`. Run `./install.sh` again to upgrade; remove with
`./uninstall.sh`.

#### More than one install

Every install uses the same saved cheats, item edits and window settings.

- **The package beside the installer or `install.sh`.** They share no files, and each can
  be removed without touching the other. Each control panel uses the CLI it was installed
  with. The launcher shows one entry, which starts the copy in your home directory. In a
  terminal, `terrariabonker` is whichever comes first on your `PATH`, usually the one in
  `~/.local/bin`. The sudo rule is per copy: each needs its own path.
- **The installer and `install.sh`** use the same names in `~/.local/bin`, so one of them
  has those names at a time. Running the installer over an `install.sh` copy sets that
  copy aside and puts it back when the installer's copy is removed. While the installer's
  copy is present, `install.sh` and `uninstall.sh` stop without changing anything and say
  how to remove it first.
- **`install.sh` from a checkout and from a tarball** are the same install: the later run
  replaces the earlier, and either `uninstall.sh` removes it.

To build the installers yourself: `make installer` leaves them in `dist/`.

## Usage (CLI)

```bash
terrariabonker status              # find the player, show HP/mana
terrariabonker version             # detected build and compatibility

terrariabonker godmode             # pin HP to max; Ctrl-C to stop
terrariabonker freeze --godmode --mana
terrariabonker set-hp max          # heal to full
terrariabonker set-max-hp 500

terrariabonker inventory           # list your inventory
terrariabonker set-stack 40 9999   # set a slot's quantity
terrariabonker set-item 0 3507 --damage 200 --auto-reuse 1
terrariabonker give 757            # put an item in the first free slot, by item number
terrariabonker fast-mining         # speed + power on all pickaxes
terrariabonker long-reach --tiles 25

terrariabonker patch status                        # which cheats are on
terrariabonker patch enable mining --value 0.15    # lower = faster
terrariabonker patch enable reach --value 30       # extra tiles
terrariabonker patch enable tool_reach --value 40
terrariabonker patch enable pickup --value 50
terrariabonker patch enable teleport
terrariabonker patch enable max_minions --value 10
terrariabonker patch disable fast_place

terrariabonker patch enable ore_extract
terrariabonker vein                # DRY RUN: what would be mined, writes nothing
terrariabonker extract             # mine the vein at your tile (CHANGES YOUR WORLD)
terrariabonker extract --watch     # break one ore and its vein follows

terrariabonker fishing-buffs --power --sonar --crate --watch

terrariabonker patch enable auto_use
terrariabonker catch               # reel in every bite; you cast
terrariabonker catch --recast      # and cast again after each one

terrariabonker sell --dry-run      # what auto-sell would take; sells nothing
terrariabonker restore             # re-apply your saved cheats and item edits
terrariabonker extract-recipes     # rebuild the recipe database after a game update
terrariabonker extract-sprites     # rebuild the icon cache after a game update
```

`--value` overrides the default. `fast_place`, `teleport`, `pylons`, `ore_extract` and
`auto_use` are on/off only. `catch` needs `auto_use` enabled and stops pressing as soon as
you are not holding a rod. `vein` only reads — use it to see what `extract` would take before letting it
loose on a world you care about.

## Usage (GUI)

Launch from the application menu or the Start Menu, or run `terrariabonker-gui`. It is a
separate program that does its work by running the CLI installed beside it. On Linux it
stays unprivileged and runs the CLI under sudo.

- **Auto-restore** — the panel remembers the cheats you want and your item edits, and
  re-applies them whenever a fresh game appears. This is what makes item stat edits survive
  a save and reload.
- **Launch Terraria** — starts the game through Steam if it is not already running.
- **Player** — set current and maximum HP and mana, fast mining and long reach.
- **Effects** — the cheats that only work while the panel is open: godmode and infinite
  mana, fishing, the fishing potion effects, passive potions, gems for the ore extractor,
  and auto-sell with its list.
- **Projectiles** — the [projectile editor](#projectile-editor).
- **Patches** — the cheats that change how the game behaves, grouped into **Build /
  Combat / Accessories / Misc**, with a value beside each where one applies. These stay on
  after the panel closes, until the game restarts.
- **Inventory** — the grid, with each slot showing its sprite, stack count, a border tinted
  by rarity, and a tooltip. Click a slot to edit it, or an empty one to place an item;
  right-click an item for the sell list. The grid follows the game about once a second,
  and an edit is **refused** if the slot changed underneath it rather than overwriting
  whatever is really there. Only the numbers you change are written.
- **Recipes** — the icon grid and search. **Re-extract from the game** rebuilds it after
  an update, and **Extract item icons** rebuilds the icons.
- **Compendium** — the item and NPC catalog. Pick a row, then **Give one** (which spawns
  it, for an NPC) or **Open the wiki**.
- **Appearance** — colour scheme, font and size.

**Persistence note.** Terraria saves an item as only its type, stack and modifier, and
rebuilds everything else from the type on load — so edits to damage, use speed, pickaxe
power, defense, reach and auto-reuse are session-only as far as the game is concerned.
Auto-restore re-applies them on reload. Edits follow the **item**, not the slot, so moving
an edited weapon keeps it.

Only one panel runs at a time. The window reopens at the size you left it, and on KDE its
position is remembered too.

## Version safety

Developed and tested on **1.4.5.8**, and on **1.4.5.7** before it — except the ore
extractor and multiple pylons, which are 1.4.5.8 only. On Windows, 1.4.5.8 only.

**1.4.6.2 is supported on Linux.** Every edit and every cheat was checked in the game on
1.4.6.2. Infinite mana is the one exception: it is not checked there yet. On Windows,
1.4.6.2 is not supported yet.

A cheat is tied to the exact version it was built against, so the tool checks what you are
running:

- **a version it knows** — proceeds;
- **a version it does not** — still runs, but tells you first. It checks every cheat
  against the new version without changing anything, then you carry on with whatever still
  works (the rest greyed out, with the reason) or exit;
- **once the cheats are confirmed working there** — that version joins the supported list
  and it stops asking.

*Accepted* and *supported* are different claims, deliberately. Accepting a version means
the cheats still appear to fit it. Supported means someone watched each one work. The panel
marks a cheat unproven rather than implying it has been tested.

When a cheat does break on a new version, it is rebuilt for that version and added
alongside the old one, so the previous version keeps working. Support accumulates; old
versions are dropped only deliberately.

| Situation | Behaviour |
| :--- | :--- |
| A known version | proceeds |
| A hotfix, or the same version rebuilt | warns, proceeds |
| Version not readable yet (just launched) | reports unknown, retries |
| A different Terraria release (`1.4.6`, `1.5.x`) | refuses without `--force` |

`terrariabonker build-check` runs the same check from the command line. After a Terraria
update, see [docs/discovery.md](docs/discovery.md).

## Project layout

```
terrariabonker/
├── cmd/terrariabonker/         the command line (runs as root on Linux)
├── cmd/terrariabonker-gui/     the control panel (unprivileged; runs the command line)
├── cmd/monofields/             development: field offsets, read from the game on Linux
├── cmd/clrfields/              development: the same, on Windows
├── cmd/winrecon/               development: looks around a running game on Windows
├── cmd/prefixstats/            development: regenerates the modifier table
├── internal/
│   ├── proc/                   process memory access and privilege elevation
│   ├── paths/                  where settings and caches live on each platform
│   ├── locate/                 finds the player in memory
│   ├── player/                 player stats
│   ├── inventory/              inventory and item fields
│   ├── trainer/                godmode and infinite mana
│   ├── patch/                  the cheats that change game behaviour
│   ├── projectile/             projectile edits, and the fishing bobber
│   ├── tiles/                  world tiles and vein finding
│   ├── selling/                coins, and what auto-sell will take
│   ├── buffs/                  the potion effects the Effects cheats hold
│   ├── service/                shared core behind the CLI and GUI
│   ├── version/                version detection and the compatibility gate
│   ├── profile/                your saved cheats and item edits
│   ├── builds/                 this machine's decisions about game builds
│   ├── recipes/                recipe database
│   ├── content/                item and NPC catalog
│   ├── game/                   names, modifiers and the data tables
│   ├── sprites/                item and NPC icons
│   ├── xnb/                    reads the game's own sprite files (LZX + XNB)
│   ├── layout/                 the field offsets every package reads through
│   ├── cli/                    the CLI's commands, and the JSON worker
│   └── gui/                    the panel's tabs, and the client that drives the CLI
├── data/                       name and tooltip tables, extracted from the game
├── tools/                      helpers: screenshots, the KDE window rule, data extraction
├── docs/discovery.md           how the offsets were found, and how to rebuild them
├── ce/                         notes from the reverse-engineering work
├── specs/                      feature specs
└── fynstall.yaml               what the installers are built from
```

Tests live beside the code they cover, as `_test.go` files.

## Testing

```bash
make test     # go test -race ./...
make lint     # the pinned golangci-lint
```

Tests run against a fake in-memory process, so they need neither the game nor root, and
the GUI's tests run headless through the Fyne test driver. They pass on Linux and on Windows.

## Safety

- Your character and world files are never opened. Edited values are ordinary game values
  the game carries on managing, and it saves them when it next saves, as it would
  anything else. The trainer's own settings are in `%APPDATA%\terrariabonker` on Windows
  and `~/.config/terrariabonker` on Linux.
- **A boss picked in the Compendium is spawned at once**, with no confirmation.
- Godmode holds your HP rather than making you invulnerable, so a single hit larger than
  your current HP can still land. Raise max HP for headroom.
- **The ore extractor changes your world permanently.** Try it somewhere you do not mind
  losing.
- Item **consumable** is deliberately not editable: setting it on a single item makes the
  game eat it on use.
- Do not `--force` past an incompatible version. Cheats built for another release can write
  into the wrong place.

## Changelog

Kept from v0.45.2 onwards. Releases before it have no notes and none are
invented for them: a changelog written afterwards from commit messages says
what was touched, not what changed for anyone using it, and reads as a
record when it is a guess.

Every change worth telling a user about adds a line here under
`### Unreleased`, in the same commit as the change. Releasing renames that
heading to the version and its date, and those lines become the release
notes.

### v0.47.0 (2026-12-25)

- Terraria 1.4.6.2 on Linux is fully supported: every edit and every cheat works on it, each checked in the game. Infinite mana is not checked on 1.4.6.2 yet. On Windows, 1.4.6.2 is still not supported.
- Giving an item, changing an item's type and removing a modifier take the item from the game's own list of pristine items. Before, they could copy one of the game's leftover copies of an item you had edited and hovered over, so removing a modifier could leave its bonuses behind.
- Changing only an item's swing animation, in `set-item --use-anim` or the item editor, now takes effect. Before, it reported success and changed nothing unless the use time was changed too.

### v0.46.0 (2026-12-24)

- Terraria 1.4.6.2 on Linux is recognised and read: the status line, inventory, world, the item and NPC catalog and the recipe book all work. Nothing is changed in the game on 1.4.6.2 yet, and no cheat is offered there; edits and cheats return one at a time in later releases.

### v0.45.3 (2026-12-24)

- Linux has an installer: each release carries one with a setup window and one that runs in a terminal, for your user only, with nothing to build. See [Installation](#linux-1).
- An Arch package for pacman systems, built from a checkout with `make pkg-arch`. It is the one install whose sudo rule is limited to this program.
- The sudo rule this README gave now works as written. Before, the CLI asked sudo to keep its environment, which a rule naming only this program refuses, so every run failed with "you are not allowed to preserve the environment".
- With a sudo rule that names only the CLI, the control panel no longer reports that sudo needs a password, and it starts its background worker instead of running every action one at a time.
- `install.sh` and `uninstall.sh` stop without changing anything when the installer's copy is present, and say how to remove it first. A release tarball's `install.sh` installs the programs it carries, with no Go toolchain needed.
