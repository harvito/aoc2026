package main

import "testing"

func TestMinimumInstructions(t *testing.T) {
	tests := []struct {
		barcode string
		want    int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}

	for _, test := range tests {
		if got := minimumInstructions([]byte(test.barcode)); got != test.want {
			t.Errorf("minimumInstructions(%q) = %d, want %d", test.barcode, got, test.want)
		}
	}
}

func TestPartTwoExample(t *testing.T) {
	lines := []string{
		"rro??",
		"?g",
		"?g???",
		"??r?????",
		"??g?",
		"??",
		"yy?v?o",
		"???v",
		"b?g??",
		"?y??v?or",
		"????r?o",
		"??",
		"?????",
		"?r??v?r",
	}

	var barcode []byte
	for _, line := range lines {
		barcode = append(barcode, []byte(line)...)
	}

	if got := minimumInstructions(barcode); got != 16 {
		t.Errorf("minimumInstructions(part 2 example) = %d, want 16", got)
	}
}
