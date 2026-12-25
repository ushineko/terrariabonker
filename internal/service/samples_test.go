package service_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ushineko/terrariabonker/internal/layout"
	"github.com/ushineko/terrariabonker/internal/service"
)

/*
Templates come from the game's own sample table, not from the first item of a
type in the heap (spec 055).

The game clones an item every time it is hovered, so an edited item that has
been looked at leaves edited copies all over the heap, some below the real
sample. On 1.4.6.2 taking the first one put an edited sword's numbers back as
its pristine stats.
*/

// Where the fixtures here put the item's edited copies and a moved table.
const (
	decoyAt      = base + 0x6000 // below every planted template, between the player objects
	movedDictAt  = base + 0xD8E00
	movedArrAt   = base + 0xF0000 - samplesRows*16 - 0x100
	movedTmplAt  = base + 0xD8C00
	pristineDmg  = 40 // what plantTemplateInto gives the template
	decoyDamage  = 99
	movedDamage  = 41
	editedSlot   = 1
	unknownPrefx = 0
)

// plantDecoy is an edited copy of the template's type, lower in memory than the
// sample, as the game's tooltip clones are.
func plantDecoy(mem *execMem) {
	mem.PokeBytes(decoyAt, u32(itemVTable))
	mem.PokeI32(decoyAt+uint32(layoutItemType), templateType)
	mem.PokeI32(decoyAt+uint32(layoutItemDamage), decoyDamage)
	mem.PokeI32(decoyAt+uint32(layoutItemUseTime), 7)
}

func damageIn(t *testing.T, svc *service.Service, slot int) int32 {
	t.Helper()
	inv, err := svc.Inventory()
	require.NoError(t, err)
	for _, s := range inv {
		if s.Slot == slot {
			return s.Damage
		}
	}
	t.Fatalf("slot %d is not in the inventory", slot)
	return 0
}

func TestTemplatesComeFromTheSampleTableNotTheFirstCopy(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)
	plantDecoy(mem)
	svc := service.New(mem, -1)

	given, err := svc.GiveItem(templateType, 1)
	require.NoError(t, err)
	require.EqualValues(t, pristineDmg, damageIn(t, svc, given), "give copied an edited copy")

	require.NoError(t, svc.SetItem(editedSlot, templateType, service.ItemEdit{}))
	require.EqualValues(t, pristineDmg, damageIn(t, svc, editedSlot), "a type change copied an edited copy")

	// A modifier cleared from an edited item puts the sample's numbers back.
	damage, none := int32(decoyDamage), int32(unknownPrefx)
	require.NoError(t, svc.SetItem(editedSlot, templateType, service.ItemEdit{Damage: &damage}))
	require.NoError(t, svc.SetItem(editedSlot, templateType, service.ItemEdit{Prefix: &none}))
	require.EqualValues(t, pristineDmg, damageIn(t, svc, editedSlot), "the modifier's base was an edited copy")
}

/*
The table is followed through its static slot every time, so a dictionary the
garbage collector moved is found where it is now, not where it was.
*/
func TestAMovedSampleTableIsFollowed(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)
	svc := service.New(mem, -1)

	first, err := svc.GiveItem(templateType, 1)
	require.NoError(t, err, "the table was not found the first time")
	require.EqualValues(t, pristineDmg, damageIn(t, svc, first))
	require.NoError(t, svc.SetItem(first, 0, service.ItemEdit{}), "the slot was not cleared")

	// Moved: a new dictionary and entries array, and the sample with it. The old
	// ones are left behind with the old sample in them, as a moved object's
	// former place is until it is reused.
	mem.PokeBytes(movedTmplAt, u32(itemVTable))
	mem.PokeI32(movedTmplAt+uint32(layoutItemType), templateType)
	mem.PokeI32(movedTmplAt+uint32(layoutItemDamage), movedDamage)
	plantSampleTableAt(mem, movedDictAt, movedArrAt, map[int32]uint32{templateType: movedTmplAt})
	mem.PokeBytes(samplesStaticAt+0x08, u32(movedDictAt))

	given, err := svc.GiveItem(templateType, 1)
	require.NoError(t, err)
	require.EqualValues(t, movedDamage, damageIn(t, svc, given), "the table was read where it used to be")
}

// With no sample table to be found, a new item is refused rather than taken
// from a heap scan or put down as a bare type.
func TestNoSampleTableIsARefusal(t *testing.T) {
	mem := plant()
	plantTemplateInto(mem)
	mem.PokeBytes(samplesStaticAt+0x08, make([]byte, 4))
	mem.PokeI32(samplesArrAt+layout.ArrLenOff, 0)
	svc := service.New(mem, -1)
	before := mem.Hex()

	_, err := svc.GiveItem(templateType, 1)
	require.Error(t, err)
	require.Contains(t, err.Error(), "could not be read")
	err = svc.SetItem(editedSlot, templateType, service.ItemEdit{})
	require.Error(t, err)
	sameMemory(t, before, mem.Hex(), "something was written anyway")
}
