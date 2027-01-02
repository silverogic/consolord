package gfx

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
)

func TestSpriteLRUEvictsLeastRecentlyUsedAndPromotesOnGet(t *testing.T) {
	c := newSpriteLRU(3)
	a, b, cc, d := new(ebiten.Image), new(ebiten.Image), new(ebiten.Image), new(ebiten.Image)
	c.Put("a", a)
	c.Put("b", b)
	c.Put("c", cc)
	if c.Len() != 3 {
		t.Fatalf("len = %d, want 3", c.Len())
	}

	// Accessing "a" promotes it to most-recently-used.
	if got, ok := c.Get("a"); !ok || got != a {
		t.Fatalf("Get(a) = %v, %v", got, ok)
	}
	// Keys are returned oldest -> newest: b, c, a.
	if got := c.Keys(); len(got) != 3 || got[0] != "b" || got[1] != "c" || got[2] != "a" {
		t.Fatalf("Keys() = %v, want [b c a]", got)
	}

	// Inserting "d" evicts the least-recently-used entry "b", not "a".
	c.Put("d", d)
	if c.Len() != 3 {
		t.Fatalf("len after eviction = %d, want 3", c.Len())
	}
	if c.Contains("b") {
		t.Fatal("least-recently-used key b should have been evicted")
	}
	if got, ok := c.Get("a"); !ok || got != a {
		t.Fatal("recently used key a must survive eviction")
	}
	if got, ok := c.Get("c"); !ok || got != cc {
		t.Fatal("key c must survive eviction")
	}

	// Updating an existing key replaces the image and refreshes recency without growing.
	c2 := new(ebiten.Image)
	c.Put("c", c2)
	if c.Len() != 3 {
		t.Fatalf("updating existing key grew cache to %d", c.Len())
	}
	if got, _ := c.Get("c"); got != c2 {
		t.Fatal("updated image not stored")
	}
}

func TestPaperDollComposerUsesBoundedLRUCache(t *testing.T) {
	p := NewPaperDollComposer()
	if p.cache == nil {
		t.Fatal("NewPaperDollComposer must initialize its cache")
	}
	if p.cache.cap != PaperDollCacheCap {
		t.Fatalf("cache cap = %d, want %d", p.cache.cap, PaperDollCacheCap)
	}
	if PaperDollCacheCap < 1024 {
		t.Fatalf("PaperDollCacheCap = %d, want >= 1024 for multi-NPC working set", PaperDollCacheCap)
	}

	// A zero-value composer still lazily initializes the bounded cache, and
	// exceeding the cap evicts LRU entries instead of clearing everything.
	small := newPaperDollComposerWithCapacity(2)
	for _, key := range []string{"k1", "k2"} {
		small.cache.Put(key, new(ebiten.Image))
	}
	small.cache.Put("k3", new(ebiten.Image))
	if small.cache.Len() != 2 || small.cache.Contains("k1") {
		t.Fatalf("expected k1 evicted at cap 2, keys=%v", small.cache.Keys())
	}
	if !small.cache.Contains("k2") || !small.cache.Contains("k3") {
		t.Fatalf("k2/k3 should remain cached, keys=%v", small.cache.Keys())
	}

	var zero PaperDollComposer
	zero.ensureCache()
	if zero.cache == nil || zero.cache.cap != PaperDollCacheCap {
		t.Fatalf("zero-value composer cache not initialized correctly")
	}
}

func TestPaperDollCacheKeyIncludesAllAvatarFieldsAndRig(t *testing.T) {
	base := data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "calm", Brows: "soft",
		Expression: "calm", Beard: "full", BeardColor: "brown", Eyewear: "none",
		HairStyle: "short", HairColor: "brown", Headgear: "none", Skin: "warm",
		Back: "crimson_cloak", Outfit: "miller_tunic", Face: "calm", Head: "short",
		Weapon: "walking_cane", Boots: "commoner_boots",
	}
	pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}
	baseKey := paperDollCacheKey(base, pose)
	if baseKey == "" || baseKey != paperDollCacheKey(base, pose) {
		t.Fatal("cache key must be non-empty and deterministic")
	}

	mutations := []struct {
		name   string
		mutate func(*data.AvatarSpec)
	}{
		{"BodyType", func(a *data.AvatarSpec) { a.BodyType = "broad" }},
		{"FaceShape", func(a *data.AvatarSpec) { a.FaceShape = "round" }},
		{"Eyes", func(a *data.AvatarSpec) { a.Eyes = "sharp" }},
		{"Brows", func(a *data.AvatarSpec) { a.Brows = "thick" }},
		{"Expression", func(a *data.AvatarSpec) { a.Expression = "cheerful" }},
		{"Beard", func(a *data.AvatarSpec) { a.Beard = "long" }},
		{"BeardColor", func(a *data.AvatarSpec) { a.BeardColor = "silver" }},
		{"Eyewear", func(a *data.AvatarSpec) { a.Eyewear = "spectacles" }},
		{"HairStyle", func(a *data.AvatarSpec) { a.HairStyle = "ponytail" }},
		{"HairColor", func(a *data.AvatarSpec) { a.HairColor = "silver" }},
		{"Headgear", func(a *data.AvatarSpec) { a.Headgear = "bishop_mitre" }},
		{"Skin", func(a *data.AvatarSpec) { a.Skin = "tan" }},
		{"Back", func(a *data.AvatarSpec) { a.Back = "pack" }},
		{"Outfit", func(a *data.AvatarSpec) { a.Outfit = "smith_apron" }},
		{"Face", func(a *data.AvatarSpec) { a.Face = "brown_beard" }},
		{"Head", func(a *data.AvatarSpec) { a.Head = "wizard_hat" }},
		{"Weapon", func(a *data.AvatarSpec) { a.Weapon = "tome" }},
		{"Boots", func(a *data.AvatarSpec) { a.Boots = "bishop_boots" }},
	}
	for _, tc := range mutations {
		mutated := base
		tc.mutate(&mutated)
		if got := paperDollCacheKey(mutated, pose); got == baseKey {
			t.Errorf("%s change did not change cache key", tc.name)
		}
	}

	// Facing: DirLeft shares DirRight's sprite (caller mirrors), DirUp differs.
	right := pose
	right.Facing = DirRight
	left := pose
	left.Facing = DirLeft
	up := pose
	up.Facing = DirUp
	if paperDollCacheKey(base, right) != paperDollCacheKey(base, left) {
		t.Error("DirLeft must share the DirRight cache entry (mirrored at draw time)")
	}
	if paperDollCacheKey(base, right) == paperDollCacheKey(base, up) {
		t.Error("DirUp must not share DirRight cache key")
	}

	// Rig offsets (breathing head shift, weapon swing, blink) must be part of the key.
	rigCases := []struct {
		name   string
		mutate func(*MotionPose)
	}{
		{"rig head dy", func(p *MotionPose) { p.Rig.Head.DY = -0.5 }},
		{"rig head dx", func(p *MotionPose) { p.Rig.Head.DX = 1.0 }},
		{"rig weapon dx", func(p *MotionPose) { p.Rig.Weapon.DX = 2.0 }},
		{"rig weapon dy", func(p *MotionPose) { p.Rig.Weapon.DY = -1.5 }},
		{"rig back dx", func(p *MotionPose) { p.Rig.Back.DX = 0.75 }},
		{"rig blink", func(p *MotionPose) { p.Rig.Blink = true }},
	}
	for _, tc := range rigCases {
		mutated := pose
		tc.mutate(&mutated)
		if got := paperDollCacheKey(base, mutated); got == baseKey {
			t.Errorf("%s change did not change cache key", tc.name)
		}
	}

	// Action / phase quantization / frame changes.
	other := pose
	other.Action = MotionWalk
	if paperDollCacheKey(base, other) == baseKey {
		t.Error("action change did not change cache key")
	}
	other = pose
	other.Frame = "walk1"
	if paperDollCacheKey(base, other) == baseKey {
		t.Error("frame change did not change cache key")
	}
	other = pose
	other.Phase = 120
	phaseA := paperDollCacheKey(base, other)
	other.Phase = 150
	if paperDollCacheKey(base, other) != phaseA {
		t.Error("phases within the same 60-unit quantization bucket should share a key")
	}
	other.Phase = 180
	if paperDollCacheKey(base, other) == phaseA {
		t.Error("phases in different quantization buckets should differ")
	}
}
