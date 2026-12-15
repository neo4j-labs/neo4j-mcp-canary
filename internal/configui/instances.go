// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package configui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/neo4j-labs/neo4j-mcp-canary/internal/config"
	"go.yaml.in/yaml/v3"
)

// InstanceValidation lists problems per submitted instance (same order).
type InstanceValidation struct {
	Instances [][]string `json:"instances"`
	General   []string   `json:"general"`
}

func validateInstanceList(list []config.NeoInstance) InstanceValidation {
	res := InstanceValidation{Instances: make([][]string, len(list)), General: []string{}}
	seen := map[string]bool{}
	for i, inst := range list {
		problems := config.InstanceProblems(inst)
		if inst.Name != "" && seen[inst.Name] {
			problems = append(problems, fmt.Sprintf("another instance is already named %q; names must be unique", inst.Name))
		}
		seen[inst.Name] = true
		if problems == nil {
			problems = []string{}
		}
		res.Instances[i] = problems
	}
	return res
}

// validateInstancesHandler checks instance definitions. The browser sends a
// copy with every secret value replaced by a placeholder; validation only
// needs to know a secret is present, so no secret is sent for it.
func validateInstancesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, ok := readBody(w, r)
		if !ok {
			return
		}
		var list []config.NeoInstance
		if err := json.Unmarshal(body, &list); err != nil {
			http.Error(w, "expected a JSON list of instances: "+err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, validateInstanceList(list))
	}
}

// parseInstancesHandler decodes a neo4j_instances block (YAML or JSON).
// ${VAR} references are returned as written, never expanded. The request
// comes from the loopback-only UI and the body is not logged or stored.
func parseInstancesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, ok := readBody(w, r)
		if !ok {
			return
		}
		raw := map[string]any{}
		if err := yaml.Unmarshal(body, &raw); err != nil {
			http.Error(w, "could not parse neo4j_instances: "+err.Error(), http.StatusBadRequest)
			return
		}
		var value any
		for k, v := range raw {
			if strings.EqualFold(k, "neo4j_instances") {
				value = v
			}
		}
		if value == nil {
			http.Error(w, "no neo4j_instances key found", http.StatusBadRequest)
			return
		}
		list, err := config.DecodeInstancesRaw(value)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, list)
	}
}
