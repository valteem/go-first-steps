package squares

import "testing"

func TestSquares(t *testing.T) {
	tests := []struct {
		input  int
		output int
	}{
		{2, 4},
		{3, 9},
		{4, 16},
		{5, 35},
	}

	for _, tc := range tests {
		if output := Squares(tc.input); output != tc.output {
			t.Errorf("expect output %d for input %d, get %d", tc.output, tc.input, output)
		}
	}
}
