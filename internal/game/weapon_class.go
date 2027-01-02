package game

import (
	"math"

	"github.com/silverogic/consolord/internal/data"
)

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
