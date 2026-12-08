package main

import "testing"

func Test04(t *testing.T) {
	tests := []struct {
		input string
		want1 any
		want2 any
	}{
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			for i, want := range [2]any{tt.want1, tt.want2} {
				if want == nil {
					continue
				}
				got := solve04(tt.input, i == 1)
				if got != want {
					t.Errorf("got %v; wanted %v", got, want)
				}
			}
		})
	}
}
