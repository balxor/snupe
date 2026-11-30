# ADR-0007: Adopt IBM Carbon Design System v11 with Approved Deviations

- Status: Accepted
- Date: 2026-11-30

## Context

The web UI needs a design system that covers grid, tokens, components, data visualization and accessibility, with a React implementation and a licence that allows self-hosted commercial use. The product also has house UI rules (Indonesian UI text, blue brand colors, about 4 px radius, no shadows, explicit confirmation dialogs). Research: `docs/10-ui/research/carbon-research-2026-11.md`.

Carbon v11 fits: Apache-2.0 packages (`@carbon/react`, `@carbon/styles`, `@carbon/themes`, `@carbon/charts`), IBM Plex under OFL-1.1, token roles that stay fixed while values can change, and radius tokens (`$border-radius-00` to `-max`) in `@carbon/styles`.

## Decision

Use Carbon v11 as the base system. The following deviations are approved; all other Carbon guidance applies as written in `docs/10-ui/standard.md`.

| # | Carbon default | Snupe deviation | Rule |
|---|----------------|-----------------|------|
| D1 | Square corners (radius 0) on most controls | `$border-radius-04` on tiles, buttons, inputs, dropdowns, tags, modals | UI-17 |
| D2 | `box-shadow: 0 2px 6px $shadow` on floating elements | 1 px `$border-subtle` border plus higher layer color | UI-18 |
| D3 | Carbon blue values for interactive tokens | Brand dark blue and light blue as values of interactive and brand tokens in custom themes `snupe-light` and `snupe-dark` | UI-12, UI-13 |
| D4 | No gradients | Gradients allowed on decorative brand surfaces only; never in data, charts or status | UI-14 |
| D5 | Icons optional on buttons | Icon required on every button and menu item (right of label); dropdown options excluded | UI-29 |
| D6 | Status indicator: at least 2 or 3 elements (Carbon page states both) | At least 3 of shape, icon, color, text; text always present | UI-39 |
| D7 | IBM Style for English content | Indonesian UI text (EYD V) with an English term glossary; no em or en dash | UI-53, UI-54 |
| D8 | Carbon Charts telemetry on by default | Telemetry disabled in all builds | UI-52 |
| D9 | WCAG 2.1 AA stated on Carbon color pages | WCAG 2.2 AA (IBM Accessibility Requirements v7.3) | UI-58 |

## Consequences

- Designers use the Carbon v11 Figma libraries with a Snupe theme library for D1 to D3; the Carbon v11 Coverage Plugin flags D1 and D2 as expected differences.
- Engineers implement D1 to D3 once in the theme package (task T-1.5.00); screens do not override styles locally.
- A new deviation requires a new ADR that supersedes or extends this one.
- Open items to check during T-1.5.00: radius override on the Carbon Tag component, status icon names in the installed `@carbon/icons-react`, Carbon Charts telemetry opt-out mechanism, dark-theme focus token values.
