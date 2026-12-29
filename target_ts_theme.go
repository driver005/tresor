package main

type webThemeData struct {
	name           string
	colors         []map[string]string
	variants       []map[string]any
	spacing        []map[string]string
	radii          []map[string]string
	borderWidths   []map[string]string
	families       []map[string]string
	sizes          []map[string]string
	weights        []map[string]string
	lineHeights    []map[string]string
	letterSpacings []map[string]string
	textStyles     []map[string]string
	shadows        []map[string]string
	durations      []map[string]string
	easings        []map[string]string
	zIndex         []map[string]string
	breakpoints    []map[string]string
}

func (d webThemeData) view() map[string]any {
	return map[string]any{
		"name": d.name, "colors": d.colors, "variants": d.variants,
		"spacing": d.spacing, "radii": d.radii, "borderWidths": d.borderWidths,
		"families": d.families, "sizes": d.sizes, "weights": d.weights, "lineHeights": d.lineHeights, "letterSpacings": d.letterSpacings,
		"textStyles": d.textStyles, "shadows": d.shadows, "durations": d.durations, "easings": d.easings,
		"zIndex": d.zIndex, "breakpoints": d.breakpoints,
	}
}

type webThemeModule struct{}

func (m webThemeModule) data(t theme) webThemeData {
	c := codegen{}
	f := formatter{}
	data := webThemeData{name: c.tsString(t.name)}
	for _, key := range t.colors.order {
		value, _ := t.colors.get(key)
		data.colors = append(data.colors, c.kv(c.tsKey(key), c.tsString(value.hex())))
	}
	for _, variantName := range t.variants.order {
		colors := make([]map[string]string, 0, t.semanticColors.length())
		for _, key := range t.semanticColors.order {
			value, _ := t.semanticColors.get(key)
			colors = append(colors, c.kv(c.tsKey(key), c.tsString(value.get(variantName).hex())))
		}
		data.variants = append(data.variants, map[string]any{"name": c.tsKey(variantName), "colors": colors})
	}
	for _, key := range t.spacing.order {
		value, _ := t.spacing.get(key)
		data.spacing = append(data.spacing, c.kv(c.tsKey(key), c.tsNumber(value.value)))
	}
	for _, key := range t.radii.order {
		value, _ := t.radii.get(key)
		data.radii = append(data.radii, c.kv(c.tsKey(key), c.tsNumber(value.value)))
	}
	for _, key := range t.borderWidths.order {
		value, _ := t.borderWidths.get(key)
		data.borderWidths = append(data.borderWidths, c.kv(c.tsKey(key), c.tsNumber(value.value)))
	}
	for _, key := range t.typography.families.order {
		value, _ := t.typography.families.get(key)
		data.families = append(data.families, c.kv(c.tsKey(key), c.tsString(value)))
	}
	for _, key := range t.typography.sizes.order {
		value, _ := t.typography.sizes.get(key)
		data.sizes = append(data.sizes, c.kv(c.tsKey(key), c.tsNumber(value.value)))
	}
	for _, key := range t.typography.weights.order {
		value, _ := t.typography.weights.get(key)
		data.weights = append(data.weights, c.kv(c.tsKey(key), f.number(float64(value))))
	}
	for _, key := range t.typography.lineHeights.order {
		value, _ := t.typography.lineHeights.get(key)
		data.lineHeights = append(data.lineHeights, c.kv(c.tsKey(key), c.tsNumber(value)))
	}
	for _, key := range t.typography.letterSpacings.order {
		value, _ := t.typography.letterSpacings.get(key)
		data.letterSpacings = append(data.letterSpacings, c.kv(c.tsKey(key), c.tsNumber(value.value)))
	}
	for _, key := range t.textStyles.order {
		value, _ := t.textStyles.get(key)
		letterSpacing := 0.0
		if value.hasLetterSpacing {
			letterSpacing = value.letterSpacing
		}
		data.textStyles = append(data.textStyles, map[string]string{
			"name": c.tsKey(key), "family": c.tsString(value.family), "size": f.number(value.size), "weight": f.number(float64(value.weight)),
			"lineHeight": f.number(value.lineHeight), "letterSpacing": f.number(letterSpacing),
		})
	}
	for _, key := range t.shadows.order {
		value, _ := t.shadows.get(key)
		data.shadows = append(data.shadows, map[string]string{
			"name": c.tsKey(key), "x": f.number(value.x), "y": f.number(value.y), "blur": f.number(value.blur),
			"spread": f.number(value.spread), "color": c.tsString(value.color.hex()),
		})
	}
	for _, key := range t.motion.durations.order {
		value, _ := t.motion.durations.get(key)
		data.durations = append(data.durations, c.kv(c.tsKey(key), c.tsNumber(value.ms)))
	}
	for _, key := range t.motion.easings.order {
		value, _ := t.motion.easings.get(key)
		data.easings = append(data.easings, c.kv(c.tsKey(key), "["+f.number(value.x1)+", "+f.number(value.y1)+", "+f.number(value.x2)+", "+f.number(value.y2)+"]"))
	}
	for _, key := range t.zIndex.order {
		value, _ := t.zIndex.get(key)
		data.zIndex = append(data.zIndex, c.kv(c.tsKey(key), f.number(float64(value))))
	}
	for _, key := range t.breakpoints.order {
		value, _ := t.breakpoints.get(key)
		data.breakpoints = append(data.breakpoints, c.kv(c.tsKey(key), c.tsNumber(value.value)))
	}
	return data
}
