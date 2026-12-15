# Configuration UI: layout research

Purpose: choose a layout for a web page, hosted by the MCP server, that helps people build a configuration.

Sources: pages marked (checked) were read or searched during this work. The rest is the author's working knowledge of those products and has not been re-verified; treat it as patterns to compare, not citations.

## Patterns worth borrowing

| Product | Pattern | Take | Leave |
|---|---|---|---|
| Keycloak (checked: keycloak-config-cli docs) | One row per setting with CLI option, env var, description and default side by side | Show every way to set a value next to the setting | A flat table with no grouping does not scale to 35+ settings |
| Grafana (checked: docs) | Sectioned config; env vars map mechanically from section and key (`GF_<SECTION>_<KEY>`); env overrides file | Group by section; show the precedence rule | Edit-the-INI-by-hand workflow |
| Traefik config generator (checked: community project) | Form that exports YAML, TOML or Docker labels | Multiple export formats from one form | Single long form with no navigation |
| Kibana advanced settings | Search box, per-row "modified" marker, reset-to-default, hover help | Search, modified marker and reset | Saving each row separately; no overall output |
| Home Assistant / Tailscale admin | Left nav of groups, one card per group, plain-language descriptions | Left group nav with counts; card per group | |
| Neo4j Browser / Aura console | Inline validation, Needle components, tooltips on `?` icons | Match visually; `?` tooltip for detail | |
| Cloud console "view as code" (AWS, GCP, Azure) | Live code preview beside the form, with tabs for CLI / JSON / IaC | Sticky live output panel with format tabs | |

## Decisions

1. **Three columns.** Group nav, form, live output. The output is always visible, so the user sees the effect of each change. Below 1180px the output moves under the form; below 760px the nav becomes a scrolling tab strip.
2. **Group by task, not by code.** Transport, Connection, Tools & safety, Query limits, Output & logging, HTTP server, TLS, then collapsed Advanced groups (HTTP authentication, per-request tool selection) and Embeddings.
3. **Progressive disclosure.** Settings only appear when they apply: HTTP groups need `http`, username and password need `stdio`, certificate paths need TLS, embedding settings need a provider. This removes more than half of the fields for a typical user.
4. **Help on hover and focus.** Each field has a one-sentence inline description; the `?` button reveals the full explanation plus env var, flag, config key and default. It opens on keyboard focus too, so it is not hover-only.
5. **Changed settings are obvious.** A dot, a "Reset" link and a per-group count; the nav shows red error counts. Only non-default values are written to the output, which keeps generated files short (an "Include defaults" switch overrides this).
6. **Validation mirrors `Config.Validate`.** Required fields, TLS files, port range, integers, enums, embedding key=value form. Errors appear after a field is touched or when the user copies/downloads. Non-blocking warnings cover risky combinations (non-local host without TLS, `*` origins, writes enabled).
7. **Secrets.** Masked on screen by default; copy and download always use the real value, with a note. In the command-line format secrets move to environment variables so they do not appear in `ps`.
8. **Settings stay in the browser.** The server provides static assets and a schema; the only values sent to it are custom tool definitions, so the UI reuses the server's validation instead of a second copy in JavaScript. A strict Content-Security-Policy (same-origin scripts and styles only, no inline code) protects pasted secrets. No persistence of values, so no secret is stored in the browser.
9. **Import.** Paste or choose an existing YAML/JSON file to edit it. `neo4j_instances` is file-only and is reported as skipped.
10. **Review & export is the last nav item**, not a side panel, so the flow reads as: choose settings, define custom tools, review and export. The nav shows an error count on it.
11. **Custom tools** use a drop-down of existing tools plus New / Duplicate / Delete, an inline parameter repeater, and an "Add from statement" helper that declares every `$name` found in the Cypher.

## Out of scope for v1

- Editing `neo4j_instances` (multi-instance): a list of objects. A repeater-style editor like the custom tools one is the next step.
- Server-side validation including TLS file existence and live database connectivity (would require sending values to the server).
- Writing the file to the server's disk.

## Needle design system notes

neo4j.design renders client-side, so its pages cannot be scraped. Tokens were taken from the published `@neo4j-ndl/base` package (v5.5.1, `lib/tokens/css/tokens.css`): light and dark theme colours, Public Sans at 14px body, 4/6/8px radii. The page uses the same token names in CSS variables so they can be swapped for the packaged stylesheet later. Fonts are not bundled; Public Sans is used if installed, with a system fallback.
