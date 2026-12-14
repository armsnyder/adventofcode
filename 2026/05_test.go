package main

import "testing"

func Test05(t *testing.T) {
	tests := []struct {
		input string
		want1 any
		want2 any
	}{
		{
			input: "[9] [*9] [/2] [1->9] [oct] [bksp]",
			want1: 4268,
			want2: 35332647,
		},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			for i, want := range [2]any{tt.want1, tt.want2} {
				if want == nil {
					continue
				}
				got := solve05(tt.input, i == 1)
				if got != want {
					t.Errorf("part %d: got %v; wanted %v", i+1, got, want)
				}
			}
		})
	}

	t.Run("NoAllocs", func(t *testing.T) {
		allocs := testing.AllocsPerRun(10, func() {
			updater := func(from Day5Display) Day5Display {
				from.Append(4)
				from.Backspace()
				from.Multiply(3)
				from.Divide(3)
				from.Oct()
				return from.Replace(1, 2)
			}
			var d Day5Display
			d.Reset()
			d.Append(3)
			updater(d)
		})
		AssertEqual(t, 0.0, allocs)
	})

	t.Run("Unit", func(t *testing.T) {
		t.Run("AppendAndBackspace", func(t *testing.T) {
			var d Day5Display
			d.Reset()
			AssertEqual(t, 0, d.Value())
			d.Append(1)
			AssertEqual(t, 1, d.Value())
			d.Append(2)
			AssertEqual(t, 12, d.Value())
			d.Append(3)
			AssertEqual(t, 123, d.Value())
			d.Append(4)
			AssertEqual(t, 1234, d.Value())
			d.Append(5)
			AssertEqual(t, 1234, d.Value())
			d.Backspace()
			AssertEqual(t, 123, d.Value())
			d.Backspace()
			AssertEqual(t, 12, d.Value())
			d.Backspace()
			AssertEqual(t, 1, d.Value())
			d.Backspace()
			AssertEqual(t, 0, d.Value())
			d.Backspace()
			AssertEqual(t, 0, d.Value())
		})

		t.Run("Oct", func(t *testing.T) {
			var d Day5Display
			d.Reset()
			d.Append(1)
			d.Append(2)
			d.Append(3)
			AssertEqual(t, 123, d.Value())
			d.Oct()
			AssertEqual(t, 173, d.Value())
			d.Oct()
			AssertEqual(t, 255, d.Value())
		})

		t.Run("Replace", func(t *testing.T) {
			var d Day5Display
			d.Reset()
			d.Append(1)
			d.Append(0)
			d.Append(1)
			AssertEqual(t, 101, d.Value())
			d.Replace(1, 8)
			AssertEqual(t, 808, d.Value())
		})
	})
}
