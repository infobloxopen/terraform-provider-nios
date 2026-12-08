package flex

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestPreservePlannedNullTtl(t *testing.T) {
	cases := []struct {
		name      string
		planned   types.Int64
		flattened types.Int64
		useTtl    types.Bool
		want      types.Int64
	}{
		{"planned null, use_ttl false keeps null", types.Int64Null(), types.Int64Value(28800), types.BoolValue(false), types.Int64Null()},
		{"planned null, use_ttl null keeps null", types.Int64Null(), types.Int64Value(28800), types.BoolNull(), types.Int64Null()},
		{"planned null, use_ttl true uses response", types.Int64Null(), types.Int64Value(300), types.BoolValue(true), types.Int64Value(300)},
		{"planned unknown uses response", types.Int64Unknown(), types.Int64Value(28800), types.BoolValue(false), types.Int64Value(28800)},
		{"planned value uses response", types.Int64Value(20), types.Int64Value(20), types.BoolValue(false), types.Int64Value(20)},
		{"planned null, response null stays null", types.Int64Null(), types.Int64Null(), types.BoolValue(false), types.Int64Null()},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := PreservePlannedNullTtl(tc.planned, tc.flattened, tc.useTtl)
			if !got.Equal(tc.want) {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
