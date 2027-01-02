package game

import "testing"

func TestKnightDefaultEquipmentSyncsWeaponAndHelmToAvatar(t *testing.T) {
	eng := newTestEngine(t, "knight")
	if eng.Player.WeaponID != "iron_sword" || eng.Player.ArmorID != "chainmail" || eng.Player.HeadID != "iron_helm_gear" {
		t.Fatalf("knight starter equipment = weapon:%q armor:%q head:%q", eng.Player.WeaponID, eng.Player.ArmorID, eng.Player.HeadID)
	}

	// NewEngine leaves Player.Avatar empty until character creation; syncing the default
	// loadout must still resolve the knight sword and iron helm into the paper-doll layers.
	eng.SyncAvatarFromEquipment()
	if eng.Player.Avatar.Weapon != "knight_sword" {
		t.Fatalf("knight default avatar weapon = %q, want knight_sword", eng.Player.Avatar.Weapon)
	}
	if eng.Player.Avatar.Head != "iron_helm" || eng.Player.Avatar.Headgear != "iron_helm" {
		t.Fatalf("knight default avatar head = %q / headgear = %q, want iron_helm", eng.Player.Avatar.Head, eng.Player.Avatar.Headgear)
	}

	// Equipping an unrelated slot must not clear the default weapon or helmet layer.
	if !eng.EquipFromInventory("leather_boots_gear") {
		t.Fatal("EquipFromInventory(leather_boots_gear) failed")
	}
	if eng.Player.Avatar.Weapon != "knight_sword" || eng.Player.Avatar.Headgear != "iron_helm" {
		t.Fatalf("weapon/helmet lost after equipping boots: weapon=%q headgear=%q",
			eng.Player.Avatar.Weapon, eng.Player.Avatar.Headgear)
	}
}
