package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"router-forward/internal/config"
	"router-forward/internal/logger"
	"router-forward/internal/proxy"
)

var (
	configFile = flag.String("config", "config.yaml", "配置文件路径")
)

func main() {
	flag.Parse()

	logger.Info("程序启动，配置文件: %s", *configFile)

	// 加载配置
	logger.Info("开始加载配置文件...")
	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		logger.Error("加载配置失败: %v", err)
		fmt.Printf("加载配置失败: %v\n", err)
		os.Exit(1)
	}
	logger.Info("配置文件加载成功，共配置 %d 个路由", len(cfg.Routes))

	// 创建服务器管理器
	logger.Info("创建服务器管理器...")
	serverManager := proxy.NewServerManager(cfg)

	// 启动服务器
	logger.Info("开始启动服务器...")
	if err := serverManager.Start(); err != nil {
		logger.Error("启动服务器失败: %v", err)
		fmt.Printf("启动服务器失败: %v\n", err)
		os.Exit(1)
	}
	logger.Info("所有服务器启动成功")

	// 等待退出信号
	waitForShutdown(serverManager)
}

// waitForShutdown 等待关闭信号
func waitForShutdown(serverManager *proxy.ServerManager) {
	// 创建信号通道
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	logger.Info("等待关闭信号 (Ctrl+C 或 SIGTERM)...")

	// 等待信号
	sig := <-sigChan
	logger.Info("接收到信号: %v", sig)

	// 优雅关闭服务器
	logger.Info("开始优雅关闭服务器...")
	fmt.Println("正在关闭服务器...")
	if err := serverManager.Stop(); err != nil {
		logger.Error("关闭服务器失败: %v", err)
		fmt.Printf("关闭服务器失败: %v\n", err)
		os.Exit(1)
	}

	logger.Info("服务器已关闭")
	fmt.Println("服务器已关闭")
}
