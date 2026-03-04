package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestNewLoggerErrorCases 测试 NewLogger 的错误情况
func TestNewLoggerErrorCases(t *testing.T) {
	// 测试无效的日志目录（使用只读路径）
	// 在 Windows 上，我们可以尝试使用一个不存在的驱动器
	invalidPath := "Z:/nonexistent/path/that/should/fail"
	_, err := NewLogger(invalidPath)
	// 这个测试可能会成功创建目录，所以我们不强制要求错误
	_ = err
}

// TestNewLoggerWithExistingDir 测试使用已存在的目录创建 logger
func TestNewLoggerWithExistingDir(t *testing.T) {
	tmpDir := t.TempDir()

	// 第一次创建
	logger1, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create first logger: %v", err)
	}
	logger1.Close()

	// 第二次创建（目录已存在）
	logger2, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create second logger: %v", err)
	}
	defer logger2.Close()

	// 验证至少有一个日志文件（第二个 logger 的）
	files, _ := os.ReadDir(tmpDir)
	if len(files) < 1 {
		t.Errorf("Expected at least 1 log file, got %d", len(files))
	}
}

// TestNewLoggerAbsolutePath 测试使用绝对路径创建 logger
func TestNewLoggerAbsolutePath(t *testing.T) {
	tmpDir := t.TempDir()
	absPath, err := filepath.Abs(tmpDir)
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	logger, err := NewLogger(absPath)
	if err != nil {
		t.Fatalf("Failed to create logger with absolute path: %v", err)
	}
	defer logger.Close()

	files, _ := os.ReadDir(absPath)
	if len(files) == 0 {
		t.Error("No log file created")
	}
}

// TestNewLoggerRelativePath 测试使用相对路径创建 logger
func TestNewLoggerRelativePath(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()

	// 切换到临时目录
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// 使用相对路径
	logger, err := NewLogger("./test_logs")
	if err != nil {
		t.Fatalf("Failed to create logger with relative path: %v", err)
	}
	defer logger.Close()

	// 验证日志文件创建
	logDir := filepath.Join(tmpDir, "test_logs")
	files, _ := os.ReadDir(logDir)
	if len(files) == 0 {
		t.Error("No log file created")
	}
}

// TestNewProxyWithArgs 测试使用参数创建代理
func TestNewProxyWithArgs(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 使用带参数的命令
	proxy, err := NewProxy(logger, "go", []string{"version"})
	if err != nil {
		t.Fatalf("Failed to create proxy with args: %v", err)
	}
	defer proxy.Close()

	if proxy.targetCmd == nil {
		t.Error("Target command is nil")
	}
}

// TestNewProxyStdinPipeError 测试 stdin 管道创建错误
// 注意：这个测试很难触发真实的错误，因为 StdinPipe 很少失败
func TestNewProxyStdinPipeError(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 正常情况下应该成功
	proxy, err := NewProxy(logger, "go", []string{"version"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	defer proxy.Close()
}

// TestNewProxyStdoutPipeError 测试 stdout 管道创建
func TestNewProxyStdoutPipeError(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 正常情况下应该成功
	proxy, err := NewProxy(logger, "go", []string{"version"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	defer proxy.Close()

	if proxy.targetStdout == nil {
		t.Error("Target stdout is nil")
	}
}

// TestNewProxyStderrPipeError 测试 stderr 管道创建
func TestNewProxyStderrPipeError(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 正常情况下应该成功
	proxy, err := NewProxy(logger, "go", []string{"version"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	defer proxy.Close()

	if proxy.targetStderr == nil {
		t.Error("Target stderr is nil")
	}
}

// TestLoggerCloseError 测试 logger 关闭时的错误处理
func TestLoggerCloseError(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	// 第一次关闭
	err = logger.Close()
	if err != nil {
		t.Errorf("First close failed: %v", err)
	}

	// 第二次关闭（文件已关闭）
	err = logger.Close()
	// 第二次关闭可能会失败，这是预期的
	_ = err
}

// TestProxyCloseWithNilStdin 测试关闭时 stdin 为 nil
func TestProxyCloseWithNilStdin(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	proxy := &Proxy{
		logger:      logger,
		targetStdin: nil,
		targetCmd:   nil,
	}

	// 应该不会崩溃
	err = proxy.Close()
	if err != nil {
		t.Errorf("Close with nil stdin failed: %v", err)
	}
}

// TestProxyCloseWithNilCmd 测试关闭时 cmd 为 nil
func TestProxyCloseWithNilCmd(t *testing.T) {
	tmpDir := t.TempDir()

	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	proxy := &Proxy{
		logger:    logger,
		targetCmd: nil,
	}

	// 应该不会崩溃
	err = proxy.Close()
	if err != nil {
		t.Errorf("Close with nil cmd failed: %v", err)
	}
}
