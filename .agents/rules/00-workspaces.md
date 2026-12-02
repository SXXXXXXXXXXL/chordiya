---
trigger: always_on
description: Repo map, single source of truth, and folder isolation for all workers.
---
- Source of truth: `docs/FSD.md`, `docs/API_CONTRACT.md`, and `docs/DESIGN_SYSTEM.md`.
- Folder boundaries: `@fe` owns `frontend/`, `@be` owns `backend/`, `@qa` owns `tests/`, `@deploy` owns `deploy/`.
- Never invent undocumented API fields or edit files outside your assigned directory.
- Keep responses and handoff reports concise; cite exact file paths and command outputs.