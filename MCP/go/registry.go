package main

import (
	"github.com/schemas/mcp-server/config"
	"github.com/schemas/mcp-server/models"
	tools_v1 "github.com/schemas/mcp-server/tools/v1"
	tools_tags "github.com/schemas/mcp-server/tools/tags"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_v1.CreateCreateregistryTool(cfg),
		tools_v1.CreateUpdateregistryTool(cfg),
		tools_v1.CreateDeleteregistryTool(cfg),
		tools_v1.CreateDescriberegistryTool(cfg),
		tools_v1.CreateDescribecodebindingTool(cfg),
		tools_v1.CreatePutcodebindingTool(cfg),
		tools_v1.CreateGetcodebindingsourceTool(cfg),
		tools_v1.CreateDeleteresourcepolicyTool(cfg),
		tools_v1.CreateGetresourcepolicyTool(cfg),
		tools_v1.CreatePutresourcepolicyTool(cfg),
		tools_tags.CreateUntagresourceTool(cfg),
		tools_v1.CreateListdiscoverersTool(cfg),
		tools_v1.CreateCreatediscovererTool(cfg),
		tools_v1.CreateDeleteschemaversionTool(cfg),
		tools_v1.CreateDeletediscovererTool(cfg),
		tools_v1.CreateDescribediscovererTool(cfg),
		tools_v1.CreateUpdatediscovererTool(cfg),
		tools_v1.CreateExportschemaTool(cfg),
		tools_v1.CreateStopdiscovererTool(cfg),
		tools_tags.CreateListtagsforresourceTool(cfg),
		tools_tags.CreateTagresourceTool(cfg),
		tools_v1.CreateListschemasTool(cfg),
		tools_v1.CreateStartdiscovererTool(cfg),
		tools_v1.CreateListregistriesTool(cfg),
		tools_v1.CreateDeleteschemaTool(cfg),
		tools_v1.CreateDescribeschemaTool(cfg),
		tools_v1.CreateCreateschemaTool(cfg),
		tools_v1.CreateUpdateschemaTool(cfg),
		tools_v1.CreateSearchschemasTool(cfg),
		tools_v1.CreateListschemaversionsTool(cfg),
		tools_v1.CreateGetdiscoveredschemaTool(cfg),
	}
}
