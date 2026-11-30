# Networking

## Ingress

| Hostname | Target | Exposure |
|----------|--------|----------|
| `sast.<domain>` | Web UI, API | Internet or private, per deployment |
| `hooks.sast.<domain>` | webhook-receiver | SCM source IP allowlist where SCM publishes ranges |
| `agent.sast.<domain>` | agent-gateway (gRPC) | mTLS required |

TLS 1.2 minimum, TLS 1.3 preferred, certificates from cert-manager.

## Service mesh

Linkerd or Istio ambient mode `[VERIFY: pick one]` provides mTLS between all pods in `sast-platform`, `sast-data` and `sast-llm`. Authorization policies allow only the documented call paths, for example `findings-ingestor` to PostgreSQL and NATS, not to vLLM.

## Network policies

Default deny in every namespace. Allowed flows:

| From | To | Port |
|------|----|------|
| Gateway | platform-api, web UI | 8080 |
| Core services | PostgreSQL (via PgBouncer) | 5432 |
| Core services, runners | NATS | 4222 |
| Core services, runners | Object storage | 9000/443 |
| Runner init container | SCM hosts (egress allowlist by FQDN through egress gateway) | 443 |
| Workers (P2) | llm-gateway | 8000 |
| llm-gateway | vLLM, TEI | 8000, 8080 |
| Sandbox pods (P2) | Package mirror | 443 |

FQDN egress control uses Cilium `toFQDNs` policies or an egress proxy (Squid) with an allowlist.

## SCM on private networks

When the SCM is reachable only inside a customer network, use the customer-side agent ([scan-runners.md](scan-runners.md)). Webhooks then go to the agent, which forwards events over its outbound gRPC stream.
