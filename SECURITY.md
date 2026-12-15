# OptiPod security policy

## Supported versions

| Version | Security support |
| --- | --- |
| Current stable OptiPod release | Supported. Fixes ship in a new stable release. |
| Earlier stable releases | Upgrade to the current stable release. Backports have no standing commitment. |
| Prereleases and development snapshots | Reports welcome. Fixes are delivered through development and the next applicable release. |

Find the current stable version on the [releases page](https://github.com/Sagart-cactus/optipod/releases/latest).
Reports are welcome for any version, especially when an older issue may still
affect a supported component. Include the operator, agent, console, CLI, or
chart version relevant to your installation.

## Report a vulnerability privately

Keep vulnerability details private. If the repository's Security tab does
not show a reporting form, open a [public issue](https://github.com/Sagart-cactus/optipod/issues/new)
with only the words "Please provide a private security contact". Wait for a
private channel before sharing details. The project lead listed in
[MAINTAINERS.md](MAINTAINERS.md) is the initial response contact.

When GitHub private reporting is enabled, use
[Report a vulnerability](https://github.com/Sagart-cactus/optipod/security/advisories/new)
to contact the maintainer directly.

Include the affected component and version, deployment method, relevant
configuration, observed behavior, security impact, and the conditions under
which you observed it. Redact credentials, tokens, customer data, and
identifying cluster details.

## Response and coordinated disclosure

All intervals below use calendar days. These are targets for a volunteer project. The response clock starts when the
private report reaches the project.

| Milestone | Response target |
| --- | --- |
| Initial human response | Aim to acknowledge within 3 days. Escalate unanswered reports after 14 days by requesting a private contact in a public issue without sharing details. |
| Initial assessment | Within 7 days of receipt, share the preliminary severity and affected scope, or explain what information is still needed. |
| Progress updates | While the report is open, update the reporter at least every 7 days, including when the investigation is still in progress. |
| Critical issues | Prioritize immediately on identification. Share available mitigations privately and work toward the earliest safe patch release. |
| Publicly known issues of medium, high, or critical severity | Release a patch within 60 days of first public knowledge. Track this date separately from the private report date. |

The maintainer coordinates investigation and patch testing privately with the
reporter and the people needed to resolve the issue. Agree on a disclosure date
with the reporter, normally when the fixed release is available. If the issue
is already public or users need to act sooner, coordinate an earlier notice
with the best available mitigation and a date for the next update.

Publish the affected and fixed versions, impact, mitigations, and upgrade
instructions in a [GitHub security advisory](https://github.com/Sagart-cactus/optipod/security/advisories)
and link it from the release notes. Credit the reporter with their permission.
