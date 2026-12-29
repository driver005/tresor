package main

type htmxPageData struct {
	themeName  string
	iconSprite string
}

func (d htmxPageData) view() map[string]any {
	return map[string]any{"themeName": d.themeName, "iconSprite": d.iconSprite}
}

type htmxTarget struct{}

func (h htmxTarget) id() string {
	return "htmx"
}

func (h htmxTarget) description() string {
	return "flex-only Midnight Editor CSS tokens, components and a workspace showcase for server-rendered HTML"
}

func (h htmxTarget) generate(t theme) ([]outputFile, error) {
	renderer, err := (templateEngine{}).load()
	if err != nil {
		return nil, err
	}
	c := codegen{}
	css, err := renderer.render("web_css", (webTarget{}).data(t).view())
	if err != nil {
		return nil, err
	}
	sprite, err := (iconSet{}).sprite()
	if err != nil {
		return nil, err
	}
	page, err := renderer.render("htmx_examples", htmxPageData{themeName: t.name, iconSprite: sprite}.view())
	if err != nil {
		return nil, err
	}
	files := []outputFile{
		{path: "styles.css", content: c.bytes(css)},
		{path: "examples.html", content: c.bytes(page)},
	}
	iconFiles, err := (iconSet{}).files()
	if err != nil {
		return nil, err
	}
	files = append(files, iconFiles...)
	return files, nil
}
