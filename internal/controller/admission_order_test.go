package controller

import (
	"slices"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/discovery"
	"github.com/optipod/optipod/internal/webhook"
)

func TestOrderRenewals(t *testing.T) {
	p := &api.OptimizationPolicy{ObjectMeta: metav1.ObjectMeta{UID: "owner", Generation: 2}}
	p.Spec.Mode = api.ModeAuto
	makeWorkload := func(ns, kind, name, expiry string) discovery.Workload {
		annotations := map[string]string{webhook.AppliedPolicyUID: "owner", webhook.AppliedPolicyGeneration: "2", webhook.RecommendationExpiry: expiry}
		return discovery.Workload{Namespace: ns, Kind: kind, Name: name, Object: &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Annotations: annotations}}}
	}
	now := time.Now().UTC()
	deadline := now.Add(time.Minute)
	late := makeWorkload("a", "Deployment", "late", deadline.Add(time.Nanosecond).Format(time.RFC3339Nano))
	overdue := makeWorkload("z", "Deployment", "overdue", now.Add(-time.Minute).Format(time.RFC3339Nano))
	other := makeWorkload("a", "Deployment", "foreign", now.Format(time.RFC3339Nano))
	other.Object.GetAnnotations()[webhook.AppliedPolicyUID] = "other"
	old := makeWorkload("a", "Deployment", "stale", now.Format(time.RFC3339Nano))
	old.Object.GetAnnotations()[webhook.AppliedPolicyGeneration] = "1"
	same := deadline.Format(time.RFC3339Nano)
	want := []discovery.Workload{
		overdue, makeWorkload("a", "Deployment", "first", same), makeWorkload("a", "Deployment", "second", same),
		makeWorkload("a", "StatefulSet", "first", same), makeWorkload("b", "Deployment", "first", same), late,
		other, makeWorkload("a", "Deployment", "invalid", "bad"), makeWorkload("a", "Deployment", "missing", ""), old,
	}
	equal := func(a, b discovery.Workload) bool { return a.Object == b.Object }
	for i := range want {
		got := append(slices.Clone(want[i:]), want[:i]...)
		slices.Reverse(got)
		orderRenewals(got, p)
		if !slices.EqualFunc(got, want, equal) {
			t.Fatalf("rotation %d: wrong renewal order: %+v", i, got)
		}
	}

	for _, mode := range []api.PolicyMode{api.ModeRecommend, api.ModeDisabled, api.ModeAuto} {
		p.Spec.Mode = mode
		if mode == api.ModeAuto {
			ssa := string(api.StrategySSA)
			p.Spec.UpdateStrategy.Strategy = &ssa
		}
		got := []discovery.Workload{late, overdue}
		orderRenewals(got, p)
		if got[0].Object != late.Object {
			t.Fatalf("reordered non-admission policy %s", mode)
		}
	}
}
