package patch

import "github.com/ushineko/terrariabonker/internal/layout"

/*
The wine-mono 1.4.6.2 injection set (spec 055, phase C).

Every anchor was matched against the running game and disassembled at its match
on 2026-12-24. Nine of mono's thirteen patterns match as they are: GetRanges,
GetSpawnRate, GrabItems and its Player.Update call, PickTile, the CommonDrop
tail, the accessory-effect loop, the smart cursor's box and TriggerPing. Four
carry field displacements that moved and are re-cut here; one more, TriggerPing,
gains a trailing test because 1.4.6.2 has a second method with the same tail.

The stubs are mono's but for the two that bake fields: the inventory-accessory
stub reads Item.accessory (0x7D to 0x75) and Item.type (0x6C to 0x64), and the
auto-use stub writes Player.controlUseItem (0x672 to 0x682) and is given
releaseUseItem (0x67F to 0x68F). Every offset here is the runtime's own field
table (cmd/monofields), not a shift assumed: Player's fields did not all move
by the same amount.

An anchor is Verified once its cheat is confirmed in play (mono1462Confirmed), and
a cheat can be switched on only once the entry lists it among its writes.
*/

// The field offsets the 1.4.6.2 stubs and displaced bytes bake.
const (
	mono1462ItemAccessory  = 0x75
	mono1462ItemType       = 0x64
	mono1462ControlUseItem = 0x682
	mono1462ReleaseUseItem = 0x68F
	mono1462NumMinions     = 0x40C
)

// mono1462InjectionAnchors are mono's, with the five that changed re-cut.
var mono1462InjectionAnchors = func() map[string]Anchor {
	out := make(map[string]Anchor, len(rawAnchors))
	for key, pat := range rawAnchors {
		out[key] = Anchor{Pattern: pat}
	}
	for key, pat := range mono1462Recut {
		out[key] = Anchor{Pattern: MustParse(pat)}
	}
	for key := range mono1462Confirmed {
		a := out[key]
		a.Verified = []string{layout.Build1462s27049944}
		out[key] = a
	}
	return out
}()

/*
mono1462Confirmed are the anchors whose cheat was seen working in play on
1.4.6.2, each with what was seen.
*/
var mono1462Confirmed = map[string]string{
	"get_spawn_rate": "2026-12-24: at 20, away from town, hostiles rose to 20 and held; " +
		"off, the epilogue back",
	"trydrop": "2026-12-24: at 100, at all four CommonDrop-shaped sites, the one Hellbat " +
		"killed dropped a Magma Stone and every Lava Slime a Slime Staff; off, all four back",
	"grabitems": "2026-12-24: 24 thrown acorns lay out of reach for over 4 s; at 10x they " +
		"were back within 3 s; off, the store back",
	"getranges": "2026-12-24: at 30 the maintainer mined blocks far away; off, the " +
		"epilogue back",
	"smart_cursor": "2026-12-24: at 10, with reach and tool reach at 75, smart cursor " +
		"worked near and far; no stutter showed without it either (the underworld); off, " +
		"the store back",
	"equip_apply": "2026-12-24: Hermes Boots in a vanity slot gave no sprint off and a " +
		"sprint on; off, the stub site and the bound back",
	"equip_benefits": "2026-12-24: re-cut (accessory 0x75); its bound 10 to 20 with " +
		"vanity_accs, and back",
	"inventory_scan": "2026-12-24: re-cut (inventory 0xE4; the stub bakes accessory 0x75 " +
		"and type 0x64); Hermes Boots in the bag gave a sprint, the game running; off, " +
		"the load back",
	"grabitems_call": "2026-12-24: armed by extract --watch, one hand-mined block of a " +
		"placed iron clump took the rest, all 10 ore back in the inventory; off, back",
	"pick_tile": "2026-12-24: the extractor's call target, with 1.4.5.8's arguments, " +
		"broke the clump tile by tile with the game healthy",
	"borders_movement": "2026-12-24: re-cut (no slotsMinions; numMinions 0x40C, control " +
		"0x682, release 0x68F); armed five times, five presses counted and five stabs " +
		"seen; off, the 13 bytes back",
	"trigger_ping": "2026-12-24: tightened (netMode test); a double-clicked map ping " +
		"teleported the player there; off, the 7 bytes back",
	"player_teleport": "2026-12-24: re-cut (0xC04 = 100, 0x474 = 4); the call target " +
		"the map-ping stub teleported the player through",
}

// mono1462Recut are the patterns 1.4.6.2 needed new, each unique in the game.
var mono1462Recut = map[string]string{
	/*
		Player.Update's call to BordersMovement, then the 13 bytes auto-use
		displaces, `numMinions = 0` (0x40C). 1.4.6.2 has no slotsMinions, so
		the fstp that followed is gone; uniqueness comes from the `whoAmI ==
		Main.myPlayer` test that follows now.
	*/
	"borders_movement": "E8 ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? " +
		"8B 45 08 8B 40 08 8B 0D ?? ?? ?? ?? 3B C1 75 ??",
	// Player.Teleport's two constant stores: _funkytownAchievementCheckCooldown
	// (0xC04) = 100 and environmentBuffImmunityTimer (0x474) = 4. Entry at -0x32.
	"player_teleport": "C7 83 04 0C 00 00 64 00 00 00 C7 83 74 04 00 00 04 00 00 00 " +
		"83 FE 0A 0F 94 C0 0F B6 C0",
	// TriggerPing's argument tail, then its `Main.netMode == 1` test: without the
	// test the tail matches a second method.
	"trigger_ping": "?? ?? ?? ?? ?? ?? ?? 8B 4D 0C 89 4C 24 08 89 04 24 39 00 " +
		"8D 6D 00 E8 ?? ?? ?? ?? 8B 05 ?? ?? ?? ?? 3D 01 00 00 00",
	// UpdateEquips' first loop: Player.inventory at 0xE4.
	"inventory_scan": "8B 87 E4 00 00 00 8B 4D ?? 39 48 0C 0F 86 ?? ?? ?? ?? " +
		"8D 44 88 10 ?? ?? ?? ?? ?? 89 45 ??",
	// UpdateEquips' benefit loop: Item.accessory at 0x75.
	"equip_benefits": "0F B6 40 75 85 C0 74 ?? 8B 45 ?? 89 44 24 04 89 3C 24 8B C0 " +
		"E8 ?? ?? ?? ?? 8B 45 ?? 89 44 24 04 89 3C 24 90 E8 ?? ?? ?? ?? " +
		"83 45 ?? 01 83 7D ?? ??",
}

// mono1462Injections are mono's, with the two stubs that bake fields rebuilt.
var mono1462Injections = func() map[string]Injection {
	out := make(map[string]Injection, len(Injections))
	for name, inj := range Injections {
		out[name] = inj
	}

	inv := out["inventory_accs"]
	inv.Overwrite = []byte{0x8B, 0x00, 0x8B, 0x40, mono1462ItemType}
	inv.BuildBody = func(b *Builder, _ Injection) ([]byte, error) {
		return inventoryAccsBody(b, mono1462ItemAccessory, mono1462ItemType)
	}
	out["inventory_accs"] = inv

	use := out["auto_use"]
	use.Overwrite = append([]byte{0x8B, 0x45, 0x08, 0xC7, 0x80},
		append(u32(mono1462NumMinions), 0x00, 0x00, 0x00, 0x00)...)
	use.BuildBody = func(b *Builder, inj Injection) ([]byte, error) {
		return autoUseBody(b.Arena, inj.Overwrite, mono1462ControlUseItem), nil
	}
	use.ReleaseItem = mono1462ReleaseUseItem
	out["auto_use"] = use
	return out
}()
