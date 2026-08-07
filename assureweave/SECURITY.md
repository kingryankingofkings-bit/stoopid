# Security policy

## Reporting a vulnerability

This repository has no published security contact address yet. Inventing one
would be worse than having none — a report sent to an unmonitored address is
a report that was never received.

**Until a maintainer publishes a monitored contact:** open an issue in this
repository's tracker using the label `security`, and include only what is
needed to reproduce. Do not include credentials, customer data, or exploit
payloads targeting third parties.

When a maintainer publishes a real, monitored contact, it replaces this
section. The package audit gate fails the build if a placeholder address
appears in the documentation.

## What to include

- Product version (`assureweave version --json`).
- The exact command and its exit code.
- The `diagnostic_id` from the JSON error object, if any.
- A minimal contract or capsule that reproduces the behavior.
- What you expected instead, and why.

## Scope

In scope:

- Escaping the declared execution constraints (network, filesystem,
  privileges, resource limits) from a project command.
- Causing a non-passing evidence state to be reported as passing.
- Causing a capsule to verify against artifact bytes it does not describe.
- Reading or writing outside the declared project and state roots.
- Leaking a redacted or classified value into a report, capsule, or log.
- Promoting an ablation result into release evidence.

Out of scope (documented behavior, not vulnerabilities):

- A contract that declares a vacuous oracle passing as declared. AssureWeave
  proves the declared oracle passed; contract review is a human
  responsibility.
- The container engine or host kernel being compromised. They are trusted
  computing base components; see [docs/threat-model.md](docs/threat-model.md).
- Deletion not being secure erasure. See
  [docs/privacy.md](docs/privacy.md#deletion-is-not-erasure).

## Response targets

See [docs/support-policy.md](docs/support-policy.md#security-response-targets).
These are targets, not guarantees.

## Handling

Confirmed findings get a failing regression test before any code change, so
the defect cannot recur silently. Affected released artifacts and their
checksums are withdrawn, and no new release ships with an unresolved high or
critical finding.
