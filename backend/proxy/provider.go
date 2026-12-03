package proxy

import (
	"context"
	"errors"
	"sort"
	"strings"
)

var (
	// ErrUpstreamUnavailable indicates the external chord upstream could not be reached.
	ErrUpstreamUnavailable = errors.New("upstream provider unavailable")
	// ErrSongNotFound indicates the requested external song ID does not exist upstream.
	ErrSongNotFound = errors.New("song not found")
)

// UpstreamProvider defines the contract for searching and fetching raw songs from an external source.
type UpstreamProvider interface {
	Search(ctx context.Context, query string) ([]RawUpstreamSearchItem, error)
	FetchSong(ctx context.Context, externalID string) (*RawUpstreamSong, error)
}

type catalogEntry struct {
	search RawUpstreamSearchItem
	song   RawUpstreamSong
}

// CuratedCatalogProvider is a deterministic offline-capable upstream catalog of beginner acoustic songs.
type CuratedCatalogProvider struct {
	entries []catalogEntry
	byID    map[string]catalogEntry
}

// NewCuratedCatalogProvider constructs the default curated catalog (>= 10 acoustic tracks).
func NewCuratedCatalogProvider() *CuratedCatalogProvider {
	entries := []catalogEntry{
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ts_lover_01",
				Title:         "Lover",
				Artist:        "Taylor Swift",
				Bpm:           69,
				CapoFret:      0,
				PreviewChords: []string{"G", "D", "C", "Em"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ts_lover_01",
				Title:            "Lover",
				Artist:           "Taylor Swift",
				Bpm:              69,
				CapoFret:         0,
				StrummingPattern: "D  D  D  U",
				OriginalKey:      "G",
				RawBody:          "{start_of_verse: Verse 1}\n[G]We could leave the [D]Christmas lights up 'til [C]January\n[G]This is our place, [D]we make the [C]rules\n{end_of_verse}\n{start_of_chorus: Chorus}\n[G]Can I go [D]where you go?\n[Em]Can we always [D7]be this close [C]forever?\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ts_cardigan_01",
				Title:         "Cardigan",
				Artist:        "Taylor Swift",
				Bpm:           65,
				CapoFret:      1,
				PreviewChords: []string{"Am", "F", "C", "G", "Dm"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ts_cardigan_01",
				Title:            "Cardigan",
				Artist:           "Taylor Swift",
				Bpm:              65,
				CapoFret:         1,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "C",
				RawBody:          "[Verse 1]\nAm                   F\nVintage tees and autumn cobblestones\nC                  G\nQuiet melodies played all alone\n[Chorus]\nDm                    G\nWhen you are young they assume you know nothing\nC              F\nLike an old cardigan under the bed",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ts_all_too_well_01",
				Title:         "All Too Well (Acoustic)",
				Artist:        "Taylor Swift",
				Bpm:           92,
				CapoFret:      0,
				PreviewChords: []string{"C", "G", "Am", "F", "Em"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ts_all_too_well_01",
				Title:            "All Too Well (Acoustic)",
				Artist:           "Taylor Swift",
				Bpm:              92,
				CapoFret:         0,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "C",
				RawBody:          "{start_of_verse: Verse 1}\n[C]I walked through the door [G]with you, the air was cold\n[Am]But something 'bout it felt [F]like home somehow\n{end_of_verse}\n{start_of_chorus: Chorus}\n[Em]Autumn leaves falling [F]down like pieces into place\n[C]And I remember it [G]all too well\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ts_betty_01",
				Title:         "Betty",
				Artist:        "Taylor Swift",
				Bpm:           96,
				CapoFret:      0,
				PreviewChords: []string{"C", "G", "Am", "F"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ts_betty_01",
				Title:            "Betty",
				Artist:           "Taylor Swift",
				Bpm:              96,
				CapoFret:         0,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "C",
				RawBody:          "{start_of_verse: Verse 1}\n[C]Betty, I won't make [G]assumptions about why you [Am]switched your homeroom [F]too\n{end_of_verse}\n{start_of_chorus: Chorus}\n[C]If I showed up [G]at your party\n[Am]Would you have me, [F]would you want me?\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ts_august_01",
				Title:         "august",
				Artist:        "Taylor Swift",
				Bpm:           89,
				CapoFret:      1,
				PreviewChords: []string{"F", "C", "G", "Am"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ts_august_01",
				Title:            "august",
				Artist:           "Taylor Swift",
				Bpm:              89,
				CapoFret:         1,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "F",
				RawBody:          "{start_of_verse: Verse 1}\n[F]Salt air, and the [C]rust on your door\n[G]I never needed [Am]anything more\n{end_of_verse}\n{start_of_chorus: Chorus}\n[F]August slipped away [C]into a moment in time\n[G]Cause it was [Am]never mine\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ts_invisible_string_01",
				Title:         "Invisible String",
				Artist:        "Taylor Swift",
				Bpm:           82,
				CapoFret:      0,
				PreviewChords: []string{"G", "D", "Em", "C"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ts_invisible_string_01",
				Title:            "Invisible String",
				Artist:           "Taylor Swift",
				Bpm:              82,
				CapoFret:         0,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "G",
				RawBody:          "{start_of_verse: Verse 1}\n[G]Green was the color of the [D]grass where I used to read\n[Em]Time, curious time, [C]gave me no compasses\n{end_of_verse}\n{start_of_chorus: Chorus}\n[G]And isn't it just so [D]pretty to think\n[Em]All along there was some [C]invisible string\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_niki_oceans_engines_01",
				Title:         "Oceans & Engines",
				Artist:        "NIKI",
				Bpm:           76,
				CapoFret:      0,
				PreviewChords: []string{"C", "G", "Am", "F", "Em7"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_niki_oceans_engines_01",
				Title:            "Oceans & Engines",
				Artist:           "NIKI",
				Bpm:              76,
				CapoFret:         0,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "C",
				RawBody:          "{start_of_verse: Verse 1}\n[C]Saturday sunset, [G]we are lying on the carpet\n[Am]Counting all the [F]hours until Sunday morning\n{end_of_verse}\n{start_of_chorus: Chorus}\n[C]Oceans and [Em7]engines between our [Am]quiet rooms\n[F]Every open string [G]carries the tune\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_niki_every_summertime_01",
				Title:         "Every Summertime",
				Artist:        "NIKI",
				Bpm:           104,
				CapoFret:      0,
				PreviewChords: []string{"D", "A", "Bm", "G", "F#m"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_niki_every_summertime_01",
				Title:            "Every Summertime",
				Artist:           "NIKI",
				Bpm:              104,
				CapoFret:         0,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "D",
				RawBody:          "{start_of_verse: Verse 1}\n[D]Eighteen, we were [A]driving down the boulevard\n[Bm]Listening to [F#m]records in the [G]backyard\n{end_of_verse}\n{start_of_chorus: Chorus}\n[D]Every summertime, [A]easy open chords\n[Bm]Singing in the [G]sunlight on the wooden floor\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_niki_la_la_lost_you_01",
				Title:         "La La Lost You",
				Artist:        "NIKI",
				Bpm:           78,
				CapoFret:      2,
				PreviewChords: []string{"C", "F", "Am", "G"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_niki_la_la_lost_you_01",
				Title:            "La La Lost You",
				Artist:           "NIKI",
				Bpm:              78,
				CapoFret:         2,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "C",
				RawBody:          "{start_of_verse: Verse 1}\n[C]While I'm on Sunset, [F]are you on the subway?\n[Am]Counting streetlights [G]drifting down the highway\n{end_of_verse}\n{start_of_chorus: Chorus}\n[C]La la lost you [F]under golden skies\n[Am]Easy changes [G]keep the rhythm light\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_niki_lowkey_01",
				Title:         "Lowkey",
				Artist:        "NIKI",
				Bpm:           94,
				CapoFret:      2,
				PreviewChords: []string{"D", "A", "Bm", "F#m", "G"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_niki_lowkey_01",
				Title:            "Lowkey",
				Artist:           "NIKI",
				Bpm:              94,
				CapoFret:         2,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "D",
				RawBody:          "{start_of_verse: Verse 1}\n[D]Keep it on the [A]lowkey, [Bm]meet me after dark\n[F#m]Steady acoustic [G]rhythm in the park\n{end_of_verse}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ballad_perfect_01",
				Title:         "Perfect",
				Artist:        "Ed Sheeran",
				Bpm:           63,
				CapoFret:      1,
				PreviewChords: []string{"G", "Em", "C", "D"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ballad_perfect_01",
				Title:            "Perfect",
				Artist:           "Ed Sheeran",
				Bpm:              63,
				CapoFret:         1,
				StrummingPattern: "D  D  D  U",
				OriginalKey:      "G",
				RawBody:          "{start_of_verse: Verse 1}\n[G]I found a [Em]love for [C]me\n[D]Darling just dive right in\n{end_of_verse}\n{start_of_chorus: Chorus}\n[Em]Baby I'm [C]dancing in the [G]dark with [D]you\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ballad_riptide_01",
				Title:         "Riptide",
				Artist:        "Vance Joy",
				Bpm:           102,
				CapoFret:      1,
				PreviewChords: []string{"Am", "G", "C"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ballad_riptide_01",
				Title:            "Riptide",
				Artist:           "Vance Joy",
				Bpm:              102,
				CapoFret:         1,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "Am",
				RawBody:          "{start_of_verse: Verse 1}\n[Am]I was scared of [G]dentists and the [C]dark\n[Am]I was scared of [G]pretty girls and [C]starting conversations\n{end_of_verse}\n{start_of_chorus: Chorus}\n[Am]Lady, running [G]down to the [C]riptide\n{end_of_chorus}",
			},
		},
		{
			search: RawUpstreamSearchItem{
				ExternalID:    "src_ballad_slow_dancing_01",
				Title:         "Slow Dancing in a Burning Room",
				Artist:        "John Mayer",
				Bpm:           66,
				CapoFret:      0,
				PreviewChords: []string{"C#m", "A", "E", "B"},
			},
			song: RawUpstreamSong{
				ExternalID:       "src_ballad_slow_dancing_01",
				Title:            "Slow Dancing in a Burning Room",
				Artist:           "John Mayer",
				Bpm:              66,
				CapoFret:         0,
				StrummingPattern: "D  D U  U D U",
				OriginalKey:      "E",
				RawBody:          "{start_of_verse: Verse 1}\n[C#m]It's not a [A]silly little [E]moment\n[C#m]It's not the [A]storm before the [E]calm\n{end_of_verse}\n{start_of_chorus: Chorus}\n[A]We're going [B]down, and you can [C#m]see it too\n{end_of_chorus}",
			},
		},
	}

	byID := make(map[string]catalogEntry, len(entries))
	for _, e := range entries {
		byID[e.song.ExternalID] = e
	}
	return &CuratedCatalogProvider{
		entries: entries,
		byID:    byID,
	}
}

// Search queries the deterministic catalog by title, artist, or external ID.
func (p *CuratedCatalogProvider) Search(ctx context.Context, query string) ([]RawUpstreamSearchItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tokens := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(tokens) == 0 {
		return []RawUpstreamSearchItem{}, nil
	}

	type scored struct {
		item  RawUpstreamSearchItem
		score int
	}
	matches := make([]scored, 0)

	for _, e := range p.entries {
		lowTitle := strings.ToLower(e.search.Title)
		lowArtist := strings.ToLower(e.search.Artist)
		lowID := strings.ToLower(e.search.ExternalID)
		haystack := lowTitle + " " + lowArtist + " " + lowID

		allMatch := true
		for _, tok := range tokens {
			if !strings.Contains(haystack, tok) {
				allMatch = false
				break
			}
		}
		if !allMatch {
			continue
		}

		qLow := strings.ToLower(strings.TrimSpace(query))
		score := 3
		if strings.HasPrefix(lowTitle, qLow) {
			score = 0
		} else if strings.HasPrefix(lowArtist, qLow) {
			score = 1
		} else if strings.Contains(lowTitle, qLow) {
			score = 2
		}
		matches = append(matches, scored{item: e.search, score: score})
	}

	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score < matches[j].score
		}
		return matches[i].item.Title < matches[j].item.Title
	})

	out := make([]RawUpstreamSearchItem, len(matches))
	for i, m := range matches {
		out[i] = m.item
	}
	return out, nil
}

// FetchSong fetches a single song from the deterministic catalog by external ID.
func (p *CuratedCatalogProvider) FetchSong(ctx context.Context, externalID string) (*RawUpstreamSong, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(externalID)
	entry, ok := p.byID[trimmed]
	if !ok {
		return nil, ErrSongNotFound
	}
	copySong := entry.song
	return &copySong, nil
}
