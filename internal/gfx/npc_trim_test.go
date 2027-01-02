package gfx

import (
	"bytes"
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

func TestNpcTrimTalkPromptAndPortraitsAllTwelve(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.RosterNPCs) != 12 {
		t.Fatalf("roster count = %d, want 12", len(cat.RosterNPCs))
	}
	app := &App{cat: cat, i18n: bundle, npcs: newNpcSystem()}

	// Generated bust portrait + 72px still sprite exist for every roster NPC.
	// (Bald character rule is covered by the proof sheets and the player avatar.)
	for _, spec := range cat.RosterNPCs {
		resolved, err := data.ResolveNpcSpec(spec)
		if err != nil {
			t.Fatalf("%s resolve: %v", spec.ID, err)
		}
		im, key := app.npcs.portraitRGBA(spec, 128)
		if im == nil || key == "" || im.Bounds().Dx() != 128 || im.Bounds().Dy() != 128 {
			t.Errorf("%s generated portrait invalid: %v key=%q", spec.ID, im, key)
		}
		if n := countOpaque(im); n < 1000 {
			t.Errorf("%s portrait too sparse: %d opaque px", spec.ID, n)
		}
		still := RenderAvatarStillRGBA(resolved.Avatar, DirDown)
		if still == nil {
			t.Errorf("%s 72px still missing", spec.ID)
		} else {
			opaque := 0
			for i := 0; i+3 < len(still.Pix); i += 4 {
				if still.Pix[i+3] > 0 {
					opaque++
				}
			}
			if opaque < 1000 {
				t.Errorf("%s 72px still too sparse: %d opaque px", spec.ID, opaque)
			}
		}
		// NPC turns toward a player standing within the interaction radius.
		want := FacingToward(10, 10, 11, 10, FacingFromString(spec.Facing))
		if got := NpcFacingFor(spec, 10, 10, 11, 10); got != want {
			t.Errorf("%s facing toward player = %v, want %v", spec.ID, got, want)
		}
		// Localized talk prompt formats name + role in both languages.
		for _, lang := range []i18n.Lang{i18n.LangKO, i18n.LangEN} {
			bundle.SetLang(lang)
			msg := bundle.T("prompt.talk_npc", spec.Name.Get(lang), spec.Role.Get(lang))
			if !strings.Contains(msg, spec.Name.Get(lang)) || !strings.Contains(msg, spec.Role.Get(lang)) {
				t.Errorf("%s/%v prompt missing name/role: %q", spec.ID, lang, msg)
			}
		}
	}
	bundle.SetLang(i18n.LangKO)

	// In real explore state, standing near a roster NPC shows the talk prompt
	// with name/role while the adjacent-counter case keeps the facility prompt.
	eng, err := game.NewEngine(cat, bundle, "Tester", "knight", 42)
	if err != nil {
		t.Fatal(err)
	}
	eng.CityID = "alderbury"
	eng.Zone = game.ZoneTown
	eng.DayMinutes = 10 * 60
	eng.Time = game.TimeNoon
	eng.LoadCurrentMap()
	eng.Map.PlayerX, eng.Map.PlayerY = 22, 11 // two tiles from merchant (24,11)
	msgKO, _ := app.explorePromptMessage(eng, "down")
	if !strings.Contains(msgKO, "[E] 대화 —") || !strings.Contains(msgKO, "상인 마틸다") || !strings.Contains(msgKO, "알더베리 시장 상인") {
		t.Fatalf("KO talk prompt = %q", msgKO)
	}
	bundle.SetLang(i18n.LangEN)
	msgEN, _ := app.explorePromptMessage(eng, "down")
	if !strings.Contains(msgEN, "[E] Talk —") || !strings.Contains(msgEN, "Merchant Matilda") || !strings.Contains(msgEN, "Alderbury Market Merchant") {
		t.Fatalf("EN talk prompt = %q", msgEN)
	}
	bundle.SetLang(i18n.LangKO)

	// Tavern interior: beside the keeper (off-tile counter) shows talk prompt;
	// even beside the adjacent counter tile the keeper within 2 tiles wins.
	eng.Zone = game.ZoneTavern
	eng.LoadCurrentMap()
	eng.Map.PlayerX, eng.Map.PlayerY = 11, 2
	msgKeep, _ := app.explorePromptMessage(eng, "down")
	if !strings.Contains(msgKeep, "대화") || !strings.Contains(msgKeep, "여관 주인 보린") {
		t.Fatalf("tavern keeper talk prompt = %q", msgKeep)
	}
	eng.Map.PlayerX, eng.Map.PlayerY = 10, 3
	msgKeep, _ = app.explorePromptMessage(eng, "down")
	if !strings.Contains(msgKeep, "대화") || !strings.Contains(msgKeep, "여관 주인 보린") {
		t.Fatalf("tavern keeper south-side talk prompt = %q", msgKeep)
	}
	eng.Map.PlayerX, eng.Map.PlayerY = 9, 2
	msgKeepAdj, _ := app.explorePromptMessage(eng, "down")
	if !strings.Contains(msgKeepAdj, "대화") || !strings.Contains(msgKeepAdj, "여관 주인 보린") {
		t.Fatalf("adjacent counter should not steal keeper talk prompt: %q", msgKeepAdj)
	}
	// Away from the keeper (>2 tiles) the adjacent counter prompt returns.
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 2
	msgCounter, _ := app.explorePromptMessage(eng, "down")
	if strings.Contains(msgCounter, "여관 주인 보린") || !strings.Contains(msgCounter, "카운터") {
		t.Fatalf("counter prompt at (13,2) = %q", msgCounter)
	}

	// Owner addendum: player south (10,4), solid counter tile in between at
	// (10,3), keeper north/inside at (10,2) => talk prompt still wins over the
	// adjacent K counter tile.
	rows := make([][]rune, 8)
	base := make([][]rune, 8)
	for y := range rows {
		rows[y] = make([]rune, 14)
		base[y] = make([]rune, 14)
		for x := range rows[y] {
			rows[y][x] = '.'
			base[y][x] = '.'
		}
	}
	rows[3][10] = 'K'
	base[3][10] = 'K'
	eng.Map = &game.TileMap{Width: 14, Height: 8, Tiles: rows, BaseTiles: base, PlayerX: 10, PlayerY: 4}
	msgAcross, _ := app.explorePromptMessage(eng, "up")
	if !strings.Contains(msgAcross, "[E] 대화 —") || !strings.Contains(msgAcross, "여관 주인 보린") || strings.Contains(msgAcross, "카운터") {
		t.Fatalf("across-counter talk prompt = %q", msgAcross)
	}
}

func TestNpcTrimRenderedAvatarAppearanceStable(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range cat.RosterNPCs {
		r1, err := data.ResolveNpcSpec(spec)
		if err != nil {
			t.Fatalf("%s resolve: %v", spec.ID, err)
		}
		r2, _ := data.ResolveNpcSpec(spec)
		if r1.Digest != r2.Digest || r1.Avatar != r2.Avatar || r1.Seed != r2.Seed {
			t.Errorf("%s non-deterministic resolution", spec.ID)
		}
		im1, err := RenderAvatarCPU(r1.Avatar, MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}, 1)
		if err != nil {
			t.Fatalf("%s render: %v", spec.ID, err)
		}
		im2, _ := RenderAvatarCPU(r2.Avatar, MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}, 1)
		if !bytes.Equal(im1.Pix, im2.Pix) {
			t.Errorf("%s non-deterministic render", spec.ID)
		}
	}
}
