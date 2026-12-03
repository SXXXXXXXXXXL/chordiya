package frontend_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "docs")); err != nil {
		t.Fatalf("could not locate repo root from %s: %v", wd, err)
	}
	return root
}

func frontendDir(t *testing.T) string {
	return filepath.Join(repoRoot(t), "frontend")
}

func collectFiles(t *testing.T, dir string, ext string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if ext == "" || strings.EqualFold(filepath.Ext(path), ext) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return files
}

// stripDartComments preserves newlines so line numbers remain exact.
func stripDartComments(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	n := len(src)
	i := 0
	for i < n {
		// Check line comment
		if i+1 < n && src[i] == '/' && src[i+1] == '/' {
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		// Check block comment
		if i+1 < n && src[i] == '/' && src[i+1] == '*' {
			i += 2
			for i < n {
				if i+1 < n && src[i] == '*' && src[i+1] == '/' {
					i += 2
					break
				}
				if src[i] == '\n' {
					b.WriteByte('\n')
				}
				i++
			}
			continue
		}
		// Preserve string literals without interpreting // or /* inside them
		if src[i] == '\'' || src[i] == '"' || (src[i] == 'r' && i+1 < n && (src[i+1] == '\'' || src[i+1] == '"')) {
			raw := false
			if src[i] == 'r' {
				raw = true
				b.WriteByte(src[i])
				i++
			}
			quote := src[i]
			triple := i+2 < n && src[i+1] == quote && src[i+2] == quote
			if triple {
				b.WriteString(src[i : i+3])
				i += 3
				for i < n {
					if !raw && src[i] == '\\' && i+1 < n {
						b.WriteByte(src[i])
						b.WriteByte(src[i+1])
						i += 2
						continue
					}
					if i+2 < n && src[i] == quote && src[i+1] == quote && src[i+2] == quote {
						b.WriteString(src[i : i+3])
						i += 3
						break
					}
					b.WriteByte(src[i])
					i++
				}
			} else {
				b.WriteByte(src[i])
				i++
				for i < n {
					if !raw && src[i] == '\\' && i+1 < n {
						b.WriteByte(src[i])
						b.WriteByte(src[i+1])
						i += 2
						continue
					}
					ch := src[i]
					b.WriteByte(ch)
					i++
					if ch == quote || ch == '\n' {
						break
					}
				}
			}
			continue
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}

func TestWarmPaperTokensAndTypography(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")
	dartFiles := collectFiles(t, libDir, ".dart")
	if len(dartFiles) == 0 {
		t.Fatalf("no .dart files found under %s", libDir)
	}

	var allCode strings.Builder
	for _, f := range dartFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		allCode.WriteString(stripDartComments(string(raw)))
		allCode.WriteByte('\n')
	}
	code := allCode.String()

	requiredHex := []struct {
		name string
		hex  string
	}{
		{"bg.paper", "FAF7F2"},
		{"bg.card", "FFFFFF"},
		{"bg.subtle", "F3EFE6"},
		{"border.hairline", "E7E2D8"},
		{"text.primary", "1C1917"},
		{"text.muted", "8C857B"},
		{"accent.terracotta", "C85A32"},
		{"accent.sage", "4F775A"},
	}

	for _, tok := range requiredHex {
		re := regexp.MustCompile(`(?i)(?:#|0xFF)` + tok.hex)
		if !re.MatchString(code) {
			t.Errorf("missing Warm Paper Light color token %s (#%s / 0xFF%s) in frontend/lib/", tok.name, tok.hex, tok.hex)
		}
	}

	// Verify pubspec.yaml bundled font config and zero forbidden dependencies
	pubspecPath := filepath.Join(fe, "pubspec.yaml")
	pubspecBytes, err := os.ReadFile(pubspecPath)
	if err != nil {
		t.Fatalf("missing frontend/pubspec.yaml: %v", err)
	}
	var pubspecNonComments []string
	for _, line := range strings.Split(string(pubspecBytes), "\n") {
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = line[:idx]
		}
		pubspecNonComments = append(pubspecNonComments, line)
	}
	pubspec := strings.Join(pubspecNonComments, "\n")

	if !strings.Contains(pubspec, "fonts:") {
		t.Errorf("frontend/pubspec.yaml missing bundled 'fonts:' section")
	}
	for _, family := range []string{"Newsreader", "Plus Jakarta Sans", "JetBrains Mono"} {
		if !strings.Contains(pubspec, family) {
			t.Errorf("frontend/pubspec.yaml missing bundled font family %q", family)
		}
	}
	for _, forbiddenDep := range []string{"google_fonts", "webview_flutter", "firebase_analytics", "google_mobile_ads"} {
		if strings.Contains(pubspec, forbiddenDep) {
			t.Errorf("frontend/pubspec.yaml contains forbidden dependency %q", forbiddenDep)
		}
	}
}

func TestAppShellAndSongbookHomeUI(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")
	dartFiles := collectFiles(t, libDir, ".dart")

	var allCode strings.Builder
	for _, f := range dartFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		allCode.WriteString(stripDartComments(string(raw)))
		allCode.WriteByte('\n')
	}
	code := allCode.String()

	// 3 bottom nav tabs
	for _, tab := range []string{"Songbook", "Discover", "Chords"} {
		re := regexp.MustCompile(`['"]` + regexp.QuoteMeta(tab) + `['"]`)
		if !re.MatchString(code) {
			t.Errorf("missing bottom navigation tab label %q in frontend/lib/", tab)
		}
	}

	// Songbook Home filter pills
	for _, pill := range []string{"All", "NIKI", "Taylor Swift", "Slow & Easy", "Saved"} {
		re := regexp.MustCompile(`['"]` + regexp.QuoteMeta(pill) + `['"]`)
		if !re.MatchString(code) {
			t.Errorf("missing Songbook Home filter pill %q in frontend/lib/", pill)
		}
	}

	// Continue Playing card
	if !regexp.MustCompile(`(?i)Continue Playing`).MatchString(code) {
		t.Errorf("missing 'Continue Playing' card text in frontend/lib/")
	}

	// All 9 curated starter songs present in bundled frontend repository
	starterTitles := []string{
		"Lose",
		"La La Lost You",
		"Did You Like Her in the Morning",
		"Backburner",
		"Lover",
		"Cardigan",
		"Champagne Problems",
		"All Too Well (Acoustic)",
		"Invisible String",
	}
	for _, title := range starterTitles {
		re := regexp.MustCompile(`['"]` + regexp.QuoteMeta(title) + `['"]`)
		if !re.MatchString(code) {
			t.Errorf("missing curated starter song %q in frontend/lib/", title)
		}
	}

	// Touch targets >= 48px and song row height >= 72px
	if !regexp.MustCompile(`\b48(?:\.0)?\b`).MatchString(code) {
		t.Errorf("missing >= 48px minimum touch target constant/dimension in frontend/lib/")
	}
	if !regexp.MustCompile(`\b72(?:\.0)?\b`).MatchString(code) {
		t.Errorf("missing >= 72px minimum song row height constant/dimension in frontend/lib/")
	}
}

func TestLocalRepositoryContractAndModels(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")
	dartFiles := collectFiles(t, libDir, ".dart")

	var allCode strings.Builder
	for _, f := range dartFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		allCode.WriteString(stripDartComments(string(raw)))
		allCode.WriteByte('\n')
	}
	code := allCode.String()

	// 9 LocalSongRepository methods from docs/api_local_data_contract.md Section 3
	requiredMethods := []string{
		"listSongs",
		"getLastPlayedSong",
		"getSongDetail",
		"saveSongOffline",
		"toggleFavorite",
		"updateScrollSpeed",
		"listChords",
		"getChordTransition",
		"parseRawChordPro",
	}
	for _, m := range requiredMethods {
		re := regexp.MustCompile(`\b` + m + `\s*\(`)
		if !re.MatchString(code) {
			t.Errorf("missing LocalSongRepository method %q in frontend/lib/", m)
		}
	}

	// Canonical domain models
	requiredModels := []string{
		"SongSummary",
		"SongDetail",
		"SongSection",
		"LyricLine",
		"ChordToken",
		"RawSongInput",
		"ChordVoicing",
		"ChordTransition",
		"AnchorDot",
	}
	for _, cls := range requiredModels {
		re := regexp.MustCompile(`\bclass\s+` + cls + `\b`)
		if !re.MatchString(code) {
			t.Errorf("missing canonical model class %q in frontend/lib/", cls)
		}
	}

	// Key contract fields
	requiredFields := []string{
		"tempoLabel",
		"capoFret",
		"strummingPattern",
		"originalKey",
		"isFavorite",
		"lastScrollSpeed",
		"activeChords",
		"charIndex",
		"originalSymbol",
		"wasSimplified",
		"isBarre",
		"easyAlternative",
		"frets",
		"fingers",
		"baseFret",
		"beginnerTip",
		"usedInSongIds",
		"fromChord",
		"toChord",
		"anchorDots",
		"stringIndex",
		"coachingTip",
		"recommendedBpm",
	}
	for _, fld := range requiredFields {
		re := regexp.MustCompile(`\b` + fld + `\b`)
		if !re.MatchString(code) {
			t.Errorf("missing canonical model field %q in frontend/lib/", fld)
		}
	}
}

func TestAntiSlopEnforcement(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")
	dartFiles := collectFiles(t, libDir, ".dart")

	bannedPatterns := []struct {
		name string
		re   *regexp.Regexp
	}{
		{"LinearGradient", regexp.MustCompile(`\bLinearGradient\b`)},
		{"RadialGradient", regexp.MustCompile(`\bRadialGradient\b`)},
		{"SweepGradient", regexp.MustCompile(`\bSweepGradient\b`)},
		{"BoxShadow", regexp.MustCompile(`\bBoxShadow\b`)},
		{"BackdropFilter", regexp.MustCompile(`\bBackdropFilter\b`)},
		{"CircularProgressIndicator", regexp.MustCompile(`\bCircularProgressIndicator\b`)},
		{"LinearProgressIndicator", regexp.MustCompile(`\bLinearProgressIndicator\b`)},
		{"RefreshProgressIndicator", regexp.MustCompile(`\bRefreshProgressIndicator\b`)},
		{"WebView", regexp.MustCompile(`(?i)\bWebView(?:Widget|Controller)?\b|webview_flutter`)},
		{"Image.network", regexp.MustCompile(`\bImage\.network\b`)},
		{"google_fonts", regexp.MustCompile(`\bgoogle_fonts\b`)},
		{"remote HTTP/HTTPS URL", regexp.MustCompile(`https?://`)},
		{"gamification streak", regexp.MustCompile(`(?i)\bstreaks?\b`)},
		{"gamification XP", regexp.MustCompile(`(?i)\bxp\b`)},
	}

	elevationRe := regexp.MustCompile(`\belevation\s*:\s*([0-9]+(?:\.[0-9]+)?)`)
	localDevProxyURLRe := regexp.MustCompile(`^http://localhost:8080/(?:api/)?v1$`)
	httpURLMatchRe := regexp.MustCompile(`https?://[^\s'"]+`)

	for _, f := range dartFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		rel, _ := filepath.Rel(repoRoot(t), f)
		rel = filepath.ToSlash(rel)
		cleaned := stripDartComments(string(raw))
		lines := strings.Split(cleaned, "\n")

		for idx, line := range lines {
			lineNum := idx + 1
			for _, pat := range bannedPatterns {
				if pat.re.MatchString(line) {
					if pat.name == "remote HTTP/HTTPS URL" && rel == "frontend/lib/services/discover_api_client.dart" {
						urls := httpURLMatchRe.FindAllString(line, -1)
						onlyLocalDev := len(urls) > 0
						for _, u := range urls {
							if !localDevProxyURLRe.MatchString(u) {
								onlyLocalDev = false
								break
							}
						}
						if onlyLocalDev {
							continue
						}
					}
					t.Errorf("anti-slop violation [%s] at %s:%d -> %s", pat.name, rel, lineNum, strings.TrimSpace(line))
				}
			}
			for _, m := range elevationRe.FindAllStringSubmatch(line, -1) {
				val, err := strconv.ParseFloat(m[1], 64)
				if err == nil && val > 0 {
					t.Errorf("anti-slop violation [elevation > 0 (%s)] at %s:%d -> %s", m[1], rel, lineNum, strings.TrimSpace(line))
				}
			}
		}
	}
}

func TestStaticDartHygiene(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")
	dartFiles := collectFiles(t, libDir, ".dart")

	// Extract package name from pubspec.yaml
	pubspecBytes, err := os.ReadFile(filepath.Join(fe, "pubspec.yaml"))
	if err != nil {
		t.Fatalf("read pubspec.yaml: %v", err)
	}
	pkgName := ""
	nameRe := regexp.MustCompile(`(?m)^name:\s*([a-zA-Z0-9_]+)`)
	if m := nameRe.FindSubmatch(pubspecBytes); len(m) == 2 {
		pkgName = string(m[1])
	}
	if pkgName == "" {
		t.Errorf("could not parse 'name:' from frontend/pubspec.yaml")
	}

	importRe := regexp.MustCompile(`(?m)^\s*(?:import|export|part)\s+['"]([^'"]+)['"]`)

	for _, f := range dartFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		rel, _ := filepath.Rel(repoRoot(t), f)
		rel = filepath.ToSlash(rel)
		src := string(raw)

		if err := checkBalancedDelimiters(src); err != nil {
			t.Errorf("syntax balance error in %s: %v", rel, err)
		}

		cleaned := stripDartComments(src)
		for _, m := range importRe.FindAllStringSubmatch(cleaned, -1) {
			target := m[1]
			if strings.HasPrefix(target, "dart:") {
				continue
			}
			if strings.HasPrefix(target, "package:") {
				if pkgName != "" && strings.HasPrefix(target, "package:"+pkgName+"/") {
					subPath := strings.TrimPrefix(target, "package:"+pkgName+"/")
					resolved := filepath.Join(libDir, filepath.FromSlash(subPath))
					if _, err := os.Stat(resolved); err != nil {
						t.Errorf("broken package import %q in %s (expected %s)", target, rel, filepath.ToSlash(resolved))
					}
				}
				continue
			}
			// Relative import
			resolved := filepath.Clean(filepath.Join(filepath.Dir(f), filepath.FromSlash(target)))
			if _, err := os.Stat(resolved); err != nil {
				t.Errorf("broken relative import %q in %s (resolved to %s)", target, rel, filepath.ToSlash(resolved))
			}
			libAbs, _ := filepath.Abs(libDir)
			resAbs, _ := filepath.Abs(resolved)
			if !strings.HasPrefix(resAbs, libAbs+string(filepath.Separator)) && resAbs != libAbs {
				t.Errorf("relative import %q in %s escapes frontend/lib/", target, rel)
			}
		}
	}
}

func checkBalancedDelimiters(src string) error {
	type frame struct {
		ch   byte
		line int
	}
	var stack []frame
	n := len(src)
	i := 0
	line := 1

	skipString := func(quote byte, triple bool, raw bool) {
		for i < n {
			if src[i] == '\n' {
				line++
				if !triple {
					i++
					return
				}
				i++
				continue
			}
			if !raw && src[i] == '\\' && i+1 < n {
				if src[i+1] == '\n' {
					line++
				}
				i += 2
				continue
			}
			if !raw && src[i] == '$' && i+1 < n && src[i+1] == '{' {
				// String interpolation expression: recursively track braces until matching '}'
				i += 2
				depth := 1
				for i < n && depth > 0 {
					if src[i] == '\n' {
						line++
					} else if src[i] == '{' {
						depth++
					} else if src[i] == '}' {
						depth--
						if depth == 0 {
							i++
							break
						}
					} else if src[i] == '\'' || src[i] == '"' {
						q := src[i]
						t3 := i+2 < n && src[i+1] == q && src[i+2] == q
						if t3 {
							i += 3
						} else {
							i++
						}
						for i < n {
							if src[i] == '\n' {
								line++
							}
							if src[i] == '\\' && i+1 < n {
								i += 2
								continue
							}
							if t3 && i+2 < n && src[i] == q && src[i+1] == q && src[i+2] == q {
								i += 3
								break
							}
							if !t3 && src[i] == q {
								i++
								break
							}
							i++
						}
						continue
					}
					i++
				}
				continue
			}
			if triple {
				if i+2 < n && src[i] == quote && src[i+1] == quote && src[i+2] == quote {
					i += 3
					return
				}
				i++
				continue
			}
			if src[i] == quote {
				i++
				return
			}
			i++
		}
	}

	for i < n {
		ch := src[i]
		if ch == '\n' {
			line++
			i++
			continue
		}
		if i+1 < n && ch == '/' && src[i+1] == '/' {
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		if i+1 < n && ch == '/' && src[i+1] == '*' {
			i += 2
			for i < n {
				if src[i] == '\n' {
					line++
				}
				if i+1 < n && src[i] == '*' && src[i+1] == '/' {
					i += 2
					break
				}
				i++
			}
			continue
		}
		if ch == 'r' && i+1 < n && (src[i+1] == '\'' || src[i+1] == '"') {
			q := src[i+1]
			triple := i+3 < n && src[i+2] == q && src[i+3] == q
			if triple {
				i += 4
			} else {
				i += 2
			}
			skipString(q, triple, true)
			continue
		}
		if ch == '\'' || ch == '"' {
			triple := i+2 < n && src[i+1] == ch && src[i+2] == ch
			if triple {
				i += 3
			} else {
				i++
			}
			skipString(ch, triple, false)
			continue
		}
		switch ch {
		case '{', '(', '[':
			stack = append(stack, frame{ch: ch, line: line})
		case '}', ')', ']':
			if len(stack) == 0 {
				return fmt.Errorf("unmatched closing %q at line %d", ch, line)
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			expected := map[byte]byte{'{': '}', '(': ')', '[': ']'}[top.ch]
			if ch != expected {
				return fmt.Errorf("mismatched %q (opened at line %d) closed by %q at line %d", top.ch, top.line, ch, line)
			}
		}
		i++
	}
	if len(stack) > 0 {
		top := stack[len(stack)-1]
		return fmt.Errorf("unclosed %q opened at line %d", top.ch, top.line)
	}
	return nil
}

func TestBoundaryAudit(t *testing.T) {
	root := repoRoot(t)

	// 1. deploy/ may hold Milestone 5 release packaging files, but NEVER .go, .dart, .env, *.jks, or *.keystore files.
	deployDir := filepath.Join(root, "deploy")
	if _, err := os.Stat(deployDir); err == nil {
		deployFiles := collectFiles(t, deployDir, "")
		for _, f := range deployFiles {
			rel, _ := filepath.Rel(deployDir, f)
			rel = filepath.ToSlash(rel)
			base := strings.ToLower(filepath.Base(f))
			ext := strings.ToLower(filepath.Ext(f))
			isForbiddenEnv := ext == ".env" || base == ".env" ||
				(strings.HasPrefix(base, ".env.") && base != ".env.example" && base != ".env.template" && base != ".env.sample")
			if ext == ".go" || ext == ".dart" || isForbiddenEnv || ext == ".jks" || ext == ".keystore" {
				t.Errorf("boundary violation: forbidden file in deploy/: %s", rel)
			}
		}
	}

	// 2. backend/ must contain only backend/local/ and backend/proxy/ files (no frontend or test files)
	backendDir := filepath.Join(root, "backend")
	backendFiles := collectFiles(t, backendDir, "")
	if len(backendFiles) == 0 {
		t.Errorf("backend/ has no files")
	}
	for _, f := range backendFiles {
		rel, _ := filepath.Rel(backendDir, f)
		rel = filepath.ToSlash(rel)
		if !strings.HasPrefix(rel, "local/") && !strings.HasPrefix(rel, "proxy/") {
			t.Errorf("boundary violation: unexpected file in backend/ outside backend/local/ or backend/proxy/: %s", rel)
		}
		if strings.HasSuffix(rel, ".dart") {
			t.Errorf("boundary violation: Dart file inside backend/: %s", rel)
		}
	}

	// 3. frontend/ must not contain .go or .sql files
	feFiles := collectFiles(t, frontendDir(t), "")
	if len(feFiles) == 0 {
		t.Errorf("frontend/ has no files")
	}
	for _, f := range feFiles {
		rel, _ := filepath.Rel(frontendDir(t), f)
		rel = filepath.ToSlash(rel)
		if strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, ".sql") {
			t.Errorf("boundary violation: unexpected backend file in frontend/: %s", rel)
		}
	}
}

func TestFlutter350MaterialUIComplianceAndMilestone2Contracts(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")
	dartFiles := collectFiles(t, libDir, ".dart")

	pubspecBytes, err := os.ReadFile(filepath.Join(fe, "pubspec.yaml"))
	if err != nil {
		t.Fatalf("read pubspec.yaml: %v", err)
	}
	if !strings.Contains(string(pubspecBytes), "material_ui:") {
		t.Errorf("frontend/pubspec.yaml missing material_ui dependency for Flutter 3.50")
	}

	var allCode strings.Builder
	for _, f := range dartFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		rel, _ := filepath.Rel(repoRoot(t), f)
		rel = filepath.ToSlash(rel)
		cleaned := stripDartComments(string(raw))
		lines := strings.Split(cleaned, "\n")
		for idx, line := range lines {
			if strings.Contains(line, "package:flutter/material.dart") {
				t.Errorf("deprecated import [package:flutter/material.dart] at %s:%d (must use package:material_ui/material_ui.dart)", rel, idx+1)
			}
		}
		allCode.WriteString(cleaned)
		allCode.WriteByte('\n')
	}
	code := allCode.String()

	// Stitch tint tokens
	for _, tok := range []struct {
		name string
		hex  string
	}{
		{"terracottaTint", "FFEDE8"},
		{"terracottaDeep", "822801"},
		{"sageTint", "E8EFE6"},
		{"sageDeep", "2D4F36"},
	} {
		re := regexp.MustCompile(`(?i)(?:#|0xFF)` + tok.hex)
		if !re.MatchString(code) {
			t.Errorf("missing Stitch tint token %s (#%s / 0xFF%s) in frontend/lib/", tok.name, tok.hex, tok.hex)
		}
	}

	// Milestone 2 repository methods & ChordComparisonPair model
	for _, sym := range []string{
		"getEasyMode",
		"setEasyMode",
		"getFontScale",
		"setFontScale",
		"getChordBySymbol",
		"getChordComparisonPair",
		"ChordComparisonPair",
	} {
		if !regexp.MustCompile(`\b` + sym + `\b`).MatchString(code) {
			t.Errorf("missing Milestone 2 symbol %q in frontend/lib/", sym)
		}
	}
}

func TestMilestone2SongPlayerFretboardAudioAndSheet(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")

	readCleaned := func(relPath string) string {
		t.Helper()
		full := filepath.Join(libDir, filepath.FromSlash(relPath))
		raw, err := os.ReadFile(full)
		if err != nil {
			t.Fatalf("missing required Milestone 2 file frontend/lib/%s: %v", relPath, err)
		}
		return stripDartComments(string(raw))
	}

	// 1. Songbook Home routes to SongPlayerScreen and legacy preview screen is removed
	homeCode := readCleaned("screens/songbook_home_screen.dart")
	if !strings.Contains(homeCode, "SongPlayerScreen") {
		t.Errorf("songbook_home_screen.dart does not route to SongPlayerScreen")
	}
	if _, err := os.Stat(filepath.Join(libDir, "screens", "song_preview_screen.dart")); err == nil {
		t.Errorf("obsolete song_preview_screen.dart still exists; expected replacement by song_player_screen.dart")
	}

	// 2. Procedural GuitarFretboard CustomPainter
	fretCode := readCleaned("widgets/guitar_fretboard.dart")
	for _, req := range []string{
		"CustomPaint",
		"CustomPainter",
		"2.2",
		"4.5",
		"baseFret == 1",
		"1 Index • 2 Mid • 3 Ring • 4 Pinky",
		"anchorDots",
		"accentSage",
		"accentTerracotta",
	} {
		if !strings.Contains(fretCode, req) {
			t.Errorf("guitar_fretboard.dart missing procedural fretboard requirement %q", req)
		}
	}

	// 3. Offline ChordAudioEngine
	audioCode := readCleaned("audio/chord_audio_engine.dart")
	for _, req := range []string{
		"ChordAudioEngine",
		"LocalChordAudioEngine",
		"playChordStrum",
		"playStringPluck",
		"isPlaying",
		"dispose",
		"82.41",
		"329.63",
	} {
		if !strings.Contains(audioCode, req) {
			t.Errorf("chord_audio_engine.dart missing offline audio requirement %q", req)
		}
	}

	// 4. Tap-a-Chord Bottom Sheet
	sheetCode := readCleaned("widgets/tap_a_chord_sheet.dart")
	for _, req := range []string{
		"showTapAChordSheet",
		"TapAChordSheet",
		"Beginner Friendly • No Barre",
		"GuitarFretboard",
		"Hear ${voicing.symbol} Strum",
		"Compare with Standard",
		"Back to Easy",
		"dockActionSize",
		"minTouchTarget",
	} {
		if !strings.Contains(sheetCode, req) {
			t.Errorf("tap_a_chord_sheet.dart missing Tap-a-Chord requirement %q", req)
		}
	}

	// 5. SongPlayerScreen sticky bar, chord strip, charIndex alignment, and Ticker dock
	playerCode := readCleaned("screens/song_player_screen.dart")
	for _, req := range []string{
		"SongPlayerScreen",
		"Ticker",
		"UserScrollNotification",
		"Easy F: ON",
		"Easy F: OFF",
		"'Aa'",
		"Capo",
		"setEasyMode",
		"setFontScale",
		"updateScrollSpeed",
		"charIndex",
		"showTapAChordSheet",
		"dockSurface",
		"dockActionSize",
		"minTouchTarget",
		"0.5",
		"2.0",
		"strummingPattern",
	} {
		if !strings.Contains(playerCode, req) {
			t.Errorf("song_player_screen.dart missing Song Player requirement %q", req)
		}
	}
}

func TestMilestone3ChordsLibraryAndLearnerScreen(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")

	readCleaned := func(relPath string) string {
		t.Helper()
		full := filepath.Join(libDir, filepath.FromSlash(relPath))
		raw, err := os.ReadFile(full)
		if err != nil {
			t.Fatalf("missing required Milestone 3 file frontend/lib/%s: %v", relPath, err)
		}
		return stripDartComments(string(raw))
	}

	// 1. AppShell wires ChordsLibraryScreen into 3rd tab (no _ChordsPlaceholderTab)
	shellCode := readCleaned("app_shell.dart")
	if !strings.Contains(shellCode, "ChordsLibraryScreen") {
		t.Errorf("app_shell.dart does not wire ChordsLibraryScreen")
	}
	if strings.Contains(shellCode, "_ChordsPlaceholderTab") {
		t.Errorf("app_shell.dart still contains _ChordsPlaceholderTab")
	}

	// 2. Models & Audio extensions
	modelsCode := readCleaned("models/chord_models.dart")
	for _, fld := range []string{"fromVoicing", "toVoicing", "usedInSongIds", "usedInSongTitles"} {
		if !strings.Contains(modelsCode, fld) {
			t.Errorf("chord_models.dart missing Milestone 3 field %q", fld)
		}
	}
	audioCode := readCleaned("audio/chord_audio_engine.dart")
	for _, fn := range []string{"pluckString", "playTransitionPreview"} {
		if !strings.Contains(audioCode, fn) {
			t.Errorf("chord_audio_engine.dart missing Milestone 3 method %q", fn)
		}
	}
	fretCode := readCleaned("widgets/guitar_fretboard.dart")
	for _, prop := range []string{"showLegend", "showFingerNumbers", "anchorDots"} {
		if !strings.Contains(fretCode, prop) {
			t.Errorf("guitar_fretboard.dart missing property %q", prop)
		}
	}

	// 3. ChordsLibraryScreen: strictly 2-column grid, 4 filter pills, Practice Transitions banner, In N songs
	libCode := readCleaned("screens/chords_library_screen.dart")
	if !regexp.MustCompile(`crossAxisCount\s*:\s*2\b`).MatchString(libCode) {
		t.Errorf("chords_library_screen.dart missing strictly 2-column grid (crossAxisCount: 2)")
	}
	if regexp.MustCompile(`crossAxisCount\s*:\s*[3-9]`).MatchString(libCode) {
		t.Errorf("anti-slop violation: chords_library_screen.dart uses >2-column chord grid")
	}
	for _, req := range []string{
		"ChordsLibraryScreen",
		"In My Songs",
		"Easy Swaps",
		"Open Chords",
		"'All'",
		"PRACTICE TRANSITIONS",
		"C ↔ FMaj7",
		"'Practice'",
		"In $songCount songs",
		"ChordLearnerScreen",
		"minTouchTarget",
	} {
		if !strings.Contains(libCode, req) {
			t.Errorf("chords_library_screen.dart missing requirement %q", req)
		}
	}

	// 4. ChordLearnerScreen: Single Chord + Switch Drill, pluckString, Used in:, ANCHOR, Slow Metronome 40-90 BPM
	learnerCode := readCleaned("screens/chord_learner_screen.dart")
	for _, req := range []string{
		"ChordLearnerScreen",
		"Single Chord",
		"Switch Drill",
		"pluckString",
		"playTransitionPreview",
		"Used in:",
		"SongPlayerScreen",
		"ANCHOR",
		"anchorDots",
		"Slow Metronome",
		"_minBpm = 40",
		"_maxBpm = 90",
		"_metronomeBpm = 60",
		"_beatCount < 4",
		"dockActionSize",
		"minTouchTarget",
	} {
		if !strings.Contains(learnerCode, req) {
			t.Errorf("chord_learner_screen.dart missing requirement %q", req)
		}
	}
}

func TestMilestone5SqliteAudioWakelockAndManifest(t *testing.T) {
	fe := frontendDir(t)
	libDir := filepath.Join(fe, "lib")

	readCleaned := func(relPath string) string {
		t.Helper()
		full := filepath.Join(libDir, filepath.FromSlash(relPath))
		raw, err := os.ReadFile(full)
		if err != nil {
			t.Fatalf("missing required Milestone 5 file frontend/lib/%s: %v", relPath, err)
		}
		return stripDartComments(string(raw))
	}

	// 1. SqliteLocalSongRepository contract, schema parity, and main/home wiring
	sqliteCode := readCleaned("repositories/sqlite_local_song_repository.dart")
	for _, req := range []string{
		"class SqliteLocalSongRepository implements LocalSongRepository",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"CREATE VIRTUAL TABLE IF NOT EXISTS songs_fts USING fts5",
		"songs_ai",
		"songs_ad",
		"songs_au",
		"CREATE TABLE IF NOT EXISTS chords",
		"CREATE TABLE IF NOT EXISTS app_preferences",
		"static Future<SqliteLocalSongRepository> open(",
		"Future<void> flush()",
		"Future<void> close()",
		"searchSongsFts(",
		"songs_fts MATCH ?",
		"markSongPlayed(",
	} {
		if !strings.Contains(sqliteCode, req) {
			t.Errorf("sqlite_local_song_repository.dart missing Milestone 5 requirement %q", req)
		}
	}

	mainCode := readCleaned("main.dart")
	for _, req := range []string{
		"WidgetsFlutterBinding.ensureInitialized()",
		"SqliteLocalSongRepository.open()",
		"BundledLocalSongRepository()",
	} {
		if !strings.Contains(mainCode, req) {
			t.Errorf("main.dart missing Milestone 5 SQLite boot wiring %q", req)
		}
	}

	homeCode := readCleaned("screens/songbook_home_screen.dart")
	if !strings.Contains(homeCode, "SqliteLocalSongRepository") || !strings.Contains(homeCode, "markSongPlayed(") {
		t.Errorf("songbook_home_screen.dart must persist last_played_at via markSongPlayed for both repositories")
	}

	// 2. AndroidManifest.xml label HE KETIYAMA
	manifestPath := filepath.Join(fe, "android", "app", "src", "main", "AndroidManifest.xml")
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read AndroidManifest.xml: %v", err)
	}
	if !strings.Contains(string(manifestBytes), `android:label="HE KETIYAMA"`) {
		t.Errorf("AndroidManifest.xml missing android:label=\"HE KETIYAMA\"")
	}

	// 3. ScreenWakelock service + SongPlayerScreen & ChordLearnerScreen integration
	wakelockCode := readCleaned("services/screen_wakelock.dart")
	for _, req := range []string{
		"package:wakelock_plus/wakelock_plus.dart",
		"class ScreenWakelock",
		"static Future<void> enable()",
		"static Future<void> disable()",
		"MissingPluginException",
		"PlatformException",
	} {
		if !strings.Contains(wakelockCode, req) {
			t.Errorf("screen_wakelock.dart missing requirement %q", req)
		}
	}

	playerCode := readCleaned("screens/song_player_screen.dart")
	if !strings.Contains(playerCode, "ScreenWakelock.enable()") || !strings.Contains(playerCode, "ScreenWakelock.disable()") {
		t.Errorf("song_player_screen.dart missing ScreenWakelock.enable()/disable() integration")
	}

	learnerCode := readCleaned("screens/chord_learner_screen.dart")
	if !strings.Contains(learnerCode, "ScreenWakelock.enable()") || !strings.Contains(learnerCode, "ScreenWakelock.disable()") {
		t.Errorf("chord_learner_screen.dart missing ScreenWakelock.enable()/disable() integration")
	}
	if !strings.Contains(learnerCode, "playMetronomeTick(") {
		t.Errorf("chord_learner_screen.dart missing playMetronomeTick integration")
	}

	// 4. Karplus-Strong AcousticWavSynth + LocalChordAudioEngine integration
	synthCode := readCleaned("audio/acoustic_wav_synth.dart")
	for _, req := range []string{
		"class AcousticWavSynth",
		"sampleRate = 22050",
		"synthesizePluckWav",
		"synthesizeStrumWav",
		"synthesizeMetronomeTickWav",
		"encodePcm16MonoWav",
	} {
		if !strings.Contains(synthCode, req) {
			t.Errorf("acoustic_wav_synth.dart missing requirement %q", req)
		}
	}

	audioCode := readCleaned("audio/chord_audio_engine.dart")
	for _, req := range []string{
		"AudioBytePlayer",
		"AudioPlayersBytePlayer",
		"BytesSource",
		"AcousticWavSynth",
		"synthesizeStrumWav",
		"synthesizePluckWav",
		"synthesizeMetronomeTickWav",
		"playMetronomeTick",
		"MissingPluginException",
		"PlatformException",
	} {
		if !strings.Contains(audioCode, req) {
			t.Errorf("chord_audio_engine.dart missing Milestone 5 audio requirement %q", req)
		}
	}

	// 5. pubspec.yaml Milestone 5 dependencies and zero forbidden packages
	pubspecBytes, err := os.ReadFile(filepath.Join(fe, "pubspec.yaml"))
	if err != nil {
		t.Fatalf("read frontend/pubspec.yaml: %v", err)
	}
	pubspec := string(pubspecBytes)
	for _, dep := range []string{"sqflite:", "path_provider:", "path:", "audioplayers:", "wakelock_plus:"} {
		if !strings.Contains(pubspec, dep) {
			t.Errorf("frontend/pubspec.yaml missing Milestone 5 dependency %q", dep)
		}
	}
	for _, forbiddenDep := range []string{"http:", "dio:", "webview_flutter", "google_fonts", "firebase_analytics", "google_mobile_ads"} {
		if strings.Contains(pubspec, forbiddenDep) {
			t.Errorf("frontend/pubspec.yaml contains forbidden dependency %q", forbiddenDep)
		}
	}
}
