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
	h := Handler([]ToolInfo{{Name: "read-cypher", Title: "Read Cypher", Category: "cypher", ReadOnly: true}}, []config.CustomTool{{Name: "find-customer", Category: "crm", Access: "read"}})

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
	h := Handler([]ToolInfo{{Name: "read-cypher", Category: "cypher"}}, nil)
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
	h := Handler(nil, nil)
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
	h := Handler(nil, nil)

	big := strings.Repeat("a", maxBodyBytes+1)
	assert.Equal(t, http.StatusRequestEntityTooLarge, post(h, "/config-ui/custom-tools/validate", big).Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, post(h, "/config-ui/custom-tools/parse", big).Code)

	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/custom-tools/parse", "custom_tools: [unclosed").Code)
	assert.Equal(t, http.StatusBadRequest, post(h, "/config-ui/custom-tools/parse", "custom_tools: not-a-list").Code)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/config-ui/custom-tools/validate", nil))
	assert.NotEqual(t, http.StatusOK, rec.Code, "validate is POST only")
}
