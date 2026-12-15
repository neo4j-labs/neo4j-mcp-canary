// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package configui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/neo4j-labs/neo4j-mcp-canary/internal/config"
	"github.com/neo4j-labs/neo4j-mcp-canary/internal/tools"
	"go.yaml.in/yaml/v3"
)

const maxBodyBytes = 1 << 20

// ValidationResult lists problems per submitted tool (same order) plus
// problems that belong to no single tool.
type ValidationResult struct {
	Tools   [][]string `json:"tools"`
	General []string   `json:"general"`
}

// validateTools runs the server's own custom-tool rules, plus the collision
// checks the server applies at registration, so the UI never accepts a
// definition the server would later refuse to start with.
func validateTools(list []config.CustomTool, builtinNames map[string]bool) ValidationResult {
	res := ValidationResult{Tools: make([][]string, len(list)), General: []string{}}
	builtinCats := tools.AllCategories()
	seen := map[string]bool{}
	for i, t := range list {
		problems := config.CustomToolProblems(t)
		if t.Name != "" && seen[t.Name] {
			problems = append(problems, fmt.Sprintf("another tool is already named %q; names must be unique", t.Name))
		}
		seen[t.Name] = true
		if builtinNames[t.Name] {
			problems = append(problems, fmt.Sprintf("tool name %q is already used by a built-in tool; choose a different name", t.Name))
		}
		if slices.Contains(builtinCats, tools.Category(t.Category)) {
			problems = append(problems, fmt.Sprintf("category %q is a built-in category; choose a different category", t.Category))
		}
		if problems == nil {
			problems = []string{}
		}
		res.Tools[i] = problems
	}
	return res
}

func readBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		http.Error(w, "request body too large or unreadable", http.StatusRequestEntityTooLarge)
		return nil, false
	}
	return b, true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func validateHandler(builtinNames map[string]bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, ok := readBody(w, r)
		if !ok {
			return
		}
		var list []config.CustomTool
		if err := json.Unmarshal(body, &list); err != nil {
			http.Error(w, "expected a JSON list of custom tools: "+err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, validateTools(list, builtinNames))
	}
}

// parseHandler decodes a custom_tools block (YAML or JSON) into tools. The
// browser sends only that block, never the rest of a config file, so no
// connection settings or secrets reach the server.
func parseHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, ok := readBody(w, r)
		if !ok {
			return
		}
		raw := map[string]any{}
		if err := yaml.Unmarshal(body, &raw); err != nil {
			http.Error(w, "could not parse custom_tools: "+err.Error(), http.StatusBadRequest)
			return
		}
		var value any
		for k, v := range raw {
			if strings.EqualFold(k, "custom_tools") {
				value = v
			}
		}
		if value == nil {
			http.Error(w, "no custom_tools key found", http.StatusBadRequest)
			return
		}
		list, err := config.DecodeCustomTools(value)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, list)
	}
}
