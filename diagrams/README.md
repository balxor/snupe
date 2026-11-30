# Diagrams

Diagrams are embedded as Mermaid blocks in the documents. GitHub and GitLab render them directly.

| Diagram | Location |
|---------|----------|
| System context (C4 L1) | `docs/01-architecture/system-context.md` |
| Containers (C4 L2) | `docs/01-architecture/container-view.md` |
| Components (C4 L3) | `docs/01-architecture/component-view.md` |
| Entity relationship | `docs/01-architecture/data-model.md` |
| MR scan sequence | `docs/01-architecture/data-flow.md` |
| Finding state machine | `docs/02-phase-1-rules-engine/triage-workflow.md` |
| Rule CI pipeline | `docs/02-phase-1-rules-engine/rule-management.md` |
| LLM hybrid flow | `docs/03-phase-2-llm-features/overview.md` |
| Autofix sequence | `docs/03-phase-2-llm-features/autofix.md` |
| Deployment topology | `docs/04-infrastructure/deployment-topology.md` |
| Phase plan (Gantt) | `docs/07-roadmap/phase-plan.md` |

To export PNG or SVG:

```bash
npx -y @mermaid-js/mermaid-cli -i docs/01-architecture/container-view.md -o diagrams/container-view.svg
```
