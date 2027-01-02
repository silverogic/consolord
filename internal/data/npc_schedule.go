package data

import (
	"strconv"
	"strings"
)

// NpcScheduleTimeValue parses a schedule timestamp. Supported forms:
//
//	"HH:MM" (00:00..23:59), "6:00", "06" (whole hour), and the named
//	time-of-day buckets "morning", "noon", "evening", "night".
//
// The second return value is false for unrecognized input; callers can then
// safely ignore the malformed entry.
func NpcScheduleTimeValue(raw string) (int, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "morning":
		return 6 * 60, true
	case "noon":
		return 9 * 60, true
	case "evening":
		return 17 * 60, true
	case "night":
		return 21 * 60, true
	}
	if s == "" {
		return 0, false
	}
	parts := strings.Split(s, ":")
	if len(parts) == 1 {
		h, err := strconv.Atoi(parts[0])
		if err != nil || h < 0 || h > 23 {
			return 0, false
		}
		return h * 60, true
	}
	if len(parts) != 2 {
		return 0, false
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, false
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func normalizeMinutes(minutes int) int {
	m := minutes % (24 * 60)
	if m < 0 {
		m += 24 * 60
	}
	return m
}

// npcScheduleRangeMatches reports whether minute falls inside [from, to).
// Ranges that wrap past midnight (e.g. 18:00..06:00) are supported. A range
// with equal endpoints matches the whole day.
func npcScheduleRangeMatches(fromRaw, toRaw string, minute int) bool {
	from, okFrom := NpcScheduleTimeValue(fromRaw)
	to, okTo := NpcScheduleTimeValue(toRaw)
	if !okFrom && !okTo {
		// Empty range: match all day.
		return strings.TrimSpace(fromRaw) == "" && strings.TrimSpace(toRaw) == ""
	}
	if !okFrom {
		from = 0
	}
	if !okTo {
		to = 24 * 60
	}
	if from == to {
		return true
	}
	m := normalizeMinutes(minute)
	if from < to {
		return m >= from && m < to
	}
	// Wrap past midnight: [from, 24:00) or [00:00, to)
	return m >= from || m < to
}

// NpcScheduleIndex returns the index of the first schedule entry active at the
// given in-game minute, or -1 when no schedule entry matches. Lookup is linear
// over the YAML order so it is deterministic and independent of map iteration.
func NpcScheduleIndex(spec NpcSpec, dayMinutes int) int {
	for i := range spec.Schedule {
		e := spec.Schedule[i]
		if npcScheduleRangeMatches(e.From, e.To, dayMinutes) {
			return i
		}
	}
	return -1
}

// NpcScheduleMatch returns the active schedule entry for the given minute.
func NpcScheduleMatch(spec NpcSpec, dayMinutes int) (NpcScheduleEntry, bool) {
	idx := NpcScheduleIndex(spec, dayMinutes)
	if idx < 0 {
		return NpcScheduleEntry{}, false
	}
	return spec.Schedule[idx], true
}

// NpcPlacementAt resolves the effective placement + idle animation for a spec at
// the given in-game minute. When a schedule entry with a Placement overrides
// the base placement it replaces it completely (so night posts can clear a day
// patrol route); otherwise the base placement is retained. This function is
// pure and deterministic.
func NpcPlacementAt(spec NpcSpec, dayMinutes int) (NpcPlacement, string) {
	placement := spec.Placement
	idleAnim := spec.IdleAnim
	if idx := NpcScheduleIndex(spec, dayMinutes); idx >= 0 {
		e := spec.Schedule[idx]
		if e.Placement != nil {
			placement = *e.Placement
		}
		if e.IdleAnim != "" {
			idleAnim = e.IdleAnim
		}
	}
	return placement, idleAnim
}

// NpcTimeOfDayKey returns the stable schedule/dialogue-set key for an in-game
// minute (morning/noon/evening/night, matching game.TimeOfDay buckets).
func NpcTimeOfDayKey(dayMinutes int) string {
	h := (normalizeMinutes(dayMinutes) / 60) % 24
	switch {
	case h >= 5 && h < 9:
		return "morning"
	case h >= 9 && h < 17:
		return "noon"
	case h >= 17 && h < 21:
		return "evening"
	default:
		return "night"
	}
}

// NpcDialogueSetName returns the DialogueSets key active at dayMinutes.
// A schedule entry's explicit dialogue_set wins; otherwise the time-of-day
// bucket is used. The second result is false when neither is configured.
func NpcDialogueSetName(spec NpcSpec, dayMinutes int) (string, bool) {
	if idx := NpcScheduleIndex(spec, dayMinutes); idx >= 0 {
		if name := strings.TrimSpace(spec.Schedule[idx].DialogueSet); name != "" {
			if _, ok := spec.DialogueSets[name]; ok {
				return name, true
			}
		}
	}
	key := NpcTimeOfDayKey(dayMinutes)
	if _, ok := spec.DialogueSets[key]; ok {
		return key, true
	}
	return "", false
}

// NpcDialoguesAt returns the localized dialogue lines active at dayMinutes.
// It prefers a matching schedule/dialogue set and falls back to the base
// Dialogues slice so legacy specs behave exactly as before.
func NpcDialoguesAt(spec NpcSpec, dayMinutes int) []LocalizedText {
	if name, ok := NpcDialogueSetName(spec, dayMinutes); ok {
		if lines := spec.DialogueSets[name]; len(lines) > 0 {
			return lines
		}
	}
	return spec.Dialogues
}

// NpcAvatarAt applies the active schedule avatar overlay (and matching
// time:<bucket> variant overlays) to an already-resolved AvatarSpec. The base
// avatar is returned unchanged when no overlay matches.
func NpcAvatarAt(avatar AvatarSpec, spec NpcSpec, dayMinutes int) AvatarSpec {
	changed := false
	if idx := NpcScheduleIndex(spec, dayMinutes); idx >= 0 {
		if o := spec.Schedule[idx].AvatarOverlay; o != nil {
			avatar = ApplyNpcAvatarOverride(avatar, *o)
			changed = true
		}
	}
	key := "time:" + NpcTimeOfDayKey(dayMinutes)
	for i := range spec.Variants {
		if strings.EqualFold(strings.TrimSpace(spec.Variants[i].When), key) {
			avatar = ApplyNpcAvatarOverride(avatar, spec.Variants[i].Overlay)
			changed = true
		}
	}
	if !changed {
		return avatar
	}
	// Re-apply explicit fields that are logically tied to hair/beard state.
	if avatar.Beard == "none" {
		avatar.BeardColor = ""
	}
	return avatar.Appearance()
}
