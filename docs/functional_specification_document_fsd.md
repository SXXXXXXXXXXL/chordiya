# Functional Specification Document (FSD) — HE KETIYAMA

**Version:** 1.0  
**Project Name:** HE KETIYAMA  
**Architecture Style:** Local-First, Offline-Ready Mobile App + Stateless Clean Chord Proxy  
**Primary Goal:** Zero-delay, ad-free, beginner-friendly acoustic guitar songbook with automatic barre chord simplification (`F` to `FMaj7`), smooth transition drills, and 60cm hands-free legibility.

---

## 1. System Architecture

HE KETIYAMA separates fast on-device playback from optional external song discovery so core practice never waits on the network.

| Layer | Technology | Responsibility | Latency Budget |
| :--- | :--- | :--- | :--- |
| **Mobile UI (`frontend/`)** | Flutter (Impeller 120fps engine) | 6 screens, smooth auto-scroll, procedural SVG/Canvas fretboards, local audio pluck playback. | Under 8.3ms/frame (120fps) |
| **Local Data & Core Engine (`backend/local/` or embedded module)** | SQLite + FTS5 + Typed ChordPro Engine (Dart or Rust via `flutter_rust_bridge`) | Instant full-text search, pre-bundled starter songbook, ChordPro parsing, `F` to `FMaj7` substitution, anchor-finger computation. | Under 5ms per query |
| **External Discover Proxy (`backend/proxy/`)** | Lightweight Go (or Rust) HTTP Service + Cache | Searches external chord sources server-side, strips ads/HTML/scripts, normalizes to strict ChordPro JSON, caches responses. | Under 400ms (first fetch), 0ms after local save |
| **Local Audio Assets** | Bundled OGG/WAV acoustic string clips (under 200KB total) | Instant single-string pluck and strum previews completely offline. | Under 15ms audio trigger |

### Zero-Delay Guarantee Rules
1. **Pre-Bundled Starter Songbook:** On first launch, the app ships with a pre-indexed SQLite database containing curated NIKI (*Lose*, *La La Lost You*, *Did You Like Her in the Morning*, *Backburner*) and slow-paced Taylor Swift (*Lover*, *Cardigan*, *Champagne Problems*, *All Too Well Acoustic*, *Invisible String*) songs. Zero sign-in, zero initial download.
2. **Write-Through Offline Cache:** Opening or saving any song from the **Discover** tab writes the normalized ChordPro record directly into local SQLite. All subsequent opens are 100% offline and instantaneous.
3. **Zero Remote Images & Zero WebViews:** Every chord diagram is rendered procedurally from JSON fingering coordinates. External HTML is never loaded inside a WebView.

---

## 2. Core Engine Specifications

### 2.1 ChordPro Storage & Alignment Parser
* Songs are stored in normalized **ChordPro** format: `[C]I don't wanna [FMaj7]lose you`.
* The parser converts raw ChordPro into structured `SongSection` and `LyricLine` tokens so chords always lock to their exact character offset above syllables regardless of font scaling.

### 2.2 Smart Chord Simplifier ("Easy F: ON" by Default)
When Easy Mode is enabled, the engine applies deterministic substitutions without mutating the underlying original ChordPro text:

| Original Chord | Easy Mode Output | Beginner Fingering (Low E to High e) | Note |
| :--- | :--- | :--- | :--- |
| `F` | `FMaj7` | `x-x-3-2-1-0` | 3-finger stair-step; open high e string. |
| `Bm` | `Bm7` | `x-2-0-2-0-2` | Open strings replace 2nd-fret barre. |
| `B` | `B7` | `x-2-1-2-0-2` | Stable open voicing. |
| `F#m` | `F#m7` (or Capo shift) | `2-x-2-2-0-0` / Auto-Capo | Suggests Capo shift if multiple sharps exist. |
| `Fm` | `Fm7` (simplified) | `x-x-1-1-1-1` / Auto-Capo | Prefer Auto-Capo into `Em` shape when available. |

### 2.3 Smart Auto-Capo & Transposition
* Users can transpose from `-6` to `+6` semitones.
* The engine scores keys against an open-chord comfort set (`C, G, Am, Em, D, Dm, A, E, FMaj7`) and recommends the lowest Capo fret (0–7) that eliminates remaining barre chords.

### 2.4 Anchor-Finger Transition Calculator
* Given any two chords `A` and `B`, the engine computes the set intersection of `(string, fret, finger)` coordinates.
* Matching dots are tagged `isAnchor: true` (for example, `C` to `FMaj7` highlights **Finger 1 on String 2, Fret 1** in sage green) and paired with a plain-English pivot tip.

---

## 3. Screen-by-Screen Functional Specification

| Screen | Primary Purpose | Key Interactive Controls |
| :--- | :--- | :--- |
| **1. Songbook (Home)** | Instant access to starter & saved songs. | Filter pills (`All`, `NIKI`, `Taylor Swift`, `Slow & Easy`, `Saved`), `Continue Playing` card, instant FTS5 search, 1-tap open. |
| **2. Song Player (Hero)** | Hands-free singing and strumming from 60cm away. | Sticky header (`Capo`, `Easy F: ON` toggle, `Aa` font size), pinned horizontal mini-chord strip, aligned lyrics/chords, floating auto-scroll dock (`Play/Pause`, `-`/`+` speed `0.4x–2.0x`, strumming arrow badge), `KeepScreenAwake`. |
| **3. Tap-a-Chord Sheet** | Quick finger lookup mid-song without losing scroll position. | Oversized fretboard SVG, `X`/`O` string markers, tap-individual-string pluck, `Hear Strum` button, plain-English finger tip, `Compare with Standard F`. |
| **4. Discover (Search)** | Ad-free search for songs outside the starter pack. | Search bar querying Clean Proxy API, `Auto-Simplify Barre Chords` & `Slow Tempo Only` toggles, 1-tap `Save Offline` button, manual `Quick Paste ChordPro` fallback when offline. |
| **5. Chords Library** | Beginner-first visual chord deck (not a 1,500-chord encyclopedia). | Tabs (`In My Songs`, `Easy Swaps`, `Open Chords`, `All`), featured `Smooth Switch` banner, spacious 2-column diagram grid, song context counts. |
| **6. Smooth Switch Drill** | Practice clean chord changes without finger slippage. | `Single Chord` / `Switch Drill` segmented toggle, side-by-side diagrams with sage-green `ANCHOR` finger rings, coaching tip, `Hear A -> B`, adjustable slow visual metronome (50–90 BPM). |

---

## 4. Security, Privacy & Reliability Requirements
* **Zero Accounts & Zero Tracking:** No login screen, no analytics SDKs, no ad networks, no personal data leaves the device.
* **Strict Input Sanitization:** Proxy API validates all responses against JSON schemas and strips HTML/JS before returning ChordPro text.
* **Graceful Offline Handling:** If the phone has no internet on the **Discover** tab, display a calm offline notice and offer the local `Quick Paste ChordPro` importer—never crash or spin indefinitely.
* **State Persistence:** Remember last played song, per-song scroll speed, font size, and `Easy F` preference locally in SQLite.