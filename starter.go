package main

const starterTheme = `schema: 1
name: tresor

# Catppuccin palette (v1.8.0) across all four official flavors.
# Flavors switch with data-theme="latte|frappe|macchiato|mocha".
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

# Primitive palette: the full official 26-color Catppuccin palette for each
# flavor. brand and shadow-soft are aliases/utilities for this design system.
colors:
  latte-rosewater: "#dc8a78"
  latte-flamingo: "#dd7878"
  latte-pink: "#ea76cb"
  latte-mauve: "#8839ef"
  latte-red: "#d20f39"
  latte-maroon: "#e64553"
  latte-peach: "#fe640b"
  latte-yellow: "#df8e1d"
  latte-green: "#40a02b"
  latte-teal: "#179299"
  latte-sky: "#04a5e5"
  latte-sapphire: "#209fb5"
  latte-blue: "#1e66f5"
  latte-lavender: "#7287fd"
  latte-text: "#4c4f69"
  latte-subtext1: "#5c5f77"
  latte-subtext0: "#6c6f85"
  latte-overlay2: "#7c7f93"
  latte-overlay1: "#8c8fa1"
  latte-overlay0: "#9ca0b0"
  latte-surface2: "#acb0be"
  latte-surface1: "#bcc0cc"
  latte-surface0: "#ccd0da"
  latte-base: "#eff1f5"
  latte-mantle: "#e6e9ef"
  latte-crust: "#dce0e8"
  frappe-rosewater: "#f2d5cf"
  frappe-flamingo: "#eebebe"
  frappe-pink: "#f4b8e4"
  frappe-mauve: "#ca9ee6"
  frappe-red: "#e78284"
  frappe-maroon: "#ea999c"
  frappe-peach: "#ef9f76"
  frappe-yellow: "#e5c890"
  frappe-green: "#a6d189"
  frappe-teal: "#81c8be"
  frappe-sky: "#99d1db"
  frappe-sapphire: "#85c1dc"
  frappe-blue: "#8caaee"
  frappe-lavender: "#babbf1"
  frappe-text: "#c6d0f5"
  frappe-subtext1: "#b5bfe2"
  frappe-subtext0: "#a5adce"
  frappe-overlay2: "#949cbb"
  frappe-overlay1: "#838ba7"
  frappe-overlay0: "#737994"
  frappe-surface2: "#626880"
  frappe-surface1: "#51576d"
  frappe-surface0: "#414559"
  frappe-base: "#303446"
  frappe-mantle: "#292c3c"
  frappe-crust: "#232634"
  macchiato-rosewater: "#f4dbd6"
  macchiato-flamingo: "#f0c6c6"
  macchiato-pink: "#f5bde6"
  macchiato-mauve: "#c6a0f6"
  macchiato-red: "#ed8796"
  macchiato-maroon: "#ee99a0"
  macchiato-peach: "#f5a97f"
  macchiato-yellow: "#eed49f"
  macchiato-green: "#a6da95"
  macchiato-teal: "#8bd5ca"
  macchiato-sky: "#91d7e3"
  macchiato-sapphire: "#7dc4e4"
  macchiato-blue: "#8aadf4"
  macchiato-lavender: "#b7bdf8"
  macchiato-text: "#cad3f5"
  macchiato-subtext1: "#b8c0e0"
  macchiato-subtext0: "#a5adcb"
  macchiato-overlay2: "#939ab7"
  macchiato-overlay1: "#8087a2"
  macchiato-overlay0: "#6e738d"
  macchiato-surface2: "#5b6078"
  macchiato-surface1: "#494d64"
  macchiato-surface0: "#363a4f"
  macchiato-base: "#24273a"
  macchiato-mantle: "#1e2030"
  macchiato-crust: "#181926"
  mocha-rosewater: "#f5e0dc"
  mocha-flamingo: "#f2cdcd"
  mocha-pink: "#f5c2e7"
  mocha-mauve: "#cba6f7"
  mocha-red: "#f38ba8"
  mocha-maroon: "#eba0ac"
  mocha-peach: "#fab387"
  mocha-yellow: "#f9e2af"
  mocha-green: "#a6e3a1"
  mocha-teal: "#94e2d5"
  mocha-sky: "#89dceb"
  mocha-sapphire: "#74c7ec"
  mocha-blue: "#89b4fa"
  mocha-lavender: "#b4befe"
  mocha-text: "#cdd6f4"
  mocha-subtext1: "#bac2de"
  mocha-subtext0: "#a6adc8"
  mocha-overlay2: "#9399b2"
  mocha-overlay1: "#7f849c"
  mocha-overlay0: "#6c7086"
  mocha-surface2: "#585b70"
  mocha-surface1: "#45475a"
  mocha-surface0: "#313244"
  mocha-base: "#1e1e2e"
  mocha-mantle: "#181825"
  mocha-crust: "#11111b"
  brand: "{colors.mocha-blue}"
  shadow-soft: "#11111b59"

# Semantic mapping follows the official Catppuccin style guide:
# Base background, Mantle/Crust secondary panes, Surface 0-2 elements,
# Text/Subtext typography, Overlay 1 for subtle elements, Base on accents,
# Blue links/tags, Green success, Yellow warnings, Red errors, and the
# documented editor syntax colors.
semanticColors:
  background:
    latte: "{colors.latte-base}"
    frappe: "{colors.frappe-base}"
    macchiato: "{colors.macchiato-base}"
    mocha: "{colors.mocha-base}"
  surface:
    latte: "{colors.latte-mantle}"
    frappe: "{colors.frappe-mantle}"
    macchiato: "{colors.macchiato-mantle}"
    mocha: "{colors.mocha-mantle}"
  surfaceRaised:
    latte: "{colors.latte-surface0}"
    frappe: "{colors.frappe-surface0}"
    macchiato: "{colors.macchiato-surface0}"
    mocha: "{colors.mocha-surface0}"
  muted:
    latte: "{colors.latte-surface0}"
    frappe: "{colors.frappe-surface0}"
    macchiato: "{colors.macchiato-surface0}"
    mocha: "{colors.mocha-surface0}"
  border:
    latte: "{colors.latte-surface1}"
    frappe: "{colors.frappe-surface1}"
    macchiato: "{colors.macchiato-surface1}"
    mocha: "{colors.mocha-surface1}"
  text:
    latte: "{colors.latte-text}"
    frappe: "{colors.frappe-text}"
    macchiato: "{colors.macchiato-text}"
    mocha: "{colors.mocha-text}"
  textMuted:
    latte: "{colors.latte-subtext0}"
    frappe: "{colors.frappe-subtext0}"
    macchiato: "{colors.macchiato-subtext0}"
    mocha: "{colors.mocha-subtext0}"
  primary:
    latte: "{colors.latte-blue}"
    frappe: "{colors.frappe-blue}"
    macchiato: "{colors.macchiato-blue}"
    mocha: "{colors.mocha-blue}"
  primaryHover:
    latte: "{colors.latte-sky}"
    frappe: "{colors.frappe-sky}"
    macchiato: "{colors.macchiato-sky}"
    mocha: "{colors.mocha-sky}"
  primaryForeground:
    latte: "{colors.latte-base}"
    frappe: "{colors.frappe-base}"
    macchiato: "{colors.macchiato-base}"
    mocha: "{colors.mocha-base}"
  secondary:
    latte: "{colors.latte-surface0}"
    frappe: "{colors.frappe-surface0}"
    macchiato: "{colors.macchiato-surface0}"
    mocha: "{colors.mocha-surface0}"
  secondaryHover:
    latte: "{colors.latte-surface1}"
    frappe: "{colors.frappe-surface1}"
    macchiato: "{colors.macchiato-surface1}"
    mocha: "{colors.mocha-surface1}"
  secondaryForeground:
    latte: "{colors.latte-text}"
    frappe: "{colors.frappe-text}"
    macchiato: "{colors.macchiato-text}"
    mocha: "{colors.mocha-text}"
  accent:
    latte: "{colors.latte-mauve}"
    frappe: "{colors.frappe-mauve}"
    macchiato: "{colors.macchiato-mauve}"
    mocha: "{colors.mocha-mauve}"
  accentSoft:
    latte: "{colors.latte-surface1}"
    frappe: "{colors.frappe-surface1}"
    macchiato: "{colors.macchiato-surface1}"
    mocha: "{colors.mocha-surface1}"
  accentForeground:
    latte: "{colors.latte-base}"
    frappe: "{colors.frappe-base}"
    macchiato: "{colors.macchiato-base}"
    mocha: "{colors.mocha-base}"
  danger:
    latte: "{colors.latte-red}"
    frappe: "{colors.frappe-red}"
    macchiato: "{colors.macchiato-red}"
    mocha: "{colors.mocha-red}"
  dangerHover:
    latte: "{colors.latte-maroon}"
    frappe: "{colors.frappe-maroon}"
    macchiato: "{colors.macchiato-maroon}"
    mocha: "{colors.mocha-maroon}"
  dangerForeground:
    latte: "{colors.latte-base}"
    frappe: "{colors.frappe-base}"
    macchiato: "{colors.macchiato-base}"
    mocha: "{colors.mocha-base}"
  success:
    latte: "{colors.latte-green}"
    frappe: "{colors.frappe-green}"
    macchiato: "{colors.macchiato-green}"
    mocha: "{colors.mocha-green}"
  successForeground:
    latte: "{colors.latte-base}"
    frappe: "{colors.frappe-base}"
    macchiato: "{colors.macchiato-base}"
    mocha: "{colors.mocha-base}"
  warning:
    latte: "{colors.latte-yellow}"
    frappe: "{colors.frappe-yellow}"
    macchiato: "{colors.macchiato-yellow}"
    mocha: "{colors.mocha-yellow}"
  warningForeground:
    latte: "{colors.latte-base}"
    frappe: "{colors.frappe-base}"
    macchiato: "{colors.macchiato-base}"
    mocha: "{colors.mocha-base}"
  focusRing:
    latte: "{colors.latte-blue}"
    frappe: "{colors.frappe-blue}"
    macchiato: "{colors.macchiato-blue}"
    mocha: "{colors.mocha-blue}"
  disabled:
    latte: "{colors.latte-surface0}"
    frappe: "{colors.frappe-surface0}"
    macchiato: "{colors.macchiato-surface0}"
    mocha: "{colors.mocha-surface0}"
  disabledForeground:
    latte: "{colors.latte-overlay1}"
    frappe: "{colors.frappe-overlay1}"
    macchiato: "{colors.macchiato-overlay1}"
    mocha: "{colors.mocha-overlay1}"
  inputBackground:
    latte: "{colors.latte-crust}"
    frappe: "{colors.frappe-crust}"
    macchiato: "{colors.macchiato-crust}"
    mocha: "{colors.mocha-crust}"
  placeholder:
    latte: "{colors.latte-overlay1}"
    frappe: "{colors.frappe-overlay1}"
    macchiato: "{colors.macchiato-overlay1}"
    mocha: "{colors.mocha-overlay1}"
  info:
    latte: "{colors.latte-teal}"
    frappe: "{colors.frappe-teal}"
    macchiato: "{colors.macchiato-teal}"
    mocha: "{colors.mocha-teal}"
  cursor:
    latte: "{colors.latte-rosewater}"
    frappe: "{colors.frappe-rosewater}"
    macchiato: "{colors.macchiato-rosewater}"
    mocha: "{colors.mocha-rosewater}"
  lineNumber:
    latte: "{colors.latte-overlay1}"
    frappe: "{colors.frappe-overlay1}"
    macchiato: "{colors.macchiato-overlay1}"
    mocha: "{colors.mocha-overlay1}"
  lineNumberActive:
    latte: "{colors.latte-lavender}"
    frappe: "{colors.frappe-lavender}"
    macchiato: "{colors.macchiato-lavender}"
    mocha: "{colors.mocha-lavender}"
  syntaxKeyword:
    latte: "{colors.latte-mauve}"
    frappe: "{colors.frappe-mauve}"
    macchiato: "{colors.macchiato-mauve}"
    mocha: "{colors.mocha-mauve}"
  syntaxString:
    latte: "{colors.latte-green}"
    frappe: "{colors.frappe-green}"
    macchiato: "{colors.macchiato-green}"
    mocha: "{colors.mocha-green}"
  syntaxNumber:
    latte: "{colors.latte-peach}"
    frappe: "{colors.frappe-peach}"
    macchiato: "{colors.macchiato-peach}"
    mocha: "{colors.mocha-peach}"
  syntaxOperator:
    latte: "{colors.latte-sky}"
    frappe: "{colors.frappe-sky}"
    macchiato: "{colors.macchiato-sky}"
    mocha: "{colors.mocha-sky}"
  syntaxType:
    latte: "{colors.latte-yellow}"
    frappe: "{colors.frappe-yellow}"
    macchiato: "{colors.macchiato-yellow}"
    mocha: "{colors.mocha-yellow}"
  syntaxFunction:
    latte: "{colors.latte-blue}"
    frappe: "{colors.frappe-blue}"
    macchiato: "{colors.macchiato-blue}"
    mocha: "{colors.mocha-blue}"
  syntaxParameter:
    latte: "{colors.latte-maroon}"
    frappe: "{colors.frappe-maroon}"
    macchiato: "{colors.macchiato-maroon}"
    mocha: "{colors.mocha-maroon}"
  syntaxEnum:
    latte: "{colors.latte-teal}"
    frappe: "{colors.frappe-teal}"
    macchiato: "{colors.macchiato-teal}"
    mocha: "{colors.mocha-teal}"
  syntaxComment:
    latte: "{colors.latte-overlay2}"
    frappe: "{colors.frappe-overlay2}"
    macchiato: "{colors.macchiato-overlay2}"
    mocha: "{colors.mocha-overlay2}"
  syntaxConstant:
    latte: "{colors.latte-red}"
    frappe: "{colors.frappe-red}"
    macchiato: "{colors.macchiato-red}"
    mocha: "{colors.mocha-red}"
  syntaxRegex:
    latte: "{colors.latte-pink}"
    frappe: "{colors.frappe-pink}"
    macchiato: "{colors.macchiato-pink}"
    mocha: "{colors.mocha-pink}"
  syntaxMacro:
    latte: "{colors.latte-rosewater}"
    frappe: "{colors.frappe-rosewater}"
    macchiato: "{colors.macchiato-rosewater}"
    mocha: "{colors.mocha-rosewater}"

# All dimensions are logical pixels. Plain numbers and "12px" are equivalent.
spacing:
  xs: 4
  sm: 6
  md: 8
  lg: 12
  xl: 16
  xxl: 24
  xxxl: 32
  gutter: "{spacing.lg}"

radii:
  sm: 4
  md: 6
  lg: 10
  xl: 14
  full: 9999

borderWidths:
  thin: 1
  thick: 2

typography:
  families:
    sans: "IBM Plex Sans, Geist, 'Avenir Next', 'Noto Sans', system-ui, sans-serif"
    mono: "'JetBrains Mono', 'Berkeley Mono', 'Geist Mono', 'SFMono-Regular', Menlo, Consolas, monospace"
  sizes:
    xs: 10
    sm: 11
    md: 13
    lg: 15
    xl: 18
    xxl: 24
    display: 40
  weights:
    regular: 400
    medium: 500
    semibold: 600
    bold: 700
  lineHeights:
    display: 1.1
    tight: 1.2
    snug: 1.35
    normal: 1.5
    relaxed: 1.65
  letterSpacings:
    display: -1
    tight: -0.2
    normal: 0
    wide: 0.4

textStyles:
  label-sm:
    family: "{typography.families.sans}"
    size: "{typography.sizes.sm}"
    weight: "{typography.weights.medium}"
    lineHeight: "{typography.lineHeights.snug}"
    letterSpacing: "{typography.letterSpacings.normal}"
  label:
    family: "{typography.families.sans}"
    size: "{typography.sizes.md}"
    weight: "{typography.weights.medium}"
    lineHeight: "{typography.lineHeights.snug}"
    letterSpacing: "{typography.letterSpacings.normal}"
  label-lg:
    family: "{typography.families.sans}"
    size: "{typography.sizes.lg}"
    weight: "{typography.weights.semibold}"
    lineHeight: "{typography.lineHeights.snug}"
    letterSpacing: "{typography.letterSpacings.normal}"
  body-sm:
    family: "{typography.families.sans}"
    size: "{typography.sizes.sm}"
    weight: "{typography.weights.regular}"
    lineHeight: "{typography.lineHeights.normal}"
    letterSpacing: "{typography.letterSpacings.normal}"
  body:
    family: "{typography.families.sans}"
    size: "{typography.sizes.md}"
    weight: "{typography.weights.regular}"
    lineHeight: "{typography.lineHeights.normal}"
    letterSpacing: "{typography.letterSpacings.normal}"
  title:
    family: "{typography.families.sans}"
    size: "{typography.sizes.xl}"
    weight: "{typography.weights.semibold}"
    lineHeight: "{typography.lineHeights.snug}"
    letterSpacing: "{typography.letterSpacings.tight}"
  heading:
    family: "{typography.families.sans}"
    size: "{typography.sizes.xxl}"
    weight: "{typography.weights.semibold}"
    lineHeight: "{typography.lineHeights.tight}"
    letterSpacing: "{typography.letterSpacings.tight}"
  display:
    family: "{typography.families.sans}"
    size: "{typography.sizes.display}"
    weight: "{typography.weights.bold}"
    lineHeight: "{typography.lineHeights.display}"
    letterSpacing: "{typography.letterSpacings.display}"
  code:
    family: "{typography.families.mono}"
    size: "{typography.sizes.sm}"
    weight: "{typography.weights.regular}"
    lineHeight: "{typography.lineHeights.normal}"
    letterSpacing: "{typography.letterSpacings.normal}"

shadows:
  sm:
    x: 0
    y: 1
    blur: 2
    spread: 0
    color: "{colors.shadow-soft}"
  md:
    x: 0
    y: 12
    blur: 32
    spread: 0
    color: "{colors.shadow-soft}"

motion:
  durations:
    fast: 90
    normal: 140
    slow: 220
  easings:
    standard: [0.2, 0, 0, 1]

zIndex:
  dropdown: 1000
  modal: 1100

breakpoints:
  sm: 640
  md: 768
  lg: 1024
  xl: 1280
`
