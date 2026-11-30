# LLM Serving

Decision: self-hosted inference only ([ADR-0004](../../adr/0004-self-hosted-llm-no-external-api.md)).

## Stack

| Component | Choice | Notes |
|-----------|--------|-------|
| Inference server | vLLM | OpenAI-compatible API, continuous batching, structured output (JSON schema) |
| Gateway | LiteLLM proxy or internal `llm-gateway` service | Per-tenant quotas, request logging, model routing |
| Embedding server | Text Embeddings Inference (TEI) | Code embedding model |
| GPU operator | NVIDIA GPU Operator | Driver, device plugin, DCGM exporter |
| Model storage | Object storage, pulled at pod start, verified by SHA-256 | |

## Model tiers

| Tier | Use | Model class (example) | GPU |
|------|-----|-----------------------|-----|
| Large | Autofix, taint spec inference | Open-weight code model, 30B to 35B parameters (e.g. Qwen2.5-Coder-32B-Instruct) | 2 x 80 GB, tensor parallel 2, or 1 x 80 GB with FP8 |
| Medium | Triage assistant | 7B to 14B code model | 1 x 48 GB or 80 GB |
| Embedding | Code chunk embeddings | Code embedding model, 300M to 1B parameters | Shared GPU or CPU |

Model choice is a configuration value, not code. Each model version passes the evaluation harness before it is enabled ([observability.md](../06-operations/observability.md)). Model licences must allow commercial hosted use; check each licence before adoption `[VERIFY]`.

## vLLM deployment

```yaml
args:
  - --model=/models/coder-32b
  - --served-model-name=coder-large
  - --tensor-parallel-size=2
  - --max-model-len=32768
  - --gpu-memory-utilization=0.90
  - --enable-prefix-caching=false     # avoid cross-tenant cache side channels
  - --guided-decoding-backend=xgrammar
resources:
  limits:
    nvidia.com/gpu: 2
```

## Request contract

All workers call the gateway with:

```json
{
  "model": "coder-medium",
  "messages": [...],
  "response_format": {"type": "json_schema", "json_schema": {"name": "triage_v3", "schema": {...}}},
  "temperature": 0.0,
  "max_tokens": 1024,
  "metadata": {"tenant_id": "...", "finding_id": "...", "prompt_version": "triage/v3"}
}
```

Temperature 0 for triage. Autofix uses temperature 0.2 with `n=3` candidates and picks the first candidate that passes validation.

## Result cache (FR-109)

The gateway keeps an exact-match result cache. It saves GPU time when the same finding is analysed again with unchanged code, for example on rescans of the default branch.

| Item | Rule |
|------|------|
| Key | SHA-256 of `tenant_id`, function, finding fingerprint, context hash (hash of all context chunks in order), model version, prompt version, retrieval config version |
| Store | Valkey, key prefix `llmcache:<tenant_id>:`, value encrypted with the tenant data key |
| TTL | 30 days |
| Scope | Triage and spec inference. Autofix is not cached, because candidates are validated against the current build. |
| Invalidation | Automatic when any key part changes; manual flush per tenant through `sast-admin llm-cache flush --tenant <id>` |
| Not allowed | Similarity or embedding-based reuse of results; cross-tenant keys; vLLM prefix caching in pooled mode (L-04) |

A cache hit still writes an `llm_call` row with `cache_hit = true` and zero tokens, so audit and metrics stay complete.

## Usage accounting (FR-110)

The gateway counts usage per request and attributes it to the tenant and function in the request metadata.

| Metric | Type | Labels |
|--------|------|--------|
| `sast_llm_tokens_total` | counter | tenant, function, model, direction (prompt, completion) |
| `sast_llm_gpu_seconds_total` | counter | tenant, function, model |
| `sast_llm_cache_requests_total` | counter | tenant, function, result (hit, miss) |

GPU seconds are apportioned from vLLM per-request timing (time in queue excluded). Tenant quotas from [multi-tenancy.md](../01-architecture/multi-tenancy.md) are enforced on tokens per hour; requests over quota are queued, not dropped. These metrics are for capacity planning and quota enforcement.

## Capacity planning inputs

| Parameter | Value to measure in load test |
|-----------|-------------------------------|
| Average prompt tokens per triage | Expected 4k to 8k |
| Output tokens per triage | Expected 300 to 600 |
| Triage requests per day | New findings per day x share sent to triage |
| Target p95 | 30 s (NFR-010) |

Size the GPU pool from measured tokens per second at target p95, not from vendor figures.
