/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package recommendation

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"

	optipodv1alpha1 "github.com/optipod/optipod/api/v1alpha1"
	"github.com/optipod/optipod/internal/metrics"
)

// Recommendation represents a computed resource recommendation for a container
type Recommendation struct {
	// ResourceOverride is internal-only and used for an explicitly requested journal rollback.
	ResourceOverride     map[string]any
	PreserveCPU          bool
	PreserveMemory       bool
	Emergency            bool
	MinimumCPURequest    *resource.Quantity
	MinimumMemoryRequest *resource.Quantity
	MinimumMemoryLimit   *resource.Quantity
	ValidUntil           time.Time
	CPU                  resource.Quantity
	Memory               resource.Quantity
	Explanation          string
}

// Engine computes resource recommendations based on metrics and policy configuration
type Engine struct{}

// NewEngine creates a new recommendation engine
func NewEngine() *Engine {
	return &Engine{}
}

// ComputeRecommendation computes optimal resource requests based on usage metrics and policy
func (e *Engine) ComputeRecommendation(
	containerMetrics *metrics.ContainerMetrics,
	policy *optipodv1alpha1.OptimizationPolicy,
) (*Recommendation, error) {
	if containerMetrics == nil {
		return nil, fmt.Errorf("container metrics cannot be nil")
	}
	if policy == nil {
		return nil, fmt.Errorf("policy cannot be nil")
	}

	// Select percentile based on policy configuration
	cpuConfig := policy.Spec.MetricsConfig.ResourceSettings(true)
	memoryConfig := policy.Spec.MetricsConfig.ResourceSettings(false)
	cpuPercentile := selectPercentile(containerMetrics.CPU, cpuConfig.Percentile)
	memoryPercentile := selectPercentile(containerMetrics.Memory, memoryConfig.Percentile)
	observedMemory := memoryPercentile.DeepCopy()

	var replay cpuReplay
	var cpuFloor, memoryFloor *resource.Quantity
	baseCPU := cpuPercentile.MilliValue()
	if containerMetrics.HPAHistory != nil {
		var candidate int64
		var err error
		replay, candidate, err = replayCPU(containerMetrics.CPU.Points, containerMetrics.HPAHistory)
		if err != nil {
			return nil, err
		}
		cpuFloor = resource.NewMilliQuantity(candidate, resource.DecimalSI)
		cpuPercentile = *cpuFloor
	}

	// A burst floor applies before headroom, without rewriting the evidence
	// used for ordinary percentiles or HPA replay.
	cpuFloor = protectPeak(&cpuPercentile, cpuFloor, containerMetrics.CPU.BurstPeak)
	memoryFloor = protectPeak(&memoryPercentile, memoryFloor, containerMetrics.Memory.BurstPeak)
	// Apply safety factor
	safetyFactor := 1.2 // default
	if policy.Spec.MetricsConfig.SafetyFactor != nil {
		safetyFactor = *policy.Spec.MetricsConfig.SafetyFactor
	}

	cpuWithSafety := multiplyQuantity(cpuPercentile, *cpuConfig.SafetyFactor)
	memoryWithSafety := multiplyQuantity(memoryPercentile, *memoryConfig.SafetyFactor)

	if policy.Spec.MetricsConfig.JVM != nil && policy.ControlsResource("memory") {
		floor := containerMetrics.Memory.P100.DeepCopy()
		if memoryFloor != nil && floor.Cmp(*memoryFloor) < 0 {
			floor = memoryFloor.DeepCopy()
		}
		memoryFloor = &floor
		if policy.Spec.ResourceBounds.Memory.ExceedsMaximum(floor) {
			return nil, fmt.Errorf("JVM memory floor exceeds policy maximum; raise the bound or review JVM heap/native configuration")
		}
		if memoryWithSafety.Cmp(floor) < 0 {
			memoryWithSafety = floor.DeepCopy()
		}
	}
	// Clamp to bounds
	cpuRecommendation := clampToBounds(cpuWithSafety, policy.Spec.ResourceBounds.CPU)
	memoryRecommendation := clampToBounds(memoryWithSafety, policy.Spec.ResourceBounds.Memory)

	cpuRecommendation, forecastExplanation := predictiveCPU(containerMetrics.CPU.Points, cpuRecommendation, policy)

	cpuFloor, held, err := replay.guardReduction(containerMetrics.HPAHistory, policy, &cpuRecommendation, cpuFloor)
	if err != nil {
		return nil, err
	}
	// Generate explanation
	percentileStr := policy.Spec.MetricsConfig.Percentile
	if percentileStr == "" {
		percentileStr = "P90"
	}
	explanation := fmt.Sprintf(
		"Computed from %s percentile (CPU: %s, Memory: %s) with safety factor %.2f, clamped to bounds (CPU: %s-%s, Memory: %s-%s)",
		percentileStr,
		cpuPercentile.String(),
		memoryPercentile.String(),
		safetyFactor,
		policy.Spec.ResourceBounds.CPU.Min.String(),
		policy.Spec.ResourceBounds.CPU.Max.String(),
		policy.Spec.ResourceBounds.Memory.Min.String(),
		policy.Spec.ResourceBounds.Memory.Max.String(),
	)
	if policy.Spec.MetricsConfig.CPU != nil || policy.Spec.MetricsConfig.Memory != nil {
		explanation = fmt.Sprintf("CPU %s over %s x %.2f; memory %s over %s x %.2f; clamped to policy bounds",
			cpuConfig.Percentile, cpuConfig.RollingWindow.Duration, *cpuConfig.SafetyFactor,
			memoryConfig.Percentile, memoryConfig.RollingWindow.Duration, *memoryConfig.SafetyFactor)
	}

	if policy.ControlsResource("memory") {
		explanation += fmt.Sprintf("; observed memory %s %s", memoryConfig.Percentile, observedMemory.String())
	}
	if policy.Spec.MetricsConfig.JVM != nil {
		explanation += "; JVM maximum heap, non-heap, native reserve and observed working set protected"
	}
	if policy.Spec.MetricsConfig.CPU != nil && policy.Spec.MetricsConfig.CPU.Source != nil {
		explanation += "; custom CPU gauge: " + policy.Spec.MetricsConfig.CPU.Source.Name
	}
	if policy.Spec.MetricsConfig.Memory != nil && policy.Spec.MetricsConfig.Memory.Source != nil {
		explanation += "; custom memory gauge: " + policy.Spec.MetricsConfig.Memory.Source.Name
	}
	if len(replay.intervals) > 0 {
		original := replay.evaluate(baseCPU)
		final := replay.evaluate(cpuRecommendation.MilliValue())
		explanation += fmt.Sprintf("; HPA CPU calibration: %dm base, %dm before headroom, %d/%d aligned intervals; CPU-work delay budget %s, modeled max delay %.2fs at base / %.2fs at final request, mean fleet CPU reserved %.1fm / %.1fm", baseCPU, cpuPercentile.MilliValue(), len(replay.intervals), replay.eligible, replay.budget, original.maxDelay, final.maxDelay, original.averageReserved, final.averageReserved)
		if replay.extrapolated > 0 {
			explanation += fmt.Sprintf("; extrapolated CPU from partial replica samples in %d/%d intervals", replay.extrapolated, len(replay.intervals))
		}
		if replay.scaleOutTarget > 0 {
			explanation += fmt.Sprintf("; sole CPU scale-out target %dm", replay.scaleOutTarget)
		}
	}
	explanation += replay.describeEvidence(containerMetrics, policy, held)
	if forecastExplanation != "" {
		explanation += "; " + forecastExplanation
	}
	return &Recommendation{
		ValidUntil:           containerMetrics.ValidUntil,
		MinimumCPURequest:    cpuFloor,
		MinimumMemoryRequest: memoryFloor,
		CPU:                  cpuRecommendation,
		Memory:               memoryRecommendation,
		Explanation:          explanation,
	}, nil
}

// selectPercentile selects the appropriate percentile value based on configuration
func selectPercentile(resourceMetrics metrics.ResourceMetrics, percentile string) resource.Quantity {
	switch percentile {
	case "P50":
		return resourceMetrics.P50
	case "P80":
		return resourceMetrics.P80
	case "P99":
		return resourceMetrics.P99
	case "P95":
		return resourceMetrics.P95
	case "P100":
		return resourceMetrics.P100
	case "P90", "":
		return resourceMetrics.P90
	default:
		return resourceMetrics.P90
	}
}

// multiplyQuantity multiplies a resource quantity by a factor
func multiplyQuantity(q resource.Quantity, factor float64) resource.Quantity {
	// Recover the configured decimal before truncating fractional units.
	// Multiplying as float64 first can turn exactly 115m into 114m.
	n := q.Value()
	if q.Format == resource.DecimalSI {
		n = q.MilliValue()
	}
	ratio, ok := new(big.Rat).SetString(strconv.FormatFloat(factor, 'g', -1, 64))
	if !ok {
		return q.DeepCopy()
	}
	product := new(big.Int).Mul(big.NewInt(n), ratio.Num())
	product.Quo(product, ratio.Denom())
	result := product.Int64()
	if !product.IsInt64() {
		result = math.MaxInt64
	}
	if q.Format == resource.DecimalSI {
		return *resource.NewMilliQuantity(result, q.Format)
	}
	return *resource.NewQuantity(result, q.Format)
}

// clampToBounds ensures a value is within the specified min/max bounds
func clampToBounds(value resource.Quantity, bounds optipodv1alpha1.ResourceBound) resource.Quantity {
	// If value < min, return min
	if value.Cmp(bounds.Min) < 0 {
		return bounds.Min.DeepCopy()
	}
	// If value > max, return max
	if bounds.ExceedsMaximum(value) {
		return bounds.Max.DeepCopy()
	}
	// Otherwise return value
	return value.DeepCopy()
}

func (replay cpuReplay) guardReduction(h *metrics.HPAHistory, policy *optipodv1alpha1.OptimizationPolicy, cpuRecommendation, cpuFloor *resource.Quantity) (*resource.Quantity, bool, error) {
	held := false
	if h != nil && replay.lowConfidence(policy.Spec.MetricsConfig.MinCoveragePercent) {
		if h.CurrentRequestMilli <= 0 {
			return nil, false, fmt.Errorf("limited HPA coverage (%d/%d replica samples) without a current CPU baseline: %w", replay.observed, replay.expected, metrics.ErrNoData)
		}
		current := resource.NewMilliQuantity(h.CurrentRequestMilli, resource.DecimalSI)
		if policy.Spec.ResourceBounds.CPU.ExceedsMaximum(*current) {
			return nil, false, fmt.Errorf("limited HPA coverage cannot safely reduce CPU to policy maximum: %w", metrics.ErrNoData)
		}
		if cpuRecommendation.Cmp(*current) < 0 {
			*cpuRecommendation = current.DeepCopy()
			held = true
		}
		if cpuFloor.Cmp(*current) < 0 {
			cpuFloor = current
		}
	}

	return cpuFloor, held, nil
}

func (replay cpuReplay) describeEvidence(containerMetrics *metrics.ContainerMetrics, policy *optipodv1alpha1.OptimizationPolicy, held bool) string {
	explanation := ""
	limited := containerMetrics.HPAHistory != nil && replay.lowConfidence(policy.Spec.MetricsConfig.MinCoveragePercent)
	if containerMetrics.CPU.BurstPeak != nil {
		explanation += "; raw CPU burst peak " + containerMetrics.CPU.BurstPeak.String()
	}
	if containerMetrics.Memory.BurstPeak != nil {
		explanation += "; raw memory burst peak " + containerMetrics.Memory.BurstPeak.String()
	}
	if b := containerMetrics.Batch; b != nil {
		explanation += fmt.Sprintf("; measured executions %d/%d", b.Measured, b.Completed)
		if b.FailedPods > 0 {
			explanation += fmt.Sprintf("; excluded %d unsuccessful pods (observed peaks %dm CPU, %s memory)", b.FailedPods, b.FailedCPU, resource.NewQuantity(b.FailedMemory, resource.BinarySI))
		}
	}
	if containerMetrics.HPAHistory != nil {
		explanation += fmt.Sprintf("; replica coverage %d/%d, readiness caps %d, unknown readiness %d", replay.observed, replay.expected, replay.readinessCaps, replay.readinessGaps)
		if held {
			explanation += "; CPU decrease held at current request"
		}
		if containerMetrics.HPAHistory.Isolated {
			explanation += "; isolated work protected at busiest replica peak"
		}
	}
	for _, v := range []struct {
		name string
		data *metrics.ResourceMetrics
	}{{"cpu", &containerMetrics.CPU}, {"memory", &containerMetrics.Memory}} {
		if !policy.ControlsResource(v.name) {
			continue
		}
		if v.data.CoveragePercent > 0 {
			explanation += fmt.Sprintf("; %s coverage %.1f%% (%d samples)", v.name, v.data.CoveragePercent, v.data.Samples)
			if v.data.CoveragePercent < 90 {
				limited = true
			}
		} else {
			explanation += "; " + v.name + " coverage unknown"
			limited = true
		}
	}
	if b := containerMetrics.Batch; b != nil && (b.Measured < b.Completed || b.FailedPods > 0) {
		limited = true
	}
	if limited {
		return explanation + "; coverage confidence limited"
	}
	return explanation + "; coverage confidence normal"

}

func protectPeak(baseline, floor, peak *resource.Quantity) *resource.Quantity {
	if peak == nil || (floor != nil && floor.Cmp(*peak) >= 0) {
		return floor
	}
	q := peak.DeepCopy()
	if baseline.Cmp(q) < 0 {
		*baseline = q.DeepCopy()
	}
	return &q
}
