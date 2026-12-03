---
trigger: glob
globs: "frontend/**"
description: Warm Paper design tokens, 60cm readability, and anti-slop guardrails for frontend code.
---
- Follow `docs/DESIGN_SYSTEM.md`: `#FAF7F2` background, `#1C1917` charcoal ink, `#C85A32` terracotta chords/accents, flat 1px `#E7E2D8` borders.
- Enforce at least 48px touch targets on all interactive controls and 60cm-legible lyrics with tabular/monospace chord alignment.
- Render chord diagrams procedurally via SVG/Canvas (zero remote PNGs, zero WebViews).
- Never add gradients, neon accents, drop shadows, loading spinners for local SQLite data, or gamification (streaks/XP).
- Use `package:material_ui/material_ui.dart` (Flutter 3.50 standalone package) instead of the deprecated `package:flutter/material.dart`.