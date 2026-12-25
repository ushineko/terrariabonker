package service

import (
	"encoding/binary"

	"github.com/ushineko/terrariabonker/internal/layout"
)

/*
The game's pristine items, from its own sample table (spec 055).

Terraria builds Terraria.ID.ContentSamples.ItemsByType when it starts: a
Dictionary<int, Item> with one item per type, made by SetDefaults and not
touched after. It is what an item template has to be.

Finding a template by scanning the heap for the first item object of a type is
not: the game clones an item every time it is hovered for its tooltip, so after
an item is edited and hovered the heap holds hundreds of edited copies, some
below the real sample, and the garbage collector moves them about. On 1.4.6.2
that put an edited sword's numbers back as its "pristine" stats.

The sample table is reached through ContentSamples' static slot, which the
runtime keeps in memory the collector does not move, so only the slot is kept
between calls; the dictionary and its items are read fresh each time.
*/

// sampleMin is the fewest entries the item sample table can have: the game has
// over five thousand item types, and nothing else in the heap is a dictionary
// whose first rows are 0, 1 and 2 mapped to items.
const sampleMin = 4000

// sampleMax bounds a plausible entries array, so a stray word is not taken for
// one with millions of rows.
const sampleMax = 1 << 16

/*
sampleSlot is where ContentSamples.ItemsByType's static is, found once.

The table gives itself away by its first rows -- keys 0, 1 and 2, each its own
hash code with no chain, each mapped to an item object -- and the slot by the
static before it in the same block, NpcsByNetId, being a dictionary too.
*/
func (s *Service) sampleSlot(e layout.Entry, vt uint32) (uint32, bool) {
	if s.haveSamples {
		return s.samplesAt, true
	}
	t := e.Samples
	arr, ok := s.findSampleEntries(e, vt)
	if !ok {
		return 0, false
	}
	for _, dict := range s.wordsPointingAt(arr, t.Entries) {
		n, ok := s.Mem.ReadI32(dict + uint32(t.Count)) //nolint:gosec // a field offset
		if !ok || n < sampleMin {
			continue
		}
		for _, slot := range s.wordsPointingAt(dict, 0) {
			if slot < uint32(t.ItemsSlot) { //nolint:gosec // a small field offset
				continue
			}
			if s.isDictionary(e, slot-uint32(t.ItemsSlot)) { //nolint:gosec // the block's first static
				s.samplesAt, s.haveSamples = slot, true
				return slot, true
			}
		}
	}
	return 0, false
}

// findSampleEntries is the entries array whose first three rows are the item
// sample table's.
func (s *Service) findSampleEntries(e layout.Entry, vt uint32) (uint32, bool) {
	t, lenOff, data := e.Samples, e.Shapes.ArrLenOff, e.Shapes.ArrDataOff
	for _, region := range s.Mem.Regions() {
		buf := s.Mem.Read(region.Start, region.Size())
		for off := 0; off+data+3*t.Row <= len(buf); off += 4 {
			n := binary.LittleEndian.Uint32(buf[off+lenOff:])
			if n < sampleMin || n > sampleMax {
				continue
			}
			if s.firstRowsAreSamples(buf[off+data:], t, vt) {
				return region.Start + uint32(off), true //nolint:gosec // an offset in a 32-bit region
			}
		}
	}
	return 0, false
}

// firstRowsAreSamples is whether rows 0..2 hold keys 0..2, each its own hash with
// no chain, each mapped to an item object.
func (s *Service) firstRowsAreSamples(rows []byte, t layout.SampleTable, vt uint32) bool {
	for k := range 3 {
		row := rows[k*t.Row:]
		key := binary.LittleEndian.Uint32(row[t.RowKey:])
		if key != uint32(k) || binary.LittleEndian.Uint32(row[t.RowHash:]) != key || //nolint:gosec // a small key
			binary.LittleEndian.Uint32(row[t.RowNext:]) != 0xFFFFFFFF {
			return false
		}
	}
	for k := range 3 {
		value := binary.LittleEndian.Uint32(rows[k*t.Row+t.RowValue:])
		if got, ok := s.Mem.ReadU32(value); !ok || got != vt {
			return false
		}
	}
	return true
}

// wordsPointingAt is every address whose word at off holds target.
func (s *Service) wordsPointingAt(target uint32, off int) []uint32 {
	var out []uint32
	for _, region := range s.Mem.Regions() {
		buf := s.Mem.Read(region.Start, region.Size())
		for i := off; i+4 <= len(buf); i += 4 {
			if binary.LittleEndian.Uint32(buf[i:]) == target {
				out = append(out, region.Start+uint32(i-off)) //nolint:gosec // an offset in a 32-bit region
			}
		}
	}
	return out
}

// isDictionary is whether the word at slot points at something shaped like one:
// an entries array of a plausible length, and a count that fits in it.
func (s *Service) isDictionary(e layout.Entry, slot uint32) bool {
	t := e.Samples
	dict, ok := s.Mem.ReadU32(slot)
	if !ok || dict == 0 {
		return false
	}
	arr, ok := s.Mem.ReadU32(dict + uint32(t.Entries)) //nolint:gosec // a field offset
	if !ok || arr == 0 {
		return false
	}
	n, ok := s.Mem.ReadU32(arr + uint32(e.Shapes.ArrLenOff)) //nolint:gosec // a header offset
	count, okCount := s.Mem.ReadI32(dict + uint32(t.Count))  //nolint:gosec // a field offset
	return ok && okCount && n > 0 && n <= sampleMax && count > 0 && uint32(count) <= n
}

/*
sampleItem is the game's pristine item of a type, read through the static slot
now: the dictionary and the item may have moved since the last call.

The row for a type is normally its own index, the table having been filled in
order; when it is not, the rows are searched. A row whose value is not an item
object is no answer.
*/
func (s *Service) sampleItem(e layout.Entry, itemType int32) (uint32, bool) {
	vt, ok := s.ItemVTable()
	if !ok || itemType <= 0 {
		return 0, false
	}
	slot, ok := s.sampleSlot(e, vt)
	if !ok {
		return 0, false
	}
	t := e.Samples
	dict, ok := s.Mem.ReadU32(slot)
	if !ok {
		return 0, false
	}
	arr, ok := s.Mem.ReadU32(dict + uint32(t.Entries)) //nolint:gosec // a field offset
	if !ok {
		return 0, false
	}
	count, ok := s.Mem.ReadI32(dict + uint32(t.Count)) //nolint:gosec // a field offset
	if !ok || count <= 0 || count > sampleMax {
		return 0, false
	}
	rows := s.Mem.Read(arr+uint32(e.Shapes.ArrDataOff), int(count)*t.Row) //nolint:gosec // a header offset
	if len(rows) != int(count)*t.Row {
		return 0, false
	}
	keyAt := func(i int) int32 { return int32(binary.LittleEndian.Uint32(rows[i*t.Row+t.RowKey:])) } //nolint:gosec // a key, as its bits
	row := -1
	if int(itemType) < int(count) && keyAt(int(itemType)) == itemType {
		row = int(itemType)
	} else {
		for i := range int(count) {
			if keyAt(i) == itemType {
				row = i
				break
			}
		}
	}
	if row < 0 {
		return 0, false
	}
	item := binary.LittleEndian.Uint32(rows[row*t.Row+t.RowValue:])
	if got, ok := s.Mem.ReadU32(item); !ok || got != vt {
		return 0, false
	}
	return item, true
}
