package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

// buildGearCases constructs the -preset gear case list from the recipe/binding
// YAML plus the P0 NPC presets (including bald no-hair/no-headgear verification
// cuts). It intentionally reuses the existing 3-stage viewport QA pipeline.
func buildGearCases() []PreviewCase {
	idleDown := gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: gfx.DirDown}
	var cases []PreviewCase

	bindings, err := data.LoadGearBindings()
	if err != nil || bindings == nil {
		return cases
	}
	outfits := append([]data.GearBinding(nil), bindings.Outfits...)
	sort.SliceStable(outfits, func(i, j int) bool { return outfits[i].ID < outfits[j].ID })

	gearAvatar := func(outfit, body string) data.AvatarSpec {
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

	// Playable classes (default class loadouts).
	for _, cls := range []string{"knight", "archer", "merchant", "mage"} {
		av := gfx.DefaultClassAvatar(cls, "warm", "calm", "", "brown")
		av.BodyType = "balanced"
		cases = append(cases, PreviewCase{
			ID:       "gear_class_" + cls + "_down",
			Label:    strings.ToUpper("GEAR CLASS " + cls),
			Category: "class",
			Spec:     av,
			Pose:     idleDown,
		})
	}

	// One front view per bound outfit (main 3-stage comparison sheet).
	for _, b := range outfits {
		cases = append(cases, PreviewCase{
			ID:       "gear_outfit_" + b.ID + "_down",
			Label:    strings.ToUpper("GEAR " + b.ID + " FRONT"),
			Category: "class",
			Spec:     gearAvatar(b.ID, "balanced"),
			Pose:     idleDown,
		})
	}

	// 4-direction matrix for every bound outfit.
	for _, b := range outfits {
		for _, dir := range []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp, gfx.DirLeft} {
			cases = append(cases, PreviewCase{
				ID:       fmt.Sprintf("gear_%s_%s", b.ID, dirName(dir)),
				Label:    fmt.Sprintf("%s %s", strings.ToUpper(b.ID), strings.ToUpper(dirName(dir))),
				Category: "dir4",
				Spec:     gearAvatar(b.ID, "balanced"),
				Pose:     gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: dir, FacingLeft: dir == gfx.DirLeft},
			})
		}
	}

	// 4-body-type fit matrix on representative outfits.
	for _, body := range []string{"balanced", "compact", "broad", "tall"} {
		cases = append(cases, PreviewCase{
			ID:       "gear_body_" + body + "_knight_plate",
			Label:    strings.ToUpper("GEAR " + body + " KNIGHT PLATE"),
			Category: "body",
			Spec:     gearAvatar("knight_plate", body),
			Pose:     idleDown,
		})
	}
	for _, outfit := range []string{"tavern_overalls", "bishop_robe"} {
		for _, body := range []string{"balanced", "compact", "broad", "tall"} {
			cases = append(cases, PreviewCase{
				ID:       "gear_body_" + body + "_" + outfit,
				Label:    strings.ToUpper("GEAR " + body + " " + outfit),
				Category: "body",
				Spec:     gearAvatar(outfit, body),
				Pose:     idleDown,
			})
		}
	}

	// Item-driven gear cases (back/cape aliases, boots, weapons).
	itemCases := []struct {
		id     string
		label  string
		mutate func(*data.AvatarSpec)
	}{
		{"gear_item_plate_knight_cape", "PLATE + KNIGHT CAPE", func(a *data.AvatarSpec) { a.Back = "knight_cape" }},
		{"gear_item_archer_traveler_pack", "ARCHER + TRAVELER PACK", func(a *data.AvatarSpec) { a.Back = "traveler_pack" }},
		{"gear_item_merchant_pack", "MERCHANT + MERCHANT PACK", func(a *data.AvatarSpec) { a.Back = "merchant_pack" }},
		{"gear_item_crimson_cloak", "COAT + CRIMSON CLOAK", func(a *data.AvatarSpec) { a.Back = "crimson_cloak" }},
		{"gear_item_boots_leather", "ARCHER + COMMONER BOOTS", func(a *data.AvatarSpec) { a.Boots = "commoner_boots" }},
		{"gear_item_boots_steel", "KNIGHT + STEEL BOOTS", func(a *data.AvatarSpec) { a.Boots = "knight_boots" }},
		{"gear_item_weapon_sword", "KNIGHT + SWORD", func(a *data.AvatarSpec) { a.Weapon = "knight_sword" }},
		{"gear_item_weapon_staff", "MAGE + STAFF", func(a *data.AvatarSpec) { a.Weapon = "mage_staff" }},
	}
	itemOutfits := []string{"knight_plate", "archer_tunic", "merchant_coat", "merchant_coat", "archer_tunic", "knight_plate", "knight_plate", "mage_robe"}
	for i, ic := range itemCases {
		av := gearAvatar(itemOutfits[i], "balanced")
		ic.mutate(&av)
		cases = append(cases, PreviewCase{
			ID:       ic.id,
			Label:    strings.ToUpper("GEAR " + ic.label),
			Category: "item",
			Spec:     av,
			Pose:     idleDown,
		})
	}

	// Explicit variant coverage (tier/region/wear/emblem) — appears in main sheet.
	if book, err := data.LoadGearRecipes(); err == nil && book != nil {
		for _, r := range book.ExpandedRecipes {
			if r.VariantID == "" {
				continue
			}
			var av data.AvatarSpec
			switch gfx.EquipmentSlot(r.Slot) {
			case gfx.SlotTop, gfx.SlotFullBody:
				av = gearAvatar(r.ID, "balanced")
			case gfx.SlotCape:
				av = gearAvatar("archer_tunic", "balanced")
				av.Back = r.ID
			default:
				continue
			}
			cases = append(cases, PreviewCase{
				ID:       "gear_variant_" + r.ID + "_down",
				Label:    strings.ToUpper("GEAR VARIANT " + r.ID),
				Category: "item",
				Spec:     av,
				Pose:     idleDown,
			})
		}
	}

	// BALD (no hair/headgear/beard) verification cases in dir4 and body sheets
	// so every gear proof sheet carries a bald reference character.
	baldBase := gearAvatar("knight_plate", "balanced")
	baldBase.HairStyle = "bald"
	baldBase.Head = "bald"
	baldBase.Headgear = "none"
	baldBase.Beard = "none"
	baldBase.BeardColor = ""
	for _, dir := range []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp, gfx.DirLeft} {
		cases = append(cases, PreviewCase{
			ID:       "gear_bald_knight_plate_" + dirName(dir),
			Label:    strings.ToUpper("GEAR BALD KNIGHT PLATE " + dirName(dir)),
			Category: "dir4",
			Spec:     baldBase,
			Pose:     gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: dir, FacingLeft: dir == gfx.DirLeft},
		})
	}
	for _, body := range []string{"balanced", "compact", "broad", "tall"} {
		av := gearAvatar("knight_plate", body)
		av.HairStyle = "bald"
		av.Head = "bald"
		av.Headgear = "none"
		av.Beard = "none"
		av.BeardColor = ""
		cases = append(cases, PreviewCase{
			ID:       "gear_body_" + body + "_bald_knight_plate",
			Label:    strings.ToUpper("GEAR " + body + " BALD KNIGHT PLATE"),
			Category: "body",
			Spec:     av,
			Pose:     idleDown,
		})
	}

	// Motion coverage with gear (walk stride + attack).
	cases = append(cases,
		PreviewCase{
			ID:       "gear_motion_knight_stride0",
			Label:    "GEAR KNIGHT STRIDE0",
			Category: "motion",
			Spec:     gearAvatar("knight_plate", "balanced"),
			Pose:     gfx.MotionPose{Frame: "stride0", ScaleY: 1, Facing: gfx.DirRight},
		},
		PreviewCase{
			ID:       "gear_motion_archer_attack",
			Label:    "GEAR ARCHER ATTACK",
			Category: "motion",
			Spec:     gearAvatar("archer_tunic", "balanced"),
			Pose:     gfx.MotionPose{Frame: "attack", ScaleY: 1, Facing: gfx.DirRight},
		},
	)

	// NPC P0 presets + bald no-hair/no-headgear verification cuts.
	specs := data.P0ExampleNpcSpecs()
	allDirs := []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp, gfx.DirLeft}
	for i, npc := range specs {
		resolved, err := data.ResolveNpcSpec(npc)
		if err != nil {
			continue
		}
		av := resolved.Avatar
		name := "npc_tavern_keeper"
		if i == 1 {
			name = "npc_bishop"
		}
		cases = append(cases, PreviewCase{
			ID:       "gear_" + name + "_down",
			Label:    strings.ToUpper("GEAR " + name + " PRESET"),
			Category: "edge",
			Spec:     av,
			Pose:     idleDown,
		})
		bald := av
		bald.HairStyle = "bald"
		bald.Head = "bald"
		bald.Headgear = "none"
		bald.Beard = "none"
		bald.BeardColor = ""
		cases = append(cases, PreviewCase{
			ID:       "gear_" + name + "_bald_down",
			Label:    strings.ToUpper("GEAR " + name + " BALD"),
			Category: "edge",
			Spec:     bald,
			Pose:     idleDown,
		})
		// Full 4-direction NPC P0 and bald verification sheet cases.
		for _, dir := range allDirs {
			pose := gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: dir, FacingLeft: dir == gfx.DirLeft}
			cases = append(cases, PreviewCase{
				ID:       "gear_" + name + "_turn_" + dirName(dir),
				Label:    strings.ToUpper("GEAR " + name + " " + dirName(dir)),
				Category: "npc",
				Spec:     av,
				Pose:     pose,
			})
			cases = append(cases, PreviewCase{
				ID:       "gear_" + name + "_bald_turn_" + dirName(dir),
				Label:    strings.ToUpper("GEAR " + name + " BALD " + dirName(dir)),
				Category: "npc",
				Spec:     bald,
				Pose:     pose,
			})
		}
	}

	return cases
}
