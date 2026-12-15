// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package configui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/neo4j-labs/neo4j-mcp-canary/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEveryConfigFieldHasUIMetadata(t *testing.T) {
	groupIDs := map[string]bool{}
	for _, g := range groups {
		groupIDs[g.ID] = true
	}
	names := map[string]bool{}
	for _, f := range config.Fields() {
		names[f.Name] = true
		m, ok := meta[f.Name]
		require.True(t, ok, "config field %q has no entry in configui meta; add one in internal/configui/meta.go", f.Name)
		assert.True(t, groupIDs[m.Group], "field %q uses unknown group %q", f.Name, m.Group)
		assert.NotEmpty(t, m.Help, "field %q has no help text", f.Name)
		assert.Contains(t, []string{"string", "secret", "bool", "int", "enum", "path", "list", "tools", "categories"}, m.Type, "field %q", f.Name)
		if m.Type == "enum" {
			assert.NotEmpty(t, m.Options, "enum field %q needs options", f.Name)
		}
		_, hasLabel := labels[f.Name]
		assert.True(t, hasLabel, "field %q has no label", f.Name)
	}
	for name := range meta {
		assert.True(t, names[name], "configui meta entry %q matches no config field", name)
	}
}

func TestConditionsReferenceKnownFields(t *testing.T) {
	check := func(c *Condition) {
		if c != nil {
			_, ok := meta[c.Field]
			assert.True(t, ok, "condition references unknown field %q", c.Field)
		}
	}
	for _, g := range groups {
		check(g.ShowWhen)
	}
	for _, m := range meta {
		check(m.ShowWhen)
	}
}

func TestDefaultsAgreeWithConfig(t *testing.T) {
	for _, f := range config.Fields() {
		m := meta[f.Name]
		if m.Default != "" && f.DefaultDisplay != "" {
			assert.Equal(t, f.DefaultDisplay, m.Default, "field %q default drifted from schema.go", f.Name)
		}
	}
}

func TestHandler(t *testing.T) {
	h := Handler([]ToolInfo{{Name: "read-cypher", Title: "Read Cypher", Category: "cypher", ReadOnly: true}}, []config.CustomTool{{Name: "find-customer", Category: "crm", Access: "read"}}, nil)

	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	rec := get("/config-ui/")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "<title>")
	assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "default-src 'none'")

	assert.Equal(t, http.StatusMovedPermanently, get("/config-ui").Code)
	assert.Equal(t, http.StatusOK, get("/config-ui/app.js").Code)
	assert.Equal(t, http.StatusOK, get("/config-ui/app.css").Code)

	rec = get("/config-ui/schema.json")
	require.Equal(t, http.StatusOK, rec.Code)
	var s Schema
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &s))
	assert.Len(t, s.Fields, len(config.Fields()))
	assert.Equal(t, "read-cypher", s.Tools[0].Name)
	require.Len(t, s.CustomTools, 1)
	assert.Equal(t, "find-customer", s.CustomTools[0].Name)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/config-ui/schema.json", nil))
	assert.NotEqual(t, http.StatusOK, rec.Code)
}

func post(h http.Handler, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

func TestValidateCustomTools(t *testing.T) {
	h := Handler([]ToolInfo{{Name: "read-cypher", Category: "cypher"}}, nil, nil)
	body := `[
	  {"name":"find-customer","description":"d","category":"crm","access":"read","statement":"MATCH (c {email: $email}) RETURN c",
	   "parameters":[{"name":"email","type":"string","description":"e"}]},
	  {"name":"find-customer","description":"d","category":"cypher","access":"read","statement":"RETURN 1"},
	  {"name":"read-cypher","description":"","category":"crm","access":"nope","statement":"RETURN $x"}
	]`
	rec := post(h, "/config-ui/custom-tools/validate", body)
	require.Equal(t, http.StatusOK, rec.Code)
	var res ValidationResult
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	require.Len(t, res.Tools, 3)
	assert.Empty(t, res.Tools[0])
	assert.Contains(t, strings.Join(res.Tools[1], "|"), "already named")
	assert.Contains(t, strings.Join(res.Tools[1], "|"), "built-in category")
	joined := strings.Join(res.Tools[2], "|")
	assert.Contains(t, joined, "built-in tool")
	assert.Contains(t, joined, "description is required")
	assert.Contains(t, joined, "references $x")

	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/custom-tools/validate", "{").Code)
}

func TestParseCustomTools(t *testing.T) {
	h := Handler(nil, nil, nil)
	yamlBlock := "custom_tools:\n  - name: a-b\n    description: d\n    category: crm\n    access: read\n    statement: |\n      MATCH (c {e: $e}) RETURN c\n    parameters:\n      - name: e\n        type: string\n        description: x\n        enum: [p, q]\n"
	rec := post(h, "/config-ui/custom-tools/parse", yamlBlock)
	require.Equal(t, http.StatusOK, rec.Code)
	var list []config.CustomTool
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list, 1)
	assert.Equal(t, "a-b", list[0].Name)
	assert.Equal(t, []any{"p", "q"}, list[0].Params[0].Enum)

	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/custom-tools/parse", "other: 1").Code)
	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/custom-tools/parse", "custom_tools:\n  - bogus: 1\n").Code)
}

func TestCustomToolEndpointsRejectBadInput(t *testing.T) {
	h := Handler(nil, nil, nil)

	big := strings.Repeat("a", maxBodyBytes+1)
	assert.Equal(t, http.StatusRequestEntityTooLarge, post(h, "/config-ui/custom-tools/validate", big).Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, post(h, "/config-ui/custom-tools/parse", big).Code)

	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/custom-tools/parse", "custom_tools: [unclosed").Code)
	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/custom-tools/parse", "custom_tools: not-a-list").Code)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/config-ui/custom-tools/validate", nil))
	assert.NotEqual(t, http.StatusOK, rec.Code, "validate is POST only")
}

func TestValidateInstances(t *testing.T) {
	h := Handler(nil, nil, nil)
	body := `[
	  {"name":"prod","uri":"neo4j+s://x","database":"neo4j","auth":{"type":"basic","username":"u","password":"x","api_keys":["x"]},
	   "embedding":{"provider":"openai","configuration":{"token":"x","model":"m"}}},
	  {"name":"prod","uri":"","auth":{"type":"bearer","username":"u"}},
	  {"name":"bad name","uri":"u","auth":{"type":"basic_passthrough"}},
	  {"name":"mcp","uri":"u","auth":{"type":"nope"}},
	  {"name":"emb","uri":"u","auth":{"type":"basic_passthrough"},"embedding":{"provider":"vertexai","configuration":{"model":"m"}}}
	]`
	rec := post(h, "/config-ui/instances/validate", body)
	require.Equal(t, http.StatusOK, rec.Code)
	var res InstanceValidation
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	require.Len(t, res.Instances, 5)
	assert.Empty(t, res.Instances[0])
	second := strings.Join(res.Instances[1], "|")
	assert.Contains(t, second, "already named")
	assert.Contains(t, second, "uri is required")
	assert.Contains(t, second, "issuer")
	assert.Contains(t, strings.Join(res.Instances[2], "|"), "must match")
	fourth := strings.Join(res.Instances[3], "|")
	assert.Contains(t, fourth, "reserved")
	assert.Contains(t, fourth, "auth.type")
	assert.Contains(t, strings.Join(res.Instances[4], "|"), "requires a non-empty embedding.configuration")

	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/instances/validate", "{").Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, post(h, "/config-ui/instances/validate", strings.Repeat("a", maxBodyBytes+1)).Code)
}

func TestParseInstancesKeepsEnvReferencesUnexpanded(t *testing.T) {
	t.Setenv("MCP_TEST_PW", "resolved-secret")
	h := Handler(nil, nil, nil)
	block := "neo4j_instances:\n  - name: prod\n    uri: neo4j+s://x\n    auth:\n      type: basic\n      username: u\n      password: ${MCP_TEST_PW}\n      api_keys:\n        - ${MCP_TEST_KEY}\n"
	rec := post(h, "/config-ui/instances/parse", block)
	require.Equal(t, http.StatusOK, rec.Code)
	var list []config.NeoInstance
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list, 1)
	assert.Equal(t, "${MCP_TEST_PW}", list[0].Auth.Password, "must not expand, and must not fail on an unset variable")
	assert.Equal(t, []string{"${MCP_TEST_KEY}"}, list[0].Auth.APIKeys)
	assert.Equal(t, "neo4j", list[0].Database)
	assert.NotContains(t, rec.Body.String(), "resolved-secret")

	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/instances/parse", "other: 1").Code)
	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/instances/parse", "neo4j_instances: nope").Code)
}

func TestSchemaListsEmbeddingProviderKeys(t *testing.T) {
	s := BuildSchema(nil, nil, nil)
	assert.ElementsMatch(t, []string{"token", "model"}, s.EmbeddingProviders["openai"])
	assert.Contains(t, s.EmbeddingProviders["bedrock-titan"], "secretAccessKey")
}

func TestCurrentSettingsNeverIncludeSecrets(t *testing.T) {
	cfg := &config.Config{
		URI: "bolt://db.internal:7687", Username: "neo4j", Password: "pw-SECRET-1", Database: "neo4j", ReadOnly: true, CypherMaxRows: 500,
		TransportMode: config.TransportModeHTTP, HTTPPort: "8080", EmbeddingProvider: "openai", EmbeddingConfiguration: "token=sk-SECRET-2,model=m",
		Instances:   []config.NeoInstance{{Name: "prod", URI: "neo4j://x", Auth: config.InstanceAuth{Type: "basic", Password: "inst-SECRET-3", APIKeys: []string{"key-SECRET-4"}}}}, // #nosec G101 -- fake secrets proving they are not exposed
		CustomTools: nil,
	}
	s := BuildSchema(nil, nil, cfg)
	require.NotNil(t, s.Current)
	assert.Equal(t, "true", s.Current.Values["ReadOnly"])
	assert.Equal(t, "500", s.Current.Values["CypherMaxRows"])
	assert.Equal(t, "http", s.Current.Values["TransportMode"])
	assert.Equal(t, "8080", s.Current.Values["HTTPPort"])
	assert.Equal(t, "bolt://db.internal:7687", s.Current.Values["URI"])
	assert.Equal(t, "openai", s.Current.Values["EmbeddingProvider"])
	assert.ElementsMatch(t, []string{"Password", "EmbeddingConfiguration"}, s.Current.SecretsSet)
	assert.Equal(t, 1, s.Current.InstanceCount)

	for _, f := range config.Fields() {
		if meta[f.Name].Type == "secret" {
			_, present := s.Current.Values[f.Name]
			assert.False(t, present, "secret field %q must not be in Values", f.Name)
		}
	}
	raw, err := json.Marshal(s)
	require.NoError(t, err)
	for _, secret := range []string{"pw-SECRET-1", "sk-SECRET-2", "inst-SECRET-3", "key-SECRET-4"} {
		assert.NotContains(t, string(raw), secret, "the schema must not contain a secret value")
	}
}

func TestCurrentSettingsWithholdsURIWithCredentials(t *testing.T) {
	for _, uri := range []string{"bolt://user:p4ss@db:7687", "neo4j+s://user@db.example.com"} {
		c := BuildSchema(nil, nil, &config.Config{URI: uri}).Current
		_, present := c.Values["URI"]
		assert.False(t, present, uri)
		assert.Equal(t, []string{"URI"}, c.Withheld)
		raw, _ := json.Marshal(c)
		assert.NotContains(t, string(raw), "p4ss")
		assert.NotContains(t, string(raw), "user")
	}
	assert.Nil(t, BuildSchema(nil, nil, nil).Current, "no config, nothing to preload")
}

func TestCurrentSettingsCoverEveryNonSecretField(t *testing.T) {
	c := currentSettings(&config.Config{})
	for _, f := range config.Fields() {
		if meta[f.Name].Type != "secret" {
			_, ok := c.Values[f.Name]
			assert.True(t, ok, "field %q is not readable from Config; Field.Name must match a Config struct field of kind string, bool or int", f.Name)
		}
	}
}
