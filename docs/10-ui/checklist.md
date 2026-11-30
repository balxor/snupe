# UI Compliance Checklist

Copy into every PR that changes the UI. Each item is yes or no; "no" needs a reason and a rule ID.

## Foundations
- [ ] All dimensions are multiples of 8 px or Carbon tokens (UI-03)
- [ ] Grid spans per breakpoint match the screen spec (UI-01, UI-02)
- [ ] No horizontal page scroll at 320 px (UI-05)
- [ ] Only `$spacing-*` tokens, no raw px (UI-06)
- [ ] Only productive type tokens (UI-08, UI-09)
- [ ] All colors from tokens, no raw hex (UI-11)
- [ ] Gradients only on decorative brand surfaces (UI-14)
- [ ] Contrast 4.5:1 text, 3:1 graphics and status (UI-15)
- [ ] Radius `$border-radius-04`, no pills (UI-17)
- [ ] No box-shadow, glow, accent stripes or grid motifs (UI-18)

## Shell and components
- [ ] Header 48 px, skip link first (UI-23, UI-24)
- [ ] Side nav collapsible, max two levels, every item works (UI-25, UI-26)
- [ ] One primary button per screen and dialog (UI-28)
- [ ] Every button and menu item has an icon; icon-only buttons have tooltips (UI-29, UI-30)
- [ ] One input size per form; labels follow UI-31
- [ ] Data table sizes, toolbar and pagination follow UI-32
- [ ] No nested modals (UI-34)

## Patterns
- [ ] Irreversible actions use a danger modal; other impactful actions a transactional modal (UI-36, UI-37)
- [ ] Dialog buttons name the action, focus returns to trigger (UI-38)
- [ ] Status uses distinct shape or icon, color and text (UI-39, UI-40, UI-41)
- [ ] Every region has loading, empty and error states (UI-45)

## Data visualization
- [ ] Categorical palette in Carbon order, one color per dataset (UI-48)
- [ ] No gradients in charts; bar/area axes start at zero (UI-49, UI-50)
- [ ] Legend position consistent; data table view available (UI-51)
- [ ] Carbon Charts telemetry disabled (UI-52)

## Content
- [ ] Indonesian, sentence case, glossary respected (UI-53)
- [ ] No em dash or en dash (UI-54)
- [ ] No demo, sample, "contoh" or mockup wording; realistic data (UI-55)
- [ ] Number and date formats per UI-57

## Accessibility and browsers
- [ ] Equal Access Checker: 0 violations (UI-60)
- [ ] Tab order and landmarks correct (UI-59)
- [ ] `prefers-reduced-motion` respected (UI-21)
- [ ] Checked at 320, 672, 1056, 1584 px in Chrome, Edge, Firefox, Safari, iOS Safari, Android Chrome (UI-61)
