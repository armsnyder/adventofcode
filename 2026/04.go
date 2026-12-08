package main

import (
	"bufio"
	"strings"
)

func init() {
	solvers[4] = solve04
}

func solve04(input string, part2 bool) any {
	scanner := bufio.NewScanner(strings.NewReader(input))

	for scanner.Scan() {
		if len(scanner.Bytes()) == 0 {
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return 0
}
