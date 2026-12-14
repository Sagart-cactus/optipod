package metrics

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestPriorCPUFiltersEachRunBeforeMerging(t *testing.T) {
	s := newPromTestServer(t, func(string) (int, string) {
		return 200, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{},"values":[[600,"0.6"]]},{"metric":{},"values":[[600,"0.8"]]}]}}`
	})
	p := newTestPrometheusProvider(t, s)
	pts, err := p.PriorCPUSamples(context.Background(), "ns", "pod", "app", time.Unix(100, 0), time.Unix(900, 0), time.Unix(300, 0), 90*time.Second, 2*time.Minute)
	if err != nil || len(pts) != 1 || pts[0].Value != 800 {
		t.Fatalf("prior samples: %+v %v", pts, err)
	}
	q := s.queries()[0]
	if q.Step != 90*time.Second || q.Start.Unix() != 300 || q.End.Unix() != 900 {
		t.Fatalf("grid: %+v", q)
	}
	for _, term := range []string{`rate(container_cpu_usage_seconds_total{namespace="ns",pod="pod",container="app"}[1m])`, "and on(namespace,pod,container,id,job,instance)", `time() - ((container_start_time_seconds{namespace="ns",pod="pod",container="app"} >= 100) < 900) >= 120`} {
		if !strings.Contains(q.Query, term) {
			t.Errorf("missing %q in %s", term, q.Query)
		}
	}
}
