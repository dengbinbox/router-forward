package proxy

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"router-forward/internal/config"
	"router-forward/internal/logger"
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
	logger.Info("开始启动所有服务器，共 %d 个路由", len(sm.config.Routes))
	
	var wg sync.WaitGroup
	errChan := make(chan error, len(sm.config.Routes))

	for i, routeConfig := range sm.config.Routes {
		logger.Debug("准备启动路由[%d]: %s", i, routeConfig.Name)
		wg.Add(1)
		go func(route config.RouteConfig) {
			defer wg.Done()
			if err := sm.startServer(route); err != nil {
				errMsg := fmt.Errorf("启动路由[%s]失败: %w", route.Name, err)
				logger.Error("%v", errMsg)
				errChan <- errMsg
			} else {
				logger.Info("路由[%s]启动成功", route.Name)
			}
		}(routeConfig)
	}

	// 等待所有服务器启动完成
	logger.Debug("等待所有服务器启动完成...")
	wg.Wait()
	close(errChan)

	// 检查是否有错误
	errorCount := 0
	for err := range errChan {
		if err != nil {
			errorCount++
			logger.Error("服务器启动错误: %v", err)
		}
	}
	
	if errorCount > 0 {
		return fmt.Errorf("%d 个服务器启动失败", errorCount)
	}

	logger.Info("所有服务器启动完成")
	return nil
}

// startServer 启动单个服务器
func (sm *ServerManager) startServer(routeConfig config.RouteConfig) error {
	logger.Debug("开始创建路由[%s]的代理处理器", routeConfig.Name)
	
	// 创建代理处理器
	handler := NewHandler(&routeConfig)

	// 获取服务器配置
	serverConfig := config.GetDefaultServerConfig()
	logger.Debug("路由[%s] 服务器配置: ReadTimeout=%v, WriteTimeout=%v, IdleTimeout=%v",
		routeConfig.Name, serverConfig.ReadTimeout, serverConfig.WriteTimeout, serverConfig.IdleTimeout)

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

	logger.Info("启动路由[%s] 监听地址: %s 目标: %s",
		routeConfig.Name, routeConfig.Listen, routeConfig.Target)

	// 启动服务器
	logger.Debug("路由[%s] 开始监听 %s", routeConfig.Name, routeConfig.Listen)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("路由[%s] 服务器启动失败: %v", routeConfig.Name, err)
		return fmt.Errorf("服务器启动失败: %w", err)
	}

	logger.Debug("路由[%s] 服务器正常关闭", routeConfig.Name)
	return nil
}

// Stop 停止所有服务器
func (sm *ServerManager) Stop() error {
	logger.Info("开始停止所有服务器，共 %d 个", len(sm.servers))
	
	var wg sync.WaitGroup
	errChan := make(chan error, len(sm.servers))

	for i, server := range sm.servers {
		logger.Debug("准备停止服务器[%d]: %s", i, server.routeName)
		wg.Add(1)
		go func(s *Server) {
			defer wg.Done()
			if err := s.Stop(); err != nil {
				errMsg := fmt.Errorf("停止路由[%s]失败: %w", s.routeName, err)
				logger.Error("%v", errMsg)
				errChan <- errMsg
			} else {
				logger.Info("路由[%s]停止成功", s.routeName)
			}
		}(server)
	}

	// 等待所有服务器停止完成
	logger.Debug("等待所有服务器停止完成...")
	wg.Wait()
	close(errChan)

	// 检查是否有错误
	errorCount := 0
	for err := range errChan {
		if err != nil {
			errorCount++
			logger.Error("服务器停止错误: %v", err)
		}
	}
	
	if errorCount > 0 {
		return fmt.Errorf("%d 个服务器停止失败", errorCount)
	}

	logger.Info("所有服务器停止完成")
	return nil
}

// Stop 停止单个服务器
func (s *Server) Stop() error {
	logger.Info("停止路由[%s] 监听地址: %s", s.routeName, s.listenAddr)
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	logger.Debug("路由[%s] 开始关闭HTTP服务器，超时时间: 5秒", s.routeName)
	if err := s.httpServer.Shutdown(ctx); err != nil {
		logger.Error("路由[%s] 关闭失败: %v", s.routeName, err)
		return err
	}
	
	logger.Debug("路由[%s] 关闭成功", s.routeName)
	return nil
}