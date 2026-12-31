package ui

import "image"

// OverworldPlayerSprite returns the embedded 12x14 high-detail overhang PNG sprite for a player class.
// Derived directly from the master full-body pixel art so overworld and battle sprites match 100%.
func OverworldPlayerSprite(classID string, _ int) *image.RGBA {
	if im := LoadOverworldImage("classes", classID); im != nil {
		return im
	}
	return LoadOverworldImage("classes", "knight")
}

// OverworldMonsterSprite returns the embedded 12x12 high-detail overhang PNG sprite for a monster.
func OverworldMonsterSprite(monsterID string) *image.RGBA {
	if im := LoadOverworldImage("monsters", monsterID); im != nil {
		return im
	}
	return LoadOverworldImage("monsters", "slime")
}
