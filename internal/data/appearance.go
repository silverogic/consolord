package data

// Appearance resolves legacy combined slots without mutating the save or NPC.
func (s AvatarSpec) Appearance() AvatarSpec {
	if s.BodyType == "" {
		s.BodyType = "balanced"
	}
	if s.FaceShape == "" {
		s.FaceShape = "oval"
	}
	if s.Expression == "" {
		s.Expression = "calm"
		switch s.Face {
		case "determined", "cheerful", "hurt", "blink":
			s.Expression = s.Face
		}
	}
	if s.Beard == "" {
		switch s.Face {
		case "white_beard", "brown_beard":
			s.Beard = "full"
			if s.BeardColor == "" {
				s.BeardColor = "brown"
				if s.Face == "white_beard" {
					s.BeardColor = "silver"
				}
			}
		case "mustache":
			s.Beard = "mustache"
		default:
			s.Beard = "none"
		}
	}
	if s.Eyewear == "" && s.Face == "spectacles" {
		s.Eyewear = "spectacles"
	}
	if s.HairStyle == "" {
		s.HairStyle = "short_spiky"
		switch s.Head {
		case "long_wavy", "curly_messy", "bald", "slicked_back", "short_spiky", "ponytail", "parted", "short":
			s.HairStyle = s.Head
		case "long_wave":
			s.HairStyle = "long_wavy"
		case "curly":
			s.HairStyle = "curly_messy"
		case "short_cut", "short_brown":
			s.HairStyle = "short"
		}
	}
	if s.Headgear == "" {
		switch s.Head {
		case "iron_helm", "ranger_hood", "tricorn_hat", "wizard_hat", "straw_hat", "scholar_cap", "bishop_mitre":
			s.Headgear = s.Head
		default:
			s.Headgear = "none"
		}
	}
	return s
}
