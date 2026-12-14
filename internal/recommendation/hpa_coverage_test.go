package recommendation

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/optipod/optipod/internal/metrics"
)

func TestHPAEvidence(t *testing.T) {
	factor := 1.0
	policy := mathPolicy("P90", &factor)
	for _, tc := range []struct {
		name           string
		rows           []int64
		current        int32
		ready          map[int64]int32
		baseline, want int64
		isolated       bool
	}{
		{"cold only", []int64{100}, 2, map[int64]int32{60: 2, 90: 2}, 500, 500, false},
		{"increase allowed", []int64{900}, 2, nil, 500, 900, false},
		{"warming", []int64{600, 0, 0}, 3, map[int64]int32{60: 1, 90: 1}, 200, 600, false},
		{"no capacity", []int64{600}, 1, map[int64]int32{60: 1, 90: 0}, 500, 0, false},
		{"no baseline", []int64{100}, 2, nil, 0, 0, false},
		{"missing readiness", []int64{100, 100}, 2, map[int64]int32{}, 500, 500, false},
		{"shared", []int64{900, 100}, 2, nil, 500, 500, false},
		{"isolated", []int64{900, 100}, 2, nil, 500, 900, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := mathMetrics()
			h := &metrics.HPAHistory{Step: 30 * time.Second, Counts: map[int64]metrics.ReplicaCounts{}, Ready: tc.ready, CurrentRequestMilli: tc.baseline, Isolated: tc.isolated}
			m.HPAHistory = h
			for _, at := range []int64{60, 90} {
				h.Counts[at] = metrics.ReplicaCounts{Current: tc.current, Serving: tc.current}
				for _, v := range tc.rows {
					m.CPU.Points = append(m.CPU.Points, metrics.Point{Time: time.Unix(at, 0), Value: v})
				}
			}
			rec, err := NewEngine().ComputeRecommendation(m, policy)
			if tc.want == 0 {
				if !errors.Is(err, metrics.ErrNoData) {
					t.Fatalf("want withheld, got %v %v", rec, err)
				}
				return
			}
			if err != nil || rec.CPU.MilliValue() != tc.want || !strings.Contains(rec.Explanation, "replica coverage") {
				t.Fatalf("want %dm got %+v %v", tc.want, rec, err)
			}
			if tc.name == "cold only" && (rec.MinimumCPURequest.MilliValue() != 500 || !strings.Contains(rec.Explanation, "CPU decrease held")) {
				t.Fatal("unprotected hold")
			}
		})
	}
}
