package gfx

import (
	"fmt"
	"image/color"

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

func (a *App) drawInventory(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()

	// Header
	title := a.i18n.Pick("장비 및 인벤토리  [Tab: 슬롯/가방 전환 · Q/E: 방향 회전 · Enter: 장착/사용 · U: 해제 · I/Esc: 닫기]",
		"Equipment & Inventory  [Tab: Slots/Bag · Q/E: Rotate · Enter: Equip/Use · U: Unequip · I/Esc: Close]")
	a.drawTextClipped(screen, title, x+20, y+16, w-40, 17, colGold)

	// Left Pane: 4-Directional Fitting Room + 6 Equipment Slots
	leftW := 430
	lx, ly, lh := x+18, y+48, h-66
	leftBorder := colBorder
	if a.invFocusEquip {
		leftBorder = colGold
	}
	drawBox(screen, lx, ly, leftW, lh, color.RGBA{0x18, 0x15, 0x12, 0xFF}, leftBorder)

	// Live 4-Direction Paper-Doll Fitting Room Box
	prevW, prevH := leftW-28, 224
	px, py := lx+14, ly+14
	drawBox(screen, px, py, prevW, prevH, color.RGBA{0x24, 0x30, 0x24, 0xFF}, colBorder)

	dir := a.invPreviewFacingDir()
	dirLabelsKO := []string{"정면 (↓)", "우측 (→)", "뒷모습 (↑)", "좌측 (←)"}
	dirLabelsEN := []string{"Front (↓)", "Right (→)", "Back (↑)", "Left (←)"}
	dirLbl := a.i18n.Pick(dirLabelsKO[a.invPreviewDir%4], dirLabelsEN[a.invPreviewDir%4])
	a.drawText(screen, "[Q] ◀  "+dirLbl+"  ▶ [E]", px+14, py+10, 14, colCream)

	if pr := a.playerRenderer(); pr != nil {
		pose := MotionPose{
			Frame:      "idle",
			ScaleY:     1.0,
			Facing:     dir,
			FacingLeft: dir == DirLeft,
		}
		if sp := renderDetail(pr, pose); sp != nil {
			sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
			sc := 168.0 / sh
			if a.engine.Player.ClassID == "base" {
				sc = float64(int(168.0 / sh))
				if sc < 1 {
					sc = 1
				}
			}
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterNearest
			op.GeoM.Translate(-sw/2, -sh/2)
			if dir == DirLeft {
				op.GeoM.Scale(-sc, sc)
			} else {
				op.GeoM.Scale(sc, sc)
			}
			op.GeoM.Translate(float64(px+prevW/2), float64(py+prevH/2+14))
			screen.DrawImage(sp, op)
		}
	}

	// Total Combat Stats Summary Bar
	statY := py + prevH + 10
	statLine := fmt.Sprintf("ATK %d   |   DEF %d   |   %s %d/%d",
		e.PlayerATK(), e.PlayerDEF(),
		a.i18n.Pick("적재", "Carry"), e.UsedCarry(), e.MaxCarry())
	a.drawText(screen, statLine, lx+18, statY, 15, colCyan)

	// 6 Equipment Slots
	slotLabels := map[game.EquipSlot][2]string{
		game.SlotHead:      {"투구/모자", "Head"},
		game.SlotArmor:     {"갑옷/의상", "Body"},
		game.SlotWeapon:    {"무기", "Weapon"},
		game.SlotBack:      {"등/망토", "Back"},
		game.SlotBoots:     {"신발", "Boots"},
		game.SlotAccessory: {"장신구", "Accessory"},
	}
	sy := statY + 30
	rowH := 48
	for idx, slot := range game.AllEquipSlots {
		ry := sy + idx*(rowH+6)
		if ry+rowH > ly+lh-8 {
			break
		}
		selected := a.invFocusEquip && idx == a.invSlotCursor
		bg := color.RGBA{0x22, 0x1E, 0x1A, 0xFF}
		bd := colBorder
		if selected {
			bg = colSelectBg
			bd = colGold
		}
		drawBox(screen, lx+14, ry, leftW-28, rowH, bg, bd)
		lbl := a.i18n.Pick(slotLabels[slot][0], slotLabels[slot][1])
		a.drawText(screen, lbl, lx+24, ry+6, 13, colMuted)

		eqID := e.EquippedID(slot)
		if eqID != "" {
			if it, ok := e.Cat.ItemByID[eqID]; ok {
				a.drawTextClipped(screen, it.Name.Get(lang), lx+24, ry+23, leftW-150, 15, colCream)
				bonus := formatItemStats(it)
				bw := a.measureWidth(bonus, 13)
				a.drawText(screen, bonus, lx+leftW-24-int(bw), ry+24, 13, colGreen)
			}
		} else {
			a.drawText(screen, a.i18n.Pick("(비어 있음)", "(Empty)"), lx+24, ry+23, 14, colMuted)
		}
	}

	// Right Pane: Category Tabs + Inventory Item List + Stat Diff Tooltip
	rx := lx + leftW + 16
	rw := (x + w - 18) - rx
	rightBorder := colBorder
	if !a.invFocusEquip {
		rightBorder = colGold
	}
	drawBox(screen, rx, ly, rw, lh, color.RGBA{0x18, 0x15, 0x12, 0xFF}, rightBorder)

	// Category Tabs
	tabNamesKO := []string{"[1] 전체", "[2] 장비", "[3] 소비", "[4] 교역/전리품"}
	tabNamesEN := []string{"[1] All", "[2] Gear", "[3] Food/Pot", "[4] Trade/Loot"}
	tabW := (rw - 36) / 4
	for i := range invCategories {
		tx := rx + 14 + i*(tabW+4)
		ty := ly + 12
		bg := colBarBg
		col := colMuted
		if i == a.invCatIdx {
			bg = colSelectBg
			col = colGold
		}
		drawBox(screen, tx, ty, tabW, 30, bg, colBorder)
		lbl := a.i18n.Pick(tabNamesKO[i], tabNamesEN[i])
		a.drawTextClipped(screen, lbl, tx+10, ty+7, tabW-16, 14, col)
	}

	entries := e.FilteredInventory(invCategories[a.invCatIdx])
	listY := ly + 54
	tooltipH := 118
	listH := lh - 54 - tooltipH - 20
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
				vector.DrawFilledRect(screen, float32(rx+12), float32(iy), float32(rw-24), float32(itemH-4), colSelectBg, false)
				vector.StrokeRect(screen, float32(rx+12), float32(iy), float32(rw-24), float32(itemH-4), 1, colGold, false)
			}
			tag := itemTypeTag(ent.Item.Type, a.i18n.Lang() == "ko")
			line := fmt.Sprintf("[%s] %s  ×%d", tag, ent.Item.Name.Get(lang), ent.Qty)
			a.drawTextClipped(screen, line, rx+22, iy+10, rw-220, 15, colCream)

			st := formatItemStats(ent.Item)
			sw := a.measureWidth(st, 13)
			a.drawText(screen, st, rx+rw-24-int(sw), iy+12, 13, colAmber)
		}
	}

	// Bottom Detail & Stat Diff Comparison Box
	tipY := ly + lh - tooltipH - 12
	drawBox(screen, rx+14, tipY, rw-28, tooltipH, color.RGBA{0x13, 0x11, 0x0F, 0xFF}, colBorder)
	if !a.invFocusEquip && len(entries) > 0 && a.invCursor < len(entries) {
		sel := entries[a.invCursor].Item
		a.drawTextClipped(screen, sel.Name.Get(lang), rx+24, tipY+10, rw-48, 16, colGold)
		a.drawTextWrapped(screen, sel.Desc.Get(lang), rx+24, tipY+34, rw-48, 14, 20, colCream)
		if game.IsEquippable(sel.Type) {
			dATK, dDEF, dCarry := e.ItemStatDiff(sel.ID)
			diffTxt := fmt.Sprintf("%s  ATK %+d  |  DEF %+d  |  %s %+d    [Enter: %s]",
				a.i18n.Pick("장착 시 변화:", "On Equip:"),
				dATK, dDEF, a.i18n.Pick("적재", "Carry"), dCarry,
				a.i18n.Pick("장착", "Equip"))
			diffCol := colGreen
			if dATK+dDEF+dCarry < 0 {
				diffCol = colRed
			}
			a.drawTextClipped(screen, diffTxt, rx+24, tipY+tooltipH-28, rw-48, 14, diffCol)
		} else if sel.Type == data.ItemFood || sel.Type == data.ItemPotion {
			a.drawText(screen, a.i18n.Pick("[Enter] 사용하여 체력/허기/기력 회복", "[Enter] Consume item"), rx+24, tipY+tooltipH-28, 14, colCyan)
		} else {
			a.drawText(screen, a.i18n.Pick("마을 시장에서 시세에 따라 판매할 수 있습니다.", "Sell at town markets for profit."), rx+24, tipY+tooltipH-28, 14, colMuted)
		}
	} else if a.invFocusEquip {
		slot := game.AllEquipSlots[a.invSlotCursor]
		eqID := e.EquippedID(slot)
		if eqID != "" {
			it := e.Cat.ItemByID[eqID]
			a.drawTextClipped(screen, it.Name.Get(lang), rx+24, tipY+10, rw-48, 16, colGold)
			a.drawTextWrapped(screen, it.Desc.Get(lang), rx+24, tipY+34, rw-48, 14, 20, colCream)
			a.drawText(screen, a.i18n.Pick("[Enter / U] 이 슬롯의 장비 장착 해제", "[Enter / U] Unequip this slot"), rx+24, tipY+tooltipH-28, 14, colAmber)
		} else {
			a.drawText(screen, a.i18n.Pick("장착된 장비가 없습니다. [Tab]을 눌러 가방에서 장비를 선택하세요.", "Slot is empty. Press [Tab] to pick gear from your bag."), rx+24, tipY+44, 14, colMuted)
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
