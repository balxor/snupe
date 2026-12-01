# dashboard: Dashboard keamanan

- Task: T-1.5.0x (to be assigned when M1.5 tasks are refined)
- Route: `/`
- Persona: analyst, risk_owner, tenant_admin
- Dashboard type: presentation (UI-42)
- Requirements: FR-009, FR-012
- Mockup: [../mockups/dashboard/Dashboard.dc.html](../mockups/dashboard/Dashboard.dc.html)

## Purpose
The user sees the current security posture of all projects in one tenant and decides which findings or failed scans need action first.

## Shell
- Side nav item active: Dashboard
- Breadcrumb: Beranda / Dashboard
- Page title (`heading-04`): Dashboard keamanan
- Subtitle (`body-compact-01`, `$text-secondary`): "Data terakhir diperbarui <date time>"

## Grid per breakpoint

| Region | sm (4) | md (8) | lg (16) | xlg (16) | max (16) | Gutter |
|--------|--------|--------|---------|----------|----------|--------|
| Filter bar | 4 | 8 | 16 | 16 | 16 | wide |
| KPI primary tile | 4 | 8 | 8 | 8 | 8 | wide (16 px between tiles) |
| KPI secondary tiles (3) | 4 each | 4 each | 4 each | 4 each | 4 each | wide |
| Severity chart, trend chart | 4 each | 8 each | 8 each | 8 each | 8 each | wide |
| Finding terbaru table | 4 | 8 | 16 | 11 | 11 | narrow |
| Scan terbaru list | 4 | 8 | 16 | 5 | 5 | narrow |

## Mobile (below 672 px)

| Element | Behaviour |
|---------|-----------|
| Header | Menu, product mark, search icon button, notifications, account. Tenant name, search field, help and app switcher hidden |
| Side nav | Off-canvas overlay 280 px from the menu button, with a scrim that closes it; labels always shown |
| Page padding | 16 px; gap between regions 16 px |
| Page controls | Period switcher, project selector and primary action wrap and share the full width |
| KPI tiles | One column; primary number 42 px; sparkline scales to the tile width |
| Charts | One column; legend rows 44 px high |
| Finding terbaru | Table replaced by a stacked list: severity, status, time, rule, file, project per item |
| Touch targets | Icon buttons, nav items, legend rows and pagination at least 44 x 44 px |
| Overflow | No horizontal page scroll at 320 px; grids use `minmax(min(100%, N), 1fr)` |

Mobile mockup: [../mockups/dashboard/DashboardMobile.dc.html](../mockups/dashboard/DashboardMobile.dc.html)

## Region map (priority order, F pattern, UI-43)
1. Page header: title, project count and freshness; right side: period segmented control (7, 30, 90 hari), project selector, primary action "Jalankan scan".
2. Status notification: new critical findings since yesterday, with "Tinjau sekarang".
3. KPI primary: open critical and high findings, 54 px number, delta with direction icon and text, sparkline.
4. KPI secondary: failed gates, time to fix high (each with sparkline), scan coverage with progress bar.
5. Severity posture (stacked bar plus selectable legend) and 12-week trend (line and area, hover tooltip).
6. Latest findings table, filtered by the selected severity.
7. Latest scans list, running scan with progress.

## Components

| Region | Carbon component | Size / variant | Notes |
|--------|------------------|----------------|-------|
| Header | UI shell header | 48 px, `$border-subtle` bottom | Menu button, product mark (gradient allowed, UI-14), search field, help, notifications, account, app switcher; icon-only buttons have tooltips |
| Side nav | UI shell side nav | 248 px, rail 56 px | Two groups (Keamanan, Konfigurasi) with item counts; active item by `$layer-selected` background and weight 600, no accent stripe |
| Period | Content switcher | md (40 px) | 7, 30, 90 hari; changes KPI values and sparklines |
| Primary action | Button primary | md (40 px) | "Jalankan scan", icon right of label; opens the scan dialog (transactional modal) |
| Status notification | Inline notification (low contrast) | n/a | Status icon plus text on `$layer-01`; no colored side bar |
| KPI tiles | Tile | `$layer-01` on `$background` (Gray 10 base) | No shadow, radius 4 px; sparkline 2 px line, no fill, no gradient |
| Severity posture | Stacked bar plus legend buttons | 12 px bar, 40 px legend rows | Legend rows are toggle buttons (`aria-pressed`) that filter the findings table; unselected segments fade to 25% |
| Trend chart | Line chart with area | 200 px | Categorical color 1 (`#6929c4`), area at 12% opacity (solid, no gradient), axis from 0, hover tooltip and point marker, data table link |
| Finding terbaru | DataTable | 56 px rows (two-line cell), toolbar 48 px | Columns: Severity, Rule dan lokasi (mono, two lines), Project, Status, Ditemukan (relative time, absolute in tooltip); actions Hapus filter, Ekspor, Lihat semua; pagination |
| Scan terbaru | Structured list | n/a | Status icon per state; running scan shows progress bar and current analyzer |

## Tokens
Theme `snupe-light`. Background `$background`; regions on `$layer-01`; table header `$layer-accent-01`; borders `$border-subtle-01`. Interactive and focus use the brand dark blue (value from T-1.5.00, mockup uses `#0b3c8c`). Spacing between regions `$spacing-05` (16 px); page padding `$spacing-06` top, `$spacing-07` sides.

## States

| State | What the user sees |
|-------|--------------------|
| Loading | Skeleton tiles, skeleton chart areas, DataTable skeleton (UI-45); structure and text first, charts after |
| Empty (no scans yet) | Left-aligned empty state: "Belum ada scan", body explaining how to connect a repository, primary action "Hubungkan repository" |
| Error | Inline error notification per region with "Coba lagi" action; other regions stay visible |
| No permission | Regions the role cannot read are hidden; a note links to request access |
| Partial data | Warning notification: "<n> analyzer gagal pada scan terakhir" with link to scan detail |

## Interactions
- Period and project apply to all regions; the selected period stays visible in the content switcher.
- Selecting a severity in the posture legend filters the findings table; "Hapus filter" clears it.
- Hovering the trend chart shows the week and value; the same data is available as a table.
- KPI primary "Lihat finding" opens the Finding list filtered to critical and high, state open.
- Chart bars and table rows drill down to the Finding list or finding detail.
- "Jalankan scan" opens a transactional modal to pick project and branch (UI-37).
- Side nav collapses to a 48 px rail from the header menu button; below 1056 px it is off-canvas.

## Content
All strings as in the mockup. English terms per the glossary: Dashboard, Finding, Scan, Rule, Project, Branch, Merge request, Critical, High, Medium, Low, Info, Open, Confirmed, Triage, Accepted risk, SLA. Dates "30 Nov 2026 21.12"; numbers "1.284", "6,2 hari".

## Accessibility
- Tab order: skip link, header, side nav, filters, primary action, KPI links, charts, table, scan list.
- Landmarks: `header`, `nav` (Navigasi utama), `nav` (Breadcrumb), `main#konten`, labelled `section`s.
- Initial focus: skip link on first Tab.
- Charts: every chart has a data table view.

## Verification
- [ ] checklist.md passed
- [ ] Equal Access Checker: 0 violations
- [ ] Checked at 320, 672, 1056, 1584 px
- [ ] Checked in Chrome, Edge, Firefox, Safari, iOS Safari, Android Chrome
