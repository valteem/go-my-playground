package labels

import (
	"testing"
)

func TestDecodeSize(t *testing.T) {
	tests := []struct {
		data string
		iidx int
		val  int
		oidx int
	}{
		{"apples", 4, 101, 5},
		{"apples", 5, 115, 6},
	}

	for _, tc := range tests {
		val, oidx := DecodeSize(tc.data, tc.iidx)
		if val != tc.val || oidx != tc.oidx {
			t.Errorf("output for {%q, %d}: get {%d, %d}, expect {%d, %d}", tc.data, tc.iidx, val, oidx, tc.val, tc.oidx)
		}
	}
}

func TestDecodeString(t *testing.T) {
	tests := []struct {
		data string
		iidx int
		str  string
		oidx int
	}{
		{"apples", 4, "e", 5},
		{"apples", 5, "s", 6},
	}

	for _, tc := range tests {
		str, oidx := DecodeString(tc.data, tc.iidx)
		if str != tc.str || oidx != tc.oidx {
			t.Errorf("output for {%q, %d}: get {%q, %d}, expect {%q, %d}", tc.data, tc.iidx, str, oidx, tc.str, tc.oidx)
		}
	}
}
