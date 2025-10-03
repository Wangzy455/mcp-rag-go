package main

import (
	"log"
	"mcp-rag-go/internal/datasource/mock"
	"mcp-rag-go/internal/router"
)

func main() {
	// 创建智能路由实例
	smartRouter := router.NewSmartRouter()

	// 注册数据源工厂
	smartRouter.RegisterDataSourceFactory("mock", mock.NewMockDataSourceFactory())

	// 示例：获取并索引所有元数据
	err := smartRouter.IndexAllMetadata()
	if err != nil {
		log.Fatalf("Failed to index metadata: %v", err)
	}

	log.Println("Smart router initialized successfully")
}
