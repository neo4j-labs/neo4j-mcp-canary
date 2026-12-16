# Configuration reference

## Startup Checks & Adaptive Operation

The server performs several checks to ensure your environment is correctly configured.

**STDIO Mode — Mandatory Requirements**
In STDIO mode, the server verifies the following. If any check fails (e.g. invalid configuration, incorrect credentials, missing APOC), the server will not start:

- A valid connection to your Neo4j instance.
- The ability to execute queries.
- The presence of the APOC plugin.
- Minimum version check for use of Query API to communicate with the datatbase

**HTTP Mode — Verification Skipped**
In HTTP mode, startup verification checks are skipped because credentials come from per-request auth headers. The server starts immediately without connecting to Neo4j. The one exception is [Query API mode](#connecting-via-the-query-api-instead-of-bolt): its minimum-version check runs at startup in both transport modes, since it only needs an unauthenticated GET and doesn't depend on per-request credentials.

**Optional Requirements**
If an optional dependency is missing, the server starts in adaptive mode. For instance, if the Graph Data Science (GDS) library is not detected, the server still launches but automatically disables GDS-dependent tools such as `list-gds-procedures`. Likewise, the `graph`, `traversal` and `patterns` tools are disabled when the connected server does not support Cypher 25. All other tools remain available.

## Configuration Options

The `neo4j-mcp-canary` server is configured via environment variables, CLI flags, and/or an optional config file. **CLI flags take precedence over environment variables, which take precedence over an optional config file.**

### Environment Variables

Core connection and behaviour:

| Environment Variable                | Default   | Purpose                                                                        |
| ------------------------------------ | --------- | ------------------------------------------------------------------------------ |
| `NEO4J_URI`                          | —         | Neo4j connection URI (required)                                                |
| `NEO4J_USERNAME`                     | —         | Database username (required in STDIO mode; must be unset in HTTP mode)        |
| `NEO4J_PASSWORD`                     | —         | Database password (required in STDIO mode; must be unset in HTTP mode)        |
| `NEO4J_DATABASE`                     | `neo4j`   | Database name                                                                  |
| `NEO4J_READ_ONLY`                    | `false`   | When `true`, the `write-cypher` tool is not registered                        |
| `NEO4J_MCP_ENABLED_TOOLS`            | _(all)_   | Comma-separated tool names to enable; empty enables every tool                |
| `NEO4J_MCP_ENABLED_TOOL_CATEGORIES`  | _(all)_   | Comma-separated categories (`cypher`, `gds`, `feedback`, `search`, `graph`, `traversal`, `patterns`) to enable             |
| `NEO4J_TELEMETRY`                    | `true`    | Enable/disable anonymous telemetry                                            |
| `NEO4J_SCHEMA_SAMPLE_SIZE`           | `1000`    | Nodes per label APOC examines when inferring schema                           |
| `NEO4J_LOG_LEVEL`                    | `info`    | `debug`, `info`, `notice`, `warning`, `error`, `critical`, `alert`, `emergency` |
| `NEO4J_LOG_FORMAT`                   | `text`    | `text` or `json`                                                               |
| `NEO4J_OUTPUT_FORMAT`                | `json`    | Tool response format sent to the LLM client: `json`, `toon`, or `markdown`     |
| `NEO4J_TRANSPORT_MODE`               | `stdio`   | `stdio` or `http` (supersedes the deprecated `NEO4J_MCP_TRANSPORT`)            |
| `NEO4J_MCP_HTTP_CONFIG_UI`           | `false`   | Serve a configuration web UI at `/config-ui` (implies the HTTP transport when none is set; loopback host only) — see [Configuration web UI](CONFIG_UI.md) |
| `NEO4J_MCP_EMBEDDING_PROVIDER`       | —         | GenAI embedding provider for `set-vector-property`'s `text` field / `check-embedding-dimensions`: `openai`, `azure-openai`, `vertexai`, or `bedrock-titan`; unset disables both |
| `NEO4J_MCP_EMBEDDING_CONFIGURATION`  | —         | Comma-separated `key=value` settings for the provider above (e.g. `token=sk-xxx,model=text-embedding-3-small`) — see [Multi-Instance HTTP Mode](MULTI_INSTANCE.md#embedding-provider-optional) for the required keys per provider; mutually exclusive with `neo4j_instances` (configure embedding per instance there instead) |

#### Configuration web UI

`NEO4J_MCP_HTTP_CONFIG_UI=true` hosts a page for building a configuration; see [Configuration web UI](CONFIG_UI.md).

#### Connecting via the Query API instead of Bolt

`NEO4J_URI`'s scheme determines which wire protocol the server uses to talk
to Neo4j — no separate flag is needed:

- `bolt://`, `bolt+s://`, `neo4j://`, `neo4j+s://`, etc. → the Bolt driver (default, unchanged behaviour).
- `http://` or `https://` → the [Neo4j Query API](https://neo4j.com/docs/query-api/current/), Neo4j's HTTP-based query interface. Useful for deployments that only expose HTTP or otherwise prefer not to use Bolt.

Query API mode requires Neo4j **2026.07** or newer (calendar-versioned
releases) or **5.26-aura** or newer (classic-versioned Aura releases only —
a bare classic version with no `-aura` suffix is not supported, since
self-managed classic servers predate the typed-JSON media type version this
server's Query API client depends on). This floor is one release past the
Query API's own general availability (2026.06): read-cypher's write-query
rejection depends on the `queryType` field in the query response, which
Neo4j only introduced in 2026.07 — a 2026.06 server has no reliable signal
to classify a query as read-only before running it. The server checks the
connected instance's reported version against this floor at startup (via an
unauthenticated GET to the base URI) and refuses to start if it's too old,
with an error naming the version it found and the minimum required.

`NEO4J_USERNAME`/`NEO4J_PASSWORD` and per-request Basic/Bearer credentials
work the same way in Query API mode as they do for Bolt — see
[Transport Modes](HTTP_MODE.md#mcp-transport-modes) and
[Authentication Methods (HTTP Mode)](HTTP_MODE.md#authentication-methods-http-mode).

Cypher execution safeguards (see [Cypher Execution Safeguards](CYPHER_SAFEGUARDS.md#cypher-execution-safeguards)):

| Environment Variable                | Default     | Purpose                                                                 |
| ----------------------------------- | ----------- | ----------------------------------------------------------------------- |
| `NEO4J_CYPHER_MAX_ROWS`             | `1000`      | Per-call row cap on `read-cypher` / `write-cypher`; `0` disables        |
| `NEO4J_CYPHER_MAX_BYTES`            | `900000`    | Combined per-call byte budget (~900 KB) for text+structured output; `0` disables |
| `NEO4J_CYPHER_TIMEOUT`              | `30`        | Execution timeout in seconds; `0` disables                              |
| `NEO4J_CYPHER_MAX_ESTIMATED_ROWS`   | `1000000`   | EXPLAIN-time planner estimate above which `read-cypher` refuses a query; `0` disables |

HTTP transport, TLS, and auth (see tables above).

### CLI Flags

You can override any environment variable using CLI flags:

```bash
neo4j-mcp-canary \
  --neo4j-uri "bolt://localhost:7687" \
  --neo4j-username "neo4j" \
  --neo4j-password "password" \
  --neo4j-database "neo4j" \
  --neo4j-read-only false \
  --neo4j-telemetry true
```

Available flags:

**Connection & behaviour**

- `--neo4j-uri` — overrides `NEO4J_URI`
- `--neo4j-username` — overrides `NEO4J_USERNAME`
- `--neo4j-password` — overrides `NEO4J_PASSWORD`
- `--neo4j-database` — overrides `NEO4J_DATABASE`
- `--neo4j-read-only` — overrides `NEO4J_READ_ONLY` (`true` / `false`)
- `--neo4j-mcp-enabled-tools` — overrides `NEO4J_MCP_ENABLED_TOOLS` (comma-separated tool names)
- `--neo4j-mcp-enabled-tool-categories` — overrides `NEO4J_MCP_ENABLED_TOOL_CATEGORIES` (comma-separated categories)
- `--neo4j-telemetry` — overrides `NEO4J_TELEMETRY` (`true` / `false`)
- `--neo4j-schema-sample-size` — overrides `NEO4J_SCHEMA_SAMPLE_SIZE`
- `--neo4j-output-format` — overrides `NEO4J_OUTPUT_FORMAT` (`json` / `toon` / `markdown`)
- `--neo4j-mcp-embedding-provider` — overrides `NEO4J_MCP_EMBEDDING_PROVIDER`
- `--neo4j-mcp-embedding-configuration` — overrides `NEO4J_MCP_EMBEDDING_CONFIGURATION` (comma-separated `key=value` pairs)

**Cypher execution safeguards**

- `--neo4j-cypher-max-rows` — overrides `NEO4J_CYPHER_MAX_ROWS` (`0` disables)
- `--neo4j-cypher-max-bytes` — overrides `NEO4J_CYPHER_MAX_BYTES` (`0` disables)
- `--neo4j-cypher-timeout` — overrides `NEO4J_CYPHER_TIMEOUT` (seconds; `0` disables)
- `--neo4j-cypher-max-estimated-rows` — overrides `NEO4J_CYPHER_MAX_ESTIMATED_ROWS` (`0` disables)

**Transport / HTTP**

- `--neo4j-transport-mode` — `stdio` or `http`
- `--neo4j-http-host` — overrides `NEO4J_MCP_HTTP_HOST`
- `--neo4j-http-port` — overrides `NEO4J_MCP_HTTP_PORT`
- `--neo4j-http-allowed-origins` — overrides `NEO4J_MCP_HTTP_ALLOWED_ORIGINS` (comma-separated CORS origins)
- `--neo4j-mcp-http-config-ui` — overrides `NEO4J_MCP_HTTP_CONFIG_UI` (`true` / `false`)
- `--neo4j-http-tls-enabled` — overrides `NEO4J_MCP_HTTP_TLS_ENABLED`
- `--neo4j-http-tls-cert-file` — overrides `NEO4J_MCP_HTTP_TLS_CERT_FILE`
- `--neo4j-http-tls-key-file` — overrides `NEO4J_MCP_HTTP_TLS_KEY_FILE`
- `--neo4j-http-auth-header-name` — overrides `NEO4J_HTTP_AUTH_HEADER_NAME`
- `--neo4j-mcp-http-tools-header-name` — overrides `NEO4J_MCP_HTTP_TOOLS_HEADER_NAME`
- `--neo4j-mcp-http-tool-categories-header-name` — overrides `NEO4J_MCP_HTTP_TOOL_CATEGORIES_HEADER_NAME`
- `--neo4j-http-allow-unauthenticated-ping` — overrides `NEO4J_HTTP_ALLOW_UNAUTHENTICATED_PING`
- `--neo4j-http-allow-unauthenticated-tools-list` — overrides `NEO4J_HTTP_ALLOW_UNAUTHENTICATED_TOOLS_LIST`
- `--neo4j-http-allow-unauthenticated-initialize` — overrides `NEO4J_HTTP_ALLOW_UNAUTHENTICATED_INITIALIZE`
- `--neo4j-http-allow-unauthenticated-notifications-initialize` — overrides `NEO4J_HTTP_ALLOW_UNAUTHENTICATED_NOTIFICATIONS_INITIALIZE`

Run `neo4j-mcp-canary --help` to see the complete list with descriptions.

### Configuration File

As a lowest-priority alternative to environment variables, `neo4j-mcp-canary` can read configuration from an optional JSON or YAML file:

```bash
neo4j-mcp-canary --config-file /etc/neo4j-mcp/config.yaml
# or
NEO4J_CONFIG_FILE=/etc/neo4j-mcp/config.yaml neo4j-mcp-canary
```

Keys are the lower-cased form of the environment variable they correspond to:

```yaml
neo4j_uri: bolt://localhost:7687
neo4j_username: neo4j
neo4j_password: password
neo4j_read_only: false
neo4j_transport_mode: http
neo4j_http_tls_enabled: true
neo4j_cypher_max_rows: 500
```

The equivalent JSON is also accepted (`.json` extension). Only scalar values (strings, numbers, booleans) are supported for every key except two — a nested object or list under any other key is a startup error. Values from CLI flags or environment variables always take precedence over the config file; a `--config-file` that fails to read or parse is a startup error.

The one exception is `neo4j_instances`, a list of Neo4j instance definitions that turns on **multi-instance HTTP mode**, letting one server front several Neo4j instances at once, each reachable at its own URL path. It's configurable only via the config file — see [MULTI_INSTANCE.md](MULTI_INSTANCE.md) for the full config shape, per-instance auth types, and how a client selects an instance.

A second file-only key, `custom_tools`, lets you define your own Cypher-backed tools — see [CUSTOM_TOOLS.md](CUSTOM_TOOLS.md).

Run `neo4j-mcp-canary --validate-config` (with your usual flags, environment variables and `--config-file`) to check the whole configuration — every problem is reported, not just the first — without starting the server. It exits with status 1 if there are errors. See [CUSTOM_TOOLS.md](CUSTOM_TOOLS.md#validating-your-configuration) for what it checks.

Adding a new configuration parameter to the server (env var + CLI flag + config-file key, all at once) means adding one entry to the `fields` slice in [`internal/config/schema.go`](../internal/config/schema.go) — see that file's doc comments for the shape.

### Response Format (JSON, TOON, or Markdown)

Tool responses (every tool in the table above) are rendered as JSON by default. Set `NEO4J_OUTPUT_FORMAT` (or `--neo4j-output-format`) to `toon` or `markdown` to render them differently instead:

```bash
neo4j-mcp-canary --neo4j-output-format toon
# or
NEO4J_OUTPUT_FORMAT=toon neo4j-mcp-canary
```

A `read-cypher` result as JSON:

```json
{
  "rows": [
    { "name": "Alice", "age": 30 },
    { "name": "Bob", "age": 25 }
  ],
  "rowCount": 2,
  "truncated": false
}
```

The same result as [TOON](https://github.com/toon-format/toon-go) (Token-Oriented Object Notation) — a compact, still human-readable format that cuts LLM token usage versus JSON, especially for the tabular row shapes these tools return:

```
rowCount: 2
rows[2]{age,name}:
  30,Alice
  25,Bob
truncated: false
```

The same result as `markdown` — a uniform array of flat rows renders as a table, nested/non-uniform data (e.g. `get-schema`'s output) renders as nested bullets:

```
- **rowCount**: 2
- **rows**:
| age | name |
| --- | --- |
| 30 | Alice |
| 25 | Bob |
- **truncated**: false
```

`markdown` is a complement to `toon`, not a strict upgrade over it: independent benchmarks on tabular data found Markdown tables scoring higher _accuracy_ than TOON despite using more tokens, while TOON still wins on raw token count. Prefer `toon` when token budget matters most; prefer `markdown` when result accuracy matters most.

An invalid value falls back to `json` with a warning on stderr, the same way `NEO4J_LOG_FORMAT` does.

### Structured output (`structuredContent` / `outputSchema`)

Every tool call result also carries [MCP's structured-output extension](https://modelcontextprotocol.io/specification/2025-06-18/server/tools#structured-content): alongside the text block described above (in whichever format `NEO4J_OUTPUT_FORMAT` selects), the result's `structuredContent` field always carries the same data as canonical JSON, matched by an advertised `outputSchema` on the tool definition. A client that wants to consume results programmatically can read `structuredContent` directly instead of re-parsing the text block, regardless of which text format is configured.

Because `structuredContent` duplicates the payload already in the text block, `read-cypher`/`write-cypher` enforce `NEO4J_CYPHER_MAX_BYTES` as a **combined** budget: the byte cap actually applied during streaming is half the configured value, so text+structured together still stay under the ~900 KB/1 MB intent described below rather than doubling it.

## Logging

The server uses structured logging with support for multiple log levels and output formats.

### Configuration

**Log Level** (`NEO4J_LOG_LEVEL`, default: `info`)

Controls verbosity. Supports all [MCP log levels](https://modelcontextprotocol.io/specification/2025-03-26/server/utilities/logging#log-levels): `debug`, `info`, `notice`, `warning`, `error`, `critical`, `alert`, `emergency`.

**Log Format** (`NEO4J_LOG_FORMAT`, default: `text`)

- `text` — human-readable (default)
- `json` — structured JSON (useful for log aggregation)
