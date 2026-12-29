package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	defaultThemePath = "tresor.yaml"
	defaultOutDir    = "generated"
	cliVersion       = "0.1.0"
)

type app struct {
	in     io.Reader
	out    io.Writer
	errOut io.Writer
}

func (a app) stdout() io.Writer {
	if a.out == nil {
		return os.Stdout
	}
	return a.out
}

func (a app) stderr() io.Writer {
	if a.errOut == nil {
		return os.Stderr
	}
	return a.errOut
}

func (a app) stdin() io.Reader {
	if a.in == nil {
		return os.Stdin
	}
	return a.in
}

func (a app) run(args []string) int {
	if len(args) == 0 {
		a.printUsage()
		return 0
	}
	switch args[0] {
	case "help", "--help", "-h":
		a.printUsage()
		return 0
	case "version", "--version":
		fmt.Fprintf(a.stdout(), "tresor %s\n", cliVersion)
		return 0
	case "init":
		return a.runInit(args[1:])
	case "validate":
		return a.runValidate(args[1:])
	case "targets":
		return a.runTargets(args[1:])
	case "generate":
		return a.runGenerate(args[1:])
	default:
		fmt.Fprintf(a.stderr(), "tresor: unknown command %q\n\n", args[0])
		a.printUsageTo(a.stderr())
		return 2
	}
}

func (a app) printUsage() {
	a.printUsageTo(a.stdout())
}

func (a app) printUsageTo(writer io.Writer) {
	fmt.Fprint(writer, `tresor generates cross-platform design systems from one YAML theme.

Usage:
  tresor init [--theme FILE] [--force]
  tresor validate [--theme FILE]
  tresor targets
  tresor generate <target|all> [--theme FILE]... [--default-theme ID] [--out DIR] [--check] [--force]
  tresor help
  tresor version

Targets:
  htmx, svelte, react, react-native, expo, gpui, or all

Commands:
  init       Write a starter theme file (default tresor.yaml)
  validate   Parse the theme and check the component token contract
  targets    List available output targets
  generate   Generate a target under <out>/<target>/ (default out: generated)
             --theme may be repeated to bundle multiple runtime theme packs
             --default-theme chooses the default pack id (default: first theme)
             --check verifies that generated files are up to date
             --force replaces local edits or unmanaged files
`)
}

func (a app) hasHelp(args []string) bool {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

func (a app) inList(items []string, needle string) bool {
	for _, item := range items {
		if item == needle {
			return true
		}
	}
	return false
}

func (a app) parseArgs(args []string, valueFlags []string, boolFlags []string) (map[string]string, map[string]bool, []string, error) {
	values, _, flags, positional, err := a.parseArgsMulti(args, valueFlags, boolFlags)
	return values, flags, positional, err
}

func (a app) parseArgsMulti(args []string, valueFlags []string, boolFlags []string) (map[string]string, map[string][]string, map[string]bool, []string, error) {
	values := make(map[string]string)
	multi := make(map[string][]string)
	flags := make(map[string]bool)
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "--") {
			if strings.HasPrefix(arg, "-") && arg != "-" {
				return nil, nil, nil, nil, fmt.Errorf("unknown option %q", arg)
			}
			positional = append(positional, arg)
			continue
		}
		name := strings.TrimPrefix(arg, "--")
		inline := ""
		hasInline := false
		if index := strings.Index(name, "="); index >= 0 {
			inline = name[index+1:]
			name = name[:index]
			hasInline = true
		}
		if a.inList(boolFlags, name) {
			if hasInline {
				return nil, nil, nil, nil, fmt.Errorf("option --%s does not take a value", name)
			}
			flags[name] = true
			continue
		}
		if !a.inList(valueFlags, name) {
			return nil, nil, nil, nil, fmt.Errorf("unknown option --%s", name)
		}
		value := inline
		if !hasInline {
			if i+1 >= len(args) {
				return nil, nil, nil, nil, fmt.Errorf("option --%s needs a value", name)
			}
			i++
			value = args[i]
		}
		values[name] = value
		multi[name] = append(multi[name], value)
	}
	return values, multi, flags, positional, nil
}

func (a app) themePath(values map[string]string) string {
	if value, ok := values["theme"]; ok {
		return value
	}
	return defaultThemePath
}

func (a app) loadTheme(path string) (theme, error) {
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(a.stdin())
		if err != nil {
			return theme{}, fmt.Errorf("read theme from stdin: %w", err)
		}
		path = "<stdin>"
	} else {
		data, err = os.ReadFile(path)
		if err != nil {
			return theme{}, fmt.Errorf("read theme %s: %w", path, err)
		}
	}
	return (parser{path: path}).parse(data)
}

func (a app) runInit(args []string) int {
	if a.hasHelp(args) {
		a.printUsage()
		return 0
	}
	values, flags, positional, err := a.parseArgs(args, []string{"theme"}, []string{"force"})
	if err != nil {
		fmt.Fprintf(a.stderr(), "tresor init: %v\n", err)
		return 2
	}
	if len(positional) > 0 {
		fmt.Fprintf(a.stderr(), "tresor init: unexpected argument %q\n", positional[0])
		return 2
	}
	path := a.themePath(values)
	if _, statErr := os.Stat(path); statErr == nil && !flags["force"] {
		fmt.Fprintf(a.stderr(), "tresor init: %s already exists; use --force to replace it\n", path)
		return 1
	} else if statErr != nil && !os.IsNotExist(statErr) {
		fmt.Fprintf(a.stderr(), "tresor init: %v\n", statErr)
		return 1
	}
	if err := (generator{}).writeAtomic(path, []byte(starterTheme)); err != nil {
		fmt.Fprintf(a.stderr(), "tresor init: %v\n", err)
		return 1
	}
	fmt.Fprintf(a.stdout(), "wrote %s\n", path)
	return 0
}

func (a app) runValidate(args []string) int {
	if a.hasHelp(args) {
		a.printUsage()
		return 0
	}
	values, _, positional, err := a.parseArgs(args, []string{"theme"}, nil)
	if err != nil {
		fmt.Fprintf(a.stderr(), "tresor validate: %v\n", err)
		return 2
	}
	if len(positional) > 0 {
		fmt.Fprintf(a.stderr(), "tresor validate: unexpected argument %q\n", positional[0])
		return 2
	}
	path := a.themePath(values)
	t, err := a.loadTheme(path)
	if err != nil {
		fmt.Fprintln(a.stderr(), err)
		return 1
	}
	fmt.Fprintf(a.stdout(), "%s: valid (%d colors, %d semantic colors, %d text styles)\n", t.name, t.colors.length(), t.semanticColors.length(), t.textStyles.length())
	return 0
}

func (a app) runTargets(args []string) int {
	if a.hasHelp(args) {
		a.printUsage()
		return 0
	}
	_, _, positional, err := a.parseArgs(args, nil, nil)
	if err != nil {
		fmt.Fprintf(a.stderr(), "tresor targets: %v\n", err)
		return 2
	}
	if len(positional) > 0 {
		fmt.Fprintf(a.stderr(), "tresor targets: unexpected argument %q\n", positional[0])
		return 2
	}
	for _, line := range (targetRegistry{}).standard().listLines() {
		fmt.Fprintln(a.stdout(), line)
	}
	return 0
}

func (a app) runGenerate(args []string) int {
	if a.hasHelp(args) {
		a.printUsage()
		return 0
	}
	values, multi, flags, positional, err := a.parseArgsMulti(args, []string{"theme", "out", "default-theme"}, []string{"check", "force"})
	if err != nil {
		fmt.Fprintf(a.stderr(), "tresor generate: %v\n", err)
		return 2
	}
	if len(positional) == 0 {
		fmt.Fprintf(a.stderr(), "tresor generate: missing target (%s, or all)\n", (targetRegistry{}).standard().names())
		return 2
	}
	if len(positional) > 1 {
		fmt.Fprintf(a.stderr(), "tresor generate: unexpected argument %q\n", positional[1])
		return 2
	}
	if flags["check"] && flags["force"] {
		fmt.Fprintln(a.stderr(), "tresor generate: --check and --force cannot be combined")
		return 2
	}
	targetName := positional[0]
	registry := (targetRegistry{}).standard()
	var selected []target
	if targetName == "all" {
		selected = registry.targets
	} else {
		item, ok := registry.find(targetName)
		if !ok {
			fmt.Fprintf(a.stderr(), "tresor generate: unknown target %q (available: %s)\n", targetName, registry.names())
			return 2
		}
		selected = []target{item}
	}
	paths := multi["theme"]
	if len(paths) == 0 {
		paths = []string{defaultThemePath}
	}
	themes := make([]theme, 0, len(paths))
	for _, path := range paths {
		t, loadErr := a.loadTheme(path)
		if loadErr != nil {
			fmt.Fprintln(a.stderr(), loadErr)
			return 1
		}
		themes = append(themes, t)
	}
	batch, err := (packer{}).batch(themes, values["default-theme"])
	if err != nil {
		fmt.Fprintf(a.stderr(), "tresor generate: %v\n", err)
		return 1
	}
	outDir := defaultOutDir
	if value, ok := values["out"]; ok {
		if strings.TrimSpace(value) == "" {
			fmt.Fprintln(a.stderr(), "tresor generate: --out must not be empty")
			return 2
		}
		outDir = value
	}
	gen := generator{root: outDir, force: flags["force"], check: flags["check"]}
	var failures []string
	for _, item := range selected {
		result, genErr := gen.generateBatchTarget(item, batch.themes, batch.defaultId)
		if genErr != nil {
			failures = append(failures, genErr.Error())
			continue
		}
		fmt.Fprintln(a.stdout(), gen.summary(result))
	}
	if len(failures) > 0 {
		for _, failure := range failures {
			fmt.Fprintln(a.stderr(), failure)
		}
		return 1
	}
	return 0
}
