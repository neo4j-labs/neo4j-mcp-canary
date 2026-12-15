// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package configui

import (
	"fmt"
	"net/url"
	"reflect"

	"github.com/neo4j-labs/neo4j-mcp-canary/internal/config"
)

// Current describes the running server's resolved settings so the page can
// start from them. It never carries a secret: secret-typed settings are
// reported only as "set", and a URI that embeds credentials is withheld.
type Current struct {
	// Values maps a config.Field Name to its value as the same string form
	// a CLI flag or env var would carry.
	Values map[string]string `json:"values"`
	// SecretsSet lists secret settings that have a value, which is not sent.
	SecretsSet []string `json:"secretsSet"`
	// Withheld lists non-secret settings left out because their value
	// contains credentials.
	Withheld []string `json:"withheld"`
	// InstanceCount is how many neo4j_instances the server has. They are
	// not sent: they hold resolved secrets.
	InstanceCount int `json:"instanceCount"`
}

// currentSettings reads cfg through the Config struct field that matches
// each config.Field Name (TestFields_MatchConfigStruct guarantees they
// match). Returns nil when cfg is nil.
func currentSettings(cfg *config.Config) *Current {
	if cfg == nil {
		return nil
	}
	c := &Current{Values: map[string]string{}, SecretsSet: []string{}, Withheld: []string{}, InstanceCount: len(cfg.Instances)}
	rv := reflect.ValueOf(*cfg)
	for _, f := range config.Fields() {
		m, ok := meta[f.Name]
		if !ok {
			continue
		}
		fv := rv.FieldByName(f.Name)
		if !fv.IsValid() {
			continue
		}
		val := stringify(fv)
		if m.Type == "secret" {
			if val != "" {
				c.SecretsSet = append(c.SecretsSet, f.Name)
			}
			continue
		}
		if f.Name == "URI" && hasCredentials(val) {
			c.Withheld = append(c.Withheld, f.Name)
			continue
		}
		c.Values[f.Name] = val
	}
	return c
}

func stringify(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Bool:
		return fmt.Sprint(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprint(v.Int())
	}
	return ""
}

// hasCredentials reports whether uri carries a user name or password, as in
// bolt://user:pass@host.
func hasCredentials(uri string) bool {
	u, err := url.Parse(uri)
	return err == nil && u.User != nil
}
