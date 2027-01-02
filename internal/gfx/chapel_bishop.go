package gfx

import (
	"image"
	"image/color"
	"math"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
)

// Chapel P1: bishop actor on the raised dais (marker B).
//
// The bishop reuses the P0 "bishop" preset (white bishop_robe, white
// bishop_mitre, tall/light/silver) through the shared AvatarSpec CPU renderer,
// so the in-world actor and the P0 proof sheets stay pixel-identical. The actor
// is lifted by data.ChapelBishopElevationPx so its feet rest on the dais top
// while its Y-sort baseline (groundY) keeps it behind the pulpit at row 5.

// ChapelBishopTargetH is the in-world display height of the bishop actor,
// matching the player's 72px HD explore height.
const ChapelBishopTargetH = 72.0

// ChapelBishopPlacement is the resolved HD-world placement of the chapel
// bishop actor for a parsed chapel TileMap.
type ChapelBishopPlacement struct {
	TileX       int
	TileY       int
	ElevationPx int
	FootX       float64 // HD world pixels (32 px per tile)
	GroundY     float64 // HD foot baseline including dais elevation
}

// ChapelBishopAt locates the 'B' marker on the map and returns its elevated
// HD-world placement. ok is false when the map has no bishop marker.
func ChapelBishopAt(tm *game.TileMap) (ChapelBishopPlacement, bool) {
	if tm == nil {
		return ChapelBishopPlacement{}, false
	}
	for y := 0; y < tm.Height && y < len(tm.Tiles); y++ {
		for x, ch := range tm.Tiles[y] {
			if ch != 'B' {
				continue
			}
			elev := data.ChapelBishopElevationPx
			if specElev := data.ChapelBishopSpec().Placement.ElevationPx; specElev > 0 {
				elev = specElev
			}
			return ChapelBishopPlacement{
				TileX:       x,
				TileY:       y,
				ElevationPx: elev,
				FootX:       float64(x*HDTilePx + HDTilePx/2),
				GroundY:     float64(y*HDTilePx + 30 - elev),
			}, true
		}
	}
	return ChapelBishopPlacement{}, false
}

// ChapelBishopAvatar returns the normalized bishop AvatarSpec resolved from
// the shared P0 preset.
func ChapelBishopAvatar() data.AvatarSpec {
	resolved, err := data.ResolveChapelBishop()
	if err == nil {
		return resolved.Avatar
	}
	if preset, ok := data.LookupNpcPreset("bishop"); ok {
		return preset.Avatar.Appearance()
	}
	return data.ChapelBishopSpec().Avatar.Appearance()
}

// ChapelBishopPose returns the bishop's DirDown idle pose with subtle breathing
// and periodic eye blink (no facing flip toward the player).
func ChapelBishopPose(tick int) MotionPose {
	const dur = 96.0
	prog := math.Mod(float64(tick)+27.0, dur) / dur
	rig := IdleClip{}.Evaluate(prog, 0)
	rig.Blink = (tick+17)%191 >= 185
	return MotionPose{
		Action:  MotionIdle,
		Phase:   int(prog * 1000),
		Frame:   "idle",
		Rig:     rig,
		ScaleY:  rig.ScaleY,
		Facing:  DirDown,
		Bob:     0,
		OffsetX: 0,
		OffsetY: 0,
	}
}

// ChapelBishopStillRGBA renders the bishop actor at native 128x160 on the CPU
// (used by proof sheets/tests that have no Ebiten GPU context).
func ChapelBishopStillRGBA(facing FacingDir) *image.RGBA {
	return RenderAvatarStillRGBA(ChapelBishopAvatar(), facing)
}

// ChapelBishopBaldAvatar returns the same bishop outfit/body with no hair, no
// beard and no headgear. The owner rule requires a bald validation cut so face
// and silhouette visibility can be confirmed without head coverage.
func ChapelBishopBaldAvatar() data.AvatarSpec {
	spec := ChapelBishopAvatar()
	spec.HairStyle = "bald"
	spec.Headgear = "none"
	spec.Head = "bald"
	spec.Beard = "none"
	spec.BeardColor = ""
	return spec
}

// RenderChapelBishopPortraitRGBA renders the 128x128 ScreenChapel portrait as a
// bust crop of the same CPU-rendered bishop actor over a warm sanctuary
// backdrop. The committed npc_bishop.png asset is generated from this function
// so the menu portrait can never drift from the in-world actor.
func RenderChapelBishopPortraitRGBA() *image.RGBA {
	const size = 128
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	// Warm dark stone backdrop with a soft rose-window glow behind the head.
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			d := math.Hypot(float64(x-64), float64(y-48))
			glow := math.Max(0, 1.0-d/92.0)
			base := color.RGBA{0x24, 0x1E, 0x19, 0xFF}
			c := blendToward(base, color.RGBA{0x8A, 0x6B, 0x3A, 0xFF}, glow*0.45)
			out.SetRGBA(x, y, c)
		}
	}
	spec := ChapelBishopAvatar()
	src, err := RenderAvatarCPU(spec, MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}, 1)
	if err != nil || src == nil {
		return out
	}
	// 128x128 bust: crop the head, shoulders and upper robe (source rows 12..140).
	const srcTop = 12
	for y := 0; y < size; y++ {
		sy := srcTop + y
		if sy < 0 || sy >= src.Bounds().Dy() {
			continue
		}
		for x := 0; x < size; x++ {
			if x >= src.Bounds().Dx() {
				continue
			}
			sc := src.NRGBAAt(x, sy)
			if sc.A == 0 {
				continue
			}
			dst := out.RGBAAt(x, y)
			a := int(sc.A)
			inv := 255 - a
			out.SetRGBA(x, y, color.RGBA{
				uint8((int(sc.R)*a + int(dst.R)*inv) / 255),
				uint8((int(sc.G)*a + int(dst.G)*inv) / 255),
				uint8((int(sc.B)*a + int(dst.B)*inv) / 255),
				255,
			})
		}
	}
	return out
}
