# HE KETIYAMA — Design System & Anti-Slop Rules

**Design North Star:** A calm, tactile physical acoustic songbook (Apple Notes + Bear + Teenage Engineering). Built for **both hands on the guitar** and **60cm reading distance**.

---

## 1. Color Tokens

### Warm Paper Light (Default)
| Token | Hex | Usage |
| :--- | :--- | :--- |
| `bg.paper` | `#FAF7F2` | Primary screen canvas |
| `bg.card` | `#FFFFFF` | Flat song/chord cards |
| `bg.subtle` | `#F3EFE6` | Pinned chord strip, tip callout boxes, pills |
| `border.hairline` | `#E7E2D8` | All 1px flat dividers and card outlines |
| `text.primary` | `#1C1917` | Song titles, lyrics, active pills, primary CTA |
| `text.muted` | `#8C857B` | Artists, section tags (`[Verse 1]`), captions |
| `accent.terracotta` | `#C85A32` | Chord symbols above lyrics, finger dots, active nav tab |
| `accent.sage` | `#4F775A` | `Easy` / `No Barre` badge and **Anchor Finger** rings |
| `dock.surface` | `#1C1917` | Floating auto-scroll dock background |
| `dock.ink` | `#FAF7F2` | Floating dock icons and speed readout |

### Warm OLED Dark (Optional Toggle)
| Token | Hex | Usage |
| :--- | :--- | :--- |
| `bg.paper` | `#141210` | Primary dark canvas |
| `bg.card` | `#1E1B18` | Flat cards |
| `bg.subtle` | `#26221E` | Chord strip & tip callouts |
| `border.hairline` | `#2E2A25` | 1px borders |
| `text.primary` | `#F5EFE6` | Lyrics & headings |
| `text.muted` | `#9E9589` | Metadata & section labels |
| `accent.terracotta` | `#E07A52` | Chord labels & finger dots |
| `accent.sage` | `#6FA07C` | Anchor finger rings & Easy badges |

---

## 2. Typography & 60cm Legibility Scale

* **Display / Song Titles:** Editorial Serif (e.g., `Newsreader` or `Lora` — bundled locally in app assets, never fetched at runtime).
* **UI Controls & Metadata:** Clean Geometric Sans (e.g., `Plus Jakarta Sans` or `DM Sans` — bundled locally).
* **Chord Symbols:** Tabular Monospace/Bold Sans (e.g., `JetBrains Mono` Bold — guarantees chords never drift off syllables).

| Style Token | Size | Weight | Line Height | Usage |
| :--- | :--- | :--- | :--- | :--- |
| `type.screenTitle` | 28sp | 600 Serif | 34sp | `Songbook`, `Chords`, `Discover` |
| `type.songTitle` | 20sp | 600 Serif | 26sp | Song rows & Player header |
| `type.lyricBody` | 19sp (scalable 16–26sp) | 400 Sans | 30sp | Main song lyrics (readable at 60cm) |
| `type.chordLabel` | 17sp (scales with lyric) | 700 Mono | 22sp | Terracotta chords above lyrics |
| `type.sectionTag` | 13sp | 600 Sans Uppercase | 18sp | `[VERSE 1]`, `PRACTICE TRANSITIONS` |
| `type.meta` | 14sp | 500 Sans | 20sp | `NIKI • Capo 2 • Slow` |

---

## 3. Ergonomics, Spacing & Touch Targets

* **Spacing Grid:** Strictly multiples of 4px (`4, 8, 12, 16, 20, 24, 32`).
* **Screen Horizontal Padding:** `20px` on all screens.
* **Card Radius:** `16px` for cards, `12px` for tip boxes, `999px` for pills and floating dock.
* **Minimum Touch Target:** **48px x 48px** minimum for every interactive button. Bottom Auto-Scroll Play/Pause and Metronome buttons MUST be **52px–56px**.
* **Song List Row Height:** Minimum `72px` so tapping never triggers the wrong song.
* **Bottom Nav Bar:** Exactly 3 tabs (`Songbook`, `Discover`, `Chords`), flat `#FAF7F2` with 1px top `#E7E2D8` border.

---

## 4. Procedural SVG / Canvas Fretboard Spec

Never load chord images over HTTP. Draw every fretboard with these exact proportions:
* **Grid:** 6 vertical strings (left = Low E thickest `2.2px`, tapering to right = High e `1.0px`), 4 visible fret spaces, 1 thick top nut (`4.5px`) when `baseFret == 1`.
* **Above-Nut Markers:** Crisp `X` (muted, `#8C857B`) and `O` (open, `#1C1917`) centered directly above each string line.
* **Finger Dots:** Large filled terracotta (`#C85A32`) circles with crisp centered white finger numbers (`1`, `2`, `3`, `4`).
* **Anchor Finger Highlight (Switch Drill):** Draw an outer sage-green ring (`#4F775A`, `3px` stroke) around shared fingers that stay planted, plus a small `ANCHOR` pill.
* **Micro-Legend:** Always display `1 Index • 2 Mid • 3 Ring • 4 Pinky` under detail diagrams.

---

## 5. Strict Anti-Slop Ban List (`@fe` & `@qa` Enforcement)

Any screen containing the following fails QA automatically:
1. **NO gradients** (no purple/blue/cyan/pink backgrounds or glowing buttons).
2. **NO drop shadows or glassmorphism** (use crisp 1px `#E7E2D8` borders and subtle tonal fills `#F3EFE6`).
3. **NO gamification clutter** (no daily streaks, XP points, badges, leaderboards, or "92% mastery" rings).
4. **NO generic stock photography** (no photos of guitars, concerts, or musicians).
5. **NO loading spinners on local tabs** (`Songbook`, `Song Player`, `Chords` must render synchronously from local SQLite).
6. **NO cramped 3- or 4-column chord grids** (Chords Library grid is strictly **2 columns** max).
7. **NO WebViews or external popups.**