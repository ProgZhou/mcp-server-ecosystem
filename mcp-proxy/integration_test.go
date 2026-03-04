package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestProxyIntegration 集成测试 - 使用真实的子进程
func TestProxyIntegration(t *testing.T) {
	// 跳过集成测试，除非明确要求
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 创建一个简单的 echo 服务器脚本
	echoScript := `
package main
import (
	"bufio"
	"fmt"
	"os"
)
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
}
`
	scriptFile := tmpDir + "/echo_server.go"
	if err := os.WriteFile(scriptFile, []byte(echoScript), 0644); err != nil {
		t.Fatalf("Failed to write echo script: %v", err)
	}

	// 创建代理
	proxy, err := NewProxy(logger, "go", []string{"run", scriptFile})
	if err != nil {
		t.Fatalf("Failed to create proxy: %v", err)
	}
	defer proxy.Close()

	// 测试完成后关闭
	time.AfterFunc(100*time.Millisecond, func() {
		proxy.Close()
	})
}

// TestProxyMessageForwarding 测试消息转发
func TestProxyMessageForwarding(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 创建一个简单的命令来测试
	cmd := exec.Command("go", "version")
	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start command: %v", err)
	}

	proxy := &Proxy{
		logger:       logger,
		targetCmd:    cmd,
		targetStdin:  stdin,
		targetStdout: stdout,
		targetStderr: stderr,
	}

	// 立即关闭以测试 Close 方法
	time.AfterFunc(10*time.Millisecond, func() {
		proxy.Close()
	})

	// 等待命令完成
	cmd.Wait()
}

// TestJSONRPCMessageSerialization 测试 JSON-RPC 消息序列化
func TestJSONRPCMessageSerialization(t *testing.T) {
	msg := JSONRPCMessage{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name": "add",
			"arguments": map[string]interface{}{
				"a": 10,
				"b": 20,
			},
		},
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

	if decoded.Method != "tools/call" {
		t.Errorf("Expected method 'tools/call', got %s", decoded.Method)
	}
}

// TestProxyStdinWrite 测试向代理写入数据
func TestProxyStdinWrite(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 创建管道
	r, w := io.Pipe()

	cmd := exec.Command("cat")
	cmd.Stdin = r

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start command: %v", err)
	}

	proxy := &Proxy{
		logger:       logger,
		targetCmd:    cmd,
		targetStdin:  w,
		targetStdout: stdout,
		targetStderr: stderr,
	}

	// 写入测试数据
	testMsg := JSONRPCMessage{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "test",
	}

	data, _ := json.Marshal(testMsg)
	proxy.targetStdin.Write(append(data, '\n'))

	// 清理
	proxy.Close()
}

// TestLoggerDirections 测试不同方向的日志记录
func TestLoggerDirections(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	directions := []string{
		"client->server",
		"server->client",
		"bidirectional",
	}

	for _, dir := range directions {
		msg := map[string]interface{}{
			"direction": dir,
			"data":      "test",
		}
		logger.LogMessage(dir, msg)
	}

	logger.Close()

	// 验证日志文件
	files, _ := os.ReadDir(tmpDir)
	logFile := tmpDir + "/" + files[0].Name()
	content, _ := os.ReadFile(logFile)

	for _, dir := range directions {
		if !bytes.Contains(content, []byte(dir)) {
			t.Errorf("Log doesn't contain direction: %s", dir)
		}
	}
}

// TestJSONRPCResponseWithResult 测试带结果的响应
func TestJSONRPCResponseWithResult(t *testing.T) {
	response := JSONRPCMessage{
		JSONRPC: "2.0",
		ID:      1,
		Result: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type": "text",
					"text": "30",
				},
			},
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal response: %v", err)
	}

	var decoded JSONRPCMessage
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if decoded.Result == nil {
		t.Error("Expected result to be non-nil")
	}
}

// TestJSONRPCResponseWithError 测试带错误的响应
func TestJSONRPCResponseWithError(t *testing.T) {
	response := JSONRPCMessage{
		JSONRPC: "2.0",
		ID:      1,
		Error: &JSONRPCError{
			Code:    -32601,
			Message: "Method not found",
			Data:    map[string]interface{}{"method": "unknown"},
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal response: %v", err)
	}

	var decoded JSONRPCMessage
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if decoded.Error == nil {
		t.Error("Expected error to be non-nil")
	}

	if decoded.Error.Code != -32601 {
		t.Errorf("Expected error code -32601, got %d", decoded.Error.Code)
	}
}

// TestLoggerWithDifferentParams 测试不同参数类型的日志记录
func TestLoggerWithDifferentParams(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// 测试不同类型的参数
	testCases := []interface{}{
		map[string]interface{}{"key": "value"},
		[]interface{}{1, 2, 3},
		"string param",
		42,
		true,
		nil,
	}

	for i, param := range testCases {
		logger.LogRequest("test_method", param)
		logger.LogResponse(param, nil)
		logger.LogMessage("test", map[string]interface{}{"param": param, "index": i})
	}

	logger.Close()

	// 验证日志文件不为空
	files, _ := os.ReadDir(tmpDir)
	info, _ := os.Stat(tmpDir + "/" + files[0].Name())
	if info.Size() == 0 {
		t.Error("Log file is empty")
	}
}
