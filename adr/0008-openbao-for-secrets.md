# ADR-0008: OpenBao for Secrets, PKI and Encryption Keys

- Status: Accepted
- Date: 2026-11-30

## Context

The architecture needs a secrets service for dynamic database credentials, a PKI for customer-side agent certificates, Transit encryption for per-tenant data keys, and Kubernetes authentication. The first draft named HashiCorp Vault. HashiCorp Vault is licensed under the Business Source License 1.1, which is not allowed for shipped components under `THIRD_PARTY_NOTICES.md`, and the product owner decided not to use HashiCorp products.

OpenBao is a Linux Foundation fork of Vault under MPL-2.0. It provides the engines the design uses (KV, database, PKI, Transit, Kubernetes auth) with a compatible API.

## Decision

- Use OpenBao in HA mode with integrated Raft storage for secrets, PKI and Transit.
- Sync secrets to Kubernetes with External Secrets Operator (Apache-2.0) using its OpenBao provider, or read them at runtime through the OpenBao API.
- Do not use HashiCorp Vault, Vault Secrets Operator or other HashiCorp products.

## Consequences

- All architecture and operations docs refer to OpenBao.
- OpenBao is shipped unmodified as a separate service, which meets the MPL-2.0 conditions in `THIRD_PARTY_NOTICES.md`.
- Features from Vault Enterprise (namespaces, performance replication, HSM auto-unseal) are not assumed. Tenant separation uses path prefixes and policies per tenant.
- Open items `[VERIFY]` for T-1.1.02 and T-1.1.07: External Secrets Operator OpenBao provider status, and SSE-KMS integration between the chosen object store and OpenBao Transit.
