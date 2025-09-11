package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// LoadConfig 加载配置文件
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析YAML配置失败: %w", err)
	}

	// 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	return &config, nil
}

// validateConfig 验证配置有效性
func validateConfig(config *Config) error {
	if len(config.Routes) == 0 {
		return fmt.Errorf("至少需要配置一个路由")
	}

	for i, route := range config.Routes {
		if route.Name == "" {
			return fmt.Errorf("路由配置[%d]: 名称不能为空", i)
		}
		if route.Listen == "" {
			return fmt.Errorf("路由配置[%d]: 监听地址不能为空", i)
		}
		if route.Target == "" {
			return fmt.Errorf("路由配置[%d]: 目标主机不能为空", i)
		}

		// 验证路由规则
		for j, rule := range route.Rules {
			if rule.Path == "" {
				return fmt.Errorf("路由配置[%s] 规则[%d]: 路径不能为空", route.Name, j)
			}
		}
	}

	return nil
}

// GetDefaultServerConfig 获取默认服务器配置
func GetDefaultServerConfig() *ServerConfig {
	return &ServerConfig{
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}