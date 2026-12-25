package service_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ushineko/terrariabonker/internal/builds"
	"github.com/ushineko/terrariabonker/internal/layout"
	"github.com/ushineko/terrariabonker/internal/memtest"
	"github.com/ushineko/terrariabonker/internal/patch"
	"github.com/ushineko/terrariabonker/internal/profile"
	"github.com/ushineko/terrariabonker/internal/service"
	"github.com/ushineko/terrariabonker/internal/version"
)

/*
The build gate, and putting a saved configuration back into a fresh game.

These are the answers the panel gives after a game update, so being wrong is
loud in one direction and silent in the other: refusing a build that works
annoys, while accepting one whose offsets have moved writes numbers into the
wrong fields of a live save.
*/

// gateFixture is a game with a version, an anchor for one cheat, and a home to
// keep the records in.
func gateFixture(t *testing.T) (string, *execMem, *service.Service) {
	t.Helper()
	home := atHome(t)
	mem := plant()
	plantVersionInto(mem, version.KnownVersion)
	plantExtractorInto(mem)
	return home, mem, service.New(mem, -1)
}

/*
A game whose statics never change is a paused game.

Read from Main's statics rather than from the player: a player standing still
changes nothing, and reading them cost a wrong diagnosis once.
*/
func TestAPausedGameIsNotAdvancing(t *testing.T) {
	mem := plant()
	plantWorldInto(mem, "Nakama's World")
	require.False(t, service.New(mem, -1).FramesAdvancing(time.Millisecond),
		"a game that changed nothing was reported as running")
}

// And one whose statics move is simulating.
func TestARunningGameIsAdvancing(t *testing.T) {
	mem := plant()
	plantWorldInto(mem, "Nakama's World")
	ticking := &tickingMem{execMem: mem}

	require.True(t, service.New(ticking, -1).FramesAdvancing(time.Millisecond),
		"a game whose statics moved was reported as paused")
}

/*
tickingMem is a game whose statics change between reads, which is what a running
frame looks like from outside.
*/
type tickingMem struct {
	*execMem
	tick byte
}

func (m *tickingMem) Read(addr uint32, size int) []byte {
	if addr == staticAt {
		m.tick++
		m.PokeBytes(staticAt+0x300, []byte{m.tick})
	}
	return m.execMem.Read(addr, size)
}

/*
The runtime the game is running under is recorded with the decision.

The patches match code that runtime's JIT emitted, so a decision made under one
says nothing about another even for the same game build. Answered by the test
because which runtime is mapped is a fact about this machine, and on a
developer's box the answer is always none.
*/
func TestTheDecisionRecordsTheRuntime(t *testing.T) {
	home, mem, svc := gateFixture(t)
	service.WatchRuntime(t, "wine-mono-11.2.0")

	_, err := svc.AcceptBuild(builds.Accepted, nil)
	require.NoError(t, err)

	raw, err := os.ReadFile(filepath.Join(memtest.ConfigUnder(home),
		"accepted-builds.json"))
	require.NoError(t, err)
	require.Contains(t, string(raw), "wine-mono-11.2.0",
		"the decision does not say which runtime it was made under")

	require.Equal(t, "wine-mono-11.2.0", svc.BuildCheck(patch.NewPatcher(mem, -1)).Runtime,
		"the check does not report the runtime it is looking at")
}

/*
The arena is allocated opportunistically, and only while the game is running.

Enabling a cheat from the panel unfocuses the game, which pauses it, which stops
the frames the allocation needs -- so waiting until the user asks is waiting for
a moment that does not come.
*/
func TestTheArenaIsNotAllocatedWhilePaused(t *testing.T) {
	mem := plant()
	plantWorldInto(mem, "Nakama's World")
	p := patchFor(t, mem)

	started := time.Now()
	require.False(t, service.New(mem, -1).EnsureArena(p),
		"an arena was allocated in a game running no frames")
	/*
		And it gave up at once rather than waiting out the springboard.

		This runs on a poll while the panel is open, so a paused game must cost
		one look at the statics -- not three seconds of waiting for frames that
		are not coming.
	*/
	require.Less(t, time.Since(started), time.Second,
		"a paused game was waited on rather than skipped")
}

// An arena that is already there needs no frames at all.
func TestAnArenaAlreadyThereIsEnough(t *testing.T) {
	mem := plant()
	plantWorldInto(mem, "Nakama's World")
	mem.PokeBytes(arenaAt+patch.ArenaMagicOff, patch.ArenaMagic)
	atHome(t)
	p := patch.NewPatcher(&arenaMem{execMem: mem}, -1)

	require.True(t, service.New(mem, -1).EnsureArena(p),
		"an arena that was already there was not recognised")
}

/*
An edit for an item nobody is carrying is ordinary, not a failure.

The player sold the sword. Reporting that as something going wrong would put a
warning on the screen every launch for as long as the edit is remembered.
*/
func TestRestoringAnEditForAnAbsentItem(t *testing.T) {
	atHome(t)
	mem := plant()
	svc := service.New(mem, -1)
	_, err := svc.RecordItemEdit(4242, map[string]float64{"damage": 77})
	require.NoError(t, err)

	got, err := svc.Restore(patch.NewPatcher(mem, -1))
	require.NoError(t, err)
	require.Equal(t, []int32{4242}, got.Absent, "an absent item was not reported as absent")
	require.Empty(t, got.Items, "something was written for an item nobody has")
	require.Empty(t, got.Skipped, "an absent item was reported as a failure")
}

// A cheat this version of the program has never heard of is skipped, not
// retried forever.
func TestRestoringAnUnknownCheat(t *testing.T) {
	atHome(t)
	mem := plant()
	require.NoError(t, profile.SetCheat("not_a_cheat_at_all", true, nil))

	got, err := service.New(mem, -1).Restore(patch.NewPatcher(mem, -1))
	require.NoError(t, err)
	require.Empty(t, got.Pending, "a name that is not a patch was queued for a retry")
	require.Empty(t, got.Cheats, "a name that is not a patch was applied")
	require.Equal(t, []string{"cheat:not_a_cheat_at_all"}, got.Skipped,
		"a cheat this version has never heard of went unreported")
}

/*
A cheat whose anchor is not there yet is pending rather than skipped.

The method may not be JIT-compiled at the moment the game starts, so the restore
runs again -- and reporting it as skipped would stop it ever being retried.
*/
func TestRestoringACheatThatCannotBeAppliedYet(t *testing.T) {
	atHome(t)
	mem := plant()
	require.NoError(t, profile.SetCheat("mining", true, nil))

	got, err := service.New(mem, -1).Restore(patch.NewPatcher(mem, -1))
	require.NoError(t, err)
	require.Equal(t, []string{"mining"}, got.Pending,
		"a cheat whose anchor is not there was not queued for a retry")
	require.Empty(t, got.Skipped, "it was written off instead")
}

/*
asGoShaped brings the Python's answer into the shape this side writes, in the
two ways they differ without disagreeing.

An absent string is None on that side and "" on this one, and the two spell the
same sentence with different punctuation -- the Python uses an em dash and
single quotes, this package writes ASCII. Neither is a difference of fact, and
normalising them is what lets the *reason* be compared at all: dropping it would
leave the one field a reader acts on unchecked.
*/
func asGoShaped(v any) any {
	switch value := v.(type) {
	case nil:
		return ""
	case string:
		return strings.NewReplacer("\u2014", "--", "'", `"`).Replace(value)
	case map[string]any:
		out := make(map[string]any, len(value))
		for k, inner := range value {
			out[k] = asGoShaped(inner)
		}
		return out
	case []any:
		out := make([]any, len(value))
		for i, inner := range value {
			out[i] = asGoShaped(inner)
		}
		return out
	default:
		return v
	}
}

/*
A runtime the version table has no numbers for is refused, forced or not.

Forcing exists for a build whose offsets might still fit. Numbers derived under
wine-mono are measured not to fit .NET Framework -- not one field offset is
shared -- so there is nothing for force to be right about (spec 052).
*/
func TestAnUnsupportedRuntimeIsRefusedEvenWhenForced(t *testing.T) {
	// netfx, here: an entry exists and reads the player, but may not make every
	// write yet. coreclr: no entry at all. Both refuse, for different stated
	// reasons.
	stillPorting(t)
	for runtime, why := range map[string]string{
		"netfx-4.8.9345.0": "can only read so far",
		"coreclr-9.0.0":    "has no memory layout for that runtime",
	} {
		_, _, svc := gateFixture(t)
		service.WatchRuntime(t, runtime)
		for _, force := range []bool{false, true} {
			err := svc.RequireCompatible(force)
			require.Error(t, err, "%s force=%t", runtime, force)
			require.Contains(t, err.Error(), runtime)
			require.Contains(t, err.Error(), why)
			require.Contains(t, err.Error(), "nothing was changed")
		}
	}
}

/*
RequireAnyWrite passes under an entry that can make at least one write, so
restore runs under a runtime still being ported and applies what it can -- where
RequireCompatible (every write) still refuses. A runtime with no entry at all is
still refused: there is nothing to apply.
*/
func TestRequireAnyWriteRunsWhereAnEntryWritesSomething(t *testing.T) {
	t.Run("an entry that writes some features", func(t *testing.T) {
		stillPorting(t)
		_, _, svc := gateFixture(t)
		service.WatchRuntime(t, "netfx-4.8.9345.0")
		require.Error(t, svc.RequireCompatible(false), "the every-write gate passed an entry still being ported")
		require.NoError(t, svc.RequireAnyWrite(false), "restore should run under an entry that writes some features")
		require.NoError(t, svc.RequireWritable(layout.WritePlayerStats, false))
		require.Error(t, svc.RequireWritable(layout.WriteItemFields, false), "a write the entry does not name")
	})
	t.Run("a runtime with no entry is refused", func(t *testing.T) {
		_, _, svc := gateFixture(t)
		service.WatchRuntime(t, "coreclr-9.0.0")
		err := svc.RequireAnyWrite(false)
		require.Error(t, err)
		require.Contains(t, err.Error(), "no memory layout")
	})
}

// What Linux runs today still passes: any wine-mono, and a runtime that could
// not be detected, which is not evidence of anything.
func TestWineMonoAndAnUndetectedRuntimeStillPass(t *testing.T) {
	for _, runtime := range []string{"wine-mono-11.3.0", "wine-mono-10.4.1", ""} {
		_, _, svc := gateFixture(t)
		service.WatchRuntime(t, runtime)
		require.NoError(t, svc.RequireCompatible(false), "runtime %q", runtime)
	}
}

/*
A build this machine accepted is not recognised under a runtime with no numbers.

The decision is keyed by build, and the build matching is not the numbers
fitting. Before the version table, the Windows game read "known-good" on
exactly this basis. Recognised is checked true under wine-mono first, so the
false that follows is the runtime's doing and not a fixture that was never
recognised.
*/
func TestAnAcceptedBuildIsNotRecognisedUnderAnUnsupportedRuntime(t *testing.T) {
	stillPorting(t)
	_, mem, svc := gateFixture(t)
	service.WatchRuntime(t, "wine-mono-11.3.0")
	_, err := svc.AcceptBuild(builds.Accepted, nil)
	require.NoError(t, err)
	before := svc.BuildCheck(patch.NewPatcher(mem, -1))
	require.True(t, before.Recognised, "the accepted build is not recognised to begin with")
	require.NotEqual(t, "unsupported", before.Support)

	// The same game and the same recorded decision, under an entry that may not
	// make every write. A fresh service, because a service keeps the runtime it
	// first read.
	service.WatchRuntime(t, "netfx-4.8.9345.0")
	after := service.New(mem, -1).BuildCheck(patch.NewPatcher(mem, -1))
	require.True(t, after.ReadOnly, "an entry still being ported reported as writable")
	require.False(t, before.ReadOnly)
	require.False(t, after.Recognised, "an accepted build is recognised under a runtime with no numbers")
	require.False(t, after.Known)
	require.Contains(t, after.Message, "netfx-4.8.9345.0")
}

// Nothing is recorded about a build running under a runtime with no numbers:
// a decision there would be a decision about nothing.
func TestNoDecisionIsRecordedUnderAnUnsupportedRuntime(t *testing.T) {
	stillPorting(t)
	home, _, svc := gateFixture(t)
	service.WatchRuntime(t, "netfx-4.8.9345.0")

	_, err := svc.AcceptBuild(builds.Accepted, nil)
	require.Error(t, err)
	_, statErr := os.Stat(filepath.Join(memtest.ConfigUnder(home), "accepted-builds.json"))
	require.True(t, os.IsNotExist(statErr), "a decision file was written anyway")
}

/*
stillPorting puts the CLR entry back to what it was while its write paths were
landing: one write named, not every write allowed. The mechanism outlives the
port it was built for, and the next runtime starts in this state.
*/
func stillPorting(t *testing.T) {
	t.Helper()
	saved := layout.Entries
	t.Cleanup(func() { layout.Entries = saved })
	entries := make([]layout.Entry, len(saved))
	for i, e := range saved {
		entries[i] = e
		if e.Family == layout.NetFx {
			entries[i] = layout.Derive(e, func(e *layout.Entry) {
				e.Writes, e.WriteFeatures = false, []layout.Feature{layout.WritePlayerStats}
			})
		}
	}
	layout.Entries = entries
}

/*
.NET Framework is a runtime this program writes under (spec 052 slice 28): the
every-write gate passes, the build check reports the build as what it is rather
than as read-only, and a decision about it is recorded with the runtime it was
made under, after which the build is recognised.
*/
func TestDotNetFrameworkIsWrittenUnder(t *testing.T) {
	home, mem, svc := gateFixture(t)
	service.WatchRuntime(t, "netfx-4.8.9345.0")
	require.NoError(t, svc.RequireCompatible(false))
	require.NoError(t, svc.RequireWritable(layout.WriteItemFields, false))

	report := svc.BuildCheck(patch.NewPatcher(mem, -1))
	require.False(t, report.ReadOnly)
	require.Equal(t, "netfx-4.8.1", report.RuntimeEntry)
	require.False(t, report.Recognised, "the fixture's build was recognised before anything was decided")
	require.NotContains(t, report.Message, "can only read")

	got, err := svc.AcceptBuild(builds.Accepted, nil)
	require.NoError(t, err)
	require.Equal(t, builds.Accepted, got.Decision)
	recorded, err := os.ReadFile(filepath.Join(memtest.ConfigUnder(home), "accepted-builds.json"))
	require.NoError(t, err)
	require.Contains(t, string(recorded), "netfx-4.8.9345.0")
	after := svc.BuildCheck(patch.NewPatcher(mem, -1))
	require.Equal(t, builds.Accepted, after.Decision)
	require.True(t, after.Recognised)
}

/*
Under the CLR entry the service reads a CLR player and their inventory, with the
CLR's numbers.

The game is planted the CLR way: the caps in storage order, the name and the Item[]
at the CLR offsets, item fields where the CLR keeps them. Something readable is
also planted where mono keeps the inventory pointer -- a full mono-shaped
inventory, as real memory has other data there -- so a reader using mono's
numbers would report items this player does not have. Only the two CLR items may
appear, with their fields read correctly.
*/
func TestTheCLREntryReadsTheCLRPlayerAndInventory(t *testing.T) {
	const base, size = 0x10000000, 0x20000
	mem := &execMem{memtest.New(base, size)}
	mem.PlantCLRString(base+0x40, "terrariabonker")
	mem.PlantCLRPlayer(base+0x800, []int32{400, 420, 390, 200, 200, 220}, base+0x40)
	plantInventory(mem.FakeMem, base+0x800, base+0x4000, base+0x5000, liveItemsImage)
	mem.PlantCLRInventory(base+0x800, base+0xC000, base+0xD000, []memtest.CLRItem{
		{Slot: 0, Type: 757, Stack: 1, Damage: 85, Prefix: 81, AutoReuse: true},
		{Slot: 3, Type: 2, Stack: 250},
	})
	svc := service.New(mem, -1).WithRuntime("netfx-4.8.9345.0")

	require.True(t, svc.CanRead(layout.ReadPlayer))
	require.True(t, svc.CanRead(layout.ReadInventory))
	require.True(t, svc.CanRead(layout.ReadLocalPlayer), "the CLR entry finds the live copy through the statics")

	snap := svc.Snapshot(true)
	require.Equal(t, 1, snap.Copies)
	require.NotNil(t, snap.Player)
	require.Equal(t, "terrariabonker", snap.Player.Name)
	require.EqualValues(t, 390, snap.Player.HP)
	require.EqualValues(t, 420, snap.Player.MaxHP, "status shows the cap in effect, as it always has under mono")

	var held []service.ItemSlot
	for _, s := range snap.Inventory {
		if s.Type != 0 {
			held = append(held, s)
		}
	}
	require.Len(t, held, 2, "items other than the two planted the CLR way were read: %+v", held)
	require.Equal(t, 0, held[0].Slot)
	require.EqualValues(t, 757, held[0].Type)
	require.EqualValues(t, 85, held[0].Damage)
	require.EqualValues(t, 81, held[0].Prefix)
	require.NotZero(t, held[0].AutoReuse)
	require.Equal(t, 3, held[1].Slot)
	require.EqualValues(t, 2, held[1].Type)
	require.EqualValues(t, 250, held[1].Stack)

	// The same memory under the mono entry finds no one: the fail-safe.
	require.Zero(t, service.New(mem, -1).WithRuntime("wine-mono-11.3.0").Snapshot(true).Copies)
}

/*
Under the CLR entry the snapshot reports the live player, not the copy a scan
finds first.

memtest's CLR world puts a load-time snapshot of the character at a lower
address than the live player. They are given different life here, so which one
was reported is visible: the live player is the one Main.player holds.
*/
func TestTheCLRSnapshotIsTheLivePlayer(t *testing.T) {
	w := memtest.PlantCLRWorld(0x10000000)
	w.Mem.PokeI32(w.Live+memtest.CLRLifeInPlayer, 333)
	w.Mem.PokeI32(w.Snap+memtest.CLRLifeInPlayer, 222)
	svc := service.New(&execMem{w.Mem}, -1).WithRuntime("netfx-4.8.9345.0")

	snap := svc.Snapshot(false)
	require.Equal(t, 2, snap.Copies)
	require.NotNil(t, snap.Player)
	require.EqualValues(t, 333, snap.Player.HP, "the load-time snapshot was reported as the player")
}

/*
A write goes to the live character's copies and never to another character's.

The CLR world from memtest has the live player and a load-time snapshot, both
"terrariabonker", and Main's statics for ground truth. A second character,
"pooneau", is added the way the selection screen keeps one: a full Player in
memory, valid, findable, not being played. Before, every write went to every
copy found -- on the maintainer's Windows game that is seven characters, and a
raised max HP there is a change to someone else's save.
*/
func TestAWriteReachesOnlyTheLiveCharacter(t *testing.T) {
	w := memtest.PlantCLRWorld(0x10000000)
	other := w.Base + 0x7000
	w.Mem.PlantCLRString(w.Base+0x80, "pooneau")
	w.Mem.PlantCLRPlayer(other+memtest.CLRLifeInPlayer, []int32{400, 400, 300, 200, 200, 200}, w.Base+0x80)
	svc := service.New(&execMem{w.Mem}, -1).WithRuntime("netfx-4.8.9345.0")

	require.NoError(t, svc.SetHP(123))
	life := func(obj uint32) int32 {
		v, _ := w.Mem.ReadI32(obj + memtest.CLRLifeInPlayer)
		return v
	}
	require.EqualValues(t, 123, life(w.Live), "the live player was not written")
	require.EqualValues(t, 123, life(w.Snap), "the live character's snapshot was not written")
	require.EqualValues(t, 300, life(other), "another character was written")
}

/*
Without ground truth, several characters in memory is a refusal, and nothing is
written. Which one is being played would be a guess, and a wrong guess writes
someone else's save.
*/
func TestSeveralCharactersWithoutGroundTruthAreRefused(t *testing.T) {
	const base = 0x10000000
	mem := &execMem{memtest.New(base, 0x8000)}
	mem.PlantCLRString(base+0x40, "terrariabonker")
	mem.PlantCLRString(base+0x80, "pooneau")
	mem.PlantCLRPlayer(base+0x1000, []int32{400, 400, 300, 200, 200, 200}, base+0x40)
	mem.PlantCLRPlayer(base+0x4000, []int32{400, 400, 300, 200, 200, 200}, base+0x80)
	before := mem.Hex()

	err := service.New(mem, -1).WithRuntime("netfx-4.8.9345.0").SetHP(123)
	require.Error(t, err)
	require.Contains(t, err.Error(), "2 characters")
	require.Equal(t, before, mem.Hex(), "something was written")
}

// Without ground truth, copies that all share one name are all written, as
// before: they are one character's live copy and snapshots.
func TestOneCharactersCopiesWithoutGroundTruthAreAllWritten(t *testing.T) {
	const base = 0x10000000
	mem := &execMem{memtest.New(base, 0x8000)}
	mem.PlantCLRString(base+0x40, "terrariabonker")
	mem.PlantCLRPlayer(base+0x1000, []int32{400, 400, 300, 200, 200, 200}, base+0x40)
	mem.PlantCLRPlayer(base+0x4000, []int32{400, 400, 300, 200, 200, 200}, base+0x40)

	require.NoError(t, service.New(mem, -1).WithRuntime("netfx-4.8.9345.0").SetHP(123))
	for _, at := range []uint32{base + 0x1000, base + 0x4000} {
		v, _ := mem.ReadI32(at)
		require.EqualValues(t, 123, v)
	}
}

/*
An item write follows the same rule as a stat write: the live character's
copies, never another character's.

Each copy gets its own inventory, all holding the same item in slot 0. A stack
edit must change the live player's and the live character's snapshot's, and
leave pooneau's alone.
*/
func TestAnItemWriteReachesOnlyTheLiveCharacter(t *testing.T) {
	w := memtest.PlantCLRWorld(0x10000000)
	other := w.Base + 0x7000
	w.Mem.PlantCLRString(w.Base+0x80, "pooneau")
	w.Mem.PlantCLRPlayer(other+memtest.CLRLifeInPlayer, []int32{400, 400, 300, 200, 200, 200}, w.Base+0x80)
	big := memtest.New(w.Base, 0x40000)
	copy(big.Buf, w.Mem.Buf)
	w.Mem = big
	slot0 := []memtest.CLRItem{{Slot: 0, Type: 2, Stack: 10}}
	for i, obj := range []uint32{w.Live, w.Snap, other} {
		arr := w.Base + 0x20000 + uint32(i)*0x6000
		w.Mem.PlantCLRInventory(obj+memtest.CLRLifeInPlayer, arr, arr+0x400, slot0)
	}
	svc := service.New(&execMem{w.Mem}, -1).WithRuntime("netfx-4.8.9345.0")

	require.NoError(t, svc.SetStack(0, 99))
	stack := func(i int) int32 {
		arr := w.Base + 0x20000 + uint32(i)*0x6000
		v, _ := w.Mem.ReadI32(arr + 0x400 + memtest.CLRItemStack)
		return v
	}
	require.EqualValues(t, 99, stack(0), "the live player's item was not written")
	require.EqualValues(t, 99, stack(1), "the live character's snapshot was not written")
	require.EqualValues(t, 10, stack(2), "another character's item was written")
}

/*
1.4.6.2 is judged against the numbers its runtime selects (spec 055).

Under wine-mono it selects the 1.4.6.2 entry: compatible, and only the writes
checked in play are allowed; the rest are refused even when forced, since force
overrides the build, not the entry. Under .NET Framework it selects the 1.4.5.8
numbers, and the build gate calls that incompatible: refused unless forced.
*/
func TestTheBuildIsJudgedAgainstItsRuntimesNumbers(t *testing.T) {
	t.Run("wine-mono: compatible and writable", func(t *testing.T) {
		_, mem, svc := gateFixture(t)
		plantVersionInto(mem, "1.4.6.2")
		service.WatchRuntime(t, "wine-mono-11.3.0")
		level, _ := svc.Compatibility()
		require.Equal(t, version.Exact, level)
		entry, _, _ := svc.Support()
		require.Equal(t, "wine-mono 1.4.6.2", entry.Name)
		require.NoError(t, svc.RequireCompatible(false))
		for _, f := range []layout.Feature{layout.WritePlayerStats, layout.WriteItemFields,
			layout.WriteItemTemplates, layout.WriteBuffs, layout.WriteFishingGear, layout.WriteSelling,
			layout.WriteProjectiles, layout.WriteNPCSpawn, layout.CheatFeature("mining"),
			layout.CheatFeature("teleport")} {
			require.NoError(t, svc.RequireWritable(f, false), "a %s write", f)
		}
	})
	t.Run("an entry writing some features: those, and read-only for the rest", func(t *testing.T) {
		_, mem, svc := gateFixture(t)
		plantVersionInto(mem, "1.4.6.2")
		service.WatchRuntime(t, "wine-mono-11.3.0")
		service.WatchEntry(t, func(e *layout.Entry) {
			e.Writes, e.WriteFeatures = false, []layout.Feature{layout.WritePlayerStats}
		})
		err := svc.RequireCompatible(false)
		require.Error(t, err)
		require.Contains(t, err.Error(), "can only read")
		require.NoError(t, svc.RequireWritable(layout.WritePlayerStats, false))
		require.Error(t, svc.RequireWritable(layout.WriteSelling, true), "a forced write it does not make")
	})
	t.Run(".NET Framework: incompatible", func(t *testing.T) {
		_, mem, svc := gateFixture(t)
		plantVersionInto(mem, "1.4.6.2")
		service.WatchRuntime(t, "netfx-4.8.9345.0")
		level, _ := svc.Compatibility()
		require.Equal(t, version.Incompatible, level)
		require.Error(t, svc.RequireWritable(layout.WritePlayerStats, false))
		// --force is the maintainer's override for an incompatible build, as for
		// any other build the numbers were not derived on.
		require.NoError(t, svc.RequireWritable(layout.WritePlayerStats, true))
	})
	// 1.4.5.8 keeps the numbers it had under either runtime.
	for _, runtime := range []string{"wine-mono-11.3.0", "netfx-4.8.9345.0"} {
		t.Run("1.4.5.8 under "+runtime, func(t *testing.T) {
			_, _, svc := gateFixture(t)
			service.WatchRuntime(t, runtime)
			level, _ := svc.Compatibility()
			require.Equal(t, version.Exact, level)
		})
	}
}

/*
Giving an item is the template write, whichever command asks for it.

The fishing kit gives its rod and bait through GiveItem under the fishing-gear
write; an entry that allows that and not templates would have had a template
copied into a slot at numbers nobody checked (spec 055).
*/
func TestGivingAnItemNeedsTheTemplateWrite(t *testing.T) {
	_, mem, svc := gateFixture(t)
	service.WatchEntry(t, func(e *layout.Entry) {
		e.Writes, e.WriteFeatures = false, []layout.Feature{layout.WriteFishingGear}
	})
	require.False(t, svc.CanWrite(layout.WriteItemTemplates), "the fixture's entry writes templates")
	before := mem.Hex()

	_, err := svc.GiveItem(2289, 1)
	require.Error(t, err)
	require.Contains(t, err.Error(), "give an item")
	sameMemory(t, before, mem.Hex(), "something was written anyway")
}
