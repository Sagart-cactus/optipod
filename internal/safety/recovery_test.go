package safety

import (
	"encoding/json"
	"testing"
	"time"

	api "github.com/optipod/optipod/api/v1alpha1"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestRollingRecovery(t *testing.T) {
	p := &api.OptimizationPolicy{}
	p.Spec.ResourceBounds.Memory.Max = resource.MustParse("2Gi")
	s := State{Containers: map[string]*ContainerState{"app": {}}, Current: map[string]core.ResourceRequirements{"app": {Requests: core.ResourceList{core.ResourceMemory: resource.MustParse("128Mi")}}}}
	now := time.Now().UTC()
	observe := func(at, finish time.Time) {
		term := &core.ContainerStateTerminated{Reason: "OOMKilled", FinishedAt: meta.NewTime(finish)}
		s.Pods = []core.Pod{{Status: core.PodStatus{ContainerStatuses: []core.ContainerStatus{{Name: "app", LastTerminationState: core.ContainerState{Terminated: term}, State: core.ContainerState{Terminated: &core.ContainerStateTerminated{Reason: "Completed"}}}}}}}
		s.ObserveOOM(p, at)
		data, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		restored := State{Current: s.Current}
		if err = json.Unmarshal(data, &restored); err != nil {
			t.Fatal(err)
		}
		s = restored
	}
	state := func() *RecoveryState { return s.Containers["app"].Recovery }
	s.ObserveOOM(p, now.Add(-time.Hour-time.Second))
	observe(now.Add(-300*time.Second), now)
	if state().Count != 0 {
		t.Fatal("future incident accepted")
	}
	for i := 3; i >= 0; i-- {
		at := now.Add(-time.Duration(i) * 90 * time.Second)
		observe(at, at)
		if state().CircuitOpen != (i == 0) {
			t.Fatalf("incorrect breaker %+v", state())
		}
	}
	p.Spec.UpdateStrategy.OOMRecovery = &api.OOMRecoveryConfig{ResetToken: "checked"}
	observe(now, now)
	if state().Count != 0 || state().CircuitOpen || state().Floor.Cmp(resource.MustParse("320Mi")) != 0 {
		t.Fatalf("reset replayed incident %+v", state())
	}
	next := now.Add(25 * time.Hour)
	observe(next, next)
	if state().Count != 1 || state().Floor.Cmp(resource.MustParse("192Mi")) != 0 {
		t.Fatalf("stale floor %+v", state())
	}
}

func TestLegacyRecoveryAgesIndividually(t *testing.T) {
	now := time.Now()
	cfg := (&api.OptimizationPolicy{}).RecoverySettings()
	r := RecoveryState{Count: 2, WindowStart: now.Add(-2 * time.Hour), Seen: map[string]time.Time{"last": now.Add(-time.Minute)}}
	r.advance(now, cfg)
	if r.Count != 2 {
		t.Fatal("lost legacy actions")
	}
	r.Actions = append(r.Actions, now)
	r.advance(now.Add(time.Hour), cfg)
	if r.Count != 1 {
		t.Fatal("expired recent action with older actions")
	}
}
