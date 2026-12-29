package main

// expoTarget is a preset of the React Native target. Expo apps use the same
// React Native primitives, so the component implementation is shared.
type expoTarget struct{}

func (e expoTarget) id() string {
	return "expo"
}

func (e expoTarget) description() string {
	return "Expo preset sharing the React Native components and ThemeProvider"
}

func (e expoTarget) generate(t theme) ([]outputFile, error) {
	return (reactNativeTarget{}).generate(t)
}

func (e expoTarget) generateBatch(themes []theme, defaultId string) ([]outputFile, error) {
	return (reactNativeTarget{}).generateBatch(themes, defaultId)
}
