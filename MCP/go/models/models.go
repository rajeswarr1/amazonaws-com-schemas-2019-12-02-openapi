package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// DeleteDiscovererRequest represents the DeleteDiscovererRequest schema from the OpenAPI specification
type DeleteDiscovererRequest struct {
}

// DescribeRegistryRequest represents the DescribeRegistryRequest schema from the OpenAPI specification
type DescribeRegistryRequest struct {
}

// StartDiscovererRequest represents the StartDiscovererRequest schema from the OpenAPI specification
type StartDiscovererRequest struct {
}

// ListTagsForResourceRequest represents the ListTagsForResourceRequest schema from the OpenAPI specification
type ListTagsForResourceRequest struct {
}

// ListRegistriesRequest represents the ListRegistriesRequest schema from the OpenAPI specification
type ListRegistriesRequest struct {
}

// DeleteResourcePolicyRequest represents the DeleteResourcePolicyRequest schema from the OpenAPI specification
type DeleteResourcePolicyRequest struct {
}

// UpdateRegistryResponse represents the UpdateRegistryResponse schema from the OpenAPI specification
type UpdateRegistryResponse struct {
	Registryname interface{} `json:"RegistryName,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Registryarn interface{} `json:"RegistryArn,omitempty"`
}

// SearchSchemasResponse represents the SearchSchemasResponse schema from the OpenAPI specification
type SearchSchemasResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Schemas interface{} `json:"Schemas,omitempty"`
}

// ListSchemaVersionsRequest represents the ListSchemaVersionsRequest schema from the OpenAPI specification
type ListSchemaVersionsRequest struct {
}

// UpdateSchemaResponse represents the UpdateSchemaResponse schema from the OpenAPI specification
type UpdateSchemaResponse struct {
	Versioncreateddate interface{} `json:"VersionCreatedDate,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Lastmodified interface{} `json:"LastModified,omitempty"`
	Schemaarn interface{} `json:"SchemaArn,omitempty"`
	Schemaname interface{} `json:"SchemaName,omitempty"`
	Schemaversion interface{} `json:"SchemaVersion,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
}

// DeleteRegistryRequest represents the DeleteRegistryRequest schema from the OpenAPI specification
type DeleteRegistryRequest struct {
}

// GetResourcePolicyResponse represents the GetResourcePolicyResponse schema from the OpenAPI specification
type GetResourcePolicyResponse struct {
	Policy interface{} `json:"Policy,omitempty"`
	Revisionid interface{} `json:"RevisionId,omitempty"`
}

// TagResourceRequest represents the TagResourceRequest schema from the OpenAPI specification
type TagResourceRequest struct {
	Tags interface{} `json:"Tags"`
}

// ListSchemasResponse represents the ListSchemasResponse schema from the OpenAPI specification
type ListSchemasResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Schemas interface{} `json:"Schemas,omitempty"`
}

// UpdateRegistryRequest represents the UpdateRegistryRequest schema from the OpenAPI specification
type UpdateRegistryRequest struct {
	Description interface{} `json:"Description,omitempty"`
}

// Tags represents the Tags schema from the OpenAPI specification
type Tags struct {
}

// PutResourcePolicyRequest represents the PutResourcePolicyRequest schema from the OpenAPI specification
type PutResourcePolicyRequest struct {
	Policy interface{} `json:"Policy"`
	Revisionid interface{} `json:"RevisionId,omitempty"`
}

// DeleteSchemaRequest represents the DeleteSchemaRequest schema from the OpenAPI specification
type DeleteSchemaRequest struct {
}

// PutResourcePolicyResponse represents the PutResourcePolicyResponse schema from the OpenAPI specification
type PutResourcePolicyResponse struct {
	Policy interface{} `json:"Policy,omitempty"`
	Revisionid interface{} `json:"RevisionId,omitempty"`
}

// UntagResourceRequest represents the UntagResourceRequest schema from the OpenAPI specification
type UntagResourceRequest struct {
}

// GetDiscoveredSchemaResponse represents the GetDiscoveredSchemaResponse schema from the OpenAPI specification
type GetDiscoveredSchemaResponse struct {
	Content interface{} `json:"Content,omitempty"`
}

// SearchSchemasRequest represents the SearchSchemasRequest schema from the OpenAPI specification
type SearchSchemasRequest struct {
}

// UpdateDiscovererRequest represents the UpdateDiscovererRequest schema from the OpenAPI specification
type UpdateDiscovererRequest struct {
	Crossaccount interface{} `json:"CrossAccount,omitempty"`
	Description interface{} `json:"Description,omitempty"`
}

// CreateDiscovererRequest represents the CreateDiscovererRequest schema from the OpenAPI specification
type CreateDiscovererRequest struct {
	Tags interface{} `json:"Tags,omitempty"`
	Crossaccount interface{} `json:"CrossAccount,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Sourcearn interface{} `json:"SourceArn"`
}

// DescribeRegistryResponse represents the DescribeRegistryResponse schema from the OpenAPI specification
type DescribeRegistryResponse struct {
	Tags interface{} `json:"Tags,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Registryarn interface{} `json:"RegistryArn,omitempty"`
	Registryname interface{} `json:"RegistryName,omitempty"`
}

// ListDiscoverersRequest represents the ListDiscoverersRequest schema from the OpenAPI specification
type ListDiscoverersRequest struct {
}

// SchemaVersionSummary represents the SchemaVersionSummary schema from the OpenAPI specification
type SchemaVersionSummary struct {
	Schemaname interface{} `json:"SchemaName,omitempty"`
	Schemaversion interface{} `json:"SchemaVersion,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
	Schemaarn interface{} `json:"SchemaArn,omitempty"`
}

// UpdateDiscovererResponse represents the UpdateDiscovererResponse schema from the OpenAPI specification
type UpdateDiscovererResponse struct {
	State interface{} `json:"State,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Crossaccount interface{} `json:"CrossAccount,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Discovererarn interface{} `json:"DiscovererArn,omitempty"`
	Discovererid interface{} `json:"DiscovererId,omitempty"`
	Sourcearn interface{} `json:"SourceArn,omitempty"`
}

// DescribeSchemaResponse represents the DescribeSchemaResponse schema from the OpenAPI specification
type DescribeSchemaResponse struct {
	Tags interface{} `json:"Tags,omitempty"`
	Versioncreateddate interface{} `json:"VersionCreatedDate,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Lastmodified interface{} `json:"LastModified,omitempty"`
	Schemaname interface{} `json:"SchemaName,omitempty"`
	Schemaversion interface{} `json:"SchemaVersion,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
	Content interface{} `json:"Content,omitempty"`
	Schemaarn interface{} `json:"SchemaArn,omitempty"`
}

// DeleteSchemaVersionRequest represents the DeleteSchemaVersionRequest schema from the OpenAPI specification
type DeleteSchemaVersionRequest struct {
}

// GetCodeBindingSourceResponse represents the GetCodeBindingSourceResponse schema from the OpenAPI specification
type GetCodeBindingSourceResponse struct {
	Body string `json:"Body,omitempty"`
}

// CreateRegistryResponse represents the CreateRegistryResponse schema from the OpenAPI specification
type CreateRegistryResponse struct {
	Registryname interface{} `json:"RegistryName,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Registryarn interface{} `json:"RegistryArn,omitempty"`
}

// StopDiscovererRequest represents the StopDiscovererRequest schema from the OpenAPI specification
type StopDiscovererRequest struct {
}

// GetCodeBindingSourceRequest represents the GetCodeBindingSourceRequest schema from the OpenAPI specification
type GetCodeBindingSourceRequest struct {
}

// CreateDiscovererResponse represents the CreateDiscovererResponse schema from the OpenAPI specification
type CreateDiscovererResponse struct {
	Description interface{} `json:"Description,omitempty"`
	Discovererarn interface{} `json:"DiscovererArn,omitempty"`
	Discovererid interface{} `json:"DiscovererId,omitempty"`
	Sourcearn interface{} `json:"SourceArn,omitempty"`
	State interface{} `json:"State,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Crossaccount interface{} `json:"CrossAccount,omitempty"`
}

// GetDiscoveredSchemaRequest represents the GetDiscoveredSchemaRequest schema from the OpenAPI specification
type GetDiscoveredSchemaRequest struct {
	Events interface{} `json:"Events"`
	TypeField interface{} `json:"Type"`
}

// CreateSchemaRequest represents the CreateSchemaRequest schema from the OpenAPI specification
type CreateSchemaRequest struct {
	Description interface{} `json:"Description,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	TypeField interface{} `json:"Type"`
	Content interface{} `json:"Content"`
}

// DiscovererSummary represents the DiscovererSummary schema from the OpenAPI specification
type DiscovererSummary struct {
	Discovererid interface{} `json:"DiscovererId,omitempty"`
	Sourcearn interface{} `json:"SourceArn,omitempty"`
	State interface{} `json:"State,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Crossaccount interface{} `json:"CrossAccount,omitempty"`
	Discovererarn interface{} `json:"DiscovererArn,omitempty"`
}

// CreateSchemaResponse represents the CreateSchemaResponse schema from the OpenAPI specification
type CreateSchemaResponse struct {
	Lastmodified interface{} `json:"LastModified,omitempty"`
	Schemaarn interface{} `json:"SchemaArn,omitempty"`
	Schemaname interface{} `json:"SchemaName,omitempty"`
	Schemaversion interface{} `json:"SchemaVersion,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
	Versioncreateddate interface{} `json:"VersionCreatedDate,omitempty"`
	Description interface{} `json:"Description,omitempty"`
}

// StartDiscovererResponse represents the StartDiscovererResponse schema from the OpenAPI specification
type StartDiscovererResponse struct {
	Discovererid interface{} `json:"DiscovererId,omitempty"`
	State interface{} `json:"State,omitempty"`
}

// CreateRegistryRequest represents the CreateRegistryRequest schema from the OpenAPI specification
type CreateRegistryRequest struct {
	Description interface{} `json:"Description,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
}

// DescribeDiscovererResponse represents the DescribeDiscovererResponse schema from the OpenAPI specification
type DescribeDiscovererResponse struct {
	Crossaccount interface{} `json:"CrossAccount,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Discovererarn interface{} `json:"DiscovererArn,omitempty"`
	Discovererid interface{} `json:"DiscovererId,omitempty"`
	Sourcearn interface{} `json:"SourceArn,omitempty"`
	State interface{} `json:"State,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
}

// ListDiscoverersResponse represents the ListDiscoverersResponse schema from the OpenAPI specification
type ListDiscoverersResponse struct {
	Discoverers interface{} `json:"Discoverers,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// SearchSchemaSummary represents the SearchSchemaSummary schema from the OpenAPI specification
type SearchSchemaSummary struct {
	Schemaversions interface{} `json:"SchemaVersions,omitempty"`
	Registryname interface{} `json:"RegistryName,omitempty"`
	Schemaarn interface{} `json:"SchemaArn,omitempty"`
	Schemaname interface{} `json:"SchemaName,omitempty"`
}

// ExportSchemaRequest represents the ExportSchemaRequest schema from the OpenAPI specification
type ExportSchemaRequest struct {
}

// ListRegistriesResponse represents the ListRegistriesResponse schema from the OpenAPI specification
type ListRegistriesResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Registries interface{} `json:"Registries,omitempty"`
}

// SchemaSummary represents the SchemaSummary schema from the OpenAPI specification
type SchemaSummary struct {
	Schemaarn interface{} `json:"SchemaArn,omitempty"`
	Schemaname interface{} `json:"SchemaName,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Versioncount interface{} `json:"VersionCount,omitempty"`
	Lastmodified interface{} `json:"LastModified,omitempty"`
}

// DescribeSchemaRequest represents the DescribeSchemaRequest schema from the OpenAPI specification
type DescribeSchemaRequest struct {
}

// DescribeCodeBindingRequest represents the DescribeCodeBindingRequest schema from the OpenAPI specification
type DescribeCodeBindingRequest struct {
}

// SearchSchemaVersionSummary represents the SearchSchemaVersionSummary schema from the OpenAPI specification
type SearchSchemaVersionSummary struct {
	Schemaversion interface{} `json:"SchemaVersion,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
	Createddate interface{} `json:"CreatedDate,omitempty"`
}

// ExportSchemaResponse represents the ExportSchemaResponse schema from the OpenAPI specification
type ExportSchemaResponse struct {
	Schemaversion string `json:"SchemaVersion,omitempty"`
	TypeField string `json:"Type,omitempty"`
	Content string `json:"Content,omitempty"`
	Schemaarn string `json:"SchemaArn,omitempty"`
	Schemaname string `json:"SchemaName,omitempty"`
}

// DescribeCodeBindingResponse represents the DescribeCodeBindingResponse schema from the OpenAPI specification
type DescribeCodeBindingResponse struct {
	Creationdate interface{} `json:"CreationDate,omitempty"`
	Lastmodified interface{} `json:"LastModified,omitempty"`
	Schemaversion interface{} `json:"SchemaVersion,omitempty"`
	Status interface{} `json:"Status,omitempty"`
}

// PutCodeBindingResponse represents the PutCodeBindingResponse schema from the OpenAPI specification
type PutCodeBindingResponse struct {
	Schemaversion interface{} `json:"SchemaVersion,omitempty"`
	Status interface{} `json:"Status,omitempty"`
	Creationdate interface{} `json:"CreationDate,omitempty"`
	Lastmodified interface{} `json:"LastModified,omitempty"`
}

// DescribeDiscovererRequest represents the DescribeDiscovererRequest schema from the OpenAPI specification
type DescribeDiscovererRequest struct {
}

// ListSchemaVersionsResponse represents the ListSchemaVersionsResponse schema from the OpenAPI specification
type ListSchemaVersionsResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Schemaversions interface{} `json:"SchemaVersions,omitempty"`
}

// ListSchemasRequest represents the ListSchemasRequest schema from the OpenAPI specification
type ListSchemasRequest struct {
}

// ListTagsForResourceResponse represents the ListTagsForResourceResponse schema from the OpenAPI specification
type ListTagsForResourceResponse struct {
	Tags interface{} `json:"Tags,omitempty"`
}

// GetResourcePolicyRequest represents the GetResourcePolicyRequest schema from the OpenAPI specification
type GetResourcePolicyRequest struct {
}

// UpdateSchemaRequest represents the UpdateSchemaRequest schema from the OpenAPI specification
type UpdateSchemaRequest struct {
	TypeField interface{} `json:"Type,omitempty"`
	Clienttokenid interface{} `json:"ClientTokenId,omitempty"`
	Content interface{} `json:"Content,omitempty"`
	Description interface{} `json:"Description,omitempty"`
}

// StopDiscovererResponse represents the StopDiscovererResponse schema from the OpenAPI specification
type StopDiscovererResponse struct {
	Discovererid interface{} `json:"DiscovererId,omitempty"`
	State interface{} `json:"State,omitempty"`
}

// PutCodeBindingRequest represents the PutCodeBindingRequest schema from the OpenAPI specification
type PutCodeBindingRequest struct {
}

// RegistrySummary represents the RegistrySummary schema from the OpenAPI specification
type RegistrySummary struct {
	Registryname interface{} `json:"RegistryName,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Registryarn interface{} `json:"RegistryArn,omitempty"`
}
