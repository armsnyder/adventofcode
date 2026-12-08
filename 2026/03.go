package main

import (
	"bytes"
)

func init() {
	solvers[3] = solve03
}

type day03Grid struct {
	raw  []byte
	size int
}

func (g day03Grid) checkSquare(i, size, rotation int) bool {
	// Top left
	if g.raw[i+rotation] != '#' {
		return false
	}

	// Top right
	if g.raw[i+(size-1)+(g.size+1)*rotation] != '#' {
		return false
	}

	// Bottom left
	if g.raw[i+(g.size+1)*(size-1-rotation)] != '#' {
		return false
	}

	// Bottom right
	if g.raw[i+size-1-rotation+(g.size+1)*(size-1)] != '#' {
		return false
	}

	return true
}

func solve03(input string, part2 bool) any {
	grid := day03Grid{raw: bytes.TrimSpace([]byte(input))}
	grid.size = bytes.IndexByte(grid.raw, '\n')
	if grid.size == -1 {
		return 0
	}

	total := 0

	for i := range grid.raw {
		row := i / (grid.size + 1)
		col := i % (grid.size + 1)

		if col == grid.size {
			continue // Newline
		}

		for size := 2; size <= min(grid.size-row, grid.size-col); size++ {
			if grid.checkSquare(i, size, 0) {
				total++
			}

			if part2 {
				for rotation := 1; rotation < size-1; rotation++ {
					if grid.checkSquare(i, size, rotation) {
						total++
					}
				}
			}
		}
	}

	return total
}
