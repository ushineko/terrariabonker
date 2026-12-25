package layout

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

/*
The two entries' shapes, pinned as literals with where each was measured.

mono: the szarray constants (ArrLenOff/ArrDataOff, from the projectile array
work in docs/discovery.md) and locate.ReadMonoString's 12-byte string header;
statLifeMax before statLifeMax2, as cmd/monofields reports them (0x730, 0x734) --
the same order as the CLR. It was recorded as the opposite order until the mono
names were found to be swapped (2026-10-08).

CLR (spec 052 phase 0, cmd/winrecon against the live game): all seven of the
maintainer's characters had the Player MethodTable at statLife - 0x470 with
statLife at object offset 0x470 from cmd/clrfields, so fields start at +4;
names decoded with length at +4 and characters at +8; Item[] read MethodTable,
59, then elements at +8; clrfields put statLifeMax at 0x468 and statLifeMax2 at
0x46C.
*/
func TestTheShapesAreWhatWasMeasured(t *testing.T) {
	require.Equal(t, Shapes{ObjectHeader: 8, StringLenOff: 8, StringCharsOff: 12,
		ArrLenOff: 0x0C, ArrDataOff: 0x10, LifeMaxFirst: true}, monoEntry.Shapes)
	require.Equal(t, Shapes{ObjectHeader: 4, StringLenOff: 4, StringCharsOff: 8,
		ArrLenOff: 4, ArrDataOff: 8, LifeMaxFirst: true}, clrEntry.Shapes)
}

/*
The whole table, frozen.

A transcribed copy of a table gets edited to match when the two disagree; a
digest does not. Changing an entry means changing this digest on purpose, in
the same commit, with the measurement that justified it.
*/
func TestTheTableIsFrozen(t *testing.T) {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%#v", Entries)))
	require.Equal(t, "52ac90d073f139105ff8a65b18fd5ee48dcc1510dbc2f3854fb32db658981c65",
		hex.EncodeToString(sum[:]), "the version table changed:\n%#v", Entries)
}

func TestSelect(t *testing.T) {
	const build = Build1458s24893155
	cases := []struct {
		name           string
		build, runtime string
		want           Support
		entry          string
	}{
		// Linux today: any wine-mono, as before the table existed.
		{"mono, known build", build, "wine-mono-11.3.0", Supported, "wine-mono"},
		{"mono, another version", build, "wine-mono-10.4.1", Supported, "wine-mono"},
		{"mono, older known build", Build1457s24825745, "wine-mono-11.2.0", Supported, "wine-mono"},
		{"mono, a game update", "1.4.5.9+25000000", "wine-mono-11.3.0", Candidate, "wine-mono"},
		// Windows: the CLR entry, never the mono one in its place. Whether it
		// may write is a separate question (TestReadsAndWritesAreSeparate).
		{"netfx, measured version", build, "netfx-4.8.9345.0", Supported, "netfx-4.8.1"},
		{"netfx, version unreadable", build, "netfx-unknown", Candidate, "netfx-4.8.1"},
		// Undetected is not evidence: the mono numbers, as before the table.
		{"nothing detected", build, "", RuntimeUnknown, "wine-mono"},
		// 1.4.6.2 (spec 055): its own mono entry, which reads and does not write.
		// The CLR has no numbers for it, so the nearest it is offered is
		// 1.4.5.8's, which the build gate then judges incompatible.
		{"mono, 1.4.6.2", Build1462s27049944, "wine-mono-11.3.0", Supported, "wine-mono 1.4.6.2"},
		{"1.4.6.2, nothing detected", Build1462s27049944, "", RuntimeUnknown, "wine-mono 1.4.6.2"},
		{"netfx, 1.4.6.2", Build1462s27049944, "netfx-4.8.9345.0", Candidate, "netfx-4.8.1"},
		// Nearest by version, not by position: a Steam rebuild of 1.4.5.8 is
		// 1.4.5.8's to judge; a build no entry is near is offered the newest,
		// which writes nothing.
		{"mono, a rebuild of 1.4.5.8", "1.4.5.8+?", "wine-mono-11.3.0", Candidate, "wine-mono"},
		{"mono, a hotfix of 1.4.6.2", "1.4.6.2.1+28000000", "wine-mono-11.3.0", Candidate, "wine-mono 1.4.6.2"},
		{"mono, a build nobody has seen", "1.4.7.0+29000000", "wine-mono-11.3.0", Candidate, "wine-mono 1.4.6.2"},
		// Detected and unknown is not undetected: nothing here fits it.
		{"a family nobody has seen", build, "coreclr-9.0.0", Unsupported, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, got := Select(c.build, c.runtime)
			require.Equal(t, c.want, got)
			require.Equal(t, c.entry, e.Name)
		})
	}
}

// An enabled CLR entry would be selected for its own build and version, and be
// a candidate for a servicing update -- the behaviour phase 3 turns on.
func TestAnEnabledEntryIsSelectedForItsOwnRuntime(t *testing.T) {
	saved := Entries
	t.Cleanup(func() { Entries = saved })
	clr := clrEntry
	clr.Enabled = true
	Entries = []Entry{monoEntry, clr}

	e, got := Select(Build1458s24893155, "netfx-4.8.9345.0")
	require.Equal(t, Supported, got)
	require.Equal(t, "netfx-4.8.1", e.Name)

	e, got = Select(Build1458s24893155, "netfx-4.8.9400.0")
	require.Equal(t, Candidate, got)
	require.Equal(t, "netfx-4.8.1", e.Name)
}

func TestParseRuntime(t *testing.T) {
	rt, ok := ParseRuntime("wine-mono-11.3.0")
	require.True(t, ok)
	require.Equal(t, Runtime{Family: WineMono, Version: "11.3.0"}, rt)
	rt, ok = ParseRuntime("netfx-4.8.9345.0")
	require.True(t, ok)
	require.Equal(t, Runtime{Family: NetFx, Version: "4.8.9345.0"}, rt)
	for _, bad := range []string{"", "wine-mono-", "netfx", "mono-6.12"} {
		_, ok := ParseRuntime(bad)
		require.False(t, ok, bad)
	}
}

/*
wine-mono 11.3.0 is on the mono entry's ledger, and the ledger is not a gate:
another wine-mono is still an exact match, as it was before anything was
confirmed. Measured on the maintainer's Linux machine, 2026-10-08.
*/
func TestTheConfirmedRuntimeIsALedgerNotAGate(t *testing.T) {
	require.Len(t, monoEntry.Confirmed, 1)
	require.Contains(t, monoEntry.Confirmed[0], "11.3.0: 1.4.5.8+24893155")
	require.Nil(t, monoEntry.Versions)
	_, got := Select(Build1458s24893155, "wine-mono-10.4.1")
	require.Equal(t, Supported, got, "an unconfirmed wine-mono stopped matching")
}

/*
What each entry may read and whether it may write.

Both entries read the player, which copy is live and the inventory, and both may
write: the CLR entry since every one of its write paths took its numbers from
the entry (spec 052 slice 28). The zero entry -- what an unsupported runtime
gets -- can do neither.
*/
func TestReadsAndWritesAreSeparate(t *testing.T) {
	require.True(t, monoEntry.CanRead(ReadPlayer))
	require.True(t, monoEntry.CanRead(ReadInventory))
	require.True(t, monoEntry.Writes)

	require.True(t, clrEntry.CanRead(ReadPlayer))
	require.True(t, clrEntry.CanRead(ReadInventory))
	require.True(t, clrEntry.CanRead(ReadLocalPlayer))
	require.True(t, clrEntry.Writes)

	var none Entry
	require.False(t, none.CanRead(ReadPlayer))
	require.False(t, none.Writes)
}

/*
The CLR player fields are the CLR table's own differences, not a second
spelling of them: name and inventory, less statLife.
*/
func TestTheCLRPlayerFieldsAreTheTable(t *testing.T) {
	at := map[string]int{}
	for _, f := range CLRFields["Player"] {
		at[f.Name] = int(f.Offset)
	}
	require.Equal(t, at["name"]-at["statLife"], clrEntry.Player.NameFromLife)
	require.Equal(t, at["inventory"]-at["statLife"], clrEntry.Player.InventoryFromLife)
	require.Equal(t, at["buffType"]-at["statLife"], clrEntry.Player.BuffTypeFromLife)
	require.Equal(t, at["buffTime"]-at["statLife"], clrEntry.Player.BuffTimeFromLife)
}

// The mono player fields are the mono constants they always were.
func TestTheMonoPlayerFieldsAreTheConstants(t *testing.T) {
	require.Equal(t, PlayerFields{NameFromLife: -0x6C0, InventoryFromLife: -0x664, SelectedItemFromLife: -0x694,
		LifeMaxFromLife: -0x08, LifeMax2FromLife: -0x04,
		ManaFromLife: 0x04, ManaMaxFromLife: 0x08, ManaMax2FromLife: 0x0C,
		PositionFromLife: 0x0C - 0x738,
		BuffTypeFromLife: -0x670, BuffTimeFromLife: -0x66C,
		LifeInObject: 0x738}, monoEntry.Player)
}

/*
The 1.4.6.2 entry is what the runtime reported, field by field.

Every value below is a field's offset as cmd/monofields --dump read it from the
live game on 2026-12-24 (1.4.6.2+27049944, wine-mono 11.3.0), written under the
game's own field name, so the entry is checked against a record of the
measurement rather than against itself (spec 055).
*/
func TestThe1462EntryIsWhatTheRuntimeReported(t *testing.T) {
	player := map[string]int{"name": 0x088, "inventory": 0x0E4, "buffType": 0x0D8, "buffTime": 0x0DC,
		"bank": 0x0F0, "statLifeMax": 0x740, "statLifeMax2": 0x744, "statLife": 0x748,
		"statMana": 0x74C, "statManaMax": 0x750, "statManaMax2": 0x754,
		"pickSpeed": 0x8E8, "blockRange": 0xA08}
	entity := map[string]int{"whoAmI": 0x008, "position": 0x00C, "velocity": 0x014,
		"oldPosition": 0x01C, "direction": 0x030, "width": 0x034, "height": 0x038}
	item := map[string]int{"fishingPole": 0x050, "bait": 0x054, "type": 0x064, "favorited": 0x068,
		"accessory": 0x075, "useAnimation": 0x078, "useTime": 0x07C, "stack": 0x080, "pick": 0x088,
		"tileBoost": 0x094, "createTile": 0x098, "placeStyle": 0x0A0, "damage": 0x0A4,
		"knockBack": 0x0A8, "healLife": 0x0AC, "healMana": 0x0B0, "consumable": 0x0B5,
		"autoReuse": 0x0B6, "scale": 0x0C4, "defense": 0x0CC, "headSlot": 0x0D0, "bodySlot": 0x0D4,
		"legSlot": 0x0D8, "rare": 0x0F0, "shoot": 0x0F4, "shootSpeed": 0x0F8, "mana": 0x114,
		"value": 0x11C, "buffType": 0x128, "crit": 0x148, "prefix": 0x154, "melee": 0x155,
		"magic": 0x156, "ranged": 0x157, "summon": 0x158}
	npc := map[string]int{"active": 0x07C, "type": 0x140, "damage": 0x160, "defense": 0x164,
		"lifeMax": 0x17C, "color": 0x1A8, "boss": 0x1CC, "netID": 0x1E8, "townNPC": 0x1F4}
	main := map[string]int{"maxTilesX": 0x5A8, "worldName": 0x680, "tile": 0x9C0, "npc": 0x9D4,
		"projectile": 0x9E0, "recipe": 0xA8C, "player": 0xAA0, "npcFrameCount": 0xC54}

	e, life := mono1462Entry, player["statLife"]
	require.Equal(t, life, e.Player.LifeInObject)
	require.Equal(t, PlayerFields{
		NameFromLife: player["name"] - life, InventoryFromLife: player["inventory"] - life,
		LifeMaxFromLife: player["statLifeMax"] - life, LifeMax2FromLife: player["statLifeMax2"] - life,
		ManaFromLife: player["statMana"] - life, ManaMaxFromLife: player["statManaMax"] - life,
		ManaMax2FromLife: player["statManaMax2"] - life,
		PositionFromLife: entity["position"] - life,
		BuffTypeFromLife: player["buffType"] - life, BuffTimeFromLife: player["buffTime"] - life,
		LifeInObject: life}, e.Player)
	require.Equal(t, player["bank"]-life, e.Selling.BankFromLife)
	require.Equal(t, map[string]int{"pickSpeed": player["pickSpeed"] - life,
		"blockRange": player["blockRange"] - life}, e.PlayerValues)

	require.Equal(t, ItemFields{Type: item["type"], Stack: item["stack"], UseTime: item["useTime"],
		UseAnim: item["useAnimation"], Pick: item["pick"], TileBoost: item["tileBoost"],
		Damage: item["damage"], Rare: item["rare"], Defense: item["defense"],
		BuffType: item["buffType"], Mana: item["mana"], Crit: item["crit"],
		Knockback: item["knockBack"], Scale: item["scale"], ShootSpeed: item["shootSpeed"],
		Shoot: item["shoot"], FishingPole: item["fishingPole"], Bait: item["bait"],
		Prefix: item["prefix"], AutoReuse: item["autoReuse"], Accessory: item["accessory"],
		Favorited: item["favorited"], Consumable: item["consumable"], Melee: item["melee"],
		Magic: item["magic"], Ranged: item["ranged"], Summon: item["summon"],
		CopyLo: 0x01C, CopyHi: 0x138}, e.Item)
	require.Equal(t, ContentFields{CreateTile: item["createTile"], HealLife: item["healLife"],
		HealMana: item["healMana"], HeadSlot: item["headSlot"], BodySlot: item["bodySlot"],
		LegSlot: item["legSlot"]}, e.Content)
	require.Equal(t, item["placeStyle"], e.Recipes.PlaceStyle)
	require.Equal(t, item["value"], e.Selling.ItemValue)

	require.Equal(t, NPCShape{Type: npc["type"], NetID: npc["netID"], LifeMax: npc["lifeMax"],
		Damage: npc["damage"], Defense: npc["defense"], Width: entity["width"], Height: entity["height"],
		Boss: npc["boss"], Town: npc["townNPC"], Active: npc["active"], Color: npc["color"],
		Size: 0x298, Resolver: "mono"}, e.NPC)
	require.Equal(t, entity["direction"]-life, e.Spawn.PlayerDirectionFromLife)
	// NPC's <generation>k__BackingField (u1), between setFrameSize and netUpdate.
	require.Equal(t, 0x0CB, e.Spawn.Generation)
	require.Equal(t, [][2]int{{0x02C, 0x044}, {0x07C, e.Spawn.Generation},
		{e.Spawn.Generation + 1, e.NPC.Size}}, e.Spawn.CopySpans)
	require.Zero(t, monoEntry.Spawn.Generation, "1.4.5.8 has no generation byte")

	// ContentSamples' statics (ItemsByType third) and corlib's Dictionary, from
	// cmd/monofields --dump, with the row layout read off the live table.
	require.Equal(t, SampleTable{ItemsSlot: 0x08, Entries: 0x0C, Count: 0x20,
		Row: 16, RowHash: 0, RowNext: 4, RowKey: 8, RowValue: 12}, e.Samples)
	require.False(t, clrEntry.Samples.Dictionary(), "the CLR's templates are not measured as a dictionary")

	require.Equal(t, MainBlock{MaxTiles: main["maxTilesX"], WorldName: main["worldName"],
		Tile: main["tile"], NPC: main["npc"], Projectile: main["projectile"], Recipe: main["recipe"],
		Player: main["player"], NPCFrameCount: main["npcFrameCount"]}, e.Main)
}

/*
The 1.4.6.2 entry writes only what has been checked against the live game, and
has no cheats until each is (spec 055, phases B and C).
*/
func TestThe1462EntryStartsReadOnly(t *testing.T) {
	e := mono1462Entry
	require.False(t, e.Writes)
	// Only the writes checked in play so far (spec 055, phase B).
	require.Equal(t, []Feature{WritePlayerStats, WriteItemFields, WriteBuffs, WriteItemTemplates,
		WriteFishingGear, WriteSelling, WriteProjectiles, WriteNPCSpawn,
		CheatFeature("mining"), CheatFeature("reach"), CheatFeature("max_minions"),
		CheatFeature("fast_place"), CheatFeature("pylons"),
		CheatFeature("spawn_rate"), CheatFeature("loot"), CheatFeature("pickup"),
		CheatFeature("tool_reach"), CheatFeature("smart_cursor"),
		CheatFeature("vanity_accs"), CheatFeature("inventory_accs"),
		CheatFeature("ore_extract"), CheatFeature("auto_use"),
		CheatFeature("teleport")}, e.WriteFeatures)
	// Its own injection set; none of its cheats is a write yet but those confirmed.
	require.Equal(t, "mono1462", e.Injections)
	for _, f := range []Feature{ReadPlayer, ReadInventory, ReadLocalPlayer, ReadTiles,
		ReadProjectiles, ReadContent, ReadRecipes} {
		require.True(t, e.CanRead(f), "cannot read %s", f)
	}
}

/*
The CLR statics numbers are the CLR table's own differences, and the array
lengths are what spec 052 phase 0 measured on the live game: the Main.player
array that held the live player had 256 slots, and the one block that also
reached an NPC[] and a Projectile[] reached 201 and 1001.
*/
func TestTheCLRStaticsAreTheTable(t *testing.T) {
	main, player := map[string]int{}, map[string]int{}
	for _, f := range CLRFields["Main"] {
		main[f.Name] = int(f.Offset)
	}
	for _, f := range CLRFields["Player"] {
		player[f.Name] = int(f.Offset)
	}
	s := clrEntry.Statics
	require.Equal(t, ByStatics, clrEntry.LocalPlayer)
	require.Equal(t, main["npc"]-main["player"], s.NPCFromPlayer)
	require.Equal(t, main["projectile"]-main["player"], s.ProjectileFromPlayer)
	require.Equal(t, player["active"], s.PlayerActive)
	require.Equal(t, player["statLife"], s.LifeInPlayer)
	require.Equal(t, [3]uint32{256, 201, 1001}, [3]uint32{s.PlayerLen, s.NPCLen, s.ProjectileLen})
	require.Equal(t, ByAnchor, monoEntry.LocalPlayer)
}

/*
The CLR projectile shape is the CLR table's own offsets, by name, and the mono
shape is the mono constants. The bite condition reads ai, localAI, active and
bobber, and the editor reads type and writes the other six, so each is checked
against the class it is declared on; the array holds 1001 projectiles under both.

The mono editor offsets are literals: cmd/monofields against 1.4.5.8, the
numbers internal/layout's Projectile constants have carried since.
*/
func TestTheCLRProjectileShapeIsTheTable(t *testing.T) {
	at := map[string]int{}
	for _, f := range CLRFields["Projectile"] {
		at[f.Name] = int(f.Offset)
	}
	clr := clrEntry.Projectiles
	require.Equal(t, at["ai"], clr.AIOff)
	require.Equal(t, at["localAI"], clr.LocalAIOff)
	require.Equal(t, at["active"], clr.ActiveOff)
	require.Equal(t, at["bobber"], clr.BobberOff)
	require.Equal(t, 1001, clr.Len)
	require.Equal(t, "clr", clr.Resolver)
	byGameName := map[string]int{
		"type": clr.TypeOff, "timeLeft": clr.TimeLeftOff, "penetrate": clr.PenetrateOff,
		"maxPenetrate": clr.MaxPenetrateOff, "extraUpdates": clr.ExtraUpdatesOff,
		"scale": clr.ScaleOff, "tileCollide": clr.TileCollideOff,
	}
	// Every ProjectileShape field: the four above, Len, Resolver and these.
	require.Len(t, byGameName, reflectFieldCount(ProjectileShape{})-6, "a ProjectileShape field is not checked here")
	for name, got := range byGameName {
		want, ok := at[name]
		require.True(t, ok, "Projectile.%s is not in the CLR table", name)
		require.Equal(t, want, got, "Projectile.%s", name)
	}

	mono := monoEntry.Projectiles
	require.Equal(t, ProjectileShape{AIOff: ProjectileAI, LocalAIOff: ProjectileLocalAI,
		ActiveOff: ProjectileActive, BobberOff: ProjectileBobber,
		Len: ProjectileArrayLen, Resolver: "mono",
		TypeOff: 0x094, TimeLeftOff: 0x0B4, PenetrateOff: 0x0D4, MaxPenetrateOff: 0x0DC,
		ExtraUpdatesOff: 0x104, ScaleOff: 0x08C, TileCollideOff: 0x100}, mono)
}

/*
The CLR item fields are the CLR table's, by name, and the mono ones are the
mono constants. Each struct field is mapped to the name the game declares it
under, and a field missing from the map fails rather than going unchecked.
*/
func TestTheCLRItemFieldsAreTheTable(t *testing.T) {
	at := map[string]int{}
	for _, f := range CLRFields["Item"] {
		at[f.Name] = int(f.Offset)
	}
	clr := clrEntry.Item
	byGameName := map[string]int{
		"type": clr.Type, "stack": clr.Stack, "useTime": clr.UseTime, "useAnimation": clr.UseAnim,
		"pick": clr.Pick, "tileBoost": clr.TileBoost, "damage": clr.Damage, "rare": clr.Rare,
		"defense": clr.Defense, "buffType": clr.BuffType, "mana": clr.Mana, "crit": clr.Crit,
		"knockBack": clr.Knockback, "scale": clr.Scale, "shootSpeed": clr.ShootSpeed,
		"shoot":       clr.Shoot,
		"fishingPole": clr.FishingPole, "bait": clr.Bait, "prefix": clr.Prefix,
		"autoReuse": clr.AutoReuse, "accessory": clr.Accessory, "favorited": clr.Favorited,
		"consumable": clr.Consumable, "melee": clr.Melee, "magic": clr.Magic,
		"ranged": clr.Ranged, "summon": clr.Summon,
	}
	// Every ItemFields field but the copy span, which is not a game field and has
	// its own test.
	require.Len(t, byGameName, reflectFieldCount(ItemFields{})-2, "an ItemFields field is not checked here")
	for name, got := range byGameName {
		want, ok := at[name]
		require.True(t, ok, "Item.%s is not in the CLR table", name)
		require.Equal(t, want, got, "Item.%s", name)
	}
	// The CLR selected-item offset is the `selected` word (struct+0x04) of the
	// inlined SelectedItemState, as a difference from statLife.
	player := map[string]int{}
	for _, f := range CLRFields["Player"] {
		player[f.Name] = int(f.Offset)
	}
	wantSel := (player["selectedItemState"] + 0x04) - player["statLife"]
	require.NotZero(t, wantSel)
	require.Equal(t, wantSel, clrEntry.Player.SelectedItemFromLife,
		"the CLR selected-item offset is the SelectedItemState `selected` word")
	require.Equal(t, SelectedItemOff, monoEntry.Player.SelectedItemFromLife)
	require.Equal(t, ItemType, monoEntry.Item.Type)
	require.Equal(t, ItemSummon, monoEntry.Item.Summon)
	require.Equal(t, 0xFC, monoEntry.Item.Shoot)
}

func reflectFieldCount(v any) int { return reflect.TypeOf(v).NumField() }

/*
The CLR life and mana offsets are the CLR table's differences from statLife, and
agree with the shape's statement of the caps' order.
*/
func TestTheCLRStatOffsetsAreTheTable(t *testing.T) {
	at := map[string]int{}
	for _, f := range CLRFields["Player"] {
		at[f.Name] = int(f.Offset)
	}
	p, life := clrEntry.Player, at["statLife"]
	require.Equal(t, at["statLifeMax"]-life, p.LifeMaxFromLife)
	require.Equal(t, at["statLifeMax2"]-life, p.LifeMax2FromLife)
	require.Equal(t, at["statMana"]-life, p.ManaFromLife)
	require.Equal(t, at["statManaMax"]-life, p.ManaMaxFromLife)
	require.Equal(t, at["statManaMax2"]-life, p.ManaMax2FromLife)
	for _, e := range []Entry{monoEntry, clrEntry} {
		require.Equal(t, e.Shapes.LifeMaxFirst, e.Player.LifeMaxFromLife < e.Player.LifeMax2FromLife,
			"%s: the shape and the offsets disagree about the caps' order", e.Name)
	}
}

/*
An entry whose write paths are landing one at a time may make the writes it
names and no other; one that may make every write makes them all; an
unsupported runtime none.

The entry in the middle of being ported is derived here: the CLR entry was that
entry until slice 28, and the next runtime will be.
*/
func TestWritesArePerFeature(t *testing.T) {
	porting := Derive(clrEntry, func(e *Entry) {
		e.Writes, e.WriteFeatures = false, []Feature{WritePlayerStats}
	})
	require.True(t, porting.CanWrite(WritePlayerStats))
	require.False(t, porting.CanWrite(WriteItemFields), "a write the entry does not name")
	require.False(t, porting.CanWrite(CheatFeature("mining")))

	for _, e := range []Entry{monoEntry, clrEntry} {
		require.True(t, e.CanWrite(WritePlayerStats), e.Name)
		require.True(t, e.CanWrite(WriteItemFields), e.Name)
		require.True(t, e.CanWrite(CheatFeature("mining")), e.Name)
	}

	// Naming a write is not enough under an entry Select may not choose.
	off := Derive(porting, func(e *Entry) { e.Enabled = false })
	require.False(t, off.CanWrite(WritePlayerStats))
	var none Entry
	require.False(t, none.CanWrite(WritePlayerStats))
}

/*
Each value-setting cheat's site stores to the very field its value is written
to, under every entry.

The original bytes at a site are the instruction the patch removes: mining's
`fstp dword [reg+disp32]` (D9 9x) and reach's `mov [reg+disp32]` (C7 87 or 89 96)
end in the field's object offset. That displacement, less statLife's object
offset, is the PlayerValues entry -- so a site and its value cannot drift onto
different fields. statLife's object offset is the CLR table's under the CLR, and
0x738 under mono (cmd/monofields, ce/README.md).
*/
func TestEachCheatSiteStoresToTheFieldItsValueSets(t *testing.T) {
	clrLife := 0
	for _, f := range CLRFields["Player"] {
		if f.Name == "statLife" {
			clrLife = int(f.Offset)
		}
	}
	lifeAt := map[string]int{monoEntry.Name: 0x738, clrEntry.Name: clrLife}
	fieldOf := map[string]string{"mining": "pickSpeed", "reach": "blockRange"}
	for _, e := range []Entry{monoEntry, clrEntry} {
		for cheat, field := range fieldOf {
			site, ok := e.Cheats[cheat]
			require.True(t, ok, "%s has no %s site", e.Name, cheat)
			disp := int(int32(binary.LittleEndian.Uint32(site.Orig[2:6]))) //nolint:gosec // a 4-byte displacement
			require.Equal(t, disp-lifeAt[e.Name], e.PlayerValues[field],
				"%s: %s stores to +%#x, and its value goes to %s", e.Name, cheat, disp, field)
		}
	}
}

// The CLR's cheat values are the CLR table's differences; mono's the constants.
func TestTheCheatValuesAreTheTables(t *testing.T) {
	at := map[string]int{}
	for _, f := range CLRFields["Player"] {
		at[f.Name] = int(f.Offset)
	}
	for _, field := range []string{"pickSpeed", "blockRange"} {
		require.Equal(t, at[field]-at["statLife"], clrEntry.PlayerValues[field], field)
	}
	require.Equal(t, map[string]int{"pickSpeed": PickSpeedOff, "blockRange": BlockRangeOff},
		monoEntry.PlayerValues)
}

// Every cheat site names an anchor its own entry declares.
func TestEverySiteNamesItsEntrysAnchor(t *testing.T) {
	for _, e := range Entries {
		for name, site := range e.Cheats {
			_, ok := e.Anchors[site.Anchor]
			require.True(t, ok, "%s: %s names anchor %q, which the entry does not declare",
				e.Name, name, site.Anchor)
			require.True(t, e.CanWrite(CheatFeature(name)), "%s: %s has a site the entry may not write", e.Name, name)
		}
	}
}

/*
The CLR NPC shape is the CLR table's own offsets, by name -- width and height
from Entity, where they are declared -- and the mono shape is the mono constants.
Size reaches the end of the furthest field read, color, which is four bytes.
*/
func TestTheCLRNPCShapeIsTheTable(t *testing.T) {
	at := map[string]int{}
	for _, class := range []string{"Entity", "NPC"} {
		for _, f := range CLRFields[class] {
			at[f.Name] = int(f.Offset)
		}
	}
	clr := clrEntry.NPC
	byGameName := map[string]int{
		"type": clr.Type, "netID": clr.NetID, "lifeMax": clr.LifeMax,
		"damage": clr.Damage, "defense": clr.Defense,
		"width": clr.Width, "height": clr.Height,
		"boss": clr.Boss, "townNPC": clr.Town, "active": clr.Active, "color": clr.Color,
	}
	// Every NPCShape field but Size and Resolver, which are not game fields.
	require.Len(t, byGameName, reflectFieldCount(NPCShape{})-2, "an NPCShape field is not checked here")
	for name, got := range byGameName {
		want, ok := at[name]
		require.True(t, ok, "%s is not in the CLR table", name)
		require.Equal(t, want, got, "NPC.%s", name)
	}
	require.Equal(t, at["color"]+4, clr.Size)
	require.Equal(t, "clr", clr.Resolver)

	require.Equal(t, NPCShape{Type: 0x140, NetID: 0x1E8, LifeMax: 0x170, Damage: 0x160,
		Defense: 0x164, Width: 0x034, Height: 0x038, Boss: 0x1CC, Town: 0x214,
		Active: 0x1CB, Color: 0x1A8, Size: 664, Resolver: "mono"}, monoEntry.NPC)
}

/*
The CLR sell fields are the CLR table's, by name: Item.value, Chest.item, and
Player.bank less statLife. The mono ones are the mono constants.
*/
func TestTheCLRSellFieldsAreTheTable(t *testing.T) {
	at := func(class, name string) int {
		for _, f := range CLRFields[class] {
			if f.Name == name {
				return int(f.Offset)
			}
		}
		t.Fatalf("%s.%s is not in the CLR table", class, name)
		return 0
	}
	require.Equal(t, SellFields{
		ItemValue:    at("Item", "value"),
		BankFromLife: at("Player", "bank") - at("Player", "statLife"),
		ChestItem:    at("Chest", "item"),
	}, clrEntry.Selling)
	require.Equal(t, SellFields{ItemValue: 0x124, BankFromLife: 0x0E0 - 0x738, ChestItem: 0x08},
		monoEntry.Selling)
}

/*
The two statics the CLR reaches from Main.player's slot beyond the arrays --
npcFrameCount and worldName -- are the CLR table's own differences. Mono reaches
both through its static block, so its numbers are zero.
*/
func TestTheCLRFrameCountAndWorldNameSlotsAreTheTable(t *testing.T) {
	main := map[string]int{}
	for _, f := range CLRFields["Main"] {
		main[f.Name] = int(f.Offset)
	}
	s := clrEntry.Statics
	require.Equal(t, main["npcFrameCount"]-main["player"], s.NPCFrameCountFromPlayer)
	require.Equal(t, main["worldName"]-main["player"], s.WorldNameFromPlayer)
	require.Zero(t, monoEntry.Statics.NPCFrameCountFromPlayer)
	require.Zero(t, monoEntry.Statics.WorldNameFromPlayer)
}

/*
The CLR recipe fields are the CLR table's, by name, and the three statics the
walk starts from are its differences from Main.player's slot -- two of them other
classes' statics, which is the measurement that one block holds a module's.
Mono's are the literals the walk has always read, and it reaches the statics
through its own block and the code that loads them, so those are zero.
*/
func TestTheCLRRecipeFieldsAreTheTable(t *testing.T) {
	at := func(class, name string) int {
		for _, f := range CLRFields[class] {
			if f.Name == name {
				return int(f.Offset)
			}
		}
		t.Fatalf("%s.%s is not in the CLR table", class, name)
		return 0
	}
	require.Equal(t, RecipeFields{
		CreateItem:   at("Recipe", "createItem"),
		RequiredItem: at("Recipe", "requiredItem"),
		RequiredTile: at("Recipe", "requiredTile"),
		PlaceStyle:   at("Item", "placeStyle"),
		TextValue:    at("Localization.LocalizedText", "_value"),
		Resolver:     "clr",
	}, clrEntry.Recipes)
	require.Equal(t, at("Item", "createTile"), clrEntry.Content.CreateTile)
	require.Equal(t, RecipeFields{CreateItem: 0x08, RequiredItem: 0x0C, RequiredTile: 0x1C,
		PlaceStyle: 0xA8, TextValue: 0x0C, Resolver: "mono"}, monoEntry.Recipes)

	player := at("Main", "player")
	s := clrEntry.Statics
	require.Equal(t, at("Main", "recipe")-player, s.RecipeFromPlayer)
	require.Equal(t, at("Map.MapHelper", "tileLookup")-player, s.TileLookupFromPlayer)
	require.Equal(t, at("Lang", "_mapLegendCache")-player, s.MapLegendFromPlayer)
	require.Equal(t, [3]int{-0x08, 0x85C, -0x7BC},
		[3]int{s.RecipeFromPlayer, s.TileLookupFromPlayer, s.MapLegendFromPlayer})
	m := monoEntry.Statics
	require.Zero(t, [3]int{m.RecipeFromPlayer, m.TileLookupFromPlayer, m.MapLegendFromPlayer})
}

/*
The CLR spawn fields are the CLR table's, by name: Entity's whoAmI and three of
its Vector2s in an NPC, and Entity.direction in the player, less statLife. The
mono ones are the literals spawning has always written through, with the facing
it read at 0x2C of the player (statLife is 0x738 there).
*/
func TestTheCLRSpawnFieldsAreTheTable(t *testing.T) {
	at := func(class, name string) int {
		for _, f := range CLRFields[class] {
			if f.Name == name {
				return int(f.Offset)
			}
		}
		t.Fatalf("%s.%s is not in the CLR table", class, name)
		return 0
	}
	clr := clrEntry.Spawn
	require.Equal(t, at("Entity", "whoAmI"), clr.WhoAmI)
	require.Equal(t, at("Entity", "position"), clr.Position)
	require.Equal(t, at("Entity", "velocity"), clr.Velocity)
	require.Equal(t, at("Entity", "oldPosition"), clr.OldPosition)
	require.Equal(t, at("Entity", "direction")-at("Player", "statLife"), clr.PlayerDirectionFromLife)
	// The player's position is the same Entity field, measured the same way.
	require.Equal(t, at("Entity", "position")-at("Player", "statLife"), clrEntry.Player.PositionFromLife)

	require.Equal(t, SpawnFields{WhoAmI: 0x08, Position: 0x0C, Velocity: 0x14, OldPosition: 0x1C,
		PlayerDirectionFromLife: 0x2C - 0x738,
		CopySpans:               [][2]int{{0x2C, 0x44}, {0x70, 0x298}}}, monoEntry.Spawn)
}

/*
The 1.4.6.2 cheats are the ones confirmed in play (spec 055, phase C), and each
ResetEffects site stores to the field its value is written to: the displacement
in its original bytes, less statLife, is the entry's PlayerValues for it.
*/
func TestThe1462CheatsAreTheConfirmedOnes(t *testing.T) {
	e := mono1462Entry
	names := []string{}
	for name := range e.Cheats {
		names = append(names, name)
	}
	require.ElementsMatch(t, []string{"mining", "reach", "max_minions", "fast_place", "pylons"}, names)
	fieldOf := map[string]string{"mining": "pickSpeed", "reach": "blockRange"}
	for cheat, field := range fieldOf {
		site, ok := e.Cheats[cheat]
		if !ok {
			continue
		}
		disp := int(int32(binary.LittleEndian.Uint32(site.Orig[2:6]))) //nolint:gosec // a 4-byte displacement
		require.Equal(t, disp-e.Player.LifeInObject, e.PlayerValues[field], "%s stores to +%#x", cheat, disp)
	}
	for _, a := range e.Anchors {
		require.Equal(t, []string{Build1462s27049944}, a.Verified)
	}
}
