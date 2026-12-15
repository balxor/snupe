# Third-Party Notices

Snupe is proprietary (see `LICENSE`). It includes or calls the third-party components below. This file is the source of truth for licence review; `make scan-self` (Trivy licence scanner) checks shipped images against it in CI.

## Licence policy

| Category | Licences | Allowed in shipped images and services | Conditions |
|----------|----------|----------------------------------------|------------|
| Permissive | MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC | Yes | Keep copyright and licence notices; include Apache-2.0 `NOTICE` content where present |
| Weak copyleft | LGPL-2.1, LGPL-3.0, MPL-2.0 | Yes, with conditions | Use unmodified binaries as separate processes or dynamic libraries. If an LGPL or MPL component is modified, publish the modified source of that component. Do not statically link LGPL code into Snupe binaries. |
| Font licences | SIL OFL 1.1 | Yes | Do not sell the font on its own; keep the licence file |
| Strong copyleft | GPL-2.0, GPL-3.0, AGPL-3.0 | No | Allowed only for development tools that are never shipped (for example golangci-lint, k6) |
| Source-available or restricted | SSALv1, Elastic License 2.0, Semgrep Rules License, CodeQL licence, BSL | No | See ADR-0003 |
| Unknown or missing | n/a | No | Needs review before use |

Adding a component to a shipped image or service requires a row below in the same pull request.

## Shipped components

### Analyzers (runner images)

| Component | Licence | Use | Obligations |
|-----------|---------|-----|-------------|
| Opengrep | LGPL-2.1 | Separate process in `runner-opengrep` | Unmodified binary; licence text in image at `/usr/share/licenses/opengrep/`. Modifications, if any, published as source. |
| Joern | Apache-2.0 `[VERIFY]` | Separate process in `runner-joern` | Notices in image |
| Gitleaks | MIT `[VERIFY]` | Separate process in `runner-gitleaks` | Notices in image |
| Trivy | Apache-2.0 `[VERIFY]` | Separate process in `runner-trivy` | Notices in image |
| Gosec | Apache-2.0 `[VERIFY]` | Separate process | Notices in image |
| Bandit | Apache-2.0 `[VERIFY]` | Separate process | Notices in image |
| SpotBugs, FindSecBugs | LGPL-2.1 `[VERIFY]` | Separate process (JVM) | Unmodified JARs; licence text in image |

### Platform and data

| Component | Licence | Use |
|-----------|---------|-----|
| PostgreSQL | PostgreSQL Licence | Database |
| pgvector | PostgreSQL Licence `[VERIFY]` | Vector extension (Phase 2) |
| NATS Server | Apache-2.0 | Message broker |
| Valkey | BSD-3-Clause | Cache |
| SeaweedFS | Apache-2.0 | **Not shipped.** Local development only (`deploy/local`, profile `s3`), to test the `dcloud` blob driver against an S3 API (ADR-0009). |
| MinIO | AGPL-3.0 | Not used. Was planned for local S3 testing; the project stopped publishing container images in October 2025. |
| DCloud object storage | Service (not distributed) | Blob storage in `dcloud` mode (ADR-0009) |
| HashiCorp Vault | BSL 1.1 | **Not allowed** (ADR-0008). OpenBao is used instead. |
| OpenBao | MPL-2.0 | Secrets, PKI, Transit encryption (ADR-0008) |
| External Secrets Operator | Apache-2.0 | Sync secrets from OpenBao to Kubernetes |
| Open Policy Agent | Apache-2.0 | Policy engine library |
| Envoy | Apache-2.0 | Gateway |
| Keycloak | Apache-2.0 | Bundled IdP |

### Go libraries compiled into services

Direct dependencies of the shared modules in `pkg/`. Trivy licence scanning in `make scan-self` reports the full dependency tree and fails on restricted licences.

| Component | Licence | Used by |
|-----------|---------|---------|
| jackc/pgx | MIT | `pkg/platform/db` |
| OpenTelemetry Go | Apache-2.0 | `pkg/platform/telemetry` |
| Prometheus client_golang | Apache-2.0 | `pkg/platform/metrics` |
| google/uuid | BSD-3-Clause | `pkg/platform`, `pkg/natsx`, `pkg/blobstore` |
| nats.go | Apache-2.0 | `pkg/natsx` |
| santhosh-tekuri/jsonschema | Apache-2.0 | `pkg/natsx` |
| go-yaml (gopkg.in/yaml.v3) | MIT and Apache-2.0 | `pkg/natsx` |
| AWS SDK for Go v2 (S3 client) | Apache-2.0 | `pkg/blobstore` (`dcloud` driver; NOTICE file required) |

### Phase 2

| Component | Licence | Use |
|-----------|---------|-----|
| vLLM | Apache-2.0 | Inference server |
| Text Embeddings Inference | Apache-2.0 `[VERIFY]` | Embedding server |
| LiteLLM proxy | MIT (core) `[VERIFY: enterprise directory excluded]` | Gateway option |
| Model weights | Per model | Each model licence must allow hosted commercial use; recorded per model in `docs/03-phase-2-llm-features/llm-serving.md` before enablement |

### Web UI

| Component | Licence |
|-----------|---------|
| `@carbon/react`, `@carbon/styles`, `@carbon/themes`, `@carbon/icons-react`, `@carbon/charts-react` | Apache-2.0 |
| IBM Plex | SIL OFL 1.1 |
| React | MIT |

## Generating the full list

The tables above cover direct components. Transitive dependencies are listed per release in a generated file:

```bash
make scan-self                       # fails on disallowed licences
trivy fs --scanners license --format json . > .out/licenses.json
```

The release pipeline attaches the generated list and the CycloneDX SBOM to every release.
