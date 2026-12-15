// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package config

import (
	"crypto/tls"
	"fmt"
	"net"
	"slices"
	"strings"
)

type TransportMode string

const (
	// DefaultSchemaSampleSize is the default value forwarded to apoc.meta.schema's
	// `sample` parameter, capping how many nodes per label APOC examines when
	// inferring the schema.
	DefaultSchemaSampleSize int32 = 1000
	// DefaultCypherMaxRows is the default per-call row cap applied by the streaming
	// read-cypher and write-cypher execution paths. It exists to protect the MCP client
	// from unbounded result sets — an agent that omits a LIMIT on a multi-million-row
	// table would otherwise hang for minutes while the driver buffers and serialises
	// the full payload. When the cap fires, the response includes a truncated=true flag
	// and a hint telling the caller to add a LIMIT. A value of 0 disables the cap.
	DefaultCypherMaxRows int32 = 1000
	// DefaultCypherMaxBytes is the default per-call byte cap applied alongside
	// DefaultCypherMaxRows. It complements the row cap: an agent asking for 1000
	// wide nodes (for example full Company records with 19 properties each) can
	// easily produce a response well over 1 MB, which then fails at the MCP
	// transport layer with an opaque "tool result too large" error — wasting the
	// work and giving the agent no structured signal. The byte cap causes the
	// streaming loop to stop at a size the transport can carry and surfaces a
	// truncation envelope with a hint that steers the agent toward a narrower
	// projection (for example RETURN c.name, c.companyNumber) rather than a
	// smaller LIMIT, because for wide nodes it's the per-row width that's the
	// real problem, not the row count.
	//
	// 900_000 bytes (~900 KB) leaves headroom under the observed 1 MB transport
	// ceiling. A value of 0 disables the cap.
	//
	// This is the combined per-call budget for read-cypher/write-cypher: since
	// both tools now attach the canonical JSON as structuredContent alongside
	// the text block (see mcpsdk.NewToolResultTextAndStructured), the same
	// payload goes out twice. server.buildToolDependencies halves this value
	// before it reaches the streaming truncation logic, so text+structured
	// together still respect the ~900 KB/1 MB intent rather than doubling it.
	DefaultCypherMaxBytes int32 = 900_000
	// DefaultCypherTimeoutSeconds is the default context timeout (in seconds) for
	// read-cypher and write-cypher execution. Chosen to match DefaultSchemaTimeoutSeconds
	// so that a caller waiting on any single Cypher tool call sees consistent behaviour.
	// A value of 0 disables the timeout.
	DefaultCypherTimeoutSeconds int32 = 30
	// DefaultCypherMaxEstimatedRows is the default threshold for the EXPLAIN-time
	// estimate guard applied by read-cypher. Before executing a query, the handler
	// reads the planner's EstimatedRows at the root of the EXPLAIN plan; if it
	// exceeds this threshold, the query is refused with a hint telling the caller
	// to add a LIMIT.
	//
	// This sits above the row cap and context timeout as a third layer of defence:
	// the row cap reacts after rows start flowing, the timeout reacts after time
	// passes, and this guard reacts before the query even starts running — based
	// on what the planner already knows about the shape of the work.
	//
	// 1,000,000 is chosen as a clear "truly unbounded territory" line rather than
	// a tight match to DefaultCypherMaxRows: the planner already folds LIMIT
	// clauses into the root EstimatedRows, so a legitimate MATCH ... LIMIT 100
	// query has a root estimate around 100 and passes cleanly. A bare MATCH on a
	// multi-million-row label on the other hand estimates into the millions and is
	// exactly the shape this guard is trying to catch. A value of 0 disables the guard.
	DefaultCypherMaxEstimatedRows int32         = 1000000
	TransportModeStdio            TransportMode = "stdio"
	TransportModeHTTP             TransportMode = "http"
	DeprecatedVariableMessage     string        = "Warning: deprecated environment variable \"%s\". Please use: \"%s\" instead\n"
)

// ValidTransportModes defines the allowed transport mode values
var ValidTransportModes = []TransportMode{TransportModeStdio, TransportModeHTTP}

// OutputFormat identifies the wire format tool responses are rendered in
// before being sent back to the LLM client.
type OutputFormat string

const (
	// OutputFormatJSON renders tool responses as JSON (the default,
	// unchanged behaviour).
	OutputFormatJSON OutputFormat = "json"
	// OutputFormatTOON renders tool responses as TOON (Token-Oriented Object
	// Notation), a compact format that cuts token usage versus JSON —
	// particularly for the tabular row shapes read-cypher/write-cypher and
	// list-gds-procedures return — at the cost of being less familiar to
	// generic JSON tooling.
	OutputFormatTOON OutputFormat = "toon"
	// OutputFormatMarkdown renders tool responses as Markdown (a table for a
	// uniform array of flat records, nested bullets otherwise) — a
	// complementary option to TOON, not a strict upgrade over it: independent
	// benchmarks on tabular data found Markdown tables scoring higher
	// *accuracy* than TOON despite using more tokens. Prefer it when result
	// accuracy matters more than token count.
	OutputFormatMarkdown OutputFormat = "markdown"
)

// ValidOutputFormats defines the allowed output format values.
var ValidOutputFormats = []OutputFormat{OutputFormatJSON, OutputFormatTOON, OutputFormatMarkdown}

// Config holds the application configuration
type Config struct {
	URI                                         string
	Username                                    string
	Password                                    string // #nosec G117
	Database                                    string
	ReadOnly                                    bool   // If true, disables write tools
	EnabledTools                                string // Comma-separated list of tool names to enable; empty means no restriction
	EnabledToolCategories                       string // Comma-separated list of tool categories to enable; empty means no restriction
	Telemetry                                   bool   // If false, disables telemetry
	LogLevel                                    string
	LogFormat                                   string
	OutputFormat                                OutputFormat // Tool response format sent to the LLM client: "json" (default) or "toon"
	SchemaSampleSize                            int32
	CypherMaxRows                               int32         // Per-call row cap applied by read-cypher and write-cypher; 0 disables the cap
	CypherMaxBytes                              int32         // Combined per-call byte budget for text+structured output alongside CypherMaxRows; 0 disables the cap
	CypherTimeoutSeconds                        int32         // Context timeout in seconds for read-cypher and write-cypher execution; 0 disables the timeout
	CypherMaxEstimatedRows                      int32         // EXPLAIN-time estimate threshold above which read-cypher refuses the query; 0 disables the guard
	TransportMode                               TransportMode // MCP Transport mode (e.g., "stdio", "http")
	HTTPPort                                    string        // HTTP server port (default: "443" with TLS, "80" without TLS, "8080" for the UI-only mode)
	HTTPHost                                    string        // HTTP server host (default: "127.0.0.1")
	HTTPAllowedOrigins                          string        // Comma-separated list of allowed CORS origins (optional, "*" for all)
	HTTPTLSEnabled                              bool          // If true, enables TLS/HTTPS for HTTP server (default: false)
	HTTPTLSCertFile                             string        // Path to TLS certificate file (required if HTTPTLSEnabled is true)
	HTTPTLSKeyFile                              string        // Path to TLS private key file (required if HTTPTLSEnabled is true)
	AuthHeaderName                              string        // HTTP header name to read auth credentials from (default: "Authorization")
	HTTPToolsHeaderName                         string        // HTTP header name a client uses to select tools by name for a single request (default: "X-MCP-Tools")
	HTTPToolCategoriesHeaderName                string        // HTTP header name a client uses to select tools by category for a single request (default: "X-MCP-Tool-Categories")
	AllowUnauthenticatedPing                    bool          // If true, allows unauthenticated ping health checks in HTTP mode
	AllowUnauthenticatedToolsList               bool          // If true, allows unauthenticated tools list in HTTP mode
	AllowUnauthenticatedInitialize              bool          // If true, allows unauthenticated initialize in HTTP mode
	AllowUnauthenticatedNotificationsInitialize bool          // If true, allows unauthenticated initialize notifications in HTTP mode
	HTTPAPIKeyHeaderName                        string        // HTTP header name a client presents a static API key in, for neo4j_instances entries with auth.type=basic (default: "X-Neo4j-MCP-Api-Key")

	// ConfigUIEnabled serves the configuration web UI at /config-ui in HTTP
	// mode. Off by default: the UI holds no secrets server-side, but an
	// operator should opt in to exposing an extra endpoint.
	ConfigUIEnabled bool

	// Instances configures multi-instance HTTP mode: each entry names a
	// Neo4j instance and its own connection/auth details, and a client
	// selects one by its Name via the request path ("/<name>/mcp" — see
	// internal/server). Deliberately has no Fields()/schema.go entry: a
	// list of objects can't be expressed as a flat CLI flag or env var, and
	// this must be configurable only via the config file (see
	// TestFields_MatchConfigStruct's exclusion list and
	// internal/config/instances.go). Mutually exclusive with URI/Username/
	// Password and only valid in HTTP transport mode — see Validate.
	Instances []NeoInstance

	// CustomTools are operator-defined Cypher tools from the config file's
	// custom_tools key. File-only for the same reason as Instances — see
	// internal/config/custom_tools.go.
	CustomTools []CustomTool

	// EmbeddingProvider/EmbeddingConfiguration configure a GenAI embedding
	// provider for single-instance mode (STDIO or single-instance HTTP) —
	// the top-level equivalent of a multi-instance NeoInstance's Embedding
	// field, letting set-vector-property's `text` field and
	// check-embedding-dimensions work outside multi-instance HTTP too. See
	// EmbeddingConfig. Mutually exclusive with Instances — see Validate.
	EmbeddingProvider string
	// EmbeddingConfiguration holds provider-specific settings as
	// comma-separated key=value pairs, e.g.
	// "token=sk-xxx,model=text-embedding-3-small" — mirroring the
	// EnabledTools/HTTPAllowedOrigins comma-list convention rather than
	// introducing JSON parsing as a new pattern. See parseEmbeddingConfiguration.
	EmbeddingConfiguration string
}

// parseEmbeddingConfiguration splits a comma-separated key=value list (see
// Config.EmbeddingConfiguration) into a map. Splits each pair on the FIRST
// "=" only, so a value itself containing "=" (e.g. base64 padding) is still
// handled correctly; empty input yields an empty (non-nil) map. Errors on
// any entry without an "=".
func parseEmbeddingConfiguration(raw string) (map[string]string, error) {
	out := map[string]string{}
	if raw == "" {
		return out, nil
	}
	for _, pair := range strings.Split(raw, ",") {
		k, v, ok := strings.Cut(pair, "=")
		if !ok {
			return nil, fmt.Errorf("invalid embedding configuration entry %q: expected key=value", pair)
		}
		out[strings.TrimSpace(k)] = v
	}
	return out, nil
}

// EmbeddingConfig builds this Config's top-level EmbeddingConfig from
// EmbeddingProvider/EmbeddingConfiguration, reusing the exact validation
// (validateEmbeddingConfig, internal/config/instances.go) the
// instance-level feature already uses, so provider/required-key rules
// never drift between the two paths. Returns (nil, nil) when
// EmbeddingProvider is unset — no provider configured is not an error.
func (c *Config) EmbeddingConfig() (*EmbeddingConfig, error) {
	if c.EmbeddingProvider == "" {
		return nil, nil
	}
	configuration, err := parseEmbeddingConfiguration(c.EmbeddingConfiguration)
	if err != nil {
		return nil, err
	}
	embConf := EmbeddingConfig{Provider: EmbeddingProvider(c.EmbeddingProvider), Configuration: configuration}
	if err := validateEmbeddingConfig(embConf); err != nil {
		return nil, err
	}
	return &embConf, nil
}

// Validate validates the configuration and returns the first problem found,
// or nil if the configuration is valid. See ValidateAll for every problem.
func (c *Config) Validate() error {
	if errs := c.ValidateAll(); len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// ConfigUIOnly reports whether the server runs only the configuration UI:
// it is enabled over HTTP and no Neo4j connection is configured, so there is
// nothing for MCP tools to talk to. It is how a user starts the configurator
// with just NEO4J_MCP_HTTP_CONFIG_UI=true.
func (c *Config) ConfigUIOnly() bool {
	return c.ConfigUIEnabled && c.TransportMode == TransportModeHTTP && c.URI == "" && len(c.Instances) == 0
}

// ValidateAll validates the configuration and returns every problem found,
// in the order Validate would report them. An invalid transport mode
// returns immediately, since the remaining checks depend on it.
func (c *Config) ValidateAll() []error {
	if c == nil {
		return []error{fmt.Errorf("configuration is required but was nil")}
	}

	// Default to stdio if not provided (maintains backward compatibility with tests constructing Config directly)
	if c.TransportMode == "" {
		c.TransportMode = TransportModeStdio
		if c.ConfigUIEnabled {
			c.TransportMode = TransportModeHTTP
		}
	}

	// Validate transport mode
	if !slices.Contains(ValidTransportModes, c.TransportMode) {
		return []error{fmt.Errorf("invalid transport mode '%s', must be one of %v", c.TransportMode, ValidTransportModes)}
	}

	var errs []error
	add := func(err error) { errs = append(errs, err) }

	errs = append(errs, unjoin(ValidateCustomTools(c.CustomTools))...)

	if len(c.Instances) > 0 {
		// Multi-instance mode replaces the single URI/Username/Password
		// target entirely — each instance carries its own connection
		// details (see internal/config/instances.go) — and only makes
		// sense for stateless per-request HTTP calls, not a single
		// long-lived STDIO connection.
		if c.TransportMode != TransportModeHTTP {
			add(fmt.Errorf("neo4j_instances is only supported when the transport mode is 'http'"))
		}
		if c.URI != "" || c.Username != "" || c.Password != "" {
			add(fmt.Errorf("neo4j_instances cannot be combined with neo4j_uri/neo4j_username/neo4j_password; configure connection details per instance instead"))
		}
		if err := ValidateInstances(c.Instances); err != nil {
			add(err)
		}
		if c.EmbeddingProvider != "" || c.EmbeddingConfiguration != "" {
			add(fmt.Errorf("neo4j_instances cannot be combined with a top-level embedding provider; configure embedding per instance instead"))
		}
	} else {
		// URI is always required in single-instance mode
		if c.URI == "" && !c.ConfigUIOnly() {
			add(fmt.Errorf("Neo4j URI is required but was empty"))
		}

		// For STDIO mode, require username and password from environment
		// For HTTP mode, credentials come from per-request Basic Auth headers
		if c.TransportMode == TransportModeStdio {
			if c.Username == "" {
				add(fmt.Errorf("Neo4j username is required for STDIO mode"))
			}
			if c.Password == "" {
				add(fmt.Errorf("Neo4j password is required for STDIO mode"))
			}
		} else if c.Username != "" || c.Password != "" {
			add(fmt.Errorf("Neo4j username and password should not be set for HTTP transport mode; credentials are provided per-request via Basic Auth headers"))
		}
	}

	// The configuration UI is served without authentication and shows this
	// server's custom tool definitions, so it is only allowed on a loopback
	// host.
	if c.TransportMode == TransportModeHTTP && c.ConfigUIEnabled && !isLoopbackHost(c.HTTPHost) {
		add(fmt.Errorf("the configuration UI (NEO4J_MCP_HTTP_CONFIG_UI) can only be enabled when the HTTP host is a loopback address such as 127.0.0.1 or localhost, not %q; reach it from another machine through an SSH tunnel", c.HTTPHost))
	}

	// For HTTP mode with TLS enabled, require certificate and key files
	if c.TransportMode == TransportModeHTTP && c.HTTPTLSEnabled {
		switch {
		case c.HTTPTLSCertFile == "":
			add(fmt.Errorf("TLS certificate file is required when TLS is enabled (set NEO4J_MCP_HTTP_TLS_CERT_FILE)"))
		case c.HTTPTLSKeyFile == "":
			add(fmt.Errorf("TLS key file is required when TLS is enabled (set NEO4J_MCP_HTTP_TLS_KEY_FILE)"))
		default:
			// Validate that certificate and key files exist and are valid
			// This provides early, clear error messages before attempting to start the server
			if _, err := tls.LoadX509KeyPair(c.HTTPTLSCertFile, c.HTTPTLSKeyFile); err != nil {
				add(fmt.Errorf("failed to load TLS certificate and key: %w", err))
			}
		}
	}

	// Fail fast on a malformed/invalid embedding provider config at
	// startup, rather than surfacing it only at first tool call.
	if _, err := c.EmbeddingConfig(); err != nil {
		add(fmt.Errorf("invalid embedding configuration: %w", err))
	}

	return errs
}

// isLoopbackHost reports whether host is "localhost" or a loopback IP. An
// empty host means the default, 127.0.0.1.
func isLoopbackHost(host string) bool {
	if host == "" || strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// unjoin splits an errors.Join result back into its parts.
func unjoin(err error) []error {
	if err == nil {
		return nil
	}
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		return j.Unwrap()
	}
	return []error{err}
}
