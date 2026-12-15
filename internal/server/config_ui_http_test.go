// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	analytics "github.com/neo4j-labs/neo4j-mcp-canary/internal/analytics/mocks"
	"github.com/neo4j-labs/neo4j-mcp-canary/internal/config"
	"github.com/neo4j-labs/neo4j-mcp-canary/internal/configui"
	db "github.com/neo4j-labs/neo4j-mcp-canary/internal/database/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestHTTPConfigUI(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		t.Run(fmt.Sprintf("enabled=%v", enabled), func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			port, err := getFreePort()
			require.NoError(t, err)
			cfg := &config.Config{
				URI: "bolt://test-host:7687", Database: "neo4j", TransportMode: config.TransportModeHTTP,
				HTTPHost: "127.0.0.1", HTTPPort: strconv.Itoa(port), ConfigUIEnabled: enabled,
				HTTPToolsHeaderName: "X-MCP-Tools", HTTPToolCategoriesHeaderName: "X-MCP-Tool-Categories",
			}

			analyticsService := analytics.NewMockService(ctrl)
			analyticsService.EXPECT().EmitEvent(gomock.Any()).AnyTimes()
			analyticsService.EXPECT().NewStartupEvent(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
			analyticsService.EXPECT().IsEnabled().AnyTimes().Return(true)
			analyticsService.EXPECT().NewConnectionInitializedEvent(gomock.Any()).AnyTimes()
			mockDB := db.NewMockService(ctrl)
			mockDB.EXPECT().VerifyConnectivity(gomock.Any()).AnyTimes()

			s, errChan := createHTTPServer(t, cfg, mockDB, analyticsService)
			defer assertNoCloseOrStopError(t, s, errChan)

			base := fmt.Sprintf("http://127.0.0.1:%d", port)
			resp, err := http.Get(base + configui.BasePath + "/schema.json")
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()

			if !enabled {
				assert.Equal(t, http.StatusNotFound, resp.StatusCode)
				return
			}
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var schema configui.Schema
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&schema))
			assert.Len(t, schema.Fields, len(config.Fields()))
			names := map[string]string{}
			for _, tl := range schema.Tools {
				names[tl.Name] = tl.Category
			}
			assert.Equal(t, "cypher", names["read-cypher"])

			// The MCP route is unaffected by the mount.
			mcpResp, err := http.Post(base+"/mcp", "application/json", nil)
			require.NoError(t, err)
			defer func() { _ = mcpResp.Body.Close() }()
			assert.NotEqual(t, http.StatusNotFound, mcpResp.StatusCode)
		})
	}
}
