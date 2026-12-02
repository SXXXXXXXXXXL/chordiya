---
trigger: glob
globs: "tests/**"
description: Independent verification and bug-reporting rules for QA tests.
---
- Test against `docs/FRD.md` and `docs/API_CONTRACT.md`, not against implementation assumptions.
- Always cover offline startup, `Easy F: ON` (`F` -> `FMaj7`), capo transposition, malformed ChordPro inputs, and Discover offline fallback.
- Never modify `frontend/` or `backend/` to make a failing test pass; file failing repro steps to `@fe` or `@be`.