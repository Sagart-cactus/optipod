package controller

import (
	"context"
	"slices"
	"testing"
	"time"

	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/coexist"
	"github.com/optipod/optipod/internal/discovery"
	"github.com/optipod/optipod/internal/metrics"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

type countPodLists struct {
	client.Client
	count int
}

func (c *countPodLists) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if _, ok := list.(*corev1.PodList); ok {
		c.count++
	}
	return c.Client.List(ctx, list, opts...)
}

type sampledContainers struct {
	metrics.MetricsProvider
	names []string
}

func (*sampledContainers) SampleInterval(time.Duration) time.Duration { return time.Minute }
func (s *sampledContainers) GetResourceSamples(_ context.Context, _, _, container string, _ time.Duration, _ bool) ([]metrics.Point, error) {
	s.names = append(s.names, container)
	return nil, metrics.ErrNoData
}

func TestOnePodObservationPerWorkload(t *testing.T) {
	owner := &appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Namespace: "apps", Name: "worker", UID: "worker-id"}}
	containers := []corev1.Container{{Name: "main"}, {Name: "helper"}}
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
		Namespace: owner.Namespace, Name: "worker-0", UID: "replica", CreationTimestamp: metav1.NewTime(time.Now().Add(-time.Hour)),
		OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(owner, appsv1.SchemeGroupVersion.WithKind("StatefulSet"))},
	}, Spec: corev1.PodSpec{Containers: containers}}
	c := &countPodLists{Client: fake.NewClientBuilder().WithObjects(owner, pod).Build()}
	series := &sampledContainers{}
	wp := &WorkloadProcessor{client: c, metricsProvider: series}
	w := &discovery.Workload{Namespace: owner.Namespace, Kind: "StatefulSet", Name: owner.Name, Object: owner}
	p := &api.OptimizationPolicy{}
	p.Spec.Mode = api.ModeAuto
	run := func(restrictions *coexist.Restrictions) bool {
		t.Helper()
		_, missing, _, err := wp.computeRecommendations(t.Context(), w, p, &api.WorkloadStatus{}, containers, nil, restrictions, nil)
		if err != nil {
			t.Fatal(err)
		}
		return missing
	}
	reserved := &coexist.Restrictions{Resources: map[string]map[string]string{"*": {"cpu": "hpa", "memory": "hpa"}}}
	if run(reserved) || c.count != 0 {
		t.Fatal("fully reserved dimensions should not read Pods")
	}
	for i := 1; i <= 2; i++ {
		series.names = nil
		if !run(nil) || c.count != i || !slices.Equal(series.names, []string{"main", "helper"}) {
			t.Fatalf("pass %d: lists %d, samples %v", i, c.count, series.names)
		}
	}
}
