# OptiPod roadmap

The [v1.6.4 release](https://github.com/Sagart-cactus/optipod/releases/tag/v1.6.4)
is the baseline for this roadmap. The priorities below are proposals. A
release is available when it appears in the [release history](https://github.com/Sagart-cactus/optipod/releases).

## What works today

- Select workloads by namespace and label. Review recommendations based on
  Metrics Server or Prometheus before opting into automatic changes.
  See [reviewing recommendations](docs/guides/reviewing-recs.md).
- Bound changes with resource limits, cooldowns, memory reduction controls
  and OOM recovery. See the [safety model](docs/concepts/safety-model.md).
- Choose how changes take effect with [update strategies](docs/concepts/update-strategies.md)
  and [GitOps integration](docs/guides/gitops-integration.md).
- Evaluate the [persistent multi-cluster console](docs/persistent-console.yaml)
  and its [validation scenarios](docs/persistent-console-validation.yaml).

## Next priorities

| Work | Evidence needed to close |
| --- | --- |
| Preserve the upgrade path | Test a previous agent against a new console and the reverse. Replay queued data across a restart and verify delivery, deduplication and health. |
| Validate safe rollout | Publish reproducible results for Recommend, opt-in Auto, field ownership conflicts, OOM recovery, HPA coexistence and rollback on supported Kubernetes versions. |
| Make releases auditable | Verify checksums, signing identities, per-platform software bills of materials, dependency licenses and notices against the actual images and chart archives. |
| Document security boundaries | Review the webhook, RBAC, console authentication and agent enrollment in a public threat model. Exercise the private reporting path using synthetic data. |
| Grow the reviewer pool | Document a release rehearsal, invite independent reviews and record maintainer nominations in public. |

## Product backlog

Carry forward these questions from the [earlier roadmap](https://github.com/Sagart-cactus/optipod/blob/v1.6.4/ROADMAP.md)
without assigning release dates.

- How should per-policy metrics provider choices interact with global settings,
  failover and resource usage?
- Which configuration changes can be reloaded safely, and how should invalid
  settings be reported and rolled back?
- How do reconciliation latency, memory use and metric cardinality scale to
  1,000 workloads?
- What evidence helps reviewers assess recommendation confidence, audit
  changes across clusters and diagnose GitOps conflicts?

## Community feedback

Open a [GitHub issue](https://github.com/Sagart-cactus/optipod/issues/new)
to propose a change. Include a use case, constraints and an observable success
criterion. See [governance](GOVERNANCE.md) for decisions and
[contributing](CONTRIBUTING.md) for the development workflow.

We welcome deployment reports that describe the Kubernetes version, metrics
provider, policy mode, evaluation period and measured effects on requests
and workload health. Remove sensitive data. We will seek permission before
naming an adopter or publishing their results.

## Scope

OptiPod focuses on workload CPU and memory settings. It can configure a
[native HPA](internal/horizontal/managed.go) with explicit opt-in. Kubernetes
performs replica scaling. Node provisioning, billing and cost allocation
remain outside the project scope.
Changes to safety defaults or CRD compatibility require a public proposal
with migration and rollback guidance.
