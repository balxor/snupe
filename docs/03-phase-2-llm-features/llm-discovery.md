# LLM-Assisted Discovery: Taint Specification Inference

## Problem

Phase 1 taint rules know sources and sinks of common frameworks. They miss project-specific ones: internal HTTP wrappers, custom ORM helpers, in-house sanitizers. Missing specifications cause false negatives; missing sanitizers cause false positives.

## Approach

Follows the IRIS pattern: the LLM labels API methods as source, sink, sanitizer or none; the deterministic engine runs the dataflow analysis with those labels.

```mermaid
flowchart LR
    A[Extract candidate APIs<br/>external calls, public methods,<br/>annotations] --> B[Batch to LLM<br/>label: source/sink/sanitizer/none]
    B --> C[Generate Opengrep / Joern spec]
    C --> D[Run on project]
    D --> E[New findings tagged inferred]
    E --> F[Rule author review]
    F -->|approve| G[Project-level framework file]
    F -->|reject| H[Negative example store]
```

## Candidate extraction

| Candidate type | Extraction method |
|----------------|-------------------|
| Third-party API methods called by project | Opengrep/Joern call site query, resolved against dependency list |
| Internal methods wrapping I/O | Methods whose body calls a known sink or source |
| Methods with validation-like names or annotations | Name and annotation heuristics (`validate*`, `sanitize*`, `@Valid`) |

Only methods not already covered by `frameworks/*.yaml` are sent.

## Output

```yaml
# generated: spec-inference/v2, model coder-large@sha256:..., reviewed: pending
sources:
  - pattern: com.acme.web.RequestUtil.param(...)
sinks:
  - pattern: com.acme.db.QueryRunner.raw($Q)
    focus: $Q
    cwe: 89
sanitizers:
  - pattern: com.acme.security.Html.clean(...)
```

Findings that depend on unreviewed specs are labelled `inferred` and excluded from quality gates until a rule author approves the spec.

## Schedule

Runs on project onboarding and weekly afterwards, or when dependency manifests change.
