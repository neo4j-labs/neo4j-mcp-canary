// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package config

import (
	"strings"
	"testing"

	"github.com/neo4j-labs/neo4j-mcp-canary/internal/testutil"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			cfg: &Config{
				Telemetry: true,
				ReadOnly:  false,
				URI:       "bolt://localhost:7687",
				Username:  "neo4j",
				Password:  "password",
				Database:  "neo4j",
			},
			wantErr: false,
		},
		{
			name:    "nil config",
			cfg:     nil,
			wantErr: true,
			errMsg:  "configuration is required but was nil",
		},
		{
			name: "empty URI",
			cfg: &Config{
				Telemetry: true,
				URI:       "",
				Username:  "neo4j",
				Password:  "password",
				Database:  "neo4j",
			},
			wantErr: true,
			errMsg:  "Neo4j URI is required but was empty",
		},
		{
			name: "empty username",
			cfg: &Config{
				Telemetry: true,
				URI:       "bolt://localhost:7687",
				Username:  "",
				Password:  "password",
				Database:  "neo4j",
			},
			wantErr: true,
			errMsg:  "Neo4j username is required for STDIO mode",
		},
		{
			name: "empty password",
			cfg: &Config{
				Telemetry: true,
				URI:       "bolt://localhost:7687",
				Username:  "neo4j",
				Password:  "",
				Database:  "neo4j",
			},
			wantErr: true,
			errMsg:  "Neo4j password is required for STDIO mode",
		},
		{
			name: "empty database should not raise error",
			cfg: &Config{
				Telemetry: true,
				URI:       "bolt://localhost:7687",
				Username:  "neo4j",
				Password:  "password",
				Database:  "",
			},
			wantErr: false,
			errMsg:  "",
		},
		{
			name: "credentials set for HTTP mode should raise error",
			cfg: &Config{
				Telemetry:     true,
				URI:           "bolt://localhost:7687",
				Username:      "neo4j",
				Password:      "password",
				Database:      "neo4j",
				TransportMode: TransportModeHTTP,
			},
			wantErr: true,
			errMsg:  "Neo4j username and password should not be set for HTTP transport mode; credentials are provided per-request via Basic Auth headers",
		},
		{
			name: "valid instances config in HTTP mode",
			cfg: &Config{
				Telemetry:     true,
				TransportMode: TransportModeHTTP,
				Instances:     []NeoInstance{validBasicInstance("prod")},
			},
			wantErr: false,
		},
		{
			name: "instances config in STDIO mode should raise error",
			cfg: &Config{
				Telemetry:     true,
				TransportMode: TransportModeStdio,
				Instances:     []NeoInstance{validBasicInstance("prod")},
			},
			wantErr: true,
			errMsg:  "neo4j_instances is only supported when the transport mode is 'http'",
		},
		{
			name: "instances combined with top-level URI should raise error",
			cfg: &Config{
				Telemetry:     true,
				TransportMode: TransportModeHTTP,
				URI:           "bolt://localhost:7687",
				Instances:     []NeoInstance{validBasicInstance("prod")},
			},
			wantErr: true,
			errMsg:  "neo4j_instances cannot be combined with neo4j_uri/neo4j_username/neo4j_password",
		},
		{
			name: "invalid instances config surfaces ValidateInstances error",
			cfg: &Config{
				Telemetry:     true,
				TransportMode: TransportModeHTTP,
				Instances: []NeoInstance{{
					Name: "prod", URI: "neo4j://x:7687",
					Auth: InstanceAuth{Type: InstanceAuthBasic},
				}},
			},
			wantErr: true,
			errMsg:  "requires auth.username and auth.password",
		},
		{
			name: "valid top-level embedding config in STDIO mode",
			cfg: &Config{
				Telemetry:              true,
				URI:                    "bolt://localhost:7687",
				Username:               "neo4j",
				Password:               "password",
				EmbeddingProvider:      "openai",
				EmbeddingConfiguration: "token=sk-test,model=text-embedding-3-small",
			},
			wantErr: false,
		},
		{
			name: "invalid top-level embedding config surfaces EmbeddingConfig error",
			cfg: &Config{
				Telemetry:         true,
				URI:               "bolt://localhost:7687",
				Username:          "neo4j",
				Password:          "password",
				EmbeddingProvider: "not-a-real-provider",
			},
			wantErr: true,
			errMsg:  "invalid embedding configuration",
		},
		{
			name: "instances combined with top-level embedding provider should raise error",
			cfg: &Config{
				Telemetry:         true,
				TransportMode:     TransportModeHTTP,
				Instances:         []NeoInstance{validBasicInstance("prod")},
				EmbeddingProvider: "openai",
			},
			wantErr: true,
			errMsg:  "neo4j_instances cannot be combined with a top-level embedding provider",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error but got none")
					return
				}
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %v", err, tt.errMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestLoadConfig_ValidConfig(t *testing.T) {
	// Unit test: set required env variables and verify LoadConfig works
	t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
	t.Setenv("NEO4J_URI", "bolt://localhost:7687")
	t.Setenv("NEO4J_USERNAME", "testuser")
	t.Setenv("NEO4J_PASSWORD", "testpass")
	t.Setenv("NEO4J_DATABASE", "neo4j")

	cfg, err := LoadConfig(nil)
	if err != nil {
		t.Fatalf("LoadConfig() unexpected error: %v", err)
	}

	if cfg == nil {
		t.Fatal("LoadConfig() returned nil config")
	}

	if cfg.URI != "bolt://localhost:7687" {
		t.Errorf("LoadConfig() URI = %v, want bolt://localhost:7687", cfg.URI)
	}
	if cfg.Username != "testuser" {
		t.Errorf("LoadConfig() Username = %v, want testuser", cfg.Username)
	}
	if cfg.Password != "testpass" {
		t.Errorf("LoadConfig() Password = %v, want testpass", cfg.Password)
	}
	if cfg.Database != "neo4j" {
		t.Errorf("LoadConfig() Database = %v, want neo4j", cfg.Database)
	}
}

func TestLoadConfig_DeprecatedValidConfig(t *testing.T) {
	// Unit test: set required env variables and verify LoadConfig works
	t.Setenv("NEO4J_MCP_TRANSPORT", "stdio")
	t.Setenv("NEO4J_URI", "bolt://localhost:7687")
	t.Setenv("NEO4J_USERNAME", "testuser")
	t.Setenv("NEO4J_PASSWORD", "testpass")
	t.Setenv("NEO4J_DATABASE", "neo4j")

	cfg, err := LoadConfig(nil)
	if err != nil {
		t.Fatalf("LoadConfig() unexpected error: %v", err)
	}

	if cfg == nil {
		t.Fatal("LoadConfig() returned nil config")
	}

	if cfg.URI != "bolt://localhost:7687" {
		t.Errorf("LoadConfig() URI = %v, want bolt://localhost:7687", cfg.URI)
	}
	if cfg.Username != "testuser" {
		t.Errorf("LoadConfig() Username = %v, want testuser", cfg.Username)
	}
	if cfg.Password != "testpass" {
		t.Errorf("LoadConfig() Password = %v, want testpass", cfg.Password)
	}
	if cfg.Database != "neo4j" {
		t.Errorf("LoadConfig() Database = %v, want neo4j", cfg.Database)
	}
}

func TestLoadConfig_MissingRequiredEnvVars(t *testing.T) {
	// Unit test: verify LoadConfig returns error when required env vars are missing
	t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
	t.Setenv("NEO4J_URI", "")
	t.Setenv("NEO4J_USERNAME", "")
	t.Setenv("NEO4J_PASSWORD", "")

	cfg, err := LoadConfig(nil)

	// LoadConfig should return an error because validation fails
	if err == nil {
		t.Error("LoadConfig() expected error when required env vars are missing, got nil")
		return
	}

	// Config should be nil when there's an error
	if cfg != nil {
		t.Error("LoadConfig() expected nil config when validation fails, got config")
	}

	// Should contain an error about required fields
	if !strings.Contains(err.Error(), "required") {
		t.Errorf("LoadConfig() error = %v, want error containing 'required'", err)
	}
}

func TestLoadConfig_CLIOverrides(t *testing.T) {
	// Unit test: verify CLI overrides take precedence over environment variables
	t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
	t.Setenv("NEO4J_URI", "bolt://env-host:7687")
	t.Setenv("NEO4J_USERNAME", "env-user")
	t.Setenv("NEO4J_PASSWORD", "env-pass")
	t.Setenv("NEO4J_DATABASE", "env-db")

	overrides := CLIOverrides{
		"URI":      "bolt://cli-host:7687",
		"Username": "cli-user",
		"Password": "cli-pass",
		"Database": "cli-db",
	}

	cfg, err := LoadConfig(overrides)
	if err != nil {
		t.Fatalf("LoadConfig() unexpected error: %v", err)
	}

	// Verify CLI values override env values
	if cfg.URI != "bolt://cli-host:7687" {
		t.Errorf("LoadConfig() URI = %v, want bolt://cli-host:7687", cfg.URI)
	}
	if cfg.Username != "cli-user" {
		t.Errorf("LoadConfig() Username = %v, want cli-user", cfg.Username)
	}
	if cfg.Password != "cli-pass" {
		t.Errorf("LoadConfig() Password = %v, want cli-pass", cfg.Password)
	}
	if cfg.Database != "cli-db" {
		t.Errorf("LoadConfig() Database = %v, want cli-db", cfg.Database)
	}
}

func TestLoadConfig_PartialCLIOverrides(t *testing.T) {
	// Unit test: verify partial CLI overrides work (some from CLI, some from env)
	t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
	t.Setenv("NEO4J_URI", "bolt://env-host:7687")
	t.Setenv("NEO4J_USERNAME", "env-user")
	t.Setenv("NEO4J_PASSWORD", "env-pass")
	t.Setenv("NEO4J_DATABASE", "env-db")

	// Only override URI and Username, leave Password and Database from env
	overrides := CLIOverrides{
		"URI":      "bolt://cli-host:7687",
		"Username": "cli-user",
		"Password": "",
		"Database": "",
	}

	cfg, err := LoadConfig(overrides)
	if err != nil {
		t.Fatalf("LoadConfig() unexpected error: %v", err)
	}

	// Verify CLI values override env values where provided
	if cfg.URI != "bolt://cli-host:7687" {
		t.Errorf("LoadConfig() URI = %v, want bolt://cli-host:7687", cfg.URI)
	}
	if cfg.Username != "cli-user" {
		t.Errorf("LoadConfig() Username = %v, want cli-user", cfg.Username)
	}
	// Verify env values are used where CLI values are empty
	if cfg.Password != "env-pass" {
		t.Errorf("LoadConfig() Password = %v, want env-pass", cfg.Password)
	}
	if cfg.Database != "env-db" {
		t.Errorf("LoadConfig() Database = %v, want env-db", cfg.Database)
	}
}

func TestLoadConfig_InvalidBooleanValues(t *testing.T) {
	// Unit test: verify invalid boolean values fall back to defaults
	t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
	t.Setenv("NEO4J_URI", "bolt://localhost:7687")
	t.Setenv("NEO4J_USERNAME", "testuser")
	t.Setenv("NEO4J_PASSWORD", "testpass")
	t.Setenv("NEO4J_TELEMETRY", "invalid-value")
	t.Setenv("NEO4J_READ_ONLY", "not-a-boolean")

	cfg, err := LoadConfig(nil)
	if err != nil {
		t.Fatalf("LoadConfig() unexpected error: %v", err)
	}

	// Invalid NEO4J_TELEMETRY should fall back to default (true)
	if cfg.Telemetry != true {
		t.Errorf("LoadConfig() Telemetry = %v, want true (default for invalid value)", cfg.Telemetry)
	}

	// Invalid NEO4J_READ_ONLY should fall back to default (false)
	if cfg.ReadOnly != false {
		t.Errorf("LoadConfig() ReadOnly = %v, want false (default for invalid value)", cfg.ReadOnly)
	}
}

func TestLoadConfig_ValidBooleanValues(t *testing.T) {
	// Unit test: verify valid boolean values are parsed correctly
	t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
	t.Setenv("NEO4J_URI", "bolt://localhost:7687")
	t.Setenv("NEO4J_USERNAME", "testuser")
	t.Setenv("NEO4J_PASSWORD", "testpass")
	t.Setenv("NEO4J_TELEMETRY", "false")
	t.Setenv("NEO4J_READ_ONLY", "true")

	cfg, err := LoadConfig(nil)
	if err != nil {
		t.Fatalf("LoadConfig() unexpected error: %v", err)
	}

	// Verify telemetry is disabled
	if cfg.Telemetry != false {
		t.Errorf("LoadConfig() Telemetry = %v, want false", cfg.Telemetry)
	}

	// Verify read-only is enabled
	if cfg.ReadOnly != true {
		t.Errorf("LoadConfig() ReadOnly = %v, want true", cfg.ReadOnly)
	}
}

func TestLoadConfig_ValidIntValue(t *testing.T) {
	// Set required env variables for basic validation to pass
	t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
	t.Setenv("NEO4J_URI", "bolt://localhost:7687")
	t.Setenv("NEO4J_USERNAME", "testuser")
	t.Setenv("NEO4J_PASSWORD", "testpass")

	t.Run("default value", func(t *testing.T) {
		// Unset the env var to test default
		t.Setenv("NEO4J_SCHEMA_SAMPLE_SIZE", "")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.SchemaSampleSize != DefaultSchemaSampleSize {
			t.Errorf("LoadConfig() SchemaSampleSize = %v, want %v", cfg.SchemaSampleSize, DefaultSchemaSampleSize)
		}
	})

	t.Run("value from env", func(t *testing.T) {
		t.Setenv("NEO4J_SCHEMA_SAMPLE_SIZE", "500")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.SchemaSampleSize != 500 {
			t.Errorf("LoadConfig() SchemaSampleSize = %v, want 500", cfg.SchemaSampleSize)
		}
	})

	t.Run("invalid value from env", func(t *testing.T) {
		t.Setenv("NEO4J_SCHEMA_SAMPLE_SIZE", "invalid")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		// Should fall back to default
		if cfg.SchemaSampleSize != DefaultSchemaSampleSize {
			t.Errorf("LoadConfig() SchemaSampleSize = %v, want %v", cfg.SchemaSampleSize, DefaultSchemaSampleSize)
		}
	})
}

func TestConfig_Validate_TLS(t *testing.T) {
	// Generate test certificates once for all test cases
	certPath, keyPath := testutil.GenerateTestTLSCertificate(t)

	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "HTTP mode with TLS enabled and both cert files provided",
			cfg: &Config{
				URI:             "bolt://localhost:7687",
				TransportMode:   TransportModeHTTP,
				HTTPTLSEnabled:  true,
				HTTPTLSCertFile: certPath,
				HTTPTLSKeyFile:  keyPath,
			},
			wantErr: false,
		},
		{
			name: "HTTP mode with TLS enabled but missing cert file",
			cfg: &Config{
				URI:             "bolt://localhost:7687",
				TransportMode:   TransportModeHTTP,
				HTTPTLSEnabled:  true,
				HTTPTLSCertFile: "",
				HTTPTLSKeyFile:  "/path/to/key.pem",
			},
			wantErr: true,
			errMsg:  "TLS certificate file is required when TLS is enabled",
		},
		{
			name: "HTTP mode with TLS enabled but missing key file",
			cfg: &Config{
				URI:             "bolt://localhost:7687",
				TransportMode:   TransportModeHTTP,
				HTTPTLSEnabled:  true,
				HTTPTLSCertFile: "/path/to/cert.pem",
				HTTPTLSKeyFile:  "",
			},
			wantErr: true,
			errMsg:  "TLS key file is required when TLS is enabled",
		},
		{
			name: "HTTP mode with TLS disabled and no cert files",
			cfg: &Config{
				URI:             "bolt://localhost:7687",
				TransportMode:   TransportModeHTTP,
				HTTPTLSEnabled:  false,
				HTTPTLSCertFile: "",
				HTTPTLSKeyFile:  "",
			},
			wantErr: false,
		},
		{
			name: "STDIO mode with TLS enabled (should be ignored)",
			cfg: &Config{
				URI:             "bolt://localhost:7687",
				Username:        "neo4j",
				Password:        "password",
				TransportMode:   TransportModeStdio,
				HTTPTLSEnabled:  true,
				HTTPTLSCertFile: "",
				HTTPTLSKeyFile:  "",
			},
			wantErr: false, // TLS validation only applies to HTTP mode
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error but got none")
					return
				}
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, want error containing %v", err, tt.errMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestLoadConfig_TLS(t *testing.T) {
	t.Run("TLS enabled via environment variables", func(t *testing.T) {
		// Generate test certificates dynamically
		certPath, keyPath := testutil.GenerateTestTLSCertificate(t)

		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		t.Setenv("NEO4J_MCP_HTTP_TLS_ENABLED", "true")
		t.Setenv("NEO4J_MCP_HTTP_TLS_CERT_FILE", certPath)
		t.Setenv("NEO4J_MCP_HTTP_TLS_KEY_FILE", keyPath)

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if !cfg.HTTPTLSEnabled {
			t.Errorf("LoadConfig() HTTPTLSEnabled = %v, want true", cfg.HTTPTLSEnabled)
		}
		if cfg.HTTPTLSCertFile != certPath {
			t.Errorf("LoadConfig() HTTPTLSCertFile = %v, want %v", cfg.HTTPTLSCertFile, certPath)
		}
		if cfg.HTTPTLSKeyFile != keyPath {
			t.Errorf("LoadConfig() HTTPTLSKeyFile = %v, want %v", cfg.HTTPTLSKeyFile, keyPath)
		}
	})

	t.Run("TLS disabled by default", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPTLSEnabled {
			t.Errorf("LoadConfig() HTTPTLSEnabled = %v, want false (default)", cfg.HTTPTLSEnabled)
		}
	})

	t.Run("TLS CLI overrides environment", func(t *testing.T) {
		// Generate test certificates dynamically
		certPath, keyPath := testutil.GenerateTestTLSCertificate(t)

		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		t.Setenv("NEO4J_MCP_HTTP_TLS_ENABLED", "false")
		t.Setenv("NEO4J_MCP_HTTP_TLS_CERT_FILE", certPath)
		t.Setenv("NEO4J_MCP_HTTP_TLS_KEY_FILE", keyPath)

		overrides := CLIOverrides{
			"HTTPTLSEnabled": "true",
		}

		cfg, err := LoadConfig(overrides)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if !cfg.HTTPTLSEnabled {
			t.Errorf("LoadConfig() HTTPTLSEnabled = %v, want true (from CLI)", cfg.HTTPTLSEnabled)
		}
		if cfg.HTTPTLSCertFile != certPath {
			t.Errorf("LoadConfig() HTTPTLSCertFile = %v, want %v (from env)", cfg.HTTPTLSCertFile, certPath)
		}
		if cfg.HTTPTLSKeyFile != keyPath {
			t.Errorf("LoadConfig() HTTPTLSKeyFile = %v, want %v (from env)", cfg.HTTPTLSKeyFile, keyPath)
		}
	})

	t.Run("TLS validation error when missing cert file", func(t *testing.T) {
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		t.Setenv("NEO4J_MCP_HTTP_TLS_ENABLED", "true")
		t.Setenv("NEO4J_MCP_HTTP_TLS_KEY_FILE", "/path/to/key.pem")

		cfg, err := LoadConfig(nil)
		if err == nil {
			t.Error("LoadConfig() expected error when TLS cert file is missing, got nil")
			return
		}
		if cfg != nil {
			t.Error("LoadConfig() expected nil config when validation fails, got config")
		}
		if !strings.Contains(err.Error(), "TLS certificate file is required") {
			t.Errorf("LoadConfig() error = %v, want error containing 'TLS certificate file is required'", err)
		}
	})

	t.Run("TLS validation error with invalid cert/key files", func(t *testing.T) {
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		t.Setenv("NEO4J_MCP_HTTP_TLS_ENABLED", "true")
		t.Setenv("NEO4J_MCP_HTTP_TLS_CERT_FILE", "/nonexistent/cert.pem")
		t.Setenv("NEO4J_MCP_HTTP_TLS_KEY_FILE", "/nonexistent/key.pem")

		cfg, err := LoadConfig(nil)
		if err == nil {
			t.Error("LoadConfig() expected error with nonexistent cert/key files, got nil")
			return
		}
		if cfg != nil {
			t.Error("LoadConfig() expected nil config when validation fails, got config")
		}
		if !strings.Contains(err.Error(), "failed to load TLS certificate and key") {
			t.Errorf("LoadConfig() error = %v, want error containing 'failed to load TLS certificate and key'", err)
		}
	})
}

func TestLoadConfig_DefaultHTTPPort(t *testing.T) {
	t.Run("Default port 80 when TLS disabled", func(t *testing.T) {
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		// NEO4J_MCP_HTTP_TLS_ENABLED is not set (defaults to false)

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPPort != "80" {
			t.Errorf("LoadConfig() HTTPPort = %v, want '80' (default for HTTP)", cfg.HTTPPort)
		}
	})

	t.Run("Default port 443 when TLS enabled", func(t *testing.T) {
		certPath, keyPath := testutil.GenerateTestTLSCertificate(t)

		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		t.Setenv("NEO4J_MCP_HTTP_TLS_ENABLED", "true")
		t.Setenv("NEO4J_MCP_HTTP_TLS_CERT_FILE", certPath)
		t.Setenv("NEO4J_MCP_HTTP_TLS_KEY_FILE", keyPath)
		// NEO4J_MCP_HTTP_PORT is not set (should default to 443)

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPPort != "443" {
			t.Errorf("LoadConfig() HTTPPort = %v, want '443' (default for HTTPS)", cfg.HTTPPort)
		}
	})

	t.Run("Explicit port overrides default", func(t *testing.T) {
		certPath, keyPath := testutil.GenerateTestTLSCertificate(t)

		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		t.Setenv("NEO4J_MCP_HTTP_TLS_ENABLED", "true")
		t.Setenv("NEO4J_MCP_HTTP_TLS_CERT_FILE", certPath)
		t.Setenv("NEO4J_MCP_HTTP_TLS_KEY_FILE", keyPath)
		t.Setenv("NEO4J_MCP_HTTP_PORT", "8443")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPPort != "8443" {
			t.Errorf("LoadConfig() HTTPPort = %v, want '8443' (explicitly configured)", cfg.HTTPPort)
		}
	})

	t.Run("CLI override for port takes precedence", func(t *testing.T) {
		certPath, keyPath := testutil.GenerateTestTLSCertificate(t)

		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		t.Setenv("NEO4J_MCP_HTTP_TLS_ENABLED", "true")
		t.Setenv("NEO4J_MCP_HTTP_TLS_CERT_FILE", certPath)
		t.Setenv("NEO4J_MCP_HTTP_TLS_KEY_FILE", keyPath)
		// Don't set NEO4J_MCP_HTTP_PORT in environment

		overrides := CLIOverrides{
			"HTTPPort": "9443",
		}

		cfg, err := LoadConfig(overrides)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPPort != "9443" {
			t.Errorf("LoadConfig() HTTPPort = %v, want '9443' (from CLI override)", cfg.HTTPPort)
		}
	})

	t.Run("CLI TLS enable changes default port", func(t *testing.T) {
		certPath, keyPath := testutil.GenerateTestTLSCertificate(t)

		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_TRANSPORT_MODE", "http")
		t.Setenv("NEO4J_MCP_HTTP_TLS_ENABLED", "false")
		t.Setenv("NEO4J_MCP_HTTP_TLS_CERT_FILE", certPath)
		t.Setenv("NEO4J_MCP_HTTP_TLS_KEY_FILE", keyPath)
		// Don't set NEO4J_MCP_HTTP_PORT

		overrides := CLIOverrides{
			"HTTPTLSEnabled": "true",
		}

		cfg, err := LoadConfig(overrides)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPPort != "443" {
			t.Errorf("LoadConfig() HTTPPort = %v, want '443' (default for HTTPS after CLI override)", cfg.HTTPPort)
		}
	})
}

func TestLoadConfig_HTTPAllowedOrigins(t *testing.T) {
	t.Run("HTTPAllowedOrigins from environment variable", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")
		t.Setenv("NEO4J_MCP_HTTP_ALLOWED_ORIGINS", "https://example.com,https://example2.com")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPAllowedOrigins != "https://example.com,https://example2.com" {
			t.Errorf("LoadConfig() HTTPAllowedOrigins = %v, want 'https://example.com,https://example2.com'", cfg.HTTPAllowedOrigins)
		}
	})

	t.Run("HTTPAllowedOrigins with wildcard from environment variable", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")
		t.Setenv("NEO4J_MCP_HTTP_ALLOWED_ORIGINS", "*")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPAllowedOrigins != "*" {
			t.Errorf("LoadConfig() HTTPAllowedOrigins = %v, want '*'", cfg.HTTPAllowedOrigins)
		}
	})

	t.Run("HTTPAllowedOrigins empty by default", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")
		// Don't set NEO4J_MCP_HTTP_ALLOWED_ORIGINS

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPAllowedOrigins != "" {
			t.Errorf("LoadConfig() HTTPAllowedOrigins = %v, want '' (empty by default)", cfg.HTTPAllowedOrigins)
		}
	})

	t.Run("HTTPAllowedOrigins CLI override takes precedence over environment", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")
		t.Setenv("NEO4J_MCP_HTTP_ALLOWED_ORIGINS", "https://env-example.com")

		overrides := CLIOverrides{
			"HTTPAllowedOrigins": "https://cli-example.com",
		}

		cfg, err := LoadConfig(overrides)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.HTTPAllowedOrigins != "https://cli-example.com" {
			t.Errorf("LoadConfig() HTTPAllowedOrigins = %v, want 'https://cli-example.com' (from CLI)", cfg.HTTPAllowedOrigins)
		}
	})
}

func TestLoadConfig_AuthHeaderName(t *testing.T) {
	// Default header name when not set
	t.Run("default header name", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.AuthHeaderName != "Authorization" {
			t.Errorf("LoadConfig() AuthHeaderName = %v, want 'Authorization' (default)", cfg.AuthHeaderName)
		}
	})

	// Custom header name from environment variable
	t.Run("custom header from env", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")
		t.Setenv("NEO4J_HTTP_AUTH_HEADER_NAME", "X-Test-Auth")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.AuthHeaderName != "X-Test-Auth" {
			t.Errorf("LoadConfig() AuthHeaderName = %v, want 'X-Test-Auth' (from env)", cfg.AuthHeaderName)
		}
	})

	// CLI override should take precedence over environment variable
	t.Run("cli override takes precedence", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")
		t.Setenv("NEO4J_HTTP_AUTH_HEADER_NAME", "X-Env-Auth")

		overrides := CLIOverrides{
			"AuthHeaderName": "X-CLI-Auth",
		}

		cfg, err := LoadConfig(overrides)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.AuthHeaderName != "X-CLI-Auth" {
			t.Errorf("LoadConfig() AuthHeaderName = %v, want 'X-CLI-Auth' (from CLI)", cfg.AuthHeaderName)
		}
	})

	// Whitespace-only CLI override should be rejected (validation)
	t.Run("whitespace-only cli override invalid", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")

		overrides := CLIOverrides{
			"AuthHeaderName": "   ", // non-empty but only whitespace -> should be trimmed to empty and cause an error
		}

		cfg, err := LoadConfig(overrides)
		if err == nil {
			t.Error("LoadConfig() expected error for whitespace-only auth header CLI override, got nil")
			_ = cfg
			return
		}

		if !strings.Contains(err.Error(), "invalid auth header name") {
			t.Errorf("LoadConfig() error = %v, want error containing 'invalid auth header name'", err)
		}
	})
}

// TestLoadConfig_SchemaSampleSize pins the end-to-end behaviour of the
// --neo4j-schema-sample-size CLI flag. This flag previously parsed the value
// but silently dropped it because the Args→CLIOverrides→LoadConfig chain was
// broken: Args.SchemaSampleSize existed, but CLIOverrides had no matching
// field and LoadConfig had no branch to apply it. This test ensures the fix
// doesn't regress — if any of the three layers stops forwarding the value,
// the CLI-override-precedence sub-test fails.
func TestLoadConfig_SchemaSampleSize(t *testing.T) {
	t.Run("default when neither env nor CLI set", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}
		if cfg.SchemaSampleSize != DefaultSchemaSampleSize {
			t.Errorf("SchemaSampleSize = %d, want %d (default)", cfg.SchemaSampleSize, DefaultSchemaSampleSize)
		}
	})

	t.Run("env var applied when CLI empty", func(t *testing.T) {
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")
		t.Setenv("NEO4J_SCHEMA_SAMPLE_SIZE", "250")

		cfg, err := LoadConfig(nil)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}
		if cfg.SchemaSampleSize != 250 {
			t.Errorf("SchemaSampleSize = %d, want 250 (from env)", cfg.SchemaSampleSize)
		}
	})

	t.Run("cli override takes precedence over env", func(t *testing.T) {
		// This is the regression-guard sub-test. Before the fix, this would have
		// silently produced SchemaSampleSize=250 because the CLI override was
		// parsed into Args, but then dropped on the floor when constructing
		// CLIOverrides. If the forwarding chain breaks again this assertion
		// fails with "got 250, want 42" — a clear signal.
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")
		t.Setenv("NEO4J_SCHEMA_SAMPLE_SIZE", "250")

		overrides := CLIOverrides{"SchemaSampleSize": "42"}
		cfg, err := LoadConfig(overrides)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}
		if cfg.SchemaSampleSize != 42 {
			t.Errorf("SchemaSampleSize = %d, want 42 (from CLI override)", cfg.SchemaSampleSize)
		}
	})

	t.Run("invalid cli override falls back to default", func(t *testing.T) {
		// ParseInt32's contract: on parse error, fall back to the default rather
		// than propagating the error. We rely on that behaviour here so a
		// fat-fingered CLI value doesn't fail the server start; operators see a
		// warning in logs and the process continues with the sensible default.
		t.Setenv("NEO4J_TRANSPORT_MODE", "stdio")
		t.Setenv("NEO4J_URI", "bolt://localhost:7687")
		t.Setenv("NEO4J_USERNAME", "neo4j")
		t.Setenv("NEO4J_PASSWORD", "password")

		overrides := CLIOverrides{"SchemaSampleSize": "not-a-number"}
		cfg, err := LoadConfig(overrides)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}
		if cfg.SchemaSampleSize != DefaultSchemaSampleSize {
			t.Errorf("SchemaSampleSize = %d, want %d (default after parse error)", cfg.SchemaSampleSize, DefaultSchemaSampleSize)
		}
	})
}

func TestParseEmbeddingConfiguration(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    map[string]string
		wantErr string
	}{
		{name: "empty string yields empty map", raw: "", want: map[string]string{}},
		{
			name: "single pair",
			raw:  "token=sk-test",
			want: map[string]string{"token": "sk-test"},
		},
		{
			name: "multiple pairs",
			raw:  "token=sk-test,model=text-embedding-3-small",
			want: map[string]string{"token": "sk-test", "model": "text-embedding-3-small"},
		},
		{
			name: "value containing an equals sign is preserved (split on first = only)",
			raw:  "token=sk-test==padding",
			want: map[string]string{"token": "sk-test==padding"}, // #nosec G101 -- test fixture, not a real secret
		},
		{
			name:    "entry without an equals sign is an error",
			raw:     "token",
			wantErr: `invalid embedding configuration entry "token": expected key=value`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseEmbeddingConfiguration(tt.raw)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("parseEmbeddingConfiguration() error = %v, want error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseEmbeddingConfiguration() unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("parseEmbeddingConfiguration() = %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Errorf("parseEmbeddingConfiguration()[%q] = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestConfig_EmbeddingConfig(t *testing.T) {
	t.Run("no provider configured returns nil, nil", func(t *testing.T) {
		cfg := &Config{}
		got, err := cfg.EmbeddingConfig()
		if err != nil {
			t.Fatalf("EmbeddingConfig() unexpected error: %v", err)
		}
		if got != nil {
			t.Errorf("EmbeddingConfig() = %+v, want nil", got)
		}
	})

	t.Run("valid provider and configuration", func(t *testing.T) {
		cfg := &Config{
			EmbeddingProvider:      "openai",
			EmbeddingConfiguration: "token=sk-test,model=text-embedding-3-small",
		}
		got, err := cfg.EmbeddingConfig()
		if err != nil {
			t.Fatalf("EmbeddingConfig() unexpected error: %v", err)
		}
		if got == nil {
			t.Fatal("EmbeddingConfig() = nil, want a configured EmbeddingConfig")
		}
		if got.Provider != EmbeddingProviderOpenAI {
			t.Errorf("Provider = %q, want openai", got.Provider)
		}
		if got.Configuration["token"] != "sk-test" || got.Configuration["model"] != "text-embedding-3-small" {
			t.Errorf("Configuration = %v, want token=sk-test model=text-embedding-3-small", got.Configuration)
		}
	})

	t.Run("unknown provider is rejected", func(t *testing.T) {
		cfg := &Config{EmbeddingProvider: "not-a-real-provider"}
		if _, err := cfg.EmbeddingConfig(); err == nil {
			t.Fatal("EmbeddingConfig() expected an error for an unknown provider, got nil")
		}
	})

	t.Run("missing required key is rejected", func(t *testing.T) {
		cfg := &Config{EmbeddingProvider: "openai", EmbeddingConfiguration: "token=sk-test"}
		if _, err := cfg.EmbeddingConfig(); err == nil {
			t.Fatal("EmbeddingConfig() expected an error for a missing required key (model), got nil")
		}
	})

	t.Run("malformed configuration string is rejected", func(t *testing.T) {
		cfg := &Config{EmbeddingProvider: "openai", EmbeddingConfiguration: "not-key-value"}
		if _, err := cfg.EmbeddingConfig(); err == nil {
			t.Fatal("EmbeddingConfig() expected an error for a malformed configuration string, got nil")
		}
	})
}

func TestValidate_ConfigUIRequiresLoopbackHost(t *testing.T) {
	base := func(host string, enabled bool) *Config {
		return &Config{URI: "bolt://localhost:7687", TransportMode: TransportModeHTTP, HTTPHost: host, ConfigUIEnabled: enabled}
	}
	for _, host := range []string{"", "127.0.0.1", "localhost", "LOCALHOST", "::1", "[::1]", "127.0.0.2"} {
		if err := base(host, true).Validate(); err != nil {
			t.Errorf("host %q should be allowed, got %v", host, err)
		}
	}
	for _, host := range []string{"0.0.0.0", "::", "192.168.1.10", "example.com"} {
		err := base(host, true).Validate()
		if err == nil || !strings.Contains(err.Error(), "loopback") {
			t.Errorf("host %q should be rejected as non-loopback, got %v", host, err)
		}
		if err := base(host, false).Validate(); err != nil {
			t.Errorf("host %q is fine when the UI is off, got %v", host, err)
		}
	}
	stdio := &Config{URI: "bolt://x", Username: "u", Password: "p", TransportMode: TransportModeStdio, HTTPHost: "0.0.0.0", ConfigUIEnabled: true}
	if err := stdio.Validate(); err != nil {
		t.Errorf("the UI flag is ignored in stdio mode, got %v", err)
	}
}

func TestValidate_ConfigUIAloneImpliesHTTPAndNeedsNoConnection(t *testing.T) {
	cfg := &Config{ConfigUIEnabled: true}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("the UI flag alone should be a valid configuration, got %v", err)
	}
	if cfg.TransportMode != TransportModeHTTP || !cfg.ConfigUIOnly() {
		t.Errorf("transport = %q, ConfigUIOnly = %v; want http and true", cfg.TransportMode, cfg.ConfigUIOnly())
	}

	withURI := &Config{ConfigUIEnabled: true, URI: "bolt://localhost:7687"}
	if err := withURI.Validate(); err != nil || withURI.ConfigUIOnly() {
		t.Errorf("a configured connection runs the MCP server too: err=%v only=%v", err, withURI.ConfigUIOnly())
	}

	nonLoopback := &Config{ConfigUIEnabled: true, HTTPHost: "0.0.0.0"}
	if err := nonLoopback.Validate(); err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Errorf("non-loopback host must still be refused, got %v", err)
	}

	explicitStdio := &Config{ConfigUIEnabled: true, TransportMode: TransportModeStdio}
	if err := explicitStdio.Validate(); err == nil {
		t.Error("an explicit stdio transport still needs its connection settings")
	}

	off := &Config{}
	_ = off.Validate()
	if off.TransportMode != TransportModeStdio {
		t.Errorf("without the UI the default stays stdio, got %q", off.TransportMode)
	}
}

func TestLoadConfig_UIOnlyDefaultsToHighPort(t *testing.T) {
	t.Setenv("NEO4J_MCP_HTTP_CONFIG_UI", "true")
	cfg, err := LoadConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPPort != "8080" {
		t.Errorf("UI-only port = %q, want 8080", cfg.HTTPPort)
	}

	t.Setenv("NEO4J_URI", "bolt://localhost:7687")
	cfg, err = LoadConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPPort != "80" {
		t.Errorf("with a connection the port stays %q, want 80", cfg.HTTPPort)
	}
}
