package main

import "testing"

func Test03(t *testing.T) {
	tests := []struct {
		input string
		want1 any
		want2 any
	}{
		{
			input: "#",
			want1: 0,
			want2: 0,
		},
		{
			input: ".",
			want1: 0,
			want2: 0,
		},
		{
			input: `
##
##`,
			want1: 1,
			want2: 1,
		},
		{
			input: `
..
..`,
			want1: 0,
			want2: 0,
		},
		{
			input: `
#...#
.....
.....
.....
#...#`,
			want1: 1,
			want2: 1,
		},
		{
			input: `
.#..#
.....
.....
.#..#
.....`,
			want1: 1,
			want2: 1,
		},
		{
			input: `
.....
.....
.##..
.##..
.....`,
			want1: 1,
			want2: 1,
		},
		{
			input: `
#.###
.##.#
##.##
.#.#.
.##.#`,
			want1: 1,
		},
		{
			input: `
#..#
.##.
.##.
#..#`,
			want1: 2,
			want2: 2,
		},
		{
			input: `
#...#
.....
..#.#
.....
#.#.#`,
			want1: 2,
			want2: 2,
		},
		{
			input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			want1: 2,
		},
		{
			input: `
.##..
.##.#
.....
#.##.
..##.`,
			want1: 2,
		},
		{
			input: `
#.#.#
.....
#.#.#
.....
#.#.#`,
			want1: 5,
			want2: 6,
		},
		{
			input: `
#####
#####
#####
#####
#####`,
			want1: 30,
		},
		{
			input: `
.#...
....#
.....
#....
...#.`,
			want1: 0,
			want2: 1,
		},
		{
			input: `
..#..
.....
#...#
.....
..#..`,
			want1: 0,
			want2: 1,
		},
		{
			input: `
....#..
.......
#......
.......
......#
.......
..#....`,
			want1: 0,
			want2: 1,
		},
		{
			input: `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			want1: 5,
			want2: 6,
		},
		{
			input: `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			want1: 0,
			want2: 6,
		},
		{
			input: `
#.###
.##.#
##.##
.#.#.
.##.#`,
			want2: 5,
		},
		{
			input: `
#######
#######
#######
#######
#######
#######
#######`,
			want2: 196,
		},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			for i, want := range [2]any{tt.want1, tt.want2} {
				if want == nil {
					continue
				}

				func() {
					defer func() {
						if r := recover(); r != nil {
							t.Fatalf("part %d: %v", i+1, r)
						}
					}()

					got := solve03(tt.input, i == 1)
					if got != want {
						t.Errorf("part %d: got %v; wanted %v", i+1, got, want)
					}
				}()
			}
		})
	}
}
