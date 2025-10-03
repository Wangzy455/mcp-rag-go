package datasource

import (
	"fmt"
)

// DataSourceFactory 是数据源工厂接口
type DataSourceFactory interface {
	CreateDataSource(config map[string]interface{}) (DataSource, error)
}

var (
	factories = make(map[string]DataSourceFactory)
)

// RegisterFactory 注册数据源工厂
func RegisterFactory(name string, factory DataSourceFactory) {
	factories[name] = factory
}

// CreateDataSource 创建数据源实例
func CreateDataSource(name string, config map[string]interface{}) (DataSource, error) {
	factory, exists := factories[name]
	if !exists {
		return nil, fmt.Errorf("data source factory '%s' not registered", name)
	}
	return factory.CreateDataSource(config)
}

// GetRegisteredFactories 获取所有已注册的工厂
func GetRegisteredFactories() []string {
	keys := make([]string, 0, len(factories))
	for k := range factories {
		keys = append(keys, k)
	}
	return keys
}
