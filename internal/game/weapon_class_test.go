package game

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestCatalogWeaponClassification(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	magicWeapons := 0
	for _, it := range cat.Items {
		if it.Type != data.ItemWeapon {
			continue
		}
		if it.WClass == "" {
			t.Fatalf("weapon %s missing wclass", it.ID)
		}
		if it.Magic {
			magicWeapons++
			if it.WClass != "staff" {
				t.Fatalf("magic weapon %s has unexpected wclass %q", it.ID, it.WClass)
			}
		}
	}
	if magicWeapons == 0 {
		t.Fatalf("expected at least one magic-capable weapon")
	}
	for _, cls := range cat.Classes {
		if cls.WeaponFit == nil {
			t.Fatalf("class %s missing weapon_fit table", cls.ID)
		}
	}
	if !cat.ClassByID["mage"].Skill.Magic {
		t.Fatalf("mage skill should be flagged magic")
	}
}

func TestMagicSkillRequiresMagicWeapon(t *testing.T) {
	eng := newTestEngine(t, "mage")
	eng.StartCombat("slime", 5, 5, false)
	if eng.Combat == nil {
		t.Fatalf("expected combat to start")
	}
	if !eng.EquippedWeaponMagicCapable() {
		t.Fatalf("apprentice_staff should be magic-capable")
	}
	stmBefore := eng.Player.Stamina
	hpBefore := eng.Combat.EnemyHP
	eng.CombatSkill()
	if eng.Player.Stamina != stmBefore-eng.CurrentClass().Skill.StaminaCost {
		t.Fatalf("expected magic skill to consume stamina with staff equipped")
	}
	if eng.Combat != nil && eng.Combat.EnemyHP >= hpBefore {
		t.Fatalf("expected fireball to damage enemy")
	}

	// Swap to a non-magic weapon: skill must be blocked without stamina cost.
	eng2 := newTestEngine(t, "mage")
	eng2.Player.WeaponID = "iron_sword"
	eng2.StartCombat("slime", 5, 5, false)
	stmBefore = eng2.Player.Stamina
	hpBefore = eng2.Combat.EnemyHP
	eng2.CombatSkill()
	if eng2.Player.Stamina != stmBefore {
		t.Fatalf("blocked magic skill must not consume stamina, got %d want %d", eng2.Player.Stamina, stmBefore)
	}
	if eng2.Combat == nil || eng2.Combat.EnemyHP != hpBefore {
		t.Fatalf("blocked magic skill must not damage enemy")
	}
	found := false
	for _, l := range eng2.Logs {
		if strings.Contains(l, "마법 무기") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected no_magic_weapon log message, logs: %v", eng2.Logs)
	}

	// Physical attack still works with a non-magic weapon.
	eng2.CombatAttack()
	if eng2.Combat != nil && eng2.Combat.EnemyHP >= hpBefore {
		t.Fatalf("expected basic attack to still work with sword")
	}
}

func TestClassFitPenaltyOnWeaponATK(t *testing.T) {
	eng := newTestEngine(t, "knight")
	// Knight starts with iron_sword (sword fit 1.0, ATK 6).
	if got := eng.WeaponFitMultiplier("iron_sword"); got != 1.0 {
		t.Fatalf("knight sword fit = %v, want 1.0", got)
	}
	atkSword := eng.PlayerATK()

	eng.AddItem("oak_bow", 1)
	if !eng.EquipFromInventory("oak_bow") {
		t.Fatalf("EquipFromInventory(oak_bow) failed")
	}
	if eng.Player.WeaponID != "oak_bow" {
		t.Fatalf("expected oak_bow equipped, got %q", eng.Player.WeaponID)
	}
	// Knight bow fit is 0.4 -> round(5*0.4)=2 weapon ATK instead of 5.
	if got := eng.WeaponFitMultiplier("oak_bow"); got != 0.4 {
		t.Fatalf("knight bow fit = %v, want 0.4", got)
	}
	atkBow := eng.PlayerATK()
	if atkSword-atkBow != 4 {
		t.Fatalf("expected ATK drop of 4 (6 sword -> 2 bow), got sword=%d bow=%d", atkSword, atkBow)
	}

	// Mage gets full staff ATK but a penalty on swords.
	mage := newTestEngine(t, "mage")
	mage.AddItem("iron_sword", 1)
	if !mage.EquipFromInventory("iron_sword") {
		t.Fatalf("mage EquipFromInventory(iron_sword) failed")
	}
	if got := mage.WeaponFitMultiplier("iron_sword"); got != 0.5 {
		t.Fatalf("mage sword fit = %v, want 0.5", got)
	}
	atkMageSword := mage.PlayerATK()
	mage.Player.WeaponID = "apprentice_staff"
	if atkMageSword >= mage.PlayerATK() {
		t.Fatalf("expected misfit sword to lower mage ATK: sword=%d staff=%d", atkMageSword, mage.PlayerATK())
	}
}

func TestMagicSkillBlockedForAllNonStaffWeapons(t *testing.T) {
	nonStaff := []string{"", "iron_dagger", "iron_sword", "knight_blade", "oak_bow", "hunter_bow"}
	for _, wid := range nonStaff {
		eng := newTestEngine(t, "mage")
		eng.Player.WeaponID = wid
		eng.StartCombat("slime", 5, 5, false)
		stmBefore := eng.Player.Stamina
		hpBefore := eng.Combat.EnemyHP
		if ok := eng.CombatSkill(); ok {
			t.Fatalf("weapon %q: blocked magic skill must report false", wid)
		}
		if eng.Player.Stamina != stmBefore {
			t.Fatalf("weapon %q: blocked magic skill must not consume stamina, got %d want %d", wid, eng.Player.Stamina, stmBefore)
		}
		if eng.Combat == nil || eng.Combat.EnemyHP != hpBefore {
			t.Fatalf("weapon %q: blocked magic skill must not damage enemy", wid)
		}
		if eng.Combat.TempDefBuff != 0 {
			t.Fatalf("weapon %q: blocked magic skill must not apply def boost", wid)
		}
	}
	for _, wid := range []string{"apprentice_staff", "arcane_staff"} {
		eng := newTestEngine(t, "mage")
		eng.Player.WeaponID = wid
		eng.StartCombat("slime", 5, 5, false)
		stmBefore := eng.Player.Stamina
		hpBefore := eng.Combat.EnemyHP
		if ok := eng.CombatSkill(); !ok {
			t.Fatalf("magic staff %q: expected magic skill to execute", wid)
		}
		if eng.Player.Stamina >= stmBefore {
			t.Fatalf("magic staff %q: expected stamina cost", wid)
		}
		if eng.Combat != nil && eng.Combat.EnemyHP >= hpBefore {
			t.Fatalf("magic staff %q: expected fireball damage", wid)
		}
	}
}

func TestAttackFXKindSelection(t *testing.T) {
	cases := []struct {
		class  string
		weapon string
		want   string
	}{
		{"mage", "apprentice_staff", "fireball"},
		{"mage", "arcane_staff", "fireball"},
		{"mage", "iron_sword", "sword"},
		{"mage", "iron_dagger", "dagger"},
		{"mage", "oak_bow", "arrow"},
		{"mage", "", "slash"},
		{"archer", "oak_bow", "arrow"},
		{"archer", "iron_sword", "sword"},
		{"archer", "iron_dagger", "dagger"},
		{"archer", "", "slash"},
		{"knight", "iron_sword", "sword"},
		{"knight", "iron_dagger", "dagger"},
		{"knight", "oak_bow", "arrow"},
		{"knight", "apprentice_staff", "fireball"},
		{"knight", "", "slash"},
		{"merchant", "iron_dagger", "dagger"},
		{"merchant", "iron_sword", "sword"},
		{"merchant", "", "slash"},
	}
	for _, tc := range cases {
		eng := newTestEngine(t, tc.class)
		eng.Player.WeaponID = tc.weapon
		if got := eng.AttackFXKind(); got != tc.want {
			t.Fatalf("%s + %q: AttackFXKind() = %q, want %q", tc.class, tc.weapon, got, tc.want)
		}
	}
}

func TestCombatActionResultStatus(t *testing.T) {
	eng := newTestEngine(t, "knight")
	if eng.CombatAttack() || eng.CombatSkill() {
		t.Fatalf("combat actions without an active combat must report false")
	}
	eng.StartCombat("slime", 5, 5, false)
	if !eng.CombatAttack() {
		t.Fatalf("normal attack in active combat must report true")
	}
}

func TestMisfitWeaponReducesSkillDamageAndDefBoost(t *testing.T) {
	cases := []struct {
		name     string
		weapon   string
		wantFit  float64
		wantMult float64
		wantDef  int
	}{
		{"sword_perfect", "iron_sword", 1.0, 1.0, 5},
		{"bow_misfit", "oak_bow", 0.4, 0.7, 4},
		{"dagger_misfit", "iron_dagger", 0.7, 0.85, 4},
	}
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	mon := cat.MonsterByID["sea_serpent"]
	for _, tc := range cases {
		eng := newTestEngine(t, "knight")
		eng.Player.WeaponID = tc.weapon
		if got := eng.EquippedWeaponFit(); got != tc.wantFit {
			t.Fatalf("%s: EquippedWeaponFit = %v, want %v", tc.name, got, tc.wantFit)
		}
		if got := eng.SkillEffectMultiplier(); math.Abs(got-tc.wantMult) > 1e-9 {
			t.Fatalf("%s: SkillEffectMultiplier = %v, want %v", tc.name, got, tc.wantMult)
		}
		eng.StartCombat("sea_serpent", 5, 5, false)
		hpBefore := eng.Combat.EnemyHP
		atk := eng.PlayerATK()
		skill := eng.CurrentClass().Skill
		raw := int(math.Round(float64(atk) * skill.Multiplier * tc.wantMult))
		wantDmg := max(2, raw-mon.DEF)
		if ok := eng.CombatSkill(); !ok {
			t.Fatalf("%s: expected skill to execute", tc.name)
		}
		if eng.Combat == nil {
			t.Fatalf("%s: expected combat to continue", tc.name)
		}
		if gotDmg := hpBefore - eng.Combat.EnemyHP; gotDmg != wantDmg {
			t.Fatalf("%s: skill damage = %d, want %d (atk=%d)", tc.name, gotDmg, wantDmg, atk)
		}
		if eng.Combat.TempDefBuff != tc.wantDef {
			t.Fatalf("%s: TempDefBuff = %d, want %d", tc.name, eng.Combat.TempDefBuff, tc.wantDef)
		}
		hasLog := false
		for _, l := range eng.Logs {
			if strings.Contains(l, "스킬 효과") {
				hasLog = true
			}
		}
		if tc.wantMult < 1.0 && !hasLog {
			t.Fatalf("%s: expected misfit skill penalty log, logs=%v", tc.name, eng.Logs)
		}
		if tc.wantMult == 1.0 && hasLog {
			t.Fatalf("%s: unexpected misfit skill penalty log, logs=%v", tc.name, eng.Logs)
		}
	}
}

func TestSkillEffectMultiplierFormula(t *testing.T) {
	cases := []struct {
		fit  float64
		want float64
	}{
		{1.0, 1.0},
		{0.7, 0.85},
		{0.5, 0.75},
		{0.4, 0.7},
		{0.0, 0.5},
		{-1.0, 0.5},
		{2.0, 1.0},
	}
	for _, tc := range cases {
		if got := SkillEffectMultiplierForFit(tc.fit); math.Abs(got-tc.want) > 1e-9 {
			t.Fatalf("SkillEffectMultiplierForFit(%v) = %v, want %v", tc.fit, got, tc.want)
		}
	}
}

func TestCatalogArmorClassification(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	validW := map[string]bool{"sword": true, "dagger": true, "bow": true, "staff": true}
	validA := map[string]bool{"cloth": true, "light": true, "heavy": true}
	armors := 0
	for _, it := range cat.Items {
		switch it.Type {
		case data.ItemWeapon:
			if !validW[it.WClass] {
				t.Fatalf("weapon %s has invalid wclass %q", it.ID, it.WClass)
			}
		case data.ItemArmor:
			armors++
			if !validA[it.AClass] {
				t.Fatalf("armor %s has invalid aclass %q", it.ID, it.AClass)
			}
		default:
			if it.WClass != "" || it.AClass != "" {
				t.Fatalf("non-equipment-class item %s (%s) should not set wclass/aclass", it.ID, it.Type)
			}
		}
	}
	if armors == 0 {
		t.Fatalf("expected at least one armor item")
	}
	for _, cls := range cat.Classes {
		if len(cls.ArmorFit) == 0 {
			t.Fatalf("class %s missing armor_fit table", cls.ID)
		}
		for aclass := range cls.ArmorFit {
			if !validA[aclass] {
				t.Fatalf("class %s armor_fit has invalid class %q", cls.ID, aclass)
			}
		}
	}
}

func TestArmorFitScalesPlayerDEF(t *testing.T) {
	cases := []struct {
		class   string
		armor   string
		wantFit float64
	}{
		{"knight", "plate_armor", 1.0},
		{"knight", "chainmail", 1.0},
		{"knight", "leather_vest", 0.65},
		{"knight", "cloth_robe", 0.5},
		{"archer", "leather_vest", 1.0},
		{"archer", "cloth_robe", 0.85},
		{"archer", "plate_armor", 0.55},
		{"merchant", "leather_vest", 1.0},
		{"merchant", "cloth_robe", 0.85},
		{"merchant", "chainmail", 0.55},
		{"mage", "cloth_robe", 1.0},
		{"mage", "leather_vest", 0.6},
		{"mage", "chainmail", 0.35},
		{"base", "cloth_robe", 0.8},
		{"base", "leather_vest", 0.8},
		{"base", "plate_armor", 0.8},
	}
	for _, tc := range cases {
		eng := newTestEngine(t, tc.class)
		eng.Player.WeaponID = ""
		eng.Player.HeadID = ""
		eng.Player.BackID = ""
		eng.Player.BagID = ""
		eng.Player.BootsID = ""
		eng.Player.AccessoryID = ""
		eng.Player.ArmorID = tc.armor
		if got := eng.ArmorFitMultiplier(tc.armor); got != tc.wantFit {
			t.Fatalf("%s + %s: ArmorFitMultiplier = %v, want %v", tc.class, tc.armor, got, tc.wantFit)
		}
		armorDef := eng.Cat.ItemByID[tc.armor].DEF
		want := eng.Player.Stats.VIT/2 + int(math.Round(float64(armorDef)*tc.wantFit))
		if got := eng.PlayerDEF(); got != want {
			t.Fatalf("%s + %s: PlayerDEF = %d, want %d (def=%d fit=%v)", tc.class, tc.armor, got, want, armorDef, tc.wantFit)
		}
	}
}

func TestMisfitArmorSkillEffectAndWarning(t *testing.T) {
	// knight sword fit 1.0: heavy armor fit 1.0 -> no penalty; cloth fit 0.5 -> 0.875 effect.
	if got := SkillEffectMultiplierForFits(1.0, 1.0); math.Abs(got-1.0) > 1e-9 {
		t.Fatalf("perfect fits multiplier = %v, want 1.0", got)
	}
	if got := SkillEffectMultiplierForFits(1.0, 0.5); math.Abs(got-0.875) > 1e-9 {
		t.Fatalf("cloth misfit multiplier = %v, want 0.875", got)
	}
	if got := ArmorSkillEffectMultiplierForFit(0.35); math.Abs(got-0.8375) > 1e-9 {
		t.Fatalf("ArmorSkillEffectMultiplierForFit(0.35) = %v, want 0.8375", got)
	}

	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	mon := cat.MonsterByID["sea_serpent"]
	for _, tc := range []struct {
		name     string
		armor    string
		wantMult float64
		wantDef  int
	}{
		{"knight_chain_heavy", "chainmail", 1.0, 5},
		{"knight_cloth_misfit", "cloth_robe", 0.875, 4},
	} {
		eng := newTestEngine(t, "knight")
		eng.Player.ArmorID = tc.armor
		if got := eng.SkillEffectMultiplier(); math.Abs(got-tc.wantMult) > 1e-9 {
			t.Fatalf("%s: SkillEffectMultiplier = %v, want %v", tc.name, got, tc.wantMult)
		}
		eng.StartCombat("sea_serpent", 5, 5, false)
		hpBefore := eng.Combat.EnemyHP
		atk := eng.PlayerATK()
		skill := eng.CurrentClass().Skill
		wantDmg := max(2, int(math.Round(float64(atk)*skill.Multiplier*tc.wantMult))-mon.DEF)
		eng.CombatSkill()
		if eng.Combat == nil {
			t.Fatalf("%s: expected combat to continue", tc.name)
		}
		if got := hpBefore - eng.Combat.EnemyHP; got != wantDmg {
			t.Fatalf("%s: skill damage = %d, want %d", tc.name, got, wantDmg)
		}
		if eng.Combat.TempDefBuff != tc.wantDef {
			t.Fatalf("%s: TempDefBuff = %d, want %d", tc.name, eng.Combat.TempDefBuff, tc.wantDef)
		}
	}

	// Equipping mismatched armor logs a warning (ko) and still succeeds.
	mage := newTestEngine(t, "mage")
	if !mage.AddItem("plate_armor", 1) {
		t.Fatalf("failed to add plate_armor to mage inventory")
	}
	if !mage.EquipFromInventory("plate_armor") {
		t.Fatalf("EquipFromInventory(plate_armor) failed")
	}
	found := false
	for _, l := range mage.Logs {
		if strings.Contains(l, "방어구") && strings.Contains(l, "35%") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected misfit armor equip warning at 35%%, logs: %v", mage.Logs)
	}
}

func TestWeaponFitSurvivesSaveLoad(t *testing.T) {
	eng := newTestEngine(t, "archer")
	eng.AddItem("iron_sword", 1)
	if !eng.EquipFromInventory("iron_sword") {
		t.Fatalf("EquipFromInventory(iron_sword) failed")
	}
	atkBefore := eng.PlayerATK()
	fitBefore := eng.WeaponFitMultiplier("iron_sword")

	savePath := filepath.Join(t.TempDir(), "save.json")
	if err := eng.SaveToFile(savePath); err != nil {
		t.Fatalf("SaveToFile: %v", err)
	}
	eng2 := newTestEngine(t, "knight")
	if err := eng2.LoadFromFile(savePath); err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}
	if eng2.Player.WeaponID != "iron_sword" {
		t.Fatalf("loaded weapon = %q, want iron_sword", eng2.Player.WeaponID)
	}
	if eng2.PlayerATK() != atkBefore {
		t.Fatalf("loaded ATK = %d, want %d", eng2.PlayerATK(), atkBefore)
	}
	if eng2.WeaponFitMultiplier("iron_sword") != fitBefore {
		t.Fatalf("loaded fit = %v, want %v", eng2.WeaponFitMultiplier("iron_sword"), fitBefore)
	}
	// Archer sword fit is 0.6: round(6*0.6)=4 < knight's full 6.
	if fitBefore != 0.6 {
		t.Fatalf("archer sword fit = %v, want 0.6", fitBefore)
	}
}
