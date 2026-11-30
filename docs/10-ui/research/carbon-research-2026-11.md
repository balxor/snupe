# Carbon Design System v11: Research Notes for the Snupe UI Standard

| Item | Value |
|------|-------|
| Status | Informative. Normative rules are in [standard.md](../standard.md); decisions in [ADR-0007](../../../adr/0007-adopt-carbon-with-deviations.md). |
| Research date | 2026-11-30 |
| Sources | carbondesignsystem.com, Carbon source code on GitHub, npm registry, IBM Accessibility Requirements |
| Audience | Frontend engineers, designers, reviewers of UI pull requests |

## 1. Summary

A dashboard standard that conforms to Carbon v11 has to fix eleven groups of measurable criteria: grid, spacing, typography, color and themes, UI shell, components, patterns, data visualization, accessibility, content, and tooling. Most of the house UI rules for Snupe fit Carbon directly or through token value overrides. Three house rules conflicted with Carbon and were narrowed in ADR-0007: one square marker for every status color, a tooltip on every button, and a confirmation dialog for every impactful action. Section 6 lists what this research could not verify.

## 2. Scope and method

Four research tracks ran in parallel:

| Track | Coverage |
|-------|----------|
| Foundations | 2x Grid, spacing, typography, color, themes, UI shell, shape, icons, motion |
| Components and patterns | Data table, button, modal, notification, tile, inputs, empty state, forms, filtering, loading, dialogs, status indicator |
| Data visualization | Dashboard types, chart anatomy, palettes, axes, legends, Carbon Charts library |
| Accessibility, content, tooling | WCAG target, focus, keyboard, content rules, Figma kits, packages, theming |

Values were taken from the Carbon website first and from package source code when the website did not state them. Each finding links its source.

## 3. Findings

### 3.1 Grid and spacing

| Breakpoint | Min width | Columns | Margin |
|------------|-----------|---------|--------|
| sm | 320 px | 4 | 0 |
| md | 672 px | 8 | 16 px |
| lg | 1056 px | 16 | 16 px |
| xlg | 1312 px | 16 | 16 px |
| max | 1584 px | 16 | 24 px |

Source: [2x Grid](https://carbondesignsystem.com/elements/2x-grid/overview/).

- Column padding is 16 px at every breakpoint. Source code sets `$grid-gutter: 32px` and `$grid-gutter-condensed: 1px` ([grid config](https://raw.githubusercontent.com/carbon-design-system/carbon/main/packages/grid/scss/_config.scss)).
- CSS Grid gutter modes: wide (16 px per side), `.cds--css-grid--narrow` (16 px total, flush at column start), `.cds--css-grid--condensed` (1 px), plus `.cds--css-grid--full-width` and subgrid ([css-grid.scss](https://raw.githubusercontent.com/carbon-design-system/carbon/main/packages/grid/scss/_css-grid.scss)).
- All dimensions are multiples of the 8 px mini unit. Fixed sizes: 8, 16, 24, 32, 48, 64, 80 px. Aspect ratios: 1:1, 2:1, 2:3, 3:2, 4:3, 16:9.
- Carbon recommends fluid columns for dashboards and data visualization: items scale, item count stays the same ([2x Grid](https://carbondesignsystem.com/elements/2x-grid/overview/)).

Spacing uses 13 tokens ([Spacing](https://carbondesignsystem.com/elements/spacing/overview/)):

| Token | px | Token | px |
|-------|----|-------|----|
| `$spacing-01` | 2 | `$spacing-08` | 40 |
| `$spacing-02` | 4 | `$spacing-09` | 48 |
| `$spacing-03` | 8 | `$spacing-10` | 64 |
| `$spacing-04` | 12 | `$spacing-11` | 80 |
| `$spacing-05` | 16 | `$spacing-12` | 96 |
| `$spacing-06` | 24 | `$spacing-13` | 160 |
| `$spacing-07` | 32 | | |

v11 has no separate layout tokens. Tokens do not change with screen size; a region may step to a different token at a breakpoint. `$spacing-04` (12 px) is the only value that is not a multiple of 8.

### 3.2 Typography

Product screens use the productive (fixed) type set. Fluid headings must not be placed inside containers ([Type sets](https://carbondesignsystem.com/elements/typography/type-sets/)).

| Token | Size / line height | Weight |
|-------|--------------------|--------|
| `label-01`, `helper-text-01` | 12 / 16 px | 400 |
| `body-compact-01` | 14 / 18 px | 400 |
| `heading-compact-01` | 14 / 18 px | 600 |
| `heading-03` | 20 / 28 px | 400 |
| `heading-04` | 28 / 36 px | 400 |

IBM Plex is licensed under SIL OFL 1.1 ([IBM/plex](https://github.com/IBM/plex)).

### 3.3 Color and themes

| Theme | Background |
|-------|------------|
| White | `#ffffff` |
| Gray 10 | `#f4f4f4` |
| Gray 90 | `#262626` |
| Gray 100 | `#161616` |

- Light themes alternate layers; dark themes step one gray level up per layer. Elevation is shown by layer color, not shadow ([Color](https://carbondesignsystem.com/elements/color/overview/)).
- Contrast: text below 24 px 4.5:1, text 24 px and above 3:1, graphics including charts 3:1, focus 3:1.
- White theme values: `$interactive`, `$focus`, `$button-primary` `#0f62fe`; `$text-primary` `#161616`; `$support-error` `#da1e28` ([@carbon/themes](https://unpkg.com/@carbon/themes/lib/index.js)).
- Token roles stay fixed across themes; only values change. Changing values creates a new theme ([Themes](https://carbondesignsystem.com/elements/themes/overview/)).
- `$ui-01` and `$interactive-01` are v10 names and are not used.

### 3.4 UI shell

| Element | Value | Source |
|---------|-------|--------|
| Header height | 48 px | [Header style](https://carbondesignsystem.com/components/UI-shell-header/style/) |
| Header actions | 48 x 48 px | same |
| Side nav expanded | 256 px | [side-nav.scss](https://raw.githubusercontent.com/carbon-design-system/carbon/main/packages/styles/scss/components/ui-shell/side-nav/_side-nav.scss) |
| Side nav rail | 48 px | same |
| Side nav item height | 32 px, icon 16 px | same |
| Side nav below lg | Off-canvas | same |
| Navigation depth | 2 levels; level 3 becomes page tabs | [Left panel](https://carbondesignsystem.com/components/UI-shell-left-panel/usage/) |

Header utility order from the right: switcher, account, notifications, help, then search. "Skip to main content" is the first focusable element. The hamburger button appears only when the left nav is collapsible ([Header usage](https://carbondesignsystem.com/components/UI-shell-header/usage/)).

### 3.5 Components

| Component | Rules | Source |
|-----------|-------|--------|
| Data table | Rows xs 24, sm 32, md 40, lg 48, xl 64 px; header row matches row size; toolbar 48 px (lg/xl) or 32 px (sm/xs); at most 5 toolbar actions; pagination at bottom; skeleton while loading | [Style](https://carbondesignsystem.com/components/data-table/style/), [Usage](https://carbondesignsystem.com/components/data-table/usage/) |
| Button | One primary per screen; secondary only with a primary; danger never icon-only; label {verb} + {noun}, sentence case; icon right of label; tooltip required for icon-only | [Button](https://carbondesignsystem.com/components/button/usage/) |
| Modal | Critical or blocking tasks only; no nesting; danger modal for irreversible high-impact actions; no vague labels such as "OK" | [Modal](https://carbondesignsystem.com/components/modal/usage/), [Dialog pattern](https://carbondesignsystem.com/patterns/dialog-pattern/) |
| Tile | No elevation, no drop shadow; Carbon has no card component, tiles are the base | [Tile](https://carbondesignsystem.com/components/tile/usage/) |
| Dropdown and inputs | Sizes sm 32, md 40 (default), lg 48 px; one size for all forms on a page; options have no icons | [Dropdown](https://carbondesignsystem.com/components/dropdown/usage/) |

### 3.6 Patterns

| Pattern | Rules | Source |
|---------|-------|--------|
| Empty states | Three types; title, body, primary action; no error codes | [Empty states](https://carbondesignsystem.com/patterns/empty-states-pattern/) |
| Forms | One column; 40 px inputs; 32 px between inputs on pages; labels 1 to 3 words, no colon; placeholder never replaces label; important information not only in tooltips; errors state the problem and the fix | [Forms](https://carbondesignsystem.com/patterns/forms-pattern/) |
| Filtering | Multiple categories stay visible; batch "Apply filters" for slow data | [Filtering](https://carbondesignsystem.com/patterns/filtering/) |
| Loading | Progressive loading for multi-source dashboards: structure and text, then images, then content below the fold, then interactive components | [Loading](https://carbondesignsystem.com/patterns/loading-pattern/) |
| Status indicator | Combine symbol, shape, color, type (page states "at least three" in the main guidance and "at least two" in its accessibility section); 3:1 contrast; same shape in different colors not allowed; outline on yellow and orange in light themes; about 5 to 6 indicators per view | [Status indicator](https://carbondesignsystem.com/patterns/status-indicator-pattern/) |

### 3.7 Data visualization

Carbon separates two dashboard types ([Dashboards](https://www.carbondesignsystem.com/data-visualization/dashboards/)):

| Type | Purpose | Layout rules |
|------|---------|--------------|
| Presentation | KPI status, fixed hierarchy | Most important data top-left, largest area, highest contrast (F pattern); minimal metrics; detail on demand |
| Exploration | Search, sort, filter, drill down, zoom | Same layout, spacing and legend position across charts; one measurement system; linked filters |

Palettes ([Color palettes](https://www.carbondesignsystem.com/data-visualization/color-palettes/)):

- Categorical: 14 colors used in fixed order, starting with Purple 70 `#6929c4`, Cyan 50 `#1192e8`, Teal 70 `#005d5d`.
- Alert: Red 60 `#da1e28`, Orange 40 `#ff832b`, Yellow 30 `#f1c21b`, Green 60 `#198038`.
- Gradients are not supported in Carbon Charts and do not replace sequential palettes.

Axes and legends ([Axes](https://www.carbondesignsystem.com/data-visualization/axes-and-labels/), [Legends](https://www.carbondesignsystem.com/data-visualization/legends/)):

- Bar and area axes start at zero. Missing data is not interpolated. Dates follow the user locale.
- Direct labels are preferred. On dashboards, legends sit at the top or bottom and take at most 30% of chart height.

Library: `@carbon/charts` 1.27.27 was released on 2026-11-05 under Apache-2.0. It collects IBM Telemetry by default and documents an opt-out ([npm](https://www.npmjs.com/package/@carbon/charts), [README](https://unpkg.com/@carbon/charts@1.27.17/README.md)).

### 3.8 Accessibility

- Carbon follows the IBM Accessibility Checklist. IBM Accessibility Requirements v7.3 require WCAG 2.2 A/AA since 2024-10-01, including 2.5.8 Target Size (24 x 24 CSS px minimum) ([IBM Requirements](https://www.ibm.com/able/requirements/requirements/)). Carbon color pages still state WCAG 2.1 AA ([Carbon accessibility](https://carbondesignsystem.com/guidelines/accessibility/overview/)).
- Focus in code: `outline: 2px solid $focus; outline-offset: -2px`, dotted under `prefers-contrast` ([_focus-outline.scss](https://github.com/carbon-design-system/carbon/blob/main/packages/styles/scss/utilities/_focus-outline.scss)).
- Tab order follows DOM order: header, main navigation, content navigation, footer ([Keyboard](https://carbondesignsystem.com/guidelines/accessibility/keyboard/)).
- Test tool: IBM Equal Access Accessibility Checker, as Chrome, Firefox and Edge extensions and as the `accessibility-checker` package for CI ([IBMa/equal-access](https://github.com/IBMa/equal-access)).
- Motion durations range from `fast-01` (70 ms) to `slow-02` (700 ms), with no linear or bounce easing and a reduced-motion alternative ([Motion](https://carbondesignsystem.com/elements/motion/overview/)).

### 3.9 Content

- Sentence case for headings, titles, labels and similar elements. Other rules defer to IBM Style ([Content](https://carbondesignsystem.com/guidelines/content/overview/)).
- IBM Style rules specific to English do not apply to the Indonesian UI; EYD V and the UI glossary replace them.

### 3.10 Tooling and packages

- Figma v11 kits: Carbon Design System, Type Sets, IBM Color Library, IBM UI Icon Library, IBM Pictogram Library. Plugins: Code Connect, Carbon v11 Coverage Plugin (flags non-v11 components, colors and type), Carbon Charts Library Kit (alpha) ([Figma kits](https://carbondesignsystem.com/designing/kits/figma/)).
- Package versions on 2026-11-30, all Apache-2.0 ([npm](https://www.npmjs.com/package/@carbon/react)):

| Package | Version |
|---------|---------|
| `@carbon/react` | 1.121.0 |
| `@carbon/styles` | 1.120.0 |
| `@carbon/themes` | 11.86.0 |
| `@carbon/icons-react` | 11.92.0 |
| `@carbon/charts-react` | 1.27.27 |

- Radius tokens exist in v11: `$border-radius-00`, `-02`, `-04`, `-08`, `-16`, `-24`, `-max` ([@carbon/styles](https://www.npmjs.com/package/@carbon/styles)).

## 4. House rules compared with Carbon

Two facts allow most house rules to stay: token roles are fixed while values may change ([Themes](https://carbondesignsystem.com/elements/themes/overview/)), and radius is a v11 token. The resolution column shows the decision recorded in ADR-0007.

| House rule | Result | Resolution |
|------------|--------|------------|
| Indonesian UI text, English IT and compliance terms | Compatible | Sentence case and {verb} + {noun} in Indonesian ("Unggah dokumen"); glossary of untranslated terms (UI-53) |
| Dark blue, light blue, gradients | Compatible via tokens; gradients partly conflict | Blues as token values or theme zoning via `data-carbon-theme` ([Themes code](https://carbondesignsystem.com/elements/themes/code/)); gradients on decorative brand surfaces only (D3, D4) |
| Near-square controls, about 4 px radius | Compatible via token | `$border-radius-04` on tiles, buttons, fields, modals (D1) |
| Small colored square marker plus plain text for status | Partial conflict | Different shape or icon per status, 1 px outline on light colors, text always present (D6, UI-39 to UI-41) |
| Thin themed scrollbar, blue thumb | Compatible via customization | Thumb from a token value with 3:1 contrast; test per browser engine (UI-22) |
| No em dash | Compatible | No conflicting Carbon rule found (UI-54) |
| Icon and tooltip on every button and menu item | Partial conflict | Icon on buttons and nav items, right of label; tooltip required only for icon-only buttons; dropdown options excluded (D5, UI-29, UI-30) |
| Collapsible left panel | Compatible | Side nav 256 px / rail 48 px; hamburger shown because the panel collapses (UI-25) |
| Confirmation dialog for every impactful action | Partial conflict | Danger modal for irreversible actions; transactional modal for move, reassign, import, share; buttons name the action (UI-36 to UI-38) |
| No shadows, glows, accent stripes, grid motifs | Compatible with one exception | Carbon uses `box-shadow: 0 2px 6px $shadow` on floating elements ([_box-shadow.scss](https://raw.githubusercontent.com/carbon-design-system/carbon/main/packages/styles/scss/utilities/_box-shadow.scss)); replaced by border plus layer color (D2) |
| Mockups read like production | Compatible | Matches empty state and skeleton loading guidance (UI-55) |
| Firefox, Chrome, Safari, Edge, Android, iPhone | Compatible, not verified | Carbon browser matrix not found; manual checks required (UI-61) |

## 5. Documentation structure adopted

Carbon documents each component in four tabs: Usage, Style, Code, Accessibility. The Accessibility tab carries a test status statement ([Button](https://carbondesignsystem.com/components/button/usage/)). Snupe uses the same structure:

| Artifact | File |
|----------|------|
| Normative rules | [standard.md](../standard.md) |
| Screen spec template | [screen-spec-template.md](../screen-spec-template.md) |
| Component doc template (four tabs) | [component-doc-template.md](../component-doc-template.md) |
| Compliance checklist | [checklist.md](../checklist.md) |
| Deviations | [ADR-0007](../../../adr/0007-adopt-carbon-with-deviations.md) |

## 6. Gaps and open items

| ID | Gap | Impact | Action |
|----|-----|--------|--------|
| G-01 | Data visualization accessibility page failed to load twice | Chart keyboard model, ARIA behavior and approved textures unverified | Recheck before the first chart screen |
| G-02 | 2x Grid implementation page failed to load | When to use wide, narrow or condensed gutters comes from code only | Recheck; UI-02 is provisional |
| G-03 | No official Carbon page on corner radius or elevation | Square default is observed, radius tokens come from `@carbon/styles` | Accepted in ADR-0007 |
| G-04 | Focus token values for Gray 90 and Gray 100 partly extracted; theme suffix mapping in the minified bundle is inferred | Dark theme focus color may differ | Verify in T-1.5.00 |
| G-05 | Not researched: modal widths in px, scrollbar rules, browser support matrix, number and date formats, Breadcrumb, Tooltip, Overflow menu, standalone Pagination | Rules for these items rely on house decisions | Research before the screens that use them |
| G-06 | Per-component status in `@carbon/ibm-products` (Datagrid, PageHeader, SidePanel, Tearsheet) not confirmed; unreleased components are canary behind feature flags ([README](https://unpkg.com/@carbon/ibm-products@2.94.0/README.md)) | Using canary components may break on upgrade | Use `@carbon/react` only until status is confirmed |
| G-07 | Carbon site inconsistencies: status indicator threshold "three" and "two"; Cyan 100 shows the same value as Purple 100 | Ambiguous rules | Threshold set to three (D6); verify Cyan 100 from the package |
| G-08 | Default shape of the Carbon Tag component not verified | Radius override may not apply | Verify in T-1.5.00 |
| G-09 | Carbon Charts telemetry opt-out mechanism not tested | Data could reach IBM from customer deployments | Disable and test in T-1.5.00 (D8) |

## 7. Conclusions

- Carbon works as a system of token roles. As long as roles stay fixed and only values change, the Snupe brand blues, 4 px radius and shadow-free surfaces remain Carbon-conformant and do not require a fork.
- The conflicts came from house rules that applied too broadly. Carbon gives accessibility reasons for narrowing them, and ADR-0007 records each narrowed rule so it can be audited.
- For dashboards, the largest compliance risk is data visualization: chart accessibility guidance is unverified (G-01), gradients conflict with Carbon palettes, and Carbon Charts sends telemetry by default (G-09). Resolve these before the first chart screen ships.
