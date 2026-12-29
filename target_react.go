package main

type reactTarget struct{}

func (r reactTarget) id() string {
	return "react"
}

func (r reactTarget) description() string {
	return "React components, theme data and CSS with typed ref-forwarding wrappers"
}

func (r reactTarget) generate(t theme) ([]outputFile, error) {
	renderer, err := (templateEngine{}).load()
	if err != nil {
		return nil, err
	}
	c := codegen{}
	specs := []struct {
		template string
		file     string
	}{
		{"react_button", "Button.tsx"},
		{"react_input", "Input.tsx"},
		{"react_card", "Card.tsx"},
		{"react_badge", "Badge.tsx"},
		{"react_layout", "Layout.tsx"},
		{"react_fuzzy_finder", "FuzzyFinder.tsx"},
		{"react_buffer_list", "BufferList.tsx"},
		{"react_file_tree", "FileTree.tsx"},
		{"react_charts", "Charts.tsx"},
		{"react_data_table", "DataTable.tsx"},
		{"react_diagnostics", "Diagnostics.tsx"},
		{"react_index", "index.ts"},
	}
	files := make([]outputFile, 0, len(specs)+2)
	themeModule, err := renderer.render("web_theme", (webThemeModule{}).data(t).view())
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
	iconComponent, err := renderer.render("react_icon", nil)
	if err != nil {
		return nil, err
	}
	files = append(files,
		outputFile{path: "styles.css", content: c.bytes(css)},
		outputFile{path: "theme.ts", content: (templatePage{header: c.header("typescript"), content: themeModule}).bytes()},
		outputFile{path: "icons.ts", content: (templatePage{header: c.header("typescript"), content: iconData}).bytes()},
		outputFile{path: "Icon.tsx", content: (templatePage{header: c.header("typescript"), content: iconComponent}).bytes()},
	)
	for _, spec := range specs {
		content, renderErr := renderer.render(spec.template, nil)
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
