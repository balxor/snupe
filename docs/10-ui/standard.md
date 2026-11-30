# UI Standard (Carbon v11 based)

Normative rules for every screen of the Snupe web UI. Key words MUST, SHOULD and MAY follow RFC 2119. Basis: IBM Carbon Design System v11 with the approved deviations in [ADR-0007](../../adr/0007-adopt-carbon-with-deviations.md). Background research: [research/carbon-research-2026-11.md](research/carbon-research-2026-11.md).

Reference versions (2026-11-30): `@carbon/react` 1.121.0, `@carbon/styles` 1.120.0, `@carbon/themes` 11.86.0, `@carbon/icons-react` 11.92.0, `@carbon/charts-react` 1.27.27. All Apache-2.0. IBM Plex is OFL-1.1.

Rule IDs (`UI-xx`) are referenced by the checklist and by review comments.

## 1. Foundations

### Grid

| ID | Rule |
|----|------|
| UI-01 | Layout MUST use the Carbon 2x Grid: sm 320 px (4 columns, margin 0), md 672 px (8 columns, margin 16 px), lg 1056 px, xlg 1312 px (16 columns, margin 16 px), max 1584 px (16 columns, margin 24 px). |
| UI-02 | Default gutter mode is wide (32 px). Data-dense regions MAY use `cds--css-grid--narrow`; image or tile mosaics MAY use `cds--css-grid--condensed`. |
| UI-03 | Every dimension (column span, row height, box, margin, padding) MUST be a multiple of the 8 px mini unit, except values from Carbon tokens. |
| UI-04 | Dashboards MUST use fluid columns: items scale with width; the number of items per row changes only at breakpoints. |
| UI-05 | No horizontal page scroll at 320 px width. Wide tables scroll inside their container. |

### Spacing

| ID | Rule |
|----|------|
| UI-06 | Spacing MUST use `$spacing-01` (2 px) to `$spacing-13` (160 px). No raw px values in styles. |
| UI-07 | Spacing between form fields on pages: `$spacing-07` (32 px). In modals and side panels: `$spacing-05` to `$spacing-06` (16 to 24 px). |

### Typography

| ID | Rule |
|----|------|
| UI-08 | Use the productive (fixed) type set only. Fluid/expressive tokens are not used in the product UI. |
| UI-09 | Default text: `body-compact-01` (14/18). Labels and helper text: `label-01`, `helper-text-01` (12/16). Page title: `heading-04` (28/36). Section title: `heading-03` (20/28). Card and table titles: `heading-compact-01` (14/18, 600). |
| UI-10 | Font: IBM Plex Sans, IBM Plex Mono for code, hashes, file paths, rule IDs and fingerprints. Fonts self-hosted, not loaded from a CDN. |

### Color and theme

| ID | Rule |
|----|------|
| UI-11 | Colors MUST come from Carbon tokens (`$background`, `$layer-01..03`, `$text-primary`, `$interactive`, `$support-*` and others). No raw hex in component styles. |
| UI-12 | Themes: `snupe-light` (based on White) and `snupe-dark` (based on Gray 100). Brand values override token values only; token roles do not change (ADR-0007). |
| UI-13 | Brand: dark blue and light blue are applied as values of `$interactive`, `$button-primary`, `$background-brand`, `$focus`, `$border-interactive`, `$link-primary` per theme. Exact values in `web/src/theme/tokens.ts` (task T-1.5.00). |
| UI-14 | Gradients MAY be used only on decorative brand surfaces (login background, product mark area in the header). Gradients MUST NOT be used in charts, tables, status, buttons, text or data regions. Text on a gradient MUST pass contrast at both ends of the gradient. |
| UI-15 | Contrast: text below 24 px 4.5:1; text 24 px and above 3:1; icons, borders of inputs, focus, chart elements and status markers 3:1. |
| UI-16 | Depth is shown by layer color (`$layer-01`, `$layer-02`, `$layer-03`), never by shadow. |

### Shape and elevation

| ID | Rule |
|----|------|
| UI-17 | Tiles, buttons, inputs, dropdowns, tags and modals use `$border-radius-04` (4 px). No pill shapes. |
| UI-18 | No `box-shadow`, glow, accent stripes, decorative lines or grid motifs. Floating elements (menus, dropdown lists, tooltips, popovers) use a 1 px `$border-subtle` border plus a higher layer color instead of the Carbon shadow. |
| UI-19 | Focus: 2 px solid `$focus` outline, offset -2 px (Carbon default). The `blurred` focus variant is not used. |

### Icons and motion

| ID | Rule |
|----|------|
| UI-20 | Icons from `@carbon/icons-react`. Size 16 px in controls and nav, 20 px in headers and empty states. Touch targets at least 44x44 px on mobile; pointer targets at least 24x24 px (WCAG 2.5.8). |
| UI-21 | Motion uses Carbon duration tokens (`fast-01` 70 ms to `slow-02` 700 ms) with productive easing. All motion respects `prefers-reduced-motion`. |
| UI-22 | Scrollbars: thin, thumb in `$interactive` (or a token value meeting 3:1 against the track), no arrow buttons. Implement with `scrollbar-width`/`scrollbar-color` and `::-webkit-scrollbar` and test in every target browser. |

## 2. UI shell

| ID | Rule |
|----|------|
| UI-23 | Header 48 px, `$background`, bottom border `$border-subtle`. Utility icons from right to left: switcher, account, notifications, help; search to their left. |
| UI-24 | "Lewati ke konten utama" skip link is the first focusable element. |
| UI-25 | Left panel: Carbon side nav, 256 px expanded, 48 px rail when collapsed, collapsible by the header menu button. Below lg the side nav goes off-canvas. Maximum two navigation levels; a third level becomes tabs on the page. |
| UI-26 | Every navigation item has an icon and opens a working screen. No placeholder screens. |

## 3. Components

| ID | Rule |
|----|------|
| UI-27 | Components come from `@carbon/react`. A custom component is allowed only when Carbon has none; it gets a component doc ([component-doc-template.md](component-doc-template.md)) before use. |
| UI-28 | One primary button per screen or dialog. Secondary only next to a primary. Button labels are verb + noun in sentence case ("Jalankan scan", "Ekspor laporan"). |
| UI-29 | Every button and menu item has an icon. On labelled buttons the icon sits right of the label. Dropdown, combo box and multiselect options have no icons. |
| UI-30 | Icon-only buttons MUST have a tooltip with the action name. Labelled buttons MAY have a tooltip, and a tooltip MUST NOT be the only place where information appears. Danger buttons are never icon-only. |
| UI-31 | Forms on one page use one input size: md 40 px by default. Labels 1 to 3 words, no colon, placeholder never replaces the label. Mark the minority of fields as "(opsional)" or "(wajib)". Validate on blur; errors say what is wrong and how to fix it. |
| UI-32 | Data table: default row size md (40 px); header row matches row size; toolbar 48 px for lg/xl rows and 32 px for sm/xs; at most 5 toolbar actions; batch action bar on selection; pagination at the bottom; skeleton while loading. |
| UI-33 | Cards are Carbon tiles: no shadow, `$layer-01` on `$background`, radius per UI-17. |
| UI-34 | No nested modals. Modal sizes: xs, sm, md, lg (Carbon). |
| UI-35 | Notifications: inline for page or form context, toast (top right) for background events, actionable when one action is needed. Error toasts do not auto-dismiss. |

## 4. Patterns

### Confirmation dialogs

| ID | Rule |
|----|------|
| UI-36 | Irreversible actions (delete, close permanently, revoke token, remove tenant) MUST open a Carbon danger modal. Title and danger button name the action and the object ("Hapus kebijakan ‘Default gate’?", button "Hapus kebijakan"). |
| UI-37 | Other impactful actions (move, reassign, import, share, change state of many findings, rule pack promotion) MUST open a transactional modal with the same naming rule. |
| UI-38 | Dialog buttons never read "OK" or "Ya". After closing, focus returns to the element that opened the dialog. |

### Status indicators

| ID | Rule |
|----|------|
| UI-39 | Status MUST combine at least three of: shape, icon symbol, color, text label. The text label is always present. |
| UI-40 | Each status has its own shape or icon. The same shape in different colors is not allowed. Markers have no pill background. Light colors (yellow, orange) have a 1 px outline in light theme. |
| UI-41 | Standard set for Snupe (icons from `@carbon/icons-react`): |

| Meaning | Icon | Token | Used for |
|---------|------|-------|----------|
| Critical | `ErrorFilled` (circle) | `$support-error` | severity critical |
| High | `WarningAltFilled` (triangle) | `$support-error` | severity high |
| Medium | `WarningFilled` (diamond-like) | `$support-warning` | severity medium |
| Low | `InformationSquareFilled` (square) | `$support-info` | severity low |
| Info | `Information` (outline) | `$text-secondary` | severity info |
| Success / fixed / pass | `CheckmarkFilled` | `$support-success` | gate pass, fixed |
| In progress | `InProgress` | `$support-info` | scan running |
| Failed | `ErrorOutline` | `$support-error` | scan failed |
| Partial | `Incomplete` | `$support-warning` | scan partial |

Icon names are to be checked against the installed `@carbon/icons-react` version in T-1.5.00 `[VERIFY]`.

### Dashboards

| ID | Rule |
|----|------|
| UI-42 | Each dashboard declares its type: presentation (KPI status, fixed hierarchy) or exploration (filter, sort, drill down, linked charts). |
| UI-43 | The most important metric is top-left, largest and highest contrast (F reading pattern). |
| UI-44 | Global filters (time range, project, branch) sit in one bar above the content and apply to all linked charts. Applied filters remain visible. |
| UI-45 | Every region has loading (skeleton), empty and error states. Dashboards load progressively: structure and text first, then charts. |
| UI-46 | Empty states are left-aligned with title, body and a primary action; no error codes, no humour. |

## 5. Data visualization

| ID | Rule |
|----|------|
| UI-47 | Charts use `@carbon/charts-react` with telemetry disabled (see UI-52). |
| UI-48 | Categorical colors follow the Carbon 14-color palette in its fixed order. One color per dataset, the same across the whole dashboard. Severity charts use the status tokens of UI-41 instead. |
| UI-49 | No gradients in charts. Sequential data uses Carbon sequential palettes. |
| UI-50 | Bar and area axes start at zero. Missing data is never interpolated. Dates use Indonesian locale formats. |
| UI-51 | Prefer direct labels over legends. When a legend is needed it sits at the top or bottom, in the same position for all charts of a dashboard, and takes at most 30% of chart height. Every chart offers a data table view. |
| UI-52 | Carbon Charts telemetry MUST be disabled in all builds (opt-out as documented in the `@carbon/charts` README). Customer deployments are self-hosted and must not send data to third parties (guardrails). |

## 6. Content

| ID | Rule |
|----|------|
| UI-53 | UI text in Indonesian (EYD V), sentence case. Terms in [glossary-ui.md](glossary-ui.md) stay in English. |
| UI-54 | No em dash or en dash in UI text. Use a comma, colon or parentheses. Ranges use "sampai" or a hyphen without spaces. |
| UI-55 | Text reads like a production system: no "contoh", "demo", "sample", "mockup", "lorem ipsum", and no on-screen explanations of how the screen was built. Sample data in mockups is realistic (real-looking repository names, rule IDs, dates). |
| UI-56 | Product voice: short, direct, neutral (Microsoft-like). Errors state what happened and what to do. |
| UI-57 | Numbers use Indonesian separators (1.234,5). Dates: "30 Nov 2026 09.04" in tables, ISO 8601 in exports and API. |

## 7. Accessibility

| ID | Rule |
|----|------|
| UI-58 | Target WCAG 2.2 AA (IBM Accessibility Requirements v7.3). |
| UI-59 | Tab order follows DOM order: skip link, header, side nav, page content. Landmarks labelled. |
| UI-60 | IBM Equal Access Accessibility Checker (`accessibility-checker`) runs in CI on every screen with zero violations. |

## 8. Browsers and devices

| ID | Rule |
|----|------|
| UI-61 | Supported: latest two versions of Chrome, Edge, Firefox, Safari (macOS, iOS); Chrome on Android. Every screen is checked at 320, 672, 1056 and 1584 px widths. |

## 9. Deviations from Carbon

Approved deviations are listed in ADR-0007. Any new deviation needs an ADR before use.
