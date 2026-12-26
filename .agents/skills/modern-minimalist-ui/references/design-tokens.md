# Design Tokens Reference (Modern Minimalist)

Default neutral, calm palette suited for long reading sessions. Adjust the primary accent if the project chooses a different brand color, but keep the neutral ratio (~90% neutral, ~10% accent/semantic).

## Light Mode

| Role | Token | Suggested Hex | Notes |
| --- | --- | --- | --- |
| App background | `--bg` | `#F8FAFC` | Soft off-white, reduces eye strain |
| Surface / Card | `--surface` | `#FFFFFF` | Flat surface with 1px border |
| Subtle surface | `--surface-muted` | `#F1F5F9` | Selected neutral states, pills |
| Border | `--border` | `#E2E8F0` | Hairline dividers |
| Text primary | `--text` | `#0F172A` | High contrast headings & question text |
| Text secondary | `--text-muted` | `#475569` | Labels, metadata, explanations |
| Primary accent | `--accent` | `#2563EB` | Active option border, primary CTA |
| Accent subtle | `--accent-soft` | `#EFF6FF` | Selected option background |
| Answered | `--status-answered` | `#0F766E` | Calm teal |
| Flagged (Ragu) | `--status-flagged` | `#B45309` | Muted amber |
| Correct | `--status-correct` | `#15803D` | Review mode only |
| Wrong / Danger | `--status-danger` | `#B91C1C` | Review mode, low timer, submit warn |

## Dark Mode

| Role | Token | Suggested Hex |
| --- | --- | --- |
| App background | `--bg` | `#0B1120` |
| Surface / Card | `--surface` | `#111827` |
| Subtle surface | `--surface-muted` | `#1E293B` |
| Border | `--border` | `#1F2937` |
| Text primary | `--text` | `#F8FAFC` |
| Text secondary | `--text-muted` | `#94A3B8` |
| Primary accent | `--accent` | `#60A5FA` |
| Accent subtle | `--accent-soft` | `#172554` |

## Spacing, Radius & Typography

- **Font**: `Plus Jakarta Sans` or `Inter` (fallback: system sans-serif).
- **Numbers**: `font-variant-numeric: tabular-nums` on timers, question grid, and score tables.
- **Question reading column**: `max-w-3xl` (`~768px`), body `16px–17px`, `line-height: 1.65`.
- **Border radius**: `8px` for inputs/buttons, `12px` for cards/panels, `9999px` for small status dots/pills.
- **Elevation**: Prefer `1px solid var(--border)` over box shadows. Reserve soft shadows only for modals/drawers.
