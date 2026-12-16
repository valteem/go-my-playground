package jwt

import (
	"reflect"
	"testing"
)

func TestRoutingClaim(t *testing.T) {
	tests := []struct {
		input  string
		output RoutingClaim
	}{
		{"@request.auth.claims", RoutingClaim{}},
		{"@request.auth.claims.", RoutingClaim{}},
		{"x-some-random-header", RoutingClaim{}},
		{"@request.auth.claims.apples",
			RoutingClaim{Match: true, Separator: Dot, Claims: []string{"apples"}}},
		{"@request.auth.claims.apples.onions",
			RoutingClaim{Match: true, Separator: Dot, Claims: []string{"apples", "onions"}}},
		{"@request.auth.claims.[apples]",
			RoutingClaim{Match: true, Separator: Dot, Claims: []string{"[apples]"}}},
		{"@request.auth.claims[apples]",
			RoutingClaim{Match: true, Separator: Square, Claims: []string{"apples"}}},
		{"@request.auth.claims[apples][onions]",
			RoutingClaim{Match: true, Separator: Square, Claims: []string{"apples", "onions"}}},
	}

	for _, tc := range tests {
		output := ToRoutingClaim(tc.input)
		if !reflect.DeepEqual(output, tc.output) {
			t.Errorf("for input %q get %v, expect %v", tc.input, output, tc.output)
		}
	}
}
