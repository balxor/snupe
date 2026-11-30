# External Skills and References

Open source skills and references that agents may use. Adopt an external skill only after checking its licence and copying it into `.agents/skills/` with attribution; do not load skills from remote URLs at run time.

| Name | Source | Licence | Use in this project | Status |
|------|--------|---------|---------------------|--------|
| `anthropics/skills` collection | github.com/anthropics/skills | Mixed; check per skill `[VERIFY]` | Reference format for `SKILL.md`; selected document and testing skills | Review |
| Agent Skills specification | agentskills.io | Open specification `[VERIFY]` | Format used by `.agents/skills/` | Adopted |
| AGENTS.md convention | agents.md | Open convention | Format of `AGENTS.md` | Adopted |
| Model Context Protocol reference servers | github.com/modelcontextprotocol/servers | MIT `[VERIFY]` | `fetch` server | Adopted |
| GitHub MCP server | github.com/github/github-mcp-server | MIT `[VERIFY]` | Issues, PRs, CI | Adopted |
| SARIF 2.1.0 specification | OASIS (docs.oasis-open.org/sarif) | OASIS IPR policy | `specs/sarif/profile.md` | Reference |
| Opengrep rule syntax docs | github.com/opengrep/opengrep | LGPL-2.1 (engine) | `write-opengrep-rule` | Reference |
| OWASP Benchmark | github.com/OWASP-Benchmark/BenchmarkJava | GPL-2.0 `[VERIFY]` | Benchmark corpus in `tests/benchmark/` (test data, not shipped) | Review |

Excluded: Semgrep-maintained rule repositories (Semgrep Rules License v1.0), CodeQL query packs (CodeQL licence).
