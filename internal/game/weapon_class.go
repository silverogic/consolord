package game

import (
	"math"

	"github.com/silverogic/consolord/internal/data"
)

// Tunable skill-effect penalty constants. A weapon/armor fit of 1.0 keeps full
// effect; lower fit scales the effect linearly down to the listed floor at
// fit 0.0 (effect = floor + (1-floor)*fit).
const (
	SkillWeaponFitFloor = 0.5
	SkillArmorFitFloor  = 0.75
)

func clampFit01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// SkillEffectMultiplierForFit converts a weapon fit ratio (0..1) into the
// multiplier applied to non-magic skill damage and DefBoost.
func SkillEffectMultiplierForFit(fit float64) float64 {
	f := clampFit01(fit)
	return SkillWeaponFitFloor + (1-SkillWeaponFitFloor)*f
}

// ArmorSkillEffectMultiplierForFit converts an armor fit ratio (0..1) into its
// milder skill-effect multiplier (floor 0.75).
func ArmorSkillEffectMultiplierForFit(fit float64) float64 {
	f := clampFit01(fit)
	return SkillArmorFitFloor + (1-SkillArmorFitFloor)*f
}

// SkillEffectMultiplierForFits combines weapon and armor fit penalties into the
// multiplier applied to skill damage and DefBoost.
func SkillEffectMultiplierForFits(weaponFit, armorFit float64) float64 {
	return SkillEffectMultiplierForFit(weaponFit) * ArmorSkillEffectMultiplierForFit(armorFit)
}

// EquippedWeaponFit returns the class fit of the currently equipped weapon
// (1.0 for bare hands or non-weapon items).
func (e *Engine) EquippedWeaponFit() float64 {
	return e.WeaponFitMultiplier(e.Player.WeaponID)
}

// ArmorFitMultiplier returns the fraction of itemID's DEF the player's class can
// use effectively. Non-armor items and armor without an aclass return 1.0.
func (e *Engine) ArmorFitMultiplier(itemID string) float64 {
	it, ok := e.Cat.ItemByID[itemID]
	if !ok || it.Type != data.ItemArmor || it.AClass == "" {
		return 1
	}
	return e.CurrentClass().ArmorFitFor(it.AClass)
}

// EquippedArmorFit returns the class fit of the currently equipped armor
// (1.0 for no armor or armor without an aclass).
func (e *Engine) EquippedArmorFit() float64 {
	return e.ArmorFitMultiplier(e.Player.ArmorID)
}

// SkillEffectMultiplier returns the current equipment-based multiplier for
// skill damage and DefBoost.
func (e *Engine) SkillEffectMultiplier() float64 {
	return SkillEffectMultiplierForFits(e.EquippedWeaponFit(), e.EquippedArmorFit())
}

// WeaponFitMultiplier returns the fraction of itemID's ATK the player's class
// can use effectively. Non-weapons and weapons without a wclass always return 1.
func (e *Engine) WeaponFitMultiplier(itemID string) float64 {
	it, ok := e.Cat.ItemByID[itemID]
	if !ok || it.Type != data.ItemWeapon || it.WClass == "" {
		return 1
	}
	return e.CurrentClass().WeaponFitFor(it.WClass)
}

// EquippedWeaponMagicCapable reports whether the currently equipped weapon can
// channel magic (staff/wand-type). Magic skills are blocked without one.
func (e *Engine) EquippedWeaponMagicCapable() bool {
	it, ok := e.Cat.ItemByID[e.Player.WeaponID]
	return ok && it.Magic
}

// AttackFXKindFor selects the combat visual effect for a weapon class and its
// magic capability. Magic FX ("fireball") only fires for magic-capable staffs;
// every other weapon (and bare hands) uses a physical effect.
func AttackFXKindFor(wclass string, magic bool) string {
	if magic && wclass == "staff" {
		return "fireball"
	}
	switch wclass {
	case "sword":
		return "sword"
	case "dagger":
		return "dagger"
	case "bow":
		return "arrow"
	default:
		// Bare hands and non-magic staves use a generic physical slash.
		return "slash"
	}
}

// AttackFXKind returns the attack FX kind derived from the currently equipped
// weapon, so a mage holding a sword/dagger/bow or bare hands never emits magic
// fire FX.
func (e *Engine) AttackFXKind() string {
	it, ok := e.Cat.ItemByID[e.Player.WeaponID]
	if !ok || it.Type != data.ItemWeapon {
		return AttackFXKindFor("", false)
	}
	return AttackFXKindFor(it.WClass, it.Magic)
}

// logWeaponFit warns when a just-equipped weapon is a poor fit for the class.
func (e *Engine) logWeaponFit(it data.ItemDef) {
	if it.Type != data.ItemWeapon || it.WClass == "" {
		return
	}
	fit := e.WeaponFitMultiplier(it.ID)
	if fit < 1.0 {
		e.Log(e.I18n.T("msg.misfit_equip", it.Name.Get(e.I18n.Lang()), int(math.Round(fit*100))))
	}
}

// logArmorFit warns when a just-equipped armor is a poor fit for the class.
func (e *Engine) logArmorFit(it data.ItemDef) {
	if it.Type != data.ItemArmor || it.AClass == "" {
		return
	}
	fit := e.ArmorFitMultiplier(it.ID)
	if fit < 1.0 {
		e.Log(e.I18n.T("msg.misfit_armor", it.Name.Get(e.I18n.Lang()), int(math.Round(fit*100))))
	}
}
