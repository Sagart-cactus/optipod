package policy

import (
	"context"
	"errors"
	"testing"

	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/discovery"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type competingPolicies struct {
	client.Reader
	items    []api.OptimizationPolicy
	calls    int
	gets     int
	excluded string
	err      error
}

func (c *competingPolicies) List(_ context.Context, list client.ObjectList, _ ...client.ListOption) error {
	c.calls++
	list.(*api.OptimizationPolicyList).Items = append([]api.OptimizationPolicy(nil), c.items...)
	return c.err
}

func TestFilterShadowed(t *testing.T) {
	ctx := t.Context()
	p := api.OptimizationPolicy{ObjectMeta: metav1.ObjectMeta{Name: "main", Namespace: "policies"}}
	p.Spec.Mode = api.ModeAuto
	rival := *p.DeepCopy()
	rival.Spec.Mode = api.ModeDisabled
	rival.Name = "exclude"
	rival.Spec.Selector.WorkloadSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"exclude": "true"}}
	reader := &competingPolicies{items: []api.OptimizationPolicy{p, rival}}
	ps := NewPolicySelector(reader)
	workloads := []discovery.Workload{
		{Kind: "Deployment", Name: "one"},
		{Kind: "Deployment", Name: "two", Labels: map[string]string{"exclude": "true"}},
		{Kind: "Deployment", Name: "three"},
	}
	got, err := ps.FilterShadowed(ctx, &p, workloads)
	if err != nil || reader.calls != 1 || len(got) != 2 || got[0].Name != "one" || got[1].Name != "three" {
		t.Fatalf("candidates: %v, lists %d, err %v", got, reader.calls, err)
	}
	// A policy added while work waits must still win the fresh selection.
	rival.Spec.Selector.WorkloadSelector = nil
	reader.items[1] = rival
	fresh, err := ps.SelectBestPolicy(ctx, &got[0])
	if err != nil || fresh.Name != rival.Name || fresh.Spec.Mode != api.ModeDisabled || reader.calls != 2 {
		t.Fatalf("fresh selection %v, err %v", fresh, err)
	}
	reader.err = errors.New("list unavailable")
	if _, err = ps.FilterShadowed(ctx, &p, got); !errors.Is(err, reader.err) {
		t.Fatalf("list failure: %v", err)
	}
}

func (c *competingPolicies) Get(_ context.Context, key client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
	c.gets++
	if key.Name == c.excluded {
		obj.(*corev1.Namespace).Labels = map[string]string{"ignore": "true"}
	}
	return c.err
}

func TestFilterShadowedNamespaceSnapshot(t *testing.T) {
	p := api.OptimizationPolicy{ObjectMeta: metav1.ObjectMeta{Name: "main", Namespace: "policies"}}
	p.Spec.Mode = api.ModeAuto
	rival := p.DeepCopy()
	rival.Namespace = "earlier"
	rival.Spec.Mode = api.ModeDisabled
	rival.Spec.Selector.NamespaceSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"ignore": "true"}}
	reader := &competingPolicies{items: []api.OptimizationPolicy{p, *rival}, excluded: "skip"}
	ps := NewPolicySelector(reader)
	filter := func() []discovery.Workload {
		t.Helper()
		got, err := ps.FilterShadowed(t.Context(), &p, []discovery.Workload{
			{Kind: "Deployment", Namespace: "keep", Name: "a"},
			{Kind: "Deployment", Namespace: "skip", Name: "b"},
			{Kind: "Deployment", Namespace: "keep", Name: "c"},
		})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := filter()
	if len(got) != 2 || reader.gets != 2 {
		t.Fatalf("candidates %d, namespace reads %d", len(got), reader.gets)
	}
	reader.excluded = "keep"
	fresh, err := ps.SelectBestPolicy(t.Context(), &got[0])
	if err != nil || fresh.Namespace != rival.Namespace || reader.gets != 3 {
		t.Fatalf("stale namespace at dispatch: %v, reads %d, err %v", fresh, reader.gets, err)
	}
	if got = filter(); len(got) != 1 || got[0].Name != "b" || reader.gets != 5 {
		t.Fatal("stale namespace in next pass")
	}
	reader.items[1].Spec.Weight = weightPtr(10)
	if got = filter(); len(got) != 3 || reader.gets != 5 {
		t.Fatal("lower priority policy should not trigger lookups or skip work")
	}
}
