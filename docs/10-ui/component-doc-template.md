# Component Doc Template

Only for custom components (UI-27) or for project-specific usage rules of a Carbon component. Copy to `docs/10-ui/components/<component>.md`. Structure mirrors the Carbon site tabs.

```markdown
# <Component name>

- Status: draft | approved | deprecated
- Base: @carbon/react <Component> | custom
- Owner: <team or person>

## Usage
- When to use / when not to use
- Variants and sizes
- Content rules (label length, sentence case, glossary terms)
- Behaviour (states, interaction, responsive behaviour)
- Do / Don't with screenshots

## Style
- Anatomy (numbered parts)
- Tokens per part and per theme (color, layer, border, radius `$border-radius-04`)
- Spacing (`$spacing-*`), type tokens
- Visual states: default, hover, active, focus, disabled, invalid, read-only
- Sizes in px and rem

## Code
- Import path and props
- Example
- Token overrides applied
- Tests (unit, visual)

## Accessibility
- Keyboard map
- Focus behaviour
- Roles and ARIA attributes
- Screen reader announcements (including loading)
- Test status table:

| Check | Status |
|-------|--------|
| Keyboard | tested / not tested |
| Screen reader (NVDA, VoiceOver) | tested / not tested |
| Equal Access Checker | 0 violations |
| Contrast | passed |
```
