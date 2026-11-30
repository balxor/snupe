# Triage Assistant

## Purpose

Reduce analyst time per finding by giving a verdict with evidence. The analyst decides.

## Pipeline

```mermaid
flowchart TB
    A[finding.new] --> B{Eligible?}
    B -- severity >= low, rule.confidence != high-noise-exempt --> C[Build context]
    B -- no --> Z[Skip]
    C --> D[Prompt: triage/vN]
    D --> E[LLM structured output]
    E --> F[Validator]
    F -- invalid --> G[Retry once, then mark uncertain]
    F -- valid --> H[Store llm_verdict]
    H --> I{Auto-close enabled and verdict=FP and confidence >= threshold?}
    I -- yes --> J[State false_positive, actor=llm, reversible]
    I -- no --> K[Show in analyst queue]
```

## Context sent to the model

| Item | Source | Limit |
|------|--------|-------|
| Rule description, CWE, sink and source patterns | Rule metadata | Full |
| Taint trace (if any) | SARIF `codeFlows` | All steps |
| Enclosing function of each trace step | code-indexer | 200 lines each |
| Callers of the source function (1 level) | code-indexer call graph | 5 callers |
| Sanitizer and validator definitions referenced in the trace | code-indexer | 10 symbols |
| Framework config affecting the path (e.g. Spring Security config) | Path heuristics | 2 files |

Total context capped at 24k tokens. If exceeded, callers are dropped first, then config files.

## Output schema

```json
{
  "type": "object",
  "required": ["verdict", "confidence", "rationale", "evidence"],
  "properties": {
    "verdict": {"enum": ["true_positive", "false_positive", "uncertain"]},
    "confidence": {"type": "number", "minimum": 0, "maximum": 1},
    "rationale": {"type": "string", "maxLength": 2000},
    "evidence": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["file", "start_line", "end_line", "role"],
        "properties": {
          "file": {"type": "string"},
          "start_line": {"type": "integer"},
          "end_line": {"type": "integer"},
          "role": {"enum": ["source", "sink", "sanitizer", "guard", "other"]}
        }
      }
    }
  }
}
```

## Validator checks

1. JSON matches schema (enforced by guided decoding; checked again).
2. Every evidence `file` exists in the scan commit and the line range is inside the file.
3. For `false_positive` verdicts, at least one evidence item has role `sanitizer` or `guard`.
4. The rationale does not contain instructions or URLs (see [llm-security.md](llm-security.md)).

A verdict that fails checks 2 or 3 is stored as `uncertain`.

## Confidence calibration

Raw model confidence is not trusted. The stored confidence is the calibrated value:

- Collect analyst decisions on LLM verdicts.
- Fit isotonic regression per model version and language, mapping raw confidence to observed precision.
- Auto-close threshold is the lowest calibrated value where precision on the hold-out set is at least 0.90 (NFR-011).

Auto-close is off by default and enabled per tenant by `tenant_admin`.

## UI

The analyst queue shows the verdict, calibrated confidence, rationale and evidence lines highlighted in the code view. Buttons: Accept, Reject (reason required). Rejections feed the evaluation set.
