---
name: modern-minimalist-ui
description: >-
  Guides designing and implementing a clean, calm, modern minimalist UI tailored
  for long exam practice sessions. Use when building pages, layouts, components,
  styling, themes, or polishing UX and accessibility in the frontend.
---

# Modern Minimalist UI

Design a calm, distraction-free interface built for focused CPNS exam practice. Clarity and readability beat visual decoration.

## Core Principles

1. **Hierarchy through space and type**: Separate sections with generous whitespace, subtle borders, and clear typography—not heavy shadows, loud gradients, or nested card boxes.
2. **One primary accent color**: Use neutral surfaces for 90% of the screen, one calm primary accent (e.g., indigo or slate-blue) for active states and primary CTAs, and restrained semantic colors for status (answered, flagged, correct, wrong).
3. **Calm exam mode**: During an active exam/tryout, hide marketing clutter, popups, and unnecessary animations. Keep only:
   - Timer (sticky, subtle warning color when time is low)
   - Current question & options (generous line height, comfortable reading width `max-w-3xl`)
   - Question navigator grid (clear status: unanswered, answered, flagged/ragu-ragu)
   - Previous / Flag / Next / Submit controls
4. **Clear typography**: Use crisp sans-serif UI text (e.g., `Inter` or `Plus Jakarta Sans`) and `tabular-nums` for timers, scores, and question numbers so digits never jitter.
5. **Responsive & accessible**:
   - Mobile-first layout; collapse the question navigator into a clean drawer/sheet on small screens.
   - Maintain WCAG AA contrast (`>= 4.5:1`), visible keyboard focus rings, and touch targets `>= 44px`.
   - Support keyboard shortcuts during exam mode (`A–E` to pick option, `ArrowLeft`/`ArrowRight` to navigate, `F` to flag) without hijacking form inputs.
6. **Subtle micro-interactions**: Keep transitions short (`150–200ms`). Respect `prefers-reduced-motion`. Always include clean loading, empty, and error states.
7. **Theme tokens**: Define colors, spacing, and radii once as CSS variables / theme tokens. See [design-tokens.md](./references/design-tokens.md) for the default light/dark palette and component guidelines.

## Avoid

- Heavy drop shadows, neon/glow effects, or cluttered gradients
- Rainbow badges or flashing timer animations
- Deeply nested cards (border inside border inside border)
- Wall-to-wall dense text without line-height or breathing room
- Placing destructive/submit actions visually identical to "Next"

## UI Check Before Done

- [ ] Does the screen have one obvious primary action?
- [ ] Are timer and question numbers using `tabular-nums`?
- [ ] Do both desktop (`1280px`) and mobile (`375px`) look balanced without horizontal scroll?
- [ ] Are focus states, contrast, and light/dark readability solid?
