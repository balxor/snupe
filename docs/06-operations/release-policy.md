# Release Policy

## Versioning

Snupe uses Semantic Versioning `MAJOR.MINOR.PATCH` for the platform release. One version covers services, runner images, Helm charts and the customer-side agent.

| Change | Version part |
|--------|--------------|
| Breaking API change, removed endpoint, database change that is not backward compatible for one release, removed config key | MAJOR |
| New feature, new analyzer, new endpoint, new config key with a default | MINOR |
| Bug fix, security fix, dependency update without behaviour change | PATCH |

Separate version streams:

| Artifact | Scheme | Defined in |
|----------|--------|------------|
| Rule packs | SemVer, channels `stable` and `canary` | `docs/02-phase-1-rules-engine/rule-management.md` |
| Prompts | `<function>/v<N>` | `.agents/skills/llm-prompt-change/SKILL.md` |
| Retrieval configs | `retrieval/v<N>` | `docs/03-phase-2-llm-features/rag-context.md` |
| Models | Name plus digest | `docs/03-phase-2-llm-features/llm-serving.md` |
| Public API | URL prefix `/api/v1` | `specs/api/openapi.yaml` |

## Cadence

| Release type | Cadence |
|--------------|---------|
| MINOR | Every 4 weeks |
| PATCH | As needed |
| Security PATCH | Critical within 7 days, high within 30 days of confirmation |
| Rule pack | Weekly to `canary`, promoted to `stable` after 7 days |

## Support

| Version | Support |
|---------|---------|
| Current MINOR | Bug and security fixes |
| Previous MINOR | Security fixes only |
| Older | None; upgrade required |

Upgrades are supported from the previous MINOR only (for example 1.4 to 1.5, not 1.3 to 1.5 directly). Database migrations follow expand, migrate, contract across two releases.

## Changelog

`CHANGELOG.md` follows the Keep a Changelog format with sections Added, Changed, Deprecated, Removed, Fixed, Security. Every PR that changes behaviour adds a line under `Unreleased`. The release job moves `Unreleased` to the new version heading.

## Release process

```mermaid
flowchart LR
    A[Freeze main] --> B[Tag vX.Y.Z-rc.N]
    B --> C[Staging deploy]
    C --> D[Isolation suite, load test, LLM eval, Equal Access Checker]
    D --> E{All gates pass?}
    E -- no --> F[Fix on main, next rc]
    E -- yes --> G[Tag vX.Y.Z]
    G --> H[Build and sign images, SBOM, licence list]
    H --> I[Publish Helm chart and air-gap bundle]
    I --> J[Production canary 10% then 100%]
```

## Release artifacts

| Artifact | Location |
|----------|----------|
| Container images (signed with cosign) | Internal registry, `registry.internal/snupe/<component>:<version>` |
| Helm chart | Internal chart repository |
| Air-gap bundle (images, chart, rule pack, Trivy DB, model manifest) | Internal artifact store, `snupe-<version>-airgap.tar.zst` with SHA-256 and signature |
| CycloneDX SBOM and licence list | Attached to the release |
| Release notes | Generated from `CHANGELOG.md` |

## Hotfix

Security and data-integrity fixes for the previous MINOR are cherry-picked to a `release/X.Y` branch and released as PATCH. All other changes land on `main` only.
