package controller

import (
	"cmp"
	"slices"
	"strconv"
	"time"

	api "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/discovery"
	"github.com/optipod/optipod/internal/webhook"
)

// orderRenewals prioritizes dispatch. Kubernetes LIST order can
// change between passes, leaving an early workload last in the next pass.
// Use the persisted deadline (including the source freshness cap), never
// the display timestamp. Selection and write checks still run at dispatch.
func orderRenewals(workloads []discovery.Workload, p *api.OptimizationPolicy) {
	if !needsAdmissionRefresh(p) || len(workloads) < 2 {
		return
	}

	type renewal struct {
		workload discovery.Workload
		deadline time.Time
	}
	queue := make([]renewal, len(workloads))
	generation := strconv.FormatInt(p.Generation, 10)
	for i, w := range workloads {
		queue[i].workload = w
		a := w.Object.GetAnnotations()
		if a[webhook.AppliedPolicyUID] == string(p.UID) && a[webhook.AppliedPolicyGeneration] == generation {
			queue[i].deadline, _ = time.Parse(time.RFC3339Nano, a[webhook.RecommendationExpiry])
		}
	}

	slices.SortFunc(queue, func(a, b renewal) int {
		// Expired plans are overdue. Unbound or absent plans (including
		// workloads without metrics) still get a turn in every pass.
		if a.deadline.IsZero() != b.deadline.IsZero() {
			if a.deadline.IsZero() {
				return 1
			}
			return -1
		}
		return cmp.Or(a.deadline.Compare(b.deadline),
			cmp.Compare(a.workload.Namespace, b.workload.Namespace),
			cmp.Compare(a.workload.Kind, b.workload.Kind),
			cmp.Compare(a.workload.Name, b.workload.Name))
	})
	for i := range queue {
		workloads[i] = queue[i].workload
	}
}
