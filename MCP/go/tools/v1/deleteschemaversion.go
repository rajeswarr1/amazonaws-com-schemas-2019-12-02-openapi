package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/schemas/mcp-server/config"
	"github.com/schemas/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func DeleteschemaversionHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		registryNameVal, ok := args["registryName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: registryName"), nil
		}
		registryName, ok := registryNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: registryName"), nil
		}
		schemaNameVal, ok := args["schemaName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: schemaName"), nil
		}
		schemaName, ok := schemaNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: schemaName"), nil
		}
		schemaVersionVal, ok := args["schemaVersion"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: schemaVersion"), nil
		}
		schemaVersion, ok := schemaVersionVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: schemaVersion"), nil
		}
		url := fmt.Sprintf("%s/v1/registries/name/%s/schemas/name/%s/version/%s", cfg.BaseURL, registryName, schemaName, schemaVersion)
		req, err := http.NewRequest("DELETE", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		// Handle multiple authentication parameters
		if cfg.BearerToken != "" {
			req.Header.Set("X-Amz-Security-Token", cfg.BearerToken)
		}
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateDeleteschemaversionTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("delete_v1_registries_name_registryName_schemas_name_schemaName_version_schemaVersion",
		mcp.WithDescription("Delete the schema version definition"),
		mcp.WithString("registryName", mcp.Required(), mcp.Description("The name of the registry.")),
		mcp.WithString("schemaName", mcp.Required(), mcp.Description("The name of the schema.")),
		mcp.WithString("schemaVersion", mcp.Required(), mcp.Description("The version number of the schema")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    DeleteschemaversionHandler(cfg),
	}
}
