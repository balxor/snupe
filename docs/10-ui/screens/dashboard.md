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

## Region map (priority order, F pattern, UI-43)
1. KPI primary: open critical and high findings. Largest number (54 px), top-left.
2. KPI secondary: failed gates (7 days), median time to fix high, scanned projects.
3. Severity distribution and 12-week trend of open findings.
4. Latest findings table.
5. Latest scans list.

## Components

| Region | Carbon component | Size / variant | Notes |
|--------|------------------|----------------|-------|
| Header | UI shell header | 48 px | Menu button, product mark (gradient allowed, UI-14), search, help, notifications, account, app switcher; icon-only buttons have tooltips |
| Side nav | UI shell side nav | 256 px, rail 48 px | 8 items with icons; active item by background `$layer-selected` and weight 600, no accent stripe |
| Primary action | Button primary | lg (48 px) | "Jalankan scan", icon right of label; opens the scan dialog (transactional modal) |
| Filters | Dropdown | md (40 px) | Periode, Project, Branch; "Atur ulang filter" tertiary button; applied filters shown in one line below |
| KPI tiles | Tile | `$layer-01` | No shadow, radius 4 px |
| Severity chart | Simple bar (horizontal) | n/a | Status tokens and shapes from UI-41; "Tampilkan sebagai tabel" link |
| Trend chart | Simple bar | n/a | Categorical color 1 (`#6929c4`), axis from 0, insight in title, data table link |
| Finding terbaru | DataTable | md rows (40 px), toolbar 48 px | Columns: Severity, Rule (mono), Project, File (mono), Status, Ditemukan; actions Ekspor and Lihat semua; pagination |
| Scan terbaru | Structured list | n/a | Status icon per state: lolos, gagal, sedang berjalan, selesai sebagian |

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
- Filters apply to all regions; applied filters stay visible.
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
