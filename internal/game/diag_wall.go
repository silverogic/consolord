package game

// Diagonal wall map markers (D0/D1 contract, see docs/DIAG_WALL_D1.md).
// Both markers occupy their own cell as solid, stepped 45-degree wall runs:
//   - '/' rises SW -> NE  (continues at (x-1,y+1) and (x+1,y-1))
//   - '\' falls NW -> SE  (continues at (x-1,y-1) and (x+1,y+1))
// In world.yaml always write map rows containing '\' as single-quoted YAML
// scalars (or double the backslash inside double quotes).
const (
	TileDiagSlash     rune = '/'
	TileDiagBackslash rune = '\\'
)

// IsDiagWallTile reports whether ch is one of the two diagonal wall markers.
func IsDiagWallTile(ch rune) bool {
	return ch == TileDiagSlash || ch == TileDiagBackslash
}
