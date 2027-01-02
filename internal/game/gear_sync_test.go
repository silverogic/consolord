package game

import (
	"path/filepath"
	"testing"
)

func TestAvatarItemSyncBootsAndBack(t *testing.T) {
	e := newTestEngine(t, "knight")
	e.Player.Inventory["steel_greaves_gear"] = 1
	e.Player.Inventory["knight_cape_gear"] = 1
	e.Player.Inventory["merchant_pack"] = 1

	// Equipping boots must update the avatar visual field immediately.
	if !e.EquipFromInventory("leather_boots_gear") {
		t.Fatal("equip leather_boots_gear")
	}
	if e.Player.BootsID != "leather_boots_gear" || e.Player.Avatar.Boots != "archer_boots" {
		t.Fatalf("boots sync = id %q avatar %q, want leather_boots_gear/archer_boots",
			e.Player.BootsID, e.Player.Avatar.Boots)
	}
	if !e.EquipFromInventory("steel_greaves_gear") {
		t.Fatal("equip steel_greaves_gear")
	}
	if e.Player.Avatar.Boots != "knight_boots" {
		t.Fatalf("avatar boots = %q, want knight_boots", e.Player.Avatar.Boots)
	}

	// Back/cape items keep their legacy avatar_part but must sync into Avatar.Back.
	if !e.EquipFromInventory("knight_cape_gear") {
		t.Fatal("equip knight_cape_gear")
	}
	if e.Player.Avatar.Back != "knight_cape" {
		t.Fatalf("avatar back = %q, want knight_cape", e.Player.Avatar.Back)
	}
	if !e.EquipFromInventory("traveler_pack") {
		t.Fatal("equip traveler_pack")
	}
	if e.Player.Avatar.Back != "traveler_pack" {
		t.Fatalf("avatar back = %q, want traveler_pack", e.Player.Avatar.Back)
	}

	// Save/load must preserve both newly synced visual fields.
	path := filepath.Join(t.TempDir(), "gear-sync.json")
	if err := e.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
	loaded := newTestEngine(t, "mage")
	if err := loaded.LoadFromFile(path); err != nil {
		t.Fatal(err)
	}
	if loaded.Player.Avatar.Boots != "knight_boots" || loaded.Player.Avatar.Back != "traveler_pack" {
		t.Fatalf("loaded avatar boots/back = %q/%q", loaded.Player.Avatar.Boots, loaded.Player.Avatar.Back)
	}

	// Unequipping clears the synced visual field.
	if !loaded.UnequipSlot(SlotBoots) || loaded.Player.Avatar.Boots != "" {
		t.Fatalf("unequip boots: avatar boots=%q", loaded.Player.Avatar.Boots)
	}
	if !loaded.UnequipSlot(SlotBack) || loaded.Player.Avatar.Back != "" {
		t.Fatalf("unequip back: avatar back=%q", loaded.Player.Avatar.Back)
	}
}
