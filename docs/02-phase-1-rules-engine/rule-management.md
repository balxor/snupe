# Rule Management

## Rule repository layout

```
sast-rules/
├── opengrep/
│   ├── java/
│   │   ├── sqli/
│   │   │   ├── jdbc-string-concat.yaml
│   │   │   ├── jdbc-string-concat.java        # test cases
│   │   └── ...
│   ├── python/
│   └── ...
├── joern/queries/
├── frameworks/                                 # source/sink/sanitizer libraries
│   ├── spring.yaml
│   ├── express.yaml
│   └── laravel.yaml
├── packs/
│   ├── default.yaml
│   ├── pii.yaml
│   └── owasp-top10.yaml
├── metadata/cwe-map.yaml
└── .gitlab-ci.yml
```

## Rule types

### Pattern rule

```yaml
rules:
  - id: java.crypto.weak-hash-md5
    languages: [java]
    severity: WARNING
    message: MD5 is not collision resistant. Use SHA-256 or later.
    pattern: MessageDigest.getInstance("MD5")
    metadata:
      cwe: [328]
      owasp: ["A02:2021"]
      confidence: high
      internal_severity: medium
```

### Behaviour (taint) rule

```yaml
rules:
  - id: java.sqli.jdbc-string-concat
    languages: [java]
    severity: ERROR
    mode: taint
    message: User input reaches a JDBC query through string concatenation.
    pattern-sources:
      - pattern: (HttpServletRequest $R).getParameter(...)
      - patterns:
          - pattern: $X
          - pattern-inside: |
              @RequestParam $T $X
    pattern-sanitizers:
      - pattern: Integer.parseInt(...)
    pattern-sinks:
      - pattern: (java.sql.Statement $S).executeQuery($Q)
        focus-metavariable: $Q
    metadata:
      cwe: [89]
      owasp: ["A03:2021"]
      confidence: high
      internal_severity: high
```

Framework-specific sources and sinks live in `frameworks/` and are composed into taint rules at bundle build time. This keeps one definition of `@RequestParam` for all Spring rules.

## Rule test format

Each rule has a test file with annotations:

```java
// ruleid: java.sqli.jdbc-string-concat
stmt.executeQuery("SELECT * FROM users WHERE id=" + request.getParameter("id"));

// ok: java.sqli.jdbc-string-concat
stmt.executeQuery("SELECT * FROM users WHERE id=" + Integer.parseInt(request.getParameter("id")));
```

`opengrep test opengrep/` MUST pass with zero failures before merge.

## Rule CI pipeline

```mermaid
flowchart LR
    A[MR to sast-rules] --> B[YAML lint + schema check]
    B --> C[opengrep test]
    C --> D[Metadata check<br/>cwe, owasp, severity present]
    D --> E[Regression corpus scan<br/>50 reference repos]
    E --> F{FP delta within limit?}
    F -- yes --> G[Merge]
    F -- no --> H[Block, report diff]
    G --> I[Build bundle, sign with cosign]
    I --> J[Publish to rule-registry as vX.Y.Z]
```

The regression corpus scan compares findings against the previous release. A rule change that adds more than 20 new findings across the corpus requires review by a second rule author.

## Versioning and rollout

- Semantic versioning: patch for fixes to existing rules, minor for new rules, major for removal or severity model changes.
- Each project pins a pack channel: `stable` (default) or `canary`.
- New minor versions go to `canary` for 7 days, then promote to `stable` if the FP rate on canary projects does not rise by more than 5%.
- Every scan stores the bundle digest, so findings can be reproduced.

## Rule quality metrics

Tracked per rule from analyst triage data:

| Metric | Definition | Action threshold |
|--------|------------|------------------|
| Precision | `confirmed / (confirmed + false_positive)` over last 90 days | Below 0.5 with at least 20 triaged: rule review ticket |
| Volume | Findings per 100k LOC | Above 10: review for noise |
| Suppression rate | Suppressed / total | Above 40%: review |
