package proxy

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"router-forward/internal/config"
	"router-forward/internal/logger"
	"router-forward/internal/router"
)

// Handler 代理处理器
type Handler struct {
	routeConfig *config.RouteConfig
	matcher     *router.Matcher
	headerProc  *HeaderProcessor
	httpClient  *http.Client
}

// NewHandler 创建代理处理器
func NewHandler(routeConfig *config.RouteConfig) *Handler {
	return &Handler{
		routeConfig: routeConfig,
		matcher:     router.NewMatcher(routeConfig),
		headerProc:  NewHeaderProcessor(routeConfig.Headers),
		httpClient:  createHTTPClient(routeConfig),
	}
}

// ServeHTTP 处理HTTP请求
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := generateRequestID()
	
	// 获取客户端IP
	clientIP := getClientIP(r)
	
	logger.Info("[请求开始] %s %s %s 客户端IP: %s 请求ID: %s", r.Method, r.URL.Path, r.Proto, clientIP, requestID)

	// 匹配路由规则
	rule, matched := h.matcher.Match(r.URL.Path)
	if matched {
		logger.Debug("[请求ID: %s] 匹配到规则: path=%s, host=%s, disable=%v, disableProxy=%v",
			requestID, rule.Path, rule.Host, rule.Disable, rule.DisableProxy)
	} else {
		logger.Debug("[请求ID: %s] 未匹配到特定规则，使用默认配置", requestID)
	}

	// 构建目标URL
	targetURL := h.matcher.BuildTargetURL(rule, r.URL.Path)
	if targetURL == "" {
		// 路由被禁用
		logger.Warn("[请求ID: %s] 路由被禁用，返回404: %s", requestID, r.URL.Path)
		http.Error(w, "Route disabled", http.StatusNotFound)
		return
	}
	
	logger.Debug("[请求ID: %s] 目标URL: %s", requestID, targetURL)

	// 解析目标URL
	target, err := url.Parse(targetURL)
	if err != nil {
		logger.Error("[请求ID: %s] 目标URL解析失败: %v", requestID, err)
		http.Error(w, fmt.Sprintf("Invalid target URL: %v", err), http.StatusInternalServerError)
		return
	}

	// 创建代理请求
	proxyReq, err := h.createProxyRequest(r, target)
	if err != nil {
		logger.Error("[请求ID: %s] 创建代理请求失败: %v", requestID, err)
		http.Error(w, fmt.Sprintf("Failed to create proxy request: %v", err), http.StatusInternalServerError)
		return
	}

	// 处理请求头
	logger.Debug("[请求ID: %s] 开始处理请求头", requestID)
	h.headerProc.ProcessHeaders(proxyReq, rule, clientIP)

	// 检查是否禁用代理
	if h.matcher.IsProxyDisabled(rule) {
		// 直接转发，不使用配置的代理
		logger.Debug("[请求ID: %s] 代理被禁用，直接转发", requestID)
		h.directForward(w, proxyReq, requestID, startTime)
		return
	}

	// 正常转发（使用配置的代理）
	logger.Debug("[请求ID: %s] 使用代理转发", requestID)
	h.directForward(w, proxyReq, requestID, startTime)
}

// createProxyRequest 创建代理请求
func (h *Handler) createProxyRequest(originalReq *http.Request, target *url.URL) (*http.Request, error) {
	logger.Debug("创建代理请求: %s %s", originalReq.Method, target.String())

	// 读取请求体
	var body io.Reader
	if originalReq.Body != nil {
		bodyBytes, err := io.ReadAll(originalReq.Body)
		if err != nil {
			logger.Error("读取请求体失败: %v", err)
			return nil, fmt.Errorf("读取请求体失败: %w", err)
		}
		// 重新设置原始请求的Body，以便后续使用
		originalReq.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		body = bytes.NewReader(bodyBytes)
		logger.Debug("请求体大小: %d 字节", len(bodyBytes))
	}

	// 创建新的请求
	proxyReq, err := http.NewRequest(originalReq.Method, target.String(), body)
	if err != nil {
		logger.Error("创建HTTP请求失败: %v", err)
		return nil, err
	}

	// 复制原始请求头
	logger.Debug("复制原始请求头，共 %d 个", len(originalReq.Header))
	for key, values := range originalReq.Header {
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// 设置主机头
	proxyReq.Host = target.Host

	// 处理代理认证
	if h.routeConfig.Proxy != nil && h.routeConfig.Proxy.Username != "" {
		logger.Debug("设置代理认证: %s", h.routeConfig.Proxy.Username)
		proxyReq.SetBasicAuth(h.routeConfig.Proxy.Username, h.routeConfig.Proxy.Password)
	}

	logger.Debug("代理请求创建成功")
	return proxyReq, nil
}

// directForward 直接转发（不使用代理）
func (h *Handler) directForward(w http.ResponseWriter, proxyReq *http.Request, requestID string, startTime time.Time) {
	logger.Debug("[请求ID: %s] 开始转发请求到: %s", requestID, proxyReq.URL.String())

	// 设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	proxyReq = proxyReq.WithContext(ctx)

	// 执行请求
	resp, err := h.httpClient.Do(proxyReq)
	if err != nil {
		logger.Error("[请求ID: %s] 请求执行失败: %v", requestID, err)
		http.Error(w, fmt.Sprintf("Request failed: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	duration := time.Since(startTime)
	logger.Info("[请求ID: %s] 请求完成，状态码: %d, 耗时: %v", requestID, resp.StatusCode, duration)

	// 复制响应头
	logger.Debug("[请求ID: %s] 复制响应头，共 %d 个", requestID, len(resp.Header))
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// 设置状态码
	w.WriteHeader(resp.StatusCode)

	// 立即刷新响应头
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	// 复制响应体，使用缓冲区避免阻塞
	buf := make([]byte, 32*1024) // 32KB 缓冲区
	_, err = io.CopyBuffer(w, resp.Body, buf)
	if err != nil {
		// 记录错误，但不需要返回错误给客户端
		logger.Error("[请求ID: %s] 复制响应体失败: %v", requestID, err)
	} else {
		logger.Debug("[请求ID: %s] 响应体复制成功", requestID)
	}
}

// createHTTPClient 创建HTTP客户端
func createHTTPClient(routeConfig *config.RouteConfig) *http.Client {
	logger.Debug("创建HTTP客户端，路由: %s", routeConfig.Name)
	
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}

	// 如果配置了代理，设置代理
	if routeConfig.Proxy != nil && routeConfig.Proxy.Addr != "" {
		logger.Debug("路由[%s] 配置代理: %s", routeConfig.Name, routeConfig.Proxy.Addr)
		proxyURL, err := url.Parse(routeConfig.Proxy.Addr)
		if err != nil {
			logger.Error("路由[%s] 代理地址解析失败: %v", routeConfig.Name, err)
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
			logger.Debug("路由[%s] 代理设置成功", routeConfig.Name)
		}
	}

	// 设置超时时间，默认10分钟
	timeout := 10 * time.Minute
	if routeConfig.Timeout > 0 {
		timeout = routeConfig.Timeout
	}
	
	logger.Debug("路由[%s] HTTP客户端超时时间: %v", routeConfig.Name, timeout)

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}
	
	logger.Debug("路由[%s] HTTP客户端创建成功", routeConfig.Name)
	return client
}
