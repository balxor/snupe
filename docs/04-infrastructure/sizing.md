# Capacity Sizing

Figures below are planning inputs. Replace them with measurements from the staging load test before production sizing.

## Workload model

| Input | Symbol | Planning value |
|-------|--------|----------------|
| Tenants | T | 20 |
| Projects per tenant | P | 100 |
| MR scans per project per day | M | 10 |
| Full scans per project per day | F | 1 |
| Average repo size | L | 200k LOC |
| Opengrep throughput per runner (4 vCPU) | R | 100k LOC per minute (NFR-002) |

## Runner capacity

Full scan Opengrep time per project ≈ L / R = 2 minutes.
Diff scans are bounded by changed files; plan 1 minute each.

Daily runner-minutes (Opengrep only):

```
T x P x (M x 1 + F x 2) = 20 x 100 x (10 + 2) = 24,000 runner-minutes/day
```

Spread over a 10-hour working window this is 40 concurrent runners on average. Plan peak at 3x average: 120 runners, 480 vCPU. Add Gitleaks, Trivy (about 30% extra) and Joern for `critical` projects (sized separately, nightly).

## Database

| Item | Estimate |
|------|----------|
| Findings per project (steady state) | 500 |
| Total findings | 1,000,000 |
| Finding events per year | 20,000,000 |
| Storage incl. indexes, year 1 | 150 to 250 GB |

## Phase 2 GPU

Sizing from measured throughput:

```
required_tokens_per_s = triage_requests_per_hour x (prompt_tokens + output_tokens) / 3600
GPUs = ceil(required_tokens_per_s / measured_tokens_per_s_per_GPU_at_p95_target)
```

Measure `measured_tokens_per_s_per_GPU_at_p95_target` with `vllm bench serve` (or the vLLM benchmark scripts) using recorded triage prompts.
