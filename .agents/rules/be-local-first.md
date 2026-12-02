---
trigger: glob
globs: "backend/**"
description: Local-first SQLite performance, ChordPro normalization, and security rules for backend code.
---
- Follow `docs/API_CONTRACT.md` strictly for all SQLite schemas, repository interfaces, and proxy JSON payloads.
- Index local SQLite tables with FTS5 so offline queries complete in under 5ms; use parameterized queries only.
- Apply deterministic beginner chord substitution (`F` -> `FMaj7`, anchor-finger computation) inside the parser without shifting syllable alignment.
- Strip all HTML, scripts, and ads in the Discover proxy; never return raw scraped markup or hardcode secrets.