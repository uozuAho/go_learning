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

func TestExampleNumVisited(t *testing.T) {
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

	smg, err := StringToMapWithGuard(mapstr)
	assert.NoError(t, err)
	for smg.IsGuardOnMap() {
		smg.Next()
	}
	assert.Equal(t, 41, smg.NumVisited())
}

func TestDetectsNoLoop(t *testing.T) {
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

	smg, err := StringToMapWithGuard(mapstr)
	assert.NoError(t, err)
	assert.False(t, smg.HasLoop())
}

func TestDetectsLoop(t *testing.T) {
	mapstr := `
		....#.....
		.........#
		..........
		..#.......
		.......#..
		..........
		.#.#^.....
		........#.
		#.........
		......#...`

	smg, err := StringToMapWithGuard(mapstr)
	assert.NoError(t, err)
	assert.True(t, smg.HasLoop())
}

func TestSampleProblemHas6Loopers(t *testing.T) {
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

	smg, err := StringToMapWithGuard(mapstr)
	assert.NoError(t, err)
	assert.Equal(t, 6, len(smg.FindLoopObstacles1()))
}

func TestSampleProblemHas6Loopers2(t *testing.T) {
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

	smg, err := StringToMapWithGuard(mapstr)
	assert.NoError(t, err)
	assert.Equal(t, 6, len(smg.FindLoopObstacles2()))
}

type LoopFinderImpl func(MapWithGuard) []int

type LoopFinderImpls struct {
	name string
	impl LoopFinderImpl
}

func TestPrintVisited(t *testing.T) {
	startState := `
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

	// note that color codes are disabled when running tests
	expectedVisited := trimLines(`
		....#.....
		....XXXXX#
		....X...X.
		..#.X...X.
		..XXXXX#X.
		..X.X.X.X.
		.#XX^XXXX.
		.XXXXXXX#.
		#XXXXXXX..
		......#v..`)

	smg, err := StringToMapWithGuard(startState)
	assert.NoError(t, err)
	for smg.IsGuardOnMap() {
		smg.Next()
	}
	assert.Equal(t, expectedVisited, smg.VisitedString())
}

func TestStartAndExit(t *testing.T) {
	startState := `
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

	expectedStart := GuardState{Pos: 64, Char: '^'}
	expectedExit := GuardState{Pos: 97, Char: 'v'}

	smg, err := StringToMapWithGuard(startState)
	assert.NoError(t, err)
	for smg.IsGuardOnMap() {
		smg.Next()
	}
	assert.Equal(t, expectedStart, smg.GuardStart)
	assert.Equal(t, expectedExit, smg.GuardExit)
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

func TestDoesNotWrap(t *testing.T) {
	state := `
		...>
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

func TestVisited(t *testing.T) {
	startState := `
		....
		....
		.^..`

	smg, err := StringToMapWithGuard(startState)
	assert.NoError(t, err)
	for smg.IsGuardOnMap() {
		smg.Next()
	}
	visited := make([]int, 0, len(smg.Visited))
	for k := range smg.Visited {
		visited = append(visited, k)
	}
	assert.ElementsMatch(t, visited, []int{1, 5, 9})
	assert.Equal(t, 3, smg.NumVisited())
}
