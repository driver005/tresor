package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

type errorList struct {
	path  string
	items []string
}

func (l *errorList) add(node *yaml.Node, where string, format string, args ...any) {
	line, column := 1, 1
	if node != nil {
		line, column = node.Line, node.Column
	}
	location := fmt.Sprintf("%s:%d:%d", l.path, line, column)
	if where != "" {
		location += ": " + where
	}
	l.items = append(l.items, location+": "+fmt.Sprintf(format, args...))
}

func (l *errorList) appendErr(err error) {
	if err != nil {
		l.items = append(l.items, err.Error())
	}
}

func (l *errorList) empty() bool {
	return len(l.items) == 0
}

func (l *errorList) err() error {
	if len(l.items) == 0 {
		return nil
	}
	return errors.New(strings.Join(l.items, "\n"))
}

type nodePair struct {
	key   string
	keyAt *yaml.Node
	value *yaml.Node
}

type rawEntry struct {
	node   *yaml.Node
	text   string
	seq    []float64
	hasSeq bool
}

type rawGroup struct {
	order   []string
	entries map[string]rawEntry
}

type namedNodes struct {
	order []string
	nodes map[string]*yaml.Node
}

type parser struct {
	path string
}

type scalarResolver struct {
	owner    parser
	group    string
	raw      rawGroup
	resolved map[string]string
	visiting map[string]bool
	failed   map[string]bool
	errs     *errorList
}

type easingResolver struct {
	owner    parser
	raw      rawGroup
	resolved map[string]easing
	visiting map[string]bool
	failed   map[string]bool
	errs     *errorList
}

func (p parser) parse(data []byte) (theme, error) {
	result := theme{path: p.path}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		if err == io.EOF {
			return result, fmt.Errorf("%s:1:1: theme file is empty", p.path)
		}
		return result, fmt.Errorf("%s: %w", p.path, err)
	}
	if len(document.Content) == 0 {
		return result, fmt.Errorf("%s:1:1: theme file is empty", p.path)
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode {
		return result, p.fail(root, "top level must be a mapping")
	}
	if featureErr := p.checkUnsupportedYAML(root); featureErr != nil {
		return result, featureErr
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return result, fmt.Errorf("%s: theme file must contain one YAML document", p.path)
		}
		return result, fmt.Errorf("%s: %w", p.path, err)
	}

	pairs, err := p.readMapping(root, "theme")
	if err != nil {
		return result, err
	}
	sections := make(map[string]*yaml.Node)
	sectionKeys := make(map[string]*yaml.Node)
	for _, pair := range pairs {
		known := false
		switch pair.key {
		case "schema", "name", "variants", "colors", "semanticColors", "spacing", "radii", "borderWidths",
			"typography", "textStyles", "shadows", "motion", "zIndex", "breakpoints":
			known = true
		}
		if !known {
			return result, p.fail(pair.keyAt, "unknown top-level field %q", pair.key)
		}
		sections[pair.key] = pair.value
		sectionKeys[pair.key] = pair.keyAt
	}

	errs := &errorList{path: p.path}
	result.name = "tresor"
	if node, ok := sections["schema"]; ok {
		value, parseErr := p.parseInt(node, "schema")
		if parseErr != nil {
			errs.add(node, "schema", "must be an integer")
		} else if value != 1 {
			errs.add(node, "schema", "unsupported schema %d; expected 1", value)
		}
	} else {
		errs.add(root, "schema", "missing required field")
	}
	if node, ok := sections["name"]; ok {
		name, scalarErr := p.readString(node, "name")
		if scalarErr != nil || node.Tag != "!!str" {
			errs.add(node, "name", "must be a string")
		} else if strings.TrimSpace(name) == "" {
			errs.add(node, "name", "must not be empty")
		} else if !p.validThemeName(name) {
			errs.add(node, "name", "must start with a letter or digit and contain only letters, digits, spaces, dots, underscores, and hyphens")
		} else {
			result.name = name
		}
	} else {
		errs.add(root, "name", "missing required field")
	}

	required := []string{"colors", "semanticColors", "spacing", "radii", "borderWidths", "typography", "textStyles", "shadows", "motion"}
	for _, key := range required {
		if _, ok := sections[key]; !ok {
			errs.add(root, key, "missing required section")
		}
	}

	if node, ok := sections["variants"]; ok {
		parsed, variantErr := p.parseVariants(node)
		if variantErr != nil {
			errs.appendErr(variantErr)
		} else {
			result.variants = parsed
		}
	} else {
		result.variants.set("light", variant{scheme: "light", isDefault: true})
		result.variants.set("dark", variant{scheme: "dark", isDefault: true})
	}

	if node, ok := sections["colors"]; ok {
		raw, readErr := p.readRawGroup(node, "colors", false)
		if readErr != nil {
			errs.appendErr(readErr)
		} else {
			resolved := p.resolveScalarGroup("colors", raw, errs)
			for _, key := range raw.order {
				text, present := resolved[key]
				if !present {
					continue
				}
				value, colorErr := p.parseColor(text)
				if colorErr != nil {
					errs.add(raw.entries[key].node, "colors."+key, "%v", colorErr)
					continue
				}
				result.colors.set(key, value)
			}
		}
	}

	if node, ok := sections["semanticColors"]; ok {
		parsed, parseErr := p.parseSemanticColors(node, result.colors, result.variants)
		if parseErr != nil {
			errs.appendErr(parseErr)
		} else {
			result.semanticColors = parsed
		}
	}

	if node, ok := sections["spacing"]; ok {
		parsed, parseErr := p.parseDimensionSection(node, "spacing", "spacing")
		if parseErr != nil {
			errs.appendErr(parseErr)
		} else {
			result.spacing = parsed
		}
	}
	if node, ok := sections["radii"]; ok {
		parsed, parseErr := p.parseDimensionSection(node, "radii", "radii")
		if parseErr != nil {
			errs.appendErr(parseErr)
		} else {
			result.radii = parsed
		}
	}
	if node, ok := sections["borderWidths"]; ok {
		parsed, parseErr := p.parseDimensionSection(node, "borderWidths", "borderWidths")
		if parseErr != nil {
			errs.appendErr(parseErr)
		} else {
			result.borderWidths = parsed
		}
	}

	if node, ok := sections["typography"]; ok {
		parsed, parseErr := p.parseTypography(node)
		if parseErr != nil {
			errs.appendErr(parseErr)
		} else {
			result.typography = parsed
		}
	}

	if node, ok := sections["textStyles"]; ok {
		parsed, parseErr := p.parseTextStyles(node, result.typography)
		if parseErr != nil {
			errs.appendErr(parseErr)
		} else {
			result.textStyles = parsed
		}
	}

	if node, ok := sections["shadows"]; ok {
		parsed, parseErr := p.parseShadows(node, result.colors)
		if parseErr != nil {
			errs.appendErr(parseErr)
		} else {
			result.shadows = parsed
		}
	}

	if node, ok := sections["motion"]; ok {
		parsed, parseErr := p.parseMotion(node)
		if parseErr != nil {
			errs.appendErr(parseErr)
		} else {
			result.motion = parsed
		}
	}

	if node, ok := sections["zIndex"]; ok {
		raw, readErr := p.readRawGroup(node, "zIndex", false)
		if readErr != nil {
			errs.appendErr(readErr)
		} else {
			resolved := p.resolveScalarGroup("zIndex", raw, errs)
			for _, key := range raw.order {
				text, present := resolved[key]
				if !present {
					continue
				}
				value, valueErr := p.parseIntText(text)
				if valueErr != nil {
					errs.add(raw.entries[key].node, "zIndex."+key, "%v", valueErr)
					continue
				}
				result.zIndex.set(key, value)
			}
		}
	}
	if node, ok := sections["breakpoints"]; ok {
		raw, readErr := p.readRawGroup(node, "breakpoints", false)
		if readErr != nil {
			errs.appendErr(readErr)
		} else {
			resolved := p.resolveScalarGroup("breakpoints", raw, errs)
			for _, key := range raw.order {
				text, present := resolved[key]
				if !present {
					continue
				}
				value, valueErr := p.parseDimensionText(text)
				if valueErr != nil {
					errs.add(raw.entries[key].node, "breakpoints."+key, "%v", valueErr)
					continue
				}
				if value.value <= 0 {
					errs.add(raw.entries[key].node, "breakpoints."+key, "must be greater than zero")
					continue
				}
				result.breakpoints.set(key, value)
			}
		}
	}

	if !errs.empty() {
		return result, errs.err()
	}
	if contractErr := (contract{}).check(result); contractErr != nil {
		return result, contractErr
	}
	return result, nil
}

func (p parser) fail(node *yaml.Node, format string, args ...any) error {
	line, column := 1, 1
	if node != nil {
		line, column = node.Line, node.Column
	}
	return fmt.Errorf("%s:%d:%d: %s", p.path, line, column, fmt.Sprintf(format, args...))
}

func (p parser) checkUnsupportedYAML(node *yaml.Node) error {
	if node == nil {
		return nil
	}
	if node.Anchor != "" || node.Kind == yaml.AliasNode {
		return p.fail(node, "YAML anchors and aliases are not supported; use {group.token} references instead")
	}
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			if node.Content[i].Value == "<<" {
				return p.fail(node.Content[i], "YAML merge keys are not supported; use {group.token} references instead")
			}
		}
	}
	for _, child := range node.Content {
		if err := p.checkUnsupportedYAML(child); err != nil {
			return err
		}
	}
	return nil
}

func (p parser) readMapping(node *yaml.Node, where string) ([]nodePair, error) {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, p.fail(node, "%s must be a mapping", where)
	}
	result := make([]nodePair, 0, len(node.Content)/2)
	seen := make(map[string]bool)
	for i := 0; i+1 < len(node.Content); i += 2 {
		keyNode := node.Content[i]
		if keyNode.Kind != yaml.ScalarNode {
			return nil, p.fail(keyNode, "%s keys must be strings", where)
		}
		key := keyNode.Value
		if seen[key] {
			return nil, p.fail(keyNode, "duplicate key %q in %s", key, where)
		}
		seen[key] = true
		result = append(result, nodePair{key: key, keyAt: keyNode, value: node.Content[i+1]})
	}
	return result, nil
}

func (p parser) readString(node *yaml.Node, where string) (string, error) {
	if node == nil || node.Kind != yaml.ScalarNode {
		return "", p.fail(node, "%s must be a string", where)
	}
	if node.Tag == "!!null" {
		return "", p.fail(node, "%s must be a string", where)
	}
	return node.Value, nil
}

func (p parser) readFloat(node *yaml.Node, where string) (float64, error) {
	if node == nil || node.Kind != yaml.ScalarNode {
		return 0, p.fail(node, "%s must be a finite number", where)
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(node.Value), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value > 1e9 || value < -1e9 {
		return 0, p.fail(node, "%s must be a finite number", where)
	}
	return value, nil
}

func (p parser) parseInt(node *yaml.Node, where string) (int, error) {
	if node == nil || node.Kind != yaml.ScalarNode {
		return 0, p.fail(node, "%s must be an integer", where)
	}
	return p.parseIntText(node.Value)
}

func (p parser) parseIntText(text string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return 0, fmt.Errorf("must be an integer")
	}
	return value, nil
}

func (p parser) validTokenName(name string) bool {
	matched, _ := regexp.MatchString(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`, name)
	return matched
}

func (p parser) validSemanticName(name string) bool {
	matched, _ := regexp.MatchString(`^[a-z][a-zA-Z0-9]*$`, name)
	return matched
}

func (p parser) validThemeName(name string) bool {
	if len(name) > 80 {
		return false
	}
	matched, _ := regexp.MatchString(`^[A-Za-z0-9][A-Za-z0-9 ._-]*$`, name)
	return matched
}

func (p parser) validFontFamily(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	if strings.ContainsAny(value, ";{}") || strings.Contains(value, "/*") || strings.Contains(value, "*/") {
		return false
	}
	return true
}

func (p parser) readNamedNodes(node *yaml.Node, where string) (namedNodes, error) {
	result := namedNodes{nodes: make(map[string]*yaml.Node)}
	pairs, err := p.readMapping(node, where)
	if err != nil {
		return result, err
	}
	for _, pair := range pairs {
		if !p.validTokenName(pair.key) {
			return result, p.fail(pair.keyAt, "%s token %q must be lowercase kebab-case", where, pair.key)
		}
		result.order = append(result.order, pair.key)
		result.nodes[pair.key] = pair.value
	}
	return result, nil
}

func (p parser) readRawGroup(node *yaml.Node, where string, allowSequence bool) (rawGroup, error) {
	result := rawGroup{entries: make(map[string]rawEntry)}
	if node == nil || node.Kind != yaml.MappingNode {
		return result, p.fail(node, "%s must be a mapping", where)
	}
	seen := make(map[string]bool)
	for i := 0; i+1 < len(node.Content); i += 2 {
		keyNode := node.Content[i]
		valueNode := node.Content[i+1]
		key := keyNode.Value
		if !p.validTokenName(key) {
			return result, p.fail(keyNode, "%s token %q must match %s", where, key, "lowercase kebab-case")
		}
		if seen[key] {
			return result, p.fail(keyNode, "duplicate token %q in %s", key, where)
		}
		seen[key] = true
		entry := rawEntry{node: valueNode}
		switch valueNode.Kind {
		case yaml.ScalarNode:
			entry.text = valueNode.Value
		case yaml.SequenceNode:
			if !allowSequence {
				return result, p.fail(valueNode, "%s.%s must be a scalar", where, key)
			}
			for _, item := range valueNode.Content {
				value, err := p.readFloat(item, where+"."+key)
				if err != nil {
					return result, err
				}
				entry.seq = append(entry.seq, value)
			}
			entry.hasSeq = true
		default:
			return result, p.fail(valueNode, "%s.%s must be a scalar", where, key)
		}
		result.order = append(result.order, key)
		result.entries[key] = entry
	}
	return result, nil
}

func (p parser) resolveScalarGroup(group string, raw rawGroup, errs *errorList) map[string]string {
	resolver := scalarResolver{
		owner:    p,
		group:    group,
		raw:      raw,
		resolved: make(map[string]string),
		visiting: make(map[string]bool),
		failed:   make(map[string]bool),
		errs:     errs,
	}
	for _, key := range raw.order {
		resolver.resolveKey(key)
	}
	result := make(map[string]string, len(raw.order))
	for _, key := range raw.order {
		if value, ok := resolver.resolved[key]; ok {
			result[key] = value
		}
	}
	return result
}

func (r *scalarResolver) resolveKey(key string) (string, bool) {
	if value, ok := r.resolved[key]; ok {
		return value, true
	}
	if r.failed[key] {
		return "", false
	}
	entry, exists := r.raw.entries[key]
	if !exists {
		return "", false
	}
	if entry.hasSeq {
		r.errs.add(entry.node, r.group+"."+key, "must be a scalar, not a sequence")
		r.failed[key] = true
		return "", false
	}
	if r.visiting[key] {
		r.errs.add(entry.node, r.group+"."+key, "reference cycle detected")
		r.failed[key] = true
		return "", false
	}
	r.visiting[key] = true
	text := strings.TrimSpace(entry.text)
	if strings.HasPrefix(text, "{") || strings.HasSuffix(text, "}") {
		if !strings.HasPrefix(text, "{") || !strings.HasSuffix(text, "}") {
			r.errs.add(entry.node, r.group+"."+key, "malformed reference %q", entry.text)
			r.failed[key] = true
			delete(r.visiting, key)
			return "", false
		}
		reference := strings.TrimSpace(text[1 : len(text)-1])
		prefix := r.group + "."
		if !strings.HasPrefix(reference, prefix) {
			r.errs.add(entry.node, r.group+"."+key, "reference %q must point into %s", reference, r.group)
			r.failed[key] = true
			delete(r.visiting, key)
			return "", false
		}
		target := strings.TrimPrefix(reference, prefix)
		if _, ok := r.raw.entries[target]; !ok {
			r.errs.add(entry.node, r.group+"."+key, "reference %q does not exist", reference)
			r.failed[key] = true
			delete(r.visiting, key)
			return "", false
		}
		value, ok := r.resolveKey(target)
		delete(r.visiting, key)
		if !ok {
			r.failed[key] = true
			return "", false
		}
		r.resolved[key] = value
		return value, true
	}
	delete(r.visiting, key)
	r.resolved[key] = text
	return text, true
}

func (p parser) parseColor(text string) (color, error) {
	value := strings.TrimSpace(text)
	if !strings.HasPrefix(value, "#") {
		return color{}, fmt.Errorf("color %q must be a hex value such as #112233", text)
	}
	digits := strings.ToLower(strings.TrimPrefix(value, "#"))
	switch len(digits) {
	case 3, 4:
		expanded := make([]byte, 0, len(digits)*2)
		for i := 0; i < len(digits); i++ {
			expanded = append(expanded, digits[i], digits[i])
		}
		digits = string(expanded)
	case 6, 8:
	default:
		return color{}, fmt.Errorf("color %q must use 3, 4, 6, or 8 hex digits", text)
	}
	value64, err := strconv.ParseUint(digits, 16, 32)
	if err != nil {
		return color{}, fmt.Errorf("color %q contains non-hex characters", text)
	}
	switch len(digits) {
	case 6:
		return color{r: uint8(value64 >> 16), g: uint8(value64 >> 8), b: uint8(value64), a: 255}, nil
	case 8:
		return color{r: uint8(value64 >> 24), g: uint8(value64 >> 16), b: uint8(value64 >> 8), a: uint8(value64)}, nil
	default:
		return color{}, fmt.Errorf("unsupported color %q", text)
	}
}

func (p parser) resolveColorValue(node *yaml.Node, where string, palette orderedTokens[color]) (color, error) {
	text, err := p.readString(node, where)
	if err != nil {
		return color{}, err
	}
	if node.Tag != "!!str" {
		return color{}, p.fail(node, "%s must be a color string or palette reference", where)
	}
	trimmed := strings.TrimSpace(text)
	if strings.HasPrefix(trimmed, "{") {
		if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
			return color{}, p.fail(node, "%s has malformed reference %q", where, text)
		}
		reference := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
		if !strings.HasPrefix(reference, "colors.") {
			return color{}, p.fail(node, "%s reference %q must point into colors", where, reference)
		}
		key := strings.TrimPrefix(reference, "colors.")
		value, ok := palette.get(key)
		if !ok {
			return color{}, p.fail(node, "%s reference %q does not exist", where, reference)
		}
		return value, nil
	}
	value, colorErr := p.parseColor(trimmed)
	if colorErr != nil {
		return color{}, p.fail(node, "%s: %v", where, colorErr)
	}
	return value, nil
}

func (p parser) parseVariants(node *yaml.Node) (orderedTokens[variant], error) {
	result := orderedTokens[variant]{}
	if node == nil {
		return result, errors.New("variants section is empty")
	}
	raw, err := p.readNamedNodes(node, "variants")
	if err != nil {
		return result, err
	}
	errs := &errorList{path: p.path}
	defaults := map[string]int{"light": 0, "dark": 0}
	for _, name := range raw.order {
		path := "variants." + name
		fields, mapErr := p.readMapping(raw.nodes[name], path)
		if mapErr != nil {
			errs.appendErr(mapErr)
			continue
		}
		item := variant{}
		valid := true
		sawScheme := false
		for _, field := range fields {
			switch field.key {
			case "scheme":
				scheme, readErr := p.readString(field.value, path+".scheme")
				if readErr != nil || field.value.Tag != "!!str" {
					errs.add(field.value, path+".scheme", "must be light or dark")
					valid = false
					continue
				}
				if scheme != "light" && scheme != "dark" {
					errs.add(field.value, path+".scheme", "must be light or dark")
					valid = false
					continue
				}
				item.scheme = scheme
				sawScheme = true
			case "default":
				if field.value.Kind != yaml.ScalarNode || field.value.Tag != "!!bool" {
					errs.add(field.value, path+".default", "must be true or false")
					valid = false
					continue
				}
				value, parseErr := strconv.ParseBool(field.value.Value)
				if parseErr != nil {
					errs.add(field.value, path+".default", "must be true or false")
					valid = false
					continue
				}
				item.isDefault = value
			default:
				errs.add(field.keyAt, path, "unknown variant property %q", field.key)
				valid = false
			}
		}
		if !sawScheme {
			errs.add(raw.nodes[name], path, "missing required property \"scheme\"")
			valid = false
		}
		if valid {
			result.set(name, item)
			if item.isDefault {
				defaults[item.scheme]++
			}
		}
	}
	for _, scheme := range []string{"light", "dark"} {
		count := 0
		for _, name := range result.order {
			value, _ := result.get(name)
			if value.scheme == scheme {
				count++
			}
		}
		if count == 0 {
			errs.add(node, "variants", "must define at least one %s variant", scheme)
		}
		if defaults[scheme] > 1 {
			errs.add(node, "variants", "only one %s variant can be marked default", scheme)
		}
		if count > 0 && defaults[scheme] == 0 {
			for _, name := range result.order {
				value, _ := result.get(name)
				if value.scheme == scheme {
					value.isDefault = true
					result.set(name, value)
					break
				}
			}
		}
	}
	if !errs.empty() {
		return result, errs.err()
	}
	return result, nil
}

func (p parser) parseSemanticColors(node *yaml.Node, palette orderedTokens[color], variants orderedTokens[variant]) (orderedTokens[semanticColorSet], error) {
	result := orderedTokens[semanticColorSet]{}
	pairs, err := p.readMapping(node, "semanticColors")
	if err != nil {
		return result, err
	}
	var problems []string
	for _, pair := range pairs {
		path := "semanticColors." + pair.key
		if !p.validSemanticName(pair.key) {
			problems = append(problems, p.fail(pair.keyAt, "%s must be lowerCamelCase", path).Error())
			continue
		}
		values, mapErr := p.readMapping(pair.value, path)
		if mapErr != nil {
			problems = append(problems, mapErr.Error())
			continue
		}
		item := semanticColorSet{values: make(map[string]color)}
		seen := make(map[string]bool)
		valid := true
		for _, variantPair := range values {
			if !variants.has(variantPair.key) {
				problems = append(problems, p.fail(variantPair.keyAt, "%s has unknown variant %q", path, variantPair.key).Error())
				valid = false
				continue
			}
			value, valueErr := p.resolveColorValue(variantPair.value, path+"."+variantPair.key, palette)
			if valueErr != nil {
				problems = append(problems, valueErr.Error())
				valid = false
				continue
			}
			item.values[variantPair.key] = value
			seen[variantPair.key] = true
		}
		for _, variantName := range variants.order {
			if !seen[variantName] {
				problems = append(problems, p.fail(pair.keyAt, "%s must define a value for variant %q", path, variantName).Error())
				valid = false
			}
		}
		if valid {
			result.set(pair.key, item)
		}
	}
	if len(problems) > 0 {
		return result, errors.New(strings.Join(problems, "\n"))
	}
	return result, nil
}

func (p parser) parseDimensionText(text string) (dimension, error) {
	value := strings.TrimSpace(text)
	lower := strings.ToLower(value)
	if strings.HasSuffix(lower, "px") {
		value = strings.TrimSpace(value[:len(value)-2])
	} else if strings.HasSuffix(lower, "rem") || strings.HasSuffix(lower, "em") || strings.HasSuffix(lower, "%") {
		return dimension{}, fmt.Errorf("dimension %q must use logical pixels (unitless or px)", text)
	}
	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return dimension{}, fmt.Errorf("dimension %q must be a number in logical pixels", text)
	}
	if math.IsNaN(number) || math.IsInf(number, 0) || number > 1e9 || number < -1e9 {
		return dimension{}, fmt.Errorf("dimension %q is out of range", text)
	}
	return dimension{value: number}, nil
}

func (p parser) parseDimensionSection(node *yaml.Node, where string, group string) (orderedTokens[dimension], error) {
	result := orderedTokens[dimension]{}
	raw, err := p.readRawGroup(node, where, false)
	if err != nil {
		return result, err
	}
	errs := &errorList{path: p.path}
	resolved := p.resolveScalarGroup(group, raw, errs)
	for _, key := range raw.order {
		text, ok := resolved[key]
		if !ok {
			continue
		}
		value, parseErr := p.parseDimensionText(text)
		if parseErr != nil {
			errs.add(raw.entries[key].node, where+"."+key, "%v", parseErr)
			continue
		}
		if value.value < 0 {
			errs.add(raw.entries[key].node, where+"."+key, "must not be negative")
			continue
		}
		result.set(key, value)
	}
	if !errs.empty() {
		return result, errs.err()
	}
	return result, nil
}

func (p parser) parseDurationText(text string) (duration, error) {
	value := strings.TrimSpace(text)
	lower := strings.ToLower(value)
	var ms float64
	var err error
	if strings.HasSuffix(lower, "ms") {
		value = strings.TrimSpace(value[:len(value)-2])
		ms, err = strconv.ParseFloat(value, 64)
	} else if strings.HasSuffix(lower, "s") {
		seconds, parseErr := strconv.ParseFloat(strings.TrimSpace(value[:len(value)-1]), 64)
		ms = seconds * 1000
		err = parseErr
	} else {
		ms, err = strconv.ParseFloat(value, 64)
	}
	if err != nil {
		return duration{}, fmt.Errorf("duration %q must be milliseconds or seconds", text)
	}
	if math.IsNaN(ms) || math.IsInf(ms, 0) || ms < 0 || ms > 1e9 {
		return duration{}, fmt.Errorf("duration %q is out of range", text)
	}
	return duration{ms: ms}, nil
}

func (p parser) parseTypography(node *yaml.Node) (typographyTokens, error) {
	var result typographyTokens
	pairs, err := p.readMapping(node, "typography")
	if err != nil {
		return result, err
	}
	sections := make(map[string]*yaml.Node)
	for _, pair := range pairs {
		switch pair.key {
		case "families", "sizes", "weights", "lineHeights", "letterSpacings":
			sections[pair.key] = pair.value
		default:
			return result, p.fail(pair.keyAt, "typography has unknown field %q", pair.key)
		}
	}
	for _, key := range []string{"families", "sizes", "weights", "lineHeights"} {
		if _, ok := sections[key]; !ok {
			return result, p.fail(node, "typography.%s is required", key)
		}
	}
	errs := &errorList{path: p.path}

	if groupNode, ok := sections["families"]; ok {
		raw, readErr := p.readRawGroup(groupNode, "typography.families", false)
		if readErr != nil {
			return result, readErr
		}
		resolved := p.resolveScalarGroup("typography.families", raw, errs)
		for _, key := range raw.order {
			text, present := resolved[key]
			if !present {
				continue
			}
			if raw.entries[key].node.Kind != yaml.ScalarNode || raw.entries[key].node.Tag != "!!str" {
				errs.add(raw.entries[key].node, "typography.families."+key, "must be a string")
				continue
			}
			if !p.validFontFamily(text) {
				errs.add(raw.entries[key].node, "typography.families."+key, "must be a non-empty font stack without braces, semicolons, comments, or control characters")
				continue
			}
			result.families.set(key, strings.TrimSpace(text))
		}
	}
	if groupNode, ok := sections["sizes"]; ok {
		raw, readErr := p.readRawGroup(groupNode, "typography.sizes", false)
		if readErr != nil {
			return result, readErr
		}
		resolved := p.resolveScalarGroup("typography.sizes", raw, errs)
		for _, key := range raw.order {
			text, present := resolved[key]
			if !present {
				continue
			}
			value, parseErr := p.parseDimensionText(text)
			if parseErr != nil {
				errs.add(raw.entries[key].node, "typography.sizes."+key, "%v", parseErr)
				continue
			}
			if value.value <= 0 {
				errs.add(raw.entries[key].node, "typography.sizes."+key, "must be greater than zero")
				continue
			}
			result.sizes.set(key, value)
		}
	}
	if groupNode, ok := sections["weights"]; ok {
		raw, readErr := p.readRawGroup(groupNode, "typography.weights", false)
		if readErr != nil {
			return result, readErr
		}
		resolved := p.resolveScalarGroup("typography.weights", raw, errs)
		for _, key := range raw.order {
			text, present := resolved[key]
			if !present {
				continue
			}
			value, parseErr := p.parseIntText(text)
			if parseErr != nil || value < 1 || value > 1000 {
				errs.add(raw.entries[key].node, "typography.weights."+key, "must be an integer between 1 and 1000")
				continue
			}
			result.weights.set(key, value)
		}
	}
	if groupNode, ok := sections["lineHeights"]; ok {
		raw, readErr := p.readRawGroup(groupNode, "typography.lineHeights", false)
		if readErr != nil {
			return result, readErr
		}
		resolved := p.resolveScalarGroup("typography.lineHeights", raw, errs)
		for _, key := range raw.order {
			text, present := resolved[key]
			if !present {
				continue
			}
			value, parseErr := strconv.ParseFloat(strings.TrimSpace(text), 64)
			if parseErr != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 || value > 1000 {
				errs.add(raw.entries[key].node, "typography.lineHeights."+key, "must be a positive finite number no greater than 1000")
				continue
			}
			result.lineHeights.set(key, value)
		}
	}
	if groupNode, ok := sections["letterSpacings"]; ok {
		raw, readErr := p.readRawGroup(groupNode, "typography.letterSpacings", false)
		if readErr != nil {
			return result, readErr
		}
		resolved := p.resolveScalarGroup("typography.letterSpacings", raw, errs)
		for _, key := range raw.order {
			text, present := resolved[key]
			if !present {
				continue
			}
			value, parseErr := p.parseDimensionText(text)
			if parseErr != nil {
				errs.add(raw.entries[key].node, "typography.letterSpacings."+key, "%v", parseErr)
				continue
			}
			result.letterSpacings.set(key, value)
		}
	}
	if !errs.empty() {
		return result, errs.err()
	}
	return result, nil
}

func (p parser) textStyleProperty(node *yaml.Node, where string, prefix string) (string, bool, error) {
	text, err := p.readString(node, where)
	if err != nil {
		return "", false, err
	}
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "{") {
		return trimmed, false, nil
	}
	if !strings.HasSuffix(trimmed, "}") {
		return "", true, p.fail(node, "%s has malformed reference %q", where, text)
	}
	reference := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
	if !strings.HasPrefix(reference, prefix+".") {
		return "", true, p.fail(node, "%s reference %q must point into %s", where, reference, prefix)
	}
	return strings.TrimPrefix(reference, prefix+"."), true, nil
}

func (p parser) parseTextStyles(node *yaml.Node, typography typographyTokens) (orderedTokens[textStyleToken], error) {
	result := orderedTokens[textStyleToken]{}
	raw, err := p.readNamedNodes(node, "textStyles")
	if err != nil {
		return result, err
	}
	errs := &errorList{path: p.path}
	for _, key := range raw.order {
		styleNode := raw.nodes[key]
		path := "textStyles." + key
		fields, mapErr := p.readMapping(styleNode, path)
		if mapErr != nil {
			errs.appendErr(mapErr)
			continue
		}
		fieldMap := make(map[string]*yaml.Node)
		valid := true
		for _, field := range fields {
			switch field.key {
			case "family", "size", "weight", "lineHeight", "letterSpacing":
				fieldMap[field.key] = field.value
			default:
				errs.add(field.keyAt, path, "unknown text style property %q", field.key)
				valid = false
			}
		}
		for _, required := range []string{"family", "size", "weight", "lineHeight"} {
			if _, ok := fieldMap[required]; !ok {
				errs.add(styleNode, path, "missing required property %q", required)
				valid = false
			}
		}
		if !valid {
			continue
		}
		var style textStyleToken
		if familyNode, ok := fieldMap["family"]; ok && (familyNode.Kind != yaml.ScalarNode || familyNode.Tag != "!!str") {
			errs.add(familyNode, path+".family", "must be a string or typography.families reference")
			valid = false
		}

		refKey, isRef, familyErr := p.textStyleProperty(fieldMap["family"], path+".family", "typography.families")
		if familyErr != nil {
			errs.appendErr(familyErr)
			valid = false
		} else if isRef {
			family, ok := typography.families.get(refKey)
			if !ok {
				errs.add(fieldMap["family"], path+".family", "reference %q does not exist", "typography.families."+refKey)
				valid = false
			} else {
				style.family = family
			}
		} else if !p.validFontFamily(refKey) {
			errs.add(fieldMap["family"], path+".family", "must be a non-empty font stack without braces, semicolons, comments, or control characters")
			valid = false
		} else {
			style.family = refKey
		}

		refKey, isRef, sizeErr := p.textStyleProperty(fieldMap["size"], path+".size", "typography.sizes")
		if sizeErr != nil {
			errs.appendErr(sizeErr)
			valid = false
		} else if isRef {
			size, ok := typography.sizes.get(refKey)
			if !ok {
				errs.add(fieldMap["size"], path+".size", "reference %q does not exist", "typography.sizes."+refKey)
				valid = false
			} else {
				style.size = size.value
			}
		} else {
			size, parseErr := p.parseDimensionText(refKey)
			if parseErr != nil || size.value <= 0 {
				errs.add(fieldMap["size"], path+".size", "must be a positive logical pixel size or reference")
				valid = false
			} else {
				style.size = size.value
			}
		}

		refKey, isRef, weightErr := p.textStyleProperty(fieldMap["weight"], path+".weight", "typography.weights")
		if weightErr != nil {
			errs.appendErr(weightErr)
			valid = false
		} else if isRef {
			weight, ok := typography.weights.get(refKey)
			if !ok {
				errs.add(fieldMap["weight"], path+".weight", "reference %q does not exist", "typography.weights."+refKey)
				valid = false
			} else {
				style.weight = weight
			}
		} else {
			weight, parseErr := p.parseIntText(refKey)
			if parseErr != nil || weight < 1 || weight > 1000 {
				errs.add(fieldMap["weight"], path+".weight", "must be an integer between 1 and 1000 or reference")
				valid = false
			} else {
				style.weight = weight
			}
		}

		refKey, isRef, lineErr := p.textStyleProperty(fieldMap["lineHeight"], path+".lineHeight", "typography.lineHeights")
		if lineErr != nil {
			errs.appendErr(lineErr)
			valid = false
		} else if isRef {
			lineHeight, ok := typography.lineHeights.get(refKey)
			if !ok {
				errs.add(fieldMap["lineHeight"], path+".lineHeight", "reference %q does not exist", "typography.lineHeights."+refKey)
				valid = false
			} else {
				style.lineHeight = lineHeight
			}
		} else {
			lineHeight, parseErr := strconv.ParseFloat(strings.TrimSpace(refKey), 64)
			if parseErr != nil || math.IsNaN(lineHeight) || math.IsInf(lineHeight, 0) || lineHeight <= 0 || lineHeight > 1000 {
				errs.add(fieldMap["lineHeight"], path+".lineHeight", "must be a positive finite number no greater than 1000 or a reference")
				valid = false
			} else {
				style.lineHeight = lineHeight
			}
		}

		if spacingNode, ok := fieldMap["letterSpacing"]; ok {
			refKey, isRef, spacingErr := p.textStyleProperty(spacingNode, path+".letterSpacing", "typography.letterSpacings")
			if spacingErr != nil {
				errs.appendErr(spacingErr)
				valid = false
			} else if isRef {
				spacing, ok := typography.letterSpacings.get(refKey)
				if !ok {
					errs.add(spacingNode, path+".letterSpacing", "reference %q does not exist", "typography.letterSpacings."+refKey)
					valid = false
				} else {
					style.letterSpacing = spacing.value
					style.hasLetterSpacing = true
				}
			} else {
				spacing, parseErr := p.parseDimensionText(refKey)
				if parseErr != nil {
					errs.add(spacingNode, path+".letterSpacing", "%v", parseErr)
					valid = false
				} else {
					style.letterSpacing = spacing.value
					style.hasLetterSpacing = true
				}
			}
		}
		if valid {
			result.set(key, style)
		}
	}
	if !errs.empty() {
		return result, errs.err()
	}
	return result, nil
}

func (p parser) parseShadows(node *yaml.Node, palette orderedTokens[color]) (orderedTokens[shadow], error) {
	result := orderedTokens[shadow]{}
	raw, err := p.readNamedNodes(node, "shadows")
	if err != nil {
		return result, err
	}
	errs := &errorList{path: p.path}
	for _, key := range raw.order {
		shadowNode := raw.nodes[key]
		path := "shadows." + key
		fields, mapErr := p.readMapping(shadowNode, path)
		if mapErr != nil {
			errs.appendErr(mapErr)
			continue
		}
		fieldMap := make(map[string]*yaml.Node)
		valid := true
		for _, field := range fields {
			switch field.key {
			case "x", "y", "blur", "spread", "color":
				fieldMap[field.key] = field.value
			default:
				errs.add(field.keyAt, path, "unknown shadow property %q", field.key)
				valid = false
			}
		}
		for _, required := range []string{"x", "y", "blur", "spread", "color"} {
			if _, ok := fieldMap[required]; !ok {
				errs.add(shadowNode, path, "missing required property %q", required)
				valid = false
			}
		}
		if !valid {
			continue
		}
		var value shadow
		x, xErr := p.readFloat(fieldMap["x"], path+".x")
		y, yErr := p.readFloat(fieldMap["y"], path+".y")
		blur, blurErr := p.readFloat(fieldMap["blur"], path+".blur")
		spread, spreadErr := p.readFloat(fieldMap["spread"], path+".spread")
		if xErr != nil {
			errs.appendErr(xErr)
			valid = false
		}
		if yErr != nil {
			errs.appendErr(yErr)
			valid = false
		}
		if blurErr != nil || blur < 0 {
			errs.add(fieldMap["blur"], path+".blur", "must be a non-negative number")
			valid = false
		}
		if spreadErr != nil || spread < 0 {
			errs.add(fieldMap["spread"], path+".spread", "must be a non-negative number")
			valid = false
		}
		shadowColor, colorErr := p.resolveColorValue(fieldMap["color"], path+".color", palette)
		if colorErr != nil {
			errs.appendErr(colorErr)
			valid = false
		}
		value.x, value.y, value.blur, value.spread, value.color = x, y, blur, spread, shadowColor
		if valid {
			result.set(key, value)
		}
	}
	if !errs.empty() {
		return result, errs.err()
	}
	return result, nil
}

func (p parser) parseMotion(node *yaml.Node) (motionTokens, error) {
	var result motionTokens
	pairs, err := p.readMapping(node, "motion")
	if err != nil {
		return result, err
	}
	sections := make(map[string]*yaml.Node)
	for _, pair := range pairs {
		switch pair.key {
		case "durations", "easings":
			sections[pair.key] = pair.value
		default:
			return result, p.fail(pair.keyAt, "motion has unknown field %q", pair.key)
		}
	}
	for _, key := range []string{"durations", "easings"} {
		if _, ok := sections[key]; !ok {
			return result, p.fail(node, "motion.%s is required", key)
		}
	}
	errs := &errorList{path: p.path}

	rawDurations, readErr := p.readRawGroup(sections["durations"], "motion.durations", false)
	if readErr != nil {
		return result, readErr
	}
	resolvedDurations := p.resolveScalarGroup("motion.durations", rawDurations, errs)
	for _, key := range rawDurations.order {
		text, present := resolvedDurations[key]
		if !present {
			continue
		}
		value, parseErr := p.parseDurationText(text)
		if parseErr != nil {
			errs.add(rawDurations.entries[key].node, "motion.durations."+key, "%v", parseErr)
			continue
		}
		result.durations.set(key, value)
	}

	rawEasings, readErr := p.readRawGroup(sections["easings"], "motion.easings", true)
	if readErr != nil {
		return result, readErr
	}
	resolver := easingResolver{
		owner:    p,
		raw:      rawEasings,
		resolved: make(map[string]easing),
		visiting: make(map[string]bool),
		failed:   make(map[string]bool),
		errs:     errs,
	}
	for _, key := range rawEasings.order {
		if value, ok := resolver.resolveKey(key); ok {
			result.easings.set(key, value)
		}
	}
	if !errs.empty() {
		return result, errs.err()
	}
	return result, nil
}

func (r *easingResolver) resolveKey(key string) (easing, bool) {
	if value, ok := r.resolved[key]; ok {
		return value, true
	}
	if r.failed[key] {
		return easing{}, false
	}
	entry, exists := r.raw.entries[key]
	if !exists {
		return easing{}, false
	}
	path := "motion.easings." + key
	if entry.hasSeq {
		if len(entry.seq) != 4 {
			r.errs.add(entry.node, path, "cubic bezier easing needs exactly four numbers")
			r.failed[key] = true
			return easing{}, false
		}
		value := easing{x1: entry.seq[0], y1: entry.seq[1], x2: entry.seq[2], y2: entry.seq[3]}
		if value.x1 < 0 || value.x1 > 1 || value.x2 < 0 || value.x2 > 1 {
			r.errs.add(entry.node, path, "cubic bezier x values must be between 0 and 1")
			r.failed[key] = true
			return easing{}, false
		}
		r.resolved[key] = value
		return value, true
	}
	if r.visiting[key] {
		r.errs.add(entry.node, path, "reference cycle detected")
		r.failed[key] = true
		return easing{}, false
	}
	r.visiting[key] = true
	text := strings.TrimSpace(entry.text)
	prefix := "motion.easings."
	if !strings.HasPrefix(text, "{") || !strings.HasSuffix(text, "}") {
		r.errs.add(entry.node, path, "must be a sequence of four numbers or a reference into motion.easings")
		r.failed[key] = true
		delete(r.visiting, key)
		return easing{}, false
	}
	reference := strings.TrimSpace(text[1 : len(text)-1])
	if !strings.HasPrefix(reference, prefix) {
		r.errs.add(entry.node, path, "reference %q must point into motion.easings", reference)
		r.failed[key] = true
		delete(r.visiting, key)
		return easing{}, false
	}
	target := strings.TrimPrefix(reference, prefix)
	if _, ok := r.raw.entries[target]; !ok {
		r.errs.add(entry.node, path, "reference %q does not exist", reference)
		r.failed[key] = true
		delete(r.visiting, key)
		return easing{}, false
	}
	value, ok := r.resolveKey(target)
	delete(r.visiting, key)
	if !ok {
		r.failed[key] = true
		return easing{}, false
	}
	r.resolved[key] = value
	return value, true
}
