package proxy

import (
	"net/http"
	"strings"

	"router-forward/internal/config"
	"router-forward/internal/logger"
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
	logger.Debug("开始处理请求头，客户端IP: %s", clientIP)

	// 如果规则禁用全局头配置，只使用规则自身的头配置
	if rule != nil && rule.DisableGlobalHeaders {
		logger.Debug("规则禁用全局头配置，只应用规则特定头")
		h.applyRuleHeaders(req, rule)
		return
	}

	// 先应用全局头配置
	logger.Debug("应用全局头配置")
	h.applyGlobalHeaders(req, clientIP)

	// 再应用规则特定的头配置（优先级更高）
	if rule != nil {
		logger.Debug("应用规则特定头配置")
		h.applyRuleHeaders(req, rule)
	}
	
	logger.Debug("请求头处理完成")
}

// applyGlobalHeaders 应用全局头配置
func (h *HeaderProcessor) applyGlobalHeaders(req *http.Request, clientIP string) {
	logger.Debug("应用全局头配置，共 %d 个添加头，%d 个删除头",
		len(h.globalHeaders.Add), len(h.globalHeaders.Remove))

	// 添加请求头
	for key, value := range h.globalHeaders.Add {
		originalValue := value
		// 替换变量
		value = strings.ReplaceAll(value, "$remote_addr", clientIP)
		value = strings.ReplaceAll(value, "$request_id", generateRequestID())
		req.Header.Set(key, value)
		logger.Debug("添加全局头: %s: %s (原始值: %s)", key, value, originalValue)
	}

	// 删除请求头
	for _, key := range h.globalHeaders.Remove {
		req.Header.Del(key)
		logger.Debug("删除全局头: %s", key)
	}
	
	logger.Debug("全局头配置应用完成")
}

// applyRuleHeaders 应用规则特定的头配置
func (h *HeaderProcessor) applyRuleHeaders(req *http.Request, rule *config.Rule) {
	logger.Debug("应用规则特定头配置，规则路径: %s, 共 %d 个添加头，%d 个删除头",
		rule.Path, len(rule.Headers.Add), len(rule.Headers.Remove))

	// 添加请求头
	for key, value := range rule.Headers.Add {
		originalValue := value
		// 替换变量
		value = strings.ReplaceAll(value, "$remote_addr", getClientIP(req))
		value = strings.ReplaceAll(value, "$request_id", generateRequestID())
		req.Header.Set(key, value)
		logger.Debug("添加规则头: %s: %s (原始值: %s)", key, value, originalValue)
	}

	// 删除请求头
	for _, key := range rule.Headers.Remove {
		req.Header.Del(key)
		logger.Debug("删除规则头: %s", key)
	}
	
	logger.Debug("规则特定头配置应用完成")
}

// getClientIP 获取客户端IP
func getClientIP(req *http.Request) string {
	// 优先从 X-Forwarded-For 获取
	xff := req.Header.Get("X-Forwarded-For")
	if xff != "" {
		// 取第一个IP
		parts := strings.Split(xff, ",")
		ip := strings.TrimSpace(parts[0])
		logger.Debug("从X-Forwarded-For获取客户端IP: %s (原始值: %s)", ip, xff)
		return ip
	}

	// 其次从 X-Real-IP 获取
	xri := req.Header.Get("X-Real-IP")
	if xri != "" {
		logger.Debug("从X-Real-IP获取客户端IP: %s", xri)
		return xri
	}

	// 最后使用 RemoteAddr
	ip := req.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	logger.Debug("从RemoteAddr获取客户端IP: %s (原始值: %s)", ip, req.RemoteAddr)
	return ip
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	requestID := "req_" + generateRandomString(8)
	logger.Debug("生成请求ID: %s", requestID)
	return requestID
}

// generateRandomString 生成随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[i%len(charset)]
	}
	result := string(b)
	logger.Debug("生成随机字符串: %s (长度: %d)", result, length)
	return result
}