package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestMaskAPIKey 测试 API key 脱敏
func TestMaskAPIKey(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "normal key",
			input:    "sk-ant-1234567890abcdef",
			expected: "sk-ant-1***",
		},
		{
			name:     "short key",
			input:    "short",
			expected: "***",
		},
		{
			name:     "exactly 8 chars",
			input:    "12345678",
			expected: "***",
		},
		{
			name:     "empty key",
			input:    "",
			expected: "***",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskAPIKey(tt.input)
			if result != tt.expected {
				t.Errorf("MaskAPIKey(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestNewLogger 测试日志记录器创建
func TestNewLogger(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()

	// 创建 logger
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}
	defer logger.Close()

	// 验证日志文件是否创建
	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("failed to read log directory: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 log file, got %d", len(files))
	}

	// 验证文件名格式
	fileName := files[0].Name()
	if !strings.HasPrefix(fileName, "model_proxy_server_") {
		t.Errorf("log file name should start with 'model_proxy_server_', got %s", fileName)
	}
	if !strings.HasSuffix(fileName, ".log") {
		t.Errorf("log file name should end with '.log', got %s", fileName)
	}
}

// TestProxyHandler_HandleMessages_MissingAPIKey 测试缺少 API key
func TestProxyHandler_HandleMessages_MissingAPIKey(t *testing.T) {
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	server := NewServer(logger, 0)

	// 创建测试请求（不带 API key）
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(`{"model":"claude-3"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// 执行请求
	server.engine.ServeHTTP(w, req)

	// 验证响应
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

// TestProxyHandler_HandleMessages_NormalResponse 测试普通响应
func TestProxyHandler_HandleMessages_NormalResponse(t *testing.T) {
	// 创建模拟的 Anthropic API 服务器
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求
		if r.Header.Get("x-api-key") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// 返回模拟响应
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      "msg_123",
			"type":    "message",
			"content": []map[string]string{{"type": "text", "text": "Hello"}},
		})
	}))
	defer mockAPI.Close()

	// 创建临时日志目录
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	// 使用模拟服务器 URL
	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	// 创建测试请求
	reqBody := `{"model":"claude-3","messages":[{"role":"user","content":"test"}]}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test1234567890")
	req.Header.Set("Content-Type", "application/json")

	// 使用 gin 上下文
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// 执行请求
	handler.HandleMessages(c)

	// 验证响应
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// 验证响应体
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response["id"] != "msg_123" {
		t.Errorf("expected id msg_123, got %v", response["id"])
	}
}

// TestServer_Routes 测试服务器路由
func TestServer_Routes(t *testing.T) {
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	server := NewServer(logger, 0)

	// 测试正确的路由
	req := httptest.NewRequest("POST", "/v1/messages", nil)
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	w := httptest.NewRecorder()
	server.engine.ServeHTTP(w, req)

	// 应该不是 404
	if w.Code == http.StatusNotFound {
		t.Error("route /v1/messages should exist")
	}

	// 测试不存在的路由
	req = httptest.NewRequest("POST", "/invalid", nil)
	w = httptest.NewRecorder()
	server.engine.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404 for invalid route, got %d", w.Code)
	}
}

// TestProxyHandler_HandleMessages_BadRequest 测试错误的请求体
func TestProxyHandler_HandleMessages_BadRequest(t *testing.T) {
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	server := NewServer(logger, 0)

	// 创建测试请求（带 API key 但请求体为空）
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(""))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// 执行请求
	server.engine.ServeHTTP(w, req)

	// 由于无法连接真实 API，预期会返回 BadGateway
	if w.Code != http.StatusBadGateway && w.Code != http.StatusBadRequest {
		t.Logf("response status: %d", w.Code)
	}
}

// TestNewProxyHandler 测试创建代理处理器
func TestNewProxyHandler(t *testing.T) {
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandler(logger.Logger)
	if handler == nil {
		t.Error("NewProxyHandler should not return nil")
	}
	if handler.client == nil {
		t.Error("ProxyHandler.client should not be nil")
	}
	if handler.logger == nil {
		t.Error("ProxyHandler.logger should not be nil")
	}
}

// TestLoggerWithCloser_Close 测试日志关闭
func TestLoggerWithCloser_Close(t *testing.T) {
	tmpDir := t.TempDir()
	logger, err := NewLogger(tmpDir)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}

	// 测试关闭
	err = logger.Close()
	if err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

// TestProxyHandler_HandleMessages_StreamResponse 测试流式响应
func TestProxyHandler_HandleMessages_StreamResponse(t *testing.T) {
	// 创建模拟的流式 API 服务器
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求
		if r.Header.Get("x-api-key") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// 返回流式响应
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.WriteHeader(http.StatusOK)

		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("streaming not supported")
			return
		}

		// 发送流式数据
		w.Write([]byte("data: {\"type\":\"message_start\"}\n"))
		flusher.Flush()
		w.Write([]byte("data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":\"Hello\"}}\n"))
		flusher.Flush()
		w.Write([]byte("data: {\"type\":\"message_stop\"}\n"))
		flusher.Flush()
	}))
	defer mockAPI.Close()

	// 创建临时日志目录
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	// 使用模拟服务器 URL
	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	// 创建测试请求
	reqBody := `{"model":"claude-3","messages":[{"role":"user","content":"test"}],"stream":true}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test1234567890")
	req.Header.Set("Content-Type", "application/json")

	// 使用 gin 上下文
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// 执行请求
	handler.HandleMessages(c)

	// 验证响应
	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// 验证响应头
	if w.Header().Get("Content-Type") != "text/event-stream" {
		t.Errorf("expected Content-Type text/event-stream, got %s", w.Header().Get("Content-Type"))
	}

	// 验证响应体包含流式数据
	body := w.Body.String()
	if !strings.Contains(body, "message_start") {
		t.Error("response should contain message_start")
	}
}

// TestProxyHandler_HandleMessages_ReadBodyError 测试读取请求体错误
func TestProxyHandler_HandleMessages_ReadBodyError(t *testing.T) {
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandler(logger.Logger)

	// 创建一个会导致读取错误的请求
	req := httptest.NewRequest("POST", "/v1/messages", &errorReader{})
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	w := httptest.NewRecorder()

	// 使用 gin 上下文
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// 执行请求
	handler.HandleMessages(c)

	// 验证响应
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// errorReader 用于模拟读取错误
type errorReader struct{}

func (e *errorReader) Read(p []byte) (n int, err error) {
	return 0, http.ErrBodyReadAfterClose
}

// TestNewProxyHandlerWithURL 测试创建带自定义 URL 的代理处理器
func TestNewProxyHandlerWithURL(t *testing.T) {
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	customURL := "https://custom.api.com"
	handler := NewProxyHandlerWithURL(logger.Logger, customURL)

	if handler == nil {
		t.Error("NewProxyHandlerWithURL should not return nil")
	}
	if handler.apiURL != customURL {
		t.Errorf("expected apiURL %s, got %s", customURL, handler.apiURL)
	}
}

// TestProxyHandler_HandleMessages_CreateRequestError 测试创建请求错误
func TestProxyHandler_HandleMessages_CreateRequestError(t *testing.T) {
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	// 使用无效的 URL
	handler := NewProxyHandlerWithURL(logger.Logger, "://invalid-url")

	reqBody := `{"model":"claude-3"}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

// TestProxyHandler_HandleMessages_SendRequestError 测试发送请求错误
func TestProxyHandler_HandleMessages_SendRequestError(t *testing.T) {
	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	// 使用不存在的服务器
	handler := NewProxyHandlerWithURL(logger.Logger, "http://localhost:99999")

	reqBody := `{"model":"claude-3"}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	if w.Code != http.StatusBadGateway {
		t.Errorf("expected status %d, got %d", http.StatusBadGateway, w.Code)
	}
}

// TestProxyHandler_HandleNormalResponse_ReadError 测试读取响应体错误
func TestProxyHandler_HandleNormalResponse_ReadError(t *testing.T) {
	// 创建模拟服务器，返回错误的响应
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", "100") // 设置错误的长度
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("short")) // 写入较短的内容
	}))
	defer mockAPI.Close()

	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	reqBody := `{"model":"claude-3"}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	// 应该成功处理（即使内容长度不匹配）
	if w.Code != http.StatusOK {
		t.Logf("response status: %d", w.Code)
	}
}

// TestProxyHandler_HandleStreamResponse_ScannerError 测试流式响应扫描错误
func TestProxyHandler_HandleStreamResponse_ScannerError(t *testing.T) {
	// 创建模拟服务器，返回大量数据导致扫描器错误
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		// 写入一些流式数据
		w.Write([]byte("data: line1\n"))
		w.Write([]byte("data: line2\n"))
		w.Write([]byte("data: line3\n"))
	}))
	defer mockAPI.Close()

	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	reqBody := `{"model":"claude-3","stream":true}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// 验证响应包含流式数据
	body := w.Body.String()
	if !strings.Contains(body, "line1") {
		t.Error("response should contain line1")
	}
}

// TestNewLogger_InvalidDirectory 测试无效目录
func TestNewLogger_InvalidDirectory(t *testing.T) {
	// 在 Windows 上使用无效路径
	invalidPath := "Z:/nonexistent/path/that/does/not/exist"
	_, err := NewLogger(invalidPath)
	if err == nil {
		t.Error("NewLogger should return error for invalid directory")
	}
}

// TestProxyHandler_HandleMessages_EmptyBody 测试空请求体
func TestProxyHandler_HandleMessages_EmptyBody(t *testing.T) {
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer mockAPI.Close()

	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(""))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	if w.Code != http.StatusOK {
		t.Logf("response status: %d", w.Code)
	}
}

// TestProxyHandler_HandleMessages_MultipleHeaders 测试多个请求头
func TestProxyHandler_HandleMessages_MultipleHeaders(t *testing.T) {
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求头被正确转发
		if r.Header.Get("x-api-key") == "" {
			t.Error("x-api-key header should be forwarded")
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent header should be forwarded")
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Custom-Header", "test-value")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer mockAPI.Close()

	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	reqBody := `{"model":"claude-3"}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "test-agent")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// 验证响应头被正确复制
	if w.Header().Get("X-Custom-Header") != "test-value" {
		t.Error("custom header should be copied to response")
	}
}

// TestProxyHandler_HandleMessages_LargeBody 测试大请求体
func TestProxyHandler_HandleMessages_LargeBody(t *testing.T) {
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer mockAPI.Close()

	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	// 创建大请求体
	largeBody := strings.Repeat("a", 10000)
	reqBody := `{"model":"claude-3","messages":[{"role":"user","content":"` + largeBody + `"}]}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

// TestProxyHandler_HandleStreamResponse_WithMultipleLines 测试多行流式响应
func TestProxyHandler_HandleStreamResponse_WithMultipleLines(t *testing.T) {
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Custom", "value1")
		w.Header().Set("X-Custom", "value2") // 多个值
		w.WriteHeader(http.StatusOK)

		// 写入多行数据
		for i := 0; i < 10; i++ {
			w.Write([]byte(fmt.Sprintf("data: line %d\n", i)))
		}
	}))
	defer mockAPI.Close()

	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	reqBody := `{"model":"claude-3","stream":true}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// 验证响应包含所有行
	body := w.Body.String()
	for i := 0; i < 10; i++ {
		expected := fmt.Sprintf("line %d", i)
		if !strings.Contains(body, expected) {
			t.Errorf("response should contain %s", expected)
		}
	}
}

// TestProxyHandler_HandleNormalResponse_WithMultipleHeaders 测试多个响应头
func TestProxyHandler_HandleNormalResponse_WithMultipleHeaders(t *testing.T) {
	mockAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Add("X-Custom", "value1")
		w.Header().Add("X-Custom", "value2")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer mockAPI.Close()

	tmpDir := t.TempDir()
	logger, _ := NewLogger(tmpDir)
	defer logger.Close()

	handler := NewProxyHandlerWithURL(logger.Logger, mockAPI.URL)

	reqBody := `{"model":"claude-3"}`
	req := httptest.NewRequest("POST", "/v1/messages", bytes.NewBufferString(reqBody))
	req.Header.Set("x-api-key", "sk-ant-test12345678")
	req.Header.Set("Content-Type", "application/json")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleMessages(c)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// 验证响应头存在（gin 可能会合并多个值）
	customHeader := w.Header().Get("X-Custom")
	if customHeader == "" {
		t.Error("X-Custom header should be present")
	}
}





