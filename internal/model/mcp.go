package model

import (
	"time"
)

// MCP represents the metadata structure for MCP (Model Container Platform)
type MCP struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Version     string            `json:"version"`
	Tags        []string          `json:"tags"`
	Labels      map[string]string `json:"labels"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Status      string            `json:"status"`
	Source      string            `json:"source"` // 数据源标识
	// 可以根据实际需要添加更多字段
}

// MCPCollection represents a collection of MCP metadata
type MCPCollection struct {
	Items []MCP `json:"items"`
	Total int   `json:"total"`
}
