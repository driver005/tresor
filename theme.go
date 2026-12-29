package main

import (
	"fmt"
	"strconv"
	"strings"
)

// orderedTokens keeps theme order for deterministic output and lookups by key.
type orderedTokens[T any] struct {
	order  []string
	values map[string]T
}

func (g *orderedTokens[T]) set(key string, value T) {
	if g.values == nil {
		g.values = make(map[string]T)
	}
	if _, exists := g.values[key]; !exists {
		g.order = append(g.order, key)
	}
	g.values[key] = value
}

func (g *orderedTokens[T]) get(key string) (T, bool) {
	var zero T
	if g.values == nil {
		return zero, false
	}
	value, ok := g.values[key]
	if !ok {
		return zero, false
	}
	return value, true
}

func (g *orderedTokens[T]) has(key string) bool {
	_, ok := g.get(key)
	return ok
}

func (g *orderedTokens[T]) length() int {
	return len(g.order)
}

type color struct {
	r uint8
	g uint8
	b uint8
	a uint8
}

func (c color) hex() string {
	if c.a == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.r, c.g, c.b, c.a)
}

func (c color) rgba() string {
	alpha := formatter{}.number(float64(c.a) / 255)
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.r, c.g, c.b, alpha)
}

type formatter struct{}

func (f formatter) number(value float64) string {
	if value == 0 {
		return "0"
	}
	text := strconv.FormatFloat(value, 'f', -1, 64)
	if strings.HasPrefix(text, "0.") {
		return text[1:]
	}
	if strings.HasPrefix(text, "-0.") {
		return "-" + text[2:]
	}
	return text
}

type dimension struct {
	value float64
}

func (d dimension) px() string {
	return formatter{}.number(d.value) + "px"
}

type duration struct {
	ms float64
}

func (d duration) css() string {
	return formatter{}.number(d.ms) + "ms"
}

type shadow struct {
	x      float64
	y      float64
	blur   float64
	spread float64
	color  color
}

func (s shadow) css() string {
	f := formatter{}
	return fmt.Sprintf("%spx %spx %spx %spx %s", f.number(s.x), f.number(s.y), f.number(s.blur), f.number(s.spread), s.color.rgba())
}

func (s shadow) reactNative() string {
	return s.css()
}

type easing struct {
	x1 float64
	y1 float64
	x2 float64
	y2 float64
}

func (e easing) css() string {
	f := formatter{}
	return fmt.Sprintf("cubic-bezier(%s, %s, %s, %s)", f.number(e.x1), f.number(e.y1), f.number(e.x2), f.number(e.y2))
}

type variant struct {
	scheme    string
	isDefault bool
}

type semanticColorSet struct {
	values map[string]color
}

func (s semanticColorSet) get(variantName string) color {
	return s.values[variantName]
}

type textStyleToken struct {
	family           string
	size             float64
	weight           int
	lineHeight       float64
	letterSpacing    float64
	hasLetterSpacing bool
}

type typographyTokens struct {
	families       orderedTokens[string]
	sizes          orderedTokens[dimension]
	weights        orderedTokens[int]
	lineHeights    orderedTokens[float64]
	letterSpacings orderedTokens[dimension]
}

type motionTokens struct {
	durations orderedTokens[duration]
	easings   orderedTokens[easing]
}

type theme struct {
	path           string
	name           string
	variants       orderedTokens[variant]
	colors         orderedTokens[color]
	semanticColors orderedTokens[semanticColorSet]
	spacing        orderedTokens[dimension]
	radii          orderedTokens[dimension]
	borderWidths   orderedTokens[dimension]
	typography     typographyTokens
	textStyles     orderedTokens[textStyleToken]
	shadows        orderedTokens[shadow]
	motion         motionTokens
	zIndex         orderedTokens[int]
	breakpoints    orderedTokens[dimension]
}

func (c color) gpui() string {
	if c.a == 255 {
		return fmt.Sprintf("rgb(0x%02X%02X%02X)", c.r, c.g, c.b)
	}
	return fmt.Sprintf("rgba(0x%02X%02X%02X%02X)", c.r, c.g, c.b, c.a)
}

func (t theme) defaultVariant(scheme string) (string, bool) {
	fallback := ""
	for _, name := range t.variants.order {
		value, _ := t.variants.get(name)
		if value.scheme != scheme {
			continue
		}
		if fallback == "" {
			fallback = name
		}
		if value.isDefault {
			return name, true
		}
	}
	if fallback == "" {
		return "", false
	}
	return fallback, true
}
