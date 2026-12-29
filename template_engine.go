package main

import (
	"embed"
	"fmt"
	"strings"
	"text/template"
)

// embeddedTemplates is the only package-level variable. It holds immutable
// template assets compiled into the binary and is never mutated at runtime.
//
//go:embed templates/*.tmpl assets/icons/*.svg assets/icons/LICENSE assets/vendor/*
var embeddedTemplates embed.FS

type templateEngine struct{}

type templateRenderer struct {
	templates *template.Template
}

// load parses every embedded template. Rendering data is built by lowercase
// methods; templates only read precomputed maps and view structs, so no
// template FuncMap or free function is needed.
func (e templateEngine) load() (*templateRenderer, error) {
	parsed, err := template.New("tresor").Option("missingkey=error").ParseFS(embeddedTemplates, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("parse embedded templates: %w", err)
	}
	return &templateRenderer{templates: parsed}, nil
}

func (r *templateRenderer) render(name string, data any) (string, error) {
	var builder strings.Builder
	if err := r.templates.ExecuteTemplate(&builder, name, data); err != nil {
		return "", fmt.Errorf("render template %q: %w", name, err)
	}
	return builder.String(), nil
}

type templatePage struct {
	name    string
	header  string
	content string
}

func (p templatePage) bytes() []byte {
	return []byte(p.header + p.content)
}
