package proxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"router-forward/internal/config"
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
		httpClient:  createHTTPClient(routeConfig.Proxy),
	}
}

// ServeHTTP 处理HTTP请求
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 获取客户端IP
	clientIP := getClientIP(r)

	// 匹配路由规则
	rule, _ := h.matcher.Match(r.URL.Path)

	// 构建目标URL
	targetURL := h.matcher.BuildTargetURL(rule, r.URL.Path)
	if targetURL == "" {
		// 路由被禁用
		http.Error(w, "Route disabled", http.StatusNotFound)
		return
	}

	// 解析目标URL
	target, err := url.Parse(targetURL)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid target URL: %v", err), http.StatusInternalServerError)
		return
	}

	// 创建代理请求
	proxyReq, err := h.createProxyRequest(r, target)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create proxy request: %v", err), http.StatusInternalServerError)
		return
	}

	// 处理请求头
	h.headerProc.ProcessHeaders(proxyReq, rule, clientIP)

	// 检查是否禁用代理
	if h.matcher.IsProxyDisabled(rule) {
		// 直接转发，不使用代理
		h.directForward(w, proxyReq)
		return
	}

	// 使用代理转发
	h.proxyForward(w, proxyReq)
}

// createProxyRequest 创建代理请求
func (h *Handler) createProxyRequest(originalReq *http.Request, target *url.URL) (*http.Request, error) {
	// 创建新的请求
	proxyReq, err := http.NewRequest(originalReq.Method, target.String(), originalReq.Body)
	if err != nil {
		return nil, err
	}

	// 复制原始请求头
	for key, values := range originalReq.Header {
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// 设置主机头
	proxyReq.Host = target.Host

	return proxyReq, nil
}

// directForward 直接转发（不使用代理）
func (h *Handler) directForward(w http.ResponseWriter, proxyReq *http.Request) {
	// 设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	proxyReq = proxyReq.WithContext(ctx)

	// 执行请求
	resp, err := h.httpClient.Do(proxyReq)
	if err != nil {
		http.Error(w, fmt.Sprintf("Request failed: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// 复制响应头
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// 设置状态码
	w.WriteHeader(resp.StatusCode)

	// 复制响应体
	_, err = io.Copy(w, resp.Body)
	if err != nil {
		// 记录错误，但不需要返回错误给客户端
		fmt.Printf("Failed to copy response body: %v\n", err)
	}
}

// proxyForward 使用代理转发
func (h *Handler) proxyForward(w http.ResponseWriter, proxyReq *http.Request) {
	// 这里可以实现更复杂的代理逻辑
	// 目前先使用直接转发
	h.directForward(w, proxyReq)
}

// createHTTPClient 创建HTTP客户端
func createHTTPClient(proxyConfig *config.ProxyConfig) *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}

	// 如果配置了代理，设置代理
	if proxyConfig != nil && proxyConfig.Addr != "" {
		proxyURL, err := url.Parse(proxyConfig.Addr)
		if err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	return &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}
}