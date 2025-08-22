package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/schemas/mcp-server/config"
	"github.com/schemas/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func GetcodebindingsourceHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		languageVal, ok := args["language"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: language"), nil
		}
		language, ok := languageVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: language"), nil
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
		queryParams := make([]string, 0)
		if val, ok := args["schemaVersion"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("schemaVersion=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/v1/registries/name/%s/schemas/name/%s/language/%s/source%s", cfg.BaseURL, language, registryName, schemaName, queryString)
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
		var result models.GetCodeBindingSourceResponse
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

func CreateGetcodebindingsourceTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v1_registries_name_registryName_schemas_name_schemaName_language_language_source",
		mcp.WithDescription("Get the code binding source URI."),
		mcp.WithString("language", mcp.Required(), mcp.Description("The language of the code binding.")),
		mcp.WithString("registryName", mcp.Required(), mcp.Description("The name of the registry.")),
		mcp.WithString("schemaName", mcp.Required(), mcp.Description("The name of the schema.")),
		mcp.WithString("schemaVersion", mcp.Description("Specifying this limits the results to only this schema version.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetcodebindingsourceHandler(cfg),
	}
}
