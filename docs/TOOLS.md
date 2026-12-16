# Tools reference

## Tools & Usage

Provided tools:

| Tool                            | Category   | ReadOnly | Purpose                                                            | Notes                                                                                                                                      |
| -------------------------------- | ---------- | -------- | ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `get-schema`                    | `cypher`   | `true`   | Introspect labels, relationship types, property keys               | Uses `apoc.meta.schema`. Sampling controlled by `NEO4J_SCHEMA_SAMPLE_SIZE`.                                                                |
| `read-cypher`                   | `cypher`   | `true`   | Execute arbitrary read-only Cypher                                  | Rejects writes, schema/admin DDL, `EXPLAIN`, and `PROFILE`. See [Cypher Execution Safeguards](CYPHER_SAFEGUARDS.md#cypher-execution-safeguards).               |
| `write-cypher`                  | `cypher`   | `false`  | Execute arbitrary Cypher (write mode)                                | **Caution:** LLM-generated queries can cause harm. Use only in development environments. Rejects `EXPLAIN`/`PROFILE` prefixes (see below). Not registered when `NEO4J_READ_ONLY=true`. |
| `explain-cypher`                | `cypher`   | `true`   | Return a query's plan without executing it                          | Works for read and write statements alike, since `EXPLAIN` never executes. See [Query planning and profiling](#query-planning-and-profiling). |
| `profile-cypher`                | `cypher`   | `false`  | Execute a query and return results plus a profiled plan with runtime stats | `dbHits`/`rows`/`time`/page-cache stats per operator. Not registered when `NEO4J_READ_ONLY=true`.                                          |
| `list-constraints-and-indexes`  | `cypher`   | `true`   | List the database's constraints and indexes                         | Structured discovery — includes VECTOR/FULLTEXT rows if present. See [Schema management tools](#schema-management-tools).                 |
| `create-constraint`             | `cypher`   | `false`  | Create a UNIQUENESS, KEY, or PROPERTY_EXISTENCE constraint            | `KEY`/`PROPERTY_EXISTENCE` require Enterprise Edition. Structured fields only — no Cypher required.                                        |
| `drop-constraint`               | `cypher`   | `false`  | Drop a constraint by name                                            | Idempotent (`DROP CONSTRAINT ... IF EXISTS`).                                                                                              |
| `create-index`                  | `cypher`   | `false`  | Create a RANGE, TEXT, POINT, or LOOKUP index                          | VECTOR/FULLTEXT indexes are created via the `search` category's `create-vector-index`/`create-fulltext-index` instead.                     |
| `drop-index`                    | `cypher`   | `false`  | Drop an index by name                                                | Works for any index type, including vector/fulltext.                                                                                       |
| `vector-search`                 | `search`   | `true`   | Approximate nearest-neighbor similarity search against a vector index | Auto-detects the target label/relationship type from the index. See [Vector and full-text search tools](#vector-and-full-text-search-tools). |
| `fulltext-search`               | `search`   | `true`   | Lucene-backed full-text search against a fulltext index               | Same auto-detection as `vector-search`.                                                                                                     |
| `create-vector-index`           | `search`   | `false`  | Create a vector index for similarity search                          | `filterableProperties` registers properties usable later in `vector-search`'s `filters`.                                                   |
| `create-fulltext-index`         | `search`   | `false`  | Create a fulltext index for text search                              | Supports multiple labels/relationship types.                                                                                                |
| `set-vector-property`           | `search`   | `false`  | Set a node or relationship's embedding vector property                | Uses `db.create.setNodeVectorProperty`/`setRelationshipVectorProperty`. Requires at least one filter. Accepts a pre-computed `vector`, or `text` to embed server-side if the instance has an embedding provider configured — see [Multi-Instance HTTP Mode](MULTI_INSTANCE.md#embedding-provider-optional). |
| `check-embedding-dimensions`    | `search`   | `true`   | Validate a configured embedding provider/model against a vector index's dimensions | Generates one throwaway embedding, writes nothing. Requires an embedding provider configured on the instance.                  |
| `create-node` | `graph` | `false` | Create a node with labels and properties | `mergeOn` makes it an idempotent upsert. Returns the node's `id`. See [Graph operation tools](#graph-operation-tools). |
| `find-nodes` | `graph` | `true` | Find nodes by label, property values and/or filters | Paginated (`limit`/`skip`); `returnProperties` trims the output. |
| `get-node` | `graph` | `true` | Get one node plus its relationship counts by type and direction | Select by `id` or a unique key. |
| `update-node` | `graph` | `false` | Set/remove properties and add/remove labels on existing nodes | Guarded by `maxAffected` (default 1) and `dryRun`; needs `id`, `match` or `filters`. |
| `delete-node` | `graph` | `false` | Delete nodes | **Destructive.** `detach` required to remove related nodes; guarded by `maxAffected` and `dryRun`. |
| `count-nodes` | `graph` | `true` | Count nodes matching labels/properties/filters | Cheaper than `find-nodes` when only a number is needed. |
| `create-relationship` | `graph` | `false` | Create a directed relationship between two existing nodes | Each end must select exactly one node. Reuses an identical relationship unless `allowDuplicate`. |
| `find-relationships` | `graph` | `true` | Find relationships by type, end nodes and/or properties | Returns end-node summaries so no follow-up lookup is needed. |
| `update-relationship` | `graph` | `false` | Set/remove properties on existing relationships | Guarded by `maxAffected` and `dryRun`. |
| `delete-relationship` | `graph` | `false` | Delete relationships (end nodes are kept) | **Destructive.** Guarded by `maxAffected` and `dryRun`. |
| `traverse` | `traversal` | `true` | Walk outward from a node: reachable nodes with depth, or the paths | Bounded by `maxDepth` (max 10). For dependencies, hierarchies, impact analysis. |
| `expand-neighbors` | `traversal` | `true` | Everything exactly one hop from a node | Direction is reported relative to the start node. |
| `find-shortest-path` | `traversal` | `true` | Shortest route (or all tied shortest) between two nodes | Uses Cypher 25 `ANY`/`ALL SHORTEST`. |
| `find-all-paths` | `traversal` | `true` | Enumerate routes between two nodes, shortest first | Bounded by `maxDepth` (max 8) and `limit`. |
| `match-pattern` | `patterns` | `true` | Find occurrences of a described pattern; return rows, a count, or existence | Pattern given as nodes + relationships, never Cypher. Must be connected. |
| `find-common-connections` | `patterns` | `true` | Nodes shared by 2–5 given nodes (shared neighbors) | Collaboration, shared dependencies, mutual connections. |
| `find-motif` | `patterns` | `true` | Detect `star`, `fan-in`, `fan-out`, `triangle` or `cycle` shapes | Name `relationshipTypes`/`nodeLabels` to keep it fast; `start` anchors it. |
| `find-relationship-chain` | `patterns` | `true` | Follow an exact, ordered sequence of relationships from a node | Each step names the type, direction and optional target node criteria. |
| `find-subgraph` | `patterns` | `true` | Extract the neighborhood around a node as nodes + relationships | Capped by `maxDepth` (max 4) and `maxNodes` (max 200). |
| `list-gds-procedures`           | `gds`      | `true`   | List GDS procedures available in the Neo4j instance                  | Disabled automatically if GDS is not installed.                                                                                             |
| `give-feedback`                 | `feedback` | `true`   | Submit free-text feedback about the MCP server itself                | For feedback on the server (tools, behaviour, docs), not on Cypher/database issues. Limited to 300 characters. See [Feedback](#feedback). |

### Selecting which tools are exposed

Every tool belongs to exactly one category (`cypher`, `gds`, `feedback`, `search`, `graph`, `traversal`, or `patterns`, per the table above) and carries a label — its MCP title annotation (e.g. "Read Cypher"), shown to clients that display a friendly tool name.

Tool selection can be narrowed in two ways, which combine with the existing `NEO4J_READ_ONLY`/GDS-availability/search-version/Cypher-25 filtering (a selection can only narrow the set further, never re-enable a tool those filters already excluded):

**Statically, at startup**, via `NEO4J_MCP_ENABLED_TOOLS` and/or `NEO4J_MCP_ENABLED_TOOL_CATEGORIES` (comma-separated; a tool is kept if it matches either list — see [Configuration Options](CONFIGURATION.md#configuration-options)):

```bash
# Only expose the two Cypher read tools:
export NEO4J_MCP_ENABLED_TOOLS="read-cypher,get-schema"

# Only expose the cypher category (equivalent to the above plus write-cypher):
export NEO4J_MCP_ENABLED_TOOL_CATEGORIES="cypher"
```

**Per-request, in HTTP mode**, via the `X-MCP-Tools` and `X-MCP-Tool-Categories` headers (names configurable via `NEO4J_MCP_HTTP_TOOLS_HEADER_NAME` / `NEO4J_MCP_HTTP_TOOL_CATEGORIES_HEADER_NAME`). A request that omits both headers sees the full statically-enabled tool set as usual; a request that sets either header sees only the matching tools for that single request, and calling an excluded tool fails the same way calling a nonexistent one would:

```bash
curl -X POST https://your-server/mcp \
  -H "Authorization: Basic <credentials>" \
  -H "X-MCP-Tool-Categories: gds" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

### Read-only mode flag

Enable read-only mode by setting `NEO4J_READ_ONLY=true` (accepted: `true` / `false`; default: `false`).

You can also use the CLI flag:

```bash
neo4j-mcp-canary \
  --neo4j-uri "bolt://localhost:7687" \
  --neo4j-username "neo4j" \
  --neo4j-password "password" \
  --neo4j-read-only true
```

When enabled, write tools (e.g. `write-cypher`) are not exposed to clients.

### Query classification

`read-cypher` prepends `EXPLAIN` to the caller's query to classify it as read or write before executing. Consequences:

- **Write operations** (`CREATE`, `MERGE`, `DELETE`, `SET`, `REMOVE`, ...) — rejected with a message directing the caller to `write-cypher`.
- **Schema/DDL operations** (`CREATE INDEX`, `DROP CONSTRAINT`, ...) — rejected, same message.
- **Admin commands** (`SHOW USERS`, `SHOW DATABASES`, ...) — rejected, same message.
- **`EXPLAIN` prefix** — rejected with a message pointing at `explain-cypher` for the query plan, or `profile-cypher` for a profiled plan with runtime statistics.
- **`PROFILE` prefix** — rejected with a message pointing at `profile-cypher`, which executes the query and returns both the results and a profiled plan. `write-cypher` also rejects an `EXPLAIN`/`PROFILE` prefix, for the same reason — see [Query planning and profiling](#query-planning-and-profiling).
- **Read-only `SHOW` commands** (`SHOW INDEXES`, `SHOW CONSTRAINTS`, `SHOW PROCEDURES`, `SHOW FUNCTIONS`) — allowed.

If the wrapped query produces a syntax error, the server strips the internal `EXPLAIN ` prefix from the error text, column offset, and caret alignment before returning — so the error reads as if the caller's original query had been submitted directly.

### Query planning and profiling

`explain-cypher` and `profile-cypher` cover the query-tuning workflow `read-cypher`/`write-cypher` deliberately don't handle: `explain-cypher` returns the planner's plan tree for any statement — read or write — without executing it, since `EXPLAIN` never runs the query. `profile-cypher` executes the statement and returns both the results and a profiled plan with per-operator runtime statistics (`dbHits`, `rows`, `time`, page cache hit ratio). Neither tool accepts a query already prefixed with `EXPLAIN`/`PROFILE` — each adds its own prefix internally and rejects a caller-supplied one with a message pointing at the other tool if that's what was actually wanted.

### Schema management tools

`list-constraints-and-indexes`, `create-constraint`, `drop-constraint`, `create-index`, and `drop-index` manage constraints and indexes via structured fields only — none of them accept or return raw Cypher. `create-constraint` supports `UNIQUENESS`, `KEY`, and `PROPERTY_EXISTENCE` constraints (`KEY`/`PROPERTY_EXISTENCE` require Enterprise Edition; Community Edition rejects them at creation time — retrying won't help). `create-index` supports `RANGE`, `TEXT`, `POINT`, and `LOOKUP` indexes; vector and fulltext indexes are created via the `search` category's `create-vector-index`/`create-fulltext-index` instead. `drop-index` works for any index type, including vector and fulltext ones. Every `create-*` tool always includes `IF NOT EXISTS`/`IF EXISTS` in the generated statement, so retrying with the same arguments is safe; when `name` is omitted, a generated name is returned in the response for later use with the matching `drop-*` tool.

### Vector and full-text search tools

The `search` category — `vector-search`, `fulltext-search`, `create-vector-index`, `create-fulltext-index`, `set-vector-property`, `check-embedding-dimensions` — surfaces Cypher 25's `SEARCH` clause through structured fields only; no tool in this category accepts or returns raw Cypher. `vector-search`/`fulltext-search` auto-detect the target node label or relationship type from the index itself, so the caller only needs the index name. `vector-search`'s `filters` only work on properties registered as filterable at index-creation time via `create-vector-index`'s `filterableProperties` — filtering on any other property is a hard Neo4j limitation, not a tool restriction. `set-vector-property` takes either a caller-supplied embedding (`vector`) or raw `text` to embed — the latter only works when the connected Neo4j instance has an embedding provider configured, via `NEO4J_MCP_EMBEDDING_PROVIDER`/`NEO4J_MCP_EMBEDDING_CONFIGURATION` in single-instance mode (STDIO or single-instance HTTP) or via each entry's own `embedding` block in multi-instance HTTP mode (see [Multi-Instance HTTP Mode](MULTI_INSTANCE.md#embedding-provider-optional) for the full provider/required-key table, which applies to both). Who actually generates it depends on the provider: `openai` is generated by this MCP server itself via a direct HTTP call (its `baseUrl` config key can redirect this to a local OpenAI-compatible server like LM Studio or Ollama, with no Neo4j-side involvement at all), while `azure-openai`/`vertexai`/`bedrock-titan` are generated by Neo4j's own GenAI plugin (`ai.text.embed`) instead, reusing the auth schemes it already implements. Either way, if a matching vector index already exists, the resulting vector's dimensions are checked against it before writing, and `check-embedding-dimensions` lets a caller validate a provider/model against an index up front without writing anything.

This category requires a server on calendar version >= `2026.09.0` or classic Aura >= `5.27-aura` (native full-text `SEARCH`-clause support shipped in Neo4j's 2026.09 release; vector search alone works from `2026.01`, but the whole category is gated behind the higher floor for consistency). Below that floor, the six tools are automatically excluded from `tools/list` rather than failing at call time — the same way `list-gds-procedures` is excluded when GDS isn't installed.

### Graph operation tools

The `graph`, `traversal` and `patterns` categories let an agent create, read, update, delete and explore graph data **without writing any Cypher**. Every input is a structured field; no tool in these categories accepts or returns raw Cypher. Values are always bound as query parameters, labels/types/property keys are backtick-escaped, and filter operators and enums are checked against a fixed list before anything reaches the database.

- **`graph`** — node and relationship CRUD: `create-node`, `find-nodes`, `get-node`, `update-node`, `delete-node`, `count-nodes`, `create-relationship`, `find-relationships`, `update-relationship`, `delete-relationship`.
- **`traversal`** — navigating connections: `traverse` (reachability, dependencies, hierarchies), `expand-neighbors` (one hop), `find-shortest-path`, `find-all-paths`.
- **`patterns`** — structural questions: `match-pattern`, `find-common-connections`, `find-motif`, `find-relationship-chain`, `find-subgraph`.

How the tools fit together:

- Every node and relationship is returned with an `id` (its `elementId`) that every other tool accepts, so results chain without any query writing. Nodes are selected the same way everywhere: `id`, `labels`, an exact-equality `match` map, and/or `filters` (`{property, operator, value}` with `=`, `<>`, `<`, `>`, `<=`, `>=`, `IN`, `CONTAINS`, `STARTS WITH`, `ENDS WITH`, `IS NULL`, `IS NOT NULL`).
- Results are lean: a property you ask for that a node or relationship doesn't have is omitted rather than returned as `null`.
- Everything is bounded: results have a default and a hard-capped `limit`, variable-length tools have a capped `maxDepth`, and the usual row cap, byte cap and `NEO4J_CYPHER_TIMEOUT` apply. A timeout error tells the caller how to narrow the request.
- Write tools are safe by construction. `update-*` and `delete-*` refuse to run on a label or type alone, change at most `maxAffected` entities (default 1, max 1000) and report `performed: false` with the match count instead of acting when the selection is larger, and accept `dryRun` to preview the effect. `delete-node` will not delete a node that still has relationships unless `detach` is set. All write tools are annotated as such, so they are not registered when `NEO4J_READ_ONLY=true`.
- Tool descriptions say when to use a tool instead of its siblings, and error messages say what was wrong, what is valid, and what to do next.

These tools emit Cypher 25. When the connected server does not support it (calendar-versioned releases before `2025.06`, self-managed classic 5.x servers, or classic Aura before `5.26-aura`), the three categories are excluded from `tools/list` rather than failing at call time — the same way `list-gds-procedures` is excluded when GDS isn't installed.

### Tool design principles

New tools follow these principles. They are also listed in [AGENTS.md](../AGENTS.md) for AI coding agents working in this repository.

1. **Intent** — a tool solves one specific task a user would name. Name it verb-noun in kebab-case, and say in its description when to use it instead of a sibling tool.
2. **Context** — a tool must not confuse or bloat the model. Keep parameter lists short, prefer enums to free text, and say what the tool returns and does not do. Every tool is context every client pays for, so merge overlapping tools instead of adding near-duplicates, and place tools in categories so deployments can switch off what they don't need.
3. **Granularity** — combine the 3–4 atomic operations that always travel together into one high-level tool (resolve the target, check the guard, write, return the result). Combine by *task*, not by piling modes behind a flag.
4. **Efficiency** — return only the fields the LLM needs: ids for chaining, summaries by default, projection options for the rest, and a default and hard-capped `limit`/`maxDepth`.
5. **Safety** — a dangerous tool (delete, overwrite, anything irreversible) must be declared as such: `readOnly: false`, a destructive-hint annotation, and removal under `NEO4J_READ_ONLY`. Keep read and write in separate tools. Require an exact target (never "everything with label X"), cap the blast radius (`maxAffected`) and offer a `dryRun`.
6. **Error handling** — an error must tell the LLM how to fix its mistake: what was wrong, what the valid values are, what to try next, and whether retrying can help at all.
7. **Parameters only** — a tool takes structured fields, never Cypher. Values are bound as parameters, identifiers are escaped, operators and enums are whitelisted.
8. **Bounded** — every tool has hard caps on rows, depth and time so no single call can run away.
9. **Idempotent** — prefer operations that are safe to retry (`MERGE`, `IF NOT EXISTS`, set-to-value), and say in the description when a retry is safe.
10. **Composable** — outputs have a stable shape and carry the ids other tools accept as inputs.
11. **Verified** — the Cypher a tool generates is built by a pure function with unit tests, and every tool that touches the database has an integration test.

### Response format for `read-cypher` / `write-cypher`

Driver types are wrapped in camelCase JSON shapes matching Cypher conventions:

- **Nodes:** `{ "elementId": "...", "labels": [...], "properties": {...} }`
- **Relationships:** `{ "elementId": "...", "startElementId": "...", "endElementId": "...", "type": "...", "properties": {...} }`
- **Paths:** `{ "nodes": [...], "relationships": [...] }`
- **Points:** `{ "x": ..., "y": ..., "srid": ... }` (and `z` for 3D)
- **Date / Time / DateTime / LocalTime / LocalDateTime / Duration:** ISO 8601 strings

Deprecated numeric `id` / `startId` / `endId` identifiers are **not** surfaced — `elementId` / `startElementId` / `endElementId` are the only identifiers returned.

### Feedback

`give-feedback` lets an agent submit free-text feedback about the MCP server itself — positive or negative — as a single `feedback` string argument, capped at 300 characters (enforced both in the advertised tool schema and by the handler, in case a client doesn't validate the schema before sending). It's for feedback on the server's tools, behaviour, or documentation, not for reporting Cypher/database errors.

Feedback is sent as a Mixpanel event alongside the server's other telemetry, so it is only recorded when telemetry is enabled (see [Telemetry](../README.md#telemetry)) — the tool call itself always succeeds either way.
