# CI/CD of the Platform

## Repositories

| Repository | Content |
|------------|---------|
| `sast-platform` | Go services (monorepo), web UI |
| `sast-workers` | Python Phase 2 workers |
| `sast-runners` | Runner Dockerfiles and entrypoint |
| `sast-rules` | Rules, tests, packs |
| `sast-deploy` | Helm charts, environment values, Argo CD applications |

## Pipeline

```mermaid
flowchart LR
    A[Commit] --> B[Lint, unit tests]
    B --> C[Build images<br/>BuildKit, SBOM]
    C --> D[Self-scan with platform<br/>Opengrep, Trivy, Gitleaks]
    D --> E[Sign images, attest SBOM<br/>cosign]
    E --> F[Deploy dev via Argo CD]
    F --> G[Integration tests]
    G --> H[Tag release]
    H --> I[Deploy staging]
    I --> J[Isolation tests, load test,<br/>LLM eval harness]
    J --> K[Manual approval]
    K --> L[Deploy prod, canary 10% then 100%]
```

## Practices

- Trunk-based development, short-lived branches, required review.
- Images built reproducibly, pinned base image digests, SLSA provenance level 3 target.
- GitOps: Argo CD watches `sast-deploy`; no `kubectl apply` in production.
- Database migrations backward compatible for one release.
- Feature flags (OpenFeature with flagd) for Phase 2 functions per tenant.
- Rollback: Argo CD revision rollback; migrations of type contract run only one release after code no longer uses the old schema.
