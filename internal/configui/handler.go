// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package configui

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"

	"github.com/neo4j-labs/neo4j-mcp-canary/internal/config"
)

//go:embed static
var staticFiles embed.FS

// BasePath is where the UI is mounted.
const BasePath = "/config-ui"

// ToolInfo describes a tool for the tool picker.
type ToolInfo struct {
	Name     string `json:"name"`
	Title    string `json:"title"`
	Category string `json:"category"`
	ReadOnly bool   `json:"readOnly"`
}

// FieldSpec is one setting as the browser sees it.
type FieldSpec struct {
	Name        string     `json:"name"`
	EnvVar      string     `json:"envVar"`
	ConfigKey   string     `json:"configKey"`
	Flag        string     `json:"flag,omitempty"`
	Group       string     `json:"group"`
	Type        string     `json:"type"`
	Options     []string   `json:"options,omitempty"`
	Default     string     `json:"default,omitempty"`
	DefaultText string     `json:"defaultText,omitempty"`
	Required    bool       `json:"required,omitempty"`
	Label       string     `json:"label"`
	Description string     `json:"description"`
	Help        string     `json:"help"`
	Example     string     `json:"example,omitempty"`
	AllowEmpty  bool       `json:"allowEmpty,omitempty"`
	ShowWhen    *Condition `json:"showWhen,omitempty"`
}

// Schema is the document served at BasePath/schema.json.
type Schema struct {
	Groups []Group     `json:"groups"`
	Fields []FieldSpec `json:"fields"`
	Tools  []ToolInfo  `json:"tools"`
	// CustomTools are the tools already defined in the serving process's own
	// config file, offered for editing.
	CustomTools []config.CustomTool `json:"customTools"`
	// EmbeddingProviders maps each provider to the configuration keys it
	// requires, for the instance editor.
	EmbeddingProviders map[string][]string `json:"embeddingProviders"`
	// Current is the running server's own non-secret settings, if known.
	Current *Current `json:"current,omitempty"`
}

// BuildSchema joins config.Fields() with the UI metadata. A field without
// metadata is a programming error caught by the package tests.
func BuildSchema(toolList []ToolInfo, customTools []config.CustomTool, current *config.Config) Schema {
	s := Schema{Groups: groups, Tools: toolList, CustomTools: customTools, EmbeddingProviders: config.EmbeddingProviderRequiredKeys(), Current: currentSettings(current)}
	if s.CustomTools == nil {
		s.CustomTools = []config.CustomTool{}
	}
	if s.Tools == nil {
		s.Tools = []ToolInfo{}
	}
	for _, f := range config.Fields() {
		m, ok := meta[f.Name]
		if !ok {
			continue
		}
		s.Fields = append(s.Fields, FieldSpec{
			Name: f.Name, EnvVar: f.EnvVar, ConfigKey: strings.ToLower(f.EnvVar), Flag: f.FlagName,
			Group: m.Group, Type: m.Type, Options: m.Options, Default: m.Default, DefaultText: f.DefaultDisplay,
			Required: f.Required, Label: label(f.Name), Description: f.Description, Help: m.Help,
			Example: m.Example, AllowEmpty: m.AllowEmpty, ShowWhen: m.ShowWhen,
		})
	}
	return s
}

// Handler serves the UI. Mount it at BasePath + "/". Apart from the schema
// and static assets, its only endpoints validate and parse custom-tool and
// instance definitions. Instance validation receives secrets redacted.
func Handler(toolList []ToolInfo, customTools []config.CustomTool, current *config.Config) http.Handler {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	schema, err := json.Marshal(BuildSchema(toolList, customTools, current))
	if err != nil {
		panic(err)
	}
	files := http.StripPrefix(BasePath+"/", http.FileServerFS(sub))

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+BasePath+"/schema.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(schema)
	})
	builtin := map[string]bool{}
	for _, t := range toolList {
		builtin[t.Name] = true
	}
	mux.Handle("POST "+BasePath+"/custom-tools/validate", validateHandler(builtin))
	mux.Handle("POST "+BasePath+"/custom-tools/parse", parseHandler())
	mux.Handle("POST "+BasePath+"/instances/validate", validateInstancesHandler())
	mux.Handle("POST "+BasePath+"/instances/parse", parseInstancesHandler())
	mux.Handle("GET "+BasePath+"/", files)
	mux.HandleFunc("GET "+BasePath, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, BasePath+"/", http.StatusMovedPermanently)
	})
	return securityHeaders(mux)
}

// securityHeaders applies a strict policy: the page loads only same-origin
// assets, so a pasted password can't be exfiltrated by injected content.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// label turns a Config field name into a readable label.
func label(name string) string {
	if l, ok := labels[name]; ok {
		return l
	}
	return name
}

// #nosec G101 -- display labels, not credentials
var labels = map[string]string{
	"TransportMode": "Transport mode", "URI": "URI", "Username": "Username", "Password": "Password", "Database": "Database",
	"ReadOnly": "Read-only mode", "EnabledTools": "Enabled tools", "EnabledToolCategories": "Enabled tool categories",
	"SchemaSampleSize": "Schema sample size", "CypherMaxRows": "Max rows", "CypherMaxBytes": "Max response bytes",
	"CypherTimeoutSeconds": "Timeout (seconds)", "CypherMaxEstimatedRows": "Max estimated rows",
	"OutputFormat": "Output format", "LogLevel": "Log level", "LogFormat": "Log format", "Telemetry": "Telemetry",
	"HTTPHost": "Host", "HTTPPort": "Port", "HTTPAllowedOrigins": "Allowed origins", "ConfigUIEnabled": "Configuration UI",
	"HTTPTLSEnabled": "Enable TLS", "HTTPTLSCertFile": "Certificate file", "HTTPTLSKeyFile": "Private key file",
	"AuthHeaderName": "Credentials header", "HTTPAPIKeyHeaderName": "API key header",
	"AllowUnauthenticatedPing": "Allow unauthenticated ping", "AllowUnauthenticatedToolsList": "Allow unauthenticated tool list",
	"AllowUnauthenticatedInitialize":              "Allow unauthenticated initialize",
	"AllowUnauthenticatedNotificationsInitialize": "Allow unauthenticated initialize notification",
	"HTTPToolsHeaderName":                         "Tools header", "HTTPToolCategoriesHeaderName": "Tool categories header",
	"EmbeddingProvider": "Provider", "EmbeddingConfiguration": "Provider settings",
}
