/*
Package locate finds the player in a running game's memory.

No addresses are hardcoded. Terraria's objects live on the managed heap, which
moves, so the player is found by looking for what a player *looks like*: six
consecutive integers that could be a life and mana block, with a mono string a
fixed distance away that reads as a name. That pairing is what makes a scan of
about 1.6 GB return the player's own copies and little else.

This is the Go half of terrariabonker/locate.py (spec 051, step 3). Every rule in
it -- what counts as a plausible block, what counts as a name -- is compared with
the Python's answer over the same planted memory while both exist, because being
wrong here is not an error message: it is a write to an address that belongs to
something else.

Nothing in this package opens a process. It reads whatever Mem it is given,
which is a real one for the CLI and a planted buffer for a test.
*/
package locate

import (
	"encoding/binary"
	"time"
	"unicode/utf16"

	"github.com/ushineko/terrariabonker/internal/layout"
	"github.com/ushineko/terrariabonker/internal/proc"
)

// Mem is the memory a locator reads: which parts of it exist, and what is in
// them.
type Mem interface {
	// Regions is the writable, scannable memory.
	Regions() []proc.Region
	// Read is size bytes at addr, or nothing when they are not readable. A
	// short answer is ordinary: a region can end mid-read.
	Read(addr uint32, size int) []byte
}

/*
The life and mana block: six integers the game keeps together, starting two words
before statLife under both runtimes, statLifeMax (the permanent cap) first. Which
of the first two is which comes from the entry (layout.Shapes.LifeMaxFirst) --
the same answer for both runtimes as measured, kept on the entry so a runtime that
differs needs no change here -- and where the name is differs by runtime
(layout.PlayerFields).
*/
const (
	BlockLen   = 6
	blockStart = -8
)

/*
Locator finds players with one version-table entry's numbers.

The package-level FindPlayers, ReadBlock and ReadMonoString are this with the
mono entry: what every caller got before the table, unchanged.
*/
type Locator struct {
	nameFromLife     int
	lifeMaxFirst     bool
	strLen, strChars int
	arrLen, arrData  int
	localPlayer      layout.LocalPlayerBy
	statics          layout.MainStatics
	lifeInObject     int
	mainPlayerOff    int
}

// With is a Locator for an entry.
func With(e layout.Entry) Locator {
	return Locator{
		nameFromLife:  e.Player.NameFromLife,
		lifeMaxFirst:  e.Shapes.LifeMaxFirst,
		strLen:        e.Shapes.StringLenOff,
		strChars:      e.Shapes.StringCharsOff,
		arrLen:        e.Shapes.ArrLenOff,
		arrData:       e.Shapes.ArrDataOff,
		localPlayer:   e.LocalPlayer,
		statics:       e.Statics,
		lifeInObject:  e.Player.LifeInObject,
		mainPlayerOff: e.Main.Player,
	}
}

// mono is the Locator the package-level functions use.
var mono = With(layout.Mono())

// FindPlayers is the mono Locator's FindPlayers.
func FindPlayers(mem Mem) []Block { return mono.FindPlayers(mem) }

// ReadBlock is the mono Locator's ReadBlock.
func ReadBlock(mem Mem, lifeAddr uint32) (Block, bool) { return mono.ReadBlock(mem, lifeAddr) }

// ReadMonoString is the mono Locator's ReadString.
func ReadMonoString(mem Mem, ptr uint32) (string, bool) { return mono.ReadString(mem, ptr) }

// inGameOrder puts six raw words into the order ValidBlock and Block expect --
// statLifeMax2 first -- whichever order this runtime stores them in.
func (l Locator) inGameOrder(raw []int32) []int32 {
	if l.lifeMaxFirst {
		raw[0], raw[1] = raw[1], raw[0]
	}
	return raw
}

/*
BoostHeadroom is how far equipment and buffs may lift a cap above its permanent
value.

Generous on purpose: the number only has to keep random memory out. This used to
require the boosted cap to equal the permanent one, and it cost a real player --
with a mana accessory on (max 200, boosted 220, currently 220) the live player
failed validation, the scan fell back to an inert load-time snapshot, and every
write the trainer made landed on a copy the game ignores. The cheats silently
did nothing.
*/
const BoostHeadroom = 500

// Block is one matched player copy: where its statLife is, the six fields, and
// the name that confirmed it.
type Block struct {
	LifeAddr     uint32
	StatLifeMax2 int32
	StatLifeMax  int32
	StatLife     int32
	StatMana     int32
	StatManaMax  int32
	StatManaMax2 int32
	Name         string
}

// Fields is the block as the game keeps it, in storage order: statLifeMax,
// statLifeMax2, statLife, statMana, statManaMax, statManaMax2.
func (b Block) Fields() []int32 {
	return []int32{b.StatLifeMax, b.StatLifeMax2, b.StatLife,
		b.StatMana, b.StatManaMax, b.StatManaMax2}
}

/*
ValidBlock reports whether six integers look like a life and mana block.

The order is statLifeMax2, statLifeMax, statLife, statMana, statManaMax,
statManaMax2. The Max2 fields are the caps *after* equipment and buffs, so they
are at least their permanent counterparts rather than equal to them, and the
current value is bounded by the boosted cap rather than the permanent one.
*/
func ValidBlock(v []int32) bool {
	if len(v) < BlockLen {
		return false
	}
	lifeMax2, lifeMax, life, mana, manaMax, manaMax2 := v[0], v[1], v[2], v[3], v[4], v[5]
	// Life: crystals take the permanent cap to 400 in twenty steps, fruit to
	// 500 in five.
	return 100 <= lifeMax && lifeMax <= 500 && lifeMax%5 == 0 &&
		lifeMax <= lifeMax2 && lifeMax2 <= lifeMax+BoostHeadroom &&
		1 <= life && life <= lifeMax2 &&
		// Mana: crystals only, so the permanent cap is a multiple of 20 up to 400.
		20 <= manaMax && manaMax <= 400 && manaMax%20 == 0 &&
		manaMax <= manaMax2 && manaMax2 <= manaMax+BoostHeadroom &&
		0 <= mana && mana <= manaMax2
}

/*
ReadString decodes a 32-bit System.String with this runtime's shape, or reports
that it is not one.

Only a name-plausible length of printable ASCII is accepted, and that is what
makes this a validator rather than a coincidence sink: any four bytes of heap
can be read as a pointer, but very little of it points at something shaped like
a player's name.
*/
func (l Locator) ReadString(mem Mem, ptr uint32) (string, bool) {
	header := mem.Read(ptr, l.strChars)
	if len(header) < l.strChars {
		return "", false
	}
	length := int32(binary.LittleEndian.Uint32(header[l.strLen:])) //nolint:gosec // a signed field
	if length < 1 || length > 64 {
		return "", false
	}
	raw := mem.Read(ptr+uint32(l.strChars), int(length)*2) //nolint:gosec // a header size
	if len(raw) < int(length)*2 {
		return "", false
	}
	units := make([]uint16, length)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(raw[i*2:])
	}
	text := string(utf16.Decode(units))
	for _, r := range text {
		if r < 32 || r >= 127 {
			return "", false
		}
	}
	return text, true
}

/*
FindPlayers is every validated player copy in writable memory.

Typically the live one plus an inert load-time snapshot or two that share the
character's name. A caller that writes or freezes can act on all of them: the
snapshots ignore what is written to them.
*/
func (l Locator) FindPlayers(mem Mem) []Block {
	// The permanent life cap is the second word of the block under mono and the
	// first under the CLR; the prefilter reads whichever it is.
	capAt := 1
	if l.lifeMaxFirst {
		capAt = 0
	}
	var found []Block
	for _, region := range mem.Regions() {
		start := region.Start
		buf := mem.Read(start, region.Size())
		words := len(buf) / 4
		if words < BlockLen {
			continue
		}
		for i := 0; i+BlockLen <= words; i++ {
			// statLife sits at block index 2, so prefilter on the cap and the
			// current value before unpacking the rest: this loop runs over
			// every word of about 1.6 GB.
			lifeMax := word(buf, i+capAt)
			life := word(buf, i+2)
			// Life is bounded by the boosted cap, which is at most the permanent
			// one plus BoostHeadroom; ValidBlock applies the exact rule. Bounding
			// it by the permanent cap here dropped every buffed player.
			if lifeMax < 100 || lifeMax > 500 || life < 1 || life > lifeMax+BoostHeadroom {
				continue
			}
			fields := l.inGameOrder([]int32{
				word(buf, i), word(buf, i+1), life,
				word(buf, i+3), word(buf, i+4), word(buf, i+5),
			})
			if !ValidBlock(fields) {
				continue
			}
			lifeAddr := start + uint32(i+2)*4 //nolint:gosec // an offset inside a 32-bit region
			block, ok := l.blockAt(mem, lifeAddr, fields)
			if !ok {
				continue
			}
			found = append(found, block)
		}
	}
	return found
}

// word is the i'th little-endian int32 of a buffer.
func word(buf []byte, i int) int32 {
	return int32(binary.LittleEndian.Uint32(buf[i*4:])) //nolint:gosec // a signed field
}

/*
ReadBlock builds a validated Block from a statLife address, or reports that
there is not one there.

For a caller that already knows where a player is -- a cached address being
re-checked -- rather than one scanning for it.
*/
func (l Locator) ReadBlock(mem Mem, lifeAddr uint32) (Block, bool) {
	raw := mem.Read(uint32(int(lifeAddr)+blockStart), BlockLen*4) //nolint:gosec // a 32-bit address
	if len(raw) < BlockLen*4 {
		return Block{}, false
	}
	fields := make([]int32, BlockLen)
	for i := range fields {
		fields[i] = word(raw, i)
	}
	fields = l.inGameOrder(fields)
	if !ValidBlock(fields) {
		return Block{}, false
	}
	return l.blockAt(mem, lifeAddr, fields)
}

// blockAt names a validated block by reading the string its name pointer leads
// to. A block with no readable name is not a player.
func (l Locator) blockAt(mem Mem, lifeAddr uint32, fields []int32) (Block, bool) {
	ptr := mem.Read(uint32(int(lifeAddr)+l.nameFromLife), 4) //nolint:gosec // a 32-bit address
	if len(ptr) < 4 {
		return Block{}, false
	}
	name, ok := l.ReadString(mem, binary.LittleEndian.Uint32(ptr))
	if !ok {
		return Block{}, false
	}
	return Block{
		LifeAddr: lifeAddr, StatLifeMax2: fields[0], StatLifeMax: fields[1],
		StatLife: fields[2], StatMana: fields[3], StatManaMax: fields[4],
		StatManaMax2: fields[5], Name: name,
	}, true
}

/*
PickLive is a best-effort guess at which copy is the live player.

The fallback for when ResolveLocalPlayer cannot answer -- the pattern is gone
after a game update, or Main.player[myPlayer] is null part-way through a load.
It is a guess, and the comments below say why each step of it is unreliable;
prefer the resolver.

The live player has fields that tick, regeneration and buff and breath timers,
while a snapshot is frozen. So statLife is sampled over a short window and the
copy that moves wins. If nothing moves -- the game is paused, which it usually
is, or the player is idle at full life -- it falls back to the single copy whose
life is below its cap, and then gives up rather than picking one.

samples and gap are how the window is spent. A caller with no time to spare, and
a test, passes a gap of zero.
*/
func PickLive(mem Mem, players []Block, samples int, gap time.Duration) (Block, bool) {
	switch len(players) {
	case 0:
		return Block{}, false
	case 1:
		return players[0], true
	}
	moved := make([]bool, len(players))
	first := make([]int32, len(players))
	for round := range samples {
		for i, p := range players {
			v, _ := readI32(mem, p.LifeAddr)
			if round == 0 {
				first[i] = v
			} else if v != first[i] {
				moved[i] = true
			}
		}
		time.Sleep(gap)
	}
	if only, ok := theOne(players, moved); ok {
		return only, true
	}
	below := make([]bool, len(players))
	for i, p := range players {
		below[i] = p.StatLife < p.StatLifeMax2
	}
	return theOne(players, below)
}

// theOne is the single player the flags mark, and reports false when that is
// none of them or more than one of them. Two candidates is not a tie to break:
// writing to the wrong copy is silent.
func theOne(players []Block, mark []bool) (Block, bool) {
	var found Block
	seen := false
	for i, p := range players {
		if !mark[i] {
			continue
		}
		if seen {
			return Block{}, false
		}
		found, seen = p, true
	}
	return found, seen
}

// readI32 is one signed word, and whether it was readable.
func readI32(mem Mem, addr uint32) (int32, bool) {
	v, ok := readU32(mem, addr)
	return int32(v), ok //nolint:gosec // a word read as the signed field it is
}
