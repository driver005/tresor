package main

import "strings"

type outputFile struct {
	path    string
	content []byte
}

type target interface {
	id() string
	description() string
	generate(t theme) ([]outputFile, error)
}

type batchTarget interface {
	generateBatch(themes []theme, defaultId string) ([]outputFile, error)
}

type targetRegistry struct {
	targets []target
}

func (r targetRegistry) standard() targetRegistry {
	return targetRegistry{targets: []target{
		htmxTarget{},
		svelteTarget{},
		reactTarget{},
		reactNativeTarget{},
		expoTarget{},
		gpuiTarget{},
	}}
}

func (r targetRegistry) find(id string) (target, bool) {
	for _, item := range r.targets {
		if item.id() == id {
			return item, true
		}
	}
	return nil, false
}

func (r targetRegistry) ids() []string {
	result := make([]string, 0, len(r.targets))
	for _, item := range r.targets {
		result = append(result, item.id())
	}
	return result
}

func (r targetRegistry) names() string {
	return strings.Join(r.ids(), ", ")
}

func (r targetRegistry) listLines() []string {
	lines := make([]string, 0, len(r.targets))
	for _, item := range r.targets {
		lines = append(lines, item.id()+"\t"+item.description())
	}
	return lines
}
