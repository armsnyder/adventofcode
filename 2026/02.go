package main

import (
	"cmp"
	"strings"
)

func init() {
	solvers[2] = solve02
}

func solve02(input string, part2 bool) any {
	const colors = "roygbv"
	traveled := 0

	if part2 {
		var counts [len(colors)]int
		for _, r := range input {
			i := strings.IndexRune(colors, r)
			if i == -1 {
				continue
			}
			counts[i]++
		}
	day02Loop:
		for {
			cur := traveled % len(colors)
			for try := range len(colors) {
				countsIndex := (len(colors) + cur - try) % len(colors)
				if counts[countsIndex] > 0 {
					counts[countsIndex]--
					traveled += len(colors) - try
					continue day02Loop
				}
			}
			break
		}
	} else {
		for _, r := range input {
			i := strings.IndexRune(colors, r)
			if i == -1 {
				continue
			}
			cur := traveled % len(colors)
			steps := cmp.Or((len(colors)+i-cur)%len(colors), len(colors))
			traveled += steps
		}
	}
	return traveled
}
