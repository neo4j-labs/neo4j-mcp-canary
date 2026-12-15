# Configuration UI: design review brief

For a designer checking the configuration page (`/config-ui`) against the Needle design system. Run it with
`NEO4J_URI=bolt://localhost:7687 NEO4J_TRANSPORT_MODE=http NEO4J_MCP_HTTP_CONFIG_UI=true neo4j-mcp-canary`
and open `http://127.0.0.1:8080/config-ui/` (the UI only runs on a loopback host).
All styling is in `internal/configui/static/app.css`; colours are CSS variables named after Needle tokens.

## What was taken from Needle (checked against `@neo4j-ndl/base` 5.5.1)

- Light and dark theme colour tokens: neutral, primary, danger, warning, success, borders, hover/pressed.
- Typography: Public Sans, 14px body, 700 labels, title sizes 1.25rem / 1rem; Fira Code for code.
- Radii 4 / 6 / 8px; overlay shadow tokens (tooltip).
- Spacing: almost everything is on the 4/8/12/16/20/24/32 scale.

## Not verified, please check

1. **Components.** Everything is hand-built, not Needle components. Please map each to its Needle equivalent and say where the look or behaviour should change:
   buttons (primary, ghost, danger, small), text input, select, segmented control, switch, tabs, tag/badge, status banner (success, error, warning), tooltip,
   modal dialog, toast, collapsible section header, left navigation with counts.
2. **Logo.** The header glyph is a placeholder three-node graph, not the Neo4j brand mark. Replace it with the approved asset.
3. **Fonts.** Public Sans and Fira Code are used only if installed; nothing is bundled or fetched (the page must work offline). Decide whether to embed them.
4. **Icons.** Plain text glyphs are used (`?`, `▾`, `▸`, `⚙`, `⚠`). Needle icons would replace them.
5. **Off-scale values.** Input padding is `7px 12px` (gives a 36px control), a few `10px` and `18px` values, and the tooltip is inverted (dark in light theme).
6. **Segmented control and switch.** Needle may have different patterns (for example a toggle button group); mine are styled to match the token colours only.
7. **Density.** Each setting row shows a label, one sentence, the env var and controls. Check that this suits Needle's form patterns.

## Accessibility status (done)

- axe-core (WCAG 2.0 to 2.2 AA plus best practices): no violations in light, dark, the import dialog and the Settings dialog; run in `task test:ui`.
- Keyboard: skip link, logical tab order, visible focus rings, Esc closes dialogs and dismisses tooltips, focus returns to Settings after its dialog closes.
- Targets of at least 24px for help buttons; reflow with no horizontal scroll at 320px; `prefers-reduced-motion` respected; contrast checked by axe in both themes.
- Tooltips open on hover, keyboard focus and tap (Safari does not focus buttons on tap, so tap toggles them explicitly).

## Known limits

- Screen-reader behaviour was checked with axe and by reading the markup, not with VoiceOver, NVDA or JAWS. A manual pass is still worthwhile.
- Colour contrast was checked by axe only; a designer may want to confirm the muted text colours on tinted backgrounds.
