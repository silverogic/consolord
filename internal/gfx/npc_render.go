package gfx

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

// P1 NPC runtime/portrait pipeline (plan §3.6):
//   - one HumanoidMotion per NPC id with a deterministic seed-derived phase so
//     idle breathing/blinks never sync across NPCs,
//   - 4-direction facing (spec default, turning toward the player when within
//     the interaction radius),
//   - generated bust portraits from RenderAvatarCPU(scale 5) with a per-digest
//     cache and static PNG fallback.

const (
	// NpcInteractRadiusTiles matches the 2-tile facility/dialogue interaction radius.
	NpcInteractRadiusTiles = 2

	// NpcPortraitSourceScale is the default RenderAvatarCPU scale for generated
	// portraits (320x400 source, bust-cropped to square UI sizes).
	NpcPortraitSourceScale = 5
	NpcPortraitCacheCap    = 64

	NpcPortraitModeAuto     = "auto"
	NpcPortraitModeStatic   = "static"
	NpcPortraitModeRendered = "rendered"
	NpcPortraitModeNone     = "none"

	NpcPortraitCropBust = "bust"
	NpcPortraitCropFull = "full"
)

// npcSystem holds per-NPC runtime state owned by the App: motions, resolved
// specs, and generated portrait caches. Keyed by NPC id (facility specs use
// distinct per-city ids so their resolved specs never collide).
type npcSystem struct {
	motions      map[string]*HumanoidMotion
	resolved     map[string]data.ResolvedNpcSpec
	portraitCPUs map[string]*image.NRGBA
	portraitGPUs map[string]*ebiten.Image
}

func newNpcSystem() *npcSystem {
	n := &npcSystem{}
	n.ensure()
	return n
}

func (n *npcSystem) ensure() {
	if n.motions == nil {
		n.motions = make(map[string]*HumanoidMotion)
	}
	if n.resolved == nil {
		n.resolved = make(map[string]data.ResolvedNpcSpec)
	}
	if n.portraitCPUs == nil {
		n.portraitCPUs = make(map[string]*image.NRGBA)
	}
	if n.portraitGPUs == nil {
		n.portraitGPUs = make(map[string]*ebiten.Image)
	}
}

// npcSys lazily initializes the App's NPC system (zero-value App friendly).
func (a *App) npcSys() *npcSystem {
	if a.npcs == nil {
		a.npcs = newNpcSystem()
	}
	a.npcs.ensure()
	return a.npcs
}

func fnv1a64String(s string) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime64
	}
	return h
}

// npcPhaseShift derives a deterministic idle phase offset in [0.2, 1.2) from
// the resolved NPC seed and id. Different NPCs never breathe/blink in sync.
func npcPhaseShift(seed uint64, id string) float64 {
	mix := seed ^ fnv1a64String(id)
	return 0.2 + float64(mix%1000)/1000.0
}

// resolve returns (and caches) the deterministic resolved appearance for an NPC.
// Invalid legacy specs degrade to Appearance()-normalized avatars so rendering
// never crashes on partial data.
func (n *npcSystem) resolve(npc data.NpcSpec) data.ResolvedNpcSpec {
	n.ensure()
	if r, ok := n.resolved[npc.ID]; ok {
		return r
	}
	r, err := data.ResolveNpcSpec(npc)
	if err != nil {
		av := npc.Avatar.Appearance()
		seed := npc.Seed
		if seed == 0 {
			seed = fnv1a64String("npc|" + npc.ID + "|" + npc.RoleKey + "|" + npc.CityID)
		}
		r = data.ResolvedNpcSpec{
			Spec:          npc,
			Avatar:        av,
			Seed:          seed,
			Digest:        fmt.Sprintf("fallback-%016x", fnv1a64String(npc.ID+"|"+npc.Avatar.Outfit)),
			PresetVersion: data.NpcGenVersion,
		}
	}
	n.resolved[npc.ID] = r
	return r
}

// motion returns the per-NPC HumanoidMotion, creating it with a deterministic
// seed-derived phase and the spec's default facing on first use.
func (n *npcSystem) motion(npc data.NpcSpec) *HumanoidMotion {
	n.ensure()
	if m, ok := n.motions[npc.ID]; ok {
		return m
	}
	r := n.resolve(npc)
	seed := r.Seed
	if seed == 0 {
		seed = fnv1a64String(npc.ID + "|" + npc.RoleKey)
	}
	m := NewHumanoidMotion(npcPhaseShift(seed, npc.ID))
	m.SetFacing(FacingFromString(npc.Facing))
	n.motions[npc.ID] = m
	return m
}

// explorePose advances an NPC's facing for the explore view (turn toward the
// player when nearby, else the spec default) and returns its current pose.
func (n *npcSystem) explorePose(npc data.NpcSpec, npcTileX, npcTileY, playerTileX, playerTileY, tick int) MotionPose {
	return n.explorePoseWithAnim(npc, npcTileX, npcTileY, playerTileX, playerTileY, tick, npc.IdleAnim)
}

// explorePoseWithAnim is explorePose plus the P2-2 IdleAnim hook. The active
// animation string can come from the schedule entry's idle_anim override.
// Poses stay deterministic: triggers depend only on tick + resolved seed.
func (n *npcSystem) explorePoseWithAnim(npc data.NpcSpec, npcTileX, npcTileY, playerTileX, playerTileY, tick int, idleAnim string) MotionPose {
	m := n.motion(npc)
	if !m.IsMoving() {
		m.SetFacing(NpcFacingFor(npc, npcTileX, npcTileY, playerTileX, playerTileY))
	}
	applyNpcIdleAnim(n, npc, m, idleAnim, tick)
	return m.Pose(tick)
}

// applyNpcIdleAnim maps spec IdleAnim names onto existing HumanoidMotion clips
// (no new clips / assets required). Walk/talk timers always take precedence.
func applyNpcIdleAnim(n *npcSystem, npc data.NpcSpec, m *HumanoidMotion, idleAnim string, tick int) {
	anim := strings.ToLower(strings.TrimSpace(idleAnim))
	if anim == "" || anim == "idle" || anim == "guard" {
		return
	}
	if m.IsMoving() || m.Timer > 0 {
		return
	}
	r := n.resolve(npc)
	offset := int(r.Seed % 97)
	period := 150
	switch anim {
	case "hammer", "forge", "work", "trade", "read", "fish", "beg", "preach":
		period = 180
		if anim == "preach" {
			period = 240
		}
		if (tick+offset)%period != 0 {
			return
		}
		if anim == "hammer" || anim == "forge" {
			m.Trigger(MotionAttack, 1, 0)
		} else {
			m.Trigger(MotionTalk, 0, 0)
		}
	case "sit":
		// Fixed seated idle; keep persistent via MotionSit loop.
		if m.State != MotionSit {
			m.Trigger(MotionSit, 0, 0)
		}
	}
}

// triggerNpcWalk starts a per-NPC walk animation for a StepNPCs patrol event.
func (a *App) triggerNpcWalk(ev game.NPCMoveEvent) {
	if a == nil || a.cat == nil {
		return
	}
	npc, ok := a.cat.NPCByID[ev.NPCID]
	if !ok {
		return
	}
	m := a.npcSys().motion(npc)
	if m == nil {
		return
	}
	dx := float64(ev.ToX - ev.FromX)
	dy := float64(ev.ToY - ev.FromY)
	if !m.IsMoving() {
		m.Trigger(MotionWalk, dx, dy)
	}
}

// update advances every per-NPC motion controller once per frame.
func (n *npcSystem) update() {
	if n == nil {
		return
	}
	for _, m := range n.motions {
		if m != nil {
			m.Update()
		}
	}
}

// FacingFromString parses a spec facing string (down/right/up/left) into a
// FacingDir. Unknown/empty values default to DirDown.
func FacingFromString(s string) FacingDir {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "right", "east", "dirright":
		return DirRight
	case "up", "north", "dirup":
		return DirUp
	case "left", "west", "dirleft":
		return DirLeft
	default:
		return DirDown
	}
}

// FacingToward selects the 4-direction facing from one tile toward another.
// The dominant axis wins; ties prefer horizontal (plan §3.6).
func FacingToward(fromX, fromY, toX, toY int, fallback FacingDir) FacingDir {
	dx := toX - fromX
	dy := toY - fromY
	if dx == 0 && dy == 0 {
		return fallback
	}
	ax, ay := absInt(dx), absInt(dy)
	if ax >= ay {
		if dx < 0 {
			return DirLeft
		}
		return DirRight
	}
	if dy < 0 {
		return DirUp
	}
	return DirDown
}

// NpcFacingFor returns the facing an NPC should use this frame: its spec's
// default facing unless the player is within the 2-tile interaction radius, in
// which case it turns toward the player. Pure and deterministic.
func NpcFacingFor(npc data.NpcSpec, npcTileX, npcTileY, playerTileX, playerTileY int) FacingDir {
	base := FacingFromString(npc.Facing)
	dx := playerTileX - npcTileX
	dy := playerTileY - npcTileY
	if max(absInt(dx), absInt(dy)) <= NpcInteractRadiusTiles && (dx != 0 || dy != 0) {
		return FacingToward(npcTileX, npcTileY, playerTileX, playerTileY, base)
	}
	return base
}

// NpcPortraitKind resolves the effective portrait source mode for an NPC.
// auto (default): static Portfolio PNG when present, else rendered.
// rendered: always generated from the avatar. static: static PNG when present,
// else rendered fallback. none: no portrait.
func NpcPortraitKind(npc data.NpcSpec, hasStatic bool) string {
	switch strings.ToLower(strings.TrimSpace(npc.Portrait.Mode)) {
	case "", NpcPortraitModeAuto:
		if hasStatic {
			return NpcPortraitModeStatic
		}
		return NpcPortraitModeRendered
	case NpcPortraitModeStatic:
		if hasStatic {
			return NpcPortraitModeStatic
		}
		return NpcPortraitModeRendered
	case NpcPortraitModeRendered:
		return NpcPortraitModeRendered
	case NpcPortraitModeNone:
		return NpcPortraitModeNone
	default:
		if hasStatic {
			return NpcPortraitModeStatic
		}
		return NpcPortraitModeRendered
	}
}

func npcPortraitCrop(spec data.NpcSpec) string {
	switch strings.ToLower(strings.TrimSpace(spec.Portrait.Crop)) {
	case "full":
		return NpcPortraitCropFull
	default:
		return NpcPortraitCropBust
	}
}

func npcPortraitScale(spec data.NpcSpec) int {
	s := spec.Portrait.Scale
	if s > 2 && s <= 8 {
		return s
	}
	return NpcPortraitSourceScale
}

// NpcPortraitKey builds the cache key for a generated portrait (digest + crop +
// source scale + target size). Deterministic and independent of runtime state.
func NpcPortraitKey(resolved data.ResolvedNpcSpec, size int, crop string, scale int) string {
	if crop == "" {
		crop = NpcPortraitCropBust
	}
	if scale <= 0 {
		scale = NpcPortraitSourceScale
	}
	digest := resolved.Digest
	if digest == "" {
		digest = fmt.Sprintf("raw-%016x", fnv1a64String(fmt.Sprintf("%+v", resolved.Avatar)))
	}
	return fmt.Sprintf("npcportrait|%s|%d|%s|%d", digest, size, strings.ToLower(crop), scale)
}

// RenderNpcPortraitRGBA renders a square, deterministic NPC portrait purely on
// the CPU: RenderAvatarCPU(avatar, idle DirDown pose, scale 5) -> 320x400, then
// a nearest-neighbor crop to size x size. Default crop is "bust" (head,
// shoulders and upper torso, top y=8..80 canvas units); "full" letterboxes the
// whole figure preserving aspect ratio.
func RenderNpcPortraitRGBA(avatar data.AvatarSpec, size int, crop string) *image.NRGBA {
	return renderNpcPortraitRGBA(avatar, size, crop, NpcPortraitSourceScale)
}

func renderNpcPortraitRGBA(avatar data.AvatarSpec, size int, crop string, scale int) *image.NRGBA {
	if size <= 0 {
		size = 128
	}
	if scale <= 2 {
		scale = NpcPortraitSourceScale
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}
	src, err := RenderAvatarCPU(avatar, pose, scale)
	if err != nil || src == nil {
		return dst
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return dst
	}
	if strings.EqualFold(crop, "full") {
		// Contain the 128x160 figure inside the square with transparent bars.
		fitW := max(1, min(size, int(math.Round(float64(size)*float64(sw)/float64(sh)))))
		offX := (size - fitW) / 2
		for y := 0; y < size; y++ {
			sy := sb.Min.Y + y*sh/size
			for x := 0; x < fitW; x++ {
				sx := sb.Min.X + x*sw/fitW
				dst.SetNRGBA(offX+x, y, src.NRGBAAt(sx, sy))
			}
		}
		return dst
	}

	// Bust: square crop in canonical 128x160 canvas units, anchored to the
	// rendered silhouette top so compact/tall body types and tall headgear all
	// frame the head, face/beard and upper torso consistently. Source pixels per
	// canvas unit = sw / 128 (= scale / 2).
	pxPerUnit := float64(sw) / float64(PaperDollW)
	side := int(math.Round(76 * pxPerUnit))
	side = max(1, min(side, min(sw, sh)))
	opaqueTop := sb.Min.Y
	found := false
	for y := sb.Min.Y; y < sb.Max.Y && !found; y++ {
		for x := sb.Min.X; x < sb.Max.X; x++ {
			if src.NRGBAAt(x, y).A > 0 {
				opaqueTop = y
				found = true
				break
			}
		}
	}
	top := opaqueTop - int(math.Round(4*pxPerUnit))
	if top < 0 {
		top = 0
	}
	if top+side > sh {
		top = sh - side
	}
	left := (sw - side) / 2
	if left < 0 {
		left = 0
	}
	for y := 0; y < size; y++ {
		sy := sb.Min.Y + top + y*side/size
		for x := 0; x < size; x++ {
			sx := sb.Min.X + left + x*side/size
			dst.SetNRGBA(x, y, src.NRGBAAt(sx, sy))
		}
	}
	return dst
}

// portraitRGBA returns the cached CPU bust portrait and its cache key.
func (n *npcSystem) portraitRGBA(npc data.NpcSpec, size int) (*image.NRGBA, string) {
	n.ensure()
	if size <= 0 {
		size = 128
	}
	res := n.resolve(npc)
	crop := npcPortraitCrop(npc)
	scale := npcPortraitScale(npc)
	key := NpcPortraitKey(res, size, crop, scale)
	if im, ok := n.portraitCPUs[key]; ok {
		return im, key
	}
	im := renderNpcPortraitRGBA(res.Avatar, size, crop, scale)
	if len(n.portraitCPUs) >= NpcPortraitCacheCap {
		clear(n.portraitCPUs)
	}
	n.portraitCPUs[key] = im
	return im, key
}

// portraitGPU converts and caches the generated portrait as an Ebiten image.
func (n *npcSystem) portraitGPU(npc data.NpcSpec, size int) *ebiten.Image {
	im, key := n.portraitRGBA(npc, size)
	if im == nil {
		return nil
	}
	if g, ok := n.portraitGPUs[key]; ok {
		return g
	}
	g := ebiten.NewImageFromImage(im)
	if len(n.portraitGPUs) >= NpcPortraitCacheCap {
		clear(n.portraitGPUs)
	}
	n.portraitGPUs[key] = g
	return g
}

// npcPortrait returns the portrait image for a dialogue/screen NPC, honoring
// Portrait.Mode and static PortraitID assets.
func (a *App) npcPortrait(npc data.NpcSpec, size int) *ebiten.Image {
	hasStatic := a.assets != nil && npc.PortraitID != "" && a.assets.Portraits[npc.PortraitID] != nil
	switch NpcPortraitKind(npc, hasStatic) {
	case NpcPortraitModeStatic:
		return a.assets.Portraits[npc.PortraitID]
	case NpcPortraitModeRendered:
		return a.npcSys().portraitGPU(npc, size)
	default:
		return nil
	}
}

// facilityNpcFor resolves the service-linked NpcSpec for a city facility.
func (a *App) facilityNpcFor(cityID, kind string) (data.NpcSpec, bool) {
	if a.cat != nil {
		return a.cat.NPCForService(cityID, kind)
	}
	return data.FacilityNpcSpec(cityID, kind)
}

// servicePortrait returns the portrait for a facility service NPC: generated or
// spec static portrait first, then the legacy static PNG fallback key.
func (a *App) servicePortrait(cityID, kind, fallbackKey string, size int) *ebiten.Image {
	if spec, ok := a.facilityNpcFor(cityID, kind); ok {
		if img := a.npcPortrait(spec, size); img != nil {
			return img
		}
	}
	if a.assets != nil && fallbackKey != "" {
		return a.assets.Portraits[fallbackKey]
	}
	return nil
}

// facilityNpcDisplay is the localized text used by facility screens for their
// linked NPC (name/role + first two dialogue lines).
type facilityNpcDisplay struct {
	Name     string
	Role     string
	Greeting string
	Line     string
}

// facilityNpcDisplayFor extracts localized display strings from an NpcSpec.
func facilityNpcDisplayFor(spec data.NpcSpec, lang i18n.Lang) facilityNpcDisplay {
	d := facilityNpcDisplay{
		Name: spec.Name.Get(lang),
		Role: spec.Role.Get(lang),
	}
	if len(spec.Dialogues) > 0 {
		d.Greeting = spec.Dialogues[0].Get(lang)
		d.Line = d.Greeting
	}
	if len(spec.Dialogues) > 1 {
		d.Line = spec.Dialogues[1].Get(lang)
	}
	return d
}
