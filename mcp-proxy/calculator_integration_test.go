package main

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestProxyLogsCalculatorRequests 测试代理记录计算器请求
func TestProxyLogsCalculatorRequests(t *testing.T) {
	calculatorPath := filepath.Join("..", "calculator-server", "calculator-server.exe")
	if _, err := os.Stat(calculatorPath); os.IsNotExist(err) {
		t.Skip("Calculator server not found")
		return
	}

	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	absCalculatorPath, _ := filepath.Abs(calculatorPath)
	proxy, err := NewProxy(logger, absCalculatorPath, []string{})
	if err != nil {
		t.Fatalf("Failed to create proxy: %v", err)
	}
	defer proxy.Close()

	// 测试代理可以启动
	time.Sleep(100 * time.Millisecond)

	// 发送测试消息到代理的 stdin
	testMsg := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/list",
	}

	data, _ := json.Marshal(testMsg)
	proxy.targetStdin.Write(append(data, '\n'))

	time.Sleep(200 * time.Millisecond)

	proxy.Close()
	logger.Close()

	// 验证日志文件存在
	files, _ := os.ReadDir(tmpDir)
	if len(files) == 0 {
		t.Error("No log file created")
	}
}

// TestProxyCalculatorEndToEnd 端到端测试
func TestProxyCalculatorEndToEnd(t *testing.T) {
	calculatorPath := filepath.Join("..", "calculator-server", "calculator-server.exe")
	if _, err := os.Stat(calculatorPath); os.IsNotExist(err) {
		t.Skip("Calculator server not found")
		return
	}

	tmpDir := t.TempDir()

	// 启动代理服务器作为子进程
	proxyCmd := exec.Command("./mcp-proxy.exe",
		"-target", calculatorPath,
		"-log-dir", tmpDir)

	proxyStdin, _ := proxyCmd.StdinPipe()
	proxyStdout, _ := proxyCmd.StdoutPipe()

	if err := proxyCmd.Start(); err != nil {
		t.Fatalf("Failed to start proxy: %v", err)
	}
	defer proxyCmd.Process.Kill()

	// 等待启动
	time.Sleep(500 * time.Millisecond)

	// 发送初始化请求
	initMsg := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo": map[string]interface{}{
				"name":    "test",
				"version": "1.0",
			},
		},
	}

	data, _ := json.Marshal(initMsg)
	proxyStdin.Write(append(data, '\n'))

	// 读取响应
	scanner := bufio.NewScanner(proxyStdout)
	if scanner.Scan() {
		var response map[string]interface{}
		if err := json.Unmarshal(scanner.Bytes(), &response); err == nil {
			t.Logf("Received initialize response: %v", response)
		}
	}

	// 等待日志写入
	time.Sleep(500 * time.Millisecond)

	// 关闭代理
	proxyStdin.Close()
	proxyCmd.Process.Kill()
	proxyCmd.Wait()

	// 验证日志文件
	files, _ := os.ReadDir(tmpDir)
	foundLog := false
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "mcp_proxy_server_") {
			foundLog = true
			logPath := filepath.Join(tmpDir, f.Name())
			content, _ := os.ReadFile(logPath)
			t.Logf("Log file created: %s (%d bytes)", f.Name(), len(content))

			if strings.Contains(string(content), "initialize") {
				t.Log("✓ Log contains initialize method")
			}
		}
	}

	if !foundLog {
		t.Error("No log file created")
	}
}

// TestProxyWithCalculatorServerBasic 基础集成测试
func TestProxyWithCalculatorServerBasic(t *testing.T) {
	calculatorPath := filepath.Join("..", "calculator-server", "calculator-server.exe")
	if _, err := os.Stat(calculatorPath); os.IsNotExist(err) {
		t.Skip("Calculator server not found, skipping integration test")
		return
	}

	tmpDir := t.TempDir()

	// 创建日志记录器
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 创建代理
	absCalculatorPath, _ := filepath.Abs(calculatorPath)
	proxy, err := NewProxy(logger, absCalculatorPath, []string{})
	if err != nil {
		t.Fatalf("Failed to create proxy: %v", err)
	}

	// 等待启动
	time.Sleep(200 * time.Millisecond)

	// 关闭代理
	proxy.Close()
	logger.Close()

	// 验证日志文件创建
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read log directory: %v", err)
	}

	foundLog := false
	for _, f := range files {
		if strings.HasPrefix(f.Name(), "mcp_proxy_server_") {
			foundLog = true
			t.Logf("✓ Log file created: %s", f.Name())
		}
	}

	if !foundLog {
		t.Error("No log file created")
	}
}

// TestProxyManualInstructions 手动测试说明
func TestProxyManualInstructions(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping manual test instructions in short mode")
	}

	calculatorPath := filepath.Join("..", "calculator-server", "calculator-server.exe")
	if _, err := os.Stat(calculatorPath); os.IsNotExist(err) {
		t.Skip("Calculator server not found")
		return
	}

	t.Log("=== Manual Integration Test Instructions ===")
	t.Log("")
	t.Log("To manually test the MCP proxy with calculator server:")
	t.Log("")
	t.Log("1. Start the proxy:")
	t.Log("   ./mcp-proxy.exe -target ../calculator-server/calculator-server.exe -log-dir ./logs")
	t.Log("")
	t.Log("2. Send JSON-RPC requests via stdin:")
	t.Log("   {\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"2024-11-05\",\"capabilities\":{},\"clientInfo\":{\"name\":\"test\",\"version\":\"1.0\"}}}")
	t.Log("")
	t.Log("3. Check the logs in ./logs/mcp_proxy_server_*.log")
	t.Log("")
	t.Log("4. Verify that requests and responses are logged correctly")
	t.Log("")
}
