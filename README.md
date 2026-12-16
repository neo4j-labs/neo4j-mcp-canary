<!-- mcp-name: io.github.neo4j-labs/neo4j-mcp-canary -->

# Neo4j MCP Canary — _The canary goes first so the rest of us know what's coming_

Neo4j MCP Canary is a fast-moving, experimental release of the Neo4j MCP server for customers who want to explore emerging capabilities before they are considered for the official server.

Built on the source of the official Model Context Protocol (MCP) server for Neo4j, this variant is here for exploring potential new capabilities with experimentation.

As it is a labs project, be aware that:

- It is not supported
- It may contain breaking changes between its own releases and with the official Neo4j MCP server
- It should be tested before using

> Do not assume the canary will work for your situation. Test first.

## What it does

The server lets an MCP client (an AI assistant, an IDE, an agent) work with a Neo4j database through a set of tools, over **STDIO** for desktop clients or **HTTP** for web and multi-tenant use. The tools fall into seven categories:

| Category | What it is for |
| --- | --- |
| `cypher` | Read the schema, run read or write Cypher, explain and profile queries, manage constraints and indexes |
| `search` | Vector and full-text search, and the indexes and embeddings behind them |
| `graph` | Create, find, update and delete nodes and relationships without writing Cypher |
| `traversal` | Walk and explore connections: reachability, neighbours, shortest and all paths |
| `patterns` | Ask structural questions: pattern matches, common connections, motifs, subgraphs |
| `gds` | List the Graph Data Science procedures available |
| `feedback` | Send feedback about the server itself |

Beyond the built-in tools you can define your own Cypher-backed tools in a config file. Queries are bounded by default (row, byte, time and planner-estimate limits), and a read-only mode removes every tool that writes.

## Prerequisites

- A running Neo4j database instance; options include [Aura](https://neo4j.com/product/auradb/), [Neo4j Desktop](https://neo4j.com/download/), or [self-managed](https://neo4j.com/deployment-center/#gdb-tab).
- APOC plugin installed in the Neo4j instance (required — `get-schema` uses `apoc.meta.schema`).
- Any MCP-compatible client (e.g. [VSCode](https://code.visualstudio.com/) with [MCP support](https://code.visualstudio.com/docs/copilot/customization/mcp-servers)).

> **⚠️ Known Issue**: Neo4j **5.26.18** has a bug in APOC that causes the `get-schema` tool to fail. This is fixed in **5.26.19** and above. If you're on 5.26.18, please upgrade. See [#136](https://github.com/neo4j-labs/neo4j-mcp-canary/issues/136) for details.

## Quick start

**1. Install the binary.** Download the archive for your OS and architecture from the [releases page](https://github.com/neo4j-labs/neo4j-mcp-canary/releases), extract it and put `neo4j-mcp-canary` on your `PATH`:

```bash
chmod +x neo4j-mcp-canary
sudo mv neo4j-mcp-canary /usr/local/bin/
neo4j-mcp-canary -v        # prints the installed version
```

On a Mac you may be warned the first time you run it; approve it in **System Settings → Privacy & Security**. Windows, building from source and cross-compiling are covered in [Installation and building](docs/INSTALL.md).

**2. Point your MCP client at it.** For a desktop client, add the server to its configuration. For VSCode, in `mcp.json`:

```json
{
  "servers": {
    "neo4j": {
      "type": "stdio",
      "command": "neo4j-mcp-canary",
      "env": {
        "NEO4J_URI": "bolt://localhost:7687",
        "NEO4J_USERNAME": "neo4j",
        "NEO4J_PASSWORD": "password",
        "NEO4J_READ_ONLY": "true"
      }
    }
  }
}
```

`NEO4J_READ_ONLY=true` keeps the write tools out while you explore. Claude Desktop, HTTP mode and other clients are in the [Client Setup Guide](docs/CLIENT_SETUP.md).

**3. Try it.** Restart the client and ask something like _"What does my Neo4j database contain? List the node labels, relationship types and property keys."_ More prompts are in [Usage guidance](docs/USAGE_GUIDANCE.md#example-natural-language-prompts).

**Check your configuration** at any time, without starting the server:

```bash
neo4j-mcp-canary --validate-config      # uses your usual flags, environment variables and --config-file
```

It reports every problem it finds in one pass.

### Build the configuration in a browser

If the number of options is hard to take in, let the server help. With no database connection at all, this starts a page that groups every setting, explains each on hover, flags invalid combinations, and exports a config file, environment variables, command-line flags or an MCP client entry:

```bash
NEO4J_MCP_HTTP_CONFIG_UI=true neo4j-mcp-canary
# then open http://127.0.0.1:8080/config-ui/ (the log prints the address)
```

It is off by default and only runs on a loopback address. See the [Configuration web UI guide](docs/CONFIG_UI.md).

## Where to go next

| I want to… | Read |
| --- | --- |
| Install, build from source or cross-compile | [Installation and building](docs/INSTALL.md) |
| Connect VSCode, Claude Desktop or another client | [Client Setup Guide](docs/CLIENT_SETUP.md) |
| Build a configuration in a browser | [Configuration web UI](docs/CONFIG_UI.md) |
| Look up an environment variable, CLI flag or config-file key | [Configuration reference](docs/CONFIGURATION.md) |
| Run over HTTP with per-request authentication, Bearer tokens or TLS | [HTTP mode](docs/HTTP_MODE.md) and [TLS setup](docs/TLS_SETUP.md) |
| Serve several Neo4j databases from one server | [Multi-instance HTTP mode](docs/MULTI_INSTANCE.md) |
| See every tool, choose which are exposed, or run read-only | [Tools reference](docs/TOOLS.md) |
| Add my own Cypher-backed tools | [Custom tools](docs/CUSTOM_TOOLS.md) |
| Understand the row, byte, time and planner limits | [Cypher execution safeguards](docs/CYPHER_SAFEGUARDS.md) |
| Get better results from an LLM, and stay safe | [Usage guidance](docs/USAGE_GUIDANCE.md) |
| Package the server as an MCPB bundle | [Building an MCPB](docs/BUILD_MCPB.md) |

Two things worth knowing early: the server verifies your connection, credentials and APOC at startup in STDIO mode and disables tools whose dependencies are missing (such as GDS or Cypher 25) instead of failing — see [Startup checks](docs/CONFIGURATION.md#startup-checks--adaptive-operation); and configuration comes from CLI flags, environment variables or a config file, in that order of precedence — see the [Configuration reference](docs/CONFIGURATION.md).

## Getting help

- Check [Troubleshooting](docs/CLIENT_SETUP.md#troubleshooting-authentication) for authentication problems.
- Open a [GitHub issue](https://github.com/neo4j-labs/neo4j-mcp-canary/issues) with reproduction details (omit sensitive data). The `give-feedback` tool also lets an agent send feedback about the server; see [Telemetry](#telemetry).
- Report security issues as set out in [SECURITY.md](SECURITY.md).

## Telemetry

By default, `neo4j-mcp-canary` collects anonymous usage data to help improve the product. This includes information such as the tools being used, the operating system, and CPU architecture. No personal or sensitive information is collected.

Details:

- **What:** the server version, transport mode and whether TLS is on, the operating system and architecture, which tools are called and whether each call succeeded (custom tools report only their name and outcome), and, in STDIO mode, the connected Neo4j's version, edition and Cypher versions. In HTTP mode the Neo4j details are reported as `unknown-http-mode`, because per-request credentials prevent the server from looking. The exact fields are in [`internal/analytics`](internal/analytics).
- **Where:** events are sent to Mixpanel.
- **Feedback:** the `give-feedback` tool sends its text through the same channel, so it is only recorded when telemetry is on.
- **Never in development builds:** a binary built without a version stamp (`Version` is `development`) never sends telemetry, whatever the setting.
- **Not sent in configuration UI-only mode,** which has no MCP traffic.

To disable telemetry, set `NEO4J_TELEMETRY=false` (accepted: `true` / `false`; default: `true`). You can also use the `--neo4j-telemetry` CLI flag. The server logs whether telemetry is enabled or disabled each time it starts.

## Documentation

| Guide | Covers |
| --- | --- |
| [Installation and building](docs/INSTALL.md) | Binary install, building from source, cross-compiling, version stamping |
| [Client Setup Guide](docs/CLIENT_SETUP.md) | VSCode, Claude Desktop and other clients, STDIO and HTTP, authentication troubleshooting |
| [Configuration web UI](docs/CONFIG_UI.md) | Building a configuration in the browser, what it sends, security |
| [Configuration reference](docs/CONFIGURATION.md) | Startup checks, every environment variable, CLI flags, config file, output formats, Query API, logging |
| [HTTP mode](docs/HTTP_MODE.md) | Transport modes, unauthenticated requests, TLS settings, Bearer and Basic authentication |
| [TLS setup](docs/TLS_SETUP.md) | Certificates and TLS testing |
| [Multi-instance HTTP mode](docs/MULTI_INSTANCE.md) | One server fronting several Neo4j databases |
| [Tools reference](docs/TOOLS.md) | Every tool, tool selection, read-only mode, design principles |
| [Custom tools](docs/CUSTOM_TOOLS.md) | Defining your own Cypher-backed tools |
| [Cypher execution safeguards](docs/CYPHER_SAFEGUARDS.md) | Row, byte, timeout and planner-estimate limits |
| [Usage guidance](docs/USAGE_GUIDANCE.md) | Getting good results, example prompts, security tips |
| [Building an MCPB](docs/BUILD_MCPB.md) | Packaging as an MCP bundle |
| [Contributing](CONTRIBUTING.md) | Workflow, development environment, mocks and testing |
| [AGENTS.md](AGENTS.md) | Conventions for AI coding agents working in this repository |
| [Releasing](RELEASING.md) | How releases are made |
| [Changelog](CHANGELOG.md) | What changed in each release |

Releases: [Canary MCP releases](https://github.com/neo4j-labs/neo4j-mcp-canary/releases)
