package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

type themePackTextStyle struct {
	fontFamily    string
	fontSize      float64
	fontWeight    string
	lineHeight    float64
	letterSpacing float64
}

type themePackShadow struct {
	boxShadow string
}

type themePackShadowDef struct {
	x      float64
	y      float64
	blur   float64
	spread float64
	color  string
}

type themePackTypography struct {
	families       map[string]string
	sizes          map[string]float64
	weights        map[string]int
	lineHeights    map[string]float64
	letterSpacings map[string]float64
}

type themePackMotion struct {
	durations map[string]float64
	easings   map[string][4]float64
}

type themePackTokens struct {
	palette      map[string]string
	colors       map[string]string
	spacing      map[string]float64
	radii        map[string]float64
	borderWidths map[string]float64
	typography   themePackTypography
	textStyles   map[string]themePackTextStyle
	shadows      map[string]themePackShadow
	shadowDefs   map[string]themePackShadowDef
	motion       themePackMotion
	zIndex       map[string]int
	breakpoints  map[string]float64
	cssVars      map[string]string
}

type themePackVariant struct {
	scheme    string
	isDefault bool
	tokens    themePackTokens
}

type themePack struct {
	schema   int
	id       string
	name     string
	variants map[string]themePackVariant
}

func (t themePackTextStyle) toMap() map[string]any {
	return map[string]any{
		"fontFamily": t.fontFamily, "fontSize": t.fontSize, "fontWeight": t.fontWeight,
		"lineHeight": t.lineHeight, "letterSpacing": t.letterSpacing,
	}
}

func (s themePackShadow) toMap() map[string]any {
	return map[string]any{"boxShadow": s.boxShadow}
}

func (s themePackShadowDef) toMap() map[string]any {
	return map[string]any{"x": s.x, "y": s.y, "blur": s.blur, "spread": s.spread, "color": s.color}
}

func (t themePackTypography) toMap() map[string]any {
	return map[string]any{
		"families": t.families, "sizes": t.sizes, "weights": t.weights,
		"lineHeights": t.lineHeights, "letterSpacings": t.letterSpacings,
	}
}

func (m themePackMotion) toMap() map[string]any {
	return map[string]any{"durations": m.durations, "easings": m.easings}
}

func (t themePackTokens) toMap() map[string]any {
	textStyles := make(map[string]any, len(t.textStyles))
	for key, value := range t.textStyles {
		textStyles[key] = value.toMap()
	}
	shadows := make(map[string]any, len(t.shadows))
	for key, value := range t.shadows {
		shadows[key] = value.toMap()
	}
	shadowDefs := make(map[string]any, len(t.shadowDefs))
	for key, value := range t.shadowDefs {
		shadowDefs[key] = value.toMap()
	}
	return map[string]any{
		"palette": t.palette, "colors": t.colors, "spacing": t.spacing, "radii": t.radii,
		"borderWidths": t.borderWidths, "typography": t.typography.toMap(), "textStyles": textStyles,
		"shadows": shadows, "shadowDefs": shadowDefs, "motion": t.motion.toMap(),
		"zIndex": t.zIndex, "breakpoints": t.breakpoints, "cssVars": t.cssVars,
	}
}

func (v themePackVariant) toMap() map[string]any {
	return map[string]any{"scheme": v.scheme, "default": v.isDefault, "tokens": v.tokens.toMap()}
}

func (p themePack) toMap() map[string]any {
	variants := make(map[string]any, len(p.variants))
	for key, value := range p.variants {
		variants[key] = value.toMap()
	}
	return map[string]any{"schema": p.schema, "id": p.id, "name": p.name, "variants": variants}
}

type themeBatch struct {
	themes    []theme
	defaultId string
	packs     []themePack
	jsonBytes []byte
}

func (b themeBatch) defaultPack() themePack {
	if len(b.packs) == 0 {
		return themePack{}
	}
	for _, pack := range b.packs {
		if pack.id == b.defaultId {
			return pack
		}
	}
	return b.packs[0]
}

func (b themeBatch) defaultTheme() theme {
	if len(b.themes) == 0 {
		return theme{}
	}
	for _, item := range b.themes {
		if (packer{}).id(item) == b.defaultId {
			return item
		}
	}
	return b.themes[0]
}

func (b themeBatch) packFiles() []outputFile {
	files := make([]outputFile, 0, len(b.packs)+2)
	for _, pack := range b.packs {
		data, err := json.MarshalIndent(pack.toMap(), "", "  ")
		if err == nil {
			files = append(files, outputFile{path: "themes/" + pack.id + ".json", content: append(data, '\n')})
		}
	}
	if len(b.jsonBytes) > 0 {
		files = append(files, outputFile{path: "themes.json", content: append(append([]byte{}, b.jsonBytes...), '\n')})
	}
	return files
}

func (p themePack) sortedVariantNames() []string {
	order := []string{"latte", "frappe", "macchiato", "mocha"}
	names := make([]string, 0, len(p.variants))
	seen := make(map[string]bool)
	for _, name := range order {
		if _, ok := p.variants[name]; ok {
			names = append(names, name)
			seen[name] = true
		}
	}
	for name := range p.variants {
		if !seen[name] {
			names = append(names, name)
		}
	}
	return names
}

type packer struct{}

func (p packer) id(t theme) string {
	var builder strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(t.name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && builder.Len() > 0 {
			builder.WriteByte('-')
			lastDash = true
		}
	}
	id := strings.Trim(builder.String(), "-")
	if id == "" {
		id = "theme"
	}
	return id
}

func (p packer) batch(themes []theme, defaultId string) (themeBatch, error) {
	batch := themeBatch{themes: themes}
	if len(themes) == 0 {
		return batch, fmt.Errorf("at least one theme is required")
	}
	seen := make(map[string]bool)
	for _, item := range themes {
		id := p.id(item)
		if seen[id] {
			return batch, fmt.Errorf("duplicate theme id %q; rename one theme's top-level name", id)
		}
		seen[id] = true
		pack, err := p.pack(item)
		if err != nil {
			return batch, err
		}
		batch.packs = append(batch.packs, pack)
	}
	if defaultId == "" {
		defaultId = batch.packs[0].id
	}
	if !seen[defaultId] {
		return batch, fmt.Errorf("default theme %q is not one of the generated themes", defaultId)
	}
	batch.defaultId = defaultId
	maps := make([]map[string]any, 0, len(batch.packs))
	for _, pack := range batch.packs {
		maps = append(maps, pack.toMap())
	}
	data, err := json.Marshal(maps)
	if err != nil {
		return batch, fmt.Errorf("encode theme packs: %w", err)
	}
	batch.jsonBytes = data
	return batch, nil
}

func (p packer) pack(t theme) (themePack, error) {
	pack := themePack{schema: 1, id: p.id(t), name: t.name, variants: make(map[string]themePackVariant)}
	web := webTarget{}
	cssData := web.data(t)
	f := formatter{}
	rn := reactNativeTheme{}
	for _, variantName := range t.variants.order {
		info, _ := t.variants.get(variantName)
		tokens := themePackTokens{
			palette:      make(map[string]string),
			colors:       make(map[string]string),
			spacing:      make(map[string]float64),
			radii:        make(map[string]float64),
			borderWidths: make(map[string]float64),
			textStyles:   make(map[string]themePackTextStyle),
			shadows:      make(map[string]themePackShadow),
			shadowDefs:   make(map[string]themePackShadowDef),
			zIndex:       make(map[string]int),
			breakpoints:  make(map[string]float64),
			cssVars:      make(map[string]string),
		}
		tokens.typography.families = make(map[string]string)
		tokens.typography.sizes = make(map[string]float64)
		tokens.typography.weights = make(map[string]int)
		tokens.typography.lineHeights = make(map[string]float64)
		tokens.typography.letterSpacings = make(map[string]float64)
		tokens.motion.durations = make(map[string]float64)
		tokens.motion.easings = make(map[string][4]float64)
		for _, key := range t.colors.order {
			value, _ := t.colors.get(key)
			tokens.palette[key] = value.hex()
		}
		for _, key := range t.semanticColors.order {
			value, _ := t.semanticColors.get(key)
			tokens.colors[key] = value.get(variantName).hex()
		}
		for _, key := range t.spacing.order {
			value, _ := t.spacing.get(key)
			tokens.spacing[key] = value.value
		}
		for _, key := range t.radii.order {
			value, _ := t.radii.get(key)
			tokens.radii[key] = value.value
		}
		for _, key := range t.borderWidths.order {
			value, _ := t.borderWidths.get(key)
			tokens.borderWidths[key] = value.value
		}
		for _, key := range t.typography.families.order {
			value, _ := t.typography.families.get(key)
			tokens.typography.families[key] = rn.primaryFamily(value)
		}
		for _, key := range t.typography.sizes.order {
			value, _ := t.typography.sizes.get(key)
			tokens.typography.sizes[key] = value.value
		}
		for _, key := range t.typography.weights.order {
			value, _ := t.typography.weights.get(key)
			tokens.typography.weights[key] = value
		}
		for _, key := range t.typography.lineHeights.order {
			value, _ := t.typography.lineHeights.get(key)
			tokens.typography.lineHeights[key] = value
		}
		for _, key := range t.typography.letterSpacings.order {
			value, _ := t.typography.letterSpacings.get(key)
			tokens.typography.letterSpacings[key] = value.value
		}
		for _, key := range t.textStyles.order {
			value, _ := t.textStyles.get(key)
			letterSpacing := 0.0
			if value.hasLetterSpacing {
				letterSpacing = value.letterSpacing
			}
			tokens.textStyles[key] = themePackTextStyle{
				fontFamily:    rn.primaryFamily(value.family),
				fontSize:      value.size,
				fontWeight:    fmt.Sprintf("%d", value.weight),
				lineHeight:    value.size * value.lineHeight,
				letterSpacing: letterSpacing,
			}
		}
		for _, key := range t.shadows.order {
			value, _ := t.shadows.get(key)
			tokens.shadows[key] = themePackShadow{boxShadow: value.reactNative()}
			tokens.shadowDefs[key] = themePackShadowDef{x: value.x, y: value.y, blur: value.blur, spread: value.spread, color: value.color.hex()}
		}
		for _, key := range t.motion.durations.order {
			value, _ := t.motion.durations.get(key)
			tokens.motion.durations[key] = value.ms
		}
		for _, key := range t.motion.easings.order {
			value, _ := t.motion.easings.get(key)
			tokens.motion.easings[key] = [4]float64{value.x1, value.y1, value.x2, value.y2}
		}
		for _, key := range t.zIndex.order {
			value, _ := t.zIndex.get(key)
			tokens.zIndex[key] = value
		}
		for _, key := range t.breakpoints.order {
			value, _ := t.breakpoints.get(key)
			tokens.breakpoints[key] = value.value
		}
		for _, kv := range cssData.globalVars {
			name, _ := kv["name"], kv["value"]
			tokens.cssVars[name] = kv["value"]
			_ = name
		}
		for _, kv := range web.variantVars(t, variantName) {
			tokens.cssVars[kv["name"]] = kv["value"]
		}
		_ = f
		pack.variants[variantName] = themePackVariant{scheme: info.scheme, isDefault: info.isDefault, tokens: tokens}
	}
	return pack, nil
}

func (b themeBatch) view(defaultThemeID string) map[string]any {
	return map[string]any{
		"packsJSON":      string(b.jsonBytes),
		"defaultThemeID": defaultThemeID,
		"themeCount":     len(b.packs),
	}
}
