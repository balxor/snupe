# NATS JetStream configuration

| File | Purpose |
|------|---------|
| `streams.yaml` | Stream definitions from `docs/04-infrastructure/storage-and-queue.md`. Services apply them at startup with `natsx.EnsureStreams`; `go run ./pkg/natsx/cmd/natsx-apply` does the same by hand |
| `../local/nats/nats.conf` | Local server: account `PLATFORM` (owns the streams) and dev tenant accounts `TENANT_A`, `TENANT_B` |

## Account model

- `PLATFORM` holds every stream and is used by platform services.
- Each tenant has its own account. Its users may publish and subscribe only on `t.<tenant>.>`. Tenant accounts export nothing to `PLATFORM`: no customer-side component publishes events today (the scan agent uses gRPC, the CLI uses the API), so a tenant client cannot inject messages into platform streams. A future tenant-side event is opened as a single-subject export and is still validated on consume.
- Local development uses static accounts with fixed passwords. Production uses operator mode (JWT accounts created with `nsc`, resolver in the NATS server), one account per tenant created at tenant onboarding, with per-account limits. That is part of the platform deployment work, not T-1.1.03.

## Consumers

`natsx.Consume` creates durable pull consumers with explicit ack and `max_deliver` 5. Every payload is validated against its AsyncAPI schema and its `tenant_id` must match the subject; invalid messages go straight to the DLQ without reaching the handler. After the fifth failed delivery the message is published to `t.<tenant>.dlq` (stream `DLQ`, 14 days) with headers `Snupe-Original-Subject`, `Snupe-Original-Stream`, `Snupe-Error` and `Snupe-Deliveries`, then terminated in the source stream.

## Retention choice

WorkQueue streams (`SCAN`, `ANALYZER`, `INGEST`) allow one consumer per subject. Events with several consumers use Interest streams: `SCAN_EVENTS` for `scan.completed` (`scm-notifier`, `report-service`) and `FINDINGS` for `findings.updated` (`policy-engine`, `triage-worker`). A new event with more than one consumer goes to an Interest stream.
