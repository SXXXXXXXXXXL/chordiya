---
trigger: glob
globs: "**/deploy/**, **/.github/**, **/Dockerfile*"
description: Build hygiene, secret protection, and release safety guardrails for deployment and CI files.
---
- Follow `docs/FSD.md` build targets; never modify application logic in `frontend/`, `backend/`, or `tests/`.
- Pin toolchain, SDK, and container base image versions so release builds stay reproducible.
- Keep `.env` files, API keys, and mobile signing keystores out of Git and client bundles; commit `.env.example` templates only.
- Require a `PASS` report from `@qa` before generating release artifacts; never disable tests, linters, or security checks to force a green build.
- Never run destructive commands, push Git tags, upload binaries, or trigger live deployments without explicit human approval on the exact command.