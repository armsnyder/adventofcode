package main

import (
	"bufio"
	"math"
	"regexp"
	"strings"
)

func init() {
	solvers[5] = solve05
}

type Day5Display int

func (d Day5Display) Value() int {
	return int(d)
}

func (d *Day5Display) Reset() Day5Display {
	*d = 0
	return *d
}

func (d *Day5Display) Append(digit int) Day5Display {
	if *d < 1000 {
		*d = (*d * 10) + Day5Display(digit)
	}
	return *d
}

func (d *Day5Display) Backspace() Day5Display {
	if *d < 10 {
		*d = 0
	} else {
		*d /= 10
	}
	return *d
}

func (d *Day5Display) Multiply(operand int) Day5Display {
	return d.safeSet(int(*d) * operand)
}

func (d *Day5Display) Divide(operand int) Day5Display {
	*d /= Day5Display(operand)
	return *d
}

func (d *Day5Display) Oct() Day5Display {
	quotient := int(*d)
	result := 0
	for i := 0; quotient > 0; i++ {
		result += quotient % 8 * int(math.Pow(10, float64(i)))
		quotient /= 8
	}
	return d.safeSet(result)
}

func (d *Day5Display) Replace(from, to int) Day5Display {
	quotient := int(*d)
	result := 0
	for i := 0; quotient > 0; i++ {
		digit := quotient % 10
		if digit == from {
			digit = to
		}
		result += digit * int(math.Pow(10, float64(i)))
		quotient /= 10
	}
	*d = Day5Display(result)
	return *d
}

func (d *Day5Display) safeSet(value int) Day5Display {
	if value < 9999 {
		*d = Day5Display(value)
	}
	return *d
}

func solve05(input string, part2 bool) any {
	type Button func(disp Day5Display) Day5Display

	var (
		patConst = regexp.MustCompile(`\[(\d)\]`)
		patMult  = regexp.MustCompile(`\[\*(\d)\]`)
		patDiv   = regexp.MustCompile(`\[/(\d)\]`)
		patRepl  = regexp.MustCompile(`\[(\d)->(\d)\]`)
		patOct   = "[oct]"
		patBksp  = "[bksp]"
	)

	parseButton := func(word []byte) Button {
		if m := patConst.FindSubmatch(word); m != nil {
			digit := int(m[1][0] - '0')

			return func(disp Day5Display) Day5Display {
				return disp.Append(digit)
			}
		}

		if m := patMult.FindSubmatch(word); m != nil {
			operand := int(m[1][0] - '0')

			return func(disp Day5Display) Day5Display {
				return disp.Multiply(operand)
			}
		}

		if m := patDiv.FindSubmatch(word); m != nil {
			operand := int(m[1][0] - '0')

			return func(disp Day5Display) Day5Display {
				return disp.Divide(operand)
			}
		}

		if m := patRepl.FindSubmatch(word); m != nil {
			from := int(m[1][0] - '0')
			to := int(m[2][0] - '0')

			return func(disp Day5Display) Day5Display {
				return disp.Replace(from, to)
			}
		}

		if string(word) == patOct {
			return func(disp Day5Display) Day5Display {
				return disp.Oct()
			}
		}

		if string(word) == patBksp {
			return func(disp Day5Display) Day5Display {
				return disp.Backspace()
			}
		}

		panic("no match")
	}

	var buttons []Button

	scanner := bufio.NewScanner(strings.NewReader(input))
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		if len(scanner.Bytes()) == 0 {
			continue
		}

		buttons = append(buttons, parseButton(scanner.Bytes()))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	visited := make(map[Day5Display]struct{})

	if !part2 {
		for i := range buttons {
			for j := range buttons {
				for k := range buttons {
					var disp Day5Display = 0
					visited[disp] = struct{}{}
					disp = buttons[i](disp)
					visited[disp] = struct{}{}
					disp = buttons[j](disp)
					visited[disp] = struct{}{}
					disp = buttons[k](disp)
					visited[disp] = struct{}{}
				}
			}
		}
	} else {
		stack := []Day5Display{0}

		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if _, exists := visited[cur]; exists {
				continue
			}
			visited[cur] = struct{}{}
			for _, fn := range buttons {
				stack = append(stack, fn(cur))
			}
		}
	}

	total := 0
	for v := range visited {
		total += v.Value()
	}
	return total
}
