# Coding Agent Harness Setup

All harnesses read `AGENTS.md` directly or through a pointer file. Model choice is independent of the harness. Configuration keys below change between harness releases; check the harness documentation for the installed version `[VERIFY]`.

## Model selection

| Work type | Minimum model capability | Examples |
|-----------|--------------------------|----------|
| Task implementation (Go, Python) | Strong code model with tool calling, 64k+ context | Claude Sonnet/Opus, DeepSeek V3.x / R1-class, Qwen-Coder large |
| Rule writing | Same as above; must follow test annotations exactly | Same |
| Docs and specs edits | General model | Any of the above |

Use the same model for a whole task. Switching models mid-task loses the reasoning context that is not written in `progress/log.md`.

## Pointer files

| Harness | File it reads | Content |
|---------|---------------|---------|
| DeepSeek Harness (primary) | `AGENTS.md`, `CLAUDE.md` | Native |
| Claude Code | `CLAUDE.md` | Pointer to `AGENTS.md` |
| OpenCode | `AGENTS.md` | Native |
| Codex CLI | `AGENTS.md` | Native |
| Aider | `CONVENTIONS.md` via `--read` | Pointer to `AGENTS.md` |
| Cline / Roo Code | `.clinerules` | Pointer to `AGENTS.md` |
| Cursor | `.cursor/rules/agents.mdc` | Pointer to `AGENTS.md` |

## DeepSeek Harness Desktop (primary harness)

DeepSeek Harness (DSH) is the primary harness for this project. The desktop app runs the DSH service locally. Everything in DSH is a plugin, including MCP loading, so the setup below has two parts: the files committed in this repository, and plugins installed once per machine.

### What DSH reads from this repository

| Item | Path | Loaded by |
|------|------|-----------|
| Agent instructions | `AGENTS.md` (and `CLAUDE.md`, which points to it) | DSH default instruction loader |
| Skills | `.agents/skills/<name>/SKILL.md` | DSH local skills (`.dsh/skills` or `.agents/skills`) |
| MCP servers | `.dsh/mcp.json` (`mcpServers` format) | A project-MCP plugin (see below). The core MCP client reads no files. |

### One-time setup per machine

On Windows 11, first complete [windows.md](windows.md) (Git Bash, make, jq, Node.js, Docker Desktop, and the profile choice for DSH Desktop).

1. Install DeepSeek Harness Desktop and sign in or set the DeepSeek API key in the app settings.
2. From the repository root run `make agent-setup`. It installs the plugins pinned in `.dsh/profile/plugins.lock.json` into the DSH profile `snupe`, copies `.dsh/profile/cordis.patch.yml` into that profile, and creates `.dsh/.env` from `.dsh/.env.example`. Details: [dsh-plugins.md](dsh-plugins.md).
3. In DSH Desktop, switch the work profile to `snupe`.
4. Run `make agent-check` after pulling changes; it reports when the lock file changed and the profile needs `make agent-setup` again.

The project-MCP plugin is required because the DSH core MCP client reads no config files. Candidates reviewed (the pinned choice is in the lock file):

   | Plugin | Reads | Notes |
   |--------|-------|-------|
   | `dsh-workspace-mcp` | `.dsh/mcp.json`, falls back to `.mcp.json` | Installed with `npx -y @deepseek-ai/dsh plugin --profile web add dsh-workspace-mcp` |
   | `dsh-project-mcp` | `.dsh/mcp.json` only by default | Reads `${...}` values from `.env` and `.dsh/.env` |
   | `dsh-mcp-master` | `.mcp.json`, `.dsh/mcp.json` and other tools' files | Requires trusting project servers before they run |

   A `.dsh/mcp.json` in a cloned repository can start any command; review it before running `make agent-setup` on a fork or a new clone.
5. Fill `GITHUB_TOKEN` in `.dsh/.env` (git-ignored) with a fine-grained token scoped to `balxor/snupe` only.
6. Prepare the read-only kubeconfig `~/.kube/snupe-dev-view.yaml` if you use the `kubernetes` server.

### Per session

1. New Session, with the repository root as working directory. A Git worktree per task is recommended: `git worktree add ../snupe-T-1.2.01 -b task/T-1.2.01-webhook-github`.
2. First message: `Implement task T-1.2.01. Follow AGENTS.md.` The agent loads `AGENTS.md` and the `implement-task` skill.
3. Confirm the MCP servers from `.dsh/mcp.json` appear in the session tool list before the agent starts.

### Approvals

Set session permissions so these actions need your approval:

| Action | Approval |
|--------|----------|
| Read files, search, run `make test`, `make lint`, `make task-verify` | Auto |
| Edit files in the repository | Auto inside task `Allowed paths`; review the diff before commit |
| `git push`, open PR (GitHub MCP write tools) | Ask |
| Any command with `kubectl`, `helm install`, `docker push` | Ask |
| Network access other than package registries and documentation | Ask |

### Automation tasks

DSH Automation tasks can run scheduled sessions. Allowed use for this project: nightly `make scan-self` and backlog status reports. Do not schedule unattended task implementation; every task PR needs a human reviewer.

### MCP config files kept in sync

`.dsh/mcp.json` is the source. `.mcp.json` at the root is a copy for Claude Code and other harnesses. Both must list the same servers; `make lint` checks this (added in T-1.1.01).

## OpenCode with DeepSeek

`opencode.json` in the repository root:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "model": "deepseek/deepseek-chat",
  "instructions": ["AGENTS.md"],
  "mcp": {
    "github": {
      "type": "local",
      "command": ["docker", "run", "-i", "--rm", "-e", "GITHUB_PERSONAL_ACCESS_TOKEN", "ghcr.io/github/github-mcp-server"],
      "environment": {"GITHUB_PERSONAL_ACCESS_TOKEN": "{env:GITHUB_TOKEN}"}
    }
  }
}
```

Set `DEEPSEEK_API_KEY` in the shell. Skills in `.agents/skills/` are read through the `AGENTS.md` skill table.

## Aider with DeepSeek

`.aider.conf.yml`:

```yaml
model: deepseek/deepseek-chat
read:
  - AGENTS.md
  - CONVENTIONS.md
  - docs/09-agents/guardrails.md
auto-commits: false
test-cmd: make test
lint-cmd: make lint
```

Aider has no MCP support in its core release `[VERIFY]`; use `make` targets and the `gh` CLI.

## Cline or Roo Code with DeepSeek

- Provider: DeepSeek, model `deepseek-chat` (or `deepseek-reasoner` for planning).
- MCP servers: configure through the extension MCP settings with the same servers as `.dsh/mcp.json`.
- Auto-approve: allow read-only tools and `make test`, `make lint`; require approval for `git push` and any write MCP tool.

## Claude Code

- Reads `CLAUDE.md`, which points to `AGENTS.md`.
- MCP: `.mcp.json` in the repository root (same server list as `.dsh/mcp.json`).
- Skills: `.agents/skills/` can be linked into `.claude/skills/` (`ln -s ../.agents/skills .claude/skills`).

## Running DeepSeek through a self-hosted endpoint

Any harness that accepts an OpenAI-compatible base URL can use a self-hosted DeepSeek or other open-weight model served by vLLM:

```
OPENAI_API_BASE=https://llm-dev.internal/v1
OPENAI_API_KEY=<dev token>
model=openai/deepseek-v3
```

This is for development only. Development endpoints must not receive customer code (see [guardrails.md](guardrails.md)).
