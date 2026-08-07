# Shared-root-cause map

## Selected causal bottleneck

The four selected problems share one missing executable representation: current pipelines can hold requirements, tests, control results, provenance, and recovery records, but do not necessarily compile a change-scoped claim into a complete obligation graph whose evidence states and final artifact subject are machine-enforced.

```mermaid
flowchart TD
    A["Change claims"] --> B["CEIR compiler"]
    B --> C["Typed obligation DAG"]
    C --> D["Constrained execution"]
    D --> E["Fail-closed evidence store"]
    E --> F["Exact packaged-artifact binding"]
    F --> G["Offline-verifiable capsule"]
    C --> P1["P-01: secure and valid checks"]
    C --> P2["P-02: total trace paths"]
    E --> P3["P-03: provenance plus behavior"]
    C --> P4["P-04: recovery transitions"]
```

The primitive is the entire CEIR compile-and-bind semantics, not the ZIP/capsule container. Evidence Pack already defines portable evidence packaging [S-028].

## Root-cause graph records

| Edge | Cause → effect | Evidence state | Load-bearing test | Falsifier |
|---|---|---|---|---|
| RC-01 | Aggregate CI status erases whether each intended obligation existed and executed → incomplete change claims can appear green. | Inspected fact for GitHub status semantics [S-063]; inference for cross-CI generalization. | T-EVID-002 and the P-01 frozen-corpus partition execute skipped-subcheck fixtures. | Baseline reliably rejects every missing/skipped subcheck without a typed obligation list. |
| RC-02 | Separately versioned identifiers/representations → dangling, stale, or semantically invalid trace paths. | Derivation from the distinct purposes of SACM, DOORS, Cucumber, SARIF, OSCAL, and attestations [S-042–S-046]. | T-GRAPH-001 and T-GRAPH-002 exercise all edge and version seed classes. | A current alternative enforces the same total path and artifact subject with no CEIR-equivalent representation. |
| RC-03 | Authentic provenance asserts process/origin, not all behavior → a valid attestation can coexist with unproved behavior. | Derivation from SLSA/GitHub definitions [S-024, S-029], narrowed by in-toto TestResult [S-027]. | T-BIND-001 and T-BIND-002 mutate packaged bytes and evidence subjects. | Provenance-only baseline detects all changes without importing the behavioral graph. |
| RC-04 | Recovery is modeled outside the release evidence graph → passing build can omit restore/rollback proof. | Inference supported by recovery guidance and incident lesson [S-054–S-056]. | T-REC-001 and T-REC-002 exercise interruption, corruption, migration and compensation seeds. | Ordinary release baseline already requires and binds equivalent recovery transitions in target repositories. |
| RC-05 | Positive outcomes dominate reports → missing, stale, skipped, negative, or contradictory evidence can be dropped. | Inspected fact for skipped/neutral merge status [S-063]; functional search inference elsewhere. | T-EVID-001, T-EVID-002 and T-EVID-003 enumerate all evidence states and contradiction pairs. | Any non-positive state is accepted as satisfying a critical obligation. |
| RC-06 | Tests run against source/intermediate state, then packaging changes subject bytes → tested subject and released subject diverge. | Derivation from provenance subject semantics and reproducible-build definition [S-024, S-040]. | T-BIND-002 runs packaged-artifact smoke and substitution cases. | Subject mismatch cannot be induced or is already universally prevented by existing packaging. |

## Problem-to-primitive trace

| Problem | CEIR construct | Enforcement | Predicted change when construct is removed |
|---|---|---|---|
| P-01 | `claim`, typed `obligation`, explicit `oracle`, exhaustive evidence state | Compiler rejects claims without providers; verifier accepts only fresh `pass` evidence from the declared oracle. | Missing/skipped/invalid-check seeds become indistinguishable from green aggregate; predicted detection loss ≥25 percentage points. |
| P-02 | Stable ASCII IDs, typed edges, versions, DAG constraints, coverage query | Compile-time totality, referential-integrity, acyclicity, edge-type, and stale-digest checks. | Broken and stale trace seeds pass; predicted detection loss ≥25 points. |
| P-03 | `subject_digest`, imported-result type restrictions, final pack binding, offline verifier | Imported provenance may satisfy only provenance obligations; final manifest and all core evidence resolve to the package subject. | Artifact-substitution/source-only seeds pass; predicted detection loss ≥25 points. |
| P-04 | `recovery_transition` with prestate/action/postcondition/compensation/budget | Runner executes transition in isolated fixture and stores both normal and fault-injected outcomes. | Recovery evidence becomes an optional command/log; predicted detection loss ≥25 points. |

## Ablation design

`assureweave ablate` is a test-only command and cannot issue a passing release capsule. It constructs four deliberately weakened comparison modes:

1. **CI-only:** execute commands and use aggregate exit status; omit typed claim coverage.
2. **link-only:** validate node references but do not execute obligations or preserve non-positive evidence.
3. **provenance-only:** validate subjects, digests, and imported provenance but omit behavioral and recovery obligations.
4. **unbound-evidence:** execute obligations but bind them to source-tree state rather than the final package digest.

On the frozen 160-invalid/80-valid corpus, the full primitive must detect all critical seeds and ≥95% of all seeds with ≤2% false rejection; each applicable ablation is expected to lose ≥25 percentage points in its target family, and at least three of the four problem families must show that loss. These are preregistered simulation targets, not results. If the loss is smaller, Gate B fails and selection reopens.

## Why the product is not a feature bundle

- The same parser, graph compiler, evidence-state lattice, digest subject, and offline verifier serve every problem.
- Security checks, trace checks, provenance imports, and recovery transitions cannot independently issue a release: all compile into the same graph and capsule.
- Removing artifact binding degrades P-01, P-03, and P-04; removing totality degrades all four; removing evidence-state preservation degrades P-01, P-02, and P-04.
- The adapters are not separate products. They only translate structured inputs into versioned CEIR evidence types and retain the originals.

## Rejected shared-root claims

| Proposed combination | Rejection reason |
|---|---|
| “All developer productivity problems” | Common audience only; no single causal primitive and mixed current productivity evidence [S-011–S-014]. |
| Accessibility + provenance + AI security | Marketing-level “trust” theme; their objective oracles and root causes differ. |
| Local-first + observability + schema migration | Architectural adjacency, but no demonstrated single bottleneck across three independently severe problems. |
| Dashboard for all assurance tools | Integration/visualization bundle; does not change causal structure. |
| LLM reviewer for code, docs, and controls | One probabilistic component, but not an objective shared oracle and not Claude-Code-closed for load-bearing claims. |

## Boundary of the causal claim

CEIR can establish that declared, machine-decidable obligations exist, ran under recorded conditions, produced preserved outcomes, and bind to an artifact. It cannot establish that stakeholders declared every morally, commercially, legally, or operationally important claim; that local fixtures model every production state; or that a passing artifact will never fail. Those are forbidden interpretations in reports and documentation.
