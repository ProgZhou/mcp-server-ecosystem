package main

import (
	"os"
	"testing"
)

// TestMainHelpers 测试 main 函数的辅助功能
// 注意: main 函数本身通常不需要单元测试，因为它是程序入口点
// 这里我们测试 main 中使用的组件

func TestMainLoggerCreation(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 验证日志文件创建
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read directory: %v", err)
	}

	if len(files) == 0 {
		t.Error("No log file created")
	}
}

func TestMainProxyCreation(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 测试创建代理
	proxy, err := NewProxy(logger, "go", []string{"version"})
	if err != nil {
		t.Fatalf("Failed to create proxy: %v", err)
	}
	defer proxy.Close()

	if proxy.logger == nil {
		t.Error("Proxy logger is nil")
	}

	if proxy.targetCmd == nil {
		t.Error("Proxy target command is nil")
	}
}

func TestMainInvalidTarget(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 测试无效的目标命令
	_, err = NewProxy(logger, "nonexistent_command_xyz", []string{})
	if err == nil {
		t.Error("Expected error for invalid command, got nil")
	}
}
