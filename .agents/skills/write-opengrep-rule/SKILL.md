---
name: write-opengrep-rule
description: Write or change an Opengrep pattern or taint rule with tests and metadata so it passes rule CI. Use for any change under rules/.
---

# Write an Opengrep rule

## Inputs
- Vulnerability class (CWE), language, framework, at least one vulnerable and one safe code example.

## Steps

1. Choose the rule ID `<lang>.<category>.<name>` and path `rules/opengrep/<lang>/<category>/<name>.yaml`.
2. Check `rules/frameworks/` for existing sources, sinks and sanitizers. Reuse them; do not redefine `@RequestParam` or `req.query` in a rule.
3. Decide the rule type:
   - Pattern rule when one code shape is dangerous on its own (weak hash, disabled TLS check).
   - Taint rule (`mode: taint`) when danger depends on where data comes from.
4. Write the test file `<name>.<ext>` next to the rule with at least:
   - 2 `// ruleid: <id>` cases (true positives)
   - 2 `// ok: <id>` cases, one of them using a sanitizer if the rule is taint mode
5. Write the rule. Required metadata:

   ```yaml
   metadata:
     cwe: [<int>]
     owasp: ["A0x:2021"]
     confidence: high|medium|low
     internal_severity: critical|high|medium|low|info
     references: ["<url to CWE or vendor doc>"]
   ```

6. Run `make rules-test`. All annotations must pass.
7. Run the regression corpus: `./scripts/rules-regression.sh <rule-id>`. If the rule adds more than 20 findings across the corpus, list a sample of 5 in the PR and request a second reviewer.
8. Do not copy rules or rule text from Semgrep-maintained rule repositories (licence). Write rules from CWE descriptions and the code examples.

## Output
- Rule file, test file, regression summary (findings added and removed).
