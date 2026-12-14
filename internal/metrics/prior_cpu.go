package metrics

import (
	"context"
	"fmt"
	"time"

	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
)

// PriorCPUProvider can verify earlier container lifetimes within a restarted Pod.
type PriorCPUProvider interface {
	PriorCPUSamples(ctx context.Context, ns, pod, container string, created, restart, first time.Time, step, ignore time.Duration) ([]Point, error)
}

func (s *configuredSeries) PriorCPUSamples(ctx context.Context, ns, pod, container string, created, restart, first time.Time, step, ignore time.Duration) ([]Point, error) {
	if s.source(true) != nil {
		return nil, ErrNoData
	}
	return s.base.PriorCPUSamples(ctx, ns, pod, container, created, restart, first, step, ignore)
}

// PriorCPUSamples joins each rate to its own cgroup and scrape target before
// merging replicas. A reused Pod name or a missing start gauge is insufficient.
// The rate has a cpu label which is absent from the start gauge.
func (p *PrometheusProvider) PriorCPUSamples(ctx context.Context, ns, pod, container string, created, restart, first time.Time, step, ignore time.Duration) ([]Point, error) {
	selector := fmt.Sprintf(`{namespace=%q,pod=%q,container=%q}`, ns, pod, container)
	query := fmt.Sprintf(`rate(container_cpu_usage_seconds_total%[1]s[1m]) and on(namespace,pod,container,id,job,instance) (time() - ((container_start_time_seconds%[1]s >= %[2]d) < %[3]d) >= %[4]g)`, selector, created.Unix(), restart.Unix(), ignore.Seconds())
	result, warnings, err := p.queryRange(ctx, query, v1.Range{Start: first, End: restart, Step: step})
	return matrixPoints(result, warnings, err, true)
}
