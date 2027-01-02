package gfx

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"

	"github.com/silverogic/consolord/internal/data"
)

// GearIconSize is the canonical inventory icon edge in pixels (32x32).
// Icons are generated deterministically from the rendered layer bbox crop and
// downscaled with nearest-neighbor so the pixel-art look stays crisp.
const GearIconSize = 32

// GearIconCatalogEntry documents one generated inventory item icon.
type GearIconCatalogEntry struct {
	ItemID       string `json:"item_id"`
	Type         string `json:"type"`
	AvatarPart   string `json:"avatar_part"`
	RecipeID     string `json:"recipe_id,omitempty"`
	Source       string `json:"source"` // gear_layer | embedded_png
	RelPath      string `json:"rel_path"`
	Size         int    `json:"size"`
	OpaquePixels int    `json:"opaque_pixels"`
}

// cropAndFitIcon crops im to its opaque bounding box (with a 1px transparent
// margin when possible) and nearest-neighbor scales it to fit inside size×size,
// centered on a transparent canvas.
func cropAndFitIcon(im *image.NRGBA, size int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	if im == nil || size <= 0 {
		return out
	}
	b := im.Bounds()
	minX, minY := b.Max.X, b.Max.Y
	maxX, maxY := b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if im.NRGBAAt(x, y).A == 0 {
				continue
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if maxX < minX || maxY < minY {
		return out
	}
	crop := im.SubImage(image.Rect(minX, minY, maxX+1, maxY+1)).(*image.NRGBA)
	cw, ch := crop.Bounds().Dx(), crop.Bounds().Dy()
	avail := size - 2
	if avail < 1 {
		avail = size
	}
	scale := minFloat(float64(avail)/float64(cw), float64(avail)/float64(ch))
	dw := int(float64(cw)*scale + 0.5)
	dh := int(float64(ch)*scale + 0.5)
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	scaled := scaleNRGBANearest(crop, dw, dh)
	dx := (size - dw) / 2
	dy := (size - dh) / 2
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			c := scaled.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			out.SetNRGBA(dx+x, dy+y, c)
		}
	}
	return out
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// RenderGearIcon renders one recipe layer (down/balanced) and converts its
// opaque layer bbox into a size×size inventory icon. Variant recipe IDs work.
func RenderGearIcon(recipeID string, size int) (*image.NRGBA, bool) {
	if size <= 0 {
		size = GearIconSize
	}
	book, err := data.LoadGearRecipes()
	if err != nil || book == nil {
		return nil, false
	}
	r, ok := book.ByID[recipeID]
	if !ok {
		return nil, false
	}
	im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, BaseCharacterSpec())
	warmGearLayer(im)
	icon := cropAndFitIcon(im, size)
	if measureGearImage(icon).OpaquePixels == 0 {
		return nil, false
	}
	return icon, true
}

func decodeEmbeddedIconPart(sub, id string) (*image.NRGBA, bool) {
	if sub == "" || id == "" {
		return nil, false
	}
	raw, err := assetsFS.ReadFile("assets/sprites/paperdoll/" + sub + "/" + id + ".png")
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, false
	}
	out := image.NewNRGBA(image.Rect(0, 0, im.Bounds().Dx(), im.Bounds().Dy()))
	for y := 0; y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			r, g, b, a := im.At(im.Bounds().Min.X+x, im.Bounds().Min.Y+y).RGBA()
			out.SetNRGBA(x, y, color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)})
		}
	}
	return out, true
}

// RenderItemIcon generates a runtime icon for an equipment item. When the
// item has no visual mapping (consumables, accessories, chainmail gap) it
// returns ok=false so callers keep the existing text-tag fallback.
func RenderItemIcon(item data.ItemDef, size int) (*image.NRGBA, bool) {
	if size <= 0 {
		size = GearIconSize
	}
	part := strings.TrimSpace(item.AvatarPart)
	if part == "" {
		return nil, false
	}
	bindings, _ := data.LoadGearBindings()
	switch item.Type {
	case data.ItemBack, data.ItemBag:
		if bindings != nil {
			part = bindings.NormalizeBackID(part)
		}
		if icon, ok := RenderGearIcon(part, size); ok {
			return icon, true
		}
		return nil, false
	case data.ItemHead:
		if src, ok := decodeEmbeddedIconPart("head", part); ok {
			icon := cropAndFitIcon(src, size)
			if measureGearImage(icon).OpaquePixels > 0 {
				return icon, true
			}
		}
		return nil, false
	case data.ItemWeapon:
		if bindings != nil {
			part = bindings.NormalizeWeaponID(part)
		}
		if src, ok := decodeEmbeddedIconPart("weapon", part); ok {
			icon := cropAndFitIcon(src, size)
			if measureGearImage(icon).OpaquePixels > 0 {
				return icon, true
			}
		}
		return nil, false
	default:
		if icon, ok := RenderGearIcon(part, size); ok {
			return icon, true
		}
		return nil, false
	}
}

// buildGearIcons renders icons for every catalog item that has a resolvable
// visual (gear layer or embedded head/weapon PNG). Ordering is item-ID sorted.
func buildGearIcons() (map[string]*image.NRGBA, []GearIconCatalogEntry, error) {
	cat, err := data.LoadCatalog()
	if err != nil {
		return nil, nil, err
	}
	book, err := data.LoadGearRecipes()
	if err != nil {
		return nil, nil, err
	}
	bindings, err := data.LoadGearBindings()
	if err != nil {
		return nil, nil, err
	}
	items := append([]data.ItemDef(nil), cat.Items...)
	// deterministic order
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].ID < items[j-1].ID; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
	icons := map[string]*image.NRGBA{}
	var entries []GearIconCatalogEntry
	for _, it := range items {
		part := strings.TrimSpace(it.AvatarPart)
		if part == "" {
			continue
		}
		icon, ok := RenderItemIcon(it, GearIconSize)
		if !ok {
			continue
		}
		rel := fmt.Sprintf("icons/%s.png", it.ID)
		icons[rel] = icon
		entry := GearIconCatalogEntry{
			ItemID: it.ID, Type: string(it.Type), AvatarPart: it.AvatarPart,
			RelPath: rel, Size: GearIconSize, OpaquePixels: measureGearImage(icon).OpaquePixels,
			Source: "gear_layer",
		}
		switch it.Type {
		case data.ItemHead:
			entry.Source = "embedded_png"
		case data.ItemWeapon:
			entry.Source = "embedded_png"
		case data.ItemBack, data.ItemBag:
			if target := bindings.NormalizeBackID(part); target != "" {
				if r, ok := book.ByID[target]; ok {
					entry.RecipeID = r.ID
				}
			}
		default:
			if r, ok := book.ByID[part]; ok {
				entry.RecipeID = r.ID
			}
		}
		entries = append(entries, entry)
	}
	return icons, entries, nil
}
