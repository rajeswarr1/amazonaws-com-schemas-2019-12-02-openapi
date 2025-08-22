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

func DescribediscovererHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		discovererIdVal, ok := args["discovererId"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: discovererId"), nil
		}
		discovererId, ok := discovererIdVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: discovererId"), nil
		}
		url := fmt.Sprintf("%s/v1/discoverers/id/%s", cfg.BaseURL, discovererId)
		req, err := http.NewRequest("GET", url, nil)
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
		var result models.DescribeDiscovererResponse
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

func CreateDescribediscovererTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v1_discoverers_id_discovererId",
		mcp.WithDescription("Describes the discoverer."),
		mcp.WithString("discovererId", mcp.Required(), mcp.Description("The ID of the discoverer.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    DescribediscovererHandler(cfg),
	}
}
