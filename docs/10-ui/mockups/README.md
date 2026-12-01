# UI Mockups

Approved mockups per screen. Each mockup has a screen spec in [../screens](../screens) that states the layout, components and states in text; the spec is the reference for implementation, the mockup shows the intended look.

| Screen | Mockup source | Screen spec | Status |
|--------|---------------|-------------|--------|
| Dashboard keamanan | [dashboard/Dashboard.dc.html](dashboard/Dashboard.dc.html), mobile: [dashboard/DashboardMobile.dc.html](dashboard/DashboardMobile.dc.html) | [dashboard.md](../screens/dashboard.md) | Draft for review |

## Format

`*.dc.html` files are Design Component sources from the design canvas. They render in the canvas editor, not as plain HTML in a browser: template holes (`{{ ... }}`), `<sc-for>` and `<sc-if>` need the canvas runtime. To review visually, open the canvas; to implement, follow the screen spec and `standard.md`.

## Rules

- Mockups follow [standard.md](../standard.md). Visual differences between a mockup and the standard are resolved in favour of the standard.
- Sample data in mockups is fictional and realistic (UI-55). Customer names and repositories in mockups do not refer to real customers.
- When implementing a screen from an approved mockup, follow the layout, components and visuals exactly; do not simplify or restyle.
