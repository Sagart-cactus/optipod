package metrics

import (
	"math"
	"testing"
	"time"

	"github.com/prometheus/common/model"
)

func TestScrapeCounterCeiling(t *testing.T) {
	for _, tc := range []struct {
		start, end float64
		want       int64
	}{
		{30, 34.1, 820},
		{30, 34.100001, 821},
		{30, 34.099999, 820},
		{30, 30, 0},
		{1000000.1, 1000004.2, 820},
	} {
		matrix := model.Matrix{&model.SampleStream{Values: []model.SamplePair{{Timestamp: 10000, Value: model.SampleValue(tc.start)}, {Timestamp: 15000, Value: model.SampleValue(tc.end)}}}}
		got, err := executionPoints(matrix, nil, nil, time.Unix(10, 0), time.Unix(15, 0), true)
		if err != nil || len(got) != 1 || got[0].Value != tc.want {
			t.Fatalf("%v got %v, err %v", tc, got, err)
		}
	}
	for i := 1; i <= 4000; i++ {
		cores := float64(i) / 1000
		if got := math.Ceil(coresToMilli(cores)); got != float64(i) {
			t.Fatalf("exact value %v became %v", cores, got)
		}
		if got := math.Ceil(coresToMilli(cores + 0.0000001)); got != float64(i+1) {
			t.Fatalf("lost fractional CPU above %v", cores)
		}
	}
}
