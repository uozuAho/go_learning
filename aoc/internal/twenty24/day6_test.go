package twenty24

import (
	"aoc/internal/utils"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func trimLines(str string) string {
	out := ""
	for line := range strings.Lines(str) {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) == 0 {
			continue
		}
		out += trimmed + utils.Newline()
	}
	return out
}

func TestStringToMap(t *testing.T) {
	mapstr := `
		....#.....
		.........#
		..........
		..#.......
		.......#..
		..........
		.#..^.....
		........#.
		#.........
		......#...`

	map1d, guardPos, guardChar, err := StringToMap1d(mapstr)
	assert.NoError(t, err)
	assert.Equal(t, 8, len(map1d.ObstaclePos))
	assert.Equal(t, 64, guardPos)
	assert.Equal(t, byte('^'), guardChar)
}

func TestStringToMapToString(t *testing.T) {
	mapstr := trimLines(`
		....#.....
		.........#
		..........
		..#.......
		.......#..
		..........
		.#..^.....
		........#.
		#.........
		......#...`)

	map1d, guardPos, guardChar, err := StringToMap1d(mapstr)
	assert.NoError(t, err)
	assert.Equal(t, mapstr, Map1dToString(map1d, guardPos, guardChar))
}

func TestGoesUp(t *testing.T) {
	state := `
		....
		.^..
		....`
	expectedNext := trimLines(`
		.^..
		....
		....`)

	smg, err := StringToMapWithGuard(state)
	assert.NoError(t, err)
	smg.Next()
	assert.Equal(t, expectedNext, smg.String())
}

func TestGoesRight(t *testing.T) {
	state := `
		.#..
		.^..
		....`
	expectedNext := trimLines(`
		.#..
		.>..
		....`)

	smg, err := StringToMapWithGuard(state)
	assert.NoError(t, err)
	smg.Next()
	assert.Equal(t, expectedNext, smg.String())
}

func TestGoesOffMap(t *testing.T) {
	state := `
		.^..
		....
		....`
	expectedNext := trimLines(`
		....
		....
		....`)

	smg, err := StringToMapWithGuard(state)
	assert.NoError(t, err)
	smg.Next()
	assert.Equal(t, expectedNext, smg.String())
}

func TestTotalVisited(t *testing.T) {
	startState := `
		....
		....
		.^..`

	smg, err := StringToMapWithGuard(startState)
	assert.NoError(t, err)
	for smg.IsGuardOnMap() {
		smg.Next()
	}
	assert.Equal(t, 3, smg.NumVisited())
}
