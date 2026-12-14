package metrics

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestReadyHistory(t *testing.T) {
	for _, kind := range []string{"Deployment", "StatefulSet"} {
		s := newPromTestServer(t, func(q string) (int, string) {
			return 200, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{},"values":[[60,"3"],[90,"0"]]},{"metric":{},"values":[[60,"1"]]}]}}`
		})
		p := newTestPrometheusProvider(t, s)
		got, err := p.ReadyHistory(context.Background(), "ns", kind, "worker", time.Unix(60, 0), time.Unix(120, 0), 30*time.Second)
		if err != nil || len(got) != 2 || got[60] != 1 || got[90] != 0 || !strings.Contains(s.queries()[0].Query, strings.ToLower(kind)+`="worker"`) {
			t.Fatalf("history %v err %v", got, err)
		}
	}
}
