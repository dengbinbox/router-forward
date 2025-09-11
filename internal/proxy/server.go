package proxy

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"router-forward/internal/config"
)

// ServerManager 服务器管理器
type ServerManager struct {
	servers []*Server
	config  *config.Config
}

// Server 单个HTTP服务器
type Server struct {
	httpServer *http.Server
	routeName  string
	listenAddr string
}

// NewServerManager 创建服务器管理器
func NewServerManager(config *config.Config) *ServerManager {
	return &ServerManager{
		config: config,
	}
}

// Start 启动所有服务器
func (sm *ServerManager) Start() error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(sm.config.Routes))

	for _, routeConfig := range sm.config.Routes {
		wg.Add(1)
		go func(route config.RouteConfig) {
			defer wg.Done()
			if err := sm.startServer(route); err != nil {
				errChan <- fmt.Errorf("启动路由[%s]失败: %w", route.Name, err)
			}
		}(routeConfig)
	}

	// 等待所有服务器启动完成
	wg.Wait()
	close(errChan)

	// 检查是否有错误
	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// startServer 启动单个服务器
func (sm *ServerManager) startServer(routeConfig config.RouteConfig) error {
	// 创建代理处理器
	handler := NewHandler(&routeConfig)

	// 获取服务器配置
	serverConfig := config.GetDefaultServerConfig()

	// 创建HTTP服务器
	httpServer := &http.Server{
		Addr:         routeConfig.Listen,
		Handler:      handler,
		ReadTimeout:  serverConfig.ReadTimeout,
		WriteTimeout: serverConfig.WriteTimeout,
		IdleTimeout:  serverConfig.IdleTimeout,
	}

	// 创建服务器实例
	server := &Server{
		httpServer: httpServer,
		routeName:  routeConfig.Name,
		listenAddr: routeConfig.Listen,
	}

	sm.servers = append(sm.servers, server)

	fmt.Printf("启动路由[%s] 监听地址: %s 目标: %s\n", 
		routeConfig.Name, routeConfig.Listen, routeConfig.Target)

	// 启动服务器
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("服务器启动失败: %w", err)
	}

	return nil
}

// Stop 停止所有服务器
func (sm *ServerManager) Stop() error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(sm.servers))

	for _, server := range sm.servers {
		wg.Add(1)
		go func(s *Server) {
			defer wg.Done()
			if err := s.Stop(); err != nil {
				errChan <- fmt.Errorf("停止路由[%s]失败: %w", s.routeName, err)
			}
		}(server)
	}

	// 等待所有服务器停止完成
	wg.Wait()
	close(errChan)

	// 检查是否有错误
	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// Stop 停止单个服务器
func (s *Server) Stop() error {
	fmt.Printf("停止路由[%s] 监听地址: %s\n", s.routeName, s.listenAddr)
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	return s.httpServer.Shutdown(ctx)
}