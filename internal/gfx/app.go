package gfx

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
	"github.com/silverogic/consolord/internal/ui"
)

const (
	ScreenW         = 1600
	ScreenH         = 900
	walkDuration    = 14 // 14 frames (~233ms at 60fps) for unhurried classic 16-bit RPG stride
	monWalkDuration = 14 // 14 frames (~233ms) for smooth wandering monsters
)

var (
	customSkins    = []string{"warm", "light", "tan", "bronze"}
	customFaces    = []string{"calm", "determined", "cheerful"}
	customHeads    = []string{"", "none", "straw_hat", "iron_helm", "ranger_hood", "tricorn_hat", "wizard_hat", "scholar_cap"}
	customHairCols = []string{"brown", "black", "blonde", "silver", "auburn"}
)

type combatFX struct {
	Timer   int
	MaxTime int
	Kind    string // "sword", "slash", "arrow", "dagger", "fireball", "shield", "heal"
	IsSkill bool
	DmgText string
}

type doorTransition struct {
	Active    bool
	Timer     int
	MaxTime   int
	Switched  bool
	DoorTileX int
	DoorTileY int
	HasDoor   bool
	GlowCol   color.RGBA
	Style     DoorStyle
	Action    func()
}

type worldCacheKey struct {
	cityID    string
	zone      game.ZoneType
	tod       game.TimeOfDay
	animFrame int
	monRev    int
}

var (
	colBg       = color.RGBA{0x16, 0x13, 0x11, 0xFF}
	colPanelBg  = color.RGBA{0x1F, 0x1B, 0x17, 0xFF}
	colBorder   = color.RGBA{0x5A, 0x50, 0x43, 0xFF}
	colGold     = color.RGBA{0xEB, 0xBE, 0x5E, 0xFF}
	colCream    = color.RGBA{0xF2, 0xEA, 0xD8, 0xFF}
	colMuted    = color.RGBA{0x96, 0x8E, 0x80, 0xFF}
	colRed      = color.RGBA{0xE0, 0x62, 0x6A, 0xFF}
	colAmber    = color.RGBA{0xDF, 0x9C, 0x58, 0xFF}
	colCyan     = color.RGBA{0x5E, 0xBE, 0xCA, 0xFF}
	colGreen    = color.RGBA{0x96, 0xCA, 0x72, 0xFF}
	colBarBg    = color.RGBA{0x2E, 0x28, 0x22, 0xFF}
	colSelectBg = color.RGBA{0x36, 0x2D, 0x22, 0xFF}
	colPromptBg = color.RGBA{0x12, 0x10, 0x0E, 0xFF}
)

type App struct {
	cat          *data.Catalog
	i18n         *i18n.Bundle
	assets       *Assets
	sound        *SoundEngine
	engine       *game.Engine
	paperdoll    *PaperDollComposer
	baseModel    baseRenderer
	queuedMotion MotionState
	playerMotion MotionController
	npcs         *npcSystem
	monMotions   map[[2]int]MotionController
	doorFX       doorTransition
	creating     bool
	nameBuf      string
	classCursor  int
	stylist      styling

	createErr     string
	cmdFocused    bool
	cmdBuf        string
	marketCursor  int
	invCatIdx     int
	invCursor     int
	invSlotCursor int
	invFocusEquip bool
	invPreviewDir int
	bannerText    string
	bannerTimer   int
	hideSide      bool
	monRev        int
	tick          int
	animFrame     int
	enemyFlash    int
	playerGlow    int
	fx            combatFX

	worldImg       *ebiten.Image
	terrain        *ebiten.Image
	terrainMap     *game.TileMap
	interiorImg    *ebiten.Image
	interiorMap    *game.TileMap
	interiorProps  []InteriorProp
	bldShadows     map[*ebiten.Image]*ebiten.Image
	worldW         int
	worldH         int
	lastCacheKey   worldCacheKey
	cachedEntities []ui.WorldEntity
	hdLoaded       map[string]bool
	tavernImg      *ebiten.Image
	sitSeat        game.Seat
	hasSitSeat     bool
}

func NewApp(cat *data.Catalog, bundle *i18n.Bundle, assets *Assets) *App {
	return newAppWithSound(cat, bundle, assets, NewSoundEngine())
}

func newAppWithSound(cat *data.Catalog, bundle *i18n.Bundle, assets *Assets, snd *SoundEngine) *App {
	snd.PlayBGM(TrackSelect)
	hd := make(map[string]bool)
	if assets != nil {
		for id := range assets.Buildings {
			hd["building:"+id] = true
		}
		for id := range assets.Props {
			hd["prop:"+id] = true
		}
	}
	return &App{
		cat:          cat,
		i18n:         bundle,
		assets:       assets,
		sound:        snd,
		paperdoll:    NewPaperDollComposer(),
		playerMotion: NewHumanoidMotion(0),
		npcs:         newNpcSystem(),
		monMotions:   make(map[[2]int]MotionController),
		creating:     true,
		nameBuf:      "William",
		hdLoaded:     hd,
		bldShadows:   make(map[*ebiten.Image]*ebiten.Image),
	}
}

func (a *App) Layout(_, _ int) (int, int) {
	return ScreenW, ScreenH
}

// DrawFinalScreen enforces Nearest-Neighbor filtering and integer-snapped
// translation when presenting the offscreen framebuffer to the display.
func (a *App) DrawFinalScreen(screen ebiten.FinalScreen, offscreen *ebiten.Image, geoM ebiten.GeoM) {
	op := newPixelDrawOptions()
	op.GeoM = geoM
	snapGeoMTranslation(&op.GeoM)
	screen.DrawImage(offscreen, op)
}

func (a *App) playerRenderer() CharacterRenderer {
	if a.engine == nil {
		return nil
	}
	if a.engine.Player.ClassID == "base" {
		return &a.baseModel
	}
	spec := a.engine.Player.Avatar
	if spec == (data.AvatarSpec{}) {
		spec = DefaultClassAvatar(a.engine.Player.ClassID, spec.Skin, spec.Face, spec.Head, spec.HairColor)
	}
	return &PaperDollRenderer{
		Composer:        a.paperdoll,
		Spec:            spec,
		FallbackClassID: a.engine.Player.ClassID,
	}
}

func (a *App) syncBGM() {
	if a.creating || a.engine == nil {
		a.sound.PlayBGM(TrackSelect)
		return
	}
	switch {
	case a.engine.Screen == game.ScreenCombat:
		a.sound.PlayBGM(TrackCombat)
	case a.engine.Zone == game.ZoneWilds:
		a.sound.PlayBGM(TrackWilds)
	case a.engine.Zone == game.ZoneTavern || a.engine.Screen == game.ScreenTavern:
		a.sound.PlayBGM(TrackTavern)
	case a.engine.Zone == game.ZoneChapel || a.engine.Screen == game.ScreenChapel:
		a.sound.PlayBGM(TrackChapel)
	case a.engine.CityID == "eisenberg":
		a.sound.PlayBGM(TrackEisenberg)
	case a.engine.CityID == "bruges":
		a.sound.PlayBGM(TrackBruges)
	case a.engine.CityID == "winchester":
		a.sound.PlayBGM(TrackWinchester)
	default:
		a.sound.PlayBGM(TrackTown)
	}
}

func (a *App) Update() error {
	a.tick++
	if a.tick%30 == 0 {
		a.animFrame++
	}
	if a.enemyFlash > 0 {
		a.enemyFlash--
	}
	if a.playerGlow > 0 {
		a.playerGlow--
	}
	if a.fx.Timer > 0 {
		a.fx.Timer--
	}
	if a.playerMotion != nil {
		a.playerMotion.Update()
	}
	a.npcSys().update()
	if a.doorFX.Active {
		a.doorFX.Timer--
		if !a.doorFX.Switched && a.doorFX.Timer <= a.doorFX.MaxTime/2 {
			a.doorFX.Switched = true
			if a.doorFX.Action != nil {
				a.doorFX.Action()
			}
			a.playerMotion.Trigger(MotionIdle, 0, 0)
			a.monRev++
		}
		if a.doorFX.Timer <= 0 {
			a.doorFX.Active = false
			a.doorFX.Action = nil
		}
		a.syncBGM()
		return nil
	}
	for k, mc := range a.monMotions {
		mc.Update()
		if !mc.IsMoving() && (a.engine == nil || a.engine.Zone != game.ZoneWilds) {
			delete(a.monMotions, k)
		}
	}
	if !a.creating && a.engine != nil && a.engine.Screen == game.ScreenExplore && a.tick%20 == 0 {
		// 1 in-game minute every 20 frames (0.33s) -> 3 mins/sec -> 1 full 24h day = 8 real play minutes
		a.engine.AdvanceMinutes(1)
	}
	// P2-2: advance deterministic NPC patrol waypoints and refresh the cached
	// world entities when any roster NPC moved.
	if !a.creating && a.engine != nil && a.engine.Screen == game.ScreenExplore && a.tick%70 == 0 {
		if evs := a.engine.StepNPCs(); len(evs) > 0 {
			for _, ev := range evs {
				a.triggerNpcWalk(ev)
			}
			a.monRev++
		}
	}
	// Periodically move wilds monsters via MotionController interface
	if !a.creating && a.engine != nil && a.engine.Screen == game.ScreenExplore && a.engine.Zone == game.ZoneWilds && a.tick%54 == 0 {
		evs := a.engine.StepMonsters()
		if len(evs) > 0 {
			a.monRev++
		}
		for _, ev := range evs {
			delete(a.monMotions, [2]int{ev.FromX, ev.FromY})
			mc := &MonsterMotion{PhaseShift: float64(ev.ToX + ev.ToY)}
			mc.Trigger(MotionWalk, float64(ev.ToX-ev.FromX), float64(ev.ToY-ev.FromY))
			a.monMotions[[2]int{ev.ToX, ev.ToY}] = mc
		}
	}

	// F8 toggles BGM & SFX mute anywhere
	if inpututil.IsKeyJustPressed(ebiten.KeyF8) {
		a.sound.ToggleMute()
		return nil
	}

	// Ctrl+L toggles Korean / English anywhere
	if (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) && inpututil.IsKeyJustPressed(ebiten.KeyL) {
		if a.i18n.Lang() == i18n.LangKO {
			a.i18n.SetLang(i18n.LangEN)
		} else {
			a.i18n.SetLang(i18n.LangKO)
		}
		a.sound.PlaySFX("click")
		if a.engine != nil {
			a.engine.Log(a.i18n.T("msg.lang_changed"))
		}
		return nil
	}

	var err error
	if a.creating {
		err = a.updateCreation()
	} else {
		err = a.updateGame()
	}
	a.syncBGM()
	return err
}

func (a *App) updateCreation() error {
	if a.editAppearance() {
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && a.classCursor > 0 {
		a.classCursor--
		a.sound.PlaySFX("click")
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) && a.classCursor < len(a.cat.Classes)-1 {
		a.classCursor++
		a.sound.PlaySFX("click")
		return nil
	}
	for i, k := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
		if inpututil.IsKeyJustPressed(k) && i < len(a.cat.Classes) {
			a.classCursor = i
			a.sound.PlaySFX("click")
			return nil
		}
	}
	// F1 resumes current in-progress game if returning from title
	if inpututil.IsKeyJustPressed(ebiten.KeyF1) && a.engine != nil {
		a.creating = false
		a.createErr = ""
		a.sound.PlaySFX("click")
		return nil
	}
	// F2 loads local save file
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		eng, err := game.NewEngine(a.cat, a.i18n, "Aldric", "base", 0)
		if err == nil && eng.LoadFromFile(game.DefaultSavePath()) == nil {
			eng.Log(a.i18n.T("msg.loaded"))
			a.engine = eng
			a.creating = false
			a.createErr = ""
			a.sound.PlaySFX("victory")
			return nil
		}
		a.createErr = a.i18n.T("msg.no_save")
		a.sound.PlaySFX("hit")
		return nil
	}
	// F3-F6 cycle live Paper-Doll appearance customization (Skin, Face, Hair/Hat, Hair Color)
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		a.stylist.values[9] = (a.stylist.values[9] + 1) % len(customSkins)
		a.sound.PlaySFX("click")
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF4) {
		a.stylist.values[10] = (a.stylist.values[10] + 1) % len(customFaces)
		a.sound.PlaySFX("click")
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		a.stylist.values[11] = (a.stylist.values[11] + 1) % len(customHeads)
		a.sound.PlaySFX("click")
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF6) {
		a.stylist.values[8] = (a.stylist.values[8] + 1) % len(customHairCols)
		a.sound.PlaySFX("click")
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyKPEnter) {
		cls := a.cat.Classes[a.classCursor]
		eng, err := game.NewEngine(a.cat, a.i18n, a.nameBuf, cls.ID, 0)
		if err != nil {
			a.createErr = err.Error()
			return nil
		}
		eng.Player.Avatar = a.createdAvatar(cls.ID)
		eng.SyncHeadSlotFromAvatar()
		a.engine = eng
		a.playerMotion.Trigger(MotionIdle, 0, 0)
		a.playerMotion.SetFacing(DirRight)
		a.creating = false
		a.createErr = ""
		a.sound.PlaySFX("victory")
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		runes := []rune(a.nameBuf)
		if len(runes) > 0 {
			a.nameBuf = string(runes[:len(runes)-1])
		}
		return nil
	}
	for _, r := range ebiten.AppendInputChars(nil) {
		if r >= 32 && len([]rune(a.nameBuf)) < 16 {
			a.nameBuf += string(r)
		}
	}
	return nil
}

func (a *App) updateGame() error {
	if a.cmdFocused {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.cmdFocused = false
			a.cmdBuf = ""
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyKPEnter) {
			raw := strings.TrimSpace(a.cmdBuf)
			a.cmdBuf = ""
			a.cmdFocused = false
			low := strings.ToLower(raw)
			if low == "mute" || low == "음소거" {
				a.sound.ToggleMute()
				return nil
			}
			a.engine.ExecuteCommand(raw)
			a.sound.PlaySFX("click")
			if a.engine.TitleSignal {
				a.engine.TitleSignal = false
				a.creating = true
				return nil
			}
			if a.engine.QuitSignal {
				return ebiten.Termination
			}
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
			runes := []rune(a.cmdBuf)
			if len(runes) > 0 {
				a.cmdBuf = string(runes[:len(runes)-1])
			}
			return nil
		}
		for _, r := range ebiten.AppendInputChars(nil) {
			if r >= 32 && len([]rune(a.cmdBuf)) < 56 {
				a.cmdBuf += string(r)
			}
		}
		return nil
	}

	// Open terminal command prompt via ':' or '/'
	for _, r := range ebiten.AppendInputChars(nil) {
		if r == ':' || r == '/' {
			a.cmdFocused = true
			a.cmdBuf = ""
			a.sound.PlaySFX("click")
			return nil
		}
		if r == '?' {
			a.engine.Log(a.i18n.T("msg.help"))
			a.sound.PlaySFX("click")
			return nil
		}
	}

	// Keep the player's motion in sync with seat state after commands / loads /
	// zone changes (LoadCurrentMap clears sitting, so the character stands).
	a.syncSitMotion()

	// Global [F11] fullscreen toggle
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if a.bannerTimer > 0 {
		a.bannerTimer--
	}
	if a.engine != nil && a.engine.RegionBanner != "" {
		a.bannerText = a.engine.RegionBanner
		a.bannerTimer = 165
		a.engine.RegionBanner = ""
	}

	switch a.engine.Screen {
	case game.ScreenInventory:
		a.updateInventory()
		return nil
	case game.ScreenExplore:
		sitting := a.engine.IsSitting()
		if !sitting && a.engine.Player.ClassID == "base" && !ebiten.IsKeyPressed(ebiten.KeyControl) && !ebiten.IsKeyPressed(ebiten.KeyMeta) {
			for _, binding := range actionKeys {
				if inpututil.IsKeyJustPressed(binding.key) {
					a.queuedMotion = binding.action
				}
			}
			if !a.playerMotion.IsMoving() && a.queuedMotion != MotionIdle {
				a.playerMotion.Trigger(a.queuedMotion, 0, 0)
				a.queuedMotion = MotionIdle
				return nil
			}
		}
		// [I] opens Equipment & Inventory Fitting Room
		if inpututil.IsKeyJustPressed(ebiten.KeyI) {
			a.openInventory()
			a.sound.PlaySFX("click")
			return nil
		}
		// Esc returns to Main Title Screen
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.creating = true
			a.sound.PlaySFX("click")
			return nil
		}

		prevX, prevY := a.engine.Map.PlayerX, a.engine.Map.PlayerY
		prevZone := a.engine.Zone
		prevScreen := a.engine.Screen
		prevGold := a.engine.Player.Gold
		prevCarry := a.engine.UsedCarry()
		moved := false
		// Seated: E/Enter or any movement key stands up (consumes the frame, no walk).
		standPressed := false
		if sitting {
			for _, k := range []ebiten.Key{ebiten.KeyE, ebiten.KeyEnter, ebiten.KeyKPEnter, ebiten.KeyW, ebiten.KeyArrowUp, ebiten.KeyS, ebiten.KeyArrowDown, ebiten.KeyA, ebiten.KeyArrowLeft, ebiten.KeyD, ebiten.KeyArrowRight} {
				if inpututil.IsKeyJustPressed(k) {
					standPressed = true
					break
				}
			}
			if standPressed {
				if a.engine.StandUp() {
					a.playerMotion.Trigger(MotionStand, 0, 0)
					a.sound.PlaySFX("click")
				}
				return nil
			}
		}
		// Instant zero-lag walk initiation & 4-directional facing via MotionController interface
		if !sitting && !a.playerMotion.IsMoving() {
			dxIn, dyIn := 0, 0
			if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
				a.playerMotion.SetFacing(DirUp)
				dyIn = -1
			} else if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
				a.playerMotion.SetFacing(DirDown)
				dyIn = 1
			} else if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
				a.playerMotion.SetFacing(DirLeft)
				dxIn = -1
			} else if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
				a.playerMotion.SetFacing(DirRight)
				dxIn = 1
			}
			if dxIn != 0 || dyIn != 0 {
				nx, ny := prevX+dxIn, prevY+dyIn
				if a.tryDoorStep(nx, ny) {
					return nil
				}
				a.engine.Move(dxIn, dyIn)
				moved = true
			}
		}
		if moved {
			if a.engine.Player.Gold > prevGold {
				a.sound.PlaySFX("coin")
				a.monRev++
			} else if a.engine.UsedCarry() > prevCarry {
				a.monRev++
			}
			if a.engine.Zone != prevZone || a.engine.Screen != prevScreen {
				a.playerMotion.Trigger(MotionIdle, 0, 0)
				a.monRev++
				a.sound.PlaySFX("click")
			} else {
				dx := a.engine.Map.PlayerX - prevX
				dy := a.engine.Map.PlayerY - prevY
				if dx != 0 || dy != 0 {
					movement := playerMoveState(a.engine.Zone, ebiten.IsKeyPressed(ebiten.KeyF))
					a.playerMotion.Trigger(movement, float64(dx), float64(dy))
					onStone := a.engine.Zone == game.ZoneTown || a.engine.Zone == game.ZoneTavern || a.engine.Zone == game.ZoneChapel
					if a.engine.Map != nil && a.engine.Map.PlayerY < len(a.engine.Map.Tiles) && a.engine.Map.PlayerX < len(a.engine.Map.Tiles[a.engine.Map.PlayerY]) {
						tile := a.engine.Map.Tiles[a.engine.Map.PlayerY][a.engine.Map.PlayerX]
						if tile == ',' {
							onStone = false
						}
					}
					a.sound.PlayFootstep(onStone, a.playerMotion.StepCount())
				}
			}
		}
		if !sitting && (inpututil.IsKeyJustPressed(ebiten.KeyE) || inpututil.IsKeyJustPressed(ebiten.KeyEnter)) {
			inter := a.engine.ResolveExploreInteraction()
			near := inter.Facility
			if inter.Kind == game.InteractionFacility && near != 0 {
				if near == 'T' && a.engine.Zone == game.ZoneTown {
					dx, dy, ok := a.findNearestTile('T')
					a.startDoorTransition(dx, dy, ok, color.RGBA{0xF5, 0xB8, 0x52, 0xFF}, DoorStyleTavern, a.engine.EnterTavern)
					return nil
				}
				if near == 'A' && a.engine.Zone == game.ZoneTown {
					dx, dy, ok := a.findNearestTile('A')
					a.startDoorTransition(dx, dy, ok, color.RGBA{0x9C, 0xD8, 0xF5, 0xFF}, DoorStyleChapel, a.engine.EnterChapel)
					return nil
				}
				if near == '<' && (a.engine.Zone == game.ZoneTavern || a.engine.Zone == game.ZoneChapel) {
					a.startDoorTransition(0, 0, false, color.RGBA{0xE8, 0xDC, 0xC0, 0xFF}, DoorStyleArch, a.engine.ReturnToTown)
					return nil
				}
				a.engine.Interact()
				if npc, ok := a.engine.CurrentNPC(); ok {
					if m := a.npcSys().motion(npc); m != nil {
						m.Trigger(MotionTalk, 0, 0)
					}
				}
				a.playerMotion.Trigger(MotionIdle, 0, 0)
				a.sound.PlaySFX("click")
			} else if inter.Kind == game.InteractionNPC {
				if a.engine.StartDialogueWithNPC(inter.NPC.ID) {
					if m := a.npcSys().motion(inter.NPC); m != nil {
						m.Trigger(MotionTalk, 0, 0)
					}
					a.playerMotion.Trigger(MotionIdle, 0, 0)
					a.sound.PlaySFX("click")
				}
			} else if seat, ok := a.engine.NearbySeat(facingDirName(a.playerMotion.Facing())); ok {
				if a.engine.Sit(seat.ID) {
					a.sitSeat = seat
					a.hasSitSeat = true
					a.playerMotion.SetFacing(facingDirFromName(seat.Facing))
					a.playerMotion.Trigger(MotionSit, 0, 0)
					a.sound.PlaySFX("click")
				}
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyH) {
			if a.engine.Zone == game.ZoneWilds {
				a.engine.ReturnToTown()
			} else {
				a.engine.EnterWilds()
			}
			a.playerMotion.Trigger(MotionIdle, 0, 0)
			a.sound.PlaySFX("click")
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			a.hideSide = !a.hideSide
			a.sound.PlaySFX("click")
		}

	case game.ScreenDialogue:
		if inpututil.IsKeyJustPressed(ebiten.KeyE) || inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			npc, hadNPC := a.engine.CurrentNPC()
			a.engine.AdvanceDialogue()
			if hadNPC {
				if m := a.npcSys().motion(npc); m != nil {
					m.Trigger(MotionTalk, 0, 0)
				}
			}
			a.sound.PlaySFX("click")
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.CloseDialogue()
			a.sound.PlaySFX("click")
		}

	case game.ScreenTavern:
		menu := a.engine.TavernMenu()
		for i, k := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
			if inpututil.IsKeyJustPressed(k) && i < len(menu) {
				a.engine.EatItem(menu[i].ID, true)
				a.sound.PlaySFX("eat")
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			a.engine.RestAtTavern()
			a.sound.PlaySFX("eat")
		}
		if inpututil.IsKeyJustPressed(ebiten.Key5) {
			a.engine.HearRumor()
			a.sound.PlaySFX("click")
		}
		if inpututil.IsKeyJustPressed(ebiten.Key6) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.Screen = game.ScreenExplore
			a.sound.PlaySFX("click")
		}

	case game.ScreenChapel:
		if inpututil.IsKeyJustPressed(ebiten.Key1) {
			a.engine.ChapelPray()
			a.sound.PlaySFX("eat")
		}
		if inpututil.IsKeyJustPressed(ebiten.Key2) {
			if a.engine.ChapelHeal() {
				a.sound.PlaySFX("victory")
			} else {
				a.sound.PlaySFX("hit")
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.Key3) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.Screen = game.ScreenExplore
			a.sound.PlaySFX("click")
		}

	case game.ScreenMarket:
		items := a.engine.MarketItems()
		if a.marketCursor >= len(items) && len(items) > 0 {
			a.marketCursor = len(items) - 1
		}
		if (inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW)) && a.marketCursor > 0 {
			a.marketCursor--
			a.sound.PlaySFX("click")
		}
		if (inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS)) && a.marketCursor < len(items)-1 {
			a.marketCursor++
			a.sound.PlaySFX("click")
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyB) && len(items) > 0 {
			a.engine.BuyItem(items[a.marketCursor].ID, 1)
			a.sound.PlaySFX("coin")
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyX) && len(items) > 0 {
			a.engine.SellItem(items[a.marketCursor].ID, 1)
			a.sound.PlaySFX("coin")
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyE) && len(items) > 0 {
			a.engine.EquipItem(items[a.marketCursor].ID)
			a.sound.PlaySFX("click")
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.Screen = game.ScreenExplore
			a.sound.PlaySFX("click")
		}

	case game.ScreenBoard:
		quests := a.engine.CityQuests()
		for i, k := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3} {
			if inpututil.IsKeyJustPressed(k) && i < len(quests) {
				prevGold := a.engine.Player.Gold
				a.engine.InteractQuest(quests[i])
				if a.engine.Player.Gold > prevGold {
					a.sound.PlaySFX("victory")
				} else {
					a.sound.PlaySFX("click")
				}
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.Screen = game.ScreenExplore
			a.sound.PlaySFX("click")
		}

	case game.ScreenCombat:
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			a.fx.Timer = 0
			a.enemyFlash = 0
			a.playerMotion.Trigger(MotionIdle, 0, 0)
		}
		wasCombat := a.engine.Screen == game.ScreenCombat
		prevLv := a.engine.Player.Level
		prevEnemyHP := 0
		if a.engine.Combat != nil {
			prevEnemyHP = a.engine.Combat.EnemyHP
		}
		if inpututil.IsKeyJustPressed(ebiten.Key1) {
			if a.engine.CombatAttack() {
				a.playerMotion.Trigger(MotionAttack, 1, 0)
				dmg := prevEnemyHP
				if a.engine.Combat != nil {
					dmg = max(1, prevEnemyHP-a.engine.Combat.EnemyHP)
				}
				a.enemyFlash = 14
				a.fx = combatFX{Timer: 20, MaxTime: 20, Kind: a.engine.AttackFXKind(), IsSkill: false, DmgText: fmt.Sprintf("-%d", dmg)}
				a.sound.PlaySFX("attack")
			}

		} else if inpututil.IsKeyJustPressed(ebiten.Key2) {
			// Blocked skills (no magic weapon / low stamina) only append a log
			// message: no attack motion, sound, or slash/fire FX.
			if a.engine.CombatSkill() {
				a.playerMotion.Trigger(MotionAttack, 1, 0)
				dmg := prevEnemyHP
				if a.engine.Combat != nil {
					dmg = max(1, prevEnemyHP-a.engine.Combat.EnemyHP)
				}
				a.enemyFlash = 16
				a.playerGlow = 16
				a.fx = combatFX{Timer: 22, MaxTime: 22, Kind: a.engine.AttackFXKind(), IsSkill: true, DmgText: fmt.Sprintf("-%d!", dmg)}
				a.sound.PlaySFX("skill")
			}
		} else if inpututil.IsKeyJustPressed(ebiten.Key3) {
			a.engine.CombatDefend()
			a.playerGlow = 14
			a.fx = combatFX{Timer: 14, MaxTime: 14, Kind: "shield", DmgText: "GUARD"}
			a.sound.PlaySFX("hit")
		} else if inpututil.IsKeyJustPressed(ebiten.Key4) {
			a.engine.CombatUseHealingItem()
			a.playerGlow = 14
			a.fx = combatFX{Timer: 16, MaxTime: 16, Kind: "heal", DmgText: "+HP"}
			a.sound.PlaySFX("eat")
		} else if inpututil.IsKeyJustPressed(ebiten.Key5) {
			a.engine.CombatFlee()
			a.sound.PlayFootstep(false, a.playerMotion.StepCount())
		}
		if wasCombat && a.engine.Screen != game.ScreenCombat && a.engine.Player.HP > 0 {
			a.monRev++
			if a.engine.Player.Level > prevLv {
				a.sound.PlaySFX("victory")
			} else {
				a.sound.PlaySFX("coin")
			}
		}
	}

	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(colBg)
	if a.creating {
		a.drawCreation(screen)
		return
	}
	a.drawGame(screen)
}

func creationPose() MotionPose           { return MotionPose{Frame: "idle", ScaleY: 1, Facing: DirDown} }
func battlePose(p MotionPose) MotionPose { p.Facing = DirRight; p.FacingLeft = false; return p }
func (a *App) openInventory()            { a.invPreviewDir = 0; a.engine.Screen = game.ScreenInventory }

type creationLayout struct {
	LeftPanel       image.Rectangle
	RightPanel      image.Rectangle
	ClassTitle      image.Rectangle
	PreviewFrame    image.Rectangle
	PreviewViewport image.Rectangle
	TabPrompt       image.Rectangle
	CustomRow1      image.Rectangle
	CustomRow2      image.Rectangle
	StatsRow1       image.Rectangle
	StatsRow2       image.Rectangle
	SkillTitle      image.Rectangle
	SkillDesc       image.Rectangle
}

func computeCreationLayout(screenW, screenH int) creationLayout {
	rightW := screenW / 3
	rightX := screenW - 28 - rightW
	leftPanel := image.Rect(28, 24, rightX-18, screenH-24)
	rightPanel := image.Rect(rightX, 24, rightX+rightW, screenH-24)

	// 400px inner preview viewport framed cleanly between ClassTitle and customization controls.
	frame := image.Rect(rightX+32, 78, rightX+rightW-32, 486)
	vp := image.Rect(frame.Min.X+4, frame.Min.Y+4, frame.Max.X-4, frame.Max.Y-4)

	return creationLayout{
		LeftPanel:       leftPanel,
		RightPanel:      rightPanel,
		ClassTitle:      image.Rect(rightX+24, 40, rightX+rightW-24, 72),
		PreviewFrame:    frame,
		PreviewViewport: vp,
		TabPrompt:       image.Rect(rightX+40, 500, rightX+rightW-40, 522),
		CustomRow1:      image.Rect(rightX+40, 530, rightX+rightW-40, 548),
		CustomRow2:      image.Rect(rightX+40, 554, rightX+rightW-40, 572),
		StatsRow1:       image.Rect(rightX+40, 594, rightX+rightW-40, 616),
		StatsRow2:       image.Rect(rightX+40, 626, rightX+rightW-40, 648),
		SkillTitle:      image.Rect(rightX+40, 672, rightX+rightW-40, 694),
		SkillDesc:       image.Rect(rightX+40, 704, rightX+rightW-40, screenH-44),
	}
}

// creationPreviewRect computes an integer/clean pixel scale and centered placement for a 128x160
// (or 320x400 detail) character sprite inside the 400px creation viewport.
func creationPreviewRect(spW, spH int, vp image.Rectangle, pose MotionPose) (scale, drawX, drawY float64, dst image.Rectangle) {
	if spW <= 0 || spH <= 0 || vp.Empty() {
		return 0, 0, 0, image.Rectangle{}
	}
	vpW, vpH := float64(vp.Dx()), float64(vp.Dy())
	// For canonical 128x160 sprites use clean 0.5-step scales (2.5x = 320x400, 2.0x = 256x320);
	// for 320x400 detail sprites use exact 1.0x integer scale.
	maxSc := min(vpH/float64(spH), vpW/float64(spW))
	switch {
	case spH == PaperDollH:
		scale = math.Floor(maxSc*2.0) / 2.0
		if scale < 1.0 {
			scale = maxSc
		}
	case spH <= vp.Dy() && float64(spW) <= vpW:
		scale = math.Floor(maxSc)
		if scale < 1.0 {
			scale = maxSc
		}
	default:
		scale = maxSc
	}
	dw := float64(spW) * scale
	dh := float64(spH) * scale
	bobOff := -pose.Bob*4*160/72*2.5 + footBaseline(pose)*dh/72
	drawX = math.Round(float64(vp.Min.X) + (vpW-dw)/2)
	drawY = math.Round(float64(vp.Min.Y) + (vpH-dh)/2 + bobOff)
	dst = image.Rect(int(drawX), int(drawY), int(drawX+math.Round(dw)), int(drawY+math.Round(dh)))
	return scale, drawX, drawY, dst
}

type hudLayout struct {
	TopBar     image.Rectangle
	Medallion  image.Rectangle
	HeaderArea image.Rectangle
	GaugeSlots [4]image.Rectangle
	GoldArea   image.Rectangle
	MainArea   image.Rectangle
	SidePanel  image.Rectangle
	BottomBar  image.Rectangle
}

func computeHUDLayout(screenW, screenH int, hideSide bool) hudLayout {
	topBar := image.Rect(10, 6, screenW-10, 74)
	medallion := image.Rect(18, 12, 74, 68)
	headerArea := image.Rect(86, 13, screenW-24, 34)
	// 4 evenly spaced gauge slots with generous room for KO/EN labels + 4-digit values, plus right-aligned Gold.
	gaugeSlots := [4]image.Rectangle{
		image.Rect(86, 42, 374, 62),
		image.Rect(386, 42, 684, 62),
		image.Rect(696, 42, 1004, 62),
		image.Rect(1016, 42, 1324, 62),
	}
	goldArea := image.Rect(1340, 42, screenW-24, 62)

	mainY, mainH := 80, screenH-124
	mainW := 1188
	var sidePanel image.Rectangle
	if hideSide {
		mainW = screenW - 20
	} else {
		sidePanel = image.Rect(10+mainW+10, mainY, screenW-10, mainY+mainH)
	}
	mainArea := image.Rect(10, mainY, 10+mainW, mainY+mainH)
	bottomBar := image.Rect(10, screenH-38, screenW-10, screenH-6)

	return hudLayout{
		TopBar:     topBar,
		Medallion:  medallion,
		HeaderArea: headerArea,
		GaugeSlots: gaugeSlots,
		GoldArea:   goldArea,
		MainArea:   mainArea,
		SidePanel:  sidePanel,
		BottomBar:  bottomBar,
	}
}

func (a *App) drawCreation(screen *ebiten.Image) {
	lang := a.i18n.Lang()
	lay := computeCreationLayout(ScreenW, ScreenH)
	rightX := lay.RightPanel.Min.X
	rightW := lay.RightPanel.Dx()
	drawMedievalPanel(screen, lay.LeftPanel.Min.X, lay.LeftPanel.Min.Y, lay.LeftPanel.Dx(), lay.LeftPanel.Dy(), colPanelBg, true)
	drawMedievalPanel(screen, lay.RightPanel.Min.X, lay.RightPanel.Min.Y, lay.RightPanel.Dx(), lay.RightPanel.Dy(), colPanelBg, false)

	a.drawText(screen, "CONSOLORD", 60, 46, 36, colGold)
	a.drawText(screen, a.i18n.T("app.subtitle"), 60, 94, 18, colMuted)
	a.drawText(screen, a.i18n.T("app.create_prompt"), 60, 130, 17, colCream)

	// Name input field
	a.drawText(screen, a.i18n.T("app.name_label")+":", 60, 170, 18, colGold)
	drawBox(screen, 148, 162, 310, 34, colPromptBg, colGold)
	cursor := ""
	if (a.tick/25)%2 == 0 {
		cursor = "_"
	}
	a.drawTextClipped(screen, a.nameBuf+cursor, 160, 170, 288, 18, colCream)

	a.drawText(screen, a.i18n.T("app.class_label"), 60, 218, 17, colGold)

	for i, cls := range a.cat.Classes {
		y := 264 + i*122
		bg := colPanelBg
		border := colBorder
		if i == a.classCursor {
			bg = colSelectBg
			border = colGold
		}
		drawBox(screen, 56, y, rightX-102, 110, bg, border)
		var cardRend CharacterRenderer = &a.baseModel
		if cls.ID != "base" {
			cardRend = &PaperDollRenderer{
				Composer:        a.paperdoll,
				Spec:            a.creationCardSpec(cls.ID),
				FallbackClassID: cls.ID,
			}
		}
		cardSp := cardRend.Render(creationPose())
		if cardSp != nil {
			cardSc := snapPixelScale(70.4, float64(max(1, cardSp.Bounds().Dy())), false)
			card := newPixelDrawOptions()
			card.GeoM.Scale(cardSc, cardSc)
			card.GeoM.Translate(float64(rightX-156), float64(y+16))
			snapGeoMTranslation(&card.GeoM)
			screen.DrawImage(cardSp, card)
		}
		titleCol := colCream
		if i == a.classCursor {
			titleCol = colGold
		}
		textW := rightX - 250
		a.drawTextClipped(screen, fmt.Sprintf("[%d] %s   HP:%d  STM:%d  BAG:%d  GOLD:%dG",
			i+1, cls.Name.Get(lang), cls.BaseHP, cls.BaseStamina, cls.BaseCarry, cls.StartingGold),
			72, y+14, textW, 17, titleCol)
		a.drawTextClipped(screen, cls.Desc.Get(lang), 72, y+46, textW, 14, colMuted)
		a.drawTextClipped(screen, fmt.Sprintf("★ %s: %s", cls.Skill.Name.Get(lang), cls.Skill.Desc.Get(lang)),
			72, y+76, textW, 14, colAmber)
	}

	if a.createErr != "" {
		a.drawTextClipped(screen, a.createErr, 60, ScreenH-124, rightX-110, 15, colRed)
	}

	soundLabel := "♪ ON"
	if a.sound.IsMuted() {
		soundLabel = "♪ OFF"
	}
	footer := "[Enter] Start  |  [F2] Load Save  |  [Ctrl+L] KO/EN  |  [F8] " + soundLabel
	if a.engine != nil {
		footer = a.i18n.Pick("[F1] 이어하기  |  ", "[F1] Continue  |  ") + footer
	}
	a.drawTextClipped(screen, footer, 60, ScreenH-80, rightX-110, 15, colMuted)

	// Right live HD Paper-Doll preview via CharacterRenderer & MotionController interfaces
	sel := a.cat.Classes[a.classCursor]
	titleW := a.measureWidth(sel.Name.Get(lang), 26)
	a.drawText(screen, sel.Name.Get(lang), lay.ClassTitle.Min.X+max(0, (lay.ClassTitle.Dx()-int(titleW))/2), lay.ClassTitle.Min.Y, 26, colGold)

	// Framed 400px character preview viewport
	pf := lay.PreviewFrame
	drawBox(screen, pf.Min.X, pf.Min.Y, pf.Dx(), pf.Dy(), color.RGBA{0x1D, 0x24, 0x1D, 0xFF}, colBorder)

	previewSpec := a.createdAvatar(sel.ID)
	previewPose := a.stylist.preview(a.tick)

	baseSpec := a.stylist.undress(previewSpec)
	var previewRend CharacterRenderer = &PaperDollRenderer{Composer: a.paperdoll, Spec: baseSpec, FallbackClassID: sel.ID}
	if a.stylist.open && !a.stylist.hide {
		previewRend = &PaperDollRenderer{Composer: a.paperdoll, Spec: previewSpec, FallbackClassID: sel.ID}
	}
	baldPreview := sel.ID == "base" && !a.stylist.open
	if baldPreview {
		previewRend = &a.baseModel
	}
	if sp := renderDetail(previewRend, previewPose); sp != nil {
		sw, sh := sp.Bounds().Dx(), sp.Bounds().Dy()
		sc, drawX, drawY, _ := creationPreviewRect(sw, sh, lay.PreviewViewport, previewPose)
		if sc > 0 {
			vp := screen.SubImage(lay.PreviewViewport).(*ebiten.Image)
			op := newPixelDrawOptions()
			op.GeoM.Scale(sc, sc*previewPose.ScaleY)
			if previewPose.FacingLeft {
				op.GeoM.Scale(-1, 1)
				op.GeoM.Translate(float64(sw)*sc, 0)
			}
			op.GeoM.Translate(drawX, drawY)
			snapGeoMTranslation(&op.GeoM)
			vp.DrawImage(sp, op)
		}
	}
	if a.stylist.open {
		a.drawStylist(screen, rightX, rightW)
		return
	}
	if sel.ID == "base" {
		a.drawText(screen, a.i18n.Pick("민머리 기본형 · 빈손 모션", "Base model · empty hands"), rightX+40, 490, 18, colGold)
		a.drawText(screen, a.i18n.Pick("WASD 이동   F 달리기   C 앉기", "WASD Move   F Run   C Sit"), rightX+40, 523, 16, colCream)
		a.drawText(screen, a.i18n.Pick("J 베기   K 쏘기   L 당기기   P 눕기", "J Slash   K Shoot   L Pull   P Lie"), rightX+40, 552, 15, colCream)
		a.drawText(screen, fmt.Sprintf("STR %d   AGI %d   VIT %d", sel.Stats.STR, sel.Stats.AGI, sel.Stats.VIT), rightX+68, 602, 17, colCream)
		a.drawText(screen, fmt.Sprintf("INT %d   CHA %d", sel.Stats.INT, sel.Stats.CHA), rightX+120, 636, 17, colCream)
		a.drawTextClipped(screen, "★ "+sel.Skill.Name.Get(lang), rightX+40, 702, rightW-80, 17, colGold)
		a.drawTextWrapped(screen, sel.Skill.Desc.Get(lang), rightX+40, 738, rightW-80, 15, 22, colMuted)
		return
	}
	a.drawTextClipped(screen, a.i18n.Pick("[Tab] 체형 · 얼굴 · 수염 · 장비", "[Tab] Body, face, beard & gear"), lay.TabPrompt.Min.X, lay.TabPrompt.Min.Y, lay.TabPrompt.Dx(), 17, colGold)
	// Live F3-F6 Paper-Doll customization bar
	headLabel := customHeads[a.stylist.values[11]]
	if headLabel == "" {
		headLabel = a.i18n.Pick("기본", "default")
	}
	a.drawTextClipped(screen, fmt.Sprintf("[F3] %s:%s  [F4] %s:%s",
		a.i18n.Pick("피부", "Skin"), customSkins[a.stylist.values[9]],
		a.i18n.Pick("표정", "Face"), customFaces[a.stylist.values[10]]), lay.CustomRow1.Min.X, lay.CustomRow1.Min.Y, lay.CustomRow1.Dx(), 13, colCyan)
	a.drawTextClipped(screen, fmt.Sprintf("[F5] %s:%s  [F6] %s:%s",
		a.i18n.Pick("머리", "Head"), headLabel,
		a.i18n.Pick("색상", "Hair"), customHairCols[a.stylist.values[8]]), lay.CustomRow2.Min.X, lay.CustomRow2.Min.Y, lay.CustomRow2.Dx(), 13, colAmber)

	stats1 := fmt.Sprintf("STR %d   AGI %d   VIT %d", sel.Stats.STR, sel.Stats.AGI, sel.Stats.VIT)
	s1W := int(a.measureWidth(stats1, 17))
	a.drawText(screen, stats1, lay.StatsRow1.Min.X+max(0, (lay.StatsRow1.Dx()-s1W)/2), lay.StatsRow1.Min.Y, 17, colCream)
	stats2 := fmt.Sprintf("INT %d   CHA %d", sel.Stats.INT, sel.Stats.CHA)
	s2W := int(a.measureWidth(stats2, 17))
	a.drawText(screen, stats2, lay.StatsRow2.Min.X+max(0, (lay.StatsRow2.Dx()-s2W)/2), lay.StatsRow2.Min.Y, 17, colCream)
	a.drawTextClipped(screen, "★ "+sel.Skill.Name.Get(lang), lay.SkillTitle.Min.X, lay.SkillTitle.Min.Y, lay.SkillTitle.Dx(), 17, colGold)
	a.drawTextWrapped(screen, sel.Skill.Desc.Get(lang), lay.SkillDesc.Min.X, lay.SkillDesc.Min.Y, lay.SkillDesc.Dx(), 15, 22, colMuted)
}

func (a *App) drawGame(screen *ebiten.Image) {
	e := a.engine
	lang := a.i18n.Lang()
	city := e.CurrentCity()
	cls := e.CurrentClass()
	hud := computeHUDLayout(ScreenW, ScreenH, a.hideSide && e.Screen == game.ScreenExplore)

	// Top Medieval HUD Bar (68px) with Live Paper-Doll Portrait Medallion
	drawMedievalPanel(screen, hud.TopBar.Min.X, hud.TopBar.Min.Y, hud.TopBar.Dx(), hud.TopBar.Dy(), colPanelBg, true)
	if pr := a.playerRenderer(); pr != nil {
		medPose := MotionPose{Frame: "idle", ScaleY: 1.0, Facing: DirDown}
		drawHeroMedallion(screen, pr.Render(medPose), hud.Medallion.Min.X, hud.Medallion.Min.Y, hud.Medallion.Dx())
	}

	zoneLabel := a.i18n.T("loc.town")
	switch e.Zone {
	case game.ZoneWilds:
		zoneLabel = city.WildsName.Get(lang)
	case game.ZoneTavern:
		zoneLabel = a.i18n.T("loc.tavern")
	case game.ZoneChapel:
		zoneLabel = a.i18n.T("loc.chapel")
	}
	dayClock := fmt.Sprintf("DAY %d · %s (%s)", e.Day, e.ClockString(), a.i18n.T(e.Time.Key()))
	header := fmt.Sprintf("%s  ·  %s %s   |   %s   |   %s :: %s",
		e.Player.Name, cls.Name.Get(lang), a.i18n.T("stat.level", e.Player.Level),
		dayClock,
		city.Name.Get(lang), zoneLabel)

	// Right-aligned Medieval Shortcut Badges
	sndState := "♪ ON"
	if a.sound.IsMuted() {
		sndState = "♪ OFF"
	}
	topRight := fmt.Sprintf("[I] %s  ·  [F11] %s  ·  [F8] %s  ·  [Esc] %s",
		a.i18n.Pick("장비/가방", "Gear"), a.i18n.Pick("전체화면", "Full"), sndState, a.i18n.Pick("타이틀", "Title"))
	trW := int(a.measureWidth(topRight, 14))
	trX := hud.HeaderArea.Max.X - trW
	headerMaxW := max(120, trX-20-hud.HeaderArea.Min.X)
	a.drawTextClipped(screen, header, hud.HeaderArea.Min.X, hud.HeaderArea.Min.Y, headerMaxW, 17, colGold)
	a.drawText(screen, topRight, trX, hud.HeaderArea.Min.Y+2, 14, colMuted)

	// Stat Bars Row — 4 gauges (HP, Hunger, Stamina, EXP) + Gold
	a.drawGauge(screen, hud.GaugeSlots[0].Min.X, 44, 132, 16, a.i18n.T("stat.hp"), e.Player.HP, e.Player.MaxHP, colRed)
	a.drawGauge(screen, hud.GaugeSlots[1].Min.X, 44, 132, 16, a.i18n.T("stat.hunger"), e.Player.Hunger, e.Player.MaxHunger, colAmber)
	a.drawGauge(screen, hud.GaugeSlots[2].Min.X, 44, 132, 16, a.i18n.T("stat.stamina"), e.Player.Stamina, e.Player.MaxStamina, colCyan)
	a.drawGauge(screen, hud.GaugeSlots[3].Min.X, 44, 136, 16, "EXP", e.Player.EXP, e.Player.NextEXP, color.RGBA{0xA8, 0x7A, 0xE6, 0xFF})
	goldTxt := fmt.Sprintf("● %s: %dG", a.i18n.T("stat.gold"), e.Player.Gold)
	gw := int(a.measureWidth(goldTxt, 16))
	a.drawText(screen, goldTxt, max(hud.GoldArea.Min.X, hud.GoldArea.Max.X-gw), 43, 16, colGold)

	// Main Area + Side Panel (~74% expansive map viewport; slim bottom bar gives +24px taller map!)
	mainX, mainY, mainW, mainH := hud.MainArea.Min.X, hud.MainArea.Min.Y, hud.MainArea.Dx(), hud.MainArea.Dy()
	drawMedievalPanel(screen, mainX, mainY, mainW, mainH, colPanelBg, false)

	switch e.Screen {
	case game.ScreenExplore:
		a.drawExplore(screen, mainX, mainY, mainW, mainH)
	case game.ScreenDialogue:
		a.drawExplore(screen, mainX, mainY, mainW, mainH)
		a.drawDialogue(screen, mainX, mainY, mainW, mainH)
	case game.ScreenInventory:
		a.drawInventory(screen, mainX, mainY, mainW, mainH)
	case game.ScreenTavern:
		a.drawTavern(screen, mainX, mainY, mainW, mainH)
	case game.ScreenChapel:
		a.drawChapel(screen, mainX, mainY, mainW, mainH)
	case game.ScreenMarket:
		a.drawMarket(screen, mainX, mainY, mainW, mainH)
	case game.ScreenBoard:
		a.drawBoard(screen, mainX, mainY, mainW, mainH)
	case game.ScreenCombat:
		a.drawCombat(screen, mainX, mainY, mainW, mainH)
	}

	if !hud.SidePanel.Empty() {
		a.drawSidePanel(screen, hud.SidePanel.Min.X, hud.SidePanel.Min.Y, hud.SidePanel.Dx(), hud.SidePanel.Dy())
	}

	// Bottom Slim Medieval Hotkey Ribbon (34px) — expands cleanly into Command Prompt only when ':' or '/' is pressed
	barY := hud.BottomBar.Min.Y
	drawMedievalPanel(screen, hud.BottomBar.Min.X, barY, hud.BottomBar.Dx(), hud.BottomBar.Dy(), colPromptBg, a.cmdFocused)
	if a.cmdFocused {
		promptPrefix := fmt.Sprintf("%s@%s:~$ ", strings.ToLower(e.Player.Name), e.CityID)
		a.drawText(screen, promptPrefix, 24, barY+7, 16, colGreen)
		prefixW := int(a.measureWidth(promptPrefix, 16))
		cursor := ""
		if (a.tick/22)%2 == 0 {
			cursor = "_"
		}
		a.drawTextClipped(screen, a.cmdBuf+cursor, 24+prefixW+2, barY+7, ScreenW-60-prefixW, 16, colCream)
	} else {
		hintKey := "hint." + string(e.Screen)
		hintText := a.i18n.T(hintKey)
		if e.Screen == game.ScreenInventory {
			hintText = a.i18n.Pick("[Tab] 슬롯/가방 전환  [↑↓] 선택  [1-4 / ←→] 카테고리  [Q/E] 방향 회전  [Enter] 장착/사용  [U] 해제  [I/Esc] 닫기",
				"[Tab] Slots/Bag  [Up/Down] Select  [1-4 / Left/Right] Tab  [Q/E] Rotate  [Enter] Equip/Use  [U] Unequip  [I/Esc] Close")
		} else if e.Screen == game.ScreenExplore {
			runHint := ""
			if playerCanRun(e.Zone) {
				runHint = a.i18n.Pick("[F] 달리기   ", "[F] Run   ")
			}
			hintText = a.i18n.Pick("[WASD/방향키] 이동 (성문으로 다른 마을 연결)   [E] 대화/입장   [I] 장비/가방   ",
				"[WASD/Arrows] Move (Walk gates to travel)   [E] Interact   [I] Gear/Bag   ") +
				runHint +
				a.i18n.Pick("[C/J/K/L/P] 동작   [F11] 전체화면   [:] 명령어",
					"[C/J/K/L/P] Actions   [F11] Fullscreen   [:] Command")
		}
		a.drawTextClipped(screen, hintText, 24, barY+8, ScreenW-48, 14, colCream)
	}
}

func footBaseline(p MotionPose) float64 {
	if p.FootShift != (PartOffset{}) {
		return 6 * 72.0 / 160
	}
	return 0
}

// seatedPlayerBob returns the explore bob offset for the player draw entry.
// Chairs/standing keep the standard -4 (sprite box bottom 4px below groundY);
// pew seats cancel it so the seated box bottom lands on the bench baseline and
// the tucked feet stay hidden behind the pew back plinth while the (FootY,
// layer) sort still slots the player between the back (-1) and front (+1)
// layers.
func seatedPlayerBob(pPose MotionPose, scale float64, seatedAtSeat bool, seat game.Seat) float64 {
	bob := pPose.Bob*scale - footBaseline(pPose) - 4
	if seatedAtSeat && seat.Kind == game.SeatPew {
		bob += 4
	}
	return bob
}

// drawSortLess orders the explore draw list by (groundY, layer): world depth
// first, then prop layer (-1 chair back, 0 actor, +1 chair front) at equal depth.
func drawSortLess(groundYA float64, layerA int, groundYB float64, layerB int) bool {
	if groundYA != groundYB {
		return groundYA < groundYB
	}
	return layerA < layerB
}
func (a *App) drawExplore(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine

	const scale = 4.0                                      // one screen pixel per HD terrain pixel
	const ratio = float64(HDTilePx) / float64(ui.TileSize) // 4.0
	innerX, innerY := x+10, y+10
	innerW, innerH := w-20, h-46

	// Cache the entire zone HD 32x32 tilemap offscreen on GPU independent of player position
	animFrame := a.animFrame
	interior := e.Zone == game.ZoneTavern || e.Zone == game.ZoneChapel
	if interior {
		animFrame = 0 // interiors are fully baked; no water/prop animation
	}
	cacheKey := worldCacheKey{
		cityID:    e.CityID,
		zone:      e.Zone,
		tod:       e.Time,
		animFrame: animFrame,
		monRev:    a.monRev,
	}
	useHDTiles := a.assets != nil && len(a.assets.Tiles) >= 12
	if a.worldImg == nil || a.lastCacheKey != cacheKey || (useHDTiles && a.terrainMap != e.Map) {
		rgba, entities := ui.RenderFullMapRGBAWithHD(e, a.animFrame, a.hdLoaded)
		a.worldW, a.worldH = rgba.Bounds().Dx(), rgba.Bounds().Dy()
		if useHDTiles && e.Map != nil {
			hdW, hdH := e.Map.Width*HDTilePx, e.Map.Height*HDTilePx
			if a.worldImg == nil || a.worldImg.Bounds().Dx() != hdW || a.worldImg.Bounds().Dy() != hdH {
				a.worldImg = ebiten.NewImage(hdW, hdH)
			}
			if a.terrainMap != e.Map {
				a.terrainMap = e.Map
				if !interior {
					a.terrain = a.assets.ground.bake(e.Map, e.Zone == game.ZoneWilds, e.CityID)
					if e.Zone != game.ZoneWilds || e.CityID == "alderbury" || e.CityID == "bruges" {
						dressGround(a.terrain, e.Map, a.assets.Props)
					}
				}
			}
			if interior {
				// Bake floor/walls/rugs/lighting once per map; furniture sprites are
				// emitted as Y-sorted drawList entries below so the player passes
				// correctly in front of/behind tables, pews, the bar and altar.
				if a.interiorMap != e.Map {
					a.interiorMap = e.Map
					a.interiorImg = ebiten.NewImageFromImage(RenderHDInteriorRGBA(e.Map, e.Zone))
					a.interiorProps = InteriorProps(e.Map, e.Zone)
				}
				a.worldImg.Clear()
				a.worldImg.DrawImage(a.interiorImg, newPixelDrawOptions())
			} else {
				a.interiorProps = nil
				RenderHDTilemapGPU(a.worldImg, e, a.assets.Tiles, a.animFrame, a.terrain)
			}
		} else {
			if a.worldImg == nil || a.worldImg.Bounds().Dx() != a.worldW || a.worldImg.Bounds().Dy() != a.worldH {
				a.worldImg = ebiten.NewImage(a.worldW, a.worldH)
			}
			a.worldImg.WritePixels(rgba.Pix)
		}
		a.cachedEntities = entities
		a.lastCacheKey = cacheKey
	}

	// Player's exact smooth interpolated position via MotionController interface
	pPose := a.playerMotion.Pose(a.tick)
	playerWorldX := float64(e.Map.PlayerX*ui.TileSize+ui.TileSize/2) + pPose.OffsetX
	playerWorldY := float64(e.Map.PlayerY*ui.TileSize+ui.TileSize/2) + pPose.OffsetY

	// Sub-pixel smooth camera tracking playerWorldX/Y
	viewW := float64(innerW) / scale
	viewH := float64(innerH) / scale
	worldW := float64(a.worldW)
	worldH := float64(a.worldH)
	camX := playerWorldX - viewW/2
	camY := playerWorldY - viewH/2
	if worldW <= viewW {
		camX = -(viewW - worldW) / 2
	} else {
		camX = math.Max(0, math.Min(camX, worldW-viewW))
	}
	if worldH <= viewH {
		camY = -(viewH - worldH) / 2
	} else {
		camY = math.Max(0, math.Min(camY, worldH-viewH))
	}

	camX = math.Round(camX*scale) / scale
	camY = math.Round(camY*scale) / scale
	// Clip strictly inside the explore viewport
	vp := screen.SubImage(image.Rect(innerX, innerY, innerX+innerW, innerY+innerH)).(*ebiten.Image)
	vector.DrawFilledRect(vp, float32(innerX), float32(innerY), float32(innerW), float32(innerH), colBg, false)

	op := newPixelDrawOptions()
	if useHDTiles {
		op.GeoM.Translate(-camX*ratio, -camY*ratio)
		op.GeoM.Scale(scale/ratio, scale/ratio)
	} else {
		op.GeoM.Translate(-camX, -camY)
		op.GeoM.Scale(scale, scale)
	}
	op.GeoM.Translate(float64(innerX), float64(innerY))
	snapGeoMTranslation(&op.GeoM)
	vp.DrawImage(a.worldImg, op)
	if useHDTiles {
		drawRipples(vp, e.Map, camX, camY, scale, a.tick)
	}

	type drawEnt struct {
		sp           *ebiten.Image
		targetH      float64
		scaleY       float64
		anchorX      float64 // horizontal sprite anchor fraction (0.5 = center, 0.325 = tavern doorway)
		flip         bool
		footX        float64
		groundY      float64
		bob          float64
		monster      bool
		tree         bool
		id           string
		tileX        int
		tileY        int
		glow         bool
		lantern      bool
		isBuilding   bool
		variant      int
		nightFx      bool
		interiorProp bool
		layer        int
	}
	drawList := make([]drawEnt, 0, len(a.cachedEntities)+1)

	// Seated anchor: use the seat's FootX/FootY so the character sits exactly
	// between the chair back (layer -1) and chair front (layer +1). The pose
	// stays anchored during the short MotionStand transition.
	seat, hasSeat := e.SittingSeat()
	if !hasSeat && a.hasSitSeat && (pPose.Action == MotionSit || pPose.Action == MotionStand) {
		seat, hasSeat = a.sitSeat, true
	}
	seatedAtSeat := hasSeat && (e.IsSitting() || pPose.Action == MotionSit || pPose.Action == MotionStand)

	// Add player via unified CharacterRenderer + MotionController interface
	if pr := a.playerRenderer(); pr != nil {
		if pSp := pr.Render(pPose); pSp != nil {
			pWorldFootX := float64(e.Map.PlayerX*ui.TileSize+4) + pPose.OffsetX
			pWorldFootY := float64(e.Map.PlayerY*ui.TileSize+7) + pPose.OffsetY
			// During Phase 1 of entering a building door, step gently into the open doorway
			if a.doorFX.Active && a.doorFX.HasDoor && !a.doorFX.Switched && a.doorFX.MaxTime > 0 {
				half := float64(a.doorFX.MaxTime) / 2.0
				p := float64(a.doorFX.MaxTime-a.doorFX.Timer) / half
				pWorldFootY -= p * 6.0
			}
			pFootX := float64(innerX) + (pWorldFootX-camX)*scale
			pGroundY := float64(innerY) + (pWorldFootY-camY)*scale + 2
			if seatedAtSeat {
				pFootX = float64(innerX) + seat.SitFootX - camX*ratio
				pGroundY = float64(innerY) + seat.SitFootY - camY*ratio
			}
			// Standing/walking players draw their box bottom 4px below groundY
			// (bob = -4). Pew seats sit on the bench baseline instead so tucked
			// feet stay hidden behind the pew back plinth while the layer tie
			// (back -1 < player 0 < front +1) still holds at FootY.
			playerBob := seatedPlayerBob(pPose, scale, seatedAtSeat, seat)
			drawList = append(drawList, drawEnt{
				sp:      pSp,
				targetH: 72,
				scaleY:  pPose.ScaleY,
				anchorX: 0.5,
				flip:    pPose.FacingLeft,
				footX:   pFootX,
				groundY: pGroundY,
				bob:     playerBob,
				nightFx: false,
			})
		}
	}

	// Add monsters, NPCs, HD buildings, and HD props for true 2.5D Y-Depth sorting (strict uniform aspect ratio sx == sy)
	for _, ent := range a.cachedEntities {
		if useHDTiles && interior && ent.Kind != "npc" {
			// HD interiors use InteriorProps below instead of the legacy
			// mapview prop entities, so furniture is never drawn twice.
			// Roster NPC actors still render from cached entities.
			continue
		}
		switch ent.Kind {
		case "player":
			continue
		case "building":
			variant := BuildingVariantForTile(ent.ID, e.CityID, ent.TileX, ent.TileY)
			sp := a.buildingSprite(e.CityID, ent.ID, variant)
			if ent.ID == "market" && ent.TileX >= 29 {
				sp = a.assets.Props["stall"]
				variant = 0
			}
			if sp == nil {
				continue
			}
			drawList = append(drawList, drawEnt{
				sp:         sp,
				targetH:    hdBuildingHeight(ent.ID),
				scaleY:     1.0,
				anchorX:    hdBuildingAnchorX(ent.ID),
				footX:      float64(innerX) + (float64(ent.ScreenX)-camX)*scale,
				groundY:    float64(innerY) + (float64(ent.ScreenY)-camY)*scale + 2,
				isBuilding: true, variant: variant, id: ent.ID, tileX: ent.TileX, tileY: ent.TileY,
				nightFx: ent.ID != "smithy" && ent.ID != "tavern" && ent.ID != "chapel",
			})
		case "npc":
			npc, ok := e.Cat.NPCByID[ent.ID]
			if !ok {
				continue
			}
			// P1-1: per-NPC motion (seed-derived idle phase), 4-direction facing
			// (spec default, turning toward the player within 2 tiles), and
			// night tint via the shared nightFx draw pass.
			sys := a.npcSys()
			resolved := sys.resolve(npc)
			avatar := data.NpcAvatarAt(resolved.Avatar, npc, e.DayMinutes)
			idleAnim := npc.IdleAnim
			if st, ok := e.NPCStates[ent.ID]; ok && st.IdleAnim != "" {
				idleAnim = st.IdleAnim
			}
			pose := sys.explorePoseWithAnim(npc, ent.TileX, ent.TileY, e.Map.PlayerX, e.Map.PlayerY, a.tick, idleAnim)
			var npcRend CharacterRenderer = &PaperDollRenderer{Composer: a.paperdoll, Spec: avatar}
			sp := npcRend.Render(pose)
			if sp == nil {
				continue
			}
			npcFootX := float64(innerX) + (float64(ent.ScreenX)-camX)*scale
			npcGroundY := float64(innerY) + (float64(ent.ScreenY)-camY)*scale + 2
			drawList = append(drawList, drawEnt{
				sp:      sp,
				targetH: 72,
				scaleY:  pose.ScaleY,
				anchorX: 0.5,
				// PaperDollComposer maps DirLeft to DirRight and callers mirror.
				flip:    pose.Facing == DirLeft,
				footX:   npcFootX,
				groundY: npcGroundY,
				bob:     pose.Bob*scale - 4,
				nightFx: true,
				id:      npc.ID,
			})
		case "prop":
			tree := ent.ID == "tree"
			if tree {
				options := []string{"oak", "fir", "lime", "spruce", "oak", "fir"}
				if e.Zone == game.ZoneTown {
					options = []string{"oak", "apple", "blossom", "oak", "willow", "oak"}
				}
				ent.ID = options[tileHash(ent.TileX, ent.TileY)%len(options)]
			}
			if ent.ID == "ruin_pillar" && e.CityID == "alderbury" {
				ent.ID = "arch"
			}
			ent.ID = regionalProp(ent.ID, e, ent.TileX, ent.TileY)
			sp := a.assets.Props[ent.ID]
			if sp == nil {
				continue
			}
			drawList = append(drawList, drawEnt{
				sp:   sp,
				tree: tree, id: ent.ID, targetH: hdPropHeight(ent.ID),
				lantern: ent.ID == "lantern",
				glow:    ent.ID == "candles" || ent.ID == "crystal" || ent.ID == "statue" || ent.ID == "campfire" || ent.ID == "fountain" || ent.ID == "lantern" || ent.ID == "tavern_hearth",
				scaleY:  1.0,
				anchorX: 0.5,
				footX:   float64(innerX) + (float64(ent.ScreenX)-camX)*scale,
				groundY: float64(innerY) + (float64(ent.ScreenY)-camY)*scale + 2,
				nightFx: ent.ID != "campfire" && !strings.HasPrefix(ent.ID, "tavern_") && !strings.HasPrefix(ent.ID, "chapel_"),
			})
		default: // "monster"
			sp := a.assets.Monsters[ent.ID]
			if sp == nil {
				continue
			}
			var mPose MotionPose
			if mc, ok := a.monMotions[[2]int{ent.TileX, ent.TileY}]; ok {
				mPose = mc.Pose(a.tick)
			} else {
				mPose = (&MonsterMotion{PhaseShift: float64(ent.TileX + ent.TileY)}).Pose(a.tick)
				if (a.animFrame+ent.TileX+ent.TileY)%3 == 0 {
					mPose.Frame = "move"
				}
			}
			if mPose.Frame == "move" {
				if mv := a.assets.MonsterMove[ent.ID]; mv != nil {
					sp = mv
				}
			}
			mWorldFootX := float64(ent.ScreenX) + mPose.OffsetX
			mWorldFootY := float64(ent.ScreenY) + mPose.OffsetY
			drawList = append(drawList, drawEnt{
				sp:      sp,
				targetH: 54, monster: true,
				scaleY:  mPose.ScaleY,
				anchorX: 0.5,
				flip:    mPose.FacingLeft,
				footX:   float64(innerX) + (mWorldFootX-camX)*scale,
				groundY: float64(innerY) + (mWorldFootY-camY)*scale + 2,
				nightFx: true,
			})
		}
	}

	// HD interior furniture: Y-sorted against the player/entities by FootY,
	// with Layer (-1 chair back / 0 actor / +1 chair front) breaking ties.
	if useHDTiles && interior && len(a.interiorProps) > 0 {
		for _, ip := range a.interiorProps {
			sp := a.assets.Props[ip.ID]
			if sp == nil {
				continue
			}
			ax := ip.AnchorX
			if ax <= 0 {
				ax = 0.5
			}
			drawList = append(drawList, drawEnt{
				sp:           sp,
				targetH:      ip.TargetH,
				scaleY:       1.0,
				anchorX:      ax,
				flip:         ip.Flip,
				footX:        float64(innerX) + ip.FootX - camX*ratio,
				groundY:      float64(innerY) + ip.FootY - camY*ratio,
				id:           ip.ID,
				interiorProp: true,
				layer:        ip.Layer,
			})
		}
	}

	// Chapel P1: bishop actor on the dais (marker B), Y-sorted with the pulpit
	// prop and the player. groundY includes the dais elevation so the bishop
	// (146) draws before the pulpit (190) and the player on the steps (222).
	if useHDTiles && e.Zone == game.ZoneChapel {
		if bishop, ok := ChapelBishopAt(e.Map); ok && a.paperdoll != nil {
			pose := ChapelBishopPose(a.tick)
			sp := (&PaperDollRenderer{Composer: a.paperdoll, Spec: ChapelBishopAvatar()}).Render(pose)
			if sp != nil {
				ratio := float64(HDTilePx) / float64(ui.TileSize)
				drawList = append(drawList, drawEnt{
					sp:      sp,
					targetH: 72,
					scaleY:  pose.ScaleY,
					anchorX: 0.5,
					footX:   float64(innerX) + bishop.FootX - camX*ratio,
					groundY: float64(innerY) + bishop.GroundY - camY*ratio,
					id:      "chapel_bishop",
				})
			}
		}
	}

	sort.SliceStable(drawList, func(i, j int) bool {
		return drawSortLess(drawList[i].groundY, drawList[i].layer, drawList[j].groundY, drawList[j].layer)
	})

	shadowLight := DayLight(e.Time)
	doorOverlayDrawn := false
	drawDoorOverlay := func(dx, bottomY, openP float64) {
		style := a.doorFX.Style
		if style == "" {
			style = DoorStyleArch
		}
		dimg := defaultWallDoorCache.doorFrame(style, openP, a.doorFX.GlowCol)
		dw := float64(dimg.Bounds().Dx())
		dh := float64(dimg.Bounds().Dy())
		dop := newPixelDrawOptions()
		if e.Time == game.TimeNight {
			dop.ColorScale.Scale(.58, .66, .84, 1)
		}
		dop.GeoM.Translate(snapPixel(dx-dw/2), snapPixel(bottomY-dh))
		snapGeoMTranslation(&dop.GeoM)
		vp.DrawImage(dimg, dop)
	}
	for _, d := range drawList {
		if d.footX < float64(innerX)-256 || d.footX > float64(innerX+innerW)+256 || d.groundY < float64(innerY)-8 || d.groundY > float64(innerY+innerH)+d.targetH+16 {
			continue
		}
		sw, sh := float64(d.sp.Bounds().Dx()), float64(d.sp.Bounds().Dy())
		if sw <= 0 || sh <= 0 {
			continue
		}
		ax := d.anchorX
		if ax <= 0 {
			ax = 0.5
		}
		// Strict uniform aspect-ratio scaling (sx == sy) — never squashes or stretches sprites
		sc := snapPixelScale(d.targetH, sh, false)
		sx := sc
		sy := sc * d.scaleY
		actualW := float32(sw * sc)

		sop := newPixelDrawOptions()

		sop.GeoM.Translate(-sw*ax, -sh)
		if d.flip {
			sop.GeoM.Scale(-sx, sy)
		} else {
			sop.GeoM.Scale(sx, sy)
		}

		// Grounded contact shadow & 2.5D ambient occlusion anchored directly to groundY & sprite anchorX
		if d.isBuilding {
			// Contour-hugging baked ground shadow: follows the building's bottom silhouette
			// (foundations, doorsteps, wings) so sprites sit planted on the ground line.
			if sim := a.buildingShadowImage(d.sp); sim != nil {
				sop2 := newPixelDrawOptions()
				sop2.GeoM.Translate(-(sw*ax + BuildingShadowPadX), -sh)
				sop2.GeoM.Scale(sx, sy)
				sop2.GeoM.Translate(snapPixel(d.footX), snapPixel(d.groundY-d.bob))
				snapGeoMTranslation(&sop2.GeoM)
				vp.DrawImage(sim, sop2)
			}
			// Directional cast shadow complementing the baked contact shadow:
			// projection only (no contact drop) at reduced opacity so the two
			// systems don't double-draw the same ground pixels.
			if !noGroundShadow(d.id) {
				proj := ProjectShadow(shadowLight, d.targetH, 0)
				proj.Alpha *= 0.5
				DrawCastShadow(vp, d.sp, snapPixel(d.footX), snapPixel(d.groundY-d.bob), sx, sy, ax, d.flip, proj)
			}
		} else if !d.interiorProp && !noGroundShadow(d.id) {
			lift := 0.0
			if !d.monster && d.bob+4 > 0 {
				lift = d.bob + 4
			}
			proj := ProjectShadow(shadowLight, d.targetH, lift)
			DrawGroundShadow(vp, d.sp, snapPixel(d.footX), snapPixel(d.groundY), sx, sy, ax, d.flip, proj)
		}

		sop.GeoM.Translate(snapPixel(d.footX), snapPixel(d.groundY-d.bob))
		snapGeoMTranslation(&sop.GeoM)
		if d.tree {
			sop.ColorScale.Scale(.85, .91, .84, 1)
			for _, other := range drawList {
				if other.monster && math.Abs(d.footX-other.footX) < float64(actualW)*.45 && d.groundY > other.groundY && d.groundY-other.groundY < d.targetH+12 {
					sop.ColorScale.ScaleAlpha(.48)
					break
				}
			}
		}
		if d.id == "campfire" {
			frame := (a.tick / 8) % 4
			vector.DrawFilledCircle(vp, float32(d.footX), float32(d.groundY)-16, float32(7+frame), color.RGBA{130, 60, 9, 144}, false)
		}
		if d.tree && math.Abs(d.footX-float64(innerX)-(playerWorldX-camX)*scale) < float64(actualW)*.47 && d.groundY > float64(innerY)+(playerWorldY-camY)*scale && d.groundY < float64(innerY)+(playerWorldY-camY)*scale+d.targetH+40 {
			sop.ColorScale.ScaleAlpha(.38)
		}
		if e.Time == game.TimeNight && (d.nightFx || d.isBuilding || d.tree) {
			sop.ColorScale.Scale(.48, .59, .81, 1)
		}
		vp.DrawImage(d.sp, sop)
		// Attach active HD swinging doorway directly onto the building's facade layer
		// so the door opens in-world behind the stepping player rather than overlapping them.
		if d.isBuilding && a.doorFX.Active && a.doorFX.HasDoor && !a.doorFX.Switched && a.doorFX.MaxTime > 0 &&
			d.tileX == a.doorFX.DoorTileX && d.tileY == a.doorFX.DoorTileY {
			half := float64(a.doorFX.MaxTime) / 2.0
			openP := math.Min(1.0, float64(a.doorFX.MaxTime-a.doorFX.Timer)/(half*0.72))
			drawDoorOverlay(d.footX, d.groundY+1, openP)
			doorOverlayDrawn = true
		}
		bmeta := BuildingMeta{}
		if d.isBuilding {
			bmeta, _ = BuildingMetaForVariant(d.id, e.CityID, d.variant)
		}
		if d.isBuilding && (e.Time == game.TimeNight || e.Time == game.TimeEvening) {
			lightWindowsMeta(vp, bmeta, d.id, float32(d.footX)-actualW*float32(ax), float32(d.groundY), actualW, float32(d.targetH), a.tick)
		}
		if d.isBuilding {
			a.buildingStateFXMeta(vp, bmeta, float32(d.footX)-actualW*float32(ax), float32(d.groundY), actualW, float32(d.targetH), e)
		}
		if d.id == "campfire" {
			for i := 0; i < 5; i++ {
				age := (a.tick/2 + i*7) % 28
				vector.DrawFilledRect(vp, float32(d.footX)+float32(math.Sin(float64(age+i)*.5)*6), float32(d.groundY)-24-float32(age), 2, 3, color.RGBA{242, 164, 47, 245}, false)
			}
		}
		if d.id == "statue" {
			for i := 0; i < 3; i++ {
				phase := (a.tick/3 + i*5) % 16
				vector.DrawFilledRect(vp, float32(d.footX)+12, float32(d.groundY)-56+float32(phase*2), 2, 4, color.RGBA{170, 213, 242, 250}, false)
			}
		}
		if d.glow {
			height := .36
			if d.lantern {
				height = .76
			}
			drawGlow(vp, float32(d.footX), float32(d.groundY-d.targetH*height), a.tick, e.Time == game.TimeNight || e.Time == game.TimeEvening)
		}
	}

	if e.Zone == game.ZoneTown || e.Zone == game.ZoneWilds {
		drawMotes(vp, a.tick, e.Time == game.TimeNight)
	}
	// Floating talk bubble above NPCs when player is nearby (town + interiors)
	if e.Screen == game.ScreenExplore {
		for _, ent := range a.cachedEntities {
			if ent.Kind != "npc" {
				continue
			}
			dx := ent.TileX - e.Map.PlayerX
			dy := ent.TileY - e.Map.PlayerY
			if dx >= -2 && dx <= 2 && dy >= -2 && dy <= 2 {
				bx := float32(innerX) + float32((float64(ent.ScreenX)-camX)*scale) - 18
				by := float32(innerY) + float32((float64(ent.ScreenY)-camY)*scale) - 66 - float32(math.Sin(float64(a.tick)*0.12)*2.5)
				vector.DrawFilledRect(vp, bx, by, 36, 18, colPanelBg, false)
				vector.StrokeRect(vp, bx, by, 36, 18, 1, colGold, false)
				a.drawText(vp, "[E]", int(bx)+7, int(by)+2, 13, colGold)
			}
		}
	}

	// Natural In-World Building Doorway Swing + Smooth Fade Transition
	if a.doorFX.Active && a.doorFX.MaxTime > 0 {
		half := float64(a.doorFX.MaxTime) / 2.0
		elapsed := float64(a.doorFX.MaxTime - a.doorFX.Timer)
		var fadeAlpha uint8
		if elapsed < half {
			p := elapsed / half
			// Fallback draw when doorway is not attached to a building sprite
			if a.doorFX.HasDoor && !doorOverlayDrawn {
				doorWorldX := float64(a.doorFX.DoorTileX*ui.TileSize + 4)
				doorWorldY := float64(a.doorFX.DoorTileY*ui.TileSize + 7)
				dx := float64(innerX) + (doorWorldX-camX)*scale
				dy := float64(innerY) + (doorWorldY-camY)*scale + 3
				openP := math.Min(1.0, p/0.72)
				drawDoorOverlay(dx, dy, openP)
			}
			// Let the player clearly watch the wooden door swing open before fading out
			if p > 0.56 {
				fadeAlpha = uint8(((p - 0.56) / 0.44) * 240)
			}
		} else {
			// Phase 2: Smooth fade-in revealing the newly loaded interior or town doorway
			p := (elapsed - half) / half
			fadeAlpha = uint8((1.0 - p) * 240)
		}
		if fadeAlpha > 0 {
			vector.DrawFilledRect(vp, float32(innerX), float32(innerY), float32(innerW), float32(innerH), color.RGBA{0x0C, 0x0A, 0x08, fadeAlpha}, false)
		}
	}

	if a.bannerTimer > 0 && a.bannerText != "" {
		alpha := uint8(255)
		if a.bannerTimer < 45 {
			alpha = uint8(float64(a.bannerTimer) / 45.0 * 255.0)
		}
		a.drawRegionBanner(vp, a.bannerText, alpha, innerX, innerY, innerW)
	}

	msg, col := a.explorePromptMessage(e, facingDirName(a.playerMotion.Facing()))
	a.drawTextClipped(screen, "> "+msg, x+16, y+h-28, w-32, 16, col)
}

// explorePromptMessage returns the bottom-panel prompt line and color for the
// current explore state. Priority matches [E]/[Enter]: seated > exit > nearest
// roster NPC in talk range (wins over facility/counter tiles, including across
// a solid counter one tile wide) > facility/door > nearby seat > zone walk
// hint. For NPCs it renders the localized
// "[E] 대화 — <name> (<role>)" / "[E] Talk — <name> (<role>)" prompt.
func (a *App) explorePromptMessage(e *game.Engine, facing string) (string, color.RGBA) {
	lang := a.i18n.Lang()
	city := e.CurrentCity()
	inter := e.ResolveExploreInteraction()
	near := rune(0)
	if inter.Kind == game.InteractionFacility {
		near = inter.Facility
	}
	msg := city.Desc.Get(lang)
	col := colMuted
	if e.IsSitting() {
		msg, col = a.i18n.T("prompt.seated"), colGold
	} else if ex, ok := e.NearbyExit(); ok {
		msg = "⚑ " + ex.Label.Get(lang)
		col = colGold
	} else if near != 0 {
		switch near {
		case 'T':
			if e.Zone == game.ZoneChapel {
				msg, col = a.i18n.T("prompt.near_bishop"), colGreen
			} else {
				msg, col = a.i18n.T("prompt.near_tavern"), colGreen
			}
		case 'A':
			msg, col = a.i18n.T("prompt.near_chapel"), colGreen
		case 'M':
			msg, col = a.i18n.T("prompt.near_market"), colGreen
		case 'B':
			if e.Zone == game.ZoneChapel {
				msg, col = a.i18n.T("prompt.near_bishop"), colGreen
			} else {
				msg, col = a.i18n.T("prompt.near_board"), colGreen
			}
		case 'N':
			if npc, ok := e.Cat.NPCByCity[e.CityID]; ok {
				msg, col = a.i18n.T("prompt.near_npc", npc.Name.Get(lang)), colGold
			}
		case 'K':
			if e.Zone == game.ZoneChapel {
				msg, col = a.i18n.T("prompt.near_bishop"), colGreen
			} else {
				msg, col = a.i18n.T("prompt.near_counter"), colGreen
			}
		case 'R':
			msg, col = a.i18n.T("prompt.near_bed"), colGreen
		case '>':
			msg, col = a.i18n.T("prompt.near_gate"), colGreen
		case '<':
			msg, col = a.i18n.T("prompt.near_exit"), colGreen
		}
	} else if inter.Kind == game.InteractionNPC {
		msg, col = a.i18n.T("prompt.talk_npc", inter.NPC.Name.Get(lang), inter.NPC.Role.Get(lang)), colGold
	} else if _, ok := e.NearbySeat(facing); ok {
		msg, col = a.i18n.T("prompt.near_seat"), colGreen
	} else if e.Zone == game.ZoneWilds {
		msg = a.i18n.T("prompt.wilds_walk")
	} else if e.Zone == game.ZoneTavern {
		msg = a.i18n.T("prompt.tavern_walk")
	} else if e.Zone == game.ZoneChapel {
		msg = a.i18n.T("prompt.chapel_walk")
	}
	return msg, col
}

func facingDirName(d FacingDir) string {
	switch d {
	case DirUp:
		return "up"
	case DirDown:
		return "down"
	case DirLeft:
		return "left"
	default:
		return "right"
	}
}

func facingDirFromName(s string) FacingDir {
	switch s {
	case "up":
		return DirUp
	case "down":
		return DirDown
	case "left":
		return DirLeft
	default:
		return DirRight
	}
}

// syncSitMotion reconciles the player's MotionController with the engine's
// seating state after commands, loads, or zone transitions. LoadCurrentMap
// clears sitting, so any lingering MotionSit resets to Idle (auto-stand).
func (a *App) syncSitMotion() {
	if a.engine == nil || a.playerMotion == nil {
		return
	}
	hm, ok := a.playerMotion.(*HumanoidMotion)
	if !ok {
		return
	}
	if a.engine.IsSitting() {
		if hm.State != MotionSit && hm.State != MotionStand {
			hm.Trigger(MotionSit, 0, 0)
		}
		return
	}
	if hm.State == MotionSit {
		hm.Trigger(MotionIdle, 0, 0)
	}
	if hm.State == MotionIdle || hm.State == MotionWalk || hm.State == MotionRun {
		a.hasSitSeat = false
	}
}

func (a *App) findNearestTile(sym rune) (int, int, bool) {
	if a.engine == nil || a.engine.Map == nil {
		return 0, 0, false
	}
	px, py := a.engine.Map.PlayerX, a.engine.Map.PlayerY
	bestD := 9999
	bx, by, ok := 0, 0, false
	for y, row := range a.engine.Map.Tiles {
		for x, ch := range row {
			if ch == sym {
				d := (x-px)*(x-px) + (y-py)*(y-py)
				if d < bestD {
					bestD, bx, by, ok = d, x, y, true
				}
			}
		}
	}
	return bx, by, ok
}

func (a *App) startDoorTransition(doorX, doorY int, hasDoor bool, glow color.RGBA, style DoorStyle, action func()) {
	a.doorFX = doorTransition{
		Active:    true,
		Timer:     36,
		MaxTime:   36,
		Switched:  false,
		DoorTileX: doorX,
		DoorTileY: doorY,
		HasDoor:   hasDoor,
		GlowCol:   glow,
		Style:     style,
		Action:    action,
	}
	a.playerMotion.Trigger(MotionIdle, 0, 0)
	a.sound.PlaySFX("door")
}

func (a *App) tryDoorStep(nx, ny int) bool {
	if a.engine == nil || a.engine.Map == nil {
		return false
	}
	if ny < 0 || ny >= a.engine.Map.Height || nx < 0 || nx >= len(a.engine.Map.Tiles[ny]) {
		return false
	}
	ch := a.engine.Map.Tiles[ny][nx]
	if a.engine.Zone == game.ZoneTown {
		if ch == 'T' {
			a.startDoorTransition(nx, ny, true, color.RGBA{0xF5, 0xB8, 0x52, 0xFF}, DoorStyleTavern, a.engine.EnterTavern)
			return true
		}
		if ch == 'A' {
			a.startDoorTransition(nx, ny, true, color.RGBA{0x9C, 0xD8, 0xF5, 0xFF}, DoorStyleChapel, a.engine.EnterChapel)
			return true
		}
	} else if (a.engine.Zone == game.ZoneTavern || a.engine.Zone == game.ZoneChapel) && ch == '<' {
		a.startDoorTransition(0, 0, false, color.RGBA{0xE8, 0xDC, 0xC0, 0xFF}, DoorStyleArch, a.engine.ReturnToTown)
		return true
	}
	return false
}

// drawDialogue renders a classic 16-bit RPG dialogue box overlaid at the bottom of the explore viewport
// with the NPC's 2D dot-art portrait, name/role badge, page counter, and wrapped bilingual lines.
func (a *App) drawDialogue(screen *ebiten.Image, x, y, w, h int) {
	npc, ok := a.engine.CurrentNPC()
	lines := a.engine.CurrentDialogues()
	if !ok || len(lines) == 0 {
		return
	}
	lang := a.i18n.Lang()
	idx := a.engine.DialogueIdx
	if idx < 0 || idx >= len(lines) {
		idx = 0
	}

	boxH := 168
	bx, by, bw := x+20, y+h-boxH-16, w-40
	drawBox(screen, bx, by, bw, boxH, color.RGBA{0x18, 0x14, 0x11, 0xF4}, colGold)
	vector.StrokeRect(screen, float32(bx+3), float32(by+3), float32(bw-6), float32(boxH-6), 1, colBorder, false)

	textX := bx + 20
	if port := a.npcPortrait(npc, 128); port != nil {
		a.drawPortraitBox(screen, port, bx+18, by+20, 128, 128)
		textX = bx + 164
	}
	textW := (bx + bw) - textX - 24

	// NPC Name & Role header + page counter
	title := fmt.Sprintf("%s  ·  %s", npc.Name.Get(lang), npc.Role.Get(lang))
	a.drawTextClipped(screen, title, textX, by+18, textW-70, 18, colGold)
	pageTxt := fmt.Sprintf("(%d/%d)", idx+1, len(lines))
	pw := a.measureWidth(pageTxt, 14)
	a.drawText(screen, pageTxt, bx+bw-22-int(pw), by+20, 14, colMuted)

	// Wrapped dialogue text
	a.drawTextWrapped(screen, lines[idx].Get(lang), textX, by+52, textW, 16, 24, colCream)

	// Blinking next prompt
	nextLabel := a.i18n.Pick("[E / Space] 다음 ▶", "[E / Space] Next ▶")
	if idx == len(lines)-1 {
		nextLabel = a.i18n.Pick("[E / Space] 대화 마치기 ■", "[E / Space] Finish ■")
	}
	if (a.tick/20)%2 == 0 {
		nw := a.measureWidth(nextLabel, 14)
		a.drawText(screen, nextLabel, bx+bw-24-int(nw), by+boxH-28, 14, colGreen)
	}
}

// buildingShadowImage returns (lazily baking and caching) the contour-hugging
// ground-contact shadow for a building/prop-front sprite.
func (a *App) buildingShadowImage(sp *ebiten.Image) *ebiten.Image {
	if sp == nil {
		return nil
	}
	if im, ok := a.bldShadows[sp]; ok {
		return im
	}
	b := sp.Bounds()
	pix := make([]byte, 4*b.Dx()*b.Dy())
	sp.ReadPixels(pix)
	src := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	copy(src.Pix, pix)
	im := ebiten.NewImageFromImage(BakeBuildingShadowRGBA(src))
	a.bldShadows[sp] = im
	return im
}

func hdBuildingHeight(id string) float64 {
	switch id {
	case "market":
		return 112
	case "cottage":
		return 156
	case "chapel":
		return 204
	case "watchtower":
		return 204
	default: // tavern, smithy, dock_warehouse
		return 188
	}
}

// hdBuildingAnchorX returns the normalized horizontal doorway center (0..1) inside each
// building sprite so the rendered doorway FX sits dead-center on its map trigger tile.
// Values come from the building metadata table (internal/gfx/building_meta.go).
func hdBuildingAnchorX(id string) float64 {
	if m, ok := BuildingMetaFor(id); ok {
		return m.DoorAnchorX
	}
	return 0.5
}

// buildingSprite picks the city facade variant (<city>_<id>.png, P4) when
// present and falls back to the base sprite. Variant sprites share the base
// dimensions and anchors, so height/anchor/shadow logic is unaffected.
func (a *App) buildingSprite(city, id string, variant int) *ebiten.Image {
	if a.assets == nil {
		return nil
	}
	if variant < 0 || variant >= BuildingVariantCount(id) {
		variant = 0
	}
	if im := a.assets.Buildings[BuildingAssetKey(city, id, variant)]; im != nil {
		return im
	}
	if variant > 0 {
		if im := a.assets.Buildings[BuildingAssetKey(city, id, 0)]; im != nil {
			return im
		}
	}
	return a.assets.Buildings[id]
}

// buildingStateFX draws the per-building ambient state effects anchored to
// the metadata table (P5): chimney smoke puffs, the smithy forge fire glow
// and the tavern hanging-sign night lamp. x/y is the sprite's bottom-left
// ground point; w/h are its displayed size. Everything is drawn after the
// facade but before later draw-list entries, so characters in front still
// overlap the effects — nothing occludes the player.
func (a *App) buildingStateFX(vp *ebiten.Image, id string, x, y, w, h float32, e *game.Engine) {
	m, ok := BuildingMetaFor(id)
	if !ok {
		return
	}
	a.buildingStateFXMeta(vp, m, x, y, w, h, e)
}

// buildingStateFXMeta draws chimney smoke, forge fire and tavern sign lamp
// from the selected variant's metadata anchors.
func (a *App) buildingStateFXMeta(vp *ebiten.Image, m BuildingMeta, x, y, w, h float32, e *game.Engine) {
	night := e.Time == game.TimeNight || e.Time == game.TimeEvening
	pt := func(p WindowPoint) (float32, float32) {
		return x + w*float32(p.U), y - h + h*float32(p.V)
	}

	// Chimney smoke: three soft puffs cycling upward from each emitter.
	// Kept small, slow and semi-transparent so it reads as haze, not occlusion.
	for _, s := range m.SmokePoints {
		sx, sy := pt(s)
		for i := 0; i < 3; i++ {
			age := (a.tick/5 + i*11) % 33
			px := sx + float32(math.Sin(float64(age)*0.45+float64(i)*2.1))*5 + float32(age)*0.35
			py := sy - 4 - float32(age)*1.15
			r := 2.5 + float32(age)*0.22
			alpha := uint8(max(0, 96-age*3))
			vector.DrawFilledCircle(vp, px, py, r, color.RGBA{150, 138, 124, alpha}, false)
		}
	}

	// Smithy forge fire: warm flickering glow inside the forge mouth,
	// stronger after dark but visible by day.
	if m.ForgeGlow != nil {
		fx, fy := pt(*m.ForgeGlow)
		flick := float32(math.Sin(float64(a.tick)*0.31)) + float32(math.Sin(float64(a.tick)*0.83+1.7))*0.5
		base := 64
		if night {
			base = 120
		}
		fa := base + int(flick*14)
		fa = max(0, min(255, fa))
		vector.DrawFilledCircle(vp, fx, fy, 13+flick*2, color.RGBA{255, 130, 46, uint8(fa)}, false)
		vector.DrawFilledCircle(vp, fx, fy, 7+flick, color.RGBA{255, 196, 92, uint8(min(255, fa+50))}, false)
	}

	// Tavern hanging sign: small warm lamp glow at the sign board at night.
	if m.SignGlow != nil && night {
		sx, sy := pt(*m.SignGlow)
		pulse := float32(math.Sin(float64(a.tick)*0.12)) * 6
		vector.DrawFilledCircle(vp, sx, sy, 9+pulse*0.4, color.RGBA{255, 186, 92, 46}, false)
		vector.DrawFilledCircle(vp, sx, sy, 4.5+pulse*0.2, color.RGBA{255, 220, 140, 70}, false)
	}
}

func hdPropHeight(id string) float64 {
	switch id {
	case "tavern_bar":
		return 92
	case "tavern_hearth":
		return 84
	case "tavern_table":
		return 64
	case "tavern_bed":
		return 76
	case "chapel_altar":
		return 98
	case "chapel_pew":
		return 56
	case "chapel_candelabra":
		return 72
	case "chapel_font":
		return 60
	case "chapel_pulpit":
		return 84
	case "statue":
		return 100
	case "stall":
		return 107
	case "pithead", "column":
		return 79
	case "shells", "fruit":
		return 25
	case "tree", "blossom", "oak", "apple", "willow", "lime":
		return 92
	case "fir", "spruce":
		return 115
	case "arch":
		return 97
	case "tent":
		return 62
	case "fence", "mushrooms":
		return 20
	case "barrel", "planter", "stump":
		return 30
	case "anvil":
		return 36
	case "banner":
		return 66
	case "fountain":
		return 88
	case "well", "cart":
		return 58
	case "bench":
		return 40
	default:
		return 40
	}
}

func (a *App) drawPortraitBox(screen *ebiten.Image, img *ebiten.Image, x, y, w, h int) {
	if img == nil {
		return
	}
	drawBox(screen, x-2, y-2, w+4, h+4, colPromptBg, colGold)
	sw, sh := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	if sw <= 0 || sh <= 0 {
		return
	}
	// Portraits fill the limiting axis, even for fractional UI scales.
	fw, fh := float64(w), float64(h)
	op := centeredPixelOptions(sw, sh, float64(x), float64(y), fw, fh, math.Min(fw/sw, fh/sh))
	screen.DrawImage(img, op)
}

func (a *App) drawTavern(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	city := e.CurrentCity()

	// P1-3: bind ScreenTavern to the city's tavern service NPC (tavern_keeper
	// preset) for name/role/greeting/portrait, keeping the legacy i18n/static
	// npc_innkeeper asset as fallback when no spec is available.
	tavernSpec, hasTavernSpec := a.facilityNpcFor(e.CityID, "tavern")
	var tavernDisp facilityNpcDisplay
	if hasTavernSpec {
		tavernDisp = facilityNpcDisplayFor(tavernSpec, lang)
	}
	greeting := a.i18n.T("tavern.greeting")
	if hasTavernSpec && tavernDisp.Greeting != "" {
		greeting = fmt.Sprintf("%s: \"%s\"", tavernDisp.Name, tavernDisp.Greeting)
	}
	a.drawTextClipped(screen, a.i18n.T("tavern.title", city.TavernName.Get(lang)), x+24, y+20, w-48, 22, colGold)
	a.drawTextWrapped(screen, greeting, x+24, y+52, w-48, 16, 22, colCream)

	// HD tavern interior illustration when embedded, otherwise 16-bit procedural fallback
	if hdScene := a.assets.Portraits["tavern_interior"]; hdScene != nil {
		a.drawPortraitBox(screen, hdScene, x+24, y+100, 308, 210)
	} else {
		rgba := ui.RenderTavernInteriorRGBA(a.animFrame)
		if a.tavernImg == nil {
			a.tavernImg = ebiten.NewImage(44, 30)
		}
		a.tavernImg.WritePixels(rgba.Pix)
		op := newPixelDrawOptions()
		op.GeoM.Scale(7, 7)
		op.GeoM.Translate(float64(x+24), float64(y+100))
		screen.DrawImage(a.tavernImg, op)
	}

	// Tavern keeper NPC portrait/name/role/dialogue below the interior scene.
	if innkeeper := a.servicePortrait(e.CityID, "tavern", "npc_innkeeper", 128); innkeeper != nil {
		name := a.i18n.Pick("여관 주인", "Innkeeper")
		role := ""
		line := a.i18n.Pick("따뜻한 스튜와 에일이 준비되어 있소!", "Warm stew and fresh ale are ready!")
		if hasTavernSpec {
			if tavernDisp.Name != "" {
				name = tavernDisp.Name
			}
			role = tavernDisp.Role
			if tavernDisp.Line != "" {
				line = tavernDisp.Line
			}
		}
		a.drawPortraitBox(screen, innkeeper, x+24, y+328, 128, 128)
		a.drawTextClipped(screen, name, x+166, y+334, 168, 16, colGold)
		if role != "" {
			a.drawTextClipped(screen, role, x+166, y+354, 168, 12, colMuted)
		}
		a.drawTextWrapped(screen, line, x+166, y+374, 168, 14, 19, colCream)
	}

	mx := x + 356
	maxMenuW := (x + w) - mx - 24
	my := y + 96
	for i, it := range e.TavernMenu() {
		a.drawTextClipped(screen, fmt.Sprintf("[%d] %s  (%dG)", i+1, it.Name.Get(lang), it.BasePrice), mx, my, maxMenuW, 17, colGold)
		my = a.drawTextWrapped(screen, it.Desc.Get(lang), mx+14, my+22, maxMenuW-14, 14, 19, colMuted)
		my += 12
	}
	my += 8
	my = a.drawTextWrapped(screen, fmt.Sprintf("[R] %s (%dG)", a.i18n.T("tavern.rest"), game.TavernRestCost), mx, my, maxMenuW, 16, 22, colCyan)
	my += 8
	my = a.drawTextWrapped(screen, fmt.Sprintf("[5] %s", a.i18n.T("tavern.rumor")), mx, my, maxMenuW, 16, 22, colAmber)
	my += 8
	a.drawTextClipped(screen, fmt.Sprintf("[6/Esc] %s", a.i18n.T("tavern.leave")), mx, my, maxMenuW, 16, colMuted)
}

// chapelPortraitID selects the ScreenChapel portrait: the generated bishop
// portrait first, falling back to the legacy priest portrait when absent.
func chapelPortraitID(assets *Assets) string {
	if assets == nil {
		return ""
	}
	if img := assets.Portraits["npc_bishop"]; img != nil {
		return "npc_bishop"
	}
	if img := assets.Portraits["npc_priest"]; img != nil {
		return "npc_priest"
	}
	return ""
}

func (a *App) drawChapel(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	city := e.CurrentCity()

	// P2-3: bind ScreenChapel to the city's chapel service NPC (priest, or the
	// bishop preset in Winchester), preserving the i18n/static fallback.
	chapelSpec, hasChapelSpec := a.facilityNpcFor(e.CityID, "chapel")
	var chapelDisp facilityNpcDisplay
	if hasChapelSpec {
		chapelDisp = facilityNpcDisplayFor(chapelSpec, lang)
	}
	greeting := a.i18n.T("chapel.greeting")
	if hasChapelSpec && chapelDisp.Greeting != "" {
		greeting = fmt.Sprintf("%s: \"%s\"", chapelDisp.Name, chapelDisp.Greeting)
	}
	a.drawTextClipped(screen, a.i18n.T("chapel.title", city.Name.Get(lang)), x+24, y+20, w-48, 22, colGold)
	a.drawTextClipped(screen, greeting, x+24, y+54, w-48, 16, colCream)

	// Service portrait first (generated or spec static), then legacy HD asset fallback.
	fallbackPortrait := chapelPortraitID(a.assets)
	if port := a.servicePortrait(e.CityID, "chapel", fallbackPortrait, 160); port != nil {
		a.drawPortraitBox(screen, port, x+24, y+112, 160, 160)
	}
	name := a.i18n.T("chapel.bishop_name")
	role := ""
	line := a.i18n.T("chapel.bishop_motto")
	if hasChapelSpec {
		if chapelDisp.Name != "" {
			name = chapelDisp.Name
		}
		role = chapelDisp.Role
		if chapelDisp.Line != "" {
			line = chapelDisp.Line
		}
	}
	a.drawTextClipped(screen, name, x+24, y+284, 180, 16, colGold)
	if role != "" {
		a.drawTextClipped(screen, role, x+24, y+302, 180, 12, colMuted)
	}
	a.drawTextWrapped(screen, line, x+24, y+320, 180, 13, 18, colMuted)

	mx := x + 228
	maxMenuW := (x + w) - mx - 24
	my := y + 118

	drawBox(screen, mx-12, my-10, maxMenuW+8, 74, colPromptBg, colBorder)
	a.drawTextClipped(screen, fmt.Sprintf("[1] %s", a.i18n.T("chapel.pray")), mx, my, maxMenuW-8, 17, colGreen)
	a.drawTextWrapped(screen, a.i18n.T("chapel.pray_desc"), mx+12, my+26, maxMenuW-20, 14, 19, colMuted)
	my += 92

	drawBox(screen, mx-12, my-10, maxMenuW+8, 74, colPromptBg, colBorder)
	a.drawTextClipped(screen, fmt.Sprintf("[2] %s", a.i18n.T("chapel.heal")), mx, my, maxMenuW-8, 17, colCyan)
	a.drawTextWrapped(screen, a.i18n.T("chapel.heal_desc", game.ChapelHealCost), mx+12, my+26, maxMenuW-20, 14, 19, colMuted)
	my += 96

	a.drawTextClipped(screen, fmt.Sprintf("[3/Esc] %s", a.i18n.T("chapel.leave")), mx, my, maxMenuW, 16, colMuted)
}

func (a *App) drawMarket(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	items := e.MarketItems()

	titleMaxW := w - 48
	if merch := a.servicePortrait(e.CityID, "market", "npc_merchant", 64); merch != nil {
		a.drawPortraitBox(screen, merch, x+w-92, y+12, 64, 64)
		titleMaxW = w - 124
	}
	a.drawTextClipped(screen, a.i18n.T("market.title", e.CurrentCity().Name.Get(lang)), x+24, y+20, titleMaxW, 22, colGold)
	// P2-3: city merchant service NPC name/role/greeting injected below title.
	if merchSpec, ok := a.facilityNpcFor(e.CityID, "market"); ok {
		disp := facilityNpcDisplayFor(merchSpec, lang)
		sub := disp.Name
		if disp.Role != "" {
			sub += " · " + disp.Role
		}
		if disp.Greeting != "" {
			sub += ": \"" + disp.Greeting + "\""
		}
		a.drawTextClipped(screen, sub, x+24, y+44, titleMaxW, 13, colMuted)
	}
	// Fixed pixel columns so Korean/English never misaligns
	colItemX := x + 36
	colBuyX := x + 420
	colSellX := x + 540
	colOwnX := x + 660
	colTagX := x + 750

	a.drawText(screen, a.i18n.T("market.col_item"), colItemX, y+68, 15, colMuted)
	a.drawText(screen, a.i18n.T("market.col_buy"), colBuyX, y+68, 15, colMuted)
	a.drawText(screen, a.i18n.T("market.col_sell"), colSellX, y+68, 15, colMuted)
	a.drawText(screen, a.i18n.T("market.col_own"), colOwnX, y+68, 15, colMuted)
	a.drawText(screen, a.i18n.T("market.col_tag"), colTagX, y+68, 15, colMuted)

	start := 0
	maxRows := 13
	if a.marketCursor >= maxRows {
		start = a.marketCursor - maxRows + 1
	}
	end := min(len(items), start+maxRows)
	for i := start; i < end; i++ {
		it := items[i]
		ry := y + 98 + (i-start)*32
		if i == a.marketCursor {
			drawBox(screen, x+20, ry-4, w-40, 28, colSelectBg, colGold)
		}
		tagKey := e.MarketTag(it.ID)
		rowCol := colCream
		if tagKey == "market.tag_boom" {
			rowCol = colRed
		} else if tagKey == "market.tag_cheap" {
			rowCol = colGreen
		} else if tagKey == "market.tag_high" {
			rowCol = colGold
		}
		a.drawTextClipped(screen, it.Name.Get(lang), colItemX, ry, 368, 16, rowCol)
		a.drawText(screen, fmt.Sprintf("%dG", e.BuyPrice(it.ID)), colBuyX, ry, 16, rowCol)
		a.drawText(screen, fmt.Sprintf("%dG", e.SellPrice(it.ID)), colSellX, ry, 16, rowCol)
		a.drawText(screen, fmt.Sprintf("%d", e.Player.Inventory[it.ID]), colOwnX, ry, 16, colCream)
		a.drawTextClipped(screen, a.i18n.T(tagKey), colTagX, ry, 120, 15, rowCol)
	}
	if len(items) > 0 && a.marketCursor < len(items) {
		a.drawTextClipped(screen, items[a.marketCursor].Desc.Get(lang), x+24, y+h-44, w-48, 15, colAmber)
	}
	a.drawTextClipped(screen, "[↑/↓] Select  |  [B] Buy  |  [X] Sell  |  [E] Equip  |  [Esc] Leave", x+24, y+h-20, w-48, 13, colMuted)
}

func (a *App) drawBoard(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	quests := e.CityQuests()

	titleMaxW := w - 48
	if gm := a.servicePortrait(e.CityID, "quests", "npc_guildmaster", 56); gm != nil {
		a.drawPortraitBox(screen, gm, x+w-88, y+10, 56, 56)
		titleMaxW = w - 120
	}
	a.drawTextClipped(screen, a.i18n.T("board.title", e.CurrentCity().Name.Get(lang)), x+24, y+20, titleMaxW, 22, colGold)
	// P2-3: board patron service NPC injected name/role/greeting.
	if boardSpec, ok := a.facilityNpcFor(e.CityID, "quests"); ok {
		disp := facilityNpcDisplayFor(boardSpec, lang)
		line := disp.Name
		if disp.Role != "" {
			line += " · " + disp.Role
		}
		a.drawTextClipped(screen, line, x+24, y+44, titleMaxW, 13, colMuted)
		if disp.Greeting != "" {
			a.drawTextClipped(screen, "\""+disp.Greeting+"\"", x+24, y+h-30, w-48, 13, colCream)
		}
	}
	for i, q := range quests {
		qy := y + 72 + i*124
		drawBox(screen, x+24, qy, w-48, 108, colPromptBg, colBorder)
		qp := e.QuestState(q.ID)
		status := a.i18n.T("board.open")
		stCol := colMuted
		if qp.Completed {
			status = a.i18n.T("board.done")
		} else if e.IsQuestReady(q) {
			status, stCol = a.i18n.T("board.ready"), colGreen
		} else if qp.Accepted {
			status, stCol = a.i18n.T("board.active"), colGold
		}
		prog := ""
		if qp.Accepted && !qp.Completed {
			cur := qp.Kills
			if q.Type == data.QuestDeliver {
				cur = e.Player.Inventory[q.TargetID]
			}
			prog = fmt.Sprintf(" (%d/%d)", cur, q.Required)
		}
		a.drawTextClipped(screen, fmt.Sprintf("[%d] %s  %s%s", i+1, q.Title.Get(lang), status, prog), x+40, qy+14, w-80, 18, stCol)
		a.drawTextWrapped(screen, q.Desc.Get(lang), x+40, qy+44, w-80, 15, 20, colCream)
		a.drawText(screen, fmt.Sprintf("Reward: %dG, %d EXP", q.RewardGold, q.RewardEXP), x+40, qy+78, 15, colGold)
	}
}

func (a *App) drawCombat(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	mon, ok := e.CurrentMonster()
	if !ok {
		return
	}
	skill := e.CurrentClass().Skill

	a.drawTextClipped(screen, a.i18n.T("combat.title", mon.Name.Get(lang), mon.Level), x+24, y+20, w-48, 24, colRed)
	drawBox(screen, x+24, y+60, w-48, 294, color.RGBA{0x1A, 0x16, 0x14, 0xFF}, colBorder)

	drawArena(screen, a.assets.Tiles, e, x+25, y+61, w-50, 292)
	lungeX, knockX := 0.0, 0.0
	if a.fx.Timer > 0 && a.fx.MaxTime > 0 {
		prog := 1.0 - float64(a.fx.Timer)/float64(a.fx.MaxTime)
		switch a.fx.Kind {
		case "sword", "dagger", "slash":
			lungeX = meleeDisplacement(prog) * 1.52
			if a.fx.Kind == "dagger" {
				lungeX *= 1.15
			}
			if prog > 0.5 {
				knockX = math.Sin((prog-0.5)/0.5*math.Pi) * 16.0
			}
		case "arrow", "fireball":
			lungeX = math.Sin(prog*math.Pi) * 10.0
			if prog > 0.45 {
				knockX = math.Sin((prog-0.45)/0.55*math.Pi) * 18.0
			}
		}
	}

	heroX := float64(x+w/3-98) + lungeX
	heroY := float64(y + 84)
	var hero *ebiten.Image
	if pr := a.playerRenderer(); pr != nil {
		hero = renderDetail(pr, battlePose(a.playerMotion.Pose(a.tick)))
	}
	if hero != nil {
		combatShadow(screen, heroX+96, heroY+230)
		sh := float64(hero.Bounds().Dy())
		sc := snapPixelScale(240.0, sh, true)
		op := newPixelDrawOptions()
		op.GeoM.Scale(sc, sc)
		op.GeoM.Translate(snapPixel(heroX), snapPixel(heroY))
		snapGeoMTranslation(&op.GeoM)
		if a.playerGlow > 0 {
			op.ColorScale.Scale(1.35, 1.25, 0.85, 1)
		}
		screen.DrawImage(hero, op)
	}

	enemyX := float64(x+w*2/3-96) + knockX
	enemyY := float64(y + 102)
	if enemy := a.assets.Monsters[mon.ID]; enemy != nil {
		if a.fx.Timer > 0 && a.fx.Timer <= 7 && a.assets.MonsterMove[mon.ID] != nil {
			enemy = a.assets.MonsterMove[mon.ID]
			enemyX -= math.Sin(float64(a.fx.Timer)*math.Pi/7) * 28
		}
		enemyY = heroY + 230 - float64(enemy.Bounds().Dy())*2
		combatShadow(screen, enemyX+float64(enemy.Bounds().Dx()), heroY+230)
		op := newPixelDrawOptions()
		op.GeoM.Scale(2.0, 2.0)
		if mon.ID == "wolf" {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(float64(enemy.Bounds().Dx())*2, 0)
		}
		op.GeoM.Translate(snapPixel(enemyX), snapPixel(enemyY))
		snapGeoMTranslation(&op.GeoM)
		if a.enemyFlash > 0 && a.fx.Timer <= a.fx.MaxTime/2 && a.fx.Timer > a.fx.MaxTime/2-2 {
			op.ColorScale.Scale(1.8, 0.45, 0.45, 1)
		}
		screen.DrawImage(enemy, op)
	}

	// Render weapon/magic combat animation overlay & floating damage numbers
	drawBattleForeground(screen, a.assets.Props, e, x+25, y+61, w-50, 292, a.tick)
	if a.fx.Timer > 0 && a.fx.MaxTime > 0 {
		a.drawCombatWeaponFX(screen, float32(heroX+116), float32(heroY+116), float32(enemyX+96), float32(enemyY+104))
	}

	// Enemy HP bar with dynamic label spacing
	a.drawGauge(screen, x+w/2, y+372, 280, 20, mon.Name.Get(lang), e.Combat.EnemyHP, e.Combat.EnemyMaxHP, colRed)
	a.drawText(screen, fmt.Sprintf("ATK:%d  DEF:%d", mon.ATK, mon.DEF), x+40, y+373, 16, colMuted)

	opts := []string{
		a.i18n.T("combat.opt_attack"),
		a.i18n.T("combat.opt_skill", skill.Name.Get(lang), skill.StaminaCost),
		a.i18n.T("combat.opt_defend"),
		a.i18n.T("combat.opt_item"),
		a.i18n.T("combat.opt_flee"),
	}
	a.drawTextWrapped(screen, skill.Desc.Get(lang), x+w/2, y+440, w/2-60, 16, 24, colAmber)
	a.drawText(screen, a.i18n.Pick("[Space] 연출 건너뛰기", "[Space] Skip animation"), x+w/2, y+528, 15, colMuted)
	for i, line := range opts {
		a.drawTextClipped(screen, line, x+40, y+414+i*28, w/2-56, 17, colCream)
	}
}

func (a *App) drawCombatWeaponFX(screen *ebiten.Image, hx, hy, ex, ey float32) {
	prog := float32(1.0 - float64(a.fx.Timer)/float64(a.fx.MaxTime))
	alpha := uint8(255)
	if prog > 0.7 {
		alpha = uint8(float32(255) * (1.0 - (prog-0.7)/0.3))
	}

	if a.fx.Kind == "sword" || a.fx.Kind == "dagger" || a.fx.Kind == "slash" {
		if prog < .5 {
			return
		}
		prog = min(1, (prog-.5)*2+.15)
	}
	switch a.fx.Kind {
	case "sword", "slash":
		// Sweeping medieval greatsword slash arc across enemy
		p := min(float32(1.0), prog*1.5)
		x0, y0 := ex-76, ey-76
		x1, y1 := x0+152*p, y0+148*p
		steelCol := color.RGBA{0xC8, 0xDC, 0xEE, alpha}
		coreCol := color.RGBA{0xFF, 0xFA, 0xE6, alpha}
		if a.fx.IsSkill {
			steelCol = color.RGBA{0xF5, 0xC6, 0x4C, alpha}
			// Secondary golden cross-slash & shockwave ring for Shield Bash / Skill
			vector.StrokeLine(screen, ex+72, ey-68, ex+72-144*p, ey-68+136*p, 8, steelCol, false)
			vector.StrokeCircle(screen, ex, ey, 26+64*prog, 4, color.RGBA{0xEB, 0xBE, 0x5E, alpha}, false)
		}
		vector.StrokeLine(screen, x0, y0, x1, y1, 10, steelCol, false)
		vector.StrokeLine(screen, x0+3, y0+3, x1-2, y1-2, 4, coreCol, false)
		// Impact sparks
		for i := 0; i < 4; i++ {
			ang := float64(i)*math.Pi/2 + 0.4 + float64(prog)*0.6
			r := float32(14 + prog*46)
			sx := ex + float32(math.Cos(ang))*r
			sy := ey + float32(math.Sin(ang))*r
			vector.DrawFilledRect(screen, sx-3, sy-3, 6, 6, colGold, false)
		}

	case "arrow":
		// Flying wooden arrow(s) from archer bow to enemy with wind trail
		fly := min(float32(1.0), prog*1.65)
		offsets := []float32{0}
		if a.fx.IsSkill {
			offsets = []float32{-24, 0, 24}
		}
		for _, oy := range offsets {
			ax := hx + (ex-hx)*fly
			ay := hy - 14 + oy*fly
			// Wind trail
			vector.StrokeLine(screen, ax-48, ay, ax-12, ay, 2, color.RGBA{0xD8, 0xEC, 0xD0, alpha / 2}, false)
			// Wooden shaft
			vector.StrokeLine(screen, ax-28, ay, ax+12, ay, 4, color.RGBA{0xB0, 0x7A, 0x42, alpha}, false)
			// Fletching feathers
			vector.StrokeLine(screen, ax-28, ay-6, ax-20, ay, 3, color.RGBA{0x76, 0xC8, 0x62, alpha}, false)
			vector.StrokeLine(screen, ax-28, ay+6, ax-20, ay, 3, color.RGBA{0x76, 0xC8, 0x62, alpha}, false)
			// Steel arrowhead
			vector.DrawFilledRect(screen, ax+10, ay-4, 10, 8, color.RGBA{0xE8, 0xF2, 0xFA, alpha}, false)
			vector.DrawFilledRect(screen, ax+18, ay-2, 5, 4, color.RGBA{0xFF, 0xFF, 0xFF, alpha}, false)
		}
		if fly >= 0.92 {
			vector.StrokeCircle(screen, ex, ey-10, 14+38*(prog-0.5), 3, color.RGBA{0x96, 0xCA, 0x72, alpha}, false)
		}

	case "dagger":
		// Twin quick merchant dagger X-slash + gleaming gold coin sparks
		p := min(float32(1.0), prog*1.7)
		vector.StrokeLine(screen, ex-64, ey-54, ex-64+128*p, ey-54+108*p, 6, color.RGBA{0xE6, 0xEE, 0xF8, alpha}, false)
		vector.StrokeLine(screen, ex+64, ey-54, ex+64-128*p, ey-54+108*p, 6, color.RGBA{0xF2, 0xC6, 0x54, alpha}, false)
		coins := 4
		if a.fx.IsSkill {
			coins = 8
		}
		for i := 0; i < coins; i++ {
			ang := float64(i)*2*math.Pi/float64(coins) + float64(prog)*1.2
			r := float32(18 + prog*58)
			cx := ex + float32(math.Cos(ang))*r
			cy := ey + float32(math.Sin(ang))*r
			vector.DrawFilledCircle(screen, cx, cy, 5, color.RGBA{0xEB, 0xBE, 0x5E, alpha}, false)
		}

	case "fireball":
		// Blazing mage fireball projectile with ember trail + explosion burst
		fly := min(float32(1.0), prog*1.55)
		fx := hx + (ex-hx)*fly
		fy := hy - 12 - float32(math.Sin(float64(fly)*math.Pi))*24
		rad := float32(16)
		if a.fx.IsSkill {
			rad = 24
		}
		if fly < 0.96 {
			// Ember trail
			vector.DrawFilledCircle(screen, fx-24, fy+4, rad*0.55, color.RGBA{0xE0, 0x52, 0x24, alpha / 2}, false)
			vector.DrawFilledCircle(screen, fx-12, fy+2, rad*0.75, color.RGBA{0xF5, 0x8A, 0x28, alpha}, false)
			// Fireball core
			vector.DrawFilledCircle(screen, fx, fy, rad, color.RGBA{0xFF, 0x7A, 0x24, alpha}, false)
			vector.DrawFilledCircle(screen, fx, fy, rad*0.58, color.RGBA{0xFF, 0xF0, 0x9C, alpha}, false)
		} else {
			// Explosion burst on enemy
			burstR := rad + (prog-0.55)*120
			vector.DrawFilledCircle(screen, ex, ey, burstR*0.65, color.RGBA{0xFF, 0x84, 0x2A, alpha / 2}, false)
			vector.StrokeCircle(screen, ex, ey, burstR, 5, color.RGBA{0xFF, 0xD2, 0x5A, alpha}, false)
		}

	case "shield":
		// Defensive cyan aura around hero
		vector.StrokeCircle(screen, hx-18, hy, 56+prog*20, 5, color.RGBA{0x5E, 0xBE, 0xCA, alpha}, false)
		vector.StrokeCircle(screen, hx-18, hy, 44+prog*14, 2, color.RGBA{0xD6, 0xF4, 0xFA, alpha}, false)

	case "heal":
		// Rising emerald + gold crosses around hero
		for i := 0; i < 4; i++ {
			px := hx - 54 + float32(i*26)
			py := hy + 28 - prog*72 - float32((i%2)*16)
			vector.DrawFilledRect(screen, px-2, py-7, 4, 14, color.RGBA{0x96, 0xCA, 0x72, alpha}, false)
			vector.DrawFilledRect(screen, px-7, py-2, 14, 4, color.RGBA{0x96, 0xCA, 0x72, alpha}, false)
		}
	}

	// Floating damage / status popup
	if a.fx.DmgText != "" {
		tx := int(ex) - 24
		ty := int(ey-72) - int(prog*34)
		col := colGold
		if a.fx.Kind == "shield" {
			tx, ty = int(hx)-42, int(hy-86)-int(prog*26)
			col = colCyan
		} else if a.fx.Kind == "heal" {
			tx, ty = int(hx)-34, int(hy-86)-int(prog*26)
			col = colGreen
		} else if a.fx.IsSkill {
			col = colRed
		}
		a.drawText(screen, a.fx.DmgText, tx+2, ty+2, 24, color.RGBA{0x10, 0x0C, 0x0A, alpha})
		a.drawText(screen, a.fx.DmgText, tx, ty, 24, color.RGBA{col.R, col.G, col.B, alpha})
	}
}

func (a *App) drawSidePanel(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	drawBox(screen, x, y, w, h, colPanelBg, colBorder)
	maxW := w - 28

	cy := y + 14
	a.drawTextClipped(screen, "["+a.i18n.T("panel.stats")+"]", x+14, cy, maxW, 16, colGold)
	cy += 24
	a.drawTextClipped(screen, fmt.Sprintf("ATK:%d DEF:%d", e.PlayerATK(), e.PlayerDEF()), x+14, cy, maxW, 15, colCream)
	cy += 20
	a.drawTextClipped(screen, fmt.Sprintf("STR:%d AGI:%d INT:%d CHA:%d", e.Player.Stats.STR, e.Player.Stats.AGI, e.Player.Stats.INT, e.Player.Stats.CHA), x+14, cy, maxW, 14, colMuted)
	cy += 22
	wName, aName := "-", "-"
	if wItem, ok := e.Cat.ItemByID[e.Player.WeaponID]; ok {
		wName = wItem.Name.Get(lang)
	}
	if aItem, ok := e.Cat.ItemByID[e.Player.ArmorID]; ok {
		aName = aItem.Name.Get(lang)
	}
	a.drawTextClipped(screen, "WPN: "+wName, x+14, cy, maxW, 14, colAmber)
	cy += 20
	a.drawTextClipped(screen, "ARM: "+aName, x+14, cy, maxW, 14, colCyan)
	cy += 28

	// Inventory
	a.drawTextClipped(screen, "["+a.i18n.T("panel.inventory", e.UsedCarry(), e.MaxCarry())+"]", x+14, cy, maxW, 16, colGold)
	cy += 24
	keys := make([]string, 0, len(e.Player.Inventory))
	for id, qty := range e.Player.Inventory {
		if qty > 0 {
			keys = append(keys, id)
		}
	}
	sort.Strings(keys)
	for i, id := range keys {
		if i >= 7 {
			a.drawText(screen, fmt.Sprintf("... +%d", len(keys)-7), x+14, cy, 14, colMuted)
			cy += 20
			break
		}
		it := e.Cat.ItemByID[id]
		a.drawTextClipped(screen, fmt.Sprintf("- %s x%d", it.Name.Get(lang), e.Player.Inventory[id]), x+14, cy, maxW, 14, colCream)
		cy += 20
	}

	// Chronicle Logs (strictly measured so lines never overflow sidebar)
	cy = max(cy+14, y+h-210)
	a.drawTextClipped(screen, "["+a.i18n.T("panel.log")+"]", x+14, cy, maxW, 16, colGold)
	cy += 24
	start := max(0, len(e.Logs)-6)
	for _, line := range e.Logs[start:] {
		if cy > y+h-24 {
			break
		}
		cy = a.drawTextWrapped(screen, "> "+line, x+14, cy, maxW, 13, 18, colMuted)
		cy += 4
	}
}

func (a *App) drawGauge(screen *ebiten.Image, x, y, w, h int, label string, cur, maxVal int, fillCol color.RGBA) {
	a.drawText(screen, label, x, y-1, 15, fillCol)
	labelW := int(a.measureWidth(label, 15))
	bx := x + max(44, labelW+10)
	vector.DrawFilledRect(screen, float32(bx), float32(y), float32(w), float32(h), colBarBg, false)
	if maxVal > 0 && cur > 0 {
		ratio := float32(cur) / float32(maxVal)
		if ratio > 1 {
			ratio = 1
		}
		vector.DrawFilledRect(screen, float32(bx), float32(y), float32(w)*ratio, float32(h), fillCol, false)
	}
	vector.StrokeRect(screen, float32(bx), float32(y), float32(w), float32(h), 1, colBorder, false)
	a.drawText(screen, fmt.Sprintf("%d/%d", cur, maxVal), bx+w+8, y-1, 14, colCream)
}

func (a *App) measureWidth(s string, size float64) float64 {
	face := &text.GoTextFace{Source: a.assets.FontSource, Size: size}
	w, _ := text.Measure(s, face, 0)
	return w
}

func (a *App) drawText(screen *ebiten.Image, s string, x, y int, size float64, c color.RGBA) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	face := &text.GoTextFace{Source: a.assets.FontSource, Size: size}
	text.Draw(screen, s, face, op)
}

// drawTextClipped truncates s with "…" strictly by rendered pixel width so it never overflows maxW.
func (a *App) drawTextClipped(screen *ebiten.Image, s string, x, y, maxW int, size float64, c color.RGBA) {
	if maxW <= 0 || a.measureWidth(s, size) <= float64(maxW) {
		a.drawText(screen, s, x, y, size, c)
		return
	}
	runes := []rune(s)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + "…"
		if a.measureWidth(cand, size) <= float64(maxW) {
			a.drawText(screen, cand, x, y, size, c)
			return
		}
	}
	a.drawText(screen, "…", x, y, size, c)
}

// drawTextWrapped wraps s across lines strictly within maxW pixels and returns the next Y position.
func (a *App) drawTextWrapped(screen *ebiten.Image, s string, x, y, maxW int, size float64, lineH int, c color.RGBA) int {
	if maxW <= 0 || a.measureWidth(s, size) <= float64(maxW) {
		a.drawText(screen, s, x, y, size, c)
		return y + lineH
	}
	runes := []rune(s)
	cur := ""
	cy := y
	for _, r := range runes {
		next := cur + string(r)
		if cur != "" && a.measureWidth(next, size) > float64(maxW) {
			a.drawText(screen, strings.TrimSpace(cur), x, cy, size, c)
			cy += lineH
			cur = string(r)
		} else {
			cur = next
		}
	}
	if strings.TrimSpace(cur) != "" {
		a.drawText(screen, strings.TrimSpace(cur), x, cy, size, c)
		cy += lineH
	}
	return cy
}

func drawBox(screen *ebiten.Image, x, y, w, h int, fill, border color.RGBA) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), fill, false)
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 1.5, border, false)
	if w > 8 && h > 8 {
		vector.DrawFilledRect(screen, float32(x+2), float32(y+1), float32(w-4), 1, color.RGBA{0xFF, 0xEA, 0xC4, 0x1E}, false)
	}
}

// computeWalkTransform calculates smooth grounded tile-to-tile glide and selects the
// 3-beat walk cycle (0..22% push-off walk_mid -> 22..76% extended walk1/walk2 -> 76..100% walk_mid).
// Vertical bob is kept near zero (<=0.6px) and ScaleY is strictly 1.0 (zero rubbery stretching).
func computeWalkTransform(moveTimer, walkStep, tick int, moveDX, moveDY, worldScale float64) (offX, offY, bob float64, frameIdx int, scaleY float64) {
	if moveTimer > 0 {
		progress := 1.0 - float64(moveTimer)/float64(walkDuration)
		rem := 1.0 - progress
		stepPx := float64(ui.TileSize) * worldScale
		offX = -moveDX * rem * stepPx
		offY = -moveDY * rem * stepPx

		// Subtle natural head-dip (max 0.6px, never hopping)
		bob = math.Sin(math.Pi*progress) * 0.6
		if progress >= 0.22 && progress <= 0.76 {
			if walkStep%2 == 0 {
				frameIdx = 1 // left stride
			} else {
				frameIdx = 3 // right stride
			}
		} else {
			frameIdx = 2 // smooth push-off & weight-transfer passing frame (walk_mid)
		}
		return offX, offY, bob, frameIdx, 1.0
	}
	// Grounded 16-bit idle (zero rubbery ScaleY stretching)
	return 0, 0, 0, 0, 1.0
}
