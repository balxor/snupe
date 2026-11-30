# ADR-0006: Dedicated DeepSeek Harness Profile for Development Plugins

- Status: Accepted
- Date: 2026-11-30

## Context

DeepSeek Harness (DSH) is the primary coding agent harness. DSH installs plugins per profile under `$DSH_HOME/profiles/<name>/`, not per repository. There is no mechanism to install plugins from a repository automatically. Installing project plugins into the default `web` profile would also activate them for every other project on the developer machine.

## Decision

- Development plugins are installed into a dedicated profile named `snupe`.
- The repository pins plugins and versions in `.dsh/profile/plugins.lock.json` and the profile patch layer in `.dsh/profile/cordis.patch.yml`.
- `make agent-setup` installs and syncs; `make agent-check` detects drift. `AGENTS.md` requires a passing `make agent-check` before task work starts.
- Plugin changes go through `.agents/skills/add-dsh-plugin/SKILL.md` and code review.

## Consequences

- One command per developer machine after clone; the same plugin set for every developer and agent.
- Developers must select the `snupe` work profile in DSH Desktop.
- Plugin versions are reviewed like code dependencies; upgrades are deliberate.
