# NATS JetStream configuration

| File | Purpose |
|------|---------|
| `streams.yaml` | Stream definitions from `docs/04-infrastructure/storage-and-queue.md`. Services apply them at startup with `natsx.EnsureStreams`; `go run ./pkg/natsx/cmd/natsx-apply` does the same by hand |
| `../local/nats/nats.conf` | Local server: account `PLATFORM` (owns the streams) and dev tenant accounts `TENANT_A`, `TENANT_B` |

## Account model

- `PLATFORM` holds every stream and is used by platform services.
- Each tenant has its own account. Its users may publish and subscribe only on `t.<tenant>.>`. The account exports `t.<tenant>.>` as a stream to `PLATFORM` and to no one else, so tenant traffic reaches the platform streams and never another tenant.
- Local development uses static accounts with fixed passwords. Production uses operator mode (JWT accounts created with `nsc`, resolver in the NATS server), one account per tenant created at tenant onboarding, with per-account limits. That is part of the platform deployment work, not T-1.1.03.

## Consumers

`natsx.Consume` creates durable pull consumers with explicit ack and `max_deliver` 5. After the fifth failed delivery the message is published to `t.<tenant>.dlq` (stream `DLQ`, 14 days) with headers `Snupe-Original-Subject`, `Snupe-Original-Stream`, `Snupe-Error` and `Snupe-Deliveries`, then terminated in the source stream.

## Known constraint

`SCAN` is a work-queue stream over `t.*.scan.>`. JetStream allows only one consumer per subject on a work-queue stream, but the AsyncAPI spec lists two consumers of `scan.completed` (`scm-notifier`, `report-service`). This must be settled before those services are built: move `scan.completed` to an interest stream, or give each consumer its own subject.
