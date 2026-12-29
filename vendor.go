package main

import "io/fs"

type vendorSet struct{}

func (s vendorSet) files() ([]outputFile, error) {
	names := []struct {
		src string
		dst string
	}{
		{"assets/vendor/echarts.min.js", "vendor/echarts.min.js"},
		{"assets/vendor/ECHARTS-LICENSE.txt", "vendor/ECHARTS-LICENSE.txt"},
	}
	files := make([]outputFile, 0, len(names))
	for _, item := range names {
		data, err := fs.ReadFile(embeddedTemplates, item.src)
		if err != nil {
			return nil, err
		}
		files = append(files, outputFile{path: item.dst, content: data})
	}
	return files, nil
}
