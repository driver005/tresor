package main

type reactNativeTarget struct{}

func (r reactNativeTarget) id() string {
	return "react-native"
}

func (r reactNativeTarget) description() string {
	return "React Native components, ThemeProvider and light/dark theme objects"
}

func (r reactNativeTarget) generate(t theme) ([]outputFile, error) {
	return r.generateBatch([]theme{t}, (packer{}).id(t))
}

func (r reactNativeTarget) generateBatch(themes []theme, defaultId string) ([]outputFile, error) {
	batch, err := (packer{}).batch(themes, defaultId)
	if err != nil {
		return nil, err
	}
	t := batch.defaultTheme()
	renderer, err := (templateEngine{}).load()
	if err != nil {
		return nil, err
	}
	c := codegen{}
	specs := []struct {
		template string
		file     string
	}{
		{"rn_theme_provider", "ThemeProvider.tsx"},
		{"rn_button", "Button.tsx"},
		{"rn_input", "Input.tsx"},
		{"rn_card", "Card.tsx"},
		{"rn_badge", "Badge.tsx"},
		{"rn_layout", "Layout.tsx"},
		{"rn_fuzzy_finder", "FuzzyFinder.tsx"},
		{"rn_buffer_list", "BufferList.tsx"},
		{"rn_file_tree", "FileTree.tsx"},
		{"rn_charts", "Charts.tsx"},
		{"rn_data_table", "DataTable.tsx"},
		{"rn_controls", "Controls.tsx"},
		{"rn_diagnostics", "Diagnostics.tsx"},
		{"rn_index", "index.ts"},
	}
	themeModule, err := renderer.render("rn_theme", (reactNativeTheme{}).data(t).view())
	if err != nil {
		return nil, err
	}
	themePacks, err := renderer.render("rn_theme_packs", map[string]any{"packsJSON": string(batch.jsonBytes), "defaultThemeIdJSON": c.tsString(batch.defaultId)})
	if err != nil {
		return nil, err
	}
	iconView, err := (iconSet{}).view()
	if err != nil {
		return nil, err
	}
	iconData, err := renderer.render("icons_ts", iconView)
	if err != nil {
		return nil, err
	}
	files := make([]outputFile, 0, len(specs)+2)
	files = append(files,
		outputFile{path: "theme.ts", content: (templatePage{header: c.header("typescript"), content: themeModule}).bytes()},
		outputFile{path: "theme-packs.ts", content: (templatePage{header: c.header("typescript"), content: themePacks}).bytes()},
		outputFile{path: "icons.ts", content: (templatePage{header: c.header("typescript"), content: iconData}).bytes()},
	)
	files = append(files, batch.packFiles()...)
	lightMode, _ := t.defaultVariant("light")
	darkMode, _ := t.defaultVariant("dark")
	providerData := map[string]any{"lightMode": c.tsString(lightMode), "darkMode": c.tsString(darkMode)}
	for _, spec := range specs {
		var data any
		if spec.template == "rn_theme_provider" {
			data = providerData
		}
		content, renderErr := renderer.render(spec.template, data)
		if renderErr != nil {
			return nil, renderErr
		}
		page := templatePage{header: c.header("typescript"), content: content}
		files = append(files, outputFile{path: spec.file, content: page.bytes()})
	}
	iconFiles, err := (iconSet{}).files()
	if err != nil {
		return nil, err
	}
	files = append(files, iconFiles...)
	return files, nil
}
