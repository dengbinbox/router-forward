package config

import "time"

// Config 主配置结构
type Config struct {
	Routes []RouteConfig `yaml:"routes"`
}

// RouteConfig 路由配置
type RouteConfig struct {
	Name         string        `yaml:"name"`
	Listen       string        `yaml:"listen"`
	Target       string        `yaml:"target"`
	Headers      HeaderConfig  `yaml:"headers"`
	Proxy        *ProxyConfig  `yaml:"proxy"`
	Rules        []Rule        `yaml:"rules"`
	Timeout      time.Duration `yaml:"timeout"`
}

// HeaderConfig 请求头配置
type HeaderConfig struct {
	Add    map[string]string `yaml:"add"`
	Remove []string          `yaml:"remove"`
}

// ProxyConfig 代理配置
type ProxyConfig struct {
	Addr     string `yaml:"addr"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// Rule 路由规则
type Rule struct {
	Path                 string       `yaml:"path"`
	Host                 string       `yaml:"host"`
	Router               string       `yaml:"router"`
	Disable              bool         `yaml:"disable"`
	DisableProxy         bool         `yaml:"disableProxy"`
	Headers              HeaderConfig `yaml:"headers"`
	DisableGlobalHeaders bool         `yaml:"disable_global_headers"`
}

// ServerConfig HTTP服务器配置
type ServerConfig struct {
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}