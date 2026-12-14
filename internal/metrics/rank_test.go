package metrics

import (
	"math"
	"testing"
)

func TestExactPercentileRanks(t *testing.T) {
	for _, tc := range []struct {
		v    []int64
		p    int
		want int64
	}{
		{[]int64{100, 100, 1100}, 95, 1000},
		{[]int64{0, math.MaxInt64}, 50, math.MaxInt64 / 2},
		{[]int64{math.MaxInt64 - 10, math.MaxInt64}, 90, math.MaxInt64 - 1},
		{[]int64{100, 101}, 95, 100},
	} {
		if got := percentile(tc.v, tc.p); got != tc.want {
			t.Fatalf("%v: got %d want %d", tc.v, got, tc.want)
		}
	}
}
