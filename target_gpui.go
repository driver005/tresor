package main

import (
	"fmt"
	"strings"
)

type gpuiTarget struct{}

func (g gpuiTarget) id() string {
	return "gpui"
}

func (g gpuiTarget) description() string {
	return "GPUI 0.3.0 theme, text styles and flex builder components for Rust"
}

func (g gpuiTarget) generate(t theme) ([]outputFile, error) {
	renderer, err := (templateEngine{}).load()
	if err != nil {
		return nil, err
	}
	c := codegen{}
	modFile, err := renderer.render("gpui_mod", nil)
	if err != nil {
		return nil, err
	}
	componentsFile, err := renderer.render("gpui_components", nil)
	if err != nil {
		return nil, err
	}
	themeFile, err := renderer.render("gpui_theme", g.themeData(t).view())
	if err != nil {
		return nil, err
	}
	iconView, err := (iconSet{}).view()
	if err != nil {
		return nil, err
	}
	iconsFile, err := renderer.render("gpui_icons", iconView)
	if err != nil {
		return nil, err
	}
	files := []outputFile{
		{path: "mod.rs", content: (templatePage{header: c.header("rust"), content: modFile}).bytes()},
		{path: "theme.rs", content: (templatePage{header: c.header("rust"), content: themeFile}).bytes()},
		{path: "components.rs", content: (templatePage{header: c.header("rust"), content: componentsFile}).bytes()},
		{path: "icons.rs", content: (templatePage{header: c.header("rust"), content: iconsFile}).bytes()},
	}
	iconFiles, err := (iconSet{}).files()
	if err != nil {
		return nil, err
	}
	files = append(files, iconFiles...)
	return files, nil
}

func (g gpuiTarget) rustFloat(value float64) string {
	text := formatter{}.number(value)
	if strings.HasPrefix(text, ".") {
		text = "0" + text
	}
	if strings.HasPrefix(text, "-.") {
		text = "-0" + text[1:]
	}
	if !strings.ContainsAny(text, ".eE") {
		text += ".0"
	}
	return text
}

func (g gpuiTarget) isRustKeyword(name string) bool {
	switch name {
	case "as", "break", "const", "continue", "crate", "else", "enum", "extern", "false", "fn", "for",
		"if", "impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return",
		"self", "Self", "static", "struct", "super", "trait", "true", "type", "unsafe", "use", "where",
		"while", "async", "await", "dyn", "abstract", "become", "box", "do", "final", "macro",
		"override", "priv", "typeof", "unsized", "virtual", "yield", "try", "union":
		return true
	}
	return false
}

func (g gpuiTarget) rustName(key string) string {
	var builder strings.Builder
	runes := []rune(key)
	for index, r := range runes {
		if r == '-' {
			builder.WriteByte('_')
			continue
		}
		if r >= 'A' && r <= 'Z' {
			if index > 0 && runes[index-1] != '-' && runes[index-1] != '_' {
				builder.WriteByte('_')
			}
			builder.WriteRune(r + ('a' - 'A'))
			continue
		}
		builder.WriteRune(r)
	}
	name := builder.String()
	if g.isRustKeyword(name) {
		name += "_"
	}
	return name
}

func (g gpuiTarget) rustEnumName(name string) string {
	var builder strings.Builder
	upperNext := true
	for _, r := range name {
		if r == '-' || r == '_' {
			upperNext = true
			continue
		}
		if upperNext && r >= 'a' && r <= 'z' {
			builder.WriteRune(r - ('a' - 'A'))
		} else {
			builder.WriteRune(r)
		}
		upperNext = false
	}
	return builder.String()
}

func (g gpuiTarget) dimensionFields(tokens []string, typ string, values map[string]float64) ([]map[string]string, []map[string]string) {
	fields := make([]map[string]string, 0, len(tokens))
	inits := make([]map[string]string, 0, len(tokens))
	c := codegen{}
	for _, key := range tokens {
		name := g.rustName(key)
		fields = append(fields, c.field(name, typ))
		inits = append(inits, c.kv(name, "px("+g.rustFloat(values[key])+")"))
	}
	return fields, inits
}

func (g gpuiTarget) activeField(name string) map[string]string {
	return map[string]string{"name": name, "type": "Rgba"}
}

func (g gpuiTarget) rustImportString(value string) string {
	return (codegen{}).tsString(value)
}

type gpuiThemeData struct {
	paletteFields       []map[string]string
	paletteInits        []map[string]string
	colorFields         []map[string]string
	variants            []map[string]any
	spacingFields       []map[string]string
	spacingInits        []map[string]string
	radiiFields         []map[string]string
	radiiInits          []map[string]string
	borderFields        []map[string]string
	borderInits         []map[string]string
	familyFields        []map[string]string
	familyInits         []map[string]string
	sizeFields          []map[string]string
	sizeInits           []map[string]string
	weightFields        []map[string]string
	weightInits         []map[string]string
	lineHeightFields    []map[string]string
	lineHeightInits     []map[string]string
	letterSpacingFields []map[string]string
	letterSpacingInits  []map[string]string
	textStyleFields     []map[string]string
	textStyleInits      []map[string]string
	shadowFields        []map[string]string
	shadowInits         []map[string]string
	durationFields      []map[string]string
	durationInits       []map[string]string
	easingFields        []map[string]string
	easingInits         []map[string]string
	zIndexFields        []map[string]string
	zIndexInits         []map[string]string
	breakpointFields    []map[string]string
	breakpointInits     []map[string]string
}

func (d gpuiThemeData) view() map[string]any {
	return map[string]any{
		"paletteFields": d.paletteFields, "paletteInits": d.paletteInits,
		"colorFields": d.colorFields, "variants": d.variants,
		"spacingFields": d.spacingFields, "spacingInits": d.spacingInits,
		"radiiFields": d.radiiFields, "radiiInits": d.radiiInits,
		"borderFields": d.borderFields, "borderInits": d.borderInits,
		"familyFields": d.familyFields, "familyInits": d.familyInits,
		"sizeFields": d.sizeFields, "sizeInits": d.sizeInits,
		"weightFields": d.weightFields, "weightInits": d.weightInits,
		"lineHeightFields": d.lineHeightFields, "lineHeightInits": d.lineHeightInits,
		"letterSpacingFields": d.letterSpacingFields, "letterSpacingInits": d.letterSpacingInits,
		"textStyleFields": d.textStyleFields, "textStyleInits": d.textStyleInits,
		"shadowFields": d.shadowFields, "shadowInits": d.shadowInits,
		"durationFields": d.durationFields, "durationInits": d.durationInits,
		"easingFields": d.easingFields, "easingInits": d.easingInits,
		"zIndexFields": d.zIndexFields, "zIndexInits": d.zIndexInits,
		"breakpointFields": d.breakpointFields, "breakpointInits": d.breakpointInits,
	}
}

func (g gpuiTarget) themeData(t theme) gpuiThemeData {
	c := codegen{}
	data := gpuiThemeData{}
	for _, key := range t.colors.order {
		value, _ := t.colors.get(key)
		name := g.rustName(key)
		data.paletteFields = append(data.paletteFields, g.activeField(name))
		data.paletteInits = append(data.paletteInits, c.kv(name, value.gpui()))
	}
	for _, key := range t.semanticColors.order {
		data.colorFields = append(data.colorFields, g.activeField(g.rustName(key)))
	}
	for _, variantName := range t.variants.order {
		inits := make([]map[string]string, 0, t.semanticColors.length())
		for _, key := range t.semanticColors.order {
			value, _ := t.semanticColors.get(key)
			inits = append(inits, c.kv(g.rustName(key), value.get(variantName).gpui()))
		}
		data.variants = append(data.variants, map[string]any{
			"enumName": g.rustEnumName(variantName), "methodName": g.rustName(variantName), "colorInits": inits,
		})
	}
	spacingValues := make(map[string]float64)
	for _, key := range t.spacing.order {
		value, _ := t.spacing.get(key)
		spacingValues[key] = value.value
	}
	data.spacingFields, data.spacingInits = g.dimensionFields(t.spacing.order, "Pixels", spacingValues)
	radiiValues := make(map[string]float64)
	for _, key := range t.radii.order {
		value, _ := t.radii.get(key)
		radiiValues[key] = value.value
	}
	data.radiiFields, data.radiiInits = g.dimensionFields(t.radii.order, "Pixels", radiiValues)
	borderValues := make(map[string]float64)
	for _, key := range t.borderWidths.order {
		value, _ := t.borderWidths.get(key)
		borderValues[key] = value.value
	}
	data.borderFields, data.borderInits = g.dimensionFields(t.borderWidths.order, "Pixels", borderValues)

	for _, key := range t.typography.families.order {
		value, _ := t.typography.families.get(key)
		name := g.rustName(key)
		data.familyFields = append(data.familyFields, c.field(name, "&'static str"))
		data.familyInits = append(data.familyInits, c.kv(name, g.rustImportString((reactNativeTheme{}).primaryFamily(value))))
	}
	sizeValues := make(map[string]float64)
	for _, key := range t.typography.sizes.order {
		value, _ := t.typography.sizes.get(key)
		sizeValues[key] = value.value
	}
	data.sizeFields, data.sizeInits = g.dimensionFields(t.typography.sizes.order, "Pixels", sizeValues)
	for _, key := range t.typography.weights.order {
		value, _ := t.typography.weights.get(key)
		name := g.rustName(key)
		data.weightFields = append(data.weightFields, c.field(name, "FontWeight"))
		data.weightInits = append(data.weightInits, c.kv(name, "FontWeight("+g.rustFloat(float64(value))+")"))
	}
	for _, key := range t.typography.lineHeights.order {
		value, _ := t.typography.lineHeights.get(key)
		name := g.rustName(key)
		data.lineHeightFields = append(data.lineHeightFields, c.field(name, "f32"))
		data.lineHeightInits = append(data.lineHeightInits, c.kv(name, g.rustFloat(value)))
	}
	letterValues := make(map[string]float64)
	for _, key := range t.typography.letterSpacings.order {
		value, _ := t.typography.letterSpacings.get(key)
		letterValues[key] = value.value
	}
	data.letterSpacingFields, data.letterSpacingInits = g.dimensionFields(t.typography.letterSpacings.order, "Pixels", letterValues)

	for _, key := range t.textStyles.order {
		value, _ := t.textStyles.get(key)
		letterSpacing := 0.0
		if value.hasLetterSpacing {
			letterSpacing = value.letterSpacing
		}
		name := g.rustName(key)
		data.textStyleFields = append(data.textStyleFields, c.field(name, "ThemeTextStyle"))
		data.textStyleInits = append(data.textStyleInits, map[string]string{
			"name": name, "family": g.rustImportString((reactNativeTheme{}).primaryFamily(value.family)),
			"fontSize": g.rustFloat(value.size), "fontWeight": g.rustFloat(float64(value.weight)),
			"lineHeight": g.rustFloat(value.size * value.lineHeight), "letterSpacing": g.rustFloat(letterSpacing),
		})
	}
	for _, key := range t.shadows.order {
		value, _ := t.shadows.get(key)
		name := g.rustName(key)
		data.shadowFields = append(data.shadowFields, c.field(name, "ThemeShadow"))
		data.shadowInits = append(data.shadowInits, map[string]string{
			"name": name, "x": g.rustFloat(value.x), "y": g.rustFloat(value.y), "blur": g.rustFloat(value.blur),
			"spread": g.rustFloat(value.spread), "color": value.color.gpui(),
		})
	}
	for _, key := range t.motion.durations.order {
		value, _ := t.motion.durations.get(key)
		name := g.rustName(key)
		data.durationFields = append(data.durationFields, c.field(name, "f32"))
		data.durationInits = append(data.durationInits, c.kv(name, g.rustFloat(value.ms)))
	}
	for _, key := range t.motion.easings.order {
		value, _ := t.motion.easings.get(key)
		name := g.rustName(key)
		data.easingFields = append(data.easingFields, c.field(name, "[f32; 4]"))
		data.easingInits = append(data.easingInits, c.kv(name, "["+g.rustFloat(value.x1)+", "+g.rustFloat(value.y1)+", "+g.rustFloat(value.x2)+", "+g.rustFloat(value.y2)+"]"))
	}
	for _, key := range t.zIndex.order {
		value, _ := t.zIndex.get(key)
		name := g.rustName(key)
		data.zIndexFields = append(data.zIndexFields, c.field(name, "i32"))
		data.zIndexInits = append(data.zIndexInits, c.kv(name, fmt.Sprintf("%d", value)))
	}
	breakpointValues := make(map[string]float64)
	for _, key := range t.breakpoints.order {
		value, _ := t.breakpoints.get(key)
		breakpointValues[key] = value.value
	}
	data.breakpointFields, data.breakpointInits = g.dimensionFields(t.breakpoints.order, "Pixels", breakpointValues)
	return data
}
