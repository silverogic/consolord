package gfx

import (
	"fmt"
	"image"
	"image/color"
	"sort"
	"strings"

	"github.com/silverogic/consolord/internal/data"
)

func gearSheetBlit(dst, src *image.NRGBA, dx, dy int) {
	sb := src.Bounds()
	db := dst.Bounds()
	for y := 0; y < sb.Dy(); y++ {
		ty := dy + y
		if ty < db.Min.Y || ty >= db.Max.Y {
			continue
		}
		for x := 0; x < sb.Dx(); x++ {
			tx := dx + x
			if tx < db.Min.X || tx >= db.Max.X {
				continue
			}
			c := src.NRGBAAt(sb.Min.X+x, sb.Min.Y+y)
			if c.A == 0 {
				continue
			}
			if c.A == 255 {
				dst.SetNRGBA(tx, ty, c)
				continue
			}
			bg := dst.NRGBAAt(tx, ty)
			a := int(c.A)
			inv := 255 - a
			dst.SetNRGBA(tx, ty, color.NRGBA{
				R: uint8((int(c.R)*a + int(bg.R)*inv) / 255),
				G: uint8((int(c.G)*a + int(bg.G)*inv) / 255),
				B: uint8((int(c.B)*a + int(bg.B)*inv) / 255),
				A: 255,
			})
		}
	}
}

func gearSheetFill(dst *image.NRGBA, r image.Rectangle, col color.NRGBA) {
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dst.SetNRGBA(x, y, col)
		}
	}
}

func gearSheetChecker(dst *image.NRGBA, r image.Rectangle, tile int) {
	r = r.Intersect(dst.Bounds())
	a := color.NRGBA{0x22, 0x26, 0x31, 0xFF}
	b := color.NRGBA{0x2A, 0x2F, 0x3C, 0xFF}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if (((x-r.Min.X)/tile)+((y-r.Min.Y)/tile))%2 == 0 {
				dst.SetNRGBA(x, y, a)
			} else {
				dst.SetNRGBA(x, y, b)
			}
		}
	}
}

func buildGearGridSheet(cells [][]*image.NRGBA, cellW, cellH, gap, pad int) *image.NRGBA {
	rows := len(cells)
	cols := 0
	for _, r := range cells {
		if len(r) > cols {
			cols = len(r)
		}
	}
	if rows == 0 || cols == 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	w := pad*2 + cols*cellW + (cols-1)*gap
	h := pad*2 + rows*cellH + (rows-1)*gap
	sheet := image.NewNRGBA(image.Rect(0, 0, w, h))
	gearSheetFill(sheet, sheet.Bounds(), color.NRGBA{0x18, 0x1A, 0x20, 0xFF})
	for ri, row := range cells {
		for ci, img := range row {
			if img == nil {
				continue
			}
			x := pad + ci*(cellW+gap)
			y := pad + ri*(cellH+gap)
			gearSheetChecker(sheet, image.Rect(x, y, x+cellW, y+cellH), 8)
			gearSheetBlit(sheet, img, x, y)
		}
	}
	return sheet
}

func gearSheetScale2(src *image.NRGBA) *image.NRGBA {
	return scaleNRGBANearest(src, src.Bounds().Dx()*2, src.Bounds().Dy()*2)
}

func sortedGearBindings() []data.GearBinding {
	b, err := data.LoadGearBindings()
	if err != nil || b == nil {
		return nil
	}
	out := append([]data.GearBinding(nil), b.Outfits...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func outfitTestAvatar(outfit, body string) data.AvatarSpec {
	return data.AvatarSpec{
		BodyType:   body,
		FaceShape:  "oval",
		Skin:       "warm",
		Face:       "calm",
		Expression: "calm",
		Beard:      "none",
		Eyewear:    "none",
		HairStyle:  "short",
		HairColor:  "brown",
		Head:       "short",
		Headgear:   "none",
		Outfit:     outfit,
	}
}

func baldGearAvatar(outfit, body string) data.AvatarSpec {
	spec := outfitTestAvatar(outfit, body)
	spec.HairStyle = "bald"
	spec.Head = "bald"
	spec.Headgear = "none"
	spec.Beard = "none"
	spec.BeardColor = ""
	return spec
}

func renderBaldGearAvatar(outfit, body string, dir FacingDir, scale int) (*image.NRGBA, error) {
	return RenderAvatarCPU(baldGearAvatar(outfit, body), MotionPose{Action: MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}, scale)
}

func buildGearContactSheets(baseRecipes, recipes []data.GearRecipe, opts GearPipelineOptions, layers map[string]*GearLayerOutput) (map[string]*image.NRGBA, error) {
	sheets := map[string]*image.NRGBA{}

	// 1) Directions sheet for every recipe layer (reference body = balanced if rendered).
	refBody := "balanced"
	if len(opts.BodyTypes) > 0 {
		found := false
		for _, b := range opts.BodyTypes {
			if b == "balanced" {
				found = true
				break
			}
		}
		if !found {
			refBody = opts.BodyTypes[0]
		}
	}
	var dirCells [][]*image.NRGBA
	// Top reference row: BALD character (no hair/headgear/beard) in 4 directions.
	var baldRow []*image.NRGBA
	for _, d := range []FacingDir{DirDown, DirRight, DirUp, DirLeft} {
		im, err := renderBaldGearAvatar("knight_plate", "balanced", d, 2)
		if err != nil {
			return nil, err
		}
		baldRow = append(baldRow, im)
	}
	dirCells = append(dirCells, baldRow)
	for i := 0; i < len(recipes); i += 4 {
		var row []*image.NRGBA
		for j := i; j < len(recipes) && j < i+4; j++ {
			r := recipes[j]
			for _, dirName := range opts.Dirs {
				if l := layers[r.ID+"|"+refBody+"|"+dirName]; l != nil {
					row = append(row, l.Image)
				}
			}
			// Pad between recipe blocks with a dark spacer so blocks stay readable.
			row = append(row, nil)
		}
		dirCells = append(dirCells, row)
	}
	sheets["sheets/gear_directions.png"] = buildGearGridSheet(dirCells, 128, 160, 4, 10)

	// 2) Body-type sheet across every bound outfit (bald verification avatars).
	bindings := sortedGearBindings()
	var bodyCells [][]*image.NRGBA
	for _, b := range bindings {
		var row []*image.NRGBA
		for _, bt := range opts.BodyTypes {
			im, err := renderBaldGearAvatar(b.ID, bt, DirDown, 2)
			if err != nil {
				return nil, err
			}
			row = append(row, gearSheetScale2(im))
		}
		bodyCells = append(bodyCells, row)
	}
	sheets["sheets/gear_bodytypes.png"] = buildGearGridSheet(bodyCells, 256, 320, 8, 12)

	// 3) Bald verification sheet: every bound outfit, down/right/up/left, no hair/headgear/beard.
	baldDirs := []FacingDir{DirDown, DirRight, DirUp, DirLeft}
	var baldCells [][]*image.NRGBA
	for _, b := range bindings {
		var row []*image.NRGBA
		for _, d := range baldDirs {
			im, err := renderBaldGearAvatar(b.ID, "balanced", d, 2)
			if err != nil {
				return nil, err
			}
			row = append(row, gearSheetScale2(im))
		}
		baldCells = append(baldCells, row)
	}
	sheets["sheets/gear_bald_verify.png"] = buildGearGridSheet(baldCells, 256, 320, 8, 12)

	// 4) P0 NPC presets bald verification sheet (preset body + balanced, 4 directions).
	var npcCells [][]*image.NRGBA
	for _, spec := range data.P0ExampleNpcSpecs() {
		resolved, err := data.ResolveNpcSpec(spec)
		if err != nil {
			return nil, fmt.Errorf("resolve NPC %s for proof sheet: %w", spec.ID, err)
		}
		for _, body := range []string{resolved.Avatar.BodyType, "balanced"} {
			var row []*image.NRGBA
			for _, d := range baldDirs {
				av := resolved.Avatar
				av.BodyType = body
				av.HairStyle = "bald"
				av.Head = "bald"
				av.Headgear = "none"
				av.Beard = "none"
				av.BeardColor = ""
				im, err := RenderAvatarCPU(av, MotionPose{Action: MotionIdle, Frame: "idle", Facing: d, ScaleY: 1}, 2)
				if err != nil {
					return nil, err
				}
				row = append(row, gearSheetScale2(im))
			}
			npcCells = append(npcCells, row)
		}
	}
	sheets["sheets/gear_npc_p0_bald.png"] = buildGearGridSheet(npcCells, 256, 320, 8, 12)

	// 5) P1 material / fold / weave detail sheet (2x zoomed single layers).
	materialIDs := []string{
		"knight_plate", "knight_plate_bottom", "archer_tunic", "mage_robe",
		"crimson_cloak", "pack", "bishop_robe", "guard_uniform",
	}
	var matCells [][]*image.NRGBA
	for _, id := range materialIDs {
		var row []*image.NRGBA
		for _, dirName := range []string{"down", "right", "up"} {
			if l := layers[id+"|"+refBody+"|"+dirName]; l != nil && l.Image != nil {
				row = append(row, gearSheetScale2(l.Image))
			}
		}
		if len(row) > 0 {
			matCells = append(matCells, row)
		}
	}
	if len(matCells) > 0 {
		// Owner rule: every proof sheet includes a BALD (no hair/headgear/beard) character reference.
		var matBaldRow []*image.NRGBA
		for _, dirName := range []string{"down", "right", "up"} {
			d, _ := gearDirByName(dirName)
			im, err := renderBaldGearAvatar("bishop_robe", refBody, d, 2)
			if err != nil {
				return nil, err
			}
			matBaldRow = append(matBaldRow, gearSheetScale2(im))
		}
		matCells = append(matCells, matBaldRow)
		sheets["sheets/gear_materials.png"] = buildGearGridSheet(matCells, 256, 320, 8, 12)
	}

	// 6) Explicit variant sheet: each variant group rendered as a BALD character
	// (base first, then variants in deterministic ID order), 2x zoom, front view.
	renderedIDs := map[string]bool{}
	for _, r := range recipes {
		renderedIDs[r.ID] = true
	}
	var variantCells [][]*image.NRGBA
	for _, base := range baseRecipes {
		if len(base.Variants) == 0 {
			continue
		}
		group := []data.GearRecipe{base}
		for _, r := range recipes {
			if r.BaseID == base.ID {
				group = append(group, r)
			}
		}
		hasVariant := false
		for _, r := range group {
			if r.VariantID != "" && renderedIDs[r.ID] {
				hasVariant = true
				break
			}
		}
		if !hasVariant {
			continue
		}
		var row []*image.NRGBA
		for _, r := range group {
			if !renderedIDs[r.ID] {
				continue
			}
			av := baldGearAvatar("", "balanced")
			switch EquipmentSlot(r.Slot) {
			case SlotTop, SlotFullBody:
				av.Outfit = r.ID
			case SlotCape:
				av.Outfit = "archer_tunic"
				av.Back = r.ID
			case SlotShoes:
				av.Outfit = "archer_tunic"
				av.Boots = r.ID
			default:
				continue
			}
			im, err := RenderAvatarCPU(av, MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}, 2)
			if err != nil {
				return nil, fmt.Errorf("render variant sheet %s: %w", r.ID, err)
			}
			row = append(row, gearSheetScale2(im))
		}
		if len(row) > 0 {
			variantCells = append(variantCells, row)
		}
	}
	if len(variantCells) > 0 {
		sheets["sheets/gear_variants.png"] = buildGearGridSheet(variantCells, 256, 320, 8, 12)
	}

	return sheets, nil
}

// buildGearIconSheet lays out the generated 32x32 item icons at 2x (64px
// cells, 8 per row). The first cell is a BALD character reference to satisfy
// the proof-sheet owner rule (every proof sheet includes a bald character).
func buildGearIconSheet(icons map[string]*image.NRGBA) *image.NRGBA {
	keys := make([]string, 0, len(icons))
	for k := range icons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var cells []*image.NRGBA
	if im, err := renderBaldGearAvatar("knight_plate", "balanced", DirDown, 2); err == nil {
		cells = append(cells, cropAndFitIcon(im, 64))
	}
	for _, k := range keys {
		im := icons[k]
		cells = append(cells, scaleNRGBANearest(im, 64, 64))
	}
	const perRow = 8
	var rows [][]*image.NRGBA
	for i := 0; i < len(cells); i += perRow {
		end := i + perRow
		if end > len(cells) {
			end = len(cells)
		}
		rows = append(rows, cells[i:end])
	}
	if len(rows) == 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	return buildGearGridSheet(rows, 64, 64, 4, 10)
}

// GearSheetLayoutDoc returns a deterministic human description of sheet row order.
func GearSheetLayoutDoc() string {
	var ids []string
	for _, b := range sortedGearBindings() {
		ids = append(ids, b.ID)
	}
	return "bald/body rows: " + strings.Join(ids, ", ")
}
