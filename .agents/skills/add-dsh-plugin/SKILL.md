---
name: add-dsh-plugin
description: Add, upgrade or remove a DeepSeek Harness plugin used for developing this project, with a pinned version, licence check and documentation.
---

# Add or change a DSH plugin

## Steps

1. Check the plugin against the selection rules in `docs/09-agents/dsh-plugins.md`. Record source URL, licence, last release date. Stop if any rule fails.
2. Read the plugin README for the exact version you will pin: config row `id`, `name`, config keys, and what it reads or starts.
3. Edit `.dsh/profile/plugins.lock.json`: add or change the entry with an exact version (no `^`, `~` or `latest`), purpose, source, licence, permissions.
4. If the plugin needs configuration, add its row to `.dsh/profile/cordis.patch.yml`.
5. Update the table in `docs/09-agents/dsh-plugins.md` and the DSH plugins row in `docs/09-agents/tool-catalog.md`.
6. Run `make agent-setup`, then `make agent-check`. Both must pass.
7. Open a DSH session in profile `snupe` and confirm the plugin loads (for MCP plugins: the servers from `.dsh/mcp.json` appear in the tool list). Note the result in the PR.
8. For removal: delete the lock entry and patch row, then run `dsh plugin --profile snupe remove <pkg>` and `make agent-check`.

## Output
- PR with lock file, patch, docs changes and the session check result.
