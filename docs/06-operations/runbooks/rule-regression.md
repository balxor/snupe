# Runbook: Rule Pack Regression

**Signal:** Finding volume jumps after a rule pack promotion, or analysts report a spike of false positives.

## Diagnose

```sql
SELECT rule_id, count(*) AS new_findings
FROM finding
WHERE first_seen_scan_id IN (
  SELECT id FROM scan WHERE rule_pack_version = '<new>' AND created_at > now() - interval '24 hours')
GROUP BY rule_id
ORDER BY new_findings DESC
LIMIT 20;
```

## Actions

1. Pin the `stable` channel back to the previous version:
   `sast-admin rulepack promote --channel stable --version <previous>`.
2. Rescans with the previous pack mark findings from the faulty rule as absent. They move to `fixed`; tag them `rule_regression` with
   `sast-admin findings tag --rule <rule-id> --since <timestamp> --tag rule_regression` so reports exclude them.
3. Open a fix in `sast-rules` with a regression test reproducing the false positives.
