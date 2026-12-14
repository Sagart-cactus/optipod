package metrics

import (
	"context"
	"fmt"
	"math"
	"time"

	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

type ReadinessProvider interface {
	ReadyHistory(ctx context.Context, namespace, kind, name string, start, end time.Time, step time.Duration) (map[int64]int32, error)
}

// ReadyHistory bounds serving capacity by observed Ready replicas. Min across
// scrapers avoids crediting replicas that are still starting on one timeline.
func (p *PrometheusProvider) ReadyHistory(ctx context.Context, namespace, kind, name string, start, end time.Time, step time.Duration) (map[int64]int32, error) {
	var label string
	switch kind {
	case "Deployment":
		label = "deployment"
	case "StatefulSet":
		label = "statefulset"
	default:
		return nil, nil
	}
	query := fmt.Sprintf(`kube_%s_status_replicas_ready{namespace=%q,%s=%q}`, label, namespace, label, name)
	value, warnings, err := p.queryRange(ctx, query, v1.Range{Start: start, End: end, Step: step})
	if err != nil {
		return nil, err
	}
	if len(warnings) > 0 {
		return nil, fmt.Errorf("incomplete readiness history: %v", warnings)
	}
	matrix, ok := value.(model.Matrix)
	if !ok {
		return nil, fmt.Errorf("unexpected readiness history %T", value)
	}
	out := map[int64]int32{}
	for _, series := range matrix {
		for _, point := range series.Values {
			n := float64(point.Value)
			if n < 0 || n > math.MaxInt32 || math.Trunc(n) != n {
				return nil, fmt.Errorf("invalid ready count %v", n)
			}
			at := point.Timestamp.Time().Unix()
			if prev, ok := out[at]; !ok || int32(n) < prev {
				out[at] = int32(n)
			}
		}
	}
	return out, nil
}
