package router

import (
	"strings"

	"router-forward/internal/config"
)

// Matcher 路由匹配器
type Matcher struct {
	routeConfig *config.RouteConfig
	ruleMap     map[string]*config.Rule
}

// NewMatcher 创建路由匹配器
func NewMatcher(routeConfig *config.RouteConfig) *Matcher {
	matcher := &Matcher{
		routeConfig: routeConfig,
		ruleMap:     make(map[string]*config.Rule),
	}

	// 构建规则映射
	for i := range routeConfig.Rules {
		rule := &routeConfig.Rules[i]
		matcher.ruleMap[rule.Path] = rule
	}

	return matcher
}

// Match 匹配路由
func (m *Matcher) Match(path string) (*config.Rule, bool) {
	// 精确匹配
	if rule, exists := m.ruleMap[path]; exists {
		return rule, true
	}

	// 前缀匹配（如果没有精确匹配）
	for _, rule := range m.routeConfig.Rules {
		if strings.HasPrefix(path, rule.Path) {
			return &rule, true
		}
	}

	return nil, false
}

// BuildTargetURL 构建目标URL
func (m *Matcher) BuildTargetURL(rule *config.Rule, originalPath string) string {
	if rule == nil {
		// 使用默认目标主机和原始路径
		return m.routeConfig.Target + originalPath
	}

	// 如果规则被禁用，返回空字符串
	if rule.Disable {
		return ""
	}
	host := m.routeConfig.Target
	if rule.Host != "" {
		host = rule.Host
	}

	if rule.Router != "" {
		return host + rule.Router
	}
	// 使用默认目标主机和原始路径
	return host + originalPath
}

// IsProxyDisabled 检查是否禁用代理
func (m *Matcher) IsProxyDisabled(rule *config.Rule) bool {
	if rule == nil {
		return false
	}
	return rule.DisableProxy
}

// GetTargetHost 获取目标主机
func (m *Matcher) GetTargetHost(rule *config.Rule) string {
	if rule != nil && rule.Host != "" {
		return rule.Host
	}
	return m.routeConfig.Target
}
