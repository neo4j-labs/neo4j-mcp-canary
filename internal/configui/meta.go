// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

// Package configui serves a browser UI for building a server configuration.
// The UI is built from config.Fields() plus the presentation metadata in this
// file; every value the user enters stays in the browser.
package configui

// Condition makes a group or field visible only while another field holds
// one of the given values. Field is a config.Field Name.
type Condition struct {
	Field  string   `json:"field"`
	Equals []string `json:"equals"`
}

// Group is one navigable section of the UI.
type Group struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ShowWhen    *Condition `json:"showWhen,omitempty"`
	Advanced    bool       `json:"advanced,omitempty"`
}

// Meta is the presentation metadata for one config.Field.
type Meta struct {
	Group string
	// Type is one of: string, secret, bool, int, enum, path, list, tools, categories.
	Type    string
	Options []string
	// Default is the machine-comparable default; a value equal to it is
	// omitted from generated output. Empty means "no default".
	Default string
	Help    string
	Example string
	// AllowEmpty on an enum offers a "not set" choice.
	AllowEmpty bool
	ShowWhen   *Condition
}

var httpOnly = &Condition{Field: "TransportMode", Equals: []string{"http"}}
var stdioOnly = &Condition{Field: "TransportMode", Equals: []string{"stdio"}}
var tlsOn = &Condition{Field: "HTTPTLSEnabled", Equals: []string{"true"}}

var groups = []Group{
	{ID: "transport", Title: "Transport", Description: "How MCP clients talk to this server."},
	{ID: "connection", Title: "Neo4j connection", Description: "Which database the server connects to."},
	{ID: "tools", Title: "Tools & safety", Description: "Which tools an agent can see, and whether it can write."},
	{ID: "limits", Title: "Query limits", Description: "Guard rails that keep a single tool call from running away."},
	{ID: "output", Title: "Output & logging", Description: "Response format, log detail and telemetry."},
	{ID: "http", Title: "HTTP server", Description: "Where the HTTP server listens and who may call it from a browser.", ShowWhen: httpOnly},
	{ID: "tls", Title: "TLS", Description: "Serve HTTPS directly from this process.", ShowWhen: httpOnly},
	{ID: "httpauth", Title: "HTTP authentication", Description: "Which MCP requests may skip credentials, and which headers carry them.", ShowWhen: httpOnly, Advanced: true},
	{ID: "httpheaders", Title: "Per-request tool selection", Description: "Headers a client can send to narrow the tool list for one request.", ShowWhen: httpOnly, Advanced: true},
	{ID: "embeddings", Title: "Embeddings", Description: "Let set-vector-property turn text into a vector."},
}

var meta = map[string]Meta{
	"TransportMode": {Group: "transport", Type: "enum", Options: []string{"stdio", "http"}, Default: "stdio",
		Help: "How MCP clients connect. stdio runs the server as a child process of one client (Claude Desktop, VS Code) using the credentials in this configuration. http runs a shared server where each request supplies its own credentials."},
	"URI": {Group: "connection", Type: "string", Example: "neo4j+s://xxxx.databases.neo4j.io",
		Help: "Bolt or neo4j URI of the database. Use neo4j+s:// or bolt+s:// for TLS-encrypted connections such as Aura."},
	"Username": {Group: "connection", Type: "string", Example: "neo4j", ShowWhen: stdioOnly,
		Help: "Database user. Required for stdio. Not shown in http mode, where each request supplies its own credentials."},
	"Password": {Group: "connection", Type: "secret", ShowWhen: stdioOnly,
		Help: "Database password. Required for stdio. Prefer an environment variable or secret store over a config file you commit."},
	"Database": {Group: "connection", Type: "string", Default: "neo4j",
		Help: "Database to run queries against. Leave as neo4j unless you use a multi-database server."},

	"ReadOnly": {Group: "tools", Type: "bool", Default: "false",
		Help: "Removes every tool that can change data, including write-cypher. Recommended whenever the agent only needs to answer questions."},
	"EnabledTools": {Group: "tools", Type: "tools",
		Help: "Expose only these tools. Leave empty to expose every tool. Read-only mode and category selection still apply on top."},
	"EnabledToolCategories": {Group: "tools", Type: "categories",
		Help: "Expose only the tools in these categories. Leave empty for all categories. Graph, traversal and patterns tools take no Cypher and need Cypher 25 support."},

	"SchemaSampleSize": {Group: "limits", Type: "int", Default: "1000",
		Help: "How many nodes per label APOC samples when get-schema infers the schema. Lower is faster on big graphs but may miss rare properties."},
	"CypherMaxRows": {Group: "limits", Type: "int", Default: "1000",
		Help: "Most rows read-cypher and write-cypher return per call. Extra rows are dropped and the agent is told to add a LIMIT. 0 turns the cap off."},
	"CypherMaxBytes": {Group: "limits", Type: "int", Default: "900000",
		Help: "Most bytes a call may return. Protects clients that fail on large tool results. The agent is told to project fewer properties. 0 turns the cap off."},
	"CypherTimeoutSeconds": {Group: "limits", Type: "int", Default: "30",
		Help: "Seconds a Cypher call may run before it is cancelled. 0 turns the timeout off."},
	"CypherMaxEstimatedRows": {Group: "limits", Type: "int", Default: "1000000",
		Help: "read-cypher asks the planner for an estimate first and refuses queries estimated above this many rows. Catches unbounded MATCH queries before they run. 0 turns the guard off."},

	"OutputFormat": {Group: "output", Type: "enum", Options: []string{"json", "toon", "markdown"}, Default: "json",
		Help: "How tool results are written for the model. toon uses the fewest tokens; markdown tables can be more accurate on tabular data; json is the most widely understood."},
	"LogLevel": {Group: "output", Type: "enum", Options: []string{"debug", "info", "notice", "warning", "error", "critical", "alert", "emergency"}, Default: "info",
		Help: "Minimum severity written to the log. Use debug when diagnosing a problem."},
	"LogFormat": {Group: "output", Type: "enum", Options: []string{"text", "json"}, Default: "text",
		Help: "text is easier to read in a terminal; json suits log aggregators."},
	"Telemetry": {Group: "output", Type: "bool", Default: "true",
		Help: "Send anonymous usage statistics to Neo4j. Turn off to send nothing."},

	"HTTPHost": {Group: "http", Type: "string", Default: "127.0.0.1",
		Help: "Interface to listen on. 127.0.0.1 accepts only local connections; use 0.0.0.0 to accept connections from other machines, and put authentication or TLS in front."},
	"HTTPPort": {Group: "http", Type: "int", Example: "8080",
		Help: "Port to listen on. Defaults to 443 with TLS and 80 without, which usually need elevated privileges; 8080 is a common alternative."},
	"HTTPAllowedOrigins": {Group: "http", Type: "list", Example: "https://app.example.com",
		Help: "Browser origins allowed to call the server (CORS), comma separated. * allows any origin. Leave empty if no browser app calls the server."},
	"ConfigUIEnabled": {Group: "http", Type: "bool", Default: "false",
		Help: "Serve this configuration page at /config-ui. Only allowed when the host is a loopback address (127.0.0.1 or localhost), because the page is unauthenticated and shows your custom tools. From another machine use an SSH tunnel."},

	"HTTPTLSEnabled": {Group: "tls", Type: "bool", Default: "false",
		Help: "Serve HTTPS directly. Skip this if a reverse proxy or load balancer already terminates TLS."},
	"HTTPTLSCertFile": {Group: "tls", Type: "path", Example: "/etc/neo4j-mcp/tls/server.crt", ShowWhen: tlsOn,
		Help: "Path to the PEM certificate file, readable by the server process. Required when TLS is on."},
	"HTTPTLSKeyFile": {Group: "tls", Type: "path", Example: "/etc/neo4j-mcp/tls/server.key", ShowWhen: tlsOn,
		Help: "Path to the PEM private key file. Required when TLS is on."},

	"AuthHeaderName": {Group: "httpauth", Type: "string", Default: "Authorization",
		Help: "Header the server reads Basic Auth credentials from. Change it only if a gateway in front already uses Authorization."},
	"HTTPAPIKeyHeaderName": {Group: "httpauth", Type: "string", Default: "X-Neo4j-MCP-Api-Key",
		Help: "Header a client sends a static API key in, for multi-instance entries with auth.type=basic."},
	"AllowUnauthenticatedPing": {Group: "httpauth", Type: "bool", Default: "true",
		Help: "Let health checks call ping without credentials. Keep on if a load balancer probes the server."},
	"AllowUnauthenticatedToolsList": {Group: "httpauth", Type: "bool", Default: "true",
		Help: "Let anyone list the available tools without credentials. Turn off to hide the tool list from unauthenticated callers."},
	"AllowUnauthenticatedInitialize": {Group: "httpauth", Type: "bool", Default: "true",
		Help: "Let clients complete the MCP initialize handshake without credentials. Most clients expect this to work before they ask for a login."},
	"AllowUnauthenticatedNotificationsInitialize": {Group: "httpauth", Type: "bool", Default: "true",
		Help: "Let clients send the post-initialize notification without credentials. Keep it in step with the initialize setting."},

	"HTTPToolsHeaderName": {Group: "httpheaders", Type: "string", Default: "X-MCP-Tools",
		Help: "Header a client uses to name the tools it wants for one request. It can only narrow the list the server already exposes."},
	"HTTPToolCategoriesHeaderName": {Group: "httpheaders", Type: "string", Default: "X-MCP-Tool-Categories",
		Help: "Header a client uses to pick tool categories for one request. It can only narrow the list the server already exposes."},

	"EmbeddingProvider": {Group: "embeddings", Type: "enum", Options: []string{"openai", "azure-openai", "vertexai", "bedrock-titan"}, AllowEmpty: true,
		Help: "Provider used to embed text for set-vector-property and check-embedding-dimensions. Leave unset to disable both. openai is called directly by this server; the others run through Neo4j's GenAI plugin."},
	"EmbeddingConfiguration": {Group: "embeddings", Type: "secret", Example: "token=sk-xxx,model=text-embedding-3-small",
		ShowWhen: &Condition{Field: "EmbeddingProvider", Equals: []string{"openai", "azure-openai", "vertexai", "bedrock-titan"}},
		Help:     "Comma-separated key=value settings for the provider. Required keys differ per provider (see docs/MULTI_INSTANCE.md). Usually contains an API token."},
}
