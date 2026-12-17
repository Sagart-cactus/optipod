package controller

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"k8s.io/apimachinery/pkg/api/validation"
	"k8s.io/apimachinery/pkg/types"
)

func TestPodJournalRetainsIdentitiesWithinAnnotationBudget(t *testing.T) {
	start := time.Now().UTC()
	pods := make([]observedPod, 1350)
	for i := range pods {
		uid := types.UID(fmt.Sprintf("pod-%d", i))
		pods[i] = observedPod{Name: string(uid), UID: uid, Created: start, Started: map[string]time.Time{"worker": start}, Containers: []string{"worker"}}
	}
	for _, group := range [][]observedPod{pods[:2], pods} {
		value, err := encodePodJournal(group, nil)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(value, compressedJournalPrefix) != (len(group) > 2) {
			t.Fatal("unexpected journal encoding")
		}
		decoded, err := decodePodJournal(value)
		if err != nil || len(decoded) != len(group) {
			t.Fatalf("decoded %d pods: %v", len(decoded), err)
		}
		for i, p := range decoded {
			if p.UID != group[i].UID || !p.Started["worker"].Equal(start) {
				t.Fatalf("lost identity or start for pod %d", i)
			}
		}
	}
	if _, err := encodePodJournal(pods, map[string]string{"other": strings.Repeat("a", validation.TotalAnnotationSizeLimitB-100)}); err == nil {
		t.Fatal("expected an annotation size error")
	}
	if _, err := decodePodJournal(compressedJournalPrefix + "broken"); err == nil {
		t.Fatal("expected an invalid archive error")
	}
}

func TestJournalGroupsContemporaneousPodsUnderPressure(t *testing.T) {
	// Simulate a high-churn workload whose UID order interleaves many generations.
	pods := make([]observedPod, 2003)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range pods {
		j := i * 997 % len(pods)
		created := base.Add(time.Duration(j) * time.Minute)
		ended := created.Add(time.Hour)
		pods[i] = observedPod{
			UID: types.UID(fmt.Sprintf("uid-%05d", i)), Name: fmt.Sprintf("worker-%05d", j),
			Created: created, Started: map[string]time.Time{"main": created.Add(time.Second)}, Ended: &ended,
		}
	}
	raw, err := json.Marshal(pods)
	if err != nil {
		t.Fatal(err)
	}
	original, err := compressPodJournal(raw)
	if err != nil {
		t.Fatal(err)
	}
	// Leave one byte less than the old encoding requires.
	const key = "other"
	available := validation.TotalAnnotationSizeLimitB - len(metricsPodsAnnotation) - len(key)
	annotations := map[string]string{key: strings.Repeat("x", available-len(original)+1), metricsPodsAnnotation: original}
	before := slices.Clone(pods)
	value, err := encodePodJournal(pods, annotations)
	if err != nil {
		t.Fatal(err)
	}
	if len(value) >= len(original) || !reflect.DeepEqual(pods, before) {
		t.Fatal("expected smaller encoding with original sampling order intact")
	}
	got, err := decodePodJournal(value)
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(got, func(a, b observedPod) int { return strings.Compare(string(a.UID), string(b.UID)) })
	if !reflect.DeepEqual(got, before) {
		t.Fatal("history changed across a journal round trip")
	}
	annotations[metricsPodsAnnotation] = value
	if again, err := encodePodJournal(got, annotations); err != nil || again != value {
		t.Fatalf("unstable journal encoding: %v", err)
	}
	annotations[key] = strings.Repeat("x", available-len(value)+1)
	if _, err := encodePodJournal(got, annotations); err == nil {
		t.Fatal("accepted a history larger than the remaining budget")
	}
}
