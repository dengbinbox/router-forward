package config

import (
	"fmt"
	"os"
	"time"

	"router-forward/internal/logger"
	"gopkg.in/yaml.v3"
)

// LoadConfig 加载配置文件
func LoadConfig(path string) (*Config, error) {
	logger.Debug("开始读取配置文件: %s", path)
	
	data, err := os.ReadFile(path)
	if err != nil {
		logger.Error("读取配置文件失败: %s, 错误: %v", path, err)
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	
	logger.Debug("配置文件读取成功，大小: %d 字节", len(data))

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		logger.Error("解析YAML配置失败: %v", err)
		return nil, fmt.Errorf("解析YAML配置失败: %w", err)
	}
	
	logger.Debug("YAML配置解析成功")

	// 验证配置
	logger.Debug("开始验证配置...")
	if err := validateConfig(&config); err != nil {
		logger.Error("配置验证失败: %v", err)
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}
	
	logger.Debug("配置验证成功")

	return &config, nil
}

// validateConfig 验证配置有效性
func validateConfig(config *Config) error {
	logger.Debug("开始验证配置结构")
	
	if len(config.Routes) == 0 {
		logger.Error("配置验证失败: 至少需要配置一个路由")
		return fmt.Errorf("至少需要配置一个路由")
	}
	
	logger.Debug("配置包含 %d 个路由", len(config.Routes))

	for i, route := range config.Routes {
		logger.Debug("验证路由[%d]: name=%s, listen=%s, target=%s", i, route.Name, route.Listen, route.Target)
		
		if route.Name == "" {
			logger.Error("路由配置[%d]: 名称不能为空", i)
			return fmt.Errorf("路由配置[%d]: 名称不能为空", i)
		}
		if route.Listen == "" {
			logger.Error("路由配置[%s]: 监听地址不能为空", route.Name)
			return fmt.Errorf("路由配置[%d]: 监听地址不能为空", i)
		}
		if route.Target == "" {
			logger.Error("路由配置[%s]: 目标主机不能为空", route.Name)
			return fmt.Errorf("路由配置[%d]: 目标主机不能为空", i)
		}

		// 验证路由规则
		logger.Debug("路由[%s] 包含 %d 个规则", route.Name, len(route.Rules))
		for j, rule := range route.Rules {
			if rule.Path == "" {
				logger.Error("路由配置[%s] 规则[%d]: 路径不能为空", route.Name, j)
				return fmt.Errorf("路由配置[%s] 规则[%d]: 路径不能为空", route.Name, j)
			}
			logger.Debug("规则[%d]: path=%s, host=%s, disable=%v, disableProxy=%v", j, rule.Path, rule.Host, rule.Disable, rule.DisableProxy)
		}
	}
	
	logger.Debug("配置验证通过")

	return nil
}

// GetDefaultServerConfig 获取默认服务器配置
func GetDefaultServerConfig() *ServerConfig {
	config := &ServerConfig{
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	
	logger.Debug("获取默认服务器配置: ReadTimeout=%v, WriteTimeout=%v, IdleTimeout=%v",
		config.ReadTimeout, config.WriteTimeout, config.IdleTimeout)
	
	return config
}