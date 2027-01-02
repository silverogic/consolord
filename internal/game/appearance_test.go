package game

import (
	"github.com/silverogic/consolord/internal/data"
	"path/filepath"
	"testing"
)

func TestStyleEquipmentAndSave(t *testing.T) {
	e := newTestEngine(t, "knight")
	s := data.AvatarSpec{BodyType: "compact", HairStyle: "long_wave", Head: "long_wave", Face: "white_beard", Eyewear: "spectacles", Outfit: "knight_plate", Weapon: "knight_sword"}.Appearance()
	if s.Beard != "full" || s.BeardColor != "silver" {
		t.Fatal(s)
	}
	e.Player.Avatar = s
	if !e.EquipFromInventory("straw_hat_gear") || !e.EquipFromInventory("leather_boots_gear") {
		t.Fatal("equip")
	}
	if e.Player.Avatar.Headgear != "straw_hat" {
		t.Fatal("lost cap")
	}
	path := filepath.Join(t.TempDir(), "appearance.json")
	if err := e.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
	e = newTestEngine(t, "mage")
	if err := e.LoadFromFile(path); err != nil {
		t.Fatal(err)
	}
	wantAfterHead := s
	wantAfterHead.Boots = "archer_boots" // boots visual is now synced from SlotBoots
	if !e.UnequipSlot(SlotHead) || e.Player.Avatar != wantAfterHead {
		t.Fatalf("lost style %+v, want %+v", e.Player.Avatar, wantAfterHead)
	}
	if !e.UnequipSlot(SlotWeapon) || e.Player.Avatar.Weapon != "" {
		t.Fatal("weapon remained visible")
	}
	if !e.UnequipSlot(SlotArmor) || e.Player.Avatar.Outfit != "" {
		t.Fatal("armor remained visible")
	}
}
