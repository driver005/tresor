package main

type svelteTarget struct{}

func (s svelteTarget) id() string {
	return "svelte"
}

func (s svelteTarget) description() string {
	return "Svelte 5 runes components, theme data and CSS for Svelte apps"
}

func (s svelteTarget) generate(t theme) ([]outputFile, error) {
	return s.generateBatch([]theme{t}, (packer{}).id(t))
}

func (s svelteTarget) generateBatch(themes []theme, defaultId string) ([]outputFile, error) {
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
		lang     string
	}{
		{"svelte_types", "types.ts", "typescript"},
		{"svelte_chart_options", "chart-options.ts", "typescript"},
		{"svelte_index", "index.ts", "typescript"},
		{"svelte_button", "Button.svelte", "svelte"},
		{"svelte_input", "Input.svelte", "svelte"},
		{"svelte_card", "Card.svelte", "svelte"},
		{"svelte_badge", "Badge.svelte", "svelte"},
		{"svelte_flex", "Flex.svelte", "svelte"},
		{"svelte_row", "Row.svelte", "svelte"},
		{"svelte_column", "Column.svelte", "svelte"},
		{"svelte_fuzzy_finder", "FuzzyFinder.svelte", "svelte"},
		{"svelte_buffer_list", "BufferList.svelte", "svelte"},
		{"svelte_file_tree", "FileTree.svelte", "svelte"},
		{"svelte_bar_chart", "BarChart.svelte", "svelte"},
		{"svelte_sparkline", "Sparkline.svelte", "svelte"},
		{"svelte_diagnostics", "Diagnostics.svelte", "svelte"},
		{"svelte_line_chart", "LineChart.svelte", "svelte"},
		{"svelte_donut_chart", "DonutChart.svelte", "svelte"},
		{"svelte_heatmap", "Heatmap.svelte", "svelte"},
		{"svelte_data_table", "DataTable.svelte", "svelte"},
		{"svelte_pagination", "Pagination.svelte", "svelte"},
		{"svelte_toggle", "Toggle.svelte", "svelte"},
		{"svelte_checkbox", "Checkbox.svelte", "svelte"},
		{"svelte_select", "Select.svelte", "svelte"},
		{"svelte_textarea", "Textarea.svelte", "svelte"},
		{"svelte_slider", "Slider.svelte", "svelte"},
		{"svelte_segmented_control", "SegmentedControl.svelte", "svelte"},
		{"svelte_tabs", "Tabs.svelte", "svelte"},
		{"svelte_modal", "Modal.svelte", "svelte"},
		{"svelte_popover", "Popover.svelte", "svelte"},
	}
	files := make([]outputFile, 0, len(specs)+2)
	themeModule, err := renderer.render("web_theme", (webThemeModule{}).data(t).view())
	if err != nil {
		return nil, err
	}
	themesModule, err := renderer.render("themes_ts", map[string]any{"packsJSON": string(batch.jsonBytes), "defaultThemeIdJSON": c.tsString(batch.defaultId)})
	if err != nil {
		return nil, err
	}
	runtimeModule, err := renderer.render("theme_runtime_ts", nil)
	if err != nil {
		return nil, err
	}
	provider, err := renderer.render("svelte_theme_provider", nil)
	if err != nil {
		return nil, err
	}
	contextModule, err := renderer.render("svelte_theme_context", nil)
	if err != nil {
		return nil, err
	}
	css, err := renderer.render("web_css", (webTarget{}).data(t).view())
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
	iconComponent, err := renderer.render("svelte_icon", nil)
	if err != nil {
		return nil, err
	}
	files = append(files,
		outputFile{path: "styles.css", content: c.bytes(css)},
		outputFile{path: "theme.ts", content: (templatePage{header: c.header("typescript"), content: themeModule}).bytes()},
		outputFile{path: "themes.ts", content: (templatePage{header: c.header("typescript"), content: themesModule}).bytes()},
		outputFile{path: "theme-runtime.ts", content: (templatePage{header: c.header("typescript"), content: runtimeModule}).bytes()},
		outputFile{path: "ThemeProvider.svelte", content: (templatePage{header: c.header("svelte"), content: provider}).bytes()},
		outputFile{path: "theme-context.ts", content: (templatePage{header: c.header("typescript"), content: contextModule}).bytes()},
		outputFile{path: "icons.ts", content: (templatePage{header: c.header("typescript"), content: iconData}).bytes()},
		outputFile{path: "Icon.svelte", content: (templatePage{header: c.header("svelte"), content: iconComponent}).bytes()},
	)
	files = append(files, batch.packFiles()...)
	for _, spec := range specs {
		content, renderErr := renderer.render(spec.template, nil)
		if renderErr != nil {
			return nil, renderErr
		}
		page := templatePage{header: c.header(spec.lang), content: content}
		files = append(files, outputFile{path: spec.file, content: page.bytes()})
	}
	iconFiles, err := (iconSet{}).files()
	if err != nil {
		return nil, err
	}
	files = append(files, iconFiles...)
	return files, nil
}
