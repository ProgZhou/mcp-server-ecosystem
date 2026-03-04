package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
)

func main() {
	// 解析命令行参数
	port := flag.Int("port", 8081, "server port")
	logDir := flag.String("log-dir", "logs", "log directory")
	flag.Parse()

	// 获取绝对路径
	absLogDir, err := filepath.Abs(*logDir)
	if err != nil {
		log.Fatalf("failed to get absolute log directory: %v", err)
	}

	// 创建日志记录器
	logger, err := NewLogger(absLogDir)
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Close()

	// 创建并启动服务器
	server := NewServer(logger, *port)
	if err := server.Run(); err != nil {
		logger.Fatal("failed to start server")
		os.Exit(1)
	}
}
