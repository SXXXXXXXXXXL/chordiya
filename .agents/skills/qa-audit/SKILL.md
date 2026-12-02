---
name: qa-audit
description: Runs an independent end-to-end verification pass covering unit tests, API contract compliance, offline zero-delay checks, and UI anti-slop rules.
---
# Independent QA Verification Audit
1. Check `git diff --name-only` to confirm `@fe` and `@be` stayed strictly inside their owned directories.
2. Run backend unit tests (SQLite FTS5, ChordPro parser, `F` -> `FMaj7` toggle, proxy sanitization) and capture exact counts.
3. Run frontend static analysis, widget/UI tests, and verify:
   - Zero loading spinners on local songbook views.
   - Touch targets are at least 48px and chord labels align cleanly over syllables.
   - No gradients, neon styles, WebViews, or hardcoded remote chord images.
4. Output a concise PASS/FAIL report assigning every failing test or defect directly to `@fe` or `@be`.