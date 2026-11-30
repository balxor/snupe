# Analyzer Stack

## Selection criteria

An analyzer is accepted only if:

1. Its licence allows use inside a hosted, multi-tenant service operated for third parties.
2. It produces SARIF 2.1.0, or its JSON output can be converted without loss of location data.
3. It had a release in the last 12 months.
4. It runs headless in a container without network access after the clone step.

## Accepted analyzers

| Analyzer | Licence | Role | Languages | Output |
|----------|---------|------|-----------|--------|
| Opengrep | LGPL-2.1 | Primary engine: pattern and taint rules | 30+ languages | SARIF |
| Joern | Apache-2.0 `[VERIFY]` | Deep inter-procedural dataflow for `critical` projects | Java, C/C++, JS/TS, Python, Go, PHP, Kotlin | JSON, converted to SARIF |
| Gitleaks | MIT `[VERIFY]` | Secret detection, including git history on full scans | Language-agnostic | SARIF |
| Trivy | Apache-2.0 `[VERIFY]` | Dependency CVEs, SBOM (CycloneDX), IaC misconfiguration | Package manifests, Dockerfile, Terraform, Kubernetes YAML | SARIF, CycloneDX |
| Gosec | Apache-2.0 `[VERIFY]` | Go-specific checks | Go | SARIF |
| Bandit | Apache-2.0 `[VERIFY]` | Python AST checks | Python | SARIF (via formatter) |
| SpotBugs + FindSecBugs | LGPL-2.1 `[VERIFY]` | Bytecode checks for compiled Java | Java, Kotlin (JVM bytecode) | SARIF |

## Rejected analyzers

| Analyzer | Reason |
|----------|--------|
| CodeQL | Licence prohibits use on private code without GitHub Advanced Security and prohibits hosted use. See [ADR-0003](../../adr/0003-exclude-codeql-and-sonar-analyzers.md). |
| SonarQube Community Build analyzers | SSALv1 since December 2024 prohibits offering a substantially similar service. |
| Semgrep-maintained rules | Semgrep Rules License v1.0 prohibits use in competing hosted products. The Opengrep engine is used with internal rules only. |
| Bearer CLI | Elastic License 2.0 prohibits providing it as a managed service. |
| Horusec | No recent releases. |

## Runner image layout

Each analyzer has its own image. Images share a base layer and an entrypoint contract.

```
runner-base (distroless, non-root UID 65532)
├── /usr/local/bin/sast-runner      # entrypoint: clone, run, upload, cleanup
├── /etc/sast/ca.pem
runner-opengrep  = runner-base + opengrep binary + rule bundle fetched at start
runner-joern     = runner-base + JRE 21 + joern + query scripts
runner-gitleaks  = runner-base + gitleaks
runner-trivy     = runner-base + trivy + offline vulnerability DB (refreshed daily)
```

## Entrypoint contract

```text
sast-runner \
  --job-id        <uuid> \
  --repo-url      <https url> \
  --ref           <commit sha> \
  --base-ref      <commit sha, optional> \
  --analyzer      opengrep|joern|gitleaks|trivy|gosec|bandit|spotbugs \
  --rule-bundle   <object key, signed> \
  --output        s3://<bucket>/tenants/<tenant>/scans/<scan>/<analyzer>.sarif \
  --timeout       1800s
```

Exit codes: `0` success, `10` analyzer error, `20` clone error, `30` timeout, `40` upload error. The orchestrator retries only codes `20` and `40`.

## Joern usage

Joern builds a Code Property Graph (CPG) and runs taint queries written in Scala. Because CPG generation takes minutes to tens of minutes on large repositories, Joern runs:

- On full scans of projects tagged `critical`.
- Nightly, not on every MR.
- With CPG cached in object storage per commit, so incremental queries reuse it.

Query library lives in the rule repository under `joern/queries/`, one file per CWE.
