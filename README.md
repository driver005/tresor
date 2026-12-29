# tresor

One YAML theme in, a design system for each platform out.

`tresor` is a Go CLI that reads a single theme file and generates variant-aware design tokens (four Catppuccin flavors by default), a bundled Lucide icon set, and flex-only components for:

| Target | Output |
| --- | --- |
| `htmx` | `styles.css`, a Catppuccin editor showcase with a live flavor switcher, and icon assets |
| `svelte` | Svelte 5 runes components, theme data and CSS |
| `react` | React 19 TypeScript components, theme data and CSS |
| `react-native` | React Native components, `ThemeProvider`, `useTheme` and theme objects |
| `expo` | The React Native preset; Expo apps use the same files |
| `gpui` | A GPUI 0.3.0 Rust module with theme structs and builder components |

The generated code has no runtime dependency on `tresor`.

## Quick start

Requires Go 1.24 or newer to build the CLI.

```sh
go build -o tresor .
./tresor validate
./tresor generate htmx --out generated
./tresor generate all --out generated
```

The repository ships a complete starter theme at `tresor.yaml`. `tresor init` writes the same starter to another path.

Generated targets live under `<out>/<target>/`. Every file carries a generated-code header, and each target directory has a `.tresor-manifest.json` manifest.

## CLI

```text
tresor init [--theme FILE] [--force]
tresor validate [--theme FILE]
tresor targets
tresor generate <target|all> [--theme FILE] [--out DIR] [--check] [--force]
tresor help
tresor version
```

- Default theme path: `tresor.yaml`.
- Default output root: `generated`.
- `validate` and `generate` accept `--theme -` to read YAML from stdin.
- `--check` writes nothing. It exits non-zero when generated files, stale managed files, or the manifest differ from what generation would produce.
- `--force` replaces locally edited files, unmanaged files, and locally edited stale files.
- Without `--force`, generation refuses to overwrite unmanaged files or files edited since the last run. It preflights every conflict before writing.
- Stale files listed in the manifest are removed when they are unchanged. Manifest and file writes use a temporary file followed by rename.

## Layout contract

Every generated component root uses flexbox and fills its parent:

- `display: flex`, `width: 100%`, `height: 100%`
- `max-width: 100%`, `max-height: 100%`
- `min-width: 0`, `min-height: 0`, `box-sizing: border-box`, `flex-shrink: 1`

Internal layout uses flex direction, wrap, gap, alignment, grow, shrink, and basis. Generated CSS has no CSS Grid, floats, or absolute-position layout. GPUI uses GPUI's flex/Taffy layout; React Native uses Yoga flexbox.

Every component root gets its height from its parent. Put buttons, inputs, badges, and cards inside flex containers that provide a height. Size variants change padding, gap, and typography, never fixed width or height. Caller-provided classes or styles can still override the defaults for host integration.

Responsive behavior comes from flex shares (`grow` / `flex: 1 1 0`), wrapping, gaps, and minimum widths. Breakpoint tokens are emitted, but components contain no internal media-query layouts.

## Components

| Component | Variants | Sizes / padding | Notes |
| --- | --- | --- | --- |
| Button | `primary`, `secondary`, `outline`, `ghost`, `danger` | `sm`, `md`, `lg` | Hover, active, focus-visible, disabled on web; pressed and disabled on native |
| Input | invalid, disabled | `sm`, `md`, `lg` | Web root wraps a native input control; React Native wraps `TextInput` |
| Card | `flat`, `elevated` | padding `sm`, `md`, `lg` | Elevated uses `surfaceRaised` and `shadows.md` |
| Badge | `neutral`, `primary`, `accent`, `success`, `warning`, `danger` | `sm`, `md` | `accent` uses the soft violet token; danger doubles as a notification count |
| Toggle | checked / unchecked, disabled | web CSS | Compact editor switch with crisp focus ring |
| Icon button | active, disabled | web CSS | Square icon-only toolbar action |
| Chip | neutral, `accent`, `success`, `warning`, `danger` | web CSS | Compact metadata pill with optional dot |
| Banner | info, success, warning, danger | web CSS | Inline status bar with accent rail, title, and body |
| Callout | default, accent rail | web CSS | Note block with title and body |
| Tooltip | default | web CSS | Small floating hint with optional keycap |
| Context menu | item, active, danger, separator, shortcut | web CSS | Menu list with keybinding hints |
| Progress | primary, success, warning, accent | web CSS | Label, value, and flex track |
| Avatar | neutral, accent, info, success | web CSS | Initials bubble; compose a facepile in flex |
| Disclosure | open / closed | web CSS | Native details/summary with rotating chevron |
| Empty state | default | web CSS | Dashed placeholder with icon, title, and hint |
| Data table | weighted columns, selected row, clickable rows, footer | React, Svelte, React Native, GPUI + web CSS | Flex-only rows with proportional columns and keyboard row activation |
| Fuzzy finder | grouped results, active row, match highlight, keyboard navigation | React, Svelte, React Native, GPUI + web CSS | Zed-style quick open with subsequence matching and highlighted characters |
| Buffer list | active, dirty, shortcut, count | React, Svelte, React Native, GPUI + web CSS | Open-buffer switcher with dirty markers and index hints |
| File tree | Treemacs-style side file system, expand/collapse, indent guides, git status, folder counts | React, Svelte, React Native, GPUI + web CSS | Zed project-panel navigation for folders and files with keyboard-friendly rows |
| Bar chart | title, meta, total value, 6 tones, proportional bars and labels | React, Svelte, React Native, GPUI + web CSS | Flex-only chart for generated output, timing, and diagnostics metrics |
| Sparkline | title, value, 6 tones, normalized trend bars | React, Svelte, React Native, GPUI + web CSS | Compact time-series card for build and performance signals |
| Diagnostics | error, warning, info, hint, severity filters, counts, location, source, snippet | React, Svelte, React Native, GPUI + web CSS | Zed-style Problems panel for parser output, linting, and build checks |
| Line / area chart | points, labels, 6 tones, area fill toggle | React, Svelte, React Native, GPUI + web CSS | SVG line/area on web; flex-only point/stem plot on React Native and GPUI |
| Donut chart | segments, 6 tones, center value, legend | React, Svelte, React Native, GPUI + web CSS | Conic ring on web; proportional stacked bar with legend on native and GPUI |
| Heatmap | row/column labels, 5 intensity levels, tone, max override | React, Svelte, React Native, GPUI + web CSS | Flex rows of weighted cells for activity and diagnostic density |
| Pagination | current page, prev/next, active page, info text | React, Svelte, React Native, GPUI + web CSS | Compact page bar with truncation for long page lists |
| Select | label, native control, chevron | web CSS | Styled select frame with focus-within ring |
| Textarea | label, placeholder | web CSS | Resize-free flex-filled multiline control |
| Checkbox / Radio | checked, focus, disabled | web CSS | Hidden native inputs with custom box/dot and visible focus ring |
| Slider | range input, value suffix | web CSS | Native range with accent-color token |
| Segmented control | active item | web CSS | Compact multi-choice toggle |
| Skeleton / Spinner | pulsing lines, rotating ring | web CSS | Loading placeholders with reduced-motion support |
| Divider / Toolbar | labeled divider, groups, separator, spacer | web CSS | Inline layout helpers |
| Modal / Popover | header, body, footer / title, body | web CSS | Floating elevated surfaces; host positions the overlay |
| Settings editor | category sidebar, live search, sectioned rows, toggles, selects, inputs, keycaps, UI/JSON switch | web CSS | Zed-style settings surface with modified markers and workspace subtitle |
| Editor window | title bar, workspace, sidebar, tabs, code pane, command palette, status bar | web CSS | Dense editor surface for tools, IDEs, and terminals |
| Command palette | search, grouped commands, keycaps, active row | web CSS | Keyboard-first action list |
| File tree row | active, hover, count, target badge | web CSS | Sidebar navigation for projects and generated outputs |
| Notice | accent rail, title, message, count badge | web CSS | Inline status/toast surface |
| Icon | 39 Lucide icons | React, Svelte, raw SVG, GPUI constants | `Icon` component for React/Svelte, `icons.ts` for native, `icons.rs` for GPUI, raw `icons/*.svg` for every target |
| Flex / Row / Column | non-visual flex primitives | `gap` accepts any spacing token | Row wraps by default; Column does not |

The component taxonomy follows Zed's UI component library: buttons, inputs, banners, callouts, chips, avatars, context menus, disclosures, tooltips, progress, tables, empty states, tabs, toggles, tree rows, notifications, and keycap hints. `FuzzyFinder`, `BufferList`, `FileTree`, `BarChart`, `Sparkline`, `LineChart`, `DonutChart`, `Heatmap`, `DataTable`, `Pagination`, and `Diagnostics` are first-class typed components in React, Svelte, React Native/Expo, and GPUI. The remaining editor widgets are generated as shared web CSS classes for HTMX, React, and Svelte apps and are showcased in the HTMX workspace page. React/Svelte and React Native receive styles, component code, and index exports; GPUI receives Rust builder functions and data structs.

Text styles are exposed as `.trs-text-<name>` CSS classes, `theme.textStyles` in TypeScript, `theme.textStyles` in React Native, and `ThemeTextStyle` fields in GPUI. The required styles are `label-sm`, `label`, `label-lg`, `body-sm`, `body`, and `title`; extra styles are generated too.

### Web markup (HTMX, React, Svelte)

```html
<button class="trs-button trs-button--primary trs-button--md" type="button">Save</button>

<div class="trs-input trs-input--md">
  <input class="trs-input__control" type="email" placeholder="you@example.com" aria-label="Email">
</div>

<article class="trs-card trs-card--elevated trs-card--md">
  <span class="trs-badge trs-badge--success trs-badge--sm">Ready</span>
</article>

<div class="trs-flex trs-fill trs-flex-row trs-flex-wrap trs-items-center trs-justify-start trs-gap-sm">
  <div class="trs-grow">...</div>
</div>
```

The Zed-style `FuzzyFinder`, `BufferList`, and Treemacs-style `FileTree` components are available in every target:

```tsx
import { BufferList, FileTree, FuzzyFinder } from "./design-system";

<FuzzyFinder
  items={[{ id: "theme", name: "theme.yaml", path: "tresor/theme.yaml", group: "Files", icon: "file-text" }]}
  onSelect={(item) => open(item.id)}
/>
<BufferList
  items={[{ id: "yaml", name: "theme.yaml", path: "tresor", dirty: true, shortcut: "1" }]}
  onSelect={(item) => open(item.id)}
/>
<FileTree
  title="Project"
  activeId="theme"
  entries={[
    {
      id: "src",
      name: "tresor",
      kind: "directory",
      expanded: true,
      children: [
        { id: "theme", name: "theme.yaml", kind: "file", icon: "file-text", status: "modified" },
        { id: "assets", name: "assets", kind: "directory", expanded: false, count: 39 },
      ],
    },
  ]}
  onSelect={(entry) => open(entry.id)}
/>
```

`htmx` renders server markup, so the target ships CSS and an editor showcase (`examples.html`). The showcase includes a small demo-only script for the four Catppuccin flavor buttons: `data-theme="latte"`, `"frappe"`, `"macchiato"`, or `"mocha"`. Add the same attribute to any container to switch variants. Without an explicit attribute, the default light variant applies and `prefers-color-scheme: dark` selects the default dark variant.

React and Svelte share the same stylesheet and class names. Their components are typed wrappers that add the right modifier classes:

```tsx
import { Badge, Button, Card, Column, Input, Row } from "./design-system";

export function Example() {
  return (
    <Column gap="md">
      <Row gap="sm">
        <Button variant="primary" size="md" type="submit">Save</Button>
        <Button variant="ghost" size="sm">Cancel</Button>
      </Row>
      <Input size="md" placeholder="Email" aria-label="Email" />
      <Card variant="elevated" padding="lg">
        <Badge variant="success" size="sm">Ready</Badge>
      </Card>
    </Column>
  );
}
```

### React Native and Expo

```tsx
import { ThemeProvider, Button, Input, Card, Column } from "./design-system";

export function App() {
  return (
    <ThemeProvider>
      <Column gap="md">
        <Button variant="primary" size="md" onPress={save}>Save</Button>
        <Input size="md" placeholder="Email" accessibilityLabel="Email" />
        <Card variant="elevated" padding="lg" />
      </Column>
    </ThemeProvider>
  );
}
```

`ThemeProvider` follows `useColorScheme()` by default. Pass `mode="light"` or `mode="dark"` to override it. `useTheme()` returns `{ theme, mode, systemMode }`.

`expo` generates the same files as `react-native` under `generated/expo/` with its own manifest. Expo apps use React Native primitives, so a separate component implementation would duplicate behavior.

React Native `Button` and `Badge` take their label as `children: string`. Mobile labels stay simple text; compose icons and rich content from `Flex`, `Row`, and `Column`.

### GPUI 0.3.0

Copy `generated/gpui/` to your crate as a module, for example `src/design_system/`, and add `mod design_system;`. Generate files target the crates.io `gpui = "0.3.0"` API.

```rust
mod design_system;

use design_system::*;
use gpui::prelude::*;
use gpui::*;

fn example() -> impl IntoElement {
    let theme = Theme::mocha(); // or Theme::latte() / Theme::frappe() / Theme::macchiato() / Theme::for_mode(mode)
    column(theme.spacing.md)
        .child(
            button(
                &theme,
                "save",
                "Save",
                ButtonVariant::Primary,
                ButtonSize::Md,
                false,
            )
            .on_click(|_, _, _| {}),
        )
        .child(input(&theme, InputSize::Md, InputVisualState::DEFAULT))
        .child(
            card(&theme, CardVariant::Elevated, CardPadding::Md)
                .child(badge(&theme, "New", BadgeVariant::Primary, BadgeSize::Sm)),
        )
}
```

- `button` returns `Stateful<Div>` with an id already assigned, so callers attach `.on_click(...)`, focus tracking, and accessibility.
- `badge`, `card`, `input`, `flex`, `row`, and `column` return `Div` builders.
- GPUI 0.3.0 has no core text input widget. `input(...)` is the full-fill styled frame; `input_text_style(...)` and `input_placeholder_color(...)` style the host editor's text. Focus, caret, selection, IME, and undo stay with the host editor.
- `Theme` exposes palette, semantic colors, spacing, radii, border widths, typography, text styles, shadows, motion, z-index, and breakpoints.
- GPUI 0.3.0 tracks recent Rust toolchains; compile verification used Rust 1.101.0, because Rust 1.95.0 fails inside upstream `gpui`/`gpui-macros`.

## Runtime themes

Generated targets ship token-driven components plus a versioned runtime theme pack format. One YAML theme becomes one `ThemePack` JSON with any number of variants. Apps can bundle several packs and switch theme and variant at runtime without regenerating CSS.

```sh
go run . generate all --theme catppuccin.yaml --theme ember.yaml --out generated
```

`--theme` may be repeated. The first theme is the default unless `--default-theme <id>` is passed. Duplicate theme ids are rejected. Theme ids come from the YAML top-level `name`, lowercased and hyphenated.

Generated assets in every target:

- `themes/<id>.json` — portable theme pack with schema `1`, variants, structured tokens, and whitelisted `--trs-*` CSS variables.
- `themes.json` — array of all generated packs for the target.
- Web targets add `theme-runtime.js` (global `TresorTheme`) and `themes.js` (inline pack registry for static hosting).
- React and Svelte add `ThemeProvider`, `useTheme`, `themes.ts`, and `theme-runtime.ts`.
- React Native and Expo add `theme-packs.ts` and a runtime `ThemeProvider` with `registerTheme` and `loadTheme`.
- GPUI adds `ThemeRegistry` with `with_defaults()`, `register_pack()`, `set_theme()`, `set_mode()`, and `active()`.

### Web runtime API

`theme-runtime.js` exposes `window.TresorTheme`:

```js
TresorTheme.setTheme("catppuccin", "mocha");
TresorTheme.setMode("system"); // light, dark, system, or any variant id
TresorTheme.registerTheme(pack); // validates before applying
await TresorTheme.loadTheme("/themes/ember.json");
const active = TresorTheme.getActive(); // { themeId, variant, scheme, tokens, ... }
TresorTheme.subscribe((theme) => { /* update UI */ });
```

- `setTheme(themeId, mode?)` and `setMode(mode)` update CSS variables on the scope root (default `document.body`), set `data-tresor-theme` / `data-tresor-scheme`, persist to `localStorage` under `tresor-theme`, and notify subscribers.
- `system` resolves each pack's default light/dark variant and follows `prefers-color-scheme`.
- `init({ root, packs, defaultThemeId, defaultMode, storageKey, onChange })` creates or configures runtime behavior. A scoped `root` element allows different themes in different subtrees.
- Validation rejects wrong schemas, missing variants, unsafe token keys, and values containing CSS injection characters.
- Async `loadTheme` / `loadThemes` keep the current theme on failure.

### React and Svelte providers

```tsx
import { ThemeProvider, useTheme, defaultThemePacks, defaultThemeId } from "./design-system";

<ThemeProvider themes={defaultThemePacks} themeId={defaultThemeId} mode="system" storageKey="app-theme">
  <App />
</ThemeProvider>;

function App() {
  const { theme, themeId, variant, setTheme, setMode, registerTheme } = useTheme();
  return <button onClick={() => setTheme("ember", "dark")}>{themeId} / {variant}</button>;
}
```

`ThemeProvider` renders a `display: contents` scope element with CSS variables for the resolved variant, so multiple themes can also be scoped to different containers. `useTheme()` returns `theme`, `mode`, `systemMode`, `themeId`, `themeName`, `variant`, `scheme`, `tokens`, `packs`, `setTheme`, `setMode` / `setVariant`, and `registerTheme`.

### React Native and Expo

`ThemeProvider` accepts `themes`, `themeId`, and `mode`; `useTheme()` returns the active tokens plus `setTheme`, `setMode` / `setVariant`, `registerTheme`, and `loadTheme(url)`. The previous static `themes` export and `mode="mocha"` usage remain supported for the default pack.

### GPUI

```rust
let mut registry = ThemeRegistry::with_defaults();
registry.set_theme("catppuccin", Some("mocha"));
registry.set_mode("dark");
let theme = registry.active_owned().unwrap();
```

Hosts register additional `RegisteredTheme` packs and call `cx.notify()` after switching. Pack color tokens are resolved from the runtime registry; spacing, radii, typography, shadows, and motion in GPUI continue to come from the generated default pack schema.

### Chart library dependencies

Charts use platform-specific libraries instead of hand-drawn primitives:

| Target | Library | Setup |
| --- | --- | --- |
| HTMX / plain web | Apache ECharts 5.5.1 | Loaded from jsDelivr CDN (`echarts@5.5.1`); `charts.js` builds theme-aware options and reacts to runtime theme changes. Fallback markup remains if the CDN cannot load. |
| React | `echarts` + `echarts-for-react` | `npm i echarts echarts-for-react` |
| Svelte | `echarts` + `svelte-echarts` | `npm i echarts svelte-echarts` |
| React Native / Expo | `react-native-gifted-charts` | `npm i react-native-gifted-charts react-native-svg expo-linear-gradient` |
| GPUI | `gpui-component` 1.2.0 | Add `gpui-component = "1.2.0"` to `Cargo.toml`; call `gpui_component::init(cx)` if you render its charts. |

Bar, line/area, sparkline, donut, and heatmap components keep their existing props and token styling while delegating rendering and interaction to these libraries. HTMX fallback markup stays in place if ECharts fails to load.

### Storybook mode

The HTMX target also generates `storybook.html` (linked from the full example). Each component has an independent story with its own preview frame, description, working controls, and callback log:

- Hash routing (`storybook.html#bar-chart`, `#tabs`, `#settings`, …) and searchable story sidebar.
- Flavor switcher and ECharts charts update live with the active theme.
- Standalone stories for controls, forms, feedback, navigation, overlays, data, charts, settings, and status bar.
- Reuses `theme-runtime.js`, `charts.js`, `components.js`, and the shared callback handler pattern.

### Component runtime and callbacks

HTMX and plain web targets add `components.js`, exposing `window.TresorComponents`. Mount it with a handler map of user functions:

```js
const controller = TresorComponents.mount(document, {
  handlers: {
    buttonAction: (payload) => saveTheme(payload),
    toggleChange: ({ checked, name }) => updateSetting(name, checked),
    pageChange: ({ page }) => loadPage(page),
    settingsChange: (payload) => saveSettings(payload),
  },
  onEvent: (entry) => console.log(entry),
  onError: (error) => console.error(error),
});
// call a handler from server/other code:
controller.invoke("buttonAction", { action: "generate" });
```

- Markup uses declarative attributes: `data-tresor-action`, `data-tresor-component` (`tabs`, `palette`, `table`, `pagination`, `file-tree`, `settings`, `segmented`, `toolbar`, `modal`), `data-tresor-toggle`, `data-tresor-select`, `data-tresor-input`, `data-tresor-slider`, `data-tresor-modal-open`, `data-tresor-modal-close`, `data-tresor-settings-search`, and `data-tresor-handler="fnName"`.
- Handlers resolve only from the explicit map — no `eval` or inline JS. Missing handlers are reported with `handled: false` in the event stream.
- Components keep internal UI state (active tabs/pages/rows, expanded folders, selected chart marks, modal open state, settings filters/modes/reset, palette filtering) and dispatch bubbling DOM events (`trs:change`, `trs:<handlerName>`) for HTMX or other listeners.
- Callback errors are isolated: they are reported through `onError`/`onEvent` without breaking UI state.
- The generated test page mounts a demo handler map and shows every invocation in the **Callback log** panel.

## Theme file

`tresor.yaml` uses schema version `1`. Unknown fields and duplicate keys are errors. Diagnostics include file, line, column, and token path.

```yaml
schema: 1
name: acme

variants:
  latte:
    scheme: light
    default: true
  frappe:
    scheme: dark
  macchiato:
    scheme: dark
  mocha:
    scheme: dark
    default: true

colors:
  latte-base: "#eff1f5"
  latte-blue: "#1e66f5"
  frappe-base: "#303446"
  macchiato-base: "#24273a"
  mocha-base: "#1e1e2e"
  mocha-blue: "#89b4fa"
  brand: "{colors.mocha-blue}"       # alias inside the same group

# Every semantic role defines one value per variant.
semanticColors:
  background:
    latte: "{colors.latte-base}"     # literal or "{colors.<palette-token>}"
    frappe: "{colors.frappe-base}"
    macchiato: "{colors.macchiato-base}"
    mocha: "{colors.mocha-base}"
  primary:
    latte: "{colors.latte-blue}"
    frappe: "{colors.frappe-blue}"
    macchiato: "{colors.macchiato-blue}"
    mocha: "{colors.mocha-blue}"

spacing:
  xs: 4
  sm: 6
  gutter: "{spacing.lg}"            # aliases work in scalar token groups

radii:
  sm: 4
  md: 6
  lg: 10
  full: 9999

borderWidths:
  thin: 1
  thick: 2

typography:
  families:
    sans: "IBM Plex Sans, Geist, 'Avenir Next', 'Noto Sans', system-ui, sans-serif"
  sizes:
    sm: 11
    md: 13
  weights:
    medium: 500
  lineHeights:
    normal: 1.5
  letterSpacings:
    normal: 0

textStyles:
  label:
    family: "{typography.families.sans}"
    size: "{typography.sizes.md}"
    weight: "{typography.weights.medium}"
    lineHeight: "{typography.lineHeights.normal}"
    letterSpacing: "{typography.letterSpacings.normal}"

shadows:
  md:
    x: 0
    y: 12
    blur: 32
    spread: 0
    color: "{colors.shadow-soft}"

motion:
  durations:
    fast: 90
  easings:
    standard: [0.2, 0, 0, 1]

zIndex:
  modal: 1100

breakpoints:
  md: 768
``````

The full working file is [`tresor.yaml`](tresor.yaml). `tresor init` writes the same content.

### Values and references

- `variants` defines named theme variants, each with `scheme: light|dark` and optional `default: true`. At least one light and one dark variant are required. The default light variant drives `:root`; the default dark variant drives the `prefers-color-scheme: dark` fallback. Omitting `variants` keeps the legacy implicit `light` and `dark` variants.
- Every role in `semanticColors` must provide a value for every declared variant. Extra or missing variant keys are validation errors.
- The starter theme ships all four official Catppuccin flavors: Latte (light), Frappé, Macchiato, and Mocha (dark), with the full official 26-color palette for each flavor from [Catppuccin palette v1.8.0](https://github.com/catppuccin/palette).
- Semantic assignments follow the [official Catppuccin style guide](https://github.com/catppuccin/catppuccin/blob/main/docs/style-guide.md): Base for backgrounds, Mantle and Crust for secondary panes, Surface 0/1/2 for surface elements, Text for body copy, Subtext 0 for labels, Overlay 1 for subtle elements, Base for text on accents, Blue for links and tags, Green for success, Yellow for warnings, Red for errors, and Mauve as the editor accent. Editor syntax roles follow the guide too: Mauve keywords, Green strings, Red constants and builtins, Pink regex, Overlay 2 comments, Peach numbers, Sky operators, Blue properties/functions, Maroon parameters, Yellow types, Teal enum variants, Rosewater cursor and macros, Overlay 1 line numbers, and Lavender active line number.
- Colors accept `#rgb`, `#rgba`, `#rrggbb`, and `#rrggbbaa`.
- Dimensions are logical pixels. Plain numbers and `"12px"` are equivalent. `rem`, `em`, and `%` are rejected so every target gets the same value.
- Token keys use lowercase kebab-case. Semantic color roles use lowerCamelCase.
- Scalar aliases use `"{group.token}"`: `{colors.mocha-blue}`, `{spacing.sm}`, `{typography.sizes.md}`, or `{motion.easings.standard}`. Shadows are structured objects and do not take aliases; their `color` property accepts a palette reference.
- Aliases can point forward, must stay inside the same group, must match the token type, and are checked for cycles and missing targets.
- Semantic colors accept color literals or palette references. Every role requires both `light` and `dark`; extra roles are generated.
- Text style properties accept a reference into the matching typography group or a literal value. `letterSpacing` is optional.
- Durations accept milliseconds (`120`, `"120ms"`) or seconds (`"0.2s"`).
- Easings are cubic Bezier arrays `[x1, y1, x2, y2]` with x values between 0 and 1.
- YAML anchors, aliases, and merge keys (`&`, `*`, `<<`) are rejected with a clear diagnostic. Use `"{group.token}"` references instead.
- Colors, names, font families, and numeric values are checked for type and finite range. Font families cannot contain control characters, braces, semicolons, or comments.

### Required component contract

`validate` and `generate` fail if any required token is missing:

- `semanticColors`: `background`, `surface`, `surfaceRaised`, `muted`, `border`, `text`, `textMuted`, `primary`, `primaryHover`, `primaryForeground`, `secondary`, `secondaryHover`, `secondaryForeground`, `accent`, `accentSoft`, `accentForeground`, `danger`, `dangerHover`, `dangerForeground`, `success`, `successForeground`, `warning`, `warningForeground`, `focusRing`, `disabled`, `disabledForeground`, `inputBackground`, `placeholder`, `info`, `cursor`, `lineNumber`, `lineNumberActive`, `syntaxKeyword`, `syntaxString`, `syntaxNumber`, `syntaxOperator`, `syntaxType`, `syntaxFunction`, `syntaxParameter`, `syntaxEnum`, `syntaxComment`, `syntaxConstant`, `syntaxRegex`, `syntaxMacro`
- `spacing`: `xs`, `sm`, `md`, `lg`, `xl`
- `radii`: `sm`, `md`, `lg`, `full`
- `borderWidths`: `thin`, `thick`
- `shadows`: `md`
- `motion.durations`: `fast`
- `motion.easings`: `standard`
- `textStyles`: `label-sm`, `label`, `label-lg`, `body-sm`, `body`, `title`
- `typography`: non-empty `families`, `sizes`, `weights`, and `lineHeights` groups, with `typography.families.sans` required for the showcase typography

`zIndex`, `breakpoints`, and `typography.letterSpacings` are optional. Extra tokens in every group are emitted in generated themes and CSS variables.

## Target differences

- **Font stacks:** Web targets emit the full font stack. React Native and GPUI use only the first family from each stack because those platforms resolve one font family at a time. The starter uses `IBM Plex Sans` for UI and `JetBrains Mono` for editor chrome; bundle those families in native apps or set your own first families.
- **Typography:** Web uses unitless `line-height`; React Native and GPUI use absolute line height in logical pixels. GPUI builder components apply family, size, weight, and line height. Letter spacing is exposed in theme data but not applied by GPUI builders.
- **Shadows:** CSS and React Native use a `boxShadow` string from the structured shadow token. Editor surfaces rely mostly on one-pixel borders and small radii; the medium shadow is reserved for floating layers like the editor window and command palette. React Native `boxShadow` requires a current React Native version and the New Architecture (verified with React Native 0.89.1). GPUI constructs `BoxShadow` from the same token.
- **Modes and variants:** The default theme is Catppuccin-based: Latte, Frappé, Macchiato, and Mocha. Latte is the default light variant and Mocha the default dark variant. Web emits CSS variable blocks for every variant under `[data-theme="<variant>"]` plus a `prefers-color-scheme` fallback. The showcase flavor switcher cycles all four live. React Native exports every variant from `themes`, maps system light/dark to the defaults, and accepts any variant through `ThemeProvider` `mode`. GPUI generates `Theme::latte()`, `Theme::frappe()`, `Theme::macchiato()`, `Theme::mocha()`, and `Theme::for_mode(mode)`.
- **Editor widgets:** Toggle, Editor window, Command palette, File tree row, Tabs, Code pane, Status bar, Notice, and the Zed-style primitive set are shared web CSS components in `styles.css` with full-fill, max-constrained flex roots. `FuzzyFinder`, `BufferList`, the Treemacs-style `FileTree`, charts, tables, pagination, and the filterable `Diagnostics` panel also ship as typed React, Svelte, React Native, and GPUI components. React/Svelte consumers can compose the remaining widgets directly from the shared classes; native targets use the same dense token palette, icon assets, and flex contract.
- **Interaction:** Web gets hover (desktop pointers only), active press scale, and focus-visible rules; transitions are limited to transform, background-color, border-color, and color, with a reduced-motion block. React Native maps pressed state to the hover color and relies on native focus handling. GPUI builders add hover/active styling only when enabled, and callers attach focus and click handlers.
- **State:** Only semantic colors vary per variant. Spacing, radii, typography, shadows, and motion are shared across variants.

## Generated output verification

Before this version was committed, generated output was compile-checked with:

- React 19.3.1, `@types/react` 19.3.4, TypeScript 7.1.2: `tsc --noEmit`
- Svelte 5.63.0, `svelte-check` 4.8.2, TypeScript 5.9: `svelte-check` (0 errors, 0 warnings)
- React Native 0.89.1, React 19.3.1, TypeScript 7.1.2: `tsc --noEmit`
- GPUI 0.3.0 with Rust 1.101.0: `cargo check`

Expo output is byte-identical to React Native output. The Catppuccin editor showcase was rendered in Chromium in Mocha and Latte at desktop width, and checked at mobile width for sidebar/panel collapse, flavor switching, icon rendering, and wrapping.

## Icons

The bundled icon set is [Lucide](https://lucide.dev) (ISC license), chosen because it has official packages for plain web, React, Svelte, React Native, Vue, Angular, Solid, and static SVG, plus a GPUI port and a large raw SVG collection. Lucide icons are stroke-based, 24×24, and inherit `currentColor`.

Thirty-nine editor-oriented icons ship with every target (for example `terminal`, `command`, `search`, `settings`, `file-code`, `git-branch`, `play`, `bell`, `sun`, `moon`, `check`, `x`, and `chevron-*`):

- Raw SVGs and the Lucide license are written to `icons/` for every target.
- `icons/sprite.svg` and `icons/names.json` are written for every target; the HTMX showcase inlines the sprite and uses `<svg class="trs-icon"><use href="#i-terminal"></use></svg>`.
- React adds `Icon.tsx` and `icons.ts`.
- Svelte adds `Icon.svelte` and `icons.ts`.
- React Native and Expo add `icons.ts` with inner SVG markup for use with `react-native-svg` or a Lucide native package.
- GPUI adds `icons.rs` with `ICON_NAMES`, `ICONS`, and `icon_svg(name)`.

`assets/icons/` in this repository is the source of truth; `icons.go` embeds it. Add an SVG there and it is included in every generated target.

## Templates

Every generated artifact is rendered with Go's standard `text/template` engine from embedded `.tmpl` files under `templates/`:

- `web.tmpl` renders `styles.css` from looped token data plus the shared component CSS and `trs-theme-scope` wrapper utility.
- `theme_runtime_js.tmpl`, `theme_runtime_ts.tmpl`, `theme_assets.tmpl`, and `web_theme_provider.tmpl` render theme packs, runtime loaders, and React/Svelte providers.
- `gpui_registry.tmpl` renders the GPUI runtime theme registry.
- `htmx_examples.tmpl` renders the Catppuccin editor showcase, flavor switcher, and inline Lucide sprite.
- `ts_theme.tmpl`, `rn_theme.tmpl`, and `gpui_theme.tmpl` render theme modules from precomputed token rows.
- `react.tmpl`, `svelte.tmpl`, `reactnative.tmpl`, and `gpui.tmpl` render component source files.

Templates are compiled into the binary with `//go:embed templates/*.tmpl` and parsed with `Option("missingkey=error")`, so a missing data key fails generation instead of emitting broken output. There is no `FuncMap` and no free function: target methods build view structs with exported data fields for template access, while all generator functions and methods stay lowercase. HTML is rendered with `text/template` too because the content is generated, trusted code rather than user input.

## Development

```sh
go test ./...
go vet ./...
go run . validate
go run . generate all --out generated
```

The Go source follows strict project rules enforced by `TestConformance` in `conformance_test.go`:

- One package: `package main` at the repository root. Do not add subpackages.
- No package-level free functions except `func main()` in `main.go`.
- No package-level variables except the embedded template filesystem `embeddedTemplates` in `template_engine.go`. Everything else uses constants or struct fields.
- Every other defined function and method starts lowercase.
- Every method has a struct receiver. Named primitive receiver types are rejected.
- Every struct type name and every struct field uses lowerCamelCase. Acronyms are normalized inside camelCase names (`webCssData`, not `webCSSData`).
- Templates receive `map[string]any` view data with camelCase keys instead of exported struct fields, so Go structs stay camelCase without breaking `text/template` access.
- No function literals or closures in production code. There is no template `FuncMap`; data is prepared by lowercase methods and templates only read precomputed maps and view structs.
- No `init()`.
- Test files may contain only Go test entry points as free functions. Test helpers are lowercase methods on test structs.

`TestConformance` parses the Go AST and fails on violations. Other tests cover starter theme parsing, diagnostic cases, target outputs, flex/full-fill rules, CLI behavior, drift detection, unmanaged-file refusal, and stale manifest cleanup.

### Source map

| File | Responsibility |
| --- | --- |
| `main.go` | Process entry point |
| `app.go` | CLI parsing and commands |
| `parser.go` | YAML parsing, validation, alias resolution |
| `theme.go` | Resolved theme model and value formatting |
| `contract.go` | Required component token contract |
| `starter.go` | Starter theme |
| `generate.go` | Manifests, drift checks, conflict handling, atomic writes |
| `targets.go` | Target interface and registry |
| `template_engine.go` | Embedded `text/template` renderer and embedded assets |
| `icons.go` | Icon loading, sprite generation, and per-target icon data |
| `assets/icons/` | Lucide SVG source icons and ISC license |
| `templates/*.tmpl` | All generated artifacts: web CSS, showcase HTML, target source files and theme modules |
| `target_web.go` | View data for CSS variables, typography, utilities and theme tokens |
| `target_htmx.go` | HTMX target assembly and page data |
| `target_ts_theme.go` | View data for the TypeScript theme module |
| `target_react.go`, `target_svelte.go` | Web target assembly |
| `target_reactnative.go`, `target_rn_theme.go`, `target_expo.go` | Native target assembly and theme data |
| `target_gpui.go` | GPUI target assembly and theme view data |
| `conformance_test.go`, `tresor_test.go` | Conformance and behavior tests |
