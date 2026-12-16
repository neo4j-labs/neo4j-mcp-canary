# Configuration web UI

The server can host a web page for building its configuration. It lists every
setting in logical groups, explains each one on hover, flags invalid
combinations as you type, and produces the result as a config file,
environment variables, command-line flags or an MCP client entry.

It is off by default and is meant for a person on the same machine as the
server. See [Security](#security) before using it anywhere else.

## Quick start

```bash
NEO4J_MCP_HTTP_CONFIG_UI=true neo4j-mcp
```

The log prints the address to open:

```
msg="Configuration UI available: open this URL in a browser" config_ui_url=http://127.0.0.1:8080/config-ui/
```

That one variable is enough. Enabling the UI selects the HTTP transport when
you have not set one, and with no Neo4j connection configured (no `NEO4J_URI`
and no `neo4j_instances`) the server runs **only** the UI: it opens no database
connection and serves no MCP endpoint (`/mcp` returns 404). This lets you
build a configuration before you have credentials. In this mode the port
defaults to **8080**; set `NEO4J_MCP_HTTP_PORT` to change it.

If you set `NEO4J_URI` (or define instances) as well, the MCP server runs as
usual and the UI is served next to it. The port then follows the normal
default (80, or 443 with TLS).

Open `/config-ui` rather than the bare address; the root path serves nothing.

## What you will see

The left nav lists the setting groups, then **Multi-server**, **Custom tools**,
**Review & export** and **Settings** (pinned at the bottom).

- **Setting groups.** Each setting shows its label, a one-line description, and
  its environment variable. Hovering or focusing the `?` button shows the
  full help with the environment variable, command-line flag, config-file key
  and default. Groups that do not apply are hidden, for example the HTTP groups
  while the transport is stdio. A search box filters settings across groups.
- **Starting values.** The page starts from the settings the running server
  uses. A banner says how many differ from the defaults; **Start from
  defaults** clears them. See [What is preloaded](#what-is-preloaded).
- **Validation.** The same rules the server applies at startup are applied as
  you type. The status bar counts what needs attention and links to each
  problem.
- **Multi-server** (HTTP transport only). Edits `neo4j_instances` for
  [multi-instance mode](MULTI_INSTANCE.md): a name (the URL path), URI,
  database, one of the three authentication types showing only the fields that
  type uses, and an optional per-server embedding provider. Adding the first
  server hides the single-connection and embedding settings, which
  multi-instance mode forbids, and fixes the transport to http. Secrets can be
  written as `${VAR}` references.
- **Custom tools.** Lists the `custom_tools` in the running server's config
  file in a drop-down, lets you edit them and create new ones (name, category,
  access, description, Cypher statement, typed parameters). See
  [Custom tools](CUSTOM_TOOLS.md). Each definition is checked with the server's
  own rules, including collisions with built-in tool names and categories.
- **Review & export.** The result in five forms:

  | Tab | Use |
  |---|---|
  | Config file | YAML for `--config-file` |
  | JSON | The same file as JSON |
  | Environment | `export` lines for a shell, container or service |
  | Command line | A launch script; secrets stay in environment variables so they are not visible in the process list |
  | MCP client | The entry for an MCP client's server list |

  **Copy** and **Download** are available on each tab. By default only settings
  that differ from the defaults are written; turn on **Include default values**
  to write all of them. Secrets are masked on screen but Copy and Download use
  the real values.
- **Import file.** Reads an existing config file (YAML or JSON) into the form.
- **Reset all.** Returns to the preloaded state, or to the defaults when
  preload is off.
- **Settings.** Preferences saved in your browser: theme (light, dark or
  system), start from the running server's settings, expand advanced sections,
  where Download saves files (the browser's downloads, a prompt each time, or a
  folder you pick in a Chromium-based browser), the file and command names
  used in output, the tab Review & export opens on, hiding secrets on screen,
  and including default values.

Config-file-only settings (`neo4j_instances` and `custom_tools`) appear in the
Config file and JSON tabs but cannot be expressed as environment variables or
flags; the page says so on those tabs.

## What is preloaded

The values the running server uses are filled in, except:

- **Secrets.** The Neo4j password and the embedding provider settings are never
  sent to the page. Where the server has a value, the page only says so, and
  you enter it again if you need it in your output.
- **A URI that contains credentials** (`bolt://user:pass@host`) is withheld.
- **Multi-server definitions.** They hold resolved secrets, so only their count
  is sent. To edit existing ones, use **Import file** on the config file; it
  keeps `${VAR}` references as written.

Values equal to a default are left unset, exactly as if you had not touched
them. A banner at the top lists what was withheld and why.

In UI-only mode the server reports its port as 8080, so the page loads Port as
8080. Clear it with **Reset** next to the setting if you do not want it in the
configuration you export.

## Security

The UI is unauthenticated and shows the server's custom tool definitions, so:

- The server **refuses to start** with the UI enabled unless
  `NEO4J_MCP_HTTP_HOST` is a loopback address (`127.0.0.1`, `localhost`, `::1`).
  Without a host set it binds to loopback.
- To use it on a remote machine, forward the port instead of exposing it:

  ```bash
  ssh -L 8080:127.0.0.1:8080 user@server
  # then open http://127.0.0.1:8080/config-ui/ locally
  ```

- The page is served with a strict Content-Security-Policy: scripts and styles
  only from the server itself, no inline code, no external requests.

What leaves the browser. Settings you enter, including passwords, are processed
in the browser and not sent to the server, with these exceptions, all over the
loopback connection:

| Sent to the server | Why | Secrets? |
|---|---|---|
| Custom tool definitions | Validated with the server's rules | No |
| Multi-server definitions | Validated | Replaced by a placeholder first |
| The `custom_tools` or `neo4j_instances` block of an imported YAML file | Parsed | Instances can include secrets |

The server does not log or store these requests. Preferences are kept in your
browser's local storage; a chosen save folder is kept in IndexedDB. Neither is
sent anywhere.

## Troubleshooting

| Symptom | Cause |
|---|---|
| 404 | You opened the bare address. Use `/config-ui` (it redirects to `/config-ui/`). |
| `address already in use` | Something is on the port, often an earlier run. Set `NEO4J_MCP_HTTP_PORT`, or stop the other process. |
| `Neo4j URI is required but was empty` | An older build without UI-only mode is being run. Check `which neo4j-mcp` and run the new binary by path. |
| Refused to start: "can only be enabled when the HTTP host is a loopback address" | `NEO4J_MCP_HTTP_HOST` is set to a non-loopback address. Use a loopback address and an SSH tunnel. |
| Multi-server is not in the nav | The transport is stdio. Choose http under Transport. |
| Download asks where to save, or the folder option is greyed out | Choosing a folder needs a Chromium-based browser (Chrome, Edge, Brave) on localhost or HTTPS. |
| Exported file fails to start | Check it with `neo4j-mcp --config-file <file> --validate-config`; it applies the server's own checks. |

## Related

- [Custom tools](CUSTOM_TOOLS.md)
- [Multi-instance HTTP mode](MULTI_INSTANCE.md)
- [TLS setup](TLS_SETUP.md)
