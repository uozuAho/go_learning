// https://adventofcode.com/2024/day/6

package twenty24

import (
	"aoc/internal/utils"
	"errors"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/fatih/color"
)

func Day6(inputMap string) {
	smg, err := StringToMapWithGuard(inputMap)
	if err != nil {
		panic(err)
	}
	for smg.IsGuardOnMap() {
		smg.Next()
	}
	println(smg.NumVisited())

	smg, _ = StringToMapWithGuard(inputMap)
	println(len(smg.FindLoopObstaclesParallel()))
}

// 1d representation of a map
type Map1d struct {
	Height      int
	Width       int
	ObstaclePos map[int]struct{}
}

type GuardState struct {
	Pos  int
	Char byte
}

type MapWithGuard struct {
	Map        Map1d
	Guard      GuardState
	Visited    map[int]struct{}
	GuardStart GuardState
	GuardExit  GuardState
}

func (m MapWithGuard) Copy() MapWithGuard {
	m2 := m
	m2.Visited = make(map[int]struct{}) // todo: copy instead of re-init

	// deep copy map obstacles
	m2.Map.ObstaclePos = make(map[int]struct{})
	for x := range m.Map.ObstaclePos {
		m2.Map.ObstaclePos[x] = struct{}{}
	}

	return m2
}

// first & slowest
func (m *MapWithGuard) FindLoopObstacles1() []int {
	obs := []int{}
	for i := 0; i < m.Map.Height*m.Map.Width; i++ {
		tempMap := m.Copy()
		tempMap.Map.ObstaclePos[i] = struct{}{}
		if tempMap.HasLoop() {
			obs = append(obs, i)
		}
	}
	return obs
}

// only test visited locations. Still pretty slow
func (m *MapWithGuard) FindLoopObstacles2() []int {
	m2 := m.Copy()
	for m2.IsGuardOnMap() {
		m2.Next()
	}

	obs := []int{}
	for i := range m2.Visited {
		tempMap := m.Copy()
		tempMap.Map.ObstaclePos[i] = struct{}{}
		if tempMap.HasLoop() {
			obs = append(obs, i)
		}
	}
	return obs
}

// parallel version of 2. Faster. Not sure it's idiomatic go though, it uses
// shared mem. Try rewriting using only channels and goroutines. Also, get rid
// of the map copy - that's a big slowdown.
func (m *MapWithGuard) FindLoopObstaclesParallel() []int {
	m2 := m.Copy()
	for m2.IsGuardOnMap() {
		m2.Next()
	}

	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		obs []int
	)

	workerLimit := runtime.NumCPU()
	sem := make(chan struct{}, workerLimit)

	for i := range m2.Visited {
		wg.Add(1)
		sem <- struct{}{} // acquire a worker slot

		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }() // release the worker slot

			tempMap := m.Copy()
			tempMap.Map.ObstaclePos[i] = struct{}{}
			if tempMap.HasLoop() {
				mu.Lock()
				obs = append(obs, i)
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()
	return obs
}

func (m *MapWithGuard) HasLoop() bool {
	prevGuardStates := make(map[GuardState]struct{})
	loopDetected := false
	for m.IsGuardOnMap() && !loopDetected {
		if _, ok := prevGuardStates[m.Guard]; ok {
			loopDetected = true
			break
		}
		prevGuardStates[m.Guard] = struct{}{}
		m.Next()
	}
	return loopDetected
}

func (m *MapWithGuard) VisitedString() string {
	chars := []byte{}
	for y := 0; y < m.Map.Height; y++ {
		for x := 0; x < m.Map.Width; x++ {
			pos := y*m.Map.Width + x
			if pos == m.GuardStart.Pos {
				str := color.RedString(string(m.GuardStart.Char))
				chars = append(chars, []byte(str)...)
			} else if pos == m.GuardExit.Pos {
				str := color.RedString(string(m.GuardExit.Char))
				chars = append(chars, []byte(str)...)
			} else if pos == m.Guard.Pos {
				chars = append(chars, m.Guard.Char)
			} else if _, ok := m.Visited[pos]; ok {
				chars = append(chars, 'X')
			} else if _, ok := m.Map.ObstaclePos[pos]; ok {
				chars = append(chars, '#')
			} else {
				chars = append(chars, '.')
			}
		}
		chars = slices.Concat(chars, []byte(utils.Newline()))
	}
	return string(chars)
}

func (m *MapWithGuard) NumVisited() int {
	return len(m.Visited)
}

func (m *MapWithGuard) IsGuardOnMap() bool {
	return m.Guard.Pos >= 0 && m.Guard.Pos < m.Map.Height*m.Map.Width
}

func (m *MapWithGuard) Next() {
	prevGuard := m.Guard
	if _, obstacleInFront := m.Map.ObstaclePos[m.posInFront()]; obstacleInFront {
		m.Guard.Char = turnRight(m.Guard.Char)
	} else {
		m.Guard.Pos = m.posInFront()
	}
	if m.IsGuardOnMap() {
		m.Visited[m.Guard.Pos] = struct{}{}
	} else {
		m.GuardExit = prevGuard
	}
}

func turnRight(guardChar byte) byte {
	switch guardChar {
	case '^':
		return '>'
	case '>':
		return 'v'
	case 'v':
		return '<'
	case '<':
		return '^'
	}
	panic("invalid guard char " + string(guardChar))
}

func (m MapWithGuard) posInFront() int {
	switch m.Guard.Char {
	case '^':
		return m.Guard.Pos - m.Map.Width
	case '>':
		if m.Guard.Pos%m.Map.Width == m.Map.Width-1 {
			return -1
		}
		return m.Guard.Pos + 1
	case 'v':
		return m.Guard.Pos + m.Map.Width
	case '<':
		if m.Guard.Pos%m.Map.Width == 0 {
			return -1
		}
		return m.Guard.Pos - 1
	}
	panic("invalid guard char " + string(m.Guard.Char))
}

func (m *MapWithGuard) String() string {
	return Map1dToString(m.Map, m.Guard.Pos, m.Guard.Char)
}

func StringToMapWithGuard(s string) (MapWithGuard, error) {
	map1d, guardPos, guardChar, err := StringToMap1d(s)
	if err != nil {
		return MapWithGuard{}, err
	}
	visited := make(map[int]struct{})
	visited[guardPos] = struct{}{}
	return MapWithGuard{
		Map:        map1d,
		Guard:      GuardState{Pos: guardPos, Char: guardChar},
		Visited:    visited,
		GuardStart: GuardState{Pos: guardPos, Char: guardChar},
	}, nil
}

func StringToMap1d(s string) (map1d Map1d, guardPos int, guardChar byte, error error) {
	width := -1
	height := 0
	guardPos = -1
	guardChar = 'X'
	obstacles := make(map[int]struct{})
	for rawline := range strings.Lines(s) {
		line := strings.TrimSpace(rawline)
		if len(line) == 0 {
			continue
		}
		if width == -1 {
			width = len(line)
		}
		if len(line) != width {
			return map1d, guardPos, guardChar, errors.New("line lengths differ")
		}

		height += 1

		for i := 0; i < len(line); i++ {
			if line[i] != byte('.') {
				pos := (height-1)*width + i
				if line[i] == '#' {
					obstacles[pos] = struct{}{}
				} else {
					guardPos = pos
					guardChar = line[i]
				}
			}
		}
	}

	return Map1d{
		Height:      height,
		Width:       width,
		ObstaclePos: obstacles,
	}, guardPos, guardChar, nil
}

func Map1dToString(m Map1d, guardPos int, guardChar byte) string {
	chars := []byte{}
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			pos := y*m.Width + x
			if pos == guardPos {
				chars = append(chars, guardChar)
			} else if _, ok := m.ObstaclePos[pos]; ok {
				chars = append(chars, '#')
			} else {
				chars = append(chars, '.')
			}
		}
		chars = slices.Concat(chars, []byte(utils.Newline()))
	}
	return string(chars)
}
