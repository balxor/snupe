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
| Claude Code | `CLAUDE.md` | Pointer to `AGENTS.md` |
| OpenCode | `AGENTS.md` | Native |
| Codex CLI | `AGENTS.md` | Native |
| Aider | `CONVENTIONS.md` via `--read` | Pointer to `AGENTS.md` |
| Cline / Roo Code | `.clinerules` | Pointer to `AGENTS.md` |
| Cursor | `.cursor/rules/agents.mdc` | Pointer to `AGENTS.md` |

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

Set `DEEPSEEK_API_KEY` in the shell. Skills in `skills/` are read through the `AGENTS.md` skill table.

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
- MCP servers: configure through the extension MCP settings with the same servers as `.mcp/servers.json`.
- Auto-approve: allow read-only tools and `make test`, `make lint`; require approval for `git push` and any write MCP tool.

## Claude Code

- Reads `CLAUDE.md`, which points to `AGENTS.md`.
- MCP: `.mcp.json` in the repository root (same server list as `.mcp/servers.json`).
- Skills: `skills/` can be linked into `.claude/skills/` (`ln -s ../skills .claude/skills`).

## Running DeepSeek through a self-hosted endpoint

Any harness that accepts an OpenAI-compatible base URL can use a self-hosted DeepSeek or other open-weight model served by vLLM:

```
OPENAI_API_BASE=https://llm-dev.internal/v1
OPENAI_API_KEY=<dev token>
model=openai/deepseek-v3
```

This is for development only. Development endpoints must not receive customer code (see [guardrails.md](guardrails.md)).
