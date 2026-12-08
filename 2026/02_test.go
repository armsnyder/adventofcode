package main

import "testing"

func Test02(t *testing.T) {
	tests := []struct {
		input string
		want1 any
		want2 any
	}{
		{
			input: "obbvb",
			want1: 16,
		},
		{
			input: "roygbv",
			want1: 11,
		},
		{
			input: "vbgyor",
			want1: 30,
		},
		{
			input: "vvvvvv",
			want1: 35,
		},
		{
			input: "rybryb",
			want2: 32,
		},
		{
			input: "vrvbvg",
			want2: 33,
		},
		{
			input: "groovyyoyo",
			want2: 55,
		},
		{
			input: "roygbvroygbvroygbv",
			want2: 103,
		},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			for i, want := range [2]any{tt.want1, tt.want2} {
				if want == nil {
					continue
				}
				got := solve02(tt.input, i == 1)
				if got != want {
					t.Errorf("part %d: got %v; wanted %v", i+1, got, want)
				}
			}
		})
	}
}
