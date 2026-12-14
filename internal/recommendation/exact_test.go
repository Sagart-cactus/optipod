package recommendation

import (
	"testing"

	"k8s.io/apimachinery/pkg/api/resource"
)

func TestExactSafetyMargin(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"100m", "115m"}, {"101m", "116m"}, {"100Mi", "115Mi"}, {"180m", "207m"},
	} {
		got := multiplyQuantity(resource.MustParse(tc.input), 1.15)
		if got.Cmp(resource.MustParse(tc.want)) != 0 {
			t.Fatalf("%s: got %s, want %s", tc.input, got.String(), tc.want)
		}
	}
}
