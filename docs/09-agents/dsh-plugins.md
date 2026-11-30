# DeepSeek Harness Plugins

Plugins used by coding agents in this project. The pinned list lives in `.dsh/profile/plugins.lock.json`; this page explains each entry. Decision record: [ADR-0006](../../adr/0006-dsh-project-profile.md).

## How installation works

| Step | Mechanism |
|------|-----------|
| Profile | DSH keeps plugins per profile under `$DSH_HOME/profiles/<name>/` (own `package.json`, bundle list, `cordis.patch.yml`). This project uses profile `snupe`. |
| Install | `dsh plugin --profile snupe add <pkg>@<version>` forwards to pnpm in the profile directory and adds bundle-declaring packages to the profile. |
| Project config | `.dsh/profile/cordis.patch.yml` is copied into the profile as its patch layer. |
| Automation | `make agent-setup` installs everything pinned and copies the patch. `make agent-check` reports drift. |
| Desktop | DSH Desktop installs plugins into the active work profile and can switch profiles. Select `snupe` before opening a session `[VERIFY: menu location in the installed version]`. |

## Pinned plugins

| Package | Version | Purpose | Reads / starts | Licence |
|---------|---------|---------|----------------|---------|
| `dsh-workspace-mcp` | 0.2.1 | Mount `.dsh/mcp.json` servers into sessions working in this repository | Reads `.dsh/mcp.json`; starts the listed MCP server commands | `[VERIFY]` |

## Selection rules

A plugin is added only if all hold:

1. Source repository is public and had a release in the last 6 months.
2. Licence is in the allow list of `docs/09-agents/guardrails.md`.
3. It does not send repository content to a third-party service.
4. It does not need write access outside the repository and `$DSH_HOME`.
5. The pinned version is installed and tested with `make agent-check` and one session on task T-1.1.01.

## Not used

| Package | Reason |
|---------|--------|
| Plugins that read MCP config of other tools from the home directory (for example `~/.codex`, `~/.config/opencode`) | Mounts servers this project did not declare |
| Any plugin that auto-runs project MCP servers without a trust step, once a trusted alternative is available | A cloned `.dsh/mcp.json` can start any command |
