package gfx

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
)

var invCategories = []string{"all", "equip", "consume", "trade"}

// updateInventory handles pure keyboard-driven Equipment & Inventory interaction (zero mouse required).
func (a *App) updateInventory() {
	e := a.engine
	if e == nil {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyI) {
		e.Screen = game.ScreenExplore
		a.sound.PlaySFX("click")
		return
	}
	// [Q] / [E]: Rotate 4-directional fitting-room preview (Down -> Right -> Up -> Left)
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		a.invPreviewDir = (a.invPreviewDir + 3) % 4
		a.sound.PlaySFX("click")
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		a.invPreviewDir = (a.invPreviewDir + 1) % 4
		a.sound.PlaySFX("click")
	}
	// [Tab]: Toggle focus between Inventory List (false) and 6 Equipment Slots (true)
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		a.invFocusEquip = !a.invFocusEquip
		a.sound.PlaySFX("click")
	}

	// Category filter keys [1..4] or Left/Right when focused on Inventory List
	if !a.invFocusEquip {
		if inpututil.IsKeyJustPressed(ebiten.Key1) {
			a.invCatIdx = 0
			a.invCursor = 0
			a.sound.PlaySFX("click")
		} else if inpututil.IsKeyJustPressed(ebiten.Key2) {
			a.invCatIdx = 1
			a.invCursor = 0
			a.sound.PlaySFX("click")
		} else if inpututil.IsKeyJustPressed(ebiten.Key3) {
			a.invCatIdx = 2
			a.invCursor = 0
			a.sound.PlaySFX("click")
		} else if inpututil.IsKeyJustPressed(ebiten.Key4) {
			a.invCatIdx = 3
			a.invCursor = 0
			a.sound.PlaySFX("click")
		} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyA) {
			a.invCatIdx = (a.invCatIdx + len(invCategories) - 1) % len(invCategories)
			a.invCursor = 0
			a.sound.PlaySFX("click")
		} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) || inpututil.IsKeyJustPressed(ebiten.KeyD) {
			a.invCatIdx = (a.invCatIdx + 1) % len(invCategories)
			a.invCursor = 0
			a.sound.PlaySFX("click")
		}
	}

	if a.invFocusEquip {
		// Navigate 6 Equipment Slots
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
			a.invSlotCursor = (a.invSlotCursor + len(game.AllEquipSlots) - 1) % len(game.AllEquipSlots)
			a.sound.PlaySFX("click")
		} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
			a.invSlotCursor = (a.invSlotCursor + 1) % len(game.AllEquipSlots)
			a.sound.PlaySFX("click")
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyU) {
			slot := game.AllEquipSlots[a.invSlotCursor]
			if e.UnequipSlot(slot) {
				a.sound.PlaySFX("coin")
			}
		}
		return
	}

	entries := e.FilteredInventory(invCategories[a.invCatIdx])
	if len(entries) == 0 {
		a.invCursor = 0
		return
	}
	if a.invCursor >= len(entries) {
		a.invCursor = len(entries) - 1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		a.invCursor = (a.invCursor + len(entries) - 1) % len(entries)
		a.sound.PlaySFX("click")
	} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		a.invCursor = (a.invCursor + 1) % len(entries)
		a.sound.PlaySFX("click")
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		sel := entries[a.invCursor].Item
		if game.IsEquippable(sel.Type) {
			if e.EquipFromInventory(sel.ID) {
				a.sound.PlaySFX("coin")
			}
		} else if sel.Type == data.ItemFood || sel.Type == data.ItemPotion {
			e.EatItem(sel.ID, false)
			a.sound.PlaySFX("heal")
		}
	}
}

func (a *App) invPreviewFacingDir() FacingDir {
	switch a.invPreviewDir % 4 {
	case 0:
		return DirDown
	case 1:
		return DirRight
	case 2:
		return DirUp
	default:
		return DirLeft
	}
}

type inventoryLayout struct {
	Header          image.Rectangle
	LeftPane        image.Rectangle
	PreviewBox      image.Rectangle
	PreviewDirLabel image.Rectangle
	PreviewSafeArea image.Rectangle
	StatsBar        image.Rectangle
	EquipSlots      []image.Rectangle
	RightPane       image.Rectangle
	CategoryTabs    [4]image.Rectangle
	ItemList        image.Rectangle
	TooltipBox      image.Rectangle
}

func computeInventoryLayout(x, y, w, h int) inventoryLayout {
	const (
		leftW      = 430
		prevH      = 290
		statsH     = 20
		slotGap    = 6
		tooltipH   = 118
		tabH       = 30
		panePad    = 14
		outerPadX  = 18
		headerTop  = 14
		paneTopOff = 46
	)
	ly := y + paneTopOff
	lh := h - paneTopOff - 18
	lx := x + outerPadX

	prevBox := image.Rect(lx+panePad, ly+12, lx+leftW-panePad, ly+12+prevH)
	dirLabel := image.Rect(prevBox.Min.X+14, prevBox.Min.Y+8, prevBox.Max.X-14, prevBox.Min.Y+28)
	safeArea := image.Rect(prevBox.Min.X+8, prevBox.Min.Y+32, prevBox.Max.X-8, prevBox.Max.Y-8)
	statsBar := image.Rect(lx+18, prevBox.Max.Y+10, lx+leftW-18, prevBox.Max.Y+10+statsH)

	slotCount := len(game.AllEquipSlots)
	slots := make([]image.Rectangle, 0, slotCount)
	sy := statsBar.Max.Y + 8
	availSlotsH := (ly + lh - 10) - sy
	rowH := 52
	if slotCount > 0 {
		maxRowH := (availSlotsH - (slotCount-1)*slotGap) / slotCount
		if maxRowH < rowH {
			rowH = max(32, maxRowH)
		}
	}
	for i := 0; i < slotCount; i++ {
		ry := sy + i*(rowH+slotGap)
		slots = append(slots, image.Rect(lx+panePad, ry, lx+leftW-panePad, ry+rowH))
	}

	rx := lx + leftW + 16
	rw := (x + w - outerPadX) - rx
	var tabs [4]image.Rectangle
	tabW := (rw - 28 - 12) / 4
	for i := range tabs {
		tx := rx + panePad + i*(tabW+4)
		tabs[i] = image.Rect(tx, ly+12, tx+tabW, ly+12+tabH)
	}
	tipY := ly + lh - tooltipH - 12
	tooltipBox := image.Rect(rx+panePad, tipY, rx+rw-panePad, tipY+tooltipH)
	itemList := image.Rect(rx+12, ly+54, rx+rw-12, tipY-10)

	return inventoryLayout{
		Header:          image.Rect(x+20, y+headerTop, x+w-20, y+headerTop+24),
		LeftPane:        image.Rect(lx, ly, lx+leftW, ly+lh),
		PreviewBox:      prevBox,
		PreviewDirLabel: dirLabel,
		PreviewSafeArea: safeArea,
		StatsBar:        statsBar,
		EquipSlots:      slots,
		RightPane:       image.Rect(rx, ly, rx+rw, ly+lh),
		CategoryTabs:    tabs,
		ItemList:        itemList,
		TooltipBox:      tooltipBox,
	}
}

// inventoryPreviewRect computes a clean scale and centered bounding rectangle for a 128x160
// (or high-res 320x400 detail) character sprite inside the inventory fitting room safe area.
func inventoryPreviewRect(spW, spH int, safe image.Rectangle) (scale float64, dst image.Rectangle) {
	if spW <= 0 || spH <= 0 || safe.Empty() {
		return 0, image.Rectangle{}
	}
	targetH := 240.0 // exact 1.5x of 128x160 (192x240) and 3x of 64x80 native atelier grid
	if float64(safe.Dy()) < targetH {
		targetH = float64(safe.Dy())
	}
	scale = targetH / float64(spH)
	if float64(spW)*scale > float64(safe.Dx()) {
		scale = float64(safe.Dx()) / float64(spW)
	}
	dw := int(math.Round(float64(spW) * scale))
	dh := int(math.Round(float64(spH) * scale))
	x0 := safe.Min.X + (safe.Dx()-dw)/2
	y0 := safe.Min.Y + (safe.Dy()-dh)/2
	return scale, image.Rect(x0, y0, x0+dw, y0+dh)
}

func (a *App) drawInventory(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	lay := computeInventoryLayout(x, y, w, h)

	// Header
	title := a.i18n.Pick("장비 및 인벤토리  [Tab: 슬롯/가방 전환 · Q/E: 방향 회전 · Enter: 장착/사용 · U: 해제 · I/Esc: 닫기]",
		"Equipment & Inventory  [Tab: Slots/Bag · Q/E: Rotate · Enter: Equip/Use · U: Unequip · I/Esc: Close]")
	a.drawTextClipped(screen, title, lay.Header.Min.X, lay.Header.Min.Y, lay.Header.Dx(), 17, colGold)

	// Left Pane: 4-Directional Fitting Room + 6 Equipment Slots
	lx, ly, leftW, lh := lay.LeftPane.Min.X, lay.LeftPane.Min.Y, lay.LeftPane.Dx(), lay.LeftPane.Dy()
	leftBorder := colBorder
	if a.invFocusEquip {
		leftBorder = colGold
	}
	drawBox(screen, lx, ly, leftW, lh, color.RGBA{0x18, 0x15, 0x12, 0xFF}, leftBorder)

	// Live 4-Direction Paper-Doll Fitting Room Box
	px, py, prevW, prevH := lay.PreviewBox.Min.X, lay.PreviewBox.Min.Y, lay.PreviewBox.Dx(), lay.PreviewBox.Dy()
	drawBox(screen, px, py, prevW, prevH, color.RGBA{0x24, 0x30, 0x24, 0xFF}, colBorder)

	dir := a.invPreviewFacingDir()
	dirLabelsKO := []string{"정면 (↓)", "우측 (→)", "뒷모습 (↑)", "좌측 (←)"}
	dirLabelsEN := []string{"Front (↓)", "Right (→)", "Back (↑)", "Left (←)"}
	dirLbl := a.i18n.Pick(dirLabelsKO[a.invPreviewDir%4], dirLabelsEN[a.invPreviewDir%4])
	a.drawTextClipped(screen, "[Q] ◀  "+dirLbl+"  ▶ [E]", lay.PreviewDirLabel.Min.X, lay.PreviewDirLabel.Min.Y, lay.PreviewDirLabel.Dx(), 14, colCream)

	if pr := a.playerRenderer(); pr != nil {
		pose := MotionPose{
			Frame:      "idle",
			ScaleY:     1.0,
			Facing:     dir,
			FacingLeft: dir == DirLeft,
		}
		if sp := renderDetail(pr, pose); sp != nil {
			sw, sh := sp.Bounds().Dx(), sp.Bounds().Dy()
			sc, dst := inventoryPreviewRect(sw, sh, lay.PreviewSafeArea)
			if sc > 0 && !dst.Empty() {
				vp := screen.SubImage(lay.PreviewSafeArea).(*ebiten.Image)
				op := newPixelDrawOptions()
				op.GeoM.Scale(sc, sc)
				if dir == DirLeft {
					op.GeoM.Scale(-1, 1)
					op.GeoM.Translate(float64(dst.Dx()), 0)
				}
				op.GeoM.Translate(float64(dst.Min.X), float64(dst.Min.Y))
				snapGeoMTranslation(&op.GeoM)
				vp.DrawImage(sp, op)
			}
		}
	}

	// Total Combat Stats Summary Bar
	statLine := fmt.Sprintf("ATK %d   |   DEF %d   |   %s %d/%d",
		e.PlayerATK(), e.PlayerDEF(),
		a.i18n.Pick("적재", "Carry"), e.UsedCarry(), e.MaxCarry())
	a.drawTextClipped(screen, statLine, lay.StatsBar.Min.X, lay.StatsBar.Min.Y, lay.StatsBar.Dx(), 15, colCyan)

	// 6 Equipment Slots
	slotLabels := map[game.EquipSlot][2]string{
		game.SlotHead:      {"투구/모자", "Head"},
		game.SlotArmor:     {"갑옷/의상", "Body"},
		game.SlotWeapon:    {"무기", "Weapon"},
		game.SlotBack:      {"등/망토", "Back"},
		game.SlotBoots:     {"신발", "Boots"},
		game.SlotAccessory: {"장신구", "Accessory"},
	}
	for idx, slot := range game.AllEquipSlots {
		if idx >= len(lay.EquipSlots) {
			break
		}
		sr := lay.EquipSlots[idx]
		ry, rowH := sr.Min.Y, sr.Dy()
		selected := a.invFocusEquip && idx == a.invSlotCursor
		bg := color.RGBA{0x22, 0x1E, 0x1A, 0xFF}
		bd := colBorder
		if selected {
			bg = colSelectBg
			bd = colGold
		}
		drawBox(screen, sr.Min.X, ry, sr.Dx(), rowH, bg, bd)
		lbl := a.i18n.Pick(slotLabels[slot][0], slotLabels[slot][1])
		a.drawText(screen, lbl, sr.Min.X+10, ry+6, 13, colMuted)

		eqID := e.EquippedID(slot)
		if eqID != "" {
			if it, ok := e.Cat.ItemByID[eqID]; ok {
				bonus := formatItemStats(it)
				bw := int(a.measureWidth(bonus, 13))
				nameMaxW := max(80, sr.Dx()-20-bw-12)
				a.drawTextClipped(screen, it.Name.Get(lang), sr.Min.X+10, ry+24, nameMaxW, 15, colCream)
				if bonus != "" {
					a.drawText(screen, bonus, sr.Max.X-10-bw, ry+25, 13, colGreen)
				}
			}
		} else {
			a.drawText(screen, a.i18n.Pick("(비어 있음)", "(Empty)"), sr.Min.X+10, ry+24, 14, colMuted)
		}
	}

	// Right Pane: Category Tabs + Inventory Item List + Stat Diff Tooltip
	rx, rw := lay.RightPane.Min.X, lay.RightPane.Dx()
	rightBorder := colBorder
	if !a.invFocusEquip {
		rightBorder = colGold
	}
	drawBox(screen, rx, ly, rw, lh, color.RGBA{0x18, 0x15, 0x12, 0xFF}, rightBorder)

	// Category Tabs
	tabNamesKO := []string{"[1] 전체", "[2] 장비", "[3] 소비", "[4] 교역/전리품"}
	tabNamesEN := []string{"[1] All", "[2] Gear", "[3] Food/Pot", "[4] Trade/Loot"}
	for i := range invCategories {
		tr := lay.CategoryTabs[i]
		bg := colBarBg
		col := colMuted
		if i == a.invCatIdx {
			bg = colSelectBg
			col = colGold
		}
		drawBox(screen, tr.Min.X, tr.Min.Y, tr.Dx(), tr.Dy(), bg, colBorder)
		lbl := a.i18n.Pick(tabNamesKO[i], tabNamesEN[i])
		a.drawTextClipped(screen, lbl, tr.Min.X+10, tr.Min.Y+7, tr.Dx()-16, 14, col)
	}

	entries := e.FilteredInventory(invCategories[a.invCatIdx])
	listY := lay.ItemList.Min.Y
	listH := lay.ItemList.Dy()
	if len(entries) == 0 {
		a.drawText(screen, a.i18n.Pick("이 카테고리에 보유한 아이템이 없습니다.", "No items in this category."), rx+24, listY+24, 15, colMuted)
	} else {
		itemH := 42
		maxVis := max(1, listH/itemH)
		start := 0
		if a.invCursor >= maxVis {
			start = a.invCursor - maxVis + 1
		}
		for i := start; i < len(entries) && i < start+maxVis; i++ {
			ent := entries[i]
			iy := listY + (i-start)*itemH
			sel := !a.invFocusEquip && i == a.invCursor
			if sel {
				vector.DrawFilledRect(screen, float32(lay.ItemList.Min.X), float32(iy), float32(lay.ItemList.Dx()), float32(itemH-4), colSelectBg, false)
				vector.StrokeRect(screen, float32(lay.ItemList.Min.X), float32(iy), float32(lay.ItemList.Dx()), float32(itemH-4), 1, colGold, false)
			}
			st := formatItemStats(ent.Item)
			sw := int(a.measureWidth(st, 13))
			lineMaxW := max(120, lay.ItemList.Dx()-24-sw-12)
			tag := itemTypeTag(ent.Item.Type, a.i18n.Lang() == "ko")
			line := fmt.Sprintf("[%s] %s  ×%d", tag, ent.Item.Name.Get(lang), ent.Qty)
			a.drawTextClipped(screen, line, lay.ItemList.Min.X+10, iy+10, lineMaxW, 15, colCream)
			if st != "" {
				a.drawText(screen, st, lay.ItemList.Max.X-12-sw, iy+12, 13, colAmber)
			}
		}
	}

	// Bottom Detail & Stat Diff Comparison Box
	tip := lay.TooltipBox
	tipY, tooltipH := tip.Min.Y, tip.Dy()
	drawBox(screen, tip.Min.X, tipY, tip.Dx(), tooltipH, color.RGBA{0x13, 0x11, 0x0F, 0xFF}, colBorder)
	if !a.invFocusEquip && len(entries) > 0 && a.invCursor < len(entries) {
		sel := entries[a.invCursor].Item
		a.drawTextClipped(screen, sel.Name.Get(lang), tip.Min.X+10, tipY+10, tip.Dx()-20, 16, colGold)
		a.drawTextWrapped(screen, sel.Desc.Get(lang), tip.Min.X+10, tipY+34, tip.Dx()-20, 14, 20, colCream)
		if game.IsEquippable(sel.Type) {
			dATK, dDEF, dCarry := e.ItemStatDiff(sel.ID)
			diffTxt := fmt.Sprintf("%s  ATK %+d  |  DEF %+d  |  %s %+d    [Enter: %s]",
				a.i18n.Pick("장착 시 변화:", "On Equip:"),
				dATK, dDEF, a.i18n.Pick("적재", "Carry"), dCarry,
				a.i18n.Pick("장착", "Equip"))
			if sel.Type == data.ItemWeapon {
				fit := int(math.Round(e.WeaponFitMultiplier(sel.ID) * 100))
				magicTag := ""
				if sel.Magic {
					magicTag = "  " + a.i18n.Pick("[마법 가능]", "[MAGIC]")
				}
				diffTxt += fmt.Sprintf("  |  %s %d%%%s",
					a.i18n.Pick("직업 적성", "Class fit"), fit, magicTag)
			} else if sel.Type == data.ItemArmor {
				fit := int(math.Round(e.ArmorFitMultiplier(sel.ID) * 100))
				diffTxt += fmt.Sprintf("  |  %s %s  %s %d%%",
					armorClassLabel(sel.AClass, a.i18n.Lang() == "ko"),
					a.i18n.Pick("방어구", "armor"),
					a.i18n.Pick("직업 적성", "class fit"), fit)
			}
			diffCol := colGreen
			if dATK+dDEF+dCarry < 0 {
				diffCol = colRed
			}
			a.drawTextClipped(screen, diffTxt, tip.Min.X+10, tipY+tooltipH-28, tip.Dx()-20, 14, diffCol)
		} else if sel.Type == data.ItemFood || sel.Type == data.ItemPotion {
			a.drawTextClipped(screen, a.i18n.Pick("[Enter] 사용하여 체력/허기/기력 회복", "[Enter] Consume item"), tip.Min.X+10, tipY+tooltipH-28, tip.Dx()-20, 14, colCyan)
		} else {
			a.drawTextClipped(screen, a.i18n.Pick("마을 시장에서 시세에 따라 판매할 수 있습니다.", "Sell at town markets for profit."), tip.Min.X+10, tipY+tooltipH-28, tip.Dx()-20, 14, colMuted)
		}
	} else if a.invFocusEquip {
		slot := game.AllEquipSlots[a.invSlotCursor]
		eqID := e.EquippedID(slot)
		if eqID != "" {
			it := e.Cat.ItemByID[eqID]
			a.drawTextClipped(screen, it.Name.Get(lang), tip.Min.X+10, tipY+10, tip.Dx()-20, 16, colGold)
			a.drawTextWrapped(screen, it.Desc.Get(lang), tip.Min.X+10, tipY+34, tip.Dx()-20, 14, 20, colCream)
			a.drawTextClipped(screen, a.i18n.Pick("[Enter / U] 이 슬롯의 장비 장착 해제", "[Enter / U] Unequip this slot"), tip.Min.X+10, tipY+tooltipH-28, tip.Dx()-20, 14, colAmber)
		} else {
			a.drawTextClipped(screen, a.i18n.Pick("장착된 장비가 없습니다. [Tab]을 눌러 가방에서 장비를 선택하세요.", "Slot is empty. Press [Tab] to pick gear from your bag."), tip.Min.X+10, tipY+44, tip.Dx()-20, 14, colMuted)
		}
	}
}

func formatItemStats(it data.ItemDef) string {
	s := ""
	if it.ATK > 0 {
		s += fmt.Sprintf("ATK+%d ", it.ATK)
	}
	if it.DEF > 0 {
		s += fmt.Sprintf("DEF+%d ", it.DEF)
	}
	if it.Carry > 0 {
		s += fmt.Sprintf("CARRY+%d ", it.Carry)
	}
	if it.HP > 0 {
		s += fmt.Sprintf("HP+%d ", it.HP)
	}
	if it.Hunger > 0 {
		s += fmt.Sprintf("FOOD+%d ", it.Hunger)
	}
	return s
}

func armorClassLabel(aclass string, ko bool) string {
	switch aclass {
	case "cloth":
		if ko {
			return "천"
		}
		return "Cloth"
	case "light":
		if ko {
			return "가벼움"
		}
		return "Light"
	case "heavy":
		if ko {
			return "중갑"
		}
		return "Heavy"
	default:
		return aclass
	}
}

func itemTypeTag(t data.ItemType, ko bool) string {
	switch t {
	case data.ItemHead:
		if ko {
			return "투구"
		}
		return "HEAD"
	case data.ItemArmor:
		if ko {
			return "갑옷"
		}
		return "BODY"
	case data.ItemWeapon:
		if ko {
			return "무기"
		}
		return "WEAP"
	case data.ItemBack, data.ItemBag:
		if ko {
			return "등"
		}
		return "BACK"
	case data.ItemBoots:
		if ko {
			return "신발"
		}
		return "BOOT"
	case data.ItemAccessory:
		if ko {
			return "장신"
		}
		return "ACC"
	case data.ItemFood:
		if ko {
			return "음식"
		}
		return "FOOD"
	case data.ItemPotion:
		if ko {
			return "물약"
		}
		return "POT"
	default:
		if ko {
			return "교역"
		}
		return "GOOD"
	}
}
