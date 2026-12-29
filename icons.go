package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
)

type iconAsset struct {
	name  string
	inner string
	raw   []byte
}

type iconSet struct{}

func (s iconSet) inner(raw []byte) (string, error) {
	text := string(raw)
	start := strings.Index(text, ">")
	end := strings.LastIndex(text, "</svg>")
	if start < 0 || end < 0 || end <= start {
		return "", fmt.Errorf("invalid SVG icon")
	}
	return strings.TrimSpace(text[start+1 : end]), nil
}

func (s iconSet) load() ([]iconAsset, error) {
	entries, err := fs.ReadDir(embeddedTemplates, "assets/icons")
	if err != nil {
		return nil, fmt.Errorf("read embedded icons: %w", err)
	}
	assets := make([]iconAsset, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".svg") {
			continue
		}
		raw, readErr := fs.ReadFile(embeddedTemplates, "assets/icons/"+entry.Name())
		if readErr != nil {
			return nil, fmt.Errorf("read icon %s: %w", entry.Name(), readErr)
		}
		inner, innerErr := s.inner(raw)
		if innerErr != nil {
			return nil, fmt.Errorf("icon %s: %w", entry.Name(), innerErr)
		}
		assets = append(assets, iconAsset{
			name:  strings.TrimSuffix(entry.Name(), ".svg"),
			inner: inner,
			raw:   raw,
		})
	}
	return assets, nil
}

func (s iconSet) sprite() (string, error) {
	assets, err := s.load()
	if err != nil {
		return "", err
	}
	var builder strings.Builder
	builder.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" style=\"display:none\" aria-hidden=\"true\">")
	for _, asset := range assets {
		builder.WriteString("<symbol id=\"i-" + asset.name + "\" viewBox=\"0 0 24 24\">")
		builder.WriteString(asset.inner)
		builder.WriteString("</symbol>")
	}
	builder.WriteString("</svg>")
	return builder.String(), nil
}

func (s iconSet) files() ([]outputFile, error) {
	assets, err := s.load()
	if err != nil {
		return nil, err
	}
	license, err := fs.ReadFile(embeddedTemplates, "assets/icons/LICENSE")
	if err != nil {
		return nil, fmt.Errorf("read icon license: %w", err)
	}
	sprite, err := s.sprite()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(assets))
	files := make([]outputFile, 0, len(assets)+3)
	for _, asset := range assets {
		names = append(names, asset.name)
		files = append(files, outputFile{path: "icons/" + asset.name + ".svg", content: asset.raw})
	}
	namesJSON, err := json.MarshalIndent(names, "", "  ")
	if err != nil {
		return nil, err
	}
	files = append(files,
		outputFile{path: "icons/LICENSE", content: license},
		outputFile{path: "icons/sprite.svg", content: []byte(sprite + "\n")},
		outputFile{path: "icons/names.json", content: append(namesJSON, '\n')},
	)
	return files, nil
}

func (s iconSet) view() (map[string]any, error) {
	assets, err := s.load()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(assets))
	icons := make([]map[string]string, 0, len(assets))
	quotedNames := make([]string, 0, len(assets))
	for _, asset := range assets {
		names = append(names, asset.name)
		quotedNames = append(quotedNames, (codegen{}).tsString(asset.name))
		icons = append(icons, map[string]string{"name": asset.name, "inner": asset.inner})
	}
	return map[string]any{
		"names":       names,
		"quotedNames": quotedNames,
		"icons":       icons,
		"nameUnion":   strings.Join(quotedNames, " | "),
	}, nil
}
