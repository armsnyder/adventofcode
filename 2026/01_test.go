package main

import "testing"

func Test01(t *testing.T) {
	tests := []struct {
		input string
		want1 any
		want2 any
	}{
		{
			input: `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`,
			want1: 186276,
			want2: 193050,
		},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			for i, want := range [2]any{tt.want1, tt.want2} {
				if want == nil {
					continue
				}
				got := solve01(tt.input, i == 1)
				if got != want {
					t.Errorf("part %d: got %v; wanted %v", i+1, got, want)
				}
			}
		})
	}
}
