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

package v1alpha1

import (
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Annotation keys for workload recommendations
const (
	// AnnotationManaged indicates the workload is managed by OptiPod
	AnnotationManaged = "optipod.io/managed"

	// AnnotationPolicy indicates which policy manages this workload
	AnnotationPolicy = "optipod.io/policy"

	// AnnotationPolicyUID stores the unique identifier of the acting optimization policy
	AnnotationPolicyUID = "optipod.io/policy-uid"

	// AnnotationLastRecommendation is the timestamp of the last recommendation
	AnnotationLastRecommendation = "optipod.io/last-recommendation"

	// AnnotationLastApplied is the timestamp of the last applied change
	AnnotationLastApplied = "optipod.io/last-applied"

	// AnnotationRecommendationPrefix is the prefix for per-container recommendations
	// Format: optipod.io/recommendation.<container-name>.cpu
	//         optipod.io/recommendation.<container-name>.memory
	AnnotationRecommendationPrefix = "optipod.io/recommendation"

	// Webhook-specific annotations
	// AnnotationWebhookEnabled indicates the workload should be processed by webhook
	AnnotationWebhookEnabled = "optipod.io/webhook-enabled"

	// AnnotationStrategy indicates which strategy is used for this workload
	AnnotationStrategy = "optipod.io/strategy"

	// Resource recommendation annotations (per container)
	// Format: optipod.io/cpu-request.<container-name>
	//         optipod.io/memory-request.<container-name>
	//         optipod.io/cpu-limit.<container-name>
	//         optipod.io/memory-limit.<container-name>
	AnnotationCPURequestPrefix    = "optipod.io/cpu-request"
	AnnotationMemoryRequestPrefix = "optipod.io/memory-request"
	AnnotationCPULimitPrefix      = "optipod.io/cpu-limit"
	AnnotationMemoryLimitPrefix   = "optipod.io/memory-limit"
)

// PolicyMode defines the operational mode of the optimization policy
// +kubebuilder:validation:Enum=Auto;Recommend;Disabled
type PolicyMode string

const (
	// ModeAuto automatically applies resource recommendations to workloads
	ModeAuto PolicyMode = "Auto"
	// ModeRecommend computes recommendations but does not apply them
	ModeRecommend PolicyMode = "Recommend"
	// ModeDisabled stops processing workloads under this policy
	ModeDisabled PolicyMode = "Disabled"
)

// UpdateStrategyType defines how resource updates are applied
type UpdateStrategyType string

const (
	// StrategySSA uses Server-Side Apply for resource updates
	StrategySSA UpdateStrategyType = "ssa"
	// StrategyWebhook uses mutating webhooks for resource updates
	StrategyWebhook UpdateStrategyType = "webhook"
)

// RolloutStrategyType defines when resource changes take effect
type RolloutStrategyType string

const (
	// RolloutImmediate triggers rolling restart after applying annotations
	RolloutImmediate RolloutStrategyType = "immediate"
	// RolloutOnNextRestart only applies annotations without triggering restarts
	RolloutOnNextRestart RolloutStrategyType = "onNextRestart"
)

// OptimizationPolicySpec defines the desired state of OptimizationPolicy
type OptimizationPolicySpec struct {
	// WorkloadSettings configures activation and workload-specific rollout exceptions.
	// +optional
	WorkloadSettings *WorkloadSettings `json:"workloadSettings,omitempty"`
	// HorizontalScaling explicitly manages a native HPA for each selected scalable workload.
	// +optional
	HorizontalScaling *HorizontalScalingConfig `json:"horizontalScaling,omitempty"`
	// DaemonSetSizing opts into per-node admission sizing.
	// +optional
	DaemonSetSizing *DaemonSetSizing `json:"daemonSetSizing,omitempty"`
	// Batch configures completed-execution history.
	// +optional
	Batch *BatchConfig `json:"batch,omitempty"`
	// ResourcePolicy selects containers and resource dimensions to optimize.
	// +optional
	ResourcePolicy *ResourcePolicy `json:"resourcePolicy,omitempty"`
	// Mode defines the operational behavior of the policy
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=Auto;Recommend;Disabled
	Mode PolicyMode `json:"mode"`

	// Weight defines the priority of this policy when multiple policies match the same workload
	// Higher weight policies take precedence. Default weight is 100.
	// +kubebuilder:default=100
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=1000
	// +optional
	Weight *int32 `json:"weight,omitempty"`

	// Selector defines which workloads this policy applies to
	// +kubebuilder:validation:Required
	Selector WorkloadSelector `json:"selector"`

	// MetricsConfig defines how metrics are collected and processed
	// +kubebuilder:validation:Required
	MetricsConfig MetricsConfig `json:"metricsConfig"`

	// ResourceBounds defines min/max constraints for resource recommendations
	// +kubebuilder:validation:Required
	ResourceBounds ResourceBounds `json:"resourceBounds"`

	// UpdateStrategy defines how resource updates are applied
	// +kubebuilder:validation:Required
	UpdateStrategy UpdateStrategy `json:"updateStrategy"`

	// ReconciliationInterval defines how often the policy is evaluated
	// +kubebuilder:default="5m"
	// +optional
	ReconciliationInterval metav1.Duration `json:"reconciliationInterval,omitempty"`
}

// WorkloadSelector defines which workloads a policy applies to
type WorkloadSelector struct {
	// AnyOf requires at least one matching assignment rule when supplied.
	// +kubebuilder:validation:MinItems=1
	AnyOf []AssignmentRule `json:"anyOf,omitempty"`
	// NamespaceSelector selects namespaces by labels
	// +optional
	NamespaceSelector *metav1.LabelSelector `json:"namespaceSelector,omitempty"`

	// WorkloadSelector selects workloads by labels
	// +optional
	WorkloadSelector *metav1.LabelSelector `json:"workloadSelector,omitempty"`

	// Namespaces defines allow/deny lists for namespace filtering
	// +optional
	Namespaces *NamespaceFilter `json:"namespaces,omitempty"`

	// WorkloadTypes defines include/exclude filters for workload types
	// +optional
	WorkloadTypes *WorkloadTypeFilter `json:"workloadTypes,omitempty"`
}

// NamespaceFilter defines allow and deny lists for namespaces
type NamespaceFilter struct {
	// Allow is a list of namespaces to include
	// +optional
	Allow []string `json:"allow,omitempty"`

	// Deny is a list of namespaces to exclude (takes precedence over Allow)
	// +optional
	Deny []string `json:"deny,omitempty"`
}

// WorkloadTypeFilter defines include/exclude filters for workload types
type WorkloadTypeFilter struct {
	// Include specifies workload types to include (if empty, includes all)
	// +optional
	Include []WorkloadType `json:"include,omitempty"`

	// Exclude specifies workload types to exclude (takes precedence over Include)
	// +optional
	Exclude []WorkloadType `json:"exclude,omitempty"`
}

// WorkloadType represents supported Kubernetes workload types
// +kubebuilder:validation:Enum=Deployment;StatefulSet;DaemonSet;Job;CronJob;ReplicaSet;Rollout
type WorkloadType string

const (
	WorkloadTypeDeployment  WorkloadType = "Deployment"
	WorkloadTypeStatefulSet WorkloadType = "StatefulSet"
	WorkloadTypeDaemonSet   WorkloadType = "DaemonSet"
	WorkloadTypeReplicaSet  WorkloadType = "ReplicaSet"
	WorkloadTypeRollout     WorkloadType = "Rollout"
	WorkloadTypeJob         WorkloadType = "Job"
	WorkloadTypeCronJob     WorkloadType = "CronJob"
)

// MetricsConfig defines metrics collection and processing configuration
type MetricsConfig struct {
	// JVM configures heap-aware memory sizing from existing Prometheus gauges.
	// +optional
	JVM *JVMConfig `json:"jvm,omitempty"`
	// PredictiveCPU enables a bounded upward trend forecast.
	// +optional
	PredictiveCPU *PredictiveCPUConfig `json:"predictiveCPU,omitempty"`
	// StartupIgnore excludes each container's startup observations, including after restarts.
	// +optional
	StartupIgnore metav1.Duration `json:"startupIgnore,omitempty"`
	// MaxSampleAge is the maximum age of the latest observation; defaults to 5m.
	// +optional
	MaxSampleAge metav1.Duration `json:"maxSampleAge,omitempty"`
	// MinimumHistory requires this observed time span before a recommendation is eligible.
	// +optional
	MinimumHistory metav1.Duration `json:"minimumHistory,omitempty"`
	// MinCoveragePercent measures observed time buckets across eligible replica lifetimes.
	// It is a data completeness measure, not a statistical confidence interval.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	// +optional
	MinCoveragePercent int32 `json:"minCoveragePercent,omitempty"`
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100000
	// +optional
	MinSamples *int32 `json:"minSamples,omitempty"`
	// CPU overrides shared settings for CPU recommendations.
	// +optional
	CPU *ResourceMetricsConfig `json:"cpu,omitempty"`
	// Memory overrides shared settings for memory recommendations.
	// +optional
	Memory *ResourceMetricsConfig `json:"memory,omitempty"`
	// Provider specifies the metrics backend (e.g., "prometheus", "metrics-server")
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=prometheus;metrics-server;custom
	Provider string `json:"provider"`

	// MetricsServer configures metrics-server specific behavior.
	// +optional
	MetricsServer *MetricsServerConfig `json:"metricsServer,omitempty"`

	// RollingWindow defines the time period over which metrics are aggregated
	// +kubebuilder:default="24h"
	// +optional
	RollingWindow metav1.Duration `json:"rollingWindow,omitempty"`

	// Percentile defines which percentile to use for recommendations
	// +kubebuilder:validation:Enum=P50;P80;P90;P95;P99;P100
	// +kubebuilder:default="P90"
	// +optional
	Percentile string `json:"percentile,omitempty"`

	// SafetyFactor is a multiplier applied to the selected percentile
	// Must be >= 1.0. Defaults to 1.2 if not specified.
	// +kubebuilder:default=1.2
	// +optional
	SafetyFactor *float64 `json:"safetyFactor,omitempty"`
}

// ResourceMetricsConfig overrides individual shared metrics settings.
const ReplicaAggregationMeanPercentile = "MeanPercentile"

type ResourceMetricsConfig struct {
	// ReplicaAggregation defaults to pooling samples. MeanPercentile gives
	// each observed pod equal weight. P100 always uses the absolute peak.
	// +kubebuilder:validation:Enum=Pooled;MeanPercentile
	// +optional
	ReplicaAggregation string `json:"replicaAggregation,omitempty"`
	// Source overrides container usage with a scoped gauge in cores or bytes.
	// +optional
	Source *MetricSource `json:"source,omitempty"`
	// +kubebuilder:validation:Enum=P50;P80;P90;P95;P99;P100
	// +optional
	Percentile string `json:"percentile,omitempty"`
	// RollingWindow must be positive and no longer than 30 days.
	// +optional
	RollingWindow metav1.Duration `json:"rollingWindow,omitempty"`
	// SafetyFactor multiplies usage; 1.1 represents a ten percent margin.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	// +optional
	SafetyFactor *float64 `json:"safetyFactor,omitempty"`
}

// ResourceSettings resolves overrides without changing the policy's legacy defaults.
func (m MetricsConfig) ResourceSettings(cpu bool) ResourceMetricsConfig {
	factor := 1.2
	if m.SafetyFactor != nil {
		factor = *m.SafetyFactor
	}
	r := ResourceMetricsConfig{Percentile: m.Percentile, RollingWindow: m.RollingWindow, SafetyFactor: &factor}
	if r.Percentile == "" {
		r.Percentile = "P90"
	}
	if r.RollingWindow.Duration == 0 {
		r.RollingWindow.Duration = 24 * time.Hour
	}
	o := m.Memory
	if cpu {
		o = m.CPU
	}
	if o != nil {
		r.ReplicaAggregation = o.ReplicaAggregation
		r.Source = o.Source
		if o.Percentile != "" {
			r.Percentile = o.Percentile
		}
		if o.RollingWindow.Duration != 0 {
			r.RollingWindow = o.RollingWindow
		}
		if o.SafetyFactor != nil {
			r.SafetyFactor = o.SafetyFactor
		}
	}
	return r
}

// MetricsServerConfig configures how metrics-server is sampled/consumed.
type MetricsServerConfig struct {
	// MinSamplesRequired is the minimum number of cached samples required before OptiPod will
	// compute/apply recommendations when using metrics-server.
	// If not set, the operator-wide default is used.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100000
	// +optional
	MinSamplesRequired *int32 `json:"minSamplesRequired,omitempty"`
}

// ResourceBounds defines min/max constraints for CPU and memory
type ResourceBounds struct {
	// CPU defines CPU resource bounds
	// +kubebuilder:validation:Required
	CPU ResourceBound `json:"cpu"`

	// Memory defines memory resource bounds
	// +kubebuilder:validation:Required
	Memory ResourceBound `json:"memory"`
}

// ResourceBound defines min/max for a single resource type
type ResourceBound struct {
	// Min is the minimum allowed value
	// +kubebuilder:validation:Required
	Min resource.Quantity `json:"min"`

	// Max is required unless NoMaximum is set.
	// +optional
	Max resource.Quantity `json:"max,omitempty"`
	// NoMaximum explicitly removes the upper bound while retaining the minimum.
	// +optional
	NoMaximum bool `json:"noMaximum,omitempty"`
}

// ExceedsMaximum reports whether the configured upper bound would be crossed.
func (b ResourceBound) ExceedsMaximum(q resource.Quantity) bool {
	return !b.NoMaximum && q.Cmp(b.Max) > 0
}

// UpdateStrategy defines how resource updates are applied to workloads
type UpdateStrategy struct {
	// PreserveQoS blocks changes between Guaranteed, Burstable and BestEffort.
	// +optional
	PreserveQoS bool `json:"preserveQoS,omitempty"`
	// AllowFieldOwnershipTakeover explicitly permits SSA to take resource fields from other managers.
	// +optional
	AllowFieldOwnershipTakeover bool `json:"allowFieldOwnershipTakeover,omitempty"`
	// OOMRecovery configures bounded emergency memory increases.
	// +optional
	OOMRecovery *OOMRecoveryConfig `json:"oomRecovery,omitempty"`
	// Stability controls thresholds and the interval between resource changes.
	// +optional
	Stability *StabilityConfig `json:"stability,omitempty"`
	// RecommendationTTL bounds how long a stored admission plan remains valid.
	// +kubebuilder:default="15m"
	// +optional
	RecommendationTTL metav1.Duration `json:"recommendationTTL,omitempty"`
	// Strategy defines how resource updates are applied
	// +kubebuilder:validation:Enum=ssa;webhook
	// +kubebuilder:default="webhook"
	// +optional
	Strategy *string `json:"strategy,omitempty"`

	// RolloutStrategy defines when resource changes take effect (webhook strategy only)
	// +kubebuilder:validation:Enum=immediate;onNextRestart
	// +kubebuilder:default="onNextRestart"
	// +optional
	RolloutStrategy *string `json:"rolloutStrategy,omitempty"`

	// AllowInPlaceResize enables in-place pod resize when supported
	// +kubebuilder:default=true
	// +optional
	AllowInPlaceResize bool `json:"allowInPlaceResize"`

	// AllowRecreate enables pod recreation when in-place resize is not available
	// +kubebuilder:default=false
	// +optional
	AllowRecreate bool `json:"allowRecreate"`

	// UpdateRequestsOnly controls whether to update only requests or both requests and limits
	// +kubebuilder:default=true
	// +optional
	UpdateRequestsOnly bool `json:"updateRequestsOnly,omitempty"`

	// UseServerSideApply enables Server-Side Apply for field-level ownership
	// +kubebuilder:default=true
	// +optional
	UseServerSideApply *bool `json:"useServerSideApply,omitempty"`

	// LimitConfig defines how resource limits are calculated from recommendations
	// +optional
	LimitConfig *LimitConfig `json:"limitConfig,omitempty"`

	// AllowUnsafeMemoryDecrease explicitly permits full memory decreases.
	// Otherwise decreases are blocked unless gradualDecreaseConfig is enabled.
	// +kubebuilder:default=false
	// +optional
	AllowUnsafeMemoryDecrease *bool `json:"allowUnsafeMemoryDecrease,omitempty"`

	// GradualDecreaseConfig applies memory reductions in bounded, spaced steps.
	// +optional
	GradualDecreaseConfig *GradualDecreaseConfig `json:"gradualDecreaseConfig,omitempty"`
}

// LimitConfig defines how resource limits are calculated from recommendations
type LimitConfig struct {
	// CPUMode overrides updateRequestsOnly for CPU limits.
	// +kubebuilder:validation:Enum=Preserve;None;Multiplier
	// +optional
	CPUMode string `json:"cpuMode,omitempty"`
	// MemoryMode overrides updateRequestsOnly for memory limits.
	// Automatic uses max(existing limit, 1.5 * request, 128Mi).
	// +kubebuilder:validation:Enum=Preserve;None;Multiplier;Automatic
	// +optional
	MemoryMode string `json:"memoryMode,omitempty"`
	// CPULimitMultiplier is the multiplier applied to CPU recommendation to calculate limit
	// Default: 1.0 (limit equals recommendation)
	// Example: 1.5 means limit = recommendation * 1.5
	// +kubebuilder:default=1.0
	// +kubebuilder:validation:Minimum=1.0
	// +kubebuilder:validation:Maximum=10.0
	// +optional
	CPULimitMultiplier *float64 `json:"cpuLimitMultiplier,omitempty"`

	// MemoryLimitMultiplier is the multiplier applied to memory recommendation to calculate limit
	// Default: 1.1 (limit is 10% higher than recommendation)
	// Example: 1.2 means limit = recommendation * 1.2
	// +kubebuilder:default=1.1
	// +kubebuilder:validation:Minimum=1.0
	// +kubebuilder:validation:Maximum=10.0
	// +optional
	MemoryLimitMultiplier *float64 `json:"memoryLimitMultiplier,omitempty"`
}

// GradualDecreaseConfig defines parameters for gradual memory reduction
type GradualDecreaseConfig struct {
	// Enabled activates gradual decrease functionality
	// When true, large memory decreases are applied incrementally over multiple reconciliations
	// +kubebuilder:default=false
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// MemoryDecreasePercentage is the maximum percentage to decrease memory per reconciliation
	// Must be between 1 and 50. Default is 10 (10% per reconciliation).
	// +kubebuilder:default=10
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=50
	// +optional
	MemoryDecreasePercentage *int `json:"memoryDecreasePercentage,omitempty"`

	// MinimumDecreaseThreshold is the minimum decrease amount to trigger gradual reduction
	// Decreases smaller than this threshold are applied immediately.
	// Default is 100Mi.
	// +optional
	MinimumDecreaseThreshold *resource.Quantity `json:"minimumDecreaseThreshold,omitempty"`

	// MaximumTotalDecrease is the maximum total percentage decrease from original value
	// Must be between 1 and 90. Default is 70 (70% maximum total decrease).
	// This prevents excessive optimization that could destabilize workloads.
	// +kubebuilder:default=70
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=90
	// +optional
	MaximumTotalDecrease *int `json:"maximumTotalDecrease,omitempty"`
}

// OptimizationPolicyStatus defines the observed state of OptimizationPolicy.
type OptimizationPolicyStatus struct {
	// Conditions represent the current state of the OptimizationPolicy resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// WorkloadsDiscovered is the count of workloads matching this policy
	// +optional
	WorkloadsDiscovered int `json:"workloadsDiscovered,omitempty"`

	// WorkloadsProcessed is the count of workloads successfully processed
	// +optional
	WorkloadsProcessed int `json:"workloadsProcessed,omitempty"`

	// LastReconciliation is the timestamp of the last reconciliation
	// +optional
	LastReconciliation *metav1.Time `json:"lastReconciliation,omitempty"`

	// WorkloadsByType provides breakdown of workloads by type
	// +optional
	WorkloadsByType *WorkloadTypeStatus `json:"workloadsByType,omitempty"`
}

// WorkloadTypeStatus provides breakdown by workload type
type WorkloadTypeStatus struct {
	// +optional
	Jobs int `json:"jobs,omitempty"`
	// +optional
	CronJobs int `json:"cronJobs,omitempty"`
	// +optional
	ReplicaSets int `json:"replicaSets,omitempty"`
	// +optional
	Rollouts int `json:"rollouts,omitempty"`
	// Deployments is the count of Deployment workloads
	// +optional
	Deployments int `json:"deployments,omitempty"`

	// StatefulSets is the count of StatefulSet workloads
	// +optional
	StatefulSets int `json:"statefulSets,omitempty"`

	// DaemonSets is the count of DaemonSet workloads
	// +optional
	DaemonSets int `json:"daemonSets,omitempty"`
}

// WorkloadStatus represents the optimization status for a single workload
type WorkloadStatus struct {
	// Name is the workload name
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Namespace is the workload namespace
	// +kubebuilder:validation:Required
	Namespace string `json:"namespace"`

	// Kind is the workload kind (Deployment, StatefulSet, DaemonSet)
	// +kubebuilder:validation:Required
	Kind string `json:"kind"`

	// LastRecommendation is the timestamp of the last recommendation
	// +optional
	LastRecommendation *metav1.Time `json:"lastRecommendation,omitempty"`

	// LastApplied is the timestamp of the last applied change
	// +optional
	LastApplied *metav1.Time `json:"lastApplied,omitempty"`

	// Recommendations contains per-container resource recommendations
	// +optional
	Recommendations []ContainerRecommendation `json:"recommendations,omitempty"`

	// Status describes the current state (e.g., "Applied", "Skipped", "Error")
	// +optional
	Status string `json:"status,omitempty"`

	// Reason provides additional context for the status
	// +optional
	Reason string `json:"reason,omitempty"`

	// LastApplyMethod indicates the patch method used for the last update
	// +optional
	LastApplyMethod string `json:"lastApplyMethod,omitempty"`

	// FieldOwnership indicates if OptipPod owns resource fields via SSA
	// +optional
	FieldOwnership bool `json:"fieldOwnership,omitempty"`
}

// ContainerRecommendation represents resource recommendations for a single container
type ContainerRecommendation struct {
	// Emergency identifies an OOM recovery that bypasses routine cooldowns.
	// +optional
	Emergency bool `json:"emergency,omitempty"`
	// MinimumMemoryLimit preserves the safety floor while calculating limits.
	// +optional
	MinimumMemoryLimit *resource.Quantity `json:"minimumMemoryLimit,omitempty"`
	// ValidUntil is the latest safe application time given source freshness.
	// +optional
	ValidUntil *metav1.Time `json:"validUntil,omitempty"`
	// Container is the container name
	// +kubebuilder:validation:Required
	Container string `json:"container"`

	// CPU is the recommended CPU request
	// +optional
	CPU *resource.Quantity `json:"cpu,omitempty"`

	// Memory is the recommended memory request
	// +optional
	Memory *resource.Quantity `json:"memory,omitempty"`

	// RawCPU is the CPU request before checking the preserved limit.
	// +optional
	RawCPU *resource.Quantity `json:"rawCPU,omitempty"`

	// RawMemory is the computed request before a safety adjustment or preserved-limit cap.
	// +optional
	RawMemory *resource.Quantity `json:"rawMemory,omitempty"`

	// Explanation describes how the recommendation was computed
	// +optional
	Explanation string `json:"explanation,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=optpol
// +kubebuilder:printcolumn:name="Mode",type=string,JSONPath=`.spec.mode`
// +kubebuilder:printcolumn:name="Provider",type=string,JSONPath=`.spec.metricsConfig.provider`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// OptimizationPolicy is the Schema for the optimizationpolicies API
type OptimizationPolicy struct {
	workloadActivated    bool `json:"-"`
	policyWebhookEnabled bool `json:"-"`
	operatorOwnedAllowed bool `json:"-"`

	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of OptimizationPolicy
	// +required
	Spec OptimizationPolicySpec `json:"spec"`

	// status defines the observed state of OptimizationPolicy
	// +optional
	Status OptimizationPolicyStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// OptimizationPolicyList contains a list of OptimizationPolicy
type OptimizationPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []OptimizationPolicy `json:"items"`
}

// GetWeight returns the policy weight, defaulting to 100 if not specified
func (r *OptimizationPolicy) GetWeight() int32 {
	if r.Spec.Weight != nil {
		return *r.Spec.Weight
	}
	return 100 // Default weight
}

// InitializeWorkloadTypeStatus initializes the WorkloadsByType field if it's nil
func (r *OptimizationPolicy) InitializeWorkloadTypeStatus() {
	if r.Status.WorkloadsByType == nil {
		r.Status.WorkloadsByType = &WorkloadTypeStatus{}
	}
}

// UpdateWorkloadTypeCount updates the count for a specific workload type
func (r *OptimizationPolicy) UpdateWorkloadTypeCount(workloadType WorkloadType, count int) {
	r.InitializeWorkloadTypeStatus()

	switch workloadType {
	case WorkloadTypeDeployment:
		r.Status.WorkloadsByType.Deployments = count
	case WorkloadTypeRollout:
		r.Status.WorkloadsByType.Rollouts = count
	case WorkloadTypeReplicaSet:
		r.Status.WorkloadsByType.ReplicaSets = count
	case WorkloadTypeCronJob:
		r.Status.WorkloadsByType.CronJobs = count
	case WorkloadTypeJob:
		r.Status.WorkloadsByType.Jobs = count
	case WorkloadTypeStatefulSet:
		r.Status.WorkloadsByType.StatefulSets = count
	case WorkloadTypeDaemonSet:
		r.Status.WorkloadsByType.DaemonSets = count
	}
}

// IncrementWorkloadTypeCount increments the count for a specific workload type
func (r *OptimizationPolicy) IncrementWorkloadTypeCount(workloadType WorkloadType) {
	r.InitializeWorkloadTypeStatus()

	switch workloadType {
	case WorkloadTypeDeployment:
		r.Status.WorkloadsByType.Deployments++
	case WorkloadTypeRollout:
		r.Status.WorkloadsByType.Rollouts++
	case WorkloadTypeReplicaSet:
		r.Status.WorkloadsByType.ReplicaSets++
	case WorkloadTypeCronJob:
		r.Status.WorkloadsByType.CronJobs++
	case WorkloadTypeJob:
		r.Status.WorkloadsByType.Jobs++
	case WorkloadTypeStatefulSet:
		r.Status.WorkloadsByType.StatefulSets++
	case WorkloadTypeDaemonSet:
		r.Status.WorkloadsByType.DaemonSets++
	}
}

// GetWorkloadTypeCount returns the count for a specific workload type
func (r *OptimizationPolicy) GetWorkloadTypeCount(workloadType WorkloadType) int {
	if r.Status.WorkloadsByType == nil {
		return 0
	}

	switch workloadType {
	case WorkloadTypeDeployment:
		return r.Status.WorkloadsByType.Deployments
	case WorkloadTypeRollout:
		return r.Status.WorkloadsByType.Rollouts
	case WorkloadTypeReplicaSet:
		return r.Status.WorkloadsByType.ReplicaSets
	case WorkloadTypeCronJob:
		return r.Status.WorkloadsByType.CronJobs
	case WorkloadTypeJob:
		return r.Status.WorkloadsByType.Jobs
	case WorkloadTypeStatefulSet:
		return r.Status.WorkloadsByType.StatefulSets
	case WorkloadTypeDaemonSet:
		return r.Status.WorkloadsByType.DaemonSets
	default:
		return 0
	}
}

// GetTotalWorkloadsByType returns the total count of all workload types
func (r *OptimizationPolicy) GetTotalWorkloadsByType() int {
	if r.Status.WorkloadsByType == nil {
		return 0
	}

	return r.Status.WorkloadsByType.Deployments +
		r.Status.WorkloadsByType.StatefulSets +
		r.Status.WorkloadsByType.Jobs + r.Status.WorkloadsByType.CronJobs + r.Status.WorkloadsByType.ReplicaSets + r.Status.WorkloadsByType.Rollouts +
		r.Status.WorkloadsByType.DaemonSets
}

// GetStrategy returns the update strategy, defaulting to "webhook" if not specified
func (r *OptimizationPolicy) GetStrategy() UpdateStrategyType {
	if r.Spec.UpdateStrategy.Strategy != nil {
		return UpdateStrategyType(*r.Spec.UpdateStrategy.Strategy)
	}
	return StrategyWebhook // Default to webhook strategy
}

// GetRolloutStrategy returns the rollout strategy, defaulting to "onNextRestart" if not specified
func (r *OptimizationPolicy) GetRolloutStrategy() RolloutStrategyType {
	if r.Spec.UpdateStrategy.RolloutStrategy != nil {
		return RolloutStrategyType(*r.Spec.UpdateStrategy.RolloutStrategy)
	}
	return RolloutOnNextRestart // Default to onNextRestart
}

// IsWebhookStrategy returns true if the policy uses webhook strategy
func (r *OptimizationPolicy) IsWebhookStrategy() bool {
	return r.GetStrategy() == StrategyWebhook
}

// IsSSAStrategy returns true if the policy uses SSA strategy
func (r *OptimizationPolicy) IsSSAStrategy() bool {
	return r.GetStrategy() == StrategySSA
}

// IsImmediateRollout returns true if the policy uses immediate rollout strategy
func (r *OptimizationPolicy) IsImmediateRollout() bool {
	return r.GetRolloutStrategy() == RolloutImmediate
}

// ValidateCreate validates the OptimizationPolicy on creation
func (r *OptimizationPolicy) ValidateCreate() error {
	return r.validateOptimizationPolicy()
}

// ValidateUpdate validates the OptimizationPolicy on update
func (r *OptimizationPolicy) ValidateUpdate(old *OptimizationPolicy) error {
	return r.validateOptimizationPolicy()
}

// ValidateDelete validates the OptimizationPolicy on deletion
func (r *OptimizationPolicy) ValidateDelete() error {
	// No validation needed on delete
	return nil
}

// validateOptimizationPolicy performs validation of the OptimizationPolicy
func (r *OptimizationPolicy) validateOptimizationPolicy() error {
	if err := r.validateDaemonSetSizing(); err != nil {
		return err
	}
	if err := r.validateHorizontal(); err != nil {
		return err
	}
	if err := r.validateSources(); err != nil {
		return err
	}
	if err := r.validatePredictive(); err != nil {
		return err
	}
	if err := r.validateBatch(); err != nil {
		return err
	}
	if err := r.validateRecovery(); err != nil {
		return err
	}
	if err := r.validateStability(); err != nil {
		return err
	}
	if err := r.validateResourcePolicy(); err != nil {
		return err
	}
	// Validate required fields - mode
	if r.Spec.Mode == "" {
		return fmt.Errorf("mode is required and must be one of: Auto, Recommend, Disabled")
	}

	// Validate mode value
	if r.Spec.Mode != ModeAuto && r.Spec.Mode != ModeRecommend && r.Spec.Mode != ModeDisabled {
		return fmt.Errorf("invalid mode %q, must be one of: Auto, Recommend, Disabled", r.Spec.Mode)
	}

	// Validate selector - at least one selector must be specified
	if r.Spec.Selector.NamespaceSelector == nil &&
		r.Spec.Selector.WorkloadSelector == nil &&
		r.Spec.Selector.Namespaces == nil && len(r.Spec.Selector.AnyOf) == 0 {
		return fmt.Errorf("selector is required: specify namespaceSelector, workloadSelector, namespaces, or anyOf")
	}

	// Validate selector syntax if provided
	if r.Spec.Selector.NamespaceSelector != nil {
		if err := validateLabelSelector(r.Spec.Selector.NamespaceSelector, "namespaceSelector"); err != nil {
			return err
		}
	}

	if r.Spec.Selector.WorkloadSelector != nil {
		if err := validateLabelSelector(r.Spec.Selector.WorkloadSelector, "workloadSelector"); err != nil {
			return err
		}
	}

	// Validate workload types if provided
	if r.Spec.Selector.WorkloadTypes != nil {
		if err := validateWorkloadTypes(r.Spec.Selector.WorkloadTypes); err != nil {
			return err
		}
	}

	for i, rule := range r.Spec.Selector.AnyOf {
		if err := rule.validate(); err != nil {
			return fmt.Errorf("selector.anyOf[%d]: %w", i, err)
		}
	}
	// Validate metrics provider
	if r.Spec.MetricsConfig.Provider == "" {
		return fmt.Errorf("metricsConfig.provider is required")
	}

	// Validate CPU bounds
	if r.Spec.ResourceBounds.CPU.Min.Sign() <= 0 {
		return fmt.Errorf("resourceBounds.cpu.min is required and must be greater than zero")
	}

	if r.Spec.ResourceBounds.CPU.NoMaximum && !r.Spec.ResourceBounds.CPU.Max.IsZero() {
		return fmt.Errorf("cannot specify both max and noMaximum")
	}
	if !r.Spec.ResourceBounds.CPU.NoMaximum && r.Spec.ResourceBounds.CPU.Max.IsZero() {
		return fmt.Errorf("resourceBounds.cpu.max is required and must be greater than zero")
	}

	if !r.Spec.ResourceBounds.CPU.NoMaximum && r.Spec.ResourceBounds.CPU.Min.Cmp(r.Spec.ResourceBounds.CPU.Max) > 0 {
		return fmt.Errorf("CPU min (%s) must be less than or equal to max (%s)",
			r.Spec.ResourceBounds.CPU.Min.String(),
			r.Spec.ResourceBounds.CPU.Max.String())
	}

	// Validate memory bounds
	if r.Spec.ResourceBounds.Memory.Min.Sign() <= 0 {
		return fmt.Errorf("resourceBounds.memory.min is required and must be greater than zero")
	}

	if r.Spec.ResourceBounds.Memory.NoMaximum && !r.Spec.ResourceBounds.Memory.Max.IsZero() {
		return fmt.Errorf("cannot specify both max and noMaximum")
	}
	if !r.Spec.ResourceBounds.Memory.NoMaximum && r.Spec.ResourceBounds.Memory.Max.IsZero() {
		return fmt.Errorf("resourceBounds.memory.max is required and must be greater than zero")
	}

	if !r.Spec.ResourceBounds.Memory.NoMaximum && r.Spec.ResourceBounds.Memory.Min.Cmp(r.Spec.ResourceBounds.Memory.Max) > 0 {
		return fmt.Errorf("memory min (%s) must be less than or equal to max (%s)",
			r.Spec.ResourceBounds.Memory.Min.String(),
			r.Spec.ResourceBounds.Memory.Max.String())
	}

	// Validate safety factor
	for name, duration := range map[string]time.Duration{"startupIgnore": r.Spec.MetricsConfig.StartupIgnore.Duration, "maxSampleAge": r.Spec.MetricsConfig.MaxSampleAge.Duration, "minimumHistory": r.Spec.MetricsConfig.MinimumHistory.Duration} {
		if duration < 0 || duration > 30*24*time.Hour {
			return fmt.Errorf("metricsConfig.%s must be between zero and 720h", name)
		}
	}
	if r.Spec.MetricsConfig.MinCoveragePercent < 0 || r.Spec.MetricsConfig.MinCoveragePercent > 100 {
		return fmt.Errorf("minCoveragePercent must be between 0 and 100")
	}
	if r.Spec.MetricsConfig.MinSamples != nil && *r.Spec.MetricsConfig.MinSamples < 1 {
		return fmt.Errorf("minSamples must be positive")
	}
	if r.Spec.MetricsConfig.SafetyFactor != nil && *r.Spec.MetricsConfig.SafetyFactor < 1.0 {
		return fmt.Errorf("safety factor must be at least 1.0, got %f", *r.Spec.MetricsConfig.SafetyFactor)
	}
	for _, cpu := range []bool{true, false} {
		s := r.Spec.MetricsConfig.ResourceSettings(cpu)
		if s.ReplicaAggregation != "" && s.ReplicaAggregation != "Pooled" && s.ReplicaAggregation != ReplicaAggregationMeanPercentile {
			return fmt.Errorf("invalid replica aggregation %q", s.ReplicaAggregation)
		}
		switch s.Percentile {
		case "P50", "P80", "P90", "P95", "P99", "P100":
		default:
			return fmt.Errorf("invalid resource percentile %q", s.Percentile)
		}
		if s.RollingWindow.Duration <= 0 || s.RollingWindow.Duration > 30*24*time.Hour {
			return fmt.Errorf("resource rollingWindow must be positive and at most 720h")
		}
		if *s.SafetyFactor < 1 || *s.SafetyFactor > 10 {
			return fmt.Errorf("resource safety factor must be between 1 and 10")
		}
	}
	// Validate metrics-server config if provided
	if r.Spec.MetricsConfig.MetricsServer != nil && r.Spec.MetricsConfig.MetricsServer.MinSamplesRequired != nil {
		if *r.Spec.MetricsConfig.MetricsServer.MinSamplesRequired < 1 {
			return fmt.Errorf("metricsConfig.metricsServer.minSamplesRequired must be >= 1")
		}
	}

	// Validate weight
	if r.Spec.Weight != nil && (*r.Spec.Weight < 1 || *r.Spec.Weight > 1000) {
		return fmt.Errorf("weight must be between 1 and 1000, got %d", *r.Spec.Weight)
	}

	// Validate gradual decrease config if provided
	if r.Spec.UpdateStrategy.GradualDecreaseConfig != nil {
		if err := validateGradualDecreaseConfig(r.Spec.UpdateStrategy.GradualDecreaseConfig); err != nil {
			return err
		}
	}

	// Validate strategy field
	if ttl := r.Spec.UpdateStrategy.RecommendationTTL.Duration; ttl < 0 || ttl > 24*time.Hour {
		return fmt.Errorf("recommendationTTL must be between zero (default) and 24h")
	}
	if r.Spec.UpdateStrategy.Strategy != nil {
		strategy := *r.Spec.UpdateStrategy.Strategy
		if strategy != string(StrategySSA) && strategy != string(StrategyWebhook) {
			return fmt.Errorf("invalid strategy %q, must be one of: ssa, webhook", strategy)
		}
	}

	// Validate rollout strategy field
	if r.Spec.UpdateStrategy.RolloutStrategy != nil {
		rolloutStrategy := *r.Spec.UpdateStrategy.RolloutStrategy
		if rolloutStrategy != string(RolloutImmediate) && rolloutStrategy != string(RolloutOnNextRestart) {
			return fmt.Errorf("invalid rolloutStrategy %q, must be one of: immediate, onNextRestart", rolloutStrategy)
		}
	}

	return nil
}

// validateLabelSelector validates a label selector's syntax
func validateLabelSelector(selector *metav1.LabelSelector, fieldName string) error {
	if selector == nil {
		return nil
	}

	// Validate match expressions if present
	for i, expr := range selector.MatchExpressions {
		if expr.Key == "" {
			return fmt.Errorf("%s.matchExpressions[%d]: key is required", fieldName, i)
		}

		// Validate operator
		validOperators := map[string]bool{
			"In":           true,
			"NotIn":        true,
			"Exists":       true,
			"DoesNotExist": true,
		}

		if !validOperators[string(expr.Operator)] {
			return fmt.Errorf("%s.matchExpressions[%d]: invalid operator %q, must be one of: In, NotIn, Exists, DoesNotExist",
				fieldName, i, expr.Operator)
		}

		// Validate values for In/NotIn operators
		if (expr.Operator == "In" || expr.Operator == "NotIn") && len(expr.Values) == 0 {
			return fmt.Errorf("%s.matchExpressions[%d]: values are required for operator %q",
				fieldName, i, expr.Operator)
		}

		// Validate no values for Exists/DoesNotExist operators
		if (expr.Operator == "Exists" || expr.Operator == "DoesNotExist") && len(expr.Values) > 0 {
			return fmt.Errorf("%s.matchExpressions[%d]: values must not be specified for operator %q",
				fieldName, i, expr.Operator)
		}
	}

	return nil
}

// validateWorkloadTypes validates workload type filters
func validateWorkloadTypes(filter *WorkloadTypeFilter) error {
	if filter == nil {
		return nil
	}

	// Validate include list
	for i, workloadType := range filter.Include {
		if err := validateWorkloadType(workloadType, fmt.Sprintf("workloadTypes.include[%d]", i)); err != nil {
			return err
		}
	}

	// Validate exclude list
	for i, workloadType := range filter.Exclude {
		if err := validateWorkloadType(workloadType, fmt.Sprintf("workloadTypes.exclude[%d]", i)); err != nil {
			return err
		}
	}

	return nil
}

// validateWorkloadType validates a single workload type value
func validateWorkloadType(workloadType WorkloadType, fieldName string) error {
	validTypes := map[WorkloadType]bool{
		WorkloadTypeDeployment:  true,
		WorkloadTypeStatefulSet: true,
		WorkloadTypeDaemonSet:   true,
		WorkloadTypeReplicaSet:  true,
		WorkloadTypeRollout:     true,
		WorkloadTypeJob:         true,
		WorkloadTypeCronJob:     true,
	}

	if !validTypes[workloadType] {
		return fmt.Errorf("invalid workload type %q in %s, must be one of: Deployment, StatefulSet, DaemonSet", workloadType, fieldName)
	}

	return nil
}

// WorkloadTypeSet represents a set of workload types for efficient operations
type WorkloadTypeSet map[WorkloadType]struct{}

// NewWorkloadTypeSet creates a new WorkloadTypeSet with the given workload types
func NewWorkloadTypeSet(types ...WorkloadType) WorkloadTypeSet {
	set := make(WorkloadTypeSet)
	for _, t := range types {
		set[t] = struct{}{}
	}
	return set
}

// Contains checks if the set contains the given workload type
func (s WorkloadTypeSet) Contains(workloadType WorkloadType) bool {
	_, exists := s[workloadType]
	return exists
}

// Add adds a workload type to the set
func (s WorkloadTypeSet) Add(workloadType WorkloadType) {
	s[workloadType] = struct{}{}
}

// Remove removes a workload type from the set
func (s WorkloadTypeSet) Remove(workloadType WorkloadType) {
	delete(s, workloadType)
}

// ToSlice returns the workload types as a slice
func (s WorkloadTypeSet) ToSlice() []WorkloadType {
	types := make([]WorkloadType, 0, len(s))
	for t := range s {
		types = append(types, t)
	}
	return types
}

// IsEmpty returns true if the set is empty
func (s WorkloadTypeSet) IsEmpty() bool {
	return len(s) == 0
}

// Size returns the number of workload types in the set
func (s WorkloadTypeSet) Size() int {
	return len(s)
}

// GetActiveWorkloadTypes determines which workload types are active based on include/exclude filters
func GetActiveWorkloadTypes(filter *WorkloadTypeFilter) WorkloadTypeSet {
	allTypes := NewWorkloadTypeSet(WorkloadTypeDeployment, WorkloadTypeStatefulSet, WorkloadTypeDaemonSet)

	if filter == nil {
		return allTypes // No filter = all types active (backward compatibility)
	}

	var activeTypes WorkloadTypeSet

	// Start with include list (or all types if include is empty)
	if len(filter.Include) > 0 {
		activeTypes = NewWorkloadTypeSet(filter.Include...)
	} else {
		activeTypes = allTypes
	}

	// Apply exclude list (takes precedence)
	for _, excludeType := range filter.Exclude {
		activeTypes.Remove(excludeType)
	}

	return activeTypes
}

// validateGradualDecreaseConfig validates gradual decrease configuration
func validateGradualDecreaseConfig(config *GradualDecreaseConfig) error {
	if config == nil {
		return nil
	}

	// Validate memory decrease percentage
	if config.MemoryDecreasePercentage != nil {
		percentage := *config.MemoryDecreasePercentage
		if percentage < 1 || percentage > 50 {
			return fmt.Errorf("gradualDecreaseConfig.memoryDecreasePercentage must be between 1 and 50, got %d", percentage)
		}
	}

	// Validate maximum total decrease
	if config.MaximumTotalDecrease != nil {
		maxDecrease := *config.MaximumTotalDecrease
		if maxDecrease < 1 || maxDecrease > 90 {
			return fmt.Errorf("gradualDecreaseConfig.maximumTotalDecrease must be between 1 and 90, got %d", maxDecrease)
		}
	}

	// Validate minimum decrease threshold
	if config.MinimumDecreaseThreshold != nil {
		if config.MinimumDecreaseThreshold.IsZero() || config.MinimumDecreaseThreshold.Sign() < 0 {
			return fmt.Errorf("gradualDecreaseConfig.minimumDecreaseThreshold must be positive")
		}
	}

	return nil
}
