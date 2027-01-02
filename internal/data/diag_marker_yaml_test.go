package data

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// D0 YAML safety contract: map rows containing '\' and '/' must survive
// single-quoted YAML scalars without backslash escaping.
func TestDiagMarkersSingleQuotedYAML(t *testing.T) {
	raw := `id: diagwalltest
town_map:
  - '/....'
  - '\..\..'
`
	var city CityDef
	if err := yaml.Unmarshal([]byte(raw), &city); err != nil {
		t.Fatalf("unmarshal single-quoted diag map: %v", err)
	}
	want := []string{"/....", `\..\..`}
	if len(city.TownMap) != len(want) {
		t.Fatalf("town_map rows = %d, want %d", len(city.TownMap), len(want))
	}
	for i := range want {
		if city.TownMap[i] != want[i] {
			t.Fatalf("town_map[%d] = %q, want %q", i, city.TownMap[i], want[i])
		}
	}
}
