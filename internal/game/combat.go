package game

import (
	"math"

	"github.com/silverogic/consolord/internal/data"
)

func (e *Engine) StartCombat(monsterID string, mx, my int, fromMap bool) {
	e.ClearSitting()
	mon, ok := e.Cat.MonsterByID[monsterID]
	if !ok {
		return
	}
	e.Combat = &CombatState{
		MonsterID:  mon.ID,
		MonsterX:   mx,
		MonsterY:   my,
		FromMap:    fromMap,
		EnemyHP:    mon.HP,
		EnemyMaxHP: mon.HP,
	}
	e.Screen = ScreenCombat
	e.Log(e.I18n.T("msg.encounter", mon.Name.Get(e.I18n.Lang()), mon.Level))
}

func (e *Engine) CurrentMonster() (data.MonsterDef, bool) {
	if e.Combat == nil {
		return data.MonsterDef{}, false
	}
	m, ok := e.Cat.MonsterByID[e.Combat.MonsterID]
	return m, ok
}

// CombatAttack performs a normal attack. It reports false when no combat action
// occurred so callers can skip attack motion/sound/FX.
func (e *Engine) CombatAttack() bool {
	mon, ok := e.CurrentMonster()
	if !ok {
		return false
	}
	e.Combat.Defending = false
	e.Combat.TempDefBuff = 0

	raw := e.PlayerATK() + e.RNG.Intn(4) - 1
	critChance := 0.08 + float64(e.Player.Stats.AGI)*0.015
	crit := e.RNG.Float64() < critChance
	if crit {
		raw = int(math.Round(float64(raw) * 1.5))
	}
	dmg := max(1, raw-mon.DEF)
	e.Combat.EnemyHP = max(0, e.Combat.EnemyHP-dmg)

	critTag := ""
	if crit {
		critTag = e.I18n.T("msg.crit_tag")
	}
	e.Log(e.I18n.T("msg.atk_hit", mon.Name.Get(e.I18n.Lang()), dmg, critTag))

	if e.Combat.EnemyHP <= 0 {
		e.handleCombatVictory(mon)
		return true
	}
	e.enemyTurn(mon)
	return true
}

// CombatSkill performs the class skill. It reports false when the skill was
// blocked (no magic weapon for a magic skill, or not enough stamina) so callers
// skip attack motion/sound/FX and only show the log message.
func (e *Engine) CombatSkill() bool {
	mon, ok := e.CurrentMonster()
	if !ok {
		return false
	}
	skill := e.CurrentClass().Skill
	if skill.Magic && !e.EquippedWeaponMagicCapable() {
		e.Log(e.I18n.T("msg.no_magic_weapon"))
		return false
	}
	if e.Player.Stamina < skill.StaminaCost {
		e.Log(e.I18n.T("msg.not_enough_stm", skill.StaminaCost))
		return false
	}
	e.Player.Stamina -= skill.StaminaCost
	e.Combat.Defending = false
	effectMult := e.SkillEffectMultiplier()
	defBoost := int(math.Round(float64(skill.DefBoost) * effectMult))
	e.Combat.TempDefBuff = defBoost

	raw := int(math.Round(float64(e.PlayerATK()) * skill.Multiplier * effectMult))
	def := mon.DEF
	if skill.IgnoreDef {
		def = 0
	}
	dmg := max(2, raw-def)
	e.Combat.EnemyHP = max(0, e.Combat.EnemyHP-dmg)

	extra := ""
	if defBoost > 0 {
		extra = e.I18n.Pick("(DEF 상승)", "(DEF UP)")
	}
	e.Log(e.I18n.T("msg.skill_hit", skill.Name.Get(e.I18n.Lang()), mon.Name.Get(e.I18n.Lang()), dmg, extra))
	if effectMult < 1.0-1e-9 {
		e.Log(e.I18n.T("msg.misfit_skill", skill.Name.Get(e.I18n.Lang()), int(math.Round(effectMult*100))))
	}

	if e.Combat.EnemyHP <= 0 {
		e.handleCombatVictory(mon)
		return true
	}
	e.enemyTurn(mon)
	return true
}

func (e *Engine) CombatDefend() {
	mon, ok := e.CurrentMonster()
	if !ok {
		return
	}
	e.Combat.Defending = true
	e.Player.Stamina = clamp(e.Player.Stamina+12, 0, e.Player.MaxStamina)
	e.Log(e.I18n.T("msg.defend"))
	e.enemyTurn(mon)
}

func (e *Engine) CombatUseHealingItem() {
	mon, ok := e.CurrentMonster()
	if !ok {
		return
	}
	// Priority: healing_potion -> mutton_stew -> wild_herb -> rye_bread
	for _, id := range []string{"healing_potion", "mutton_stew", "wild_herb", "rye_bread"} {
		if e.Player.Inventory[id] > 0 {
			e.EatItem(id, false)
			e.enemyTurn(mon)
			return
		}
	}
	e.Log(e.I18n.T("msg.no_item", e.I18n.Pick("회복 아이템", "healing item")))
}

func (e *Engine) CombatFlee() {
	mon, ok := e.CurrentMonster()
	if !ok {
		return
	}
	chance := 0.45 + float64(e.Player.Stats.AGI)*0.03
	if e.Player.ClassID == "merchant" {
		chance += 0.15
	}
	if e.RNG.Float64() < chance {
		e.Combat = nil
		e.Screen = ScreenExplore
		e.Log(e.I18n.T("msg.flee_ok"))
		return
	}
	e.Log(e.I18n.T("msg.flee_fail"))
	e.enemyTurn(mon)
}

func (e *Engine) enemyTurn(mon data.MonsterDef) {
	dodge := 0.04 + float64(e.Player.Stats.AGI)*0.012
	if e.RNG.Float64() < dodge {
		e.Log(e.I18n.T("msg.enemy_miss", mon.Name.Get(e.I18n.Lang())))
		return
	}
	raw := mon.ATK + e.RNG.Intn(3) - 1
	dmg := max(1, raw-e.PlayerDEF())
	if e.Combat != nil && e.Combat.Defending {
		dmg = max(1, dmg/2)
	}
	e.Player.HP = max(0, e.Player.HP-dmg)
	e.Log(e.I18n.T("msg.enemy_hit", mon.Name.Get(e.I18n.Lang()), dmg))

	if e.Player.HP <= 0 {
		e.handleCombatDefeat()
	}
}

func (e *Engine) handleCombatVictory(mon data.MonsterDef) {
	gold := mon.MinGold
	if mon.MaxGold > mon.MinGold {
		gold += e.RNG.Intn(mon.MaxGold - mon.MinGold + 1)
	}
	e.Player.Gold += gold
	e.Player.TempATK = 0

	if e.Combat != nil && e.Combat.FromMap && e.Map != nil {
		if e.Combat.MonsterY >= 0 && e.Combat.MonsterY < e.Map.Height &&
			e.Combat.MonsterX >= 0 && e.Combat.MonsterX < len(e.Map.Tiles[e.Combat.MonsterY]) {
			e.Map.Tiles[e.Combat.MonsterY][e.Combat.MonsterX] = e.Map.BaseAt(e.Combat.MonsterX, e.Combat.MonsterY)
			e.Map.PlayerX = e.Combat.MonsterX
			e.Map.PlayerY = e.Combat.MonsterY
		}
	}

	e.Log(e.I18n.T("msg.victory", mon.Name.Get(e.I18n.Lang()), mon.EXP, gold))

	// Roll drops
	dropBonus := e.CurrentClass().DropBonus
	for _, d := range mon.Drops {
		if e.RNG.Float64() < d.Chance+dropBonus {
			if it, ok := e.Cat.ItemByID[d.ItemID]; ok {
				if e.AddItem(it.ID, 1) {
					e.Log(e.I18n.T("msg.loot", it.Name.Get(e.I18n.Lang())))
				}
			}
		}
	}

	// Update hunt quests
	for _, q := range e.Cat.Quests {
		if q.Type == data.QuestHunt && q.TargetID == mon.ID {
			qp := e.QuestState(q.ID)
			if qp.Accepted && !qp.Completed {
				qp.Kills++
			}
		}
	}

	e.Combat = nil
	e.Screen = ScreenExplore
	e.GrantEXP(mon.EXP)
	e.AdvanceMinutes(15)
}

func (e *Engine) handleCombatDefeat() {
	penalty := min(e.Player.Gold, max(10, e.Player.Gold/4))
	e.Player.Gold -= penalty
	e.Player.HP = max(15, e.Player.MaxHP/2)
	e.Player.Stamina = max(20, e.Player.MaxStamina/2)
	e.Player.TempATK = 0
	e.Combat = nil
	e.Zone = ZoneTown
	e.Screen = ScreenTavern
	e.LoadCurrentMap()
	e.Log(e.I18n.T("msg.defeat", penalty))
}

func (e *Engine) GrantEXP(amount int) {
	e.Player.EXP += amount
	for e.Player.EXP >= e.Player.NextEXP {
		e.Player.EXP -= e.Player.NextEXP
		e.Player.Level++
		e.Player.NextEXP = int(math.Round(float64(e.Player.NextEXP) * 1.45))

		// Class-focused stat growth
		e.Player.Stats.VIT++
		switch e.Player.ClassID {
		case "knight":
			e.Player.Stats.STR += 2
			e.Player.Stats.VIT++
		case "merchant":
			e.Player.Stats.CHA += 2
			e.Player.Stats.AGI++
		case "archer":
			e.Player.Stats.AGI += 2
			e.Player.Stats.STR++
		case "mage":
			e.Player.Stats.INT += 2
			e.Player.Stats.CHA++
		}
		e.Player.MaxHP += 12 + e.Player.Stats.VIT/2
		e.Player.MaxStamina += 8
		e.Player.HP = e.Player.MaxHP
		e.Player.Stamina = e.Player.MaxStamina
		e.Log(e.I18n.T("msg.level_up", e.Player.Level))
	}
}
