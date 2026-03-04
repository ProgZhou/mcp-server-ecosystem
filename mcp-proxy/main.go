package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

func main() {
	// 解析命令行参数
	logDir := flag.String("log-dir", "logs", "日志文件目录")
	targetCmd := flag.String("target", "", "目标 MCP Server 命令 (必需)")
	flag.Parse()

	// 验证必需参数
	if *targetCmd == "" {
		fmt.Fprintln(os.Stderr, "错误: 必须指定 -target 参数")
		flag.Usage()
		os.Exit(1)
	}

	// 获取目标命令的参数
	targetArgs := flag.Args()

	// 创建日志记录器
	absLogDir, err := filepath.Abs(*logDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法解析日志目录路径: %v\n", err)
		os.Exit(1)
	}

	logger, err := NewLogger(absLogDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法创建日志记录器: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.sugar.Infof("MCP Proxy Server 启动")
	logger.sugar.Infof("目标命令: %s %v", *targetCmd, targetArgs)
	logger.sugar.Infof("日志目录: %s", absLogDir)

	// 创建代理
	proxy, err := NewProxy(logger, *targetCmd, targetArgs)
	if err != nil {
		logger.sugar.Fatalf("无法创建代理: %v", err)
	}
	defer proxy.Close()

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动代理
	go func() {
		if err := proxy.Run(); err != nil {
			logger.sugar.Errorf("代理运行错误: %v", err)
		}
	}()

	// 等待信号
	<-sigChan
	logger.sugar.Info("收到终止信号，正在关闭...")
}
