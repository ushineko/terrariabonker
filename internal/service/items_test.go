package service_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ushineko/terrariabonker/internal/layout"
	"github.com/ushineko/terrariabonker/internal/service"
)

/*
Changing what is in a slot, which is the operation that can destroy something.

An item is not its type: setting the type alone gives a name with nothing behind
it, because the stats are assigned when the game builds the item. So a change of
item copies the block out of the game's own pristine template -- and getting that
wrong writes a template over a real item.

Two guards here exist because each failed once. The slot is read from the *live*
copy, not the first one found, because a snapshot holds whatever was in it when
it was taken. And the caller says what it believed the slot held, so an item the
game moved in the meantime is refused rather than overwritten.
*/

// The template the fixture plants, and the item it is a template for.
const (
	templateType = 757
	templateAt   = base + 0x28000
)

// plantTemplate puts a pristine template for one item type in the heap, behind
// the same vtable the player's own items carry.
func plantTemplateInto(mem *execMem) {
	// Behind the same vtable the player's own items carry, because that is what
	// the search recognises an item object by.
	mem.PokeBytes(templateAt, u32(itemVTable))
	mem.PokeI32(templateAt+uint32(layoutItemType), templateType)
	mem.PokeI32(templateAt+uint32(layoutItemDamage), 40)
	mem.PokeI32(templateAt+uint32(layoutItemUseTime), 24)
	mem.PokeI32(templateAt+uint32(layoutItemUseAnim), 24)
	mem.PokeI32(templateAt+uint32(layoutItemRare), 8)
	mem.WriteF32(templateAt+uint32(layoutItemKnockback), 6.5)
	mem.WriteF32(templateAt+uint32(layoutItemScale), 1.0)
	/*
		And the three equipment slots, which a template holds as -1.

		Zero is a real slot -- the first helmet -- so a template left zeroed
		reads as armour whatever else is on it, and the catalog files every
		weapon in the game under "Armor".
	*/
	for _, field := range []string{"ITEM_HEAD_SLOT", "ITEM_BODY_SLOT", "ITEM_LEG_SLOT"} {
		mem.PokeI32(templateAt+uint32(layout.Offsets[field]), -1) //nolint:gosec // an offset
	}

	/*
		And templates for what the fishing kit hands out.

		Without them a given rod or bait is a bare type with none of the fields
		that make it one -- so the kit would hand out something the gear sweep
		does not recognise, and hand out another every time it was asked.
	*/
	plantKitTemplate(mem, kitRodAt, service.KitRod, "ITEM_FISHING_POLE", 50)
	plantKitTemplate(mem, kitBaitAt, service.KitBait, "ITEM_BAIT", 35)

	// And the game's sample table holding all three, which is where a mono
	// entry takes templates from (spec 055).
	// Type 9, which the expectation tests change a slot to, gets the bare
	// minimum of a sample.
	mem.PokeBytes(samplesNineAt, u32(itemVTable))
	mem.PokeI32(samplesNineAt+uint32(layoutItemType), 9)
	plantSampleTable(mem, map[int32]uint32{
		templateType: templateAt, service.KitRod: kitRodAt, service.KitBait: kitBaitAt,
		9: samplesNineAt,
	})
}

// Where the planted sample table goes: ContentSamples' static block, the two
// dictionaries in it, their entries arrays, and the items for keys 0..2.
const (
	samplesStaticAt = base + 0xD8000
	samplesDictAt   = base + 0xD8100
	samplesNPCAt    = base + 0xD8200
	samplesNPCArrAt = base + 0xD8300
	samplesFirstAt  = base + 0xD8400 // three items, 0x200 apart
	samplesNineAt   = base + 0xD8A00
	samplesArrAt    = base + 0xD9000
	samplesRows     = 4400
)

/*
plantSampleTable is Terraria.ID.ContentSamples as the game builds it: a static
block whose first slot is NpcsByNetId and whose third is ItemsByType, a
Dictionary<int, Item> filled in order with one item per type, each row {hash,
next, key, value}. Types not given have rows with no item behind them.
*/
func plantSampleTable(mem *execMem, items map[int32]uint32) {
	plantSampleTableAt(mem, samplesDictAt, samplesArrAt, items)
	mem.PokeBytes(samplesStaticAt, u32(samplesNPCAt))
	mem.PokeBytes(samplesStaticAt+0x08, u32(samplesDictAt))
	mem.PokeBytes(samplesNPCAt+0x0C, u32(samplesNPCArrAt))
	mem.PokeI32(samplesNPCAt+0x20, 3)
	mem.PokeI32(samplesNPCArrAt+layout.ArrLenOff, 3)
}

// plantSampleTableAt writes a dictionary at dict with its entries array at arr,
// so a test can move the table as the garbage collector does.
func plantSampleTableAt(mem *execMem, dict, arr uint32, items map[int32]uint32) {
	mem.PokeBytes(dict+0x0C, u32(arr))
	mem.PokeI32(dict+0x20, samplesRows)
	mem.PokeI32(arr+layout.ArrLenOff, samplesRows)
	for k := range uint32(samplesRows) {
		row := arr + layout.ArrDataOff + k*16
		mem.PokeBytes(row, u32(k))
		mem.PokeBytes(row+4, u32(0xFFFFFFFF))
		mem.PokeBytes(row+8, u32(k))
		at := items[int32(k)] //nolint:gosec // a planted key
		if k < 3 {
			at = samplesFirstAt + k*0x200
			mem.PokeBytes(at, u32(itemVTable))
			// Type 0 keeps them out of the catalog, which lists types above it.
		}
		mem.PokeBytes(row+12, u32(at))
	}
}

// Where the kit's own templates go.
const (
	kitRodAt  = base + 0x2A000
	kitBaitAt = base + 0x2C000
)

// plantKitTemplate is a template for one of the kit's items, with the byte that
// makes it what it is.
func plantKitTemplate(mem *execMem, at uint32, itemType int32, field string, power byte) {
	mem.PokeBytes(at, u32(itemVTable))
	mem.PokeI32(at+uint32(layoutItemType), itemType)
	mem.PokeBytes(at+uint32(layout.Offsets[field]), []byte{power}) //nolint:gosec // an offset
}

/*
An item that changed under the caller is refused, not overwritten.

The caller states what it believed the slot held. If the game moved items since
they looked, writing would template their stale item over whatever is really
there and destroy it.
*/
func TestASlotThatChangedIsRefused(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)
	svc := service.New(mem, -1)
	before := mem.Hex()

	// Slot 1 holds a potion in the fixture, not the staff the caller believes.
	stale := int32(templateType)
	err := svc.SetItem(1, 9, service.ItemEdit{ExpectType: &stale})
	require.Error(t, err, "a stale edit was written")
	require.Contains(t, err.Error(), "changed in-game")
	sameMemory(t, before, mem.Hex(), "something was written anyway")

	// Told what is really there, it goes ahead.
	planted := int32(188)
	require.NoError(t, svc.SetItem(1, 9, service.ItemEdit{ExpectType: &planted}),
		"a correct expectation was refused")
	require.NotEqual(t, before, mem.Hex(), "nothing was written")
}

/*
The slot the caller is checked against is the live copy's.

The copies are not identical: a snapshot holds whatever was in the slot when it
was taken. Checking against the wrong one is how editing a hotbar slot came to be
refused for holding one torch while the game and the grid both showed another.
*/
func TestTheExpectationIsCheckedAgainstTheLiveCopy(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)
	svc := service.New(mem, -1)

	// The inert snapshot found first holds an axe in slot 1; the live player
	// holds a potion.
	live := int32(188)
	require.NoError(t, svc.SetItem(1, 9, service.ItemEdit{ExpectType: &live}),
		"the live copy's item was not what the expectation was checked against")

	snapshot := int32(3506)
	err := svc.SetItem(1, 9, service.ItemEdit{ExpectType: &snapshot})
	require.Error(t, err, "the snapshot's item was accepted as the live one")
}

/*
Which slot is free is read from the live copy.

A snapshot shows whatever was there when it was taken, so trusting it can pick a
slot that is empty in the snapshot and occupied in the game -- and the give lands
on top of a real item and destroys it.
*/
func TestGiveUsesTheLiveCopysFreeSlot(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)

	slot, err := service.New(mem, -1).GiveItem(templateType, 1)
	require.NoError(t, err)

	// Whatever slot it chose has to be one the *live* player had empty.
	live, err := service.New(mem, -1).Inventory()
	require.NoError(t, err)
	for _, s := range live {
		if s.Slot == slot {
			require.Equal(t, int32(templateType), s.Type,
				"the item did not land where the live copy had room")
		}
	}
	require.Less(t, slot, service.GiveSlots, "the item landed outside the main grid")
}

/*
Applying the same modifier twice gives the same item.

The bonuses are scaled from the template, so a re-apply cannot compound. Scaling
the item's current values instead would drift a little further every time -- and
the window re-applies on every edit.
*/
func TestAModifierDoesNotCompound(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)
	svc := service.New(mem, -1)
	godly := int32(59)

	require.NoError(t, svc.SetItem(1, templateType, service.ItemEdit{Prefix: &godly}))
	once := mem.Hex()

	require.NoError(t, svc.SetItem(1, templateType, service.ItemEdit{Prefix: &godly}))
	sameMemory(t, once, mem.Hex(), "applying the same modifier twice changed the item again")
}

/*
A field the caller typed wins over the one the modifier computed.

The modifier goes on first and the explicit edits after, so somebody who asks for
a Godly weapon doing 500 damage gets 500 rather than whatever Godly worked out.
*/
func TestATypedFieldWinsOverTheModifier(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)
	godly, damage := int32(59), int32(500)

	require.NoError(t, service.New(mem, -1).SetItem(1, templateType,
		service.ItemEdit{Prefix: &godly, Damage: &damage}))

	inv, err := service.New(mem, -1).Inventory()
	require.NoError(t, err)
	for _, slot := range inv {
		if slot.Slot == 1 {
			require.Equal(t, int32(500), slot.Damage,
				"the modifier's damage won over the one that was asked for")
			require.Equal(t, int32(59), slot.Prefix, "the modifier was not applied")
		}
	}
}

/*
A swing animation given alone is written, and the use time left as it was.

It used to be dropped unless a use time came with it, so `set-item --use-anim`
reported success and changed nothing (found on 1.4.6.2, 2026-12-24).
*/
func TestASwingAloneIsWritten(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)
	svc := service.New(mem, -1)
	slot := func() service.ItemSlot {
		inv, err := svc.Inventory()
		require.NoError(t, err)
		for _, s := range inv {
			if s.Slot == 1 {
				return s
			}
		}
		t.Fatal("slot 1 is not in the inventory")
		return service.ItemSlot{}
	}
	before := slot()

	anim := before.UseAnim + 17
	require.NoError(t, svc.SetItem(1, before.Type, service.ItemEdit{UseAnim: &anim}))
	after := slot()
	require.Equal(t, anim, after.UseAnim, "the swing was not written")
	require.Equal(t, before.UseTime, after.UseTime, "the use time moved with it")

	// A use time alone still brings the swing along.
	useTime := before.UseTime + 3
	require.NoError(t, svc.SetItem(1, before.Type, service.ItemEdit{UseTime: &useTime}))
	after = slot()
	require.Equal(t, useTime, after.UseTime)
	require.Equal(t, useTime, after.UseAnim)
}
