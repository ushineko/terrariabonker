package patch_test

import (
	stdbytes "bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ushineko/terrariabonker/internal/layout"
	"github.com/ushineko/terrariabonker/internal/patch"
)

// mono1462 is the 1.4.6.2 wine-mono entry, as the service selects it.
func mono1462(t *testing.T) layout.Entry {
	t.Helper()
	e, support := layout.Select(layout.Build1462s27049944, "wine-mono-11.3.0")
	require.Equal(t, layout.Supported, support)
	require.Equal(t, "mono1462", e.Injections)
	return e
}

/*
plant1462Game is the planted game with 1.4.6.2's code at the anchor sites: the
1.4.6.2 patterns filled in, 1.4.6.2's displaced bytes under them, and the live
player's slot pointing at its object by 1.4.6.2's statLife offset.
*/
func plant1462Game(t *testing.T) *game {
	t.Helper()
	mem := plantGame(t)
	e := mono1462(t)
	for anchor, at := range anchorSites {
		if a, ok := patch.Mono1462InjectionAnchors[anchor]; ok {
			mem.PokeBytes(at, filled(a.Pattern))
		}
	}
	for _, inj := range patch.Mono1462Injections {
		if at, ok := anchorSites[inj.Anchor]; ok {
			mem.PokeBytes(offsetOf(at, inj.InjectOff), inj.Overwrite)
		}
		for _, ed := range inj.Edits {
			if at, ok := anchorSites[ed.Anchor]; ok {
				mem.PokeBytes(offsetOf(at, ed.Off), ed.Orig)
			}
		}
	}
	mem.PokeBytes(atPlayerArray+0x10, u32(playerAt-uint32(e.Player.LifeInObject)))
	return mem
}

/*
The 1.4.6.2 set is mono's but for what was re-cut, and an anchor claims 1.4.6.2
only once its cheat was confirmed in play.
*/
func TestThe1462SetIsMonosButForTheRecut(t *testing.T) {
	recut := map[string]string{
		"borders_movement": "E8 ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? ?? " +
			"8B 45 08 8B 40 08 8B 0D ?? ?? ?? ?? 3B C1 75 ??",
		"player_teleport": "C7 83 04 0C 00 00 64 00 00 00 C7 83 74 04 00 00 04 00 00 00 " +
			"83 FE 0A 0F 94 C0 0F B6 C0",
		"trigger_ping": "?? ?? ?? ?? ?? ?? ?? 8B 4D 0C 89 4C 24 08 89 04 24 39 00 " +
			"8D 6D 00 E8 ?? ?? ?? ?? 8B 05 ?? ?? ?? ?? 3D 01 00 00 00",
		"inventory_scan": "8B 87 E4 00 00 00 8B 4D ?? 39 48 0C 0F 86 ?? ?? ?? ?? " +
			"8D 44 88 10 ?? ?? ?? ?? ?? 89 45 ??",
		"equip_benefits": "0F B6 40 75 85 C0 74 ?? 8B 45 ?? 89 44 24 04 89 3C 24 8B C0 " +
			"E8 ?? ?? ?? ?? 8B 45 ?? 89 44 24 04 89 3C 24 90 E8 ?? ?? ?? ?? " +
			"83 45 ?? 01 83 7D ?? ??",
	}
	require.Len(t, patch.Mono1462InjectionAnchors, len(patch.Anchors))
	for key, a := range patch.Mono1462InjectionAnchors {
		want := patch.Anchors[key].Pattern
		if s, ok := recut[key]; ok {
			want = patch.MustParse(s)
		}
		require.True(t, want.Equal(a.Pattern), "%s is %s", key, a.Pattern)
		if _, ok := patch.Mono1462Confirmed[key]; ok {
			require.Equal(t, []string{layout.Build1462s27049944}, a.Verified, key)
		} else {
			require.Empty(t, a.Verified, "%s claims a build before it was seen working", key)
		}
	}

	require.Len(t, patch.Mono1462Injections, len(patch.Injections))
	for name, inj := range patch.Mono1462Injections {
		mono := patch.Injections[name]
		require.Equal(t, mono.Anchor, inj.Anchor, name)
		require.Equal(t, mono.InjectOff, inj.InjectOff, name)
		switch name {
		case "inventory_accs":
			require.Equal(t, []byte{0x8B, 0x00, 0x8B, 0x40, 0x64}, inj.Overwrite, "Item.type is 0x64")
		case "auto_use":
			require.Equal(t, []byte{0x8B, 0x45, 0x08, 0xC7, 0x80, 0x0C, 0x04, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00}, inj.Overwrite, "numMinions is 0x40C")
			require.Equal(t, int32(0x68F), inj.ReleaseItem)
		default:
			require.Equal(t, mono.Overwrite, inj.Overwrite, name)
		}
	}
}

/*
Every 1.4.6.2 injection goes on over 1.4.6.2's code and comes off again, leaving
its displaced bytes where they were.
*/
func TestEvery1462InjectionGoesOnAndComesOff(t *testing.T) {
	for name, inj := range patch.Mono1462Injections {
		t.Run(name, func(t *testing.T) {
			atHome(t)
			mem := plant1462Game(t)
			p := newPatcher(t, mem)
			p.UseEntry(mono1462(t))
			site := offsetOf(anchorSites[inj.Anchor], inj.InjectOff)

			require.NoError(t, p.Enable(name, nil), "applying was refused")
			require.True(t, p.IsEnabled(name))
			require.Equal(t, byte(0xE9), mem.Read(site, 1)[0], "no jump at the site")

			require.NoError(t, p.Disable(name), "removing was refused")
			require.False(t, p.IsEnabled(name))
			require.Equal(t, inj.Overwrite, mem.Read(site, len(inj.Overwrite)),
				"the displaced bytes did not come back")
		})
	}
}

/*
The two stubs that bake fields bake 1.4.6.2's: the accessory test reads
Item.accessory at 0x75 and the reproduced load Item.type at 0x64; the auto-use
press writes controlUseItem at 0x682 and its arena word names releaseUseItem at
0x68F.
*/
func TestThe1462StubsBakeTheirOwnFields(t *testing.T) {
	for _, c := range []struct {
		name      string
		want, not []byte
	}{
		{"inventory_accs", []byte{0x80, 0x78, 0x75, 0x00}, []byte{0x80, 0x78, 0x7D, 0x00}},
		{"inventory_accs", []byte{0x61, 0x8B, 0x40, 0x64}, []byte{0x8B, 0x40, 0x6C}},
		{"auto_use", []byte{0xC6, 0x80, 0x82, 0x06, 0x00, 0x00, 0x01}, []byte{0xC6, 0x80, 0x72, 0x06}},
	} {
		atHome(t)
		mem := plant1462Game(t)
		p := newPatcher(t, mem)
		p.UseEntry(mono1462(t))
		before := mem.Read(gameArena, patch.ArenaSize)
		require.NoError(t, p.Enable(c.name, nil))
		arena := mem.Read(gameArena, patch.ArenaSize)
		require.False(t, stdbytes.Equal(before, arena), "%s wrote nothing to the arena", c.name)
		require.True(t, stdbytes.Contains(arena, c.want), "%s: % X is not in its stub", c.name, c.want)
		require.False(t, stdbytes.Contains(arena, c.not), "%s: 1.4.5.8's % X is in its stub", c.name, c.not)
		if c.name == "auto_use" {
			require.Equal(t, u32(0x68F), mem.Read(gameArena+patch.AutoUseReleaseOff, 4),
				"the stub's release word is not releaseUseItem")
		}
	}
}
