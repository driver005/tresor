package main

type htmxPageData struct {
	themeName      string
	iconSprite     string
	defaultThemeId string
}

func (d htmxPageData) view() map[string]any {
	return map[string]any{"themeName": d.themeName, "iconSprite": d.iconSprite, "defaultThemeId": d.defaultThemeId}
}

type htmxTarget struct{}

func (h htmxTarget) id() string {
	return "htmx"
}

func (h htmxTarget) description() string {
	return "flex-only Midnight Editor CSS tokens, components and a workspace showcase for server-rendered HTML"
}

func (h htmxTarget) generate(t theme) ([]outputFile, error) {
	return h.generateBatch([]theme{t}, (packer{}).id(t))
}

func (h htmxTarget) generateBatch(themes []theme, defaultId string) ([]outputFile, error) {
	batch, err := (packer{}).batch(themes, defaultId)
	if err != nil {
		return nil, err
	}
	defaultTheme := batch.defaultTheme()
	renderer, err := (templateEngine{}).load()
	if err != nil {
		return nil, err
	}
	c := codegen{}
	css, err := renderer.render("web_css", (webTarget{}).data(defaultTheme).view())
	if err != nil {
		return nil, err
	}
	sprite, err := (iconSet{}).sprite()
	if err != nil {
		return nil, err
	}
	page, err := renderer.render("htmx_examples", htmxPageData{themeName: defaultTheme.name, iconSprite: sprite, defaultThemeId: batch.defaultId}.view())
	if err != nil {
		return nil, err
	}
	storybook, err := renderer.render("storybook", htmxPageData{themeName: defaultTheme.name, iconSprite: sprite, defaultThemeId: batch.defaultId}.view())
	if err != nil {
		return nil, err
	}
	runtimeJS, err := renderer.render("theme_runtime_js", nil)
	if err != nil {
		return nil, err
	}
	themesJS, err := renderer.render("themes_js", map[string]any{"packsJSON": string(batch.jsonBytes), "defaultThemeIdJSON": c.tsString(batch.defaultId)})
	if err != nil {
		return nil, err
	}
	componentsJS, err := renderer.render("components_runtime_js", nil)
	if err != nil {
		return nil, err
	}
	chartsJS, err := renderer.render("components_charts_js", nil)
	if err != nil {
		return nil, err
	}
	files := []outputFile{
		{path: "styles.css", content: c.bytes(css)},
		{path: "examples.html", content: c.bytes(page)},
		{path: "storybook.html", content: c.bytes(c.header("html") + storybook)},
		{path: "theme-runtime.js", content: c.bytes(runtimeJS)},
		{path: "themes.js", content: c.bytes(themesJS)},
		{path: "components.js", content: c.bytes(componentsJS)},
		{path: "charts.js", content: c.bytes(chartsJS)},
	}
	files = append(files, batch.packFiles()...)
	iconFiles, err := (iconSet{}).files()
	if err != nil {
		return nil, err
	}
	files = append(files, iconFiles...)
	return files, nil
}
