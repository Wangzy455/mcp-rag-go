package router

import (
	"fmt"
	"mcp-rag-go/internal/datasource"
	"mcp-rag-go/internal/model"
	"mcp-rag-go/internal/rag"
)

// SmartRouter 智能路由
type SmartRouter struct {
	factories map[string]datasource.DataSourceFactory
	ragEngine *rag.RAG
}

// NewSmartRouter 创建新的智能路由实例
func NewSmartRouter() *SmartRouter {
	return &SmartRouter{
		factories: make(map[string]datasource.DataSourceFactory),
		ragEngine: rag.NewRAG(),
	}
}

// RegisterDataSourceFactory 注册数据源工厂
func (sr *SmartRouter) RegisterDataSourceFactory(name string, factory datasource.DataSourceFactory) {
	datasource.RegisterFactory(name, factory)
}

// FetchMetadataFromAllSources 从所有已注册的数据源获取元数据
func (sr *SmartRouter) FetchMetadataFromAllSources() ([]model.MCP, error) {
	var allMCPs []model.MCP

	// 在实际实现中，这里应该遍历所有已注册的数据源
	// 这里只是一个示例框架
	fmt.Println("Fetching metadata from all registered data sources...")

	return allMCPs, nil
}

// IndexAllMetadata 获取所有元数据并将其索引到RAG引擎中
func (sr *SmartRouter) IndexAllMetadata() error {
	mcps, err := sr.FetchMetadataFromAllSources()
	if err != nil {
		return fmt.Errorf("failed to fetch metadata: %w", err)
	}

	for _, mcp := range mcps {
		err := sr.ragEngine.Index(mcp)
		if err != nil {
			return fmt.Errorf("failed to index MCP %s: %w", mcp.ID, err)
		}
	}

	return nil
}

// Search 使用RAG引擎搜索相关的MCP元数据
func (sr *SmartRouter) Search(query string, limit int) ([]model.MCP, error) {
	return sr.ragEngine.Search(query, limit)
}

// Filter 根据条件过滤MCP元数据
func (sr *SmartRouter) Filter(mcps []model.MCP, conditions map[string]interface{}) []model.MCP {
	return sr.ragEngine.Filter(mcps, conditions)
}
