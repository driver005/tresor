package main

import (
	"fmt"
	"strings"
)

type webCssVariant struct {
	name   string
	scheme string
	vars   []map[string]string
}

func (v webCssVariant) view() map[string]any {
	return map[string]any{"name": v.name, "scheme": v.scheme, "vars": v.vars}
}

type webCssData struct {
	themeName      string
	globalVars     []map[string]string
	primaryVariant webCssVariant
	otherVariants  []webCssVariant
	systemDarkVars []map[string]string
	textStyleKeys  []string
	spacingKeys    []string
}

func (d webCssData) view() map[string]any {
	others := make([]map[string]any, 0, len(d.otherVariants))
	for _, item := range d.otherVariants {
		others = append(others, item.view())
	}
	return map[string]any{
		"themeName":      d.themeName,
		"globalVars":     d.globalVars,
		"primaryVariant": d.primaryVariant.view(),
		"otherVariants":  others,
		"systemDarkVars": d.systemDarkVars,
		"textStyleKeys":  d.textStyleKeys,
		"spacingKeys":    d.spacingKeys,
	}
}

type webTarget struct{}

func (w webTarget) cssName(key string) string {
	var builder strings.Builder
	for index, r := range key {
		if r >= 'A' && r <= 'Z' {
			if index > 0 {
				builder.WriteByte('-')
			}
			builder.WriteRune(r + ('a' - 'A'))
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func (w webTarget) addVar(data *webCssData, name string, value string) {
	data.globalVars = append(data.globalVars, (codegen{}).kv(name, value))
}

func (w webTarget) variantVars(t theme, variantName string) []map[string]string {
	c := codegen{}
	vars := make([]map[string]string, 0, t.semanticColors.length())
	for _, key := range t.semanticColors.order {
		value, _ := t.semanticColors.get(key)
		vars = append(vars, c.kv("--trs-color-"+w.cssName(key), value.get(variantName).hex()))
	}
	return vars
}

func (w webTarget) data(t theme) webCssData {
	data := webCssData{themeName: t.name}
	f := formatter{}
	for _, key := range t.colors.order {
		value, _ := t.colors.get(key)
		w.addVar(&data, "--trs-palette-"+key, value.hex())
	}
	for _, key := range t.spacing.order {
		value, _ := t.spacing.get(key)
		w.addVar(&data, "--trs-spacing-"+key, value.px())
		data.spacingKeys = append(data.spacingKeys, key)
	}
	for _, key := range t.radii.order {
		value, _ := t.radii.get(key)
		w.addVar(&data, "--trs-radius-"+key, value.px())
	}
	for _, key := range t.borderWidths.order {
		value, _ := t.borderWidths.get(key)
		w.addVar(&data, "--trs-border-"+key, value.px())
	}
	for _, key := range t.typography.families.order {
		value, _ := t.typography.families.get(key)
		w.addVar(&data, "--trs-font-family-"+key, value)
	}
	for _, key := range t.typography.sizes.order {
		value, _ := t.typography.sizes.get(key)
		w.addVar(&data, "--trs-font-size-"+key, value.px())
	}
	for _, key := range t.typography.weights.order {
		value, _ := t.typography.weights.get(key)
		w.addVar(&data, "--trs-font-weight-"+key, fmt.Sprintf("%d", value))
	}
	for _, key := range t.typography.lineHeights.order {
		value, _ := t.typography.lineHeights.get(key)
		w.addVar(&data, "--trs-line-height-"+key, f.number(value))
	}
	for _, key := range t.typography.letterSpacings.order {
		value, _ := t.typography.letterSpacings.get(key)
		w.addVar(&data, "--trs-letter-spacing-"+key, value.px())
	}
	for _, key := range t.shadows.order {
		value, _ := t.shadows.get(key)
		w.addVar(&data, "--trs-shadow-"+key, value.css())
	}
	for _, key := range t.motion.durations.order {
		value, _ := t.motion.durations.get(key)
		w.addVar(&data, "--trs-duration-"+key, value.css())
	}
	for _, key := range t.motion.easings.order {
		value, _ := t.motion.easings.get(key)
		w.addVar(&data, "--trs-easing-"+key, value.css())
	}
	for _, key := range t.textStyles.order {
		value, _ := t.textStyles.get(key)
		letterSpacing := 0.0
		if value.hasLetterSpacing {
			letterSpacing = value.letterSpacing
		}
		w.addVar(&data, "--trs-text-"+key+"-font-family", value.family)
		w.addVar(&data, "--trs-text-"+key+"-font-size", f.number(value.size)+"px")
		w.addVar(&data, "--trs-text-"+key+"-font-weight", fmt.Sprintf("%d", value.weight))
		w.addVar(&data, "--trs-text-"+key+"-line-height", f.number(value.lineHeight))
		w.addVar(&data, "--trs-text-"+key+"-letter-spacing", f.number(letterSpacing)+"px")
		data.textStyleKeys = append(data.textStyleKeys, key)
	}
	for _, key := range t.zIndex.order {
		value, _ := t.zIndex.get(key)
		w.addVar(&data, "--trs-z-index-"+key, fmt.Sprintf("%d", value))
	}
	for _, key := range t.breakpoints.order {
		value, _ := t.breakpoints.get(key)
		w.addVar(&data, "--trs-breakpoint-"+key, value.px())
	}

	lightName, _ := t.defaultVariant("light")
	darkName, _ := t.defaultVariant("dark")
	lightVariant, _ := t.variants.get(lightName)
	data.primaryVariant = webCssVariant{name: lightName, scheme: lightVariant.scheme, vars: w.variantVars(t, lightName)}
	for _, name := range t.variants.order {
		if name == lightName {
			continue
		}
		item, _ := t.variants.get(name)
		data.otherVariants = append(data.otherVariants, webCssVariant{name: name, scheme: item.scheme, vars: w.variantVars(t, name)})
	}
	data.systemDarkVars = w.variantVars(t, darkName)
	return data
}
