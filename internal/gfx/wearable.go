package gfx

// FacingDir represents the 4 cardinal character facing directions for directional Paper-Doll rendering.
type FacingDir int

const (
	DirRight FacingDir = iota // default 3/4 side-right
	DirLeft                   // horizontal mirror of DirRight
	DirDown                   // front-facing (walking south / toward camera)
	DirUp                     // back-facing (walking north / away from camera; hides face, shows back & cape)
)

// DirSuffix returns the directional sprite filename suffix ("", "_down", "_up").
// DirLeft shares DirRight's base assets and is mirrored at draw time.
func (d FacingDir) DirSuffix() string {
	switch d {
	case DirDown:
		return "_down"
	case DirUp:
		return "_up"
	default:
		return ""
	}
}

// WearMode defines how a wearable item physically interacts with the underlying body & hair layers.
type WearMode int

const (
	WearModeHair     WearMode = iota // Bare hairstyle: renders over head, no clipping
	WearModeCap                      // Hat/cap: clips underlying hair above BrowLineY, shows bangs/sideburns below brim
	WearModeHood                     // Hood: frames face window, hides top/side hair outside face
	WearModeFullHelm                 // Full helmet: completely occludes hair & head silhouette (zero skin bleed)
	WearModeTunic                    // Standard tunic/armor: masks mannequin undershirt torso
	WearModeRobe                     // Long robe/coat: masks mannequin undershirt & shorts torso
	WearModeCape                     // Back cloak/pack: Z=0 in front/side views, Z=6 (on top of back) in DirUp!
)

// BodySockets holds the canonical 128x160 pixel landmarks of the 3.2-head base mannequin.
// Used by WearableEngine to clip hair under hats, mask mannequin underwear under clothes,
// and seat every wearable item on exact anatomical anchors.
type BodySockets struct {
	TopY      int // top of cranium (22)
	BrowLineY int // hat brim & hair-clip line (32)
	NeckY     int // collar & headless-helm mask cut (61)
	HipY      int // lower torso underwear mask cut (109)
	HandX     int // right-hand weapon grip pivot X (85)
	HandY     int // right-hand weapon grip pivot Y (98)
}

var CanonicalSockets = BodySockets{
	TopY:      22,
	BrowLineY: 32,
	NeckY:     61,
	HipY:      109,
	HandX:     85,
	HandY:     98,
}

// WearableDef describes the physical wearing rules for a headgear, outfit, or back item.
type WearableDef struct {
	ID            string
	Mode          WearMode
	HideHair      bool // completely hides underlying hair (full helmets / hoods)
	ClipHairAbove int  // for WearModeCap: clips hair pixels with y < ClipHairAbove so crown never pokes through hat
	HideHeadBase  bool // for WearModeFullHelm: masks out body head silhouette above NeckY
	HideUnderwear bool // for outfits: masks out mannequin undershirt/shorts torso so zero double-outlines appear
	OffsetY       int  // fine vertical socket seating adjustment (px)
}

// LookupHeadWearable returns the wearing specification for any head/hair/hat/helm part ID.
func LookupHeadWearable(id string) WearableDef {
	switch id {
	case "iron_helm":
		return WearableDef{ID: id, Mode: WearModeFullHelm, HideHair: true, HideHeadBase: true}
	case "ranger_hood":
		return WearableDef{ID: id, Mode: WearModeHood, HideHair: true, HideHeadBase: false}
	case "wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap":
		return WearableDef{ID: id, Mode: WearModeCap, ClipHairAbove: CanonicalSockets.BrowLineY}
	default:
		return WearableDef{ID: id, Mode: WearModeHair}
	}
}

// LookupOutfitWearable returns the wearing specification for any outfit/armor part ID.
func LookupOutfitWearable(id string) WearableDef {
	switch id {
	case "mage_robe", "scholar_robe", "captain_coat":
		return WearableDef{ID: id, Mode: WearModeRobe, HideUnderwear: true}
	case "":
		return WearableDef{ID: id, Mode: WearModeTunic, HideUnderwear: false}
	default:
		return WearableDef{ID: id, Mode: WearModeTunic, HideUnderwear: true}
	}
}
