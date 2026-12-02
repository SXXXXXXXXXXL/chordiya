---
name: add-song-seed
description: Adds and validates a new beginner-friendly song entry in the local ChordPro seed dataset with capo, BPM, strumming pattern, and F-to-FMaj7 compatibility.
---
# Add Song to Local Seed Dataset
1. Read `docs/API_CONTRACT.md` to confirm the exact `Song` JSON schema.
2. Add the song entry inside `backend/` seed data with valid ChordPro bracket syntax (e.g., `[C]`, `[FMaj7]`), BPM, capo fret, difficulty tag, and simple strumming pattern (`D D U U D U`).
3. Verify every chord used exists in the local chord-fingering table (including `FMaj7` and anchor-finger coordinates).
4. Run the backend seed/parser unit test to confirm zero malformed tokens and valid SQLite FTS5 indexing.