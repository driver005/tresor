package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testSuite struct {
	t *testing.T
}

func TestStarterTheme(t *testing.T) {
	(&testSuite{t: t}).starterTheme()
}

func TestRootThemeMatchesStarter(t *testing.T) {
	(&testSuite{t: t}).rootThemeMatchesStarter()
}

func TestThemeErrors(t *testing.T) {
	(&testSuite{t: t}).themeErrors()
}

func TestTargetOutputs(t *testing.T) {
	(&testSuite{t: t}).targetOutputs()
}

func TestFlexContract(t *testing.T) {
	(&testSuite{t: t}).flexContract()
}

func TestCLIWorkflow(t *testing.T) {
	(&testSuite{t: t}).cliWorkflow()
}

func TestManifestSafety(t *testing.T) {
	(&testSuite{t: t}).manifestSafety()
}

func TestRuntimeThemes(t *testing.T) {
	(&testSuite{t: t}).runtimeThemes()
}

func (s *testSuite) mustParse(path string, source string) theme {
	s.t.Helper()
	parsed, err := (parser{path: path}).parse([]byte(source))
	if err != nil {
		s.t.Fatalf("parse starter theme: %v", err)
	}
	return parsed
}

func (s *testSuite) starterTheme() {
	s.t.Helper()
	parsed := s.mustParse("tresor.yaml", starterTheme)
	if parsed.name != "tresor" {
		s.t.Fatalf("unexpected theme name %q", parsed.name)
	}
	brand, _ := parsed.colors.get("brand")
	blue, _ := parsed.colors.get("mocha-blue")
	if brand != blue {
		s.t.Errorf("palette alias brand resolved to %s, want %s", brand.hex(), blue.hex())
	}
	gutter, _ := parsed.spacing.get("gutter")
	lg, _ := parsed.spacing.get("lg")
	if gutter != lg {
		s.t.Errorf("spacing alias gutter resolved to %s, want %s", gutter.px(), lg.px())
	}
	if parsed.variants.length() != 4 {
		s.t.Errorf("expected 4 variants, got %d", parsed.variants.length())
	}
	lightName, _ := parsed.defaultVariant("light")
	darkName, _ := parsed.defaultVariant("dark")
	if lightName != "latte" || darkName != "mocha" {
		s.t.Errorf("default variants resolved to light=%q dark=%q, want latte/mocha", lightName, darkName)
	}
	primary, _ := parsed.semanticColors.get("primary")
	if primary.get("latte").hex() != "#1e66f5" || primary.get("mocha").hex() != "#89b4fa" {
		s.t.Errorf("primary variant colors resolved to latte=%s mocha=%s", primary.get("latte").hex(), primary.get("mocha").hex())
	}
	primaryForeground, _ := parsed.semanticColors.get("primaryForeground")
	if primaryForeground.get("latte").hex() != "#eff1f5" || primaryForeground.get("mocha").hex() != "#1e1e2e" {
		s.t.Errorf("on-accent colors must use Base, got latte=%s mocha=%s", primaryForeground.get("latte").hex(), primaryForeground.get("mocha").hex())
	}
	syntaxNumber, _ := parsed.semanticColors.get("syntaxNumber")
	syntaxComment, _ := parsed.semanticColors.get("syntaxComment")
	cursor, _ := parsed.semanticColors.get("cursor")
	if syntaxNumber.get("mocha").hex() != "#fab387" || syntaxComment.get("mocha").hex() != "#9399b2" || cursor.get("mocha").hex() != "#f5e0dc" {
		s.t.Errorf("editor syntax mapping does not match Catppuccin style guide: number=%s comment=%s cursor=%s", syntaxNumber.get("mocha").hex(), syntaxComment.get("mocha").hex(), cursor.get("mocha").hex())
	}
	label, _ := parsed.textStyles.get("label")
	if label.size != 13 || label.weight != 500 || label.family == "" {
		s.t.Errorf("label text style resolved incorrectly: %+v", label)
	}
	if parsed.semanticColors.length() != 44 {
		s.t.Errorf("expected 44 semantic colors, got %d", parsed.semanticColors.length())
	}
	for _, item := range (targetRegistry{}).standard().targets {
		files, err := item.generate(parsed)
		if err != nil {
			s.t.Errorf("%s generation failed: %v", item.id(), err)
			continue
		}
		if len(files) == 0 {
			s.t.Errorf("%s generated no files", item.id())
		}
		for _, file := range files {
			if len(file.content) == 0 {
				s.t.Errorf("%s generated empty file %s", item.id(), file.path)
			}
		}
	}

	extra := strings.Replace(starterTheme, "zIndex:\n", "zIndex:\n  type: 5\n", 1)
	extra = strings.Replace(extra, "\n# All dimensions are logical pixels.", "\n  type:\n    latte: \"{colors.latte-text}\"\n    frappe: \"{colors.frappe-text}\"\n    macchiato: \"{colors.macchiato-text}\"\n    mocha: \"{colors.mocha-text}\"\n\n# All dimensions are logical pixels.", 1)
	withKeywords := s.mustParse("tresor-extra.yaml", extra)
	generated, err := (gpuiTarget{}).generate(withKeywords)
	if err != nil {
		s.t.Fatalf("gpui generation with extra tokens failed: %v", err)
	}
	for _, file := range generated {
		if file.path != "theme.rs" {
			continue
		}
		for _, marker := range []string{"pub type_: Rgba,", "pub type_: i32,", "type_: rgb(0x4C4F69)", "type_: 5,"} {
			if !strings.Contains(string(file.content), marker) {
				s.t.Errorf("gpui theme is missing escaped keyword field %q", marker)
			}
		}
	}
}

func (s *testSuite) rootThemeMatchesStarter() {
	s.t.Helper()
	data, err := os.ReadFile("tresor.yaml")
	if err != nil {
		s.t.Fatalf("read root tresor.yaml: %v", err)
	}
	if string(data) != starterTheme {
		s.t.Errorf("tresor.yaml differs from the starter theme in starter.go; regenerate it with tresor init --force")
	}
}

func (s *testSuite) themeErrors() {
	s.t.Helper()
	cases := []struct {
		name  string
		old   string
		new   string
		first bool
		want  string
	}{
		{
			name: "unknown top-level field",
			old:  "zIndex:\n",
			new:  "bogus: true\nzIndex:\n",
			want: `unknown top-level field "bogus"`,
		},
		{
			name: "invalid color literal",
			old:  "  latte-rosewater: \"#dc8a78\"",
			new:  "  latte-rosewater: \"rosewater\"",
			want: "must be a hex value",
		},
		{
			name: "reference cycle",
			old:  "  brand: \"{colors.mocha-blue}\"\n  shadow-soft",
			new:  "  brand: \"{colors.cycle-a}\"\n  cycle-a: \"{colors.brand}\"\n  shadow-soft",
			want: "reference cycle detected",
		},
		{
			name: "missing semantic mode",
			old:  "  primary:\n    latte: \"{colors.latte-blue}\"\n    frappe: \"{colors.frappe-blue}\"\n    macchiato: \"{colors.macchiato-blue}\"\n    mocha: \"{colors.mocha-blue}\"",
			new:  "  primary:\n    latte: \"{colors.latte-blue}\"\n    frappe: \"{colors.frappe-blue}\"\n    macchiato: \"{colors.macchiato-blue}\"",
			want: `must define a value for variant "mocha"`,
		},
		{
			name: "missing required semantic role",
			old:  "  placeholder:\n",
			new:  "  placeholderAlias:\n",
			want: "semanticColors.placeholder is required by the base components",
		},
		{
			name: "negative spacing",
			old:  "spacing:\n  xs: 4\n",
			new:  "spacing:\n  xs: -4\n",
			want: "must not be negative",
		},
		{
			name: "missing required text style",
			old:  "  label-sm:\n",
			new:  "  label-small:\n",
			want: "textStyles.label-sm is required by the base components",
		},
		{
			name:  "unknown text style property",
			old:   "    letterSpacing: \"{typography.letterSpacings.normal}\"\n",
			new:   "    letterSpacing: \"{typography.letterSpacings.normal}\"\n    bogus: 1\n",
			first: true,
			want:  `unknown text style property "bogus"`,
		},
		{
			name: "invalid easing",
			old:  "    standard: [0.2, 0, 0, 1]",
			new:  "    standard: [0.2, 0, 1]",
			want: "needs exactly four numbers",
		},
		{
			name: "unknown mode",
			old:  "  placeholder:\n    latte: \"{colors.latte-overlay1}\"\n    frappe: \"{colors.frappe-overlay1}\"\n    macchiato: \"{colors.macchiato-overlay1}\"\n    mocha: \"{colors.mocha-overlay1}\"",
			new:  "  placeholder:\n    latte: \"{colors.latte-overlay1}\"\n    frappe: \"{colors.frappe-overlay1}\"\n    macchiato: \"{colors.macchiato-overlay1}\"\n    mocha: \"{colors.mocha-overlay1}\"\n    dim: \"{colors.mocha-text}\"",
			want: `unknown variant "dim"`,
		},
		{
			name: "unknown reference target",
			old:  `  gutter: "{spacing.lg}"`,
			new:  `  gutter: "{spacing.huge}"`,
			want: `reference "spacing.huge" does not exist`,
		},
		{
			name: "unsafe theme name",
			old:  "name: tresor\n",
			new:  "name: \"tresor */ .x\"\n",
			want: "must start with a letter or digit",
		},
		{
			name: "unsafe font family",
			old:  "    sans: \"IBM Plex Sans, Geist, 'Avenir Next', 'Noto Sans', system-ui, sans-serif\"",
			new:  "    sans: \"IBM Plex Sans; color: red\"",
			want: "without braces, semicolons, comments, or control characters",
		},
		{
			name: "YAML alias rejection",
			old:  "  latte-rosewater: \"#dc8a78\"",
			new:  "  anchor-rosewater: &anchor \"#dc8a78\"\n  latte-rosewater: *anchor",
			want: "YAML anchors and aliases are not supported",
		},
		{
			name: "YAML merge key rejection",
			old:  "semanticColors:\n",
			new:  "semanticColors:\n  <<: 1\n",
			want: "YAML merge keys are not supported",
		},
		{
			name: "non-finite duration",
			old:  "    fast: 90",
			new:  "    fast: \"1e308s\"",
			want: "is out of range",
		},
		{
			name: "non-finite shadow offset",
			old:  "  sm:\n    x: 0\n    y: 1\n    blur: 2",
			new:  "  sm:\n    x: 0\n    y: Inf\n    blur: 2",
			want: "must be a finite number",
		},
		{
			name: "numeric theme name",
			old:  "name: tresor\n",
			new:  "name: 123\n",
			want: "must be a string",
		},
	}
	for _, testCase := range cases {
		source := starterTheme
		if testCase.first {
			source = strings.Replace(source, testCase.old, testCase.new, 1)
		} else {
			source = strings.ReplaceAll(source, testCase.old, testCase.new)
		}
		if source == starterTheme {
			s.t.Errorf("%s: test setup did not change the theme", testCase.name)
			continue
		}
		_, err := (parser{path: "tresor.yaml"}).parse([]byte(source))
		if err == nil {
			s.t.Errorf("%s: expected an error containing %q", testCase.name, testCase.want)
			continue
		}
		if !strings.Contains(err.Error(), testCase.want) {
			s.t.Errorf("%s: error %q does not contain %q", testCase.name, err.Error(), testCase.want)
		}
	}

	if _, err := (parser{path: "tresor.yaml"}).parse(nil); err == nil || !strings.Contains(err.Error(), "theme file is empty") {
		s.t.Errorf("empty theme should report an empty-file diagnostic, got %v", err)
	}
	noSans := strings.ReplaceAll(starterTheme, "typography.families.sans", "typography.families.base")
	noSans = strings.Replace(noSans, "    sans:", "    base:", 1)
	if _, err := (parser{path: "tresor.yaml"}).parse([]byte(noSans)); err == nil || !strings.Contains(err.Error(), "typography.families.sans is required") {
		s.t.Errorf("missing sans family should fail the component contract, got %v", err)
	}
	bellFamily := strings.Replace(starterTheme, "    sans: \"IBM Plex Sans, Geist, 'Avenir Next', 'Noto Sans', system-ui, sans-serif\"", "    sans: \"Geist \\a\"", 1)
	if _, err := (parser{path: "tresor.yaml"}).parse([]byte(bellFamily)); err == nil || !strings.Contains(err.Error(), "control characters") {
		s.t.Errorf("font family with a control character should be rejected, got %v", err)
	}
	numericFamily := strings.Replace(starterTheme, "    mono: \"'JetBrains Mono', 'Berkeley Mono', 'Geist Mono', 'SFMono-Regular', Menlo, Consolas, monospace\"", "    mono: 123", 1)
	if _, err := (parser{path: "tresor.yaml"}).parse([]byte(numericFamily)); err == nil || !strings.Contains(err.Error(), "typography.families.mono: must be a string") {
		s.t.Errorf("numeric font family should be rejected, got %v", err)
	}
}

func (s *testSuite) filesFor(item target) map[string]string {
	s.t.Helper()
	parsed := s.mustParse("tresor.yaml", starterTheme)
	generated, err := item.generate(parsed)
	if err != nil {
		s.t.Fatalf("%s generation failed: %v", item.id(), err)
	}
	result := make(map[string]string, len(generated))
	for _, file := range generated {
		result[file.path] = string(file.content)
	}
	return result
}

func (s *testSuite) targetOutputs() {
	s.t.Helper()
	registry := (targetRegistry{}).standard()
	wantOrder := []string{"htmx", "svelte", "react", "react-native", "expo", "gpui"}
	gotOrder := registry.ids()
	if strings.Join(gotOrder, ",") != strings.Join(wantOrder, ",") {
		s.t.Fatalf("target order = %v, want %v", gotOrder, wantOrder)
	}
	for _, id := range wantOrder {
		item, ok := registry.find(id)
		if !ok {
			s.t.Fatalf("target %s missing", id)
		}
		files := s.filesFor(item)
		for path, content := range files {
			if strings.HasSuffix(path, ".css") || strings.HasSuffix(path, ".tsx") || strings.HasSuffix(path, ".ts") || strings.HasSuffix(path, ".svelte") || strings.HasSuffix(path, ".rs") || strings.HasSuffix(path, ".html") {
				if !strings.Contains(content, "Code generated by tresor. DO NOT EDIT.") {
					s.t.Errorf("%s/%s is missing the generated header", id, path)
				}
			}
			if strings.HasSuffix(path, ".svelte") && !strings.HasPrefix(content, "<!-- Code generated by tresor. DO NOT EDIT. -->\n") {
				s.t.Errorf("%s/%s must use an HTML comment header, not a JavaScript comment", id, path)
			}
		}
	}
	required := map[string][]string{
		"htmx":         {"styles.css", "examples.html", "storybook.html", "theme-runtime.js", "themes.js", "components.js", "charts.js", "themes.json", "themes/tresor.json"},
		"react":        {"styles.css", "theme.ts", "Button.tsx", "Input.tsx", "Card.tsx", "Badge.tsx", "Layout.tsx", "FuzzyFinder.tsx", "BufferList.tsx", "FileTree.tsx", "Charts.tsx", "DataTable.tsx", "Controls.tsx", "Diagnostics.tsx", "themes.ts", "theme-runtime.ts", "ThemeProvider.tsx", "themes.json", "themes/tresor.json", "index.ts"},
		"svelte":       {"styles.css", "theme.ts", "types.ts", "Button.svelte", "Input.svelte", "Card.svelte", "Badge.svelte", "Flex.svelte", "Row.svelte", "Column.svelte", "FuzzyFinder.svelte", "BufferList.svelte", "FileTree.svelte", "BarChart.svelte", "Sparkline.svelte", "Diagnostics.svelte", "LineChart.svelte", "DonutChart.svelte", "Heatmap.svelte", "DataTable.svelte", "Pagination.svelte", "Toggle.svelte", "Checkbox.svelte", "Select.svelte", "Textarea.svelte", "Slider.svelte", "SegmentedControl.svelte", "Tabs.svelte", "Modal.svelte", "Popover.svelte", "chart-options.ts", "themes.ts", "theme-runtime.ts", "ThemeProvider.svelte", "theme-context.ts", "themes.json", "themes/tresor.json", "index.ts"},
		"react-native": {"theme.ts", "ThemeProvider.tsx", "Button.tsx", "Input.tsx", "Card.tsx", "Badge.tsx", "Layout.tsx", "FuzzyFinder.tsx", "BufferList.tsx", "FileTree.tsx", "Charts.tsx", "DataTable.tsx", "Controls.tsx", "Diagnostics.tsx", "theme-packs.ts", "themes.json", "themes/tresor.json", "index.ts"},
		"expo":         {"theme.ts", "ThemeProvider.tsx", "Button.tsx", "Input.tsx", "Card.tsx", "Badge.tsx", "Layout.tsx", "FuzzyFinder.tsx", "BufferList.tsx", "FileTree.tsx", "Charts.tsx", "DataTable.tsx", "Controls.tsx", "Diagnostics.tsx", "theme-packs.ts", "themes.json", "themes/tresor.json", "index.ts"},
		"gpui":         {"mod.rs", "theme.rs", "theme_registry.rs", "components.rs", "themes.json", "themes/tresor.json"},
	}
	for id, paths := range required {
		item, _ := registry.find(id)
		files := s.filesFor(item)
		for _, path := range paths {
			if _, ok := files[path]; !ok {
				s.t.Errorf("%s is missing output %s", id, path)
			}
		}
	}
	for _, id := range []string{"react", "svelte", "react-native"} {
		item, _ := registry.find(id)
		index := s.filesFor(item)["index.ts"]
		for _, name := range []string{"FuzzyFinder", "BufferList", "FileTree", "BarChart", "Sparkline", "Diagnostics", "LineChart", "DonutChart", "Heatmap", "DataTable", "Pagination", "ThemeProvider", "useTheme", "defaultThemePacks"} {
			if !strings.Contains(index, name) {
				s.t.Errorf("%s/index.ts does not export %s", id, name)
			}
		}
	}
	expoItem, _ := registry.find("expo")
	rnItem, _ := registry.find("react-native")
	expoFiles := s.filesFor(expoItem)
	rnFiles := s.filesFor(rnItem)
	if len(expoFiles) != len(rnFiles) {
		s.t.Errorf("expo generated %d files, react-native generated %d", len(expoFiles), len(rnFiles))
	}
	for path, content := range rnFiles {
		if expoFiles[path] != content {
			s.t.Errorf("expo/%s differs from react-native/%s", path, path)
		}
	}

	htmxItem, _ := registry.find("htmx")
	css := s.filesFor(htmxItem)["styles.css"]
	for _, marker := range []string{
		"[data-theme=\"latte\"]",
		"[data-theme=\"frappe\"]",
		"[data-theme=\"macchiato\"]",
		"[data-theme=\"mocha\"]",
		"@media (prefers-color-scheme: dark)",
		"--trs-color-primary: #1e66f5;",
		"--trs-color-primary: #89b4fa;",
	} {
		if !strings.Contains(css, marker) {
			s.t.Errorf("htmx/styles.css is missing mode marker %q", marker)
		}
	}
	componentsJS := s.filesFor(htmxItem)["components.js"]
	for _, marker := range []string{"TresorComponents", "function mount", "data-tresor-action", "trs:change", "handlers"} {
		if !strings.Contains(componentsJS, marker) {
			s.t.Errorf("htmx/components.js is missing %q", marker)
		}
	}
	storybook := s.filesFor(htmxItem)["storybook.html"]
	for _, marker := range []string{`data-story="button"`, `data-story="bar-chart"`, `data-story="settings"`, `id="sb-log-list"`, `src="components.js"`, `src="charts.js"`} {
		if !strings.Contains(storybook, marker) {
			s.t.Errorf("htmx/storybook.html is missing marker %q", marker)
		}
	}
	examples := s.filesFor(htmxItem)["examples.html"]
	for _, marker := range []string{`data-tresor-component="settings"`, `data-tresor-component="table"`, `data-tresor-component="file-tree"`, `data-tresor-palette-item`, `data-tresor-buffer-item`, `demo-callback-log`, `src="components.js"`, `storybook.html`} {
		if !strings.Contains(examples, marker) {
			s.t.Errorf("htmx/examples.html is missing interactive marker %q", marker)
		}
	}
	rnTheme := rnFiles["theme.ts"]
	for _, marker := range []string{`"latte": {`, `"mocha": {`, `"primary": "#1e66f5"`, `"primary": "#89b4fa"`} {
		if !strings.Contains(rnTheme, marker) {
			s.t.Errorf("react-native/theme.ts is missing %q", marker)
		}
	}
	gpuiItem, _ := registry.find("gpui")
	rustTheme := s.filesFor(gpuiItem)["theme.rs"]
	for _, marker := range []string{"pub fn latte() -> Self", "pub fn mocha() -> Self", "pub fn for_mode(mode: ThemeMode) -> Self", "rgb(0x1E66F5)", "rgb(0x89B4FA)"} {
		if !strings.Contains(rustTheme, marker) {
			s.t.Errorf("gpui/theme.rs is missing %q", marker)
		}
	}
}

func (s *testSuite) cssBlock(css string, selector string) string {
	s.t.Helper()
	start := strings.Index(css, selector+" {")
	if start < 0 {
		s.t.Fatalf("selector %q not found in CSS", selector)
	}
	end := strings.Index(css[start:], "}")
	if end < 0 {
		s.t.Fatalf("selector %q is not closed", selector)
	}
	return css[start : start+end+1]
}

func (s *testSuite) flexContract() {
	s.t.Helper()
	files := s.filesFor(htmxTarget{})
	css := files["styles.css"]
	lowerCSS := strings.ToLower(css)
	for _, forbidden := range []string{"display: grid", "grid-template", "float:", "position: absolute"} {
		if strings.Contains(lowerCSS, forbidden) {
			s.t.Errorf("generated CSS contains forbidden layout rule %q", forbidden)
		}
	}
	for _, selector := range []string{".trs-fill", ".trs-flex", ".trs-button", ".trs-input", ".trs-card", ".trs-badge", ".trs-icon-button", ".trs-chip", ".trs-banner", ".trs-callout", ".trs-tooltip", ".trs-context-menu", ".trs-progress", ".trs-avatar", ".trs-disclosure", ".trs-empty-state", ".trs-data-table", ".trs-fuzzy-finder", ".trs-buffer-list", ".trs-file-tree", ".trs-chart", ".trs-sparkline", ".trs-donut", ".trs-heatmap", ".trs-diagnostics", ".trs-pagination", ".trs-select", ".trs-textarea", ".trs-checkbox", ".trs-radio", ".trs-slider", ".trs-segmented", ".trs-skeleton", ".trs-spinner", ".trs-divider", ".trs-toolbar", ".trs-modal", ".trs-popover", ".trs-settings"} {
		block := s.cssBlock(css, selector)
		for _, declaration := range []string{"display: flex;", "width: 100%;", "height: 100%;", "max-width: 100%;", "max-height: 100%;", "min-width: 0;", "min-height: 0;", "flex-shrink: 1;"} {
			if !strings.Contains(block, declaration) {
				s.t.Errorf("%s block is missing %q", selector, declaration)
			}
		}
	}
	for _, id := range []string{"svelte", "react"} {
		item, _ := (targetRegistry{}).standard().find(id)
		if s.filesFor(item)["styles.css"] != css {
			s.t.Errorf("%s/styles.css differs from htmx/styles.css", id)
		}
	}
	for _, path := range []string{"Button.tsx", "Input.tsx", "Card.tsx", "Badge.tsx", "Layout.tsx", "FuzzyFinder.tsx", "BufferList.tsx", "FileTree.tsx", "Charts.tsx", "DataTable.tsx", "Diagnostics.tsx"} {
		item, _ := (targetRegistry{}).standard().find("react-native")
		content := s.filesFor(item)[path]
		for _, declaration := range []string{`display: "flex"`, `width: "100%"`, `height: "100%"`, `maxWidth: "100%"`, `maxHeight: "100%"`, "minWidth: 0", "minHeight: 0", "flexShrink: 1"} {
			if !strings.Contains(content, declaration) {
				s.t.Errorf("react-native/%s is missing %s", path, declaration)
			}
		}
	}
	gpuiItem, _ := (targetRegistry{}).standard().find("gpui")
	components := s.filesFor(gpuiItem)["components.rs"]
	for _, declaration := range []string{"fn fill() -> Div", ".size_full()", ".max_w_full()", ".max_h_full()", ".flex()", ".min_w(px(0.0))", ".min_h(px(0.0))", "pub fn fuzzy_finder(", "pub fn buffer_list(", "pub fn file_tree(", "pub fn bar_chart(", "pub fn sparkline(", "pub fn diagnostics(", "pub fn line_chart(", "pub fn donut_chart(", "pub fn heatmap(", "pub fn data_table(", "pub fn pagination("} {
		if !strings.Contains(components, declaration) {
			s.t.Errorf("gpui/components.rs is missing %s", declaration)
		}
	}
	if strings.Contains(components, ".w(px(") || strings.Contains(components, ".h(px(") {
		s.t.Errorf("gpui/components.rs contains a fixed root dimension")
	}
	if count := strings.Count(components, "fill()"); count < 18 {
		s.t.Errorf("expected every GPUI component builder to call fill(), found %d calls", count)
	}
}

func (s *testSuite) runtimeThemes() {
	s.t.Helper()
	dir := s.t.TempDir()
	first := filepath.Join(dir, "tresor.yaml")
	second := filepath.Join(dir, "ember.yaml")
	out := filepath.Join(dir, "out")
	if err := os.WriteFile(first, []byte(starterTheme), 0o644); err != nil {
		s.t.Fatalf("write first theme: %v", err)
	}
	alt := strings.Replace(starterTheme, "name: tresor", "name: ember", 1)
	if err := os.WriteFile(second, []byte(alt), 0o644); err != nil {
		s.t.Fatalf("write second theme: %v", err)
	}
	code, stdout, stderr := s.runCLI("generate", "htmx", "--theme", first, "--theme", second, "--default-theme", "tresor", "--out", out)
	if code != 0 || stderr != "" {
		s.t.Fatalf("multi-theme generate failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	raw, err := os.ReadFile(filepath.Join(out, "htmx", "themes.json"))
	if err != nil {
		s.t.Fatalf("read themes.json: %v", err)
	}
	var packs []map[string]any
	if err := json.Unmarshal(raw, &packs); err != nil {
		s.t.Fatalf("decode themes.json: %v", err)
	}
	if len(packs) != 2 || packs[0]["id"] != "tresor" || packs[1]["id"] != "ember" {
		s.t.Fatalf("unexpected theme packs: %+v", packs)
	}
	variants, _ := packs[0]["variants"].(map[string]any)
	mocha, ok := variants["mocha"].(map[string]any)
	if !ok {
		s.t.Fatalf("first pack is missing mocha variant")
	}
	tokens, _ := mocha["tokens"].(map[string]any)
	cssVars, _ := tokens["cssVars"].(map[string]any)
	if cssVars["--trs-color-background"] != "#1e1e2e" {
		s.t.Errorf("pack css vars missing mocha background: %v", cssVars["--trs-color-background"])
	}
	if code, _, stderr = s.runCLI("generate", "htmx", "--theme", first, "--theme", second, "--default-theme", "tresor", "--out", out, "--check"); code != 0 || stderr != "" {
		s.t.Errorf("multi-theme check failed: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr = s.runCLI("generate", "htmx", "--theme", first, "--theme", first, "--out", out); code != 1 || !strings.Contains(stderr, "duplicate theme id") {
		s.t.Errorf("duplicate theme id should fail: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr = s.runCLI("generate", "htmx", "--theme", first, "--theme", second, "--default-theme", "missing", "--out", out); code != 1 || !strings.Contains(stderr, "default theme") {
		s.t.Errorf("missing default theme should fail: code=%d stderr=%q", code, stderr)
	}
}

func (s *testSuite) runCLI(args ...string) (int, string, string) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cli := app{in: strings.NewReader(""), out: &stdout, errOut: &stderr}
	code := cli.run(args)
	return code, stdout.String(), stderr.String()
}

func (s *testSuite) cliWorkflow() {
	s.t.Helper()
	dir := s.t.TempDir()
	themePath := filepath.Join(dir, "tresor.yaml")
	outDir := filepath.Join(dir, "out")

	code, stdout, stderr := s.runCLI("init", "--theme", themePath)
	if code != 0 || !strings.Contains(stdout, "wrote") || stderr != "" {
		s.t.Fatalf("init failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	written, err := os.ReadFile(themePath)
	if err != nil {
		s.t.Fatalf("read initialized theme: %v", err)
	}
	if string(written) != starterTheme {
		s.t.Errorf("init wrote a theme different from starterTheme")
	}
	if code, _, stderr = s.runCLI("init", "--theme", themePath); code != 1 || !strings.Contains(stderr, "already exists") {
		s.t.Errorf("second init should refuse to overwrite: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr = s.runCLI("init", "--theme", themePath, "--force"); code != 0 || stderr != "" {
		s.t.Errorf("init --force failed: code=%d stderr=%q", code, stderr)
	}
	if code, stdout, stderr = s.runCLI("validate", "--theme", themePath); code != 0 || !strings.Contains(stdout, "valid") {
		s.t.Errorf("validate failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if code, _, _ = s.runCLI("validate", "--theme", filepath.Join(dir, "missing.yaml")); code != 1 {
		s.t.Errorf("validate missing file should exit 1, got %d", code)
	}
	if code, stdout, _ = s.runCLI("targets"); code != 0 || !strings.Contains(stdout, "react-native") || !strings.Contains(stdout, "gpui") {
		s.t.Errorf("targets output incomplete: code=%d stdout=%q", code, stdout)
	}

	if code, _, stderr = s.runCLI("generate", "all", "--theme", themePath, "--out", outDir); code != 0 {
		s.t.Fatalf("generate all failed: %q", stderr)
	}
	for _, id := range (targetRegistry{}).standard().ids() {
		if _, err := os.Stat(filepath.Join(outDir, id, manifestName)); err != nil {
			s.t.Errorf("%s manifest missing after generate all: %v", id, err)
		}
	}
	if code, stdout, stderr = s.runCLI("generate", "all", "--theme", themePath, "--out", outDir, "--check"); code != 0 || !strings.Contains(stdout, "up to date") {
		s.t.Errorf("check after generate failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	buttonPath := filepath.Join(outDir, "react", "Button.tsx")
	original, err := os.ReadFile(buttonPath)
	if err != nil {
		s.t.Fatalf("read generated Button.tsx: %v", err)
	}
	if err := os.WriteFile(buttonPath, append(original, []byte("// local edit\n")...), 0o644); err != nil {
		s.t.Fatalf("modify Button.tsx: %v", err)
	}
	if code, _, stderr = s.runCLI("generate", "react", "--theme", themePath, "--out", outDir); code != 1 || !strings.Contains(stderr, "refusing to overwrite") {
		s.t.Errorf("generate should refuse local edit: code=%d stderr=%q", code, stderr)
	}
	edited, _ := os.ReadFile(buttonPath)
	if !strings.Contains(string(edited), "// local edit") {
		s.t.Errorf("refused generate still changed the local edit")
	}
	if code, _, stderr = s.runCLI("generate", "react", "--theme", themePath, "--out", outDir, "--check"); code != 1 || !strings.Contains(stderr, "out of date") {
		s.t.Errorf("check should detect local edit: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr = s.runCLI("generate", "react", "--theme", themePath, "--out", outDir, "--force"); code != 0 {
		s.t.Errorf("generate --force failed: %q", stderr)
	}
	restored, _ := os.ReadFile(buttonPath)
	if string(restored) != string(original) {
		s.t.Errorf("generate --force did not restore generated content")
	}

	stylePath := filepath.Join(outDir, "htmx", "styles.css")
	if err := os.Remove(stylePath); err != nil {
		s.t.Fatalf("remove styles.css: %v", err)
	}
	if code, _, stderr = s.runCLI("generate", "htmx", "--theme", themePath, "--out", outDir, "--check"); code != 1 || !strings.Contains(stderr, "missing") {
		s.t.Errorf("check should detect missing generated file: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr = s.runCLI("generate", "htmx", "--theme", themePath, "--out", outDir); code != 0 {
		s.t.Errorf("regenerate missing file failed: %q", stderr)
	}
	if code, _, _ = s.runCLI("generate", "nonsense"); code != 2 {
		s.t.Errorf("unknown target should exit 2, got %d", code)
	}
	if code, _, _ = s.runCLI("generate", "react", "--check", "--force"); code != 2 {
		s.t.Errorf("--check with --force should exit 2, got %d", code)
	}
	if code, _, _ = s.runCLI("generate"); code != 2 {
		s.t.Errorf("generate without target should exit 2, got %d", code)
	}
}

func (s *testSuite) manifestSafety() {
	s.t.Helper()
	dir := s.t.TempDir()
	themePath := filepath.Join(dir, "tresor.yaml")
	outDir := filepath.Join(dir, "out")
	if code, _, stderr := s.runCLI("init", "--theme", themePath); code != 0 {
		s.t.Fatalf("init failed: %q", stderr)
	}

	unmanaged := filepath.Join(outDir, "react", "Button.tsx")
	if err := os.MkdirAll(filepath.Dir(unmanaged), 0o755); err != nil {
		s.t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(unmanaged, []byte("// hand written\n"), 0o644); err != nil {
		s.t.Fatalf("write unmanaged file: %v", err)
	}
	if code, _, stderr := s.runCLI("generate", "react", "--theme", themePath, "--out", outDir); code != 1 || !strings.Contains(stderr, "refusing to overwrite") {
		s.t.Errorf("unmanaged file should be refused: code=%d stderr=%q", code, stderr)
	}
	content, _ := os.ReadFile(unmanaged)
	if string(content) != "// hand written\n" {
		s.t.Errorf("unmanaged file was changed without --force")
	}
	if _, err := os.Stat(filepath.Join(outDir, "react", "index.ts")); !os.IsNotExist(err) {
		s.t.Errorf("partial output was written before the unmanaged conflict was resolved")
	}
	if code, _, stderr := s.runCLI("generate", "react", "--theme", themePath, "--out", outDir, "--force"); code != 0 {
		s.t.Errorf("generate --force over unmanaged file failed: %q", stderr)
	}

	// An unmanaged file that happens to equal generated output must still be refused.
	identicalDir := filepath.Join(dir, "out-identical")
	reactItem, _ := (targetRegistry{}).standard().find("react")
	reactFiles := s.filesFor(reactItem)
	identicalButton := filepath.Join(identicalDir, "react", "Button.tsx")
	if err := os.MkdirAll(filepath.Dir(identicalButton), 0o755); err != nil {
		s.t.Fatalf("mkdir identical fixture: %v", err)
	}
	if err := os.WriteFile(identicalButton, []byte(reactFiles["Button.tsx"]), 0o644); err != nil {
		s.t.Fatalf("write identical unmanaged file: %v", err)
	}
	if code, _, stderr := s.runCLI("generate", "react", "--theme", themePath, "--out", identicalDir); code != 1 || !strings.Contains(stderr, "not managed by tresor") {
		s.t.Errorf("identical unmanaged file should be refused: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(identicalDir, "react", "index.ts")); !os.IsNotExist(err) {
		s.t.Errorf("identical unmanaged conflict wrote other files before refusing")
	}
	if _, err := os.Stat(filepath.Join(identicalDir, "react", manifestName)); !os.IsNotExist(err) {
		s.t.Errorf("identical unmanaged conflict wrote a manifest claiming the file")
	}
	if code, _, stderr := s.runCLI("generate", "react", "--theme", themePath, "--out", identicalDir, "--force"); code != 0 {
		s.t.Errorf("force adoption of identical unmanaged file failed: %q", stderr)
	}

	// A directory at a generated file path fails clearly before any writes.
	dirConflict := filepath.Join(dir, "out-dir-conflict")
	if err := os.MkdirAll(filepath.Join(dirConflict, "htmx", "examples.html"), 0o755); err != nil {
		s.t.Fatalf("mkdir directory conflict: %v", err)
	}
	if code, _, stderr := s.runCLI("generate", "htmx", "--theme", themePath, "--out", dirConflict); code != 1 || !strings.Contains(stderr, "destination is a directory") {
		s.t.Errorf("directory destination should fail clearly: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dirConflict, "htmx", "styles.css")); !os.IsNotExist(err) {
		s.t.Errorf("directory conflict wrote other files before failing")
	}

	if code, _, stderr := s.runCLI("generate", "htmx", "--theme", themePath, "--out", outDir); code != 0 {
		s.t.Fatalf("generate htmx failed: %q", stderr)
	}
	manifestPath := filepath.Join(outDir, "htmx", manifestName)
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		s.t.Fatalf("read manifest: %v", err)
	}
	value, decodeErr := (generator{}).decodeManifest(data)
	if decodeErr != nil {
		s.t.Fatalf("decode manifest: %v", decodeErr)
	}
	stalePath := filepath.Join(outDir, "htmx", "old.txt")
	if err := os.WriteFile(stalePath, []byte("old generated file\n"), 0o644); err != nil {
		s.t.Fatalf("write stale file: %v", err)
	}
	value.files["old.txt"] = (generator{}).digest([]byte("old generated file\n"))
	newManifest, encodeErr := value.bytes()
	if encodeErr != nil {
		s.t.Fatalf("encode manifest: %v", encodeErr)
	}
	if err := os.WriteFile(manifestPath, newManifest, 0o644); err != nil {
		s.t.Fatalf("write manifest: %v", err)
	}
	if code, _, stderr := s.runCLI("generate", "htmx", "--theme", themePath, "--out", outDir); code != 0 {
		s.t.Errorf("stale cleanup generate failed: %q", stderr)
	}
	if _, err := os.Stat(stalePath); !os.IsNotExist(err) {
		s.t.Errorf("stale generated file was not removed")
	}

	// A stale file with local edits must not be removed without --force.
	if err := os.WriteFile(stalePath, []byte("locally edited\n"), 0o644); err != nil {
		s.t.Fatalf("write edited stale file: %v", err)
	}
	data, _ = os.ReadFile(manifestPath)
	value, decodeErr = (generator{}).decodeManifest(data)
	if decodeErr != nil {
		s.t.Fatalf("decode manifest again: %v", decodeErr)
	}
	value.files["old.txt"] = (generator{}).digest([]byte("edited before manifest\n"))
	newManifest, encodeErr = value.bytes()
	if encodeErr != nil {
		s.t.Fatalf("encode manifest again: %v", encodeErr)
	}
	if err := os.WriteFile(manifestPath, newManifest, 0o644); err != nil {
		s.t.Fatalf("write manifest again: %v", err)
	}
	if code, _, stderr := s.runCLI("generate", "htmx", "--theme", themePath, "--out", outDir); code != 1 || !strings.Contains(stderr, "local edits") {
		s.t.Errorf("edited stale file should block generation: code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(stalePath); err != nil {
		s.t.Errorf("edited stale file disappeared without --force: %v", err)
	}
	if code, _, stderr := s.runCLI("generate", "htmx", "--theme", themePath, "--out", outDir, "--force"); code != 0 {
		s.t.Errorf("force cleanup failed: %q", stderr)
	}
	if _, err := os.Stat(stalePath); !os.IsNotExist(err) {
		s.t.Errorf("stale file was not removed with --force")
	}

	// Unsafe manifest entries are recoverable with --force and discarded without touching the path.
	data, _ = os.ReadFile(manifestPath)
	unsafe, decodeErr := (generator{}).decodeManifest(data)
	if decodeErr != nil {
		s.t.Fatalf("decode manifest for unsafe path test: %v", decodeErr)
	}
	unsafe.files["../escape.txt"] = (generator{}).digest([]byte("escape"))
	unsafeBytes, encodeErr := unsafe.bytes()
	if encodeErr != nil {
		s.t.Fatalf("encode unsafe manifest: %v", encodeErr)
	}
	if err := os.WriteFile(manifestPath, unsafeBytes, 0o644); err != nil {
		s.t.Fatalf("write unsafe manifest: %v", err)
	}
	if code, _, stderr := s.runCLI("generate", "htmx", "--theme", themePath, "--out", outDir); code != 1 || !strings.Contains(stderr, "unsafe") {
		s.t.Errorf("unsafe manifest path should block without --force: code=%d stderr=%q", code, stderr)
	}
	if code, _, stderr := s.runCLI("generate", "htmx", "--theme", themePath, "--out", outDir, "--force"); code != 0 {
		s.t.Errorf("unsafe manifest path should be recoverable with --force: %q", stderr)
	}
	recovered, _ := os.ReadFile(manifestPath)
	if strings.Contains(string(recovered), "escape.txt") {
		s.t.Errorf("force recovery left the unsafe manifest entry in place")
	}
}
