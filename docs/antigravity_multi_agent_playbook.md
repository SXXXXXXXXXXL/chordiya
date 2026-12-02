# Antigravity Multi-Agent Playbook — HE KETIYAMA

Use this playbook to configure your repository once, then execute milestones cleanly with isolated `@fe`, `@be`, `@qa`, and `@deploy` workers.

---

## 1. Repository Folder Layout

Initialize Git first (`git init`) so Antigravity can isolate parallel workers in Git worktrees cleanly:

~~~text
he-ketiyama/
├── docs/
│   ├── BRD.md
│   ├── FRD.md
│   ├── FSD.md
│   ├── API_CONTRACT.md
│   ├── DESIGN_SYSTEM.md
│   └── ANTIGRAVITY_PLAYBOOK.md
├── frontend/                   # Owned ONLY by @fe (Flutter app)
├── backend/                    # Owned ONLY by @be
│   ├── local/                  # SQLite schema, seed songs, ChordPro & Anchor engine
│   └── proxy/                  # Go/Rust Clean Discover Proxy API
├── tests/                      # Owned ONLY by @qa (Unit, contract, widget/E2E tests)
├── deploy/                     # Owned ONLY by @deploy (Build scripts, CI, Dockerfile)
└── .agents/
    ├── agents/                 # fe.md, be.md, qa.md, deploy.md
    ├── rules/                  # Flat glob-scoped rules (NO nested subfolders!)
    └── skills/                 # On-demand multi-step workflows
~~~

---

## 2. Glob-Scoped Rules (`.agents/rules/`)

Keep `.agents/rules/` **completely flat** and use exact snake_case `trigger:` values (`always_on`, `glob`, `model_decision`, `manual`).

### `.agents/rules/project-boundaries.md`
~~~markdown
---
trigger: always_on
description: Global workspace contract and cross-worker isolation rules.
---
- Treat `docs/API_CONTRACT.md`, `docs/FSD.md`, and `docs/DESIGN_SYSTEM.md` as the single source of truth.
- Never edit files outside your assigned directory slice (`frontend/`, `backend/`, `tests/`, or `deploy/`).
- If a contract gap blocks you, stop and post the exact mismatch to the coordinator rather than editing another worker's folder.
~~~

### `.agents/rules/fe-standards.md`
~~~markdown
---
trigger: glob
globs: "frontend/**"
description: Warm Paper UI tokens, guitar ergonomics, and anti-slop guardrails.
---
- Strictly follow `docs/DESIGN_SYSTEM.md` (Warm Paper palette, bundled fonts, 48px+ touch targets, 2-column max chord grid).
- Never add gradients, drop shadows, glassmorphism, gamification streaks, WebViews, or remote chord images.
- Read all songbook/chord data exclusively through the local repository contract in `docs/API_CONTRACT.md` with zero loading spinners.
~~~

### `.agents/rules/be-standards.md`
~~~markdown
---
trigger: glob
globs: "backend/**"
description: Local-first SQLite FTS5, deterministic ChordPro rules, and proxy security.
---
- Follow `docs/API_CONTRACT.md` schemas and latency targets (under 5ms local SQLite FTS5 queries).
- Use parameterized SQL queries only; strip all HTML/scripts in the Discover proxy.
- Keep `F -> FMaj7`, `Bm -> Bm7`, and anchor-finger calculations pure, deterministic, and unit-tested.
~~~

---

## 3. On-Demand Skills (`.agents/skills/`)

### `.agents/skills/qa-audit/SKILL.md`
~~~markdown
---
name: qa-audit
description: Runs automated tests, verifies docs/FRD.md acceptance criteria, and audits UI against docs/DESIGN_SYSTEM.md anti-slop rules.
---
# QA Audit Procedure
1. Execute backend unit & contract tests inside `tests/backend/` and verify 100% pass rate on ChordPro parsing, `F -> FMaj7` substitution, and anchor-finger detection.
2. Execute frontend widget/layout tests inside `tests/frontend/` checking touch target sizes (>= 48px), chord-to-syllable alignment, and zero console errors.
3. Audit UI code in `frontend/` for banned anti-slop patterns (gradients, WebViews, remote chord images, streaks/XP).
4. Output a concise PASS/FAIL report assigning every blocker explicitly to `@fe` or `@be`.
~~~

### `.agents/skills/deploy-release/SKILL.md`
~~~markdown
---
name: deploy-release
description: Runs pre-flight checks, builds release APK/IPA and proxy binary from deploy/, and pauses for explicit approval before publishing.
disable-model-invocation: true
---
# Release Deployment Procedure
1. Confirm `@qa` reported `PASS` with zero open blockers.
2. Scan repo to verify no `.env`, API keys, or signing keystores are tracked or bundled in client assets.
3. Ask the user for explicit confirmation before running the release build command in `deploy/`.
4. Output target version, artifact file path, bundle size, and SHA256 checksum, then pause before any upload or git tag push.
~~~

---

## 4. Copy-Paste `/swarm` Milestone Prompts

Run **one milestone at a time**. Do not proceed to the next milestone until `@qa` reports `PASS`.

### Milestone 1 — Local-First Core Engine & Starter Songbook
~~~text
/swarm Execute Milestone 1 for HE KETIYAMA using docs/FSD.md and docs/API_CONTRACT.md:
- @be (backend/local/**): Create the SQLite WAL + FTS5 schema, seed the curated starter songbook (NIKI: Lose, La La Lost You, Did You Like Her in the Morning, Backburner; Taylor Swift: Lover, Cardigan, Champagne Problems, All Too Well Acoustic, Invisible String) and beginner open chord library (with FMaj7, Bm7, B7). Implement the local repository interface, ChordPro parser, Easy Mode (F -> FMaj7) simplifier, Capo/Transpose logic, and Anchor-Finger calculator.
- @qa (tests/backend/**): Write independent unit and performance tests verifying sub-5ms FTS5 search, accurate ChordPro charIndex alignment, F -> FMaj7 toggling without mutating original lyrics, and exact C <-> FMaj7 anchor finger detection. Do NOT edit backend/.
~~~

### Milestone 2 — Songbook Home, Song Player & Tap-a-Chord Sheet
~~~text
/swarm Execute Milestone 2 for HE KETIYAMA using docs/DESIGN_SYSTEM.md and docs/API_CONTRACT.md:
- @fe (frontend/**): Implement the Warm Paper design system tokens, bundled local fonts, procedural SVG/Canvas fretboard renderer, Screen 1 (Songbook Home), Screen 2 (Song Player with sticky Capo/Easy F header, pinned mini-chord strip, aligned lyrics, KeepScreenAwake, and floating 52px auto-scroll dock), and Screen 3 (Tap-a-Chord bottom sheet with offline string pluck/strum audio). Zero loading spinners on local data.
- @qa (tests/frontend/**): Run the qa-audit skill against Screens 1-3. Verify 48px+ touch targets, 60cm font scaling, Easy F toggle updates, and zero anti-slop violations. Post any blockers to @fe.
~~~

### Milestone 3 — Chords Library & Smooth Switch Drill
~~~text
/swarm Execute Milestone 3 for HE KETIYAMA using docs/DESIGN_SYSTEM.md and docs/API_CONTRACT.md:
- @fe (frontend/**): Implement Screen 5 (Chords Library with 'In My Songs', 'Easy Swaps', 'Open Chords', 'All' tabs, featured C <-> FMaj7 card, strictly 2-column grid) and Screen 6 (Smooth Switch Drill with side-by-side fretboards, sage-green ANCHOR finger highlights, plain-English tip, and 50-90 BPM slow visual metronome).
- @qa (tests/frontend/**): Verify 2-column grid layout, accurate anchor-finger highlighting from the local repository, metronome visual switching, and zero UI thread jank.
~~~

### Milestone 4 — Clean Discover Proxy & Write-Through Offline Cache
~~~text
/swarm Execute Milestone 4 for HE KETIYAMA using docs/API_CONTRACT.md:
- @be (backend/proxy/**): Build the lightweight Discover Proxy API (GET /v1/discover/search and GET /v1/discover/songs/{externalId}) with server-side caching, strict HTML/ad stripping, and ChordPro normalization matching docs/API_CONTRACT.md.
- @fe (frontend/**): Build Screen 4 (Discover tab with Auto-Simplify and Slow Tempo toggles, 1-tap Save Offline write-through into SQLite, and graceful offline Quick Paste ChordPro fallback).
- @qa (tests/**): Test proxy sanitization against malformed HTML/script payloads, verify offline graceful fallback on Discover, and confirm saved Discover songs open in under 5ms with airplane mode on.
~~~

### Milestone 5 — Packaging & Safe Release
Run manually only after Milestone 4 passes QA:
~~~text
@deploy Run /deploy-release to prepare the release build configs in deploy/, verify secrets hygiene, and generate the local installable mobile build (APK/IPA) for on-device testing.
~~~