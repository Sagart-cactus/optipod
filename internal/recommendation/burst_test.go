package recommendation

import (
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/api/resource"
)

func TestBurstBaselineAndExplanation(t *testing.T) {
	m := mathMetrics()
	cpu, mem := resource.MustParse("500m"), resource.MustParse("400Mi")
	m.CPU.BurstPeak = &cpu
	m.Memory.BurstPeak = &mem
	factor := 1.15
	p := mathPolicy("P50", &factor)
	rec, err := NewEngine().ComputeRecommendation(m, p)
	if err != nil || rec.CPU.MilliValue() != 575 || rec.Memory.Value() != 460<<20 || !strings.Contains(rec.Explanation, "observed memory P50 128Mi") || !strings.Contains(rec.Explanation, "raw CPU burst peak 500m") {
		t.Fatalf("unexpected recommendation %+v %v", rec, err)
	}
	if rec.MinimumMemoryRequest.Cmp(mem) != 0 || rec.MinimumCPURequest.Cmp(cpu) != 0 {
		t.Fatal("lost protected floors")
	}
}
