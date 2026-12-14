package controller

import (
	"context"
	"fmt"
	"slices"
	"time"

	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/discovery"
	"github.com/optipod/optipod/internal/metrics"
	"k8s.io/apimachinery/pkg/types"
)

type batchObservations struct {
	validUntil time.Time
	samples    map[types.UID]map[bool]*replicaObservations
	summary    metrics.BatchEvidence
}

// Collect each series once. Only pair observations on the same successful
// Pod, then count distinct owning Jobs so parallelism cannot satisfy the gate.
func measureExecutions(ctx context.Context, series metrics.SeriesProvider, w *discovery.Workload, container string, p *api.OptimizationPolicy, pods []observedPod) (*batchObservations, error) {
	now := time.Now()
	age, required := p.BatchSettings()
	result := &batchObservations{samples: make(map[types.UID]map[bool]*replicaObservations)}
	completed, measured := map[types.UID]bool{}, map[types.UID]time.Time{}
	_, clock := series.(metrics.ObservationClock)
	var missing string
	for _, pod := range pods {
		if pod.ExecutionUID == "" || pod.Ended == nil || pod.Ended.After(now) || now.Sub(*pod.Ended) > age {
			continue
		}
		pair := map[bool]*replicaObservations{}
		valid := true
		until := pod.Ended.Add(age)
		for _, cpu := range []bool{true, false} {
			name := memoryResourceName
			if cpu {
				name = cpuResourceName
			}
			if !p.ControlsResource(name) {
				continue
			}
			scope := observationWindow(series, p, cpu, now)
			obs, err := collectReplicaMetrics(ctx, series, w, container, p, pod, cpu, scope)
			if err != nil {
				return nil, err
			}
			if obs == nil || len(obs.points) == 0 || (clock && obs.newestSource.IsZero()) {
				valid = false
				if pod.Succeeded && missing == "" {
					missing = name
					if cpu {
						missing = "CPU"
					}
				}
				continue
			}
			expiry := obs.points[len(obs.points)-1].Time.Add(scope.window)
			if !obs.newestSource.IsZero() && obs.newestSource.Add(age).Before(expiry) {
				expiry = obs.newestSource.Add(age)
			}
			if expiry.Before(until) {
				until = expiry
			}
			pair[cpu] = obs
		}
		if !pod.Succeeded {
			result.recordFailure(pair)
			continue
		}
		completed[pod.ExecutionUID] = true
		if valid && len(pair) > 0 {
			if until.After(measured[pod.ExecutionUID]) {
				measured[pod.ExecutionUID] = until
			}
			result.samples[pod.UID] = pair
		}
	}
	result.summary.Completed = len(completed)
	result.summary.Measured = len(measured)
	if required < 1 {
		return nil, fmt.Errorf("minCompletedExecutions must be positive")
	}
	if len(measured) < required {
		return nil, fmt.Errorf("insufficient measured executions: have %d need %d (insufficient samples for %s)", len(measured), required, missing)
	}
	// A parallel Job qualifies while at least one measured Pod still does.
	// Expire the plan as soon as fewer than the required Jobs would remain.
	expiry := make([]time.Time, 0, len(measured))
	for _, t := range measured {
		expiry = append(expiry, t)
	}
	slices.SortFunc(expiry, time.Time.Compare)
	result.validUntil = expiry[len(expiry)-required]
	return result, nil
}

func (b *batchObservations) recordFailure(pair map[bool]*replicaObservations) {
	b.summary.FailedPods++
	for cpu, obs := range pair {
		for _, point := range obs.points {
			if cpu {
				b.summary.FailedCPU = max(b.summary.FailedCPU, point.Value)
			} else {
				b.summary.FailedMemory = max(b.summary.FailedMemory, point.Value)
			}
		}
	}
}
