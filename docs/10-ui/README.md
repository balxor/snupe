# UI Documentation

| File | Purpose |
|------|---------|
| [standard.md](standard.md) | Normative UI rules (`UI-01` to `UI-61`), Carbon v11 based |
| [glossary-ui.md](glossary-ui.md) | Terms kept in English and standard Indonesian labels |
| [screen-spec-template.md](screen-spec-template.md) | Template for one screen spec (`docs/10-ui/screens/<id>.md`) |
| [component-doc-template.md](component-doc-template.md) | Template for a custom component doc (Usage, Style, Code, Accessibility) |
| [checklist.md](checklist.md) | Yes/no compliance checklist used in UI pull requests |
| [mockups/](mockups/) | Approved screen mockups (design canvas sources) |
| [research/carbon-research-2026-11.md](research/carbon-research-2026-11.md) | Background research on Carbon (informative, not normative) |

Decision record: [ADR-0007](../../adr/0007-adopt-carbon-with-deviations.md).

## Workflow for a UI task

1. Write or update the screen spec in `docs/10-ui/screens/` from the template.
2. Build the screen with `@carbon/react` and the Snupe theme (T-1.5.00).
3. Run `checklist.md`; paste the result into the PR.
4. CI runs the Equal Access Checker and visual checks at four widths.
