package frontend_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func readCleanedFrontendFile(t *testing.T, relPath string) string {
	t.Helper()
	full := filepath.Join(frontendDir(t), "lib", filepath.FromSlash(relPath))
	raw, err := os.ReadFile(full)
	if err != nil {
		t.Fatalf("missing required Milestone 4 file frontend/lib/%s: %v", relPath, err)
	}
	return stripDartComments(string(raw))
}

func TestMilestone4DiscoverAppShellWiringAndPlayerRepo(t *testing.T) {
	// 1. DiscoverScreen wired in 2nd tab of AppShell; _DiscoverPlaceholderTab removed
	shellCode := readCleanedFrontendFile(t, "app_shell.dart")
	if strings.Contains(shellCode, "_DiscoverPlaceholderTab") {
		t.Errorf("app_shell.dart still contains obsolete _DiscoverPlaceholderTab")
	}
	for _, req := range []string{
		"package:material_ui/material_ui.dart",
		"DiscoverScreen",
		"discoverClient: widget.discoverClient",
		"onSongSavedOffline: () => setState(() {})",
		"onNavigateToSongbook: () => setState(() => _currentIndex = 0)",
	} {
		if !strings.Contains(shellCode, req) {
			t.Errorf("app_shell.dart missing Milestone 4 wiring requirement %q", req)
		}
	}

	// Verify DiscoverScreen sits at tab index 1 (between SongbookHomeScreen and ChordsLibraryScreen)
	idxHome := strings.Index(shellCode, "SongbookHomeScreen(")
	idxDiscover := strings.Index(shellCode, "DiscoverScreen(")
	idxChords := strings.Index(shellCode, "ChordsLibraryScreen(")
	if !(idxHome >= 0 && idxDiscover > idxHome && idxChords > idxDiscover) {
		t.Errorf("app_shell.dart tab order is not [Songbook, Discover, Chords] (indices: home=%d, discover=%d, chords=%d)",
			idxHome, idxDiscover, idxChords)
	}

	// 2. SongPlayerScreen accepts initialEasyMode and applies Easy F: ON when set
	playerCode := readCleanedFrontendFile(t, "screens/song_player_screen.dart")
	for _, req := range []string{
		"this.initialEasyMode",
		"final bool? initialEasyMode;",
		"widget.initialEasyMode != null",
		"widget.repository.setEasyMode(_easyMode)",
		"Easy F: ON",
	} {
		if !strings.Contains(playerCode, req) {
			t.Errorf("song_player_screen.dart missing Milestone 4 Easy Mode requirement %q", req)
		}
	}

	// 3. BundledLocalSongRepository.listSongs(filter: 'saved') includes non-curated offline-saved songs
	repoCode := readCleanedFrontendFile(t, "repositories/bundled_local_song_repository.dart")
	if !strings.Contains(repoCode, "normalizedFilter == 'saved' && !song.isFavorite && song.isCurated") {
		t.Errorf("bundled_local_song_repository.dart listSongs('saved') must include both favorites and non-curated offline-saved songs")
	}
}

func TestMilestone4DiscoverModelsAndApiClient(t *testing.T) {
	// Exported in models/models.dart
	barrelCode := readCleanedFrontendFile(t, "models/models.dart")
	if !strings.Contains(barrelCode, "export 'discover_models.dart';") {
		t.Errorf("frontend/lib/models/models.dart missing export 'discover_models.dart'")
	}

	modelsCode := readCleanedFrontendFile(t, "models/discover_models.dart")
	for _, req := range []string{
		"enum DiscoverErrorCode",
		"class DiscoverApiException",
		"class DiscoverSanitizer",
		"class DiscoverSearchResult",
		"class DiscoverSearchResponse",
		"containsHtmlOrScript",
		"requireCleanString",
		"requireCleanChordPro",
		"hasBarreChords",
		"easyModeReady",
		"verifiedClean",
		"previewChords",
		"tempoLabel",
	} {
		if !strings.Contains(modelsCode, req) {
			t.Errorf("discover_models.dart missing contract symbol %q", req)
		}
	}

	clientCode := readCleanedFrontendFile(t, "services/discover_api_client.dart")
	for _, req := range []string{
		"class DiscoverApiClient",
		"DiscoverHttpTransport",
		"DISCOVER_API_BASE_URL",
		"Duration(seconds: 4)",
		"DiscoverApiClient.offlineFallback",
		"enableLocalFallback",
		"searchSongs",
		"fetchSong",
		"_guardHtmlResponse",
		"DiscoverErrorCode.offline",
		"DiscoverErrorCode.parseFailed",
		"DiscoverErrorCode.rateLimited",
		"DiscoverErrorCode.notFound",
		"DiscoverErrorCode.invalidQuery",
		"DiscoverErrorCode.upstreamUnavailable",
	} {
		if !strings.Contains(clientCode, req) {
			t.Errorf("discover_api_client.dart missing requirement %q", req)
		}
	}
}

func TestMilestone4DiscoverScreenDesignSystemAndFlows(t *testing.T) {
	discoverCode := readCleanedFrontendFile(t, "screens/discover_screen.dart")

	// Strict package:material_ui/material_ui.dart usage, never package:flutter/material.dart
	if !strings.Contains(discoverCode, "import 'package:material_ui/material_ui.dart';") {
		t.Errorf("discover_screen.dart must import package:material_ui/material_ui.dart")
	}
	if strings.Contains(discoverCode, "package:flutter/material.dart") {
		t.Errorf("discover_screen.dart uses forbidden package:flutter/material.dart")
	}

	// Verify Warm Paper pill search bar, 1.5px textPrimary border, bgCard fill, clear button
	for _, req := range []string{
		"'Discover'",
		"WarmPaperTypography.screenTitle(colors)",
		"fillColor: colors.bgCard",
		"hintText: 'Search any song or artist...'",
		"Icons.close_rounded",
		"WarmPaperTokens.pillRadius",
		"color: colors.textPrimary",
		"width: 1.5",
	} {
		if !strings.Contains(discoverCode, req) {
			t.Errorf("discover_screen.dart missing pill search input requirement %q", req)
		}
	}

	// Verify Auto-Simplify Barre Chords (default ON, terracotta) and Slow Tempo Only toggle chips
	for _, req := range []string{
		"bool _autoSimplifyBarreChords = true;",
		"bool _slowTempoOnly = false;",
		"label: 'Auto-Simplify Barre Chords'",
		"label: 'Slow Tempo Only'",
		"colors.accentTerracotta",
		"WarmPaperTokens.minTouchTarget",
	} {
		if !strings.Contains(discoverCode, req) {
			t.Errorf("discover_screen.dart missing filter chip requirement %q", req)
		}
	}

	// Verify flat result rows with 1px borderHairline dividers, Verified Clean metadata,
	// >= 48px circular Save Offline -> Saved Offline toggle, saveSongOffline & SongPlayerScreen(initialEasyMode)
	for _, req := range []string{
		"SliverList.separated",
		"color: colors.borderHairline",
		"minHeight: WarmPaperTokens.minSongRowHeight",
		"Verified Clean",
		"FontFeature.tabularFigures()",
		"CircleBorder",
		"'Save Offline'",
		"'Saved Offline'",
		"Icons.download_rounded",
		"Icons.check_rounded",
		"widget.repository.saveSongOffline(rawSong)",
		"widget.onSongSavedOffline?.call()",
		"SongPlayerScreen(",
		"initialEasyMode: _autoSimplifyBarreChords ? true : null",
	} {
		if !strings.Contains(discoverCode, req) {
			t.Errorf("discover_screen.dart missing result row / write-through requirement %q", req)
		}
	}

	// Verify calm offline fallback state & 1-tap Songbook navigation
	for _, req := range []string{
		"You're offline — your saved Songbook still works with zero delay",
		"onNavigateToSongbook",
		"'Back to Songbook'",
	} {
		if !strings.Contains(discoverCode, req) {
			t.Errorf("discover_screen.dart missing calm offline fallback requirement %q", req)
		}
	}

	// Verify zero elevation / shadow / WebView / spinner / gradient in discover_screen.dart
	for _, forbidden := range []string{
		"LinearGradient",
		"RadialGradient",
		"SweepGradient",
		"BoxShadow",
		"BackdropFilter",
		"CircularProgressIndicator",
		"LinearProgressIndicator",
		"WebView",
		"Image.network",
	} {
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(forbidden) + `\b`).MatchString(discoverCode) {
			t.Errorf("anti-slop violation in discover_screen.dart: found %q", forbidden)
		}
	}

	// Verify pubspec.yaml has no external HTTP/WebView packages added
	pubspecBytes, err := os.ReadFile(filepath.Join(frontendDir(t), "pubspec.yaml"))
	if err != nil {
		t.Fatalf("read pubspec.yaml: %v", err)
	}
	pubspec := string(pubspecBytes)
	for _, forbiddenDep := range []string{"http:", "dio:", "webview_flutter", "google_fonts"} {
		if strings.Contains(pubspec, forbiddenDep) {
			t.Errorf("frontend/pubspec.yaml contains forbidden dependency %q", forbiddenDep)
		}
	}
}
