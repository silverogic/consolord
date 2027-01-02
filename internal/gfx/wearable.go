package gfx

import "github.com/silverogic/consolord/internal/data"

// EquipmentSlot enumerates the 10 standardized character equipment part slots.
type EquipmentSlot string

const (
	SlotGloves        EquipmentSlot = "gloves"          // 장갑
	SlotShoes         EquipmentSlot = "shoes"           // 신발
	SlotFullBody      EquipmentSlot = "full_body"       // 한벌옷 (상의/하의와 상호 배타)
	SlotTop           EquipmentSlot = "top"             // 상의 (한벌옷과 상호 배타)
	SlotBottom        EquipmentSlot = "bottom"          // 하의 (한벌옷과 상호 배타)
	SlotHat           EquipmentSlot = "hat"             // 모자/투구
	SlotOneHandWeapon EquipmentSlot = "one_hand_weapon" // 한손 무기 (방패 병행 가능)
	SlotTwoHandWeapon EquipmentSlot = "two_hand_weapon" // 양손 무기 (방패와 상호 배타)
	SlotShield        EquipmentSlot = "shield"          // 방패 (보조손 소켓, 양손 무기와 상호 배타)
	SlotCape          EquipmentSlot = "cape"            // 망토 (정면 뒤 / 후면 앞 Z-order)
)

// AllEquipmentSlots lists all 10 canonical equipment slots.
var AllEquipmentSlots = []EquipmentSlot{
	SlotGloves,
	SlotShoes,
	SlotFullBody,
	SlotTop,
	SlotBottom,
	SlotHat,
	SlotOneHandWeapon,
	SlotTwoHandWeapon,
	SlotShield,
	SlotCape,
}

// EquipmentLoadout holds equipped item IDs across the 10 standard equipment slots
// and enforces mutual-exclusion rules (FullBody <-> Top/Bottom, TwoHandWeapon <-> Shield).
type EquipmentLoadout struct {
	Slots map[EquipmentSlot]string
}

// NewEquipmentLoadout returns an initialized empty 10-slot loadout.
func NewEquipmentLoadout() EquipmentLoadout {
	return EquipmentLoadout{Slots: make(map[EquipmentSlot]string)}
}

// Equip assigns itemID to slot while enforcing canonical mutual-exclusion rules.
func (l *EquipmentLoadout) Equip(slot EquipmentSlot, itemID string) {
	if l.Slots == nil {
		l.Slots = make(map[EquipmentSlot]string)
	}
	if itemID == "" {
		delete(l.Slots, slot)
		return
	}
	switch slot {
	case SlotFullBody:
		delete(l.Slots, SlotTop)
		delete(l.Slots, SlotBottom)
	case SlotTop, SlotBottom:
		delete(l.Slots, SlotFullBody)
	case SlotTwoHandWeapon:
		delete(l.Slots, SlotShield)
	case SlotShield:
		delete(l.Slots, SlotTwoHandWeapon)
	}
	l.Slots[slot] = itemID
}

// Get returns the equipped item ID in slot (empty string if unequipped).
func (l EquipmentLoadout) Get(slot EquipmentSlot) string {
	if l.Slots == nil {
		return ""
	}
	return l.Slots[slot]
}

func lookupOutfitBinding(id string) (data.GearBinding, bool) {
	if id == "" {
		return data.GearBinding{}, false
	}
	b, err := data.LoadGearBindings()
	if err != nil || b == nil {
		return data.GearBinding{}, false
	}
	return b.LookupOutfitBinding(id)
}

// LookupOutfitSlot maps an outfit ID to its canonical body slot.
// Slots come from equipment_bindings.yaml, falling back to the recipe's own
// slot field so the recipe YAML remains the single source of truth.
func LookupOutfitSlot(outfitID string) EquipmentSlot {
	if outfitID == "" {
		return ""
	}
	if b, ok := lookupOutfitBinding(outfitID); ok && b.Slot != "" {
		return EquipmentSlot(b.Slot)
	}
	if book, err := data.LoadGearRecipes(); err == nil && book != nil {
		if r, ok := book.ByID[outfitID]; ok && r.Slot != "" {
			return EquipmentSlot(r.Slot)
		}
	}
	return SlotTop
}

// LookupWeaponSlot maps a weapon ID to SlotOneHandWeapon or SlotTwoHandWeapon.
func LookupWeaponSlot(weaponID string) EquipmentSlot {
	switch weaponID {
	case "archer_bow", "mage_staff":
		return SlotTwoHandWeapon
	case "":
		return ""
	default:
		return SlotOneHandWeapon
	}
}

// ResolveLoadoutFromAvatarSpec converts a backward-compatible data.AvatarSpec
// into the standardized 10-slot EquipmentLoadout.
func ResolveLoadoutFromAvatarSpec(spec data.AvatarSpec) EquipmentLoadout {
	l := NewEquipmentLoadout()
	if spec.Back != "" {
		backID := spec.Back
		if b, err := data.LoadGearBindings(); err == nil && b != nil {
			backID = b.NormalizeBackID(backID)
		}
		l.Equip(SlotCape, backID)
	}
	if spec.Outfit != "" {
		slot := LookupOutfitSlot(spec.Outfit)
		l.Equip(slot, spec.Outfit)
		if b, ok := lookupOutfitBinding(spec.Outfit); ok {
			if b.Bottom != "" {
				l.Equip(SlotBottom, b.Bottom)
			}
			if b.Gloves != "" {
				l.Equip(SlotGloves, b.Gloves)
			}
			if b.Shoes != "" {
				l.Equip(SlotShoes, b.Shoes)
			}
		} else if slot == SlotTop {
			// Split-piece outfits imply matching trousers in the bottom slot
			l.Equip(SlotBottom, spec.Outfit+"_bottom")
		}
	}
	if spec.Boots != "" {
		l.Equip(SlotShoes, spec.Boots)
	}
	headID := spec.Head
	if headID == "" && spec.Headgear != "" && spec.Headgear != "none" {
		headID = spec.Headgear
	}
	if headID != "" && headID != "bald" && LookupHeadWearable(headID).Mode != WearModeHair {
		l.Equip(SlotHat, headID)
	}
	if spec.Weapon != "" {
		l.Equip(LookupWeaponSlot(spec.Weapon), spec.Weapon)
	}
	if spec.Outfit == "knight_plate" {
		if l.Get(SlotHat) == "" {
			l.Equip(SlotHat, "iron_helm")
		}
	}
	return l
}

// SlotZOrder returns the canonical back-to-front rendering order of the 10 equipment slots
// for the given facing direction (Cape behind body in front/side, on top in DirUp back view).
func SlotZOrder(dir FacingDir) []EquipmentSlot {
	if dir == DirUp {
		return []EquipmentSlot{
			SlotOneHandWeapon,
			SlotTwoHandWeapon,
			SlotShield,
			SlotShoes,
			SlotBottom,
			SlotTop,
			SlotFullBody,
			SlotGloves,
			SlotHat,
			SlotCape,
		}
	}
	if dir == DirDown {
		return []EquipmentSlot{
			SlotCape,
			SlotShoes,
			SlotBottom,
			SlotTop,
			SlotFullBody,
			SlotGloves,
			SlotHat,
			SlotShield,
			SlotOneHandWeapon,
			SlotTwoHandWeapon,
		}
	}
	// Side view (DirRight/DirLeft): weapons should render in front
	return []EquipmentSlot{
		SlotCape,
		SlotShoes,
		SlotBottom,
		SlotTop,
		SlotFullBody,
		SlotGloves,
		SlotHat,
		SlotShield,
		SlotTwoHandWeapon,
		SlotOneHandWeapon,
	}
}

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

// BodySockets holds the canonical 128x160 pixel landmarks of the 2.7-head base character canvas.
// Used by WearableEngine to clip hair under hats, mask mannequin underwear under clothes,
// and seat every wearable item on exact anatomical anchors.
type BodySockets struct {
	TopY      int // top of cranium (27)
	BrowLineY int // hat brim & hair-clip line above eyes (48)
	NeckY     int // collar & headless-helm mask cut (72)
	HipY      int // hip/pelvis underwear mask line (116)
	HandX     int // right-hand weapon grip pivot X (82)
	HandY     int // right-hand weapon grip pivot Y (112)
	OffHandX  int // left/off-hand shield socket X (46)
	OffHandY  int // left/off-hand shield socket Y (112)
	FootY     int // grounded foot/shoe baseline (155)
	CapeNeckY int // cape clasp collar anchor (72)
}

// CanonicalSockets mirrors BaseCharacterSpec().Sockets as the single source of truth.
var CanonicalSockets = BaseCharacterSpec().Sockets

// LegacyWearableSockets records the original 128x160 authoring landmarks of existing
// paperdoll/{head,face,outfit,back,weapon} PNG assets so WearableEngine can compute
// exact socket-aligned fitting offsets onto the 2.7-head base body without hand-editing PNGs.
var LegacyWearableSockets = BodySockets{
	TopY:      22,
	BrowLineY: 32,
	NeckY:     61,
	HipY:      109,
	HandX:     85,
	HandY:     98,
	OffHandX:  43,
	OffHandY:  98,
	FootY:     155,
	CapeNeckY: 61,
}

// WearableFittingOffsets computes pixel offsets and nearest-neighbor wrap scales
// to seat paperdoll PNG layers onto the target CharacterSpec (including all 4 body types)
// so hair fully covers the 2.7-head cranium and outfits genuinely wrap shoulders/torso/hips.
type WearableFittingOffsets struct {
	HeadY        int
	HeadScaleX   float64
	HeadScaleY   float64
	CapY         int
	CapScaleX    float64
	CapScaleY    float64
	HoodY        int
	HoodScaleX   float64
	HoodScaleY   float64
	HelmY        int
	HelmScaleX   float64
	HelmScaleY   float64
	FaceY        int
	OutfitY      int
	OutfitScaleX float64
	OutfitScaleY float64
	BackY        int
	WeaponX      int
	WeaponY      int
}

// FittingOffsetsFor returns deterministic socket-based fitting offsets and wrap scales
// from LegacyWearableSockets to spec.Sockets for the given facing direction.
func FittingOffsetsFor(spec CharacterSpec, dir FacingDir) WearableFittingOffsets {
	s := spec.Sockets
	src := LegacyWearableSockets
	headSc := spec.HeadScale
	if headSc <= 0 {
		headSc = 1.0
	}
	torsoW := spec.TorsoWidthScale
	if torsoW <= 0 {
		torsoW = 1.0
	}
	torsoL := spec.TorsoLengthScale
	if torsoL <= 0 {
		torsoL = 1.0
	}

	// Weapon grip X aligns to side-profile palm in DirRight/DirLeft, front/back palm in DirDown/DirUp.
	handX := s.HandX
	side := dir == DirRight || dir == DirLeft
	if side {
		handX = spec.CanvasWidth/2 + 4 // 68px: side-profile palm X on 2.7-head base body
	}
	// Front/back headgear PNGs are authored as 3/4-view wraps for the front/back
	// cranium; profile views use dedicated `<id>_side.png` sprites authored at
	// normal wrap width, so no horizontal squash is applied there.
	capSX, hoodSX, helmSX := 1.14, 1.18, 1.12
	if side {
		capSX, hoodSX, helmSX = 1.00, 1.00, 1.00
	}
	return WearableFittingOffsets{
		// Hair wraps over crown & temples (width 46px -> ~57px) so zero bald outline peeks out
		HeadY:      (s.TopY - src.TopY) + 8,
		HeadScaleX: 1.24 * headSc,
		HeadScaleY: 1.20 * headSc,
		// Caps seat brim cleanly at BrowLineY (strictly above eyes) while wrapping cranium width
		CapY:      (s.BrowLineY - src.BrowLineY) - 3,
		CapScaleX: capSX * headSc,
		CapScaleY: 1.10 * headSc,
		// Hoods frame face window while completely enclosing the 2.7-head cranium
		HoodY:      (s.TopY - src.TopY) + 8,
		HoodScaleX: hoodSX * headSc,
		HoodScaleY: 1.12 * headSc,
		// Full helms enclose the entire head cleanly down to the collar, with the T-visor
		// slit centered on the eye band (y=55..64) instead of riding above it.
		HelmY:      (s.TopY - src.TopY),
		HelmScaleX: helmSX * headSc,
		HelmScaleY: 1.06 * headSc,
		// Face accessories (beards, spectacles, expressions) align to BrowLineY
		FaceY: s.BrowLineY - src.BrowLineY,
		// Outfits wrap around torso width/shoulders and scale cleanly with all 4 body types
		OutfitY:      (s.NeckY - src.NeckY) - 1,
		OutfitScaleX: 1.08 * torsoW,
		OutfitScaleY: 1.04 * torsoL,
		// Back capes/packs anchor to shoulders
		BackY:   (s.NeckY - src.NeckY) - 1,
		WeaponX: handX - src.HandX,
		WeaponY: s.HandY - src.HandY,
	}
}

// WearableDef describes the physical wearing rules for a headgear, outfit, or back item.
type WearableDef struct {
	ID            string
	Mode          WearMode
	HideHair      bool // completely hides underlying hair (full helmets / hoods)
	ClipHairAbove int  // for WearModeCap: clips hair pixels with y < ClipHairAbove (source PNG space)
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
	case "wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap", "bishop_mitre":
		return WearableDef{ID: id, Mode: WearModeCap, ClipHairAbove: LegacyWearableSockets.BrowLineY, OffsetY: -3}
	default:
		return WearableDef{ID: id, Mode: WearModeHair}
	}
}

// LookupOutfitWearable returns the wearing specification for any outfit/armor part ID.
func LookupOutfitWearable(id string) WearableDef {
	if id == "" {
		return WearableDef{ID: id, Mode: WearModeTunic, HideUnderwear: false}
	}
	if b, ok := lookupOutfitBinding(id); ok {
		if b.Wearable == "robe" {
			return WearableDef{ID: id, Mode: WearModeRobe, HideUnderwear: true}
		}
		return WearableDef{ID: id, Mode: WearModeTunic, HideUnderwear: true}
	}
	return WearableDef{ID: id, Mode: WearModeTunic, HideUnderwear: true}
}
