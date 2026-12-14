package controller

import (
	"context"
	"testing"
	"time"

	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/discovery"
	"github.com/optipod/optipod/internal/metrics"
)

type executionSeries map[string]map[bool][]metrics.Point

func (s executionSeries) SampleInterval(time.Duration) time.Duration { return time.Second }
func (s executionSeries) GetResourceSamples(_ context.Context, _, pod, _ string, _ time.Duration, cpu bool) ([]metrics.Point, error) {
	return s[pod][cpu], nil
}
func TestMeasuredExecutions(t *testing.T) {
	now := time.Now().Add(-time.Minute)
	good := []metrics.Point{{Time: now.Add(-time.Second), Value: 100}}
	spike := []metrics.Point{{Time: now.Add(-time.Second), Value: 900}}
	data := executionSeries{"a": {true: good}, "b": {false: good}, "c": {true: spike, false: spike}}
	pods := []observedPod{
		{UID: "a", Name: "a", ExecutionUID: "one", Succeeded: true, Created: now.Add(-time.Minute), Ended: &now},
		{UID: "b", Name: "b", ExecutionUID: "two", Succeeded: true, Created: now.Add(-time.Minute), Ended: &now},
		{UID: "c", Name: "c", ExecutionUID: "two", Created: now.Add(-time.Minute), Ended: &now},
	}
	p := &api.OptimizationPolicy{}
	p.Spec.MetricsConfig.RollingWindow.Duration = time.Hour
	read := func() (*batchObservations, error) {
		return measureExecutions(context.Background(), data, &discovery.Workload{Kind: "CronJob"}, "worker", p, pods)
	}
	if _, err := read(); err == nil {
		t.Fatal("disjoint observations qualified")
	}
	data["a"][false] = good
	b, err := read()
	if err != nil || len(b.samples) != 1 || b.summary.Measured != 1 || b.summary.Completed != 2 || b.summary.FailedCPU != 900 || b.summary.FailedMemory != 900 {
		t.Fatalf("unexpected batch %+v %v", b, err)
	}
	n := int32(2)
	p.Spec.Batch = &api.BatchConfig{MinCompletedExecutions: &n}
	if _, err = read(); err == nil {
		t.Fatal("unmeasured success qualified")
	}
	p.Spec.ResourcePolicy = &api.ResourcePolicy{ControlledResources: []api.ControlledResource{"memory"}}
	if b, err = read(); err != nil || b.summary.Measured != 2 {
		t.Fatalf("uncontrolled CPU needed: %v", err)
	}
	pods[1].ExecutionUID = "one"
	if _, err = read(); err == nil {
		t.Fatal("counted parallel Pods twice")
	}
}
