package controller

import (
	"context"
	"errors"
	"testing"
	"time"

	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/discovery"
	"github.com/optipod/optipod/internal/metrics"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type restartSeries struct {
	current, earlier []metrics.Point
	err              error
}

func (s restartSeries) SampleInterval(time.Duration) time.Duration { return time.Minute }
func (s restartSeries) GetResourceSamples(context.Context, string, string, string, time.Duration, bool) ([]metrics.Point, error) {
	return s.current, nil
}
func (s restartSeries) PriorCPUSamples(context.Context, string, string, string, time.Time, time.Time, time.Time, time.Duration, time.Duration) ([]metrics.Point, error) {
	return s.earlier, s.err
}

func TestCPUAcrossContainerRestarts(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	ago := func(n int) time.Time { return now.Add(-time.Duration(n) * time.Minute) }
	pod := observePod(&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "worker", UID: "new", CreationTimestamp: metav1.NewTime(ago(20))}, Status: corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{{Name: "app", RestartCount: 2, State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(ago(5))}}}}}}, observedPod{})
	scope := metricWindow{window: time.Hour, now: now, cutoff: ago(60), step: time.Minute, maxAge: 5 * time.Minute}
	policy := &api.OptimizationPolicy{}
	policy.Spec.MetricsConfig.StartupIgnore.Duration = 2 * time.Minute
	series := restartSeries{
		current: []metrics.Point{{Time: ago(25), Value: 9000}, {Time: ago(10), Value: 800}, {Time: ago(4), Value: 2000}, {Time: ago(1), Value: 10}},
		earlier: []metrics.Point{{Time: ago(25), Value: 9000}, {Time: ago(19), Value: 5000}, {Time: ago(10), Value: 800}, {Time: ago(5), Value: 6000}},
	}
	read := func(cpu bool, kind string) (*replicaObservations, error) {
		return collectReplicaMetrics(context.Background(), series, &discovery.Workload{Kind: kind}, "app", policy, pod, cpu, scope)
	}
	got, err := read(true, "Deployment")
	if err != nil || len(got.points) != 2 || got.points[0].Value != 800 || got.points[1].Value != 10 || got.covered != 2 || got.expected != 16 {
		t.Fatalf("history or coverage: %+v %v", got, err)
	}
	series.err = metrics.ErrNoData
	if got, err = read(true, "Deployment"); err != nil || len(got.points) != 1 || got.points[0].Value != 10 {
		t.Fatalf("missing gauge: %+v %v", got, err)
	}
	series.err = errors.New("partial result")
	if _, err = read(true, "Deployment"); !errors.Is(err, series.err) {
		t.Fatalf("partial history: %v", err)
	}
	for _, tc := range []struct {
		cpu  bool
		kind string
	}{{false, "Deployment"}, {true, "Job"}} {
		if got, err = read(tc.cpu, tc.kind); err != nil || len(got.points) != 1 {
			t.Fatalf("unexpected prior run: %+v %v", got, err)
		}
	}
	series.err = nil
	series.current = series.current[:2]
	if _, err = read(true, "Deployment"); err == nil {
		t.Fatal("prior CPU established freshness")
	}
}

func TestFinishedCPUOnlyForIndependentReplicaPercentiles(t *testing.T) {
	end := time.Now()
	pod := observedPod{Ended: &end}
	policy := &api.OptimizationPolicy{}
	settings := api.ResourceMetricsConfig{ReplicaAggregation: api.ReplicaAggregationMeanPercentile}
	workload := &discovery.Workload{Kind: "Deployment"}
	eligible := func() bool {
		policy.Spec.MetricsConfig.CPU = &settings
		_, _, _, ok := replicaCPUGrid(workload, policy, pod, "app", restartSeries{}, end.Add(-time.Minute), end, metricWindow{step: 30 * time.Second})
		return ok
	}
	if !eligible() {
		t.Fatal("completed Deployment replica must use its own grid")
	}
	workload.Object = &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{hpaCalibrationAnnotation: "app"}}}
	if !eligible() {
		t.Fatal("HPA replay requires a common interval")
	}
	workload.Object = nil
	settings.Source = &api.MetricSource{}
	if eligible() {
		t.Fatal("custom gauge must not be replaced with CPU rate")
	}
	settings.Source = nil
	settings.ReplicaAggregation = "Pooled"
	if eligible() {
		t.Fatal("pooled samples must retain equal weights")
	}
	settings.ReplicaAggregation = api.ReplicaAggregationMeanPercentile
	workload.Kind = "CronJob"
	if eligible() {
		t.Fatal("batch execution must retain its own sampling")
	}
	workload.Kind = "Deployment"
	pod.Ended = nil
	if eligible() {
		t.Fatal("running Pods must retain live sampling")
	}
}

func TestCPUGridIsStableAndContainerScoped(t *testing.T) {
	workload := &discovery.Workload{Kind: "Deployment", Object: &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{hpaCalibrationAnnotation: "api, worker "}}}}
	policy := &api.OptimizationPolicy{}
	policy.Spec.MetricsConfig.CPU = &api.ResourceMetricsConfig{RollingWindow: metav1.Duration{Duration: 168 * time.Hour}, ReplicaAggregation: api.ReplicaAggregationMeanPercentile}
	series := &metrics.PrometheusProvider{}
	now := time.Unix(1800000010, 0)
	scope := metricWindow{now: now, cutoff: now.Add(-168 * time.Hour), step: 90 * time.Second}
	for _, offset := range []time.Duration{0, 14 * time.Second} {
		end := now.Add(offset)
		for _, c := range []string{"worker", "sidecar"} {
			start := scope.cutoff
			if c == "sidecar" {
				start = now.Add(-time.Hour)
			}
			_, last, step, ok := replicaCPUGrid(workload, policy, observedPod{}, c, series, start, end, scope)
			if !ok || step != 30*time.Second || last.Unix() != 1800000000 {
				t.Fatalf("%s grid %v %v %v", c, last, step, ok)
			}
		}
	}
	finished := now.Add(-time.Hour)
	for _, c := range []string{"worker", "sidecar"} {
		_, last, step, ok := replicaCPUGrid(workload, policy, observedPod{Ended: &finished}, c, series, scope.cutoff, finished, scope)
		if !ok || (c == "worker" && (step != 30*time.Second || !last.Equal(finished.Truncate(step)))) || (c == "sidecar" && (step != 90*time.Second || !last.Equal(finished))) {
			t.Fatalf("%s grid %v %v %v", c, last, step, ok)
		}
	}
}
