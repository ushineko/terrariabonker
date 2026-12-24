package service

import (
	"github.com/ushineko/terrariabonker/internal/game"
	"github.com/ushineko/terrariabonker/internal/layout"
	"github.com/ushineko/terrariabonker/internal/locate"
	"github.com/ushineko/terrariabonker/internal/recipes"
	"github.com/ushineko/terrariabonker/internal/tiles"
	"github.com/ushineko/terrariabonker/internal/version"
)

/*
The world: where Main's statics are, what the tiles look like, and which world is
loaded.
*/

/*
StaticBase is Main's static block, scanned once and remembered.

Finding it is a full memory scan costing over a second. The statics do not move
while the process lives, so every caller shares one answer -- the world identity
is read on every status poll, and paying for a scan each time would be the whole
budget.
*/
func (s *Service) StaticBase() (uint32, bool) {
	if !s.haveBase {
		s.mainBase, s.haveBase = s.locator().MainStaticBase(s.Mem)
	}
	return s.mainBase, s.haveBase
}

/*
TileMap is a read-only view of the world's tiles.

The expensive half is finding the statics; building the view from them is six
reads. So the base is kept and only the cheap part is redone, which matters
because the vein watcher asks for this on every trigger -- paying the scan there
made the extractor look like it had a delay when the mining itself takes
milliseconds.

A world change moves the tile buffer, not the statics, so the view is still
rebuilt each call.
*/
func (s *Service) TileMap() (*tiles.TileMap, error) {
	entry, _, _ := s.Support()
	base, ok := s.tileBase(entry)
	if !ok {
		return nil, &Error{Message: "could not locate Main's statics -- is the game in a world?"}
	}
	tm, err := tiles.New(s.Mem, entry, base)
	if err != nil {
		// Stale, or no world loaded: scan again next time rather than keeping a
		// base that no longer describes anything.
		s.haveBase = false
		return nil, &Error{Message: err.Error()}
	}
	return tm, nil
}

/*
tileBase is the base the entry's tile resolver reads. Under mono it is Main's
static block; under the CLR the tile array is a reference static, so the base is
its slot -- Main.player's slot (found by the statics finder) plus the entry's
tile offset.
*/
func (s *Service) tileBase(entry layout.Entry) (uint32, bool) {
	if entry.Statics.TileFromPlayer == 0 {
		return s.StaticBase()
	}
	slot, ok := s.mainPlayerSlot()
	if !ok {
		return 0, false
	}
	return uint32(int(slot) + entry.Statics.TileFromPlayer), true //nolint:gosec // a slot near the player's
}

/*
projectileBase is the base the entry's projectile resolver reads. Under mono it
is Main's static block; under the CLR the projectile array is a reference static,
so the base is its slot -- Main.player's slot plus the entry's projectile offset,
the same shape as tileBase.
*/
func (s *Service) projectileBase(entry layout.Entry) (uint32, bool) {
	if entry.Statics.ProjectileFromPlayer == 0 {
		return s.StaticBase()
	}
	slot, ok := s.mainPlayerSlot()
	if !ok {
		return 0, false
	}
	return uint32(int(slot) + entry.Statics.ProjectileFromPlayer), true //nolint:gosec // a slot near the player's
}

/*
npcBase is the base the entry's NPC resolver reads, for the NPC array and the
frame-count table alike: Main's static block under mono, Main.player's slot under
the CLR, where the resolver applies the entry's distances itself.
*/
func (s *Service) npcBase(entry layout.Entry) (uint32, bool) {
	if entry.Statics.NPCFromPlayer == 0 {
		return s.StaticBase()
	}
	return s.mainPlayerSlot()
}

/*
worldNameSlot is where Main.worldName's string reference is kept: an offset into
Main's static block under mono, a slot off Main.player's under the CLR.
*/
func (s *Service) worldNameSlot(entry layout.Entry) (uint32, bool) {
	if entry.Statics.WorldNameFromPlayer == 0 {
		base, ok := s.StaticBase()
		return base + uint32(entry.Main.WorldName), ok //nolint:gosec // a static offset
	}
	slot, ok := s.mainPlayerSlot()
	if !ok {
		return 0, false
	}
	return uint32(int(slot) + entry.Statics.WorldNameFromPlayer), true //nolint:gosec // a slot near the player's
}

/*
mainPlayerSlot is Main.player's static slot, for an entry that finds the statics
by identity (the CLR). Resolving the live player leaves the slot in the kept
anchor.
*/
func (s *Service) mainPlayerSlot() (uint32, bool) {
	blocks, err := s.Players()
	if err != nil || len(blocks) == 0 {
		return 0, false
	}
	if _, ok := s.resolveLive(blocks); !ok {
		return 0, false
	}
	return s.anchor, true
}

// World is which world is loaded.
type World struct {
	Name   string `json:"name"`
	Width  int32  `json:"width"`
	Height int32  `json:"height"`
}

/*
WorldID is the loaded world, and whether one could be identified.

The name carries the identity and the dimensions corroborate it. **The dimensions
alone are not enough, and neither is the tile buffer's address**: this used to be
keyed on the buffer and the two dimensions, and that is byte-identical across a
switch between two worlds of the same size, which is exactly what a measurement
showed.

It fails safe. A rotted offset gives a null or unreadable pointer, the name comes
back empty, and callers fall back to their old behaviour rather than acting on a
wrong answer.
*/
func (s *Service) WorldID() (World, bool) {
	entry, _, _ := s.Support()
	slot, ok := s.worldNameSlot(entry)
	if !ok {
		return World{}, false
	}
	ptr, ok := s.Mem.ReadU32(slot)
	if !ok {
		return World{}, false
	}
	name, ok := locate.With(entry).ReadString(s.Mem, ptr)
	if !ok || name == "" {
		return World{}, false
	}
	tm, err := s.TileMap()
	if err != nil {
		return World{}, false
	}
	return World{Name: name, Width: tm.MaxX, Height: tm.MaxY}, true
}

// BuildKey is the identity of the running build.
func (s *Service) BuildKey() string {
	info := s.BuildInfo()
	return version.BuildKey(info.Version, info.BuildID)
}

/*
recipeBase is the base the entry's recipe resolver reads: Main's static block
under mono, Main.player's slot under the CLR, where the resolver applies the
entry's distances itself -- the same shape as npcBase.
*/
func (s *Service) recipeBase(entry layout.Entry) (uint32, bool) {
	if entry.Statics.RecipeFromPlayer == 0 {
		return s.StaticBase()
	}
	return s.mainPlayerSlot()
}

/*
Recipes is the crafting book read out of the running game: every recipe, its
station's name, and the tile a placeable output draws from. A maintenance read --
the trainer uses the bundled book -- so nothing is kept.
*/
func (s *Service) Recipes() (game.Recipes, error) {
	entry, _, _ := s.Support()
	base, ok := s.recipeBase(entry)
	if !ok {
		return game.Recipes{}, &Error{Message: "could not locate Main's statics. " +
			"Load into a world and try again"}
	}
	return recipes.Extract(s.Mem, entry, base)
}
