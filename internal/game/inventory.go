package game

import (
	"sort"

	"github.com/silverogic/consolord/internal/data"
)

// EquipSlot enumerates the 6 character equipment slots.
type EquipSlot string

const (
	SlotHead      EquipSlot = "head"
	SlotArmor     EquipSlot = "armor"
	SlotWeapon    EquipSlot = "weapon"
	SlotBack      EquipSlot = "back"
	SlotBoots     EquipSlot = "boots"
	SlotAccessory EquipSlot = "accessory"
)

var AllEquipSlots = []EquipSlot{SlotHead, SlotArmor, SlotWeapon, SlotBack, SlotBoots, SlotAccessory}

// IsEquippable reports whether an item type can be equipped into one of the 6 equipment slots.
func IsEquippable(t data.ItemType) bool {
	switch t {
	case data.ItemHead, data.ItemArmor, data.ItemWeapon, data.ItemBack, data.ItemBag, data.ItemBoots, data.ItemAccessory:
		return true
	default:
		return false
	}
}

// SlotForItemType maps an ItemType to its target EquipSlot.
func SlotForItemType(t data.ItemType) EquipSlot {
	switch t {
	case data.ItemHead:
		return SlotHead
	case data.ItemArmor:
		return SlotArmor
	case data.ItemWeapon:
		return SlotWeapon
	case data.ItemBack, data.ItemBag:
		return SlotBack
	case data.ItemBoots:
		return SlotBoots
	case data.ItemAccessory:
		return SlotAccessory
	default:
		return ""
	}
}

// EquippedID returns the item ID currently equipped in the given slot.
func (e *Engine) EquippedID(slot EquipSlot) string {
	switch slot {
	case SlotHead:
		return e.Player.HeadID
	case SlotArmor:
		return e.Player.ArmorID
	case SlotWeapon:
		return e.Player.WeaponID
	case SlotBack:
		if e.Player.BackID != "" {
			return e.Player.BackID
		}
		return e.Player.BagID
	case SlotBoots:
		return e.Player.BootsID
	case SlotAccessory:
		return e.Player.AccessoryID
	default:
		return ""
	}
}

func (e *Engine) setEquippedID(slot EquipSlot, id string) {
	switch slot {
	case SlotHead:
		e.Player.HeadID = id
	case SlotArmor:
		e.Player.ArmorID = id
	case SlotWeapon:
		e.Player.WeaponID = id
	case SlotBack:
		e.Player.BackID = id
		e.Player.BagID = id
	case SlotBoots:
		e.Player.BootsID = id
	case SlotAccessory:
		e.Player.AccessoryID = id
	}
}

// EquipFromInventory equips an item from Player.Inventory into its corresponding slot,
// returning any previously equipped item to Player.Inventory, and syncs Player.Avatar live!
func (e *Engine) EquipFromInventory(itemID string) bool {
	if e.Player.Inventory[itemID] <= 0 {
		return false
	}
	it, ok := e.Cat.ItemByID[itemID]
	if !ok || !IsEquippable(it.Type) {
		return false
	}
	slot := SlotForItemType(it.Type)
	prev := e.EquippedID(slot)
	e.Player.Inventory[itemID]--
	if e.Player.Inventory[itemID] <= 0 {
		delete(e.Player.Inventory, itemID)
	}
	if prev != "" {
		e.Player.Inventory[prev]++
	}
	e.setEquippedID(slot, itemID)
	e.syncAppearanceSlot(slot)
	e.Log(e.I18n.T("msg.equipped", it.Name.Get(e.I18n.Lang())))
	e.logWeaponFit(it)
	e.logArmorFit(it)
	return true
}

// UnequipSlot removes the equipped item from the given slot back into Player.Inventory and updates Avatar.
func (e *Engine) UnequipSlot(slot EquipSlot) bool {
	cur := e.EquippedID(slot)
	if cur == "" {
		return false
	}
	e.setEquippedID(slot, "")
	e.Player.Inventory[cur]++
	e.syncAppearanceSlot(slot)
	if it, ok := e.Cat.ItemByID[cur]; ok {
		e.Log(e.I18n.Pick(it.Name.KO+" 장착을 해제했습니다.", "Unequipped "+it.Name.EN+"."))
	}
	return true
}

// Changing a belt or weapon must not clear a cosmetic hat or cloak.
func (e *Engine) syncAppearanceSlot(slot EquipSlot) {
	old := e.Player.Avatar.Appearance()
	e.SyncAvatarFromEquipment()
	a := &e.Player.Avatar
	if slot != SlotHead {
		a.Head = old.Head
		a.Headgear = old.Headgear
	}
	if slot != SlotArmor {
		a.Outfit = old.Outfit
	}
	if slot != SlotBack {
		a.Back = old.Back
	}
	if slot != SlotWeapon {
		a.Weapon = old.Weapon
	}
	if slot != SlotBoots {
		a.Boots = old.Boots
	}
}

// SyncHeadSlotFromAvatar aligns Player.HeadID with the avatar's chosen headgear part
// so the equipment slot, stat bonuses, and paper-doll layer never disagree.
// Hair styles and "none" clear the slot; headgear without a catalog item keeps the current slot.
func (e *Engine) SyncHeadSlotFromAvatar() {
	part := e.Player.Avatar.Headgear
	if part == "" || part == "none" {
		e.Player.HeadID = ""
		return
	}
	for _, it := range e.Cat.Items {
		if it.Type == data.ItemHead && it.AvatarPart == part {
			e.Player.HeadID = it.ID
			return
		}
	}
}

// SyncAvatarFromEquipment updates Player.Avatar visual layers (Head, Outfit, Weapon, Back, Boots)
// to reflect all currently equipped wearable items in real time.
func (e *Engine) SyncAvatarFromEquipment() {
	e.Player.Avatar = e.Player.Avatar.Appearance()
	if e.Player.HeadID != "" {
		if it, ok := e.Cat.ItemByID[e.Player.HeadID]; ok && it.AvatarPart != "" {
			e.Player.Avatar.Head = it.AvatarPart
			e.Player.Avatar.Headgear = it.AvatarPart
		}
	} else {
		e.Player.Avatar.Headgear = "none"
		e.Player.Avatar.Head = e.Player.Avatar.HairStyle
	}

	if e.Player.ArmorID != "" {
		if it, ok := e.Cat.ItemByID[e.Player.ArmorID]; ok && it.AvatarPart != "" {
			e.Player.Avatar.Outfit = it.AvatarPart
		}
	} else {
		e.Player.Avatar.Outfit = ""
	}

	if e.Player.WeaponID != "" {
		if it, ok := e.Cat.ItemByID[e.Player.WeaponID]; ok && it.AvatarPart != "" {
			e.Player.Avatar.Weapon = it.AvatarPart
		}
	} else {
		e.Player.Avatar.Weapon = ""
	}

	backID := e.EquippedID(SlotBack)
	if backID != "" {
		if it, ok := e.Cat.ItemByID[backID]; ok && it.AvatarPart != "" {
			e.Player.Avatar.Back = it.AvatarPart
		}
	} else {
		e.Player.Avatar.Back = ""
	}

	if e.Player.BootsID != "" {
		if it, ok := e.Cat.ItemByID[e.Player.BootsID]; ok && it.AvatarPart != "" {
			e.Player.Avatar.Boots = it.AvatarPart
		}
	} else {
		e.Player.Avatar.Boots = ""
	}
}

// ItemStatDiff returns (dATK, dDEF, dCarry) if itemID were equipped in place of the current slot item.
func (e *Engine) ItemStatDiff(itemID string) (int, int, int) {
	it, ok := e.Cat.ItemByID[itemID]
	if !ok || !IsEquippable(it.Type) {
		return 0, 0, 0
	}
	curID := e.EquippedID(SlotForItemType(it.Type))
	cur := e.Cat.ItemByID[curID]
	return it.ATK - cur.ATK, it.DEF - cur.DEF, it.Carry - cur.Carry
}

// InventoryEntry represents one sorted item row for the Inventory UI.
type InventoryEntry struct {
	Item data.ItemDef
	Qty  int
}

// FilteredInventory returns sorted inventory items for category: "all", "equip", "consume", "trade".
func (e *Engine) FilteredInventory(category string) []InventoryEntry {
	out := make([]InventoryEntry, 0, len(e.Player.Inventory))
	for id, qty := range e.Player.Inventory {
		if qty <= 0 {
			continue
		}
		it, ok := e.Cat.ItemByID[id]
		if !ok {
			continue
		}
		match := false
		switch category {
		case "equip":
			match = IsEquippable(it.Type)
		case "consume":
			match = it.Type == data.ItemFood || it.Type == data.ItemPotion
		case "trade":
			match = it.Type == data.ItemTrade || it.Type == data.ItemLoot
		default:
			match = true
		}
		if match {
			out = append(out, InventoryEntry{Item: it, Qty: qty})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Item.Type != out[j].Item.Type {
			return out[i].Item.Type < out[j].Item.Type
		}
		return out[i].Item.ID < out[j].Item.ID
	})
	return out
}
