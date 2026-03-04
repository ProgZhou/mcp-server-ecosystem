package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestNewLogger 测试日志记录器创建
func TestNewLogger(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()

	// 创建 logger
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 验证日志文件是否创建
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to read log directory: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("Expected 1 log file, got %d", len(files))
	}

	// 验证文件名格式
	filename := files[0].Name()
	if !bytes.HasPrefix([]byte(filename), []byte("mcp_proxy_server_")) {
		t.Errorf("Log file name doesn't match expected pattern: %s", filename)
	}
}

// TestLoggerLogRequest 测试请求日志记录
func TestLoggerLogRequest(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 记录请求
	params := map[string]interface{}{
		"operation": "add",
		"a":         10,
		"b":         20,
	}
	logger.LogRequest("tools/call", params)

	// 刷新日志
	logger.Close()

	// 验证日志文件内容
	files, _ := os.ReadDir(tmpDir)
	logFile := filepath.Join(tmpDir, files[0].Name())
	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	// 验证日志包含关键信息
	logStr := string(content)
	if !bytes.Contains(content, []byte("MCP Request")) {
		t.Error("Log doesn't contain 'MCP Request'")
	}
	if !bytes.Contains(content, []byte("client->server")) {
		t.Error("Log doesn't contain direction")
	}
	if !bytes.Contains(content, []byte("tools/call")) {
		t.Error("Log doesn't contain method")
	}
	_ = logStr
}

// TestLoggerLogResponse 测试响应日志记录
func TestLoggerLogResponse(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 记录成功响应
	result := map[string]interface{}{
		"result": 30,
	}
	logger.LogResponse(result, nil)

	// 刷新日志
	logger.Close()

	// 验证日志文件内容
	files, _ := os.ReadDir(tmpDir)
	logFile := filepath.Join(tmpDir, files[0].Name())
	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	if !bytes.Contains(content, []byte("MCP Response")) {
		t.Error("Log doesn't contain 'MCP Response'")
	}
	if !bytes.Contains(content, []byte("server->client")) {
		t.Error("Log doesn't contain direction")
	}
}

// TestJSONRPCMessageParsing 测试 JSON-RPC 消息解析
func TestJSONRPCMessageParsing(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "Valid request",
			input:   `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"add","arguments":{"a":10,"b":20}}}`,
			wantErr: false,
		},
		{
			name:    "Valid response",
			input:   `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"30"}]}}`,
			wantErr: false,
		},
		{
			name:    "Error response",
			input:   `{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"Method not found"}}`,
			wantErr: false,
		},
		{
			name:    "Invalid JSON",
			input:   `{invalid json}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var msg JSONRPCMessage
			err := json.Unmarshal([]byte(tt.input), &msg)

			if (err != nil) != tt.wantErr {
				t.Errorf("Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				if msg.JSONRPC != "2.0" {
					t.Errorf("Expected jsonrpc=2.0, got %s", msg.JSONRPC)
				}
			}
		})
	}
}

// TestLoggerLogMessage 测试完整消息日志记录
func TestLoggerLogMessage(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 记录消息
	message := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name": "add",
		},
	}
	logger.LogMessage("client->server", message)

	// 刷新日志
	logger.Close()

	// 验证日志文件
	files, _ := os.ReadDir(tmpDir)
	logFile := filepath.Join(tmpDir, files[0].Name())
	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	if !bytes.Contains(content, []byte("JSON-RPC Message")) {
		t.Error("Log doesn't contain 'JSON-RPC Message'")
	}
}

// TestLoggerConcurrency 测试并发日志记录
func TestLoggerConcurrency(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 并发写入日志
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			logger.LogRequest("test", map[string]interface{}{"id": id})
			done <- true
		}(i)
	}

	// 等待所有 goroutine 完成
	for i := 0; i < 10; i++ {
		<-done
	}

	// 验证日志文件存在
	files, _ := os.ReadDir(tmpDir)
	if len(files) != 1 {
		t.Errorf("Expected 1 log file, got %d", len(files))
	}
}

// TestLoggerTimestampFormat 测试日志文件时间戳格式
func TestLoggerTimestampFormat(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	files, _ := os.ReadDir(tmpDir)
	filename := files[0].Name()

	// 格式: mcp_proxy_server_20260304_215929.log
	// 前缀长度: len("mcp_proxy_server_") = 17
	prefix := "mcp_proxy_server_"
	if !bytes.HasPrefix([]byte(filename), []byte(prefix)) {
		t.Errorf("Filename doesn't start with expected prefix: %s", filename)
		return
	}

	// 提取时间戳: 从前缀后开始，长度为 15 (20260304_215929)
	timestampStr := filename[len(prefix) : len(prefix)+15]
	_, err = time.Parse("20060102_150405", timestampStr)
	if err != nil {
		t.Errorf("Invalid timestamp format in filename: %s, error: %v", timestampStr, err)
	}
}

// TestNewProxyInvalidCommand 测试使用无效命令创建代理
func TestNewProxyInvalidCommand(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 尝试使用不存在的命令创建代理
	_, err = NewProxy(logger, "nonexistent_command_12345", []string{})
	if err == nil {
		t.Error("Expected error when creating proxy with invalid command, got nil")
	}
}

// TestProxyClose 测试代理关闭
func TestProxyClose(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 创建一个简单的代理（使用 echo 命令，它在所有平台都可用）
	proxy, err := NewProxy(logger, "go", []string{"version"})
	if err != nil {
		t.Fatalf("Failed to create proxy: %v", err)
	}

	// 关闭代理
	err = proxy.Close()
	if err != nil {
		t.Errorf("Failed to close proxy: %v", err)
	}
}

// TestJSONRPCError 测试 JSON-RPC 错误结构
func TestJSONRPCError(t *testing.T) {
	errJSON := `{"code":-32601,"message":"Method not found","data":{"method":"unknown"}}`

	var rpcErr JSONRPCError
	err := json.Unmarshal([]byte(errJSON), &rpcErr)
	if err != nil {
		t.Fatalf("Failed to unmarshal error: %v", err)
	}

	if rpcErr.Code != -32601 {
		t.Errorf("Expected error code -32601, got %d", rpcErr.Code)
	}

	if rpcErr.Message != "Method not found" {
		t.Errorf("Expected message 'Method not found', got %s", rpcErr.Message)
	}
}

// TestLoggerErrorResponse 测试错误响应日志记录
func TestLoggerErrorResponse(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 记录错误响应
	testErr := fmt.Errorf("test error")
	logger.LogResponse(nil, testErr)

	// 刷新日志
	logger.Close()

	// 验证日志文件内容
	files, _ := os.ReadDir(tmpDir)
	logFile := filepath.Join(tmpDir, files[0].Name())
	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	if !bytes.Contains(content, []byte("test error")) {
		t.Error("Log doesn't contain error message")
	}
}

// TestJSONRPCMessageWithID 测试带 ID 的 JSON-RPC 消息
func TestJSONRPCMessageWithID(t *testing.T) {
	tests := []struct {
		name string
		id   interface{}
	}{
		{"String ID", "abc-123"},
		{"Number ID", 42},
		{"Null ID", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := JSONRPCMessage{
				JSONRPC: "2.0",
				ID:      tt.id,
				Method:  "test",
			}

			data, err := json.Marshal(msg)
			if err != nil {
				t.Fatalf("Failed to marshal message: %v", err)
			}

			var decoded JSONRPCMessage
			err = json.Unmarshal(data, &decoded)
			if err != nil {
				t.Fatalf("Failed to unmarshal message: %v", err)
			}

			if decoded.JSONRPC != "2.0" {
				t.Errorf("Expected jsonrpc=2.0, got %s", decoded.JSONRPC)
			}
		})
	}
}

// TestLoggerMultipleMessages 测试记录多条消息
func TestLoggerMultipleMessages(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 记录多条不同类型的消息
	for i := 0; i < 5; i++ {
		logger.LogRequest(fmt.Sprintf("method_%d", i), map[string]interface{}{"index": i})
		logger.LogResponse(map[string]interface{}{"result": i}, nil)
		logger.LogMessage("test", map[string]interface{}{"count": i})
	}

	// 刷新日志
	logger.Close()

	// 验证日志文件存在且不为空
	files, _ := os.ReadDir(tmpDir)
	logFile := filepath.Join(tmpDir, files[0].Name())
	info, err := os.Stat(logFile)
	if err != nil {
		t.Fatalf("Failed to stat log file: %v", err)
	}

	if info.Size() == 0 {
		t.Error("Log file is empty")
	}
}
