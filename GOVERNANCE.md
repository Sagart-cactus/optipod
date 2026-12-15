# OptiPod Governance

OptiPod is an open-source project maintained in the open. This document describes how decisions are made and how the project is run.

## Project Scope

OptiPod is a Kubernetes operator focused on safe, explainable optimization of CPU/memory requests and limits for Kubernetes workloads, with GitOps-friendly apply semantics.

## Maintainer Model

OptiPod currently uses a **single-maintainer** model.

- **Project Lead / Maintainer**: Sagar Trivedi ([@Sagart-cactus](https://github.com/Sagart-cactus)), acting independently. See [CODEOWNERS](.github/CODEOWNERS) for review assignments.
- **Contributors**: Anyone who submits issues, discussions, documentation, or pull requests

## Decision Making

- The Maintainer makes final decisions to keep the project moving.
- When possible, decisions are made by consensus in public (issues/discussions/PR threads).
- Significant changes (APIs/CRDs, defaults, safety behavior, release process) should be proposed via an issue or discussion before implementation.

## Contribution Process

- Use GitHub issues for bugs, feature requests, and proposals.
- Use pull requests for changes; PRs should include tests and documentation updates as appropriate.
- See `CONTRIBUTING.md` for workflow details.

## Becoming a Maintainer

As the project grows, additional maintainers may be added.

Typical criteria:

- Sustained, high-quality contributions over time (code, reviews, docs, support)
- Demonstrated good judgment around safety, compatibility, and backwards-compatibility
- Willingness to help with triage and releases

Anyone may suggest a candidate, including themselves. After obtaining the
candidate's consent, the maintainer opens a public nomination with examples
of their work and proposed responsibilities. The candidate confirms their
availability and affiliation. Allow at least seven calendar days for feedback.
Record the decision and rationale in the same thread. Update the public
maintainer roster, this document, review assignments and access together.

## Review and conflicts

Disclose relevant conflicts on the proposal. Seek an independent review for
changes that directly benefit the decision maker or affect release security.
If there is disagreement, summarize the alternatives and trade-offs publicly
and invite further evidence. The project lead records the final decision and
may reopen it when new evidence emerges. Private security reports stay
confidential through coordinated disclosure.

## Releases and succession

The maintainer reviews test results and migration notes, authorizes the
release tag and verifies the published artifacts. Propose changes to this
process through a public pull request.

A maintainer may step down by proposing a handoff in a public issue. Confirm
the successor's acceptance, record the decision, transfer repository and
registry access, rotate credentials, and verify a release rehearsal before
retiring the former maintainer's access.

If the sole maintainer is unavailable, contributors may document contact
attempts and nominate a willing successor publicly. A nomination cannot grant
access. Pause privileged releases until the account owner or hosting provider
restores authorized administration. Document any remaining access gaps.

## Code of Conduct

All project participants must follow the CNCF Code of Conduct. See `CODE_OF_CONDUCT.md`.

