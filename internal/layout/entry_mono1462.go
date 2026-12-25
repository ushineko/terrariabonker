package layout

/*
mono1462Entry is Terraria 1.4.6.2 under wine-mono (spec 055).

Every number is the runtime's own answer, from cmd/monofields against the live
game on 2026-12-24 (wine-mono 11.3.0, Proton Experimental), not a shift worked
out from the 1.4.5.8 entry. What moved, by class:

  - Player: every field +0x10, statLife 0x738 to 0x748. The offsets from statLife
    are unchanged; those from the object start are not.
  - Item: every field from type on -8. The references still end at 0x1C.
  - NPC: lifeMax, active and townNPC moved; its references run 0x44..0x7B.
  - Main: every static this program reads moved.
  - Entity, Projectile, Recipe, Tile, Chest and LocalizedText: unchanged.

It starts read-only, with no cheats. A read with a wrong number finds nothing or
reads nonsense; a write lands in a live save. So each write feature is added
after its own live check, and each cheat after its match is disassembled and its
patch re-derived -- an anchor that still matches on this build may be matching
other code (spec 055, phases B and C).
*/
var mono1462Entry = Entry{
	Name:   "wine-mono 1.4.6.2",
	Family: WineMono,
	Builds: []string{Build1462s27049944},
	Shapes: Shapes{
		ObjectHeader: 0x08,
		StringLenOff: 0x08, StringCharsOff: 0x0C,
		ArrLenOff: 0x0C, ArrDataOff: 0x10,
		LifeMaxFirst: true,
	},
	Player: PlayerFields{
		// Player.name 0x088, inventory 0x0E4, buffType 0x0D8, buffTime 0x0DC,
		// statLife 0x748; Entity.position 0x00C.
		NameFromLife: 0x088 - 0x748, InventoryFromLife: 0x0E4 - 0x748,
		// selectedItem is no longer a field: it is inside a 20-byte
		// selectedItemState struct at 0x0B0 whose layout the field table does
		// not give. Unmeasured, which this field spells as 0.
		SelectedItemFromLife: 0,
		LifeMaxFromLife:      -0x08, LifeMax2FromLife: -0x04,
		ManaFromLife: 0x04, ManaMaxFromLife: 0x08, ManaMax2FromLife: 0x0C,
		PositionFromLife: 0x00C - 0x748,
		BuffTypeFromLife: 0x0D8 - 0x748, BuffTimeFromLife: 0x0DC - 0x748,
		LifeInObject: 0x748,
	},
	Item: ItemFields{
		Type: 0x064, Stack: 0x080, UseTime: 0x07C, UseAnim: 0x078,
		Pick: 0x088, TileBoost: 0x094, Damage: 0x0A4,
		Rare: 0x0F0, Defense: 0x0CC, BuffType: 0x128, Mana: 0x114, Crit: 0x148,
		Knockback: 0x0A8, Scale: 0x0C4, ShootSpeed: 0x0F8,
		Shoot:       0x0F4,
		FishingPole: 0x050, Bait: 0x054, Prefix: 0x154,
		AutoReuse: 0x0B6, Accessory: 0x075, Favorited: 0x068, Consumable: 0x0B5,
		Melee: 0x155, Magic: 0x156, Ranged: 0x157, Summon: 0x158,
		// The first field past the six references (0x008..0x01B), and
		// shopSpecialCurrency: the same two fields that bound 1.4.5.8's copy.
		CopyLo: 0x01C, CopyHi: 0x138,
	},
	Content: ContentFields{
		CreateTile: 0x098, HealLife: 0x0AC, HealMana: 0x0B0,
		HeadSlot: 0x0D0, BodySlot: 0x0D4, LegSlot: 0x0D8,
	},
	NPC: NPCShape{Type: 0x140, NetID: 0x1E8, LifeMax: 0x17C,
		Damage: 0x160, Defense: 0x164, Width: 0x034, Height: 0x038,
		Boss: 0x1CC, Town: 0x1F4, Active: 0x07C, Color: 0x1A8,
		// The object is 0x298 bytes: in Main.npc each object's successor starts
		// at +0x298 (186 of 200 gaps), its arrays are allocated elsewhere, and
		// 0x238..0x297, past the last named field (despawnEncouraged, 0x234),
		// was zero in all 201 slots, 9 of them active (2026-12-24).
		Size: 0x298, Resolver: "mono"},
	Spawn: SpawnFields{WhoAmI: 0x008, Position: 0x00C, Velocity: 0x014,
		OldPosition: 0x01C,
		// Entity.direction. The 1.4.5.8 entry reads 0x2C, which is oldDirection.
		PlayerDirectionFromLife: 0x030 - 0x748,
		// oldDirection to the end of Entity, then everything past the
		// references (0x044..0x07B) to the end of the object, less the
		// generation byte: the slot's own count, which the game raises each time
		// the slot is filled (slot 6 read 10, slot 11 went 0 to 1 on reuse) and
		// every template holds at 0.
		CopySpans:  [][2]int{{0x02C, 0x044}, {0x07C, 0x0CB}, {0x0CC, 0x298}},
		Generation: 0x0CB},
	Selling: SellFields{ItemValue: 0x11C, BankFromLife: 0x0F0 - 0x748, ChestItem: 0x008},
	Recipes: RecipeFields{CreateItem: 0x008, RequiredItem: 0x00C, RequiredTile: 0x01C,
		PlaceStyle: 0x0A0, TextValue: 0x00C, Resolver: "mono"},
	Main: MainBlock{MaxTiles: 0x5A8, WorldName: 0x680, Tile: 0x9C0,
		NPC: 0x9D4, Projectile: 0x9E0, Recipe: 0xA8C,
		Player: 0xAA0, NPCFrameCount: 0xC54},
	// ContentSamples' statics: NpcsByNetId, ProjectilesByType, ItemsByType, ...;
	// Dictionary<TKey,TValue> as wine-mono's corlib lays it out (_buckets 0x08,
	// _entries 0x0C, _count 0x20); a row is {hashCode, next, key, value}.
	Samples: monoSamples,
	Reads: []Feature{ReadPlayer, ReadInventory, ReadLocalPlayer, ReadTiles, ReadProjectiles, ReadContent,
		ReadRecipes},
	LocalPlayer: ByAnchor,
	Writes:      false,
	// Each write is enabled after a live check (spec 055, phase B): life and
	// mana, current and caps, the statLife-relative fields above; an item's own
	// fields, edited in place; buffs; item templates, from the sample table;
	// fishing gear; selling; projectile edits; NPC spawns.
	WriteFeatures: []Feature{WritePlayerStats, WriteItemFields, WriteBuffs, WriteItemTemplates, WriteFishingGear, WriteSelling, WriteProjectiles, WriteNPCSpawn,
		CheatFeature("mining"), CheatFeature("reach"), CheatFeature("max_minions"),
		CheatFeature("fast_place"), CheatFeature("pylons"),
		CheatFeature("spawn_rate"), CheatFeature("loot"), CheatFeature("pickup"),
		CheatFeature("tool_reach"), CheatFeature("smart_cursor"), CheatFeature("vanity_accs"),
		CheatFeature("inventory_accs"), CheatFeature("ore_extract"),
		CheatFeature("auto_use"), CheatFeature("teleport")},
	Enabled: true,
	// Player.pickSpeed 0x8E8 and blockRange 0xA08, for when the cheats that set
	// them are re-derived.
	PlayerValues: map[string]int{"pickSpeed": 0x8E8 - 0x748, "blockRange": 0xA08 - 0x748},
	Anchors:      mono1462Anchors,
	Cheats:       mono1462Cheats,
	Injections:   "mono1462",
	Tiles: TileShape{TypeOff: 0x08, HeaderOff: 0x0E, ActiveBit: 0x20,
		Record: 24, DataOff: 0x10, Resolver: "mono"},
	Projectiles: ProjectileShape{AIOff: 0x044, LocalAIOff: 0x048,
		ActiveOff: 0x078, BobberOff: 0x088,
		Len: 1001, Resolver: "mono",
		TypeOff: 0x094, TimeLeftOff: 0x0B4,
		PenetrateOff: 0x0D4, MaxPenetrateOff: 0x0DC,
		ExtraUpdatesOff: 0x104, ScaleOff: 0x08C,
		TileCollideOff: 0x100},
	Provenance: "cmd/monofields against the live game, 1.4.6.2+27049944 on wine-mono 11.3.0, 2026-12-24 (spec 055)",
}

/*
mono1462Anchors are 1.4.5.8's in-place anchors as they read on 1.4.6.2, each
disassembled at its one match in the running game (spec 055, phase C,
2026-12-24). Player's fields all moved by +0x10, so the two ResetEffects anchors
carry their displacements +0x10 and are otherwise the same instructions;
ApplyItemTime's tail and the pylon placement hook hold no field displacement and
match byte for byte. Each is added here once a cheat through it is confirmed in
play.
*/
var mono1462Anchors = map[string]AnchorDef{
	// The blockRange (0xA08) and pickSpeed (0x8E8) resets wildcarded, as the
	// cheats overwrite them; then wereWolf 0x876, rulerGrid 0x880, rulerLine 0x881.
	"reset_block": {Pattern: "?? ?? ?? ?? ?? ?? ?? ?? ?? ?? D9 E8 ?? ?? ?? ?? ?? ?? " +
		"C6 87 76 08 00 00 00 C6 87 80 08 00 00 00 C6 87 81 08 00 00 01",
		// 2026-12-24: mining and reach confirmed in play, and off again with
		// the resets back.
		Verified: []string{Build1462s27049944}},
	// ApplyItemTime's tail, byte for byte 1.4.5.8's. 2026-12-24: `mov edi,4`
	// confirmed in play (placing much faster), and the clamp back.
	"place": {Pattern: "DE C9 DD 5D F0 F2 0F 10 45 F0 F2 0F 2C C8 8B F9 85 C0 7E 0A " +
		"?? ?? ?? ?? ?? ?? ?? ?? ?? ?? 89 7C 24 04 8B 45 08 89 04 24",
		Verified: []string{Build1462s27049944}},
	// The pylon placement hook, byte for byte 1.4.5.8's. 2026-12-24: a second
	// Underworld Pylon refused with the cheat off and placed with it on.
	"pylon_place": {Pattern: "?? ?? ?? 83 EC 18 B8 ?? ?? ?? ?? F7 00 01 00 00 00 74 05 " +
		"E8 ?? ?? ?? ?? 8B 45 14 0F B6 C0 0F B6 C8 8B 05 ?? ?? ?? ?? " +
		"89 4C 24 04 89 04 24 39 00 8D 6D 00 E8 ?? ?? ?? ??",
		Verified: []string{Build1462s27049944}},
	// maxMinions 0x408, then maxTurrets 0xA70. 2026-12-24: the cap at 5
	// confirmed in play (five baby slimes), and back to 1.
	"reset_minions": {Pattern: "C7 87 08 04 00 00 ?? ?? ?? ?? C7 87 70 0A 00 00 01 00 00 00",
		Verified: []string{Build1462s27049944}},
}

// mono1462Cheats are monoCheats with the two ResetEffects stores' displacements
// moved; the overwrites are the same instructions.
var mono1462Cheats = map[string]CheatSite{
	// fstp [edi+8E8] becomes fstp st(0) and four nops.
	"mining": {Anchor: "reset_block", PatchOff: 12,
		Orig:    []byte{0xD9, 0x9F, 0xE8, 0x08, 0x00, 0x00},
		Patched: []byte{0xDD, 0xD8, 0x90, 0x90, 0x90, 0x90}},
	// mov dword [edi+A08], 0, nopped out.
	"reach": {Anchor: "reset_block", PatchOff: 0,
		Orig:    []byte{0xC7, 0x87, 0x08, 0x0A, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		Patched: []byte{0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90}},
	// The one-of-a-type check becomes `xor eax,eax; ret`.
	"pylons": {Anchor: "pylon_place", PatchOff: 0,
		Orig:    []byte{0x55, 0x8B, 0xEC},
		Patched: []byte{0x31, 0xC0, 0xC3}},
	// `mov eax,1; cmp edi,eax; cmovl edi,eax` becomes `mov edi,N` and nops.
	"fast_place": {Anchor: "place", PatchOff: 20,
		Orig:    []byte{0xB8, 0x01, 0x00, 0x00, 0x00, 0x3B, 0xF8, 0x0F, 0x4C, 0xF8},
		Encoder: "mov-edi-imm32-min1"},
	// The immediate of `maxMinions = 1`.
	"max_minions": {Anchor: "reset_minions", PatchOff: 6,
		Orig:    []byte{0x01, 0x00, 0x00, 0x00},
		Encoder: "imm32-min1"},
}
