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
	answer := 0

	if part2 {
		var barcode []byte
		for scanner.Scan() {
			barcode = append(barcode, scanner.Bytes()...)
		}

		answer = day04SolveBarcode(barcode, make([]byte, len(barcode)))
	} else {
		var buf [64]byte

		for scanner.Scan() {
			if len(scanner.Bytes()) == 0 {
				continue
			}
			answer += day04SolveBarcode(scanner.Bytes(), buf[:])
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return answer
}

func day04SolveBarcode(barcode []byte, buf []byte) int {
	for size := 1; size < len(barcode); size++ {
		if day04Check(barcode, size, buf) {
			return size
		}
	}
	return len(barcode)
}

func day04Check(barcode []byte, size int, buf []byte) bool {
	for i := range size {
		buf[i] = '?'
	}

	for i, b := range barcode {
		switch b {
		case '?':
		default:
			switch b2 := buf[i%size]; b2 {
			case b:
			case '?':
				buf[i%size] = b
			default:
				return false
			}
		}
	}

	return true
}
