# Screen Spec Template

Copy to `docs/10-ui/screens/<screen-id>.md`. One file per screen.

```markdown
# <screen-id>: <Screen title as shown in UI>

- Task: T-x.y.zz
- Route: /p/{project}/findings
- Persona: analyst | developer | tenant_admin | risk_owner
- Dashboard type: presentation | exploration | n/a
- Requirements: FR-xxx

## Purpose
One sentence: what the user decides or does on this screen.

## Shell
- Side nav item active: <item>
- Breadcrumb: <level 1> / <level 2>
- Page title (heading-04): <text>

## Grid per breakpoint
| Region | sm (4) | md (8) | lg (16) | xlg (16) | max (16) | Gutter |
|--------|--------|--------|---------|----------|----------|--------|
| KPI row | 4 | 4 each | 4 each | 4 each | 4 each | wide |
| Main table | 4 | 8 | 16 | 12 | 12 | narrow |

## Region map (priority order, F pattern)
1. <region>: <why it is first>
2. ...

## Components
| Region | Carbon component | Size / variant | Notes |
|--------|------------------|----------------|-------|
| Main table | DataTable | md rows, 48 px toolbar | batch actions: Ubah state, Ekspor |

## Tokens
Theme, layers per region, spacing between regions, type tokens used.

## States
| State | What the user sees |
|-------|--------------------|
| Loading | Skeleton for table and KPI tiles |
| Empty | Title, body, primary action |
| Error | Inline notification, retry action |
| No permission | Message and link to request access |
| Partial data | Warning notification naming the failed analyzer |

## Interactions
- Filters and which regions they affect
- Drill down targets
- Actions and their confirmation dialog type (UI-36, UI-37)

## Content
All visible strings, in Indonesian, with English glossary terms. Realistic sample data.

## Accessibility
- Tab order
- Landmarks
- Initial focus
- Chart alternatives (data table view)

## Verification
- [ ] checklist.md passed
- [ ] Equal Access Checker: 0 violations
- [ ] Checked at 320, 672, 1056, 1584 px
- [ ] Checked in Chrome, Edge, Firefox, Safari, iOS Safari, Android Chrome
```
