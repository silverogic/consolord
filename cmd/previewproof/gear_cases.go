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

	// 4-body-type fit matrix on the knight plate set.
	for _, body := range []string{"balanced", "compact", "broad", "tall"} {
		cases = append(cases, PreviewCase{
			ID:       "gear_body_" + body + "_knight_plate",
			Label:    strings.ToUpper("GEAR " + body + " KNIGHT PLATE"),
			Category: "body",
			Spec:     gearAvatar("knight_plate", body),
			Pose:     idleDown,
		})
	}

	// NPC P0 presets + bald no-hair/no-headgear verification cuts.
	specs := data.P0ExampleNpcSpecs()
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
	}

	return cases
}
