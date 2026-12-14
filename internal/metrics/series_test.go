package metrics

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestPrometheusMergesDuplicateScrapesConservatively(t *testing.T) {
	s := newPromTestServer(t, func(string) (int, string) {
		return http.StatusOK, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{"job":"a"},"values":[[1,"0.1"],[2,"0.2"]]},{"metric":{"job":"b"},"values":[[1,"0.9"],[2,"0.1"],[3,"0.5"]]}]}}`
	})
	p := newTestPrometheusProvider(t, s)
	points, err := p.GetResourceSamples(context.Background(), "ns", "pod", "c", 7*24*time.Hour, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 3 || points[0].Value != 900 || points[1].Value != 200 || points[2].Value != 500 {
		t.Fatalf("incorrect merged samples: %+v", points)
	}
	q := s.queries()[0]
	if q.Step < time.Minute || 7*24*time.Hour/q.Step > 10000 {
		t.Fatalf("unsafe seven-day resolution: %s", q.Step)
	}
}

func TestDistinctReplicaSamplingAndDuplicateTimestamps(t *testing.T) {
	s := newTimeSeriesStore(10)
	a := TargetKey{Namespace: "n", WorkloadKind: "Deployment", WorkloadName: "w", Container: "c", PodName: "a"}
	b := a
	b.PodName = "b"
	s.registerTarget(a, "a")
	s.registerTarget(b, "b")
	now := time.Now()
	s.appendSample(a, Sample{PodName: "a", Timestamp: now, CPUMilli: 100})
	s.appendSample(a, Sample{PodName: "a", Timestamp: now, CPUMilli: 100})
	s.appendSample(b, Sample{PodName: "b", Timestamp: now, CPUMilli: 900})
	if len(s.listTargets()) != 2 || len(s.samplesSince(a, now.Add(-time.Second))) != 1 {
		t.Fatal("replica lost or duplicate scrape inflated coverage")
	}
	if s.samplesSince(b, now.Add(-time.Second))[0].CPUMilli != 900 {
		t.Fatal("replica samples mixed")
	}
}

func TestFinishedCPUGridDoesNotMoveWithReconciliation(t *testing.T) {
	server := newPromTestServer(t, func(string) (int, string) {
		return http.StatusOK, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{},"values":[[310,"0.4"]]}]}}`
	})
	p := newTestPrometheusProvider(t, server)
	end := time.Unix(610, 900000000)
	for _, start := range []time.Time{time.Unix(104, 0), time.Unix(128, 0)} {
		step := p.SampleInterval(end.Sub(start))
		points, err := p.ReplicaCPUSamples(context.Background(), "ns", "pod", "app", start, end, step)
		if err != nil || len(points) != 1 || points[0].Value != 400 {
			t.Fatalf("finished samples: %+v %v", points, err)
		}
	}
	queries := server.queries()
	for _, q := range queries {
		if q.End.Unix() != 610 || q.Step != 30*time.Second || q.Start.Unix() != 130 || q.Query != `rate(container_cpu_usage_seconds_total{namespace="ns",pod="pod",container="app"}[1m])` {
			t.Fatalf("unstable replica grid: %+v", q)
		}
	}
}

func TestReplayQueriesHaveContiguousPages(t *testing.T) {
	for _, warn := range []bool{false, true} {
		count := 0
		server := newPromTestServer(t, func(string) (int, string) {
			count++
			if warn && count == 2 {
				return 200, `{"status":"success","warnings":["missing shard"],"data":{"resultType":"matrix","result":[]}}`
			}
			return 200, `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{"__name__":"kube_horizontalpodautoscaler_status_current_replicas"},"values":[[600,"2"]]},{"metric":{"__name__":"kube_horizontalpodautoscaler_status_desired_replicas"},"values":[[600,"1"]]}]}}`
		})
		p := newTestPrometheusProvider(t, server)
		start := time.Unix(600, 0)
		end := start.Add(7 * 24 * time.Hour)
		step := 30 * time.Second
		h, err := p.HPAHistory(context.Background(), "ns", "scaler", 1, 4, start, end, step)
		if warn {
			if err == nil || h != nil {
				t.Fatalf("partial history: %v %v", h, err)
			}
			continue
		}
		if err != nil || h.Counts[600].Serving != 1 || h.Step != step {
			t.Fatalf("unexpected HPA history %v %v", h, err)
		}
		if _, err = p.ReplicaCPUSamples(context.Background(), "ns", "pod", "app", start, end, step); err != nil {
			t.Fatal(err)
		}
		queries := server.queries()
		if len(queries) != 6 {
			t.Fatalf("expected three queries per history, got %d", len(queries))
		}
		for i, q := range queries {
			if q.Step != step || q.End.Sub(q.Start) > 10000*step || (i%3 == 0 && !q.Start.Equal(start)) || (i%3 == 2 && !q.End.Equal(end)) || (i%3 != 0 && !q.Start.Equal(queries[i-1].End.Add(step))) {
				t.Fatalf("page %d: %+v", i, q)
			}
		}
	}
}
