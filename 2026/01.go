package main

import (
	"bufio"
	"cmp"
	"slices"
	"strconv"
	"strings"
)

func init() {
	solvers[1] = solve01
}

func solve01(input string, part2 bool) any {
	scanner := bufio.NewScanner(strings.NewReader(input))
	counts := make(map[int]int)

	for scanner.Scan() {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		v, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}
		counts[v]++
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	type option struct {
		id    int
		count int
	}

	options := make([]option, 0, len(counts))

	for id, count := range counts {
		options = append(options, option{id: id, count: count})
	}

	slices.SortFunc(options, func(a, b option) int {
		return cmp.Compare(a.count, b.count)
	})

	result := 1
	for i := range 3 {
		if part2 {
			result *= options[i].id
		} else {
			result *= options[len(options)-i-1].id
		}
	}

	return result
}
