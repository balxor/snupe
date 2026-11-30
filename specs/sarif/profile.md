# SARIF Ingestion Profile

The ingestor accepts SARIF 2.1.0 (`$schema` `https://json.schemastore.org/sarif-2.1.0.json`) with the constraints below. Background: `docs/02-phase-1-rules-engine/sarif-normalization.md`.

## Required

| Path | Rule |
|------|------|
| `version` | `"2.1.0"` |
| `runs` | 1 or more |
| `runs[].tool.driver.name` | One of the analyzer names in `specs/sarif/maps/` (case-insensitive) |
| `runs[].tool.driver.version` | Present |
| `runs[].results[].ruleId` | Present and found in the analyzer map, or result is stored with `rule_id = <analyzer>.unmapped.<ruleId>` and severity `info` |
| `runs[].results[].locations[0].physicalLocation.artifactLocation.uri` | Relative path or `file://` URI inside the workspace |
| `runs[].results[].locations[0].physicalLocation.region.startLine` | Integer, 1 or more |

## Rejection rules

| Condition | Action |
|-----------|--------|
| File larger than 200 MB | Reject file, analyzer run `failed` |
| Schema validation error | Reject file |
| URI escapes workspace (`..`, absolute path outside `/workspace`) | Drop result, count in `sast_sarif_dropped_total{reason="path"}` |
| More than 100,000 results in one run | Keep first 100,000 by severity, mark scan `partial` |

## Examples

| Path | Purpose |
|------|---------|
| `examples/valid/opengrep.sarif` | Opengrep taint result with `codeFlows` |
| `examples/valid/gitleaks.sarif` | Secret result |
| `examples/invalid/path-traversal.sarif` | URI `../../etc/passwd` |
| `examples/invalid/missing-region.sarif` | No `region` |

Example files are added by task T-1.2.05.
