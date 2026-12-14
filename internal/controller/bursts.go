package controller

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/discovery"
	"github.com/optipod/optipod/internal/metrics"
	"k8s.io/apimachinery/pkg/api/resource"
)

type rawScrapeProvider interface {
	GetExecutionSamples(context.Context, string, string, string, time.Time, time.Time, bool, string) ([]metrics.Point, error)
}

// Protect short bursts separately from the normal evaluation grid. Raw values
// never add votes to a percentile or change HPA interval/sample counts.
func (wp *WorkloadProcessor) burstPeak(ctx context.Context, w *discovery.Workload, container string, p *api.OptimizationPolicy, pods []observedPod, batch *batchObservations, cpu bool) (*resource.Quantity, error) {
	if w.Object == nil {
		return nil, nil
	}
	name := memoryResourceName
	if cpu {
		name = cpuResourceName
	}
	key := "optipod.io/" + name + "-burst-window"
	value, enabled := w.Object.GetAnnotations()[key]
	if !enabled {
		return nil, nil
	}
	window, err := time.ParseDuration(value)
	if err != nil || window < time.Minute || window > time.Hour {
		return nil, fmt.Errorf("%s must be a duration from 1m to 1h", key)
	}
	provider, ok := wp.metricsProvider.(rawScrapeProvider)
	cfg := p.Spec.MetricsConfig.ResourceSettings(cpu)
	if !ok || cfg.Source != nil || (!cpu && p.Spec.MetricsConfig.JVM != nil) {
		return nil, fmt.Errorf("%s requires native Prometheus metrics", key)
	}
	now := time.Now()
	scope := metricWindow{now: now, cutoff: now.Add(-min(window, cfg.RollingWindow.Duration))}
	var peak int64
	found := false
	for _, pod := range pods {
		if batch != nil && batch.samples[pod.UID] == nil {
			continue
		}
		if len(pod.Containers) > 0 && !slices.Contains(pod.Containers, container) {
			continue
		}
		start, end := pod.observationBounds(container, p.Spec.MetricsConfig.StartupIgnore.Duration, scope)
		if !start.Before(end) {
			continue
		}
		points, err := provider.GetExecutionSamples(ctx, w.Namespace, pod.Name, container, start, end, cpu, "P100")
		if errors.Is(err, metrics.ErrNoData) && pod.Ended != nil {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("burst samples for %s: %w", pod.Name, err)
		}
		for _, v := range points {
			if !v.Time.Before(start) && !v.Time.After(end) {
				found = true
				peak = max(peak, v.Value)
			}
		}
	}
	if !found {
		return nil, nil
	}
	if cpu {
		return resource.NewMilliQuantity(peak, resource.DecimalSI), nil
	}
	return resource.NewQuantity(peak, resource.BinarySI), nil
}
