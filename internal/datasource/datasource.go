package datasource

import (
	"mcp-rag-go/internal/model"
)

// DataSource 定义了数据源的抽象接口
type DataSource interface {
	GetName() string

	// FetchMetadata 从数据源获取MCP元数据
	FetchMetadata() ([]model.MCP, error)

	// GetMetadataByID 根据ID获取特定的MCP元数据
	GetMetadataByID(id string) (*model.MCP, error)

	// HealthCheck 检查数据源连接状态
	HealthCheck() error
}
