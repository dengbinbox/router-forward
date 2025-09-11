package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"router-forward/internal/config"
	"router-forward/internal/proxy"
)

var (
	configFile = flag.String("config", "config.yaml", "配置文件路径")
)

func main() {
	flag.Parse()

	// 加载配置
	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 创建服务器管理器
	serverManager := proxy.NewServerManager(cfg)

	// 启动服务器
	if err := serverManager.Start(); err != nil {
		fmt.Printf("启动服务器失败: %v\n", err)
		os.Exit(1)
	}

	// 等待退出信号
	waitForShutdown(serverManager)
}

// waitForShutdown 等待关闭信号
func waitForShutdown(serverManager *proxy.ServerManager) {
	// 创建信号通道
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// 等待信号
	sig := <-sigChan
	fmt.Printf("\n接收到信号: %v\n", sig)

	// 优雅关闭服务器
	fmt.Println("正在关闭服务器...")
	if err := serverManager.Stop(); err != nil {
		fmt.Printf("关闭服务器失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("服务器已关闭")
}
