package gfx

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// Headgear profile (side-view) asset resolution.
//
// Headgear items ship dedicated right-facing `<id>_side.png` sprites alongside
// the front/back `<id>.png` and `<id>_up.png` assets. Both DirRight and DirLeft
// resolve the same `_side` sprite; DirLeft is mirrored by the renderer/caller.
// When a `_side` sprite is absent the resolver falls back to the regular
// directional lookup so hairstyles and future parts keep working unchanged.

func isSideFacing(dir FacingDir) bool {
	return dir == DirRight || dir == DirLeft
}

// headDirectionalSideKey returns the profile sprite key preferred for dir, if any.
func headDirectionalSideKey(id string, dir FacingDir) (string, bool) {
	if !isSideFacing(dir) {
		return "", false
	}
	return id + "_side", true
}

// resolveHeadDirectionalEbiten resolves the head/headgear sprite for the Ebiten
// paper-doll path, preferring `<id>_side.png` for side facings.
func resolveHeadDirectionalEbiten(m map[string]*ebiten.Image, id string, dir FacingDir) *ebiten.Image {
	if id == "" || m == nil {
		return nil
	}
	if key, ok := headDirectionalSideKey(id, dir); ok {
		if im := m[key]; im != nil {
			return im
		}
	}
	return resolveDirectional(m, id, dir)
}

// resolveHeadDirectionalCPU resolves the head/headgear sprite for the CPU
// paper-doll path, preferring `<id>_side.png` for side facings.
func resolveHeadDirectionalCPU(m map[string]*image.NRGBA, id string, dir FacingDir) *image.NRGBA {
	if id == "" || m == nil {
		return nil
	}
	if key, ok := headDirectionalSideKey(id, dir); ok {
		if im := m[key]; im != nil {
			return im
		}
	}
	return resolveDirectionalCPU(m, id, dir)
}
