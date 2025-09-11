package proxy

import (
	"net/http"
	"strings"

	"router-forward/internal/config"
)

// HeaderProcessor 请求头处理器
type HeaderProcessor struct {
	globalHeaders config.HeaderConfig
}

// NewHeaderProcessor 创建请求头处理器
func NewHeaderProcessor(globalHeaders config.HeaderConfig) *HeaderProcessor {
	return &HeaderProcessor{
		globalHeaders: globalHeaders,
	}
}

// ProcessHeaders 处理请求头
func (h *HeaderProcessor) ProcessHeaders(req *http.Request, rule *config.Rule, clientIP string) {
	// 如果规则禁用全局头配置，只使用规则自身的头配置
	if rule != nil && rule.DisableGlobalHeaders {
		h.applyRuleHeaders(req, rule)
		return
	}

	// 先应用全局头配置
	h.applyGlobalHeaders(req, clientIP)

	// 再应用规则特定的头配置（优先级更高）
	if rule != nil {
		h.applyRuleHeaders(req, rule)
	}
}

// applyGlobalHeaders 应用全局头配置
func (h *HeaderProcessor) applyGlobalHeaders(req *http.Request, clientIP string) {
	// 添加请求头
	for key, value := range h.globalHeaders.Add {
		// 替换变量
		value = strings.ReplaceAll(value, "$remote_addr", clientIP)
		value = strings.ReplaceAll(value, "$request_id", generateRequestID())
		req.Header.Set(key, value)
	}

	// 删除请求头
	for _, key := range h.globalHeaders.Remove {
		req.Header.Del(key)
	}
}

// applyRuleHeaders 应用规则特定的头配置
func (h *HeaderProcessor) applyRuleHeaders(req *http.Request, rule *config.Rule) {
	// 添加请求头
	for key, value := range rule.Headers.Add {
		// 替换变量
		value = strings.ReplaceAll(value, "$remote_addr", getClientIP(req))
		value = strings.ReplaceAll(value, "$request_id", generateRequestID())
		req.Header.Set(key, value)
	}

	// 删除请求头
	for _, key := range rule.Headers.Remove {
		req.Header.Del(key)
	}
}

// getClientIP 获取客户端IP
func getClientIP(req *http.Request) string {
	// 优先从 X-Forwarded-For 获取
	xff := req.Header.Get("X-Forwarded-For")
	if xff != "" {
		// 取第一个IP
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}

	// 其次从 X-Real-IP 获取
	xri := req.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}

	// 最后使用 RemoteAddr
	ip := req.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	return "req_" + generateRandomString(8)
}

// generateRandomString 生成随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[i%len(charset)]
	}
	return string(b)
}