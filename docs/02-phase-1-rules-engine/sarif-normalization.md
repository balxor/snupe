# SARIF Normalization, Fingerprinting and Deduplication

SARIF 2.1.0 is the canonical ingestion format ([ADR-0002](../../adr/0002-sarif-as-canonical-format.md)).

## Required SARIF fields

| SARIF path | Use | Fallback if missing |
|------------|-----|---------------------|
| `runs[].tool.driver.name`, `.version` | Analyzer identity | Reject file |
| `results[].ruleId` | Rule mapping | Reject result |
| `results[].locations[0].physicalLocation.artifactLocation.uri` | File path | Reject result |
| `results[].locations[0].physicalLocation.region.startLine` | Line | Reject result |
| `results[].locations[0].physicalLocation.region.snippet.text` | Fingerprint input | Read from repo at scan commit |
| `results[].codeFlows` | Taint trace display | Optional |
| `results[].partialFingerprints` | Analyzer-provided fingerprint | Computed internally |

## Normalization steps

1. Strip workspace prefix from URIs (`/workspace/<job>/`), convert to POSIX relative paths.
2. Map `ruleId` to internal rule ID through `metadata/cwe-map.yaml` and analyzer-specific maps.
3. Map severity. Internal severity from rule metadata wins over analyzer level.

| Analyzer level | Default internal severity |
|----------------|---------------------------|
| `error` | high |
| `warning` | medium |
| `note` | low |
| `none` | info |

4. Attach CWE list and OWASP category.

## Fingerprint

A finding fingerprint must stay the same when unrelated lines are added above it, and when the file is moved. It must change when the vulnerable code changes.

```
location_fp = SHA256(
    internal_rule_id
  + "|" + normalized_snippet(region, context=±2 lines)
  + "|" + enclosing_symbol        # e.g. com.acme.UserDao#findById(String)
)
```

- `normalized_snippet`: whitespace collapsed, comments removed, string literals kept.
- `enclosing_symbol`: from tree-sitter parse of the file at scan commit. If unavailable, the file path is used instead, which makes the fingerprint sensitive to renames.

The file path is not part of the fingerprint when `enclosing_symbol` exists. Rename detection works because the symbol and snippet stay the same.

## Deduplication

Two results from different analyzers are the same finding when:

1. Same file and overlapping line range (at least 1 line), and
2. At least one shared CWE, and
3. Same enclosing symbol.

The merged finding keeps the highest severity and lists all analyzers in `sources`. Taint traces from both are stored.

## Lifecycle matching

| Condition | Result |
|-----------|--------|
| Fingerprint not in previous scans of the branch | `new` |
| Fingerprint present | update `last_seen_scan_id` |
| Fingerprint absent in a full scan, present before | state `fixed`, event logged |
| Fingerprint absent in a diff scan | no change (diff scans do not prove absence) |
| Finding `fixed` reappears | state `open`, event `reopened` |
