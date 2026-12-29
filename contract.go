package main

type contract struct{}

func (c contract) check(t theme) error {
	errs := &errorList{path: t.path}
	requiredColors := []string{
		"background", "surface", "surfaceRaised", "muted", "border",
		"text", "textMuted",
		"primary", "primaryHover", "primaryForeground",
		"secondary", "secondaryHover", "secondaryForeground",
		"accent", "accentSoft", "accentForeground",
		"danger", "dangerHover", "dangerForeground",
		"success", "successForeground",
		"warning", "warningForeground",
		"focusRing", "disabled", "disabledForeground",
		"inputBackground", "placeholder",
		"info", "cursor", "lineNumber", "lineNumberActive",
		"syntaxKeyword", "syntaxString", "syntaxNumber", "syntaxOperator",
		"syntaxType", "syntaxFunction", "syntaxParameter", "syntaxEnum",
		"syntaxComment", "syntaxConstant", "syntaxRegex", "syntaxMacro",
	}
	for _, key := range requiredColors {
		if !t.semanticColors.has(key) {
			errs.add(nil, "", "semanticColors.%s is required by the base components", key)
		}
	}
	requiredSpacing := []string{"xs", "sm", "md", "lg", "xl"}
	for _, key := range requiredSpacing {
		if !t.spacing.has(key) {
			errs.add(nil, "", "spacing.%s is required by the base components", key)
		}
	}
	requiredRadii := []string{"sm", "md", "lg", "full"}
	for _, key := range requiredRadii {
		if !t.radii.has(key) {
			errs.add(nil, "", "radii.%s is required by the base components", key)
		}
	}
	requiredBorders := []string{"thin", "thick"}
	for _, key := range requiredBorders {
		if !t.borderWidths.has(key) {
			errs.add(nil, "", "borderWidths.%s is required by the base components", key)
		}
	}
	if !t.shadows.has("md") {
		errs.add(nil, "", "shadows.md is required by the elevated card")
	}
	if !t.motion.durations.has("fast") {
		errs.add(nil, "", "motion.durations.fast is required by interactive components")
	}
	if !t.motion.easings.has("standard") {
		errs.add(nil, "", "motion.easings.standard is required by interactive components")
	}
	if t.typography.families.length() == 0 {
		errs.add(nil, "", "typography.families must define at least one family")
	}
	if !t.typography.families.has("sans") {
		errs.add(nil, "", "typography.families.sans is required by HTMX examples and base text styles")
	}
	if t.typography.sizes.length() == 0 {
		errs.add(nil, "", "typography.sizes must define at least one size")
	}
	if t.typography.weights.length() == 0 {
		errs.add(nil, "", "typography.weights must define at least one weight")
	}
	if t.typography.lineHeights.length() == 0 {
		errs.add(nil, "", "typography.lineHeights must define at least one line height")
	}
	requiredTextStyles := []string{"label-sm", "label", "label-lg", "body-sm", "body", "title"}
	for _, key := range requiredTextStyles {
		if !t.textStyles.has(key) {
			errs.add(nil, "", "textStyles.%s is required by the base components", key)
		}
	}
	return errs.err()
}
