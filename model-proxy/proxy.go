package main

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	AnthropicAPIURL = "https://api.anthropic.com"
)

// ProxyHandler 处理代理请求
type ProxyHandler struct {
	logger *zap.Logger
	client *http.Client
	apiURL string
}

// NewProxyHandler 创建代理处理器
func NewProxyHandler(logger *zap.Logger) *ProxyHandler {
	return &ProxyHandler{
		logger: logger,
		client: &http.Client{},
		apiURL: AnthropicAPIURL,
	}
}

// NewProxyHandlerWithURL 创建代理处理器（自定义 URL）
func NewProxyHandlerWithURL(logger *zap.Logger, apiURL string) *ProxyHandler {
	return &ProxyHandler{
		logger: logger,
		client: &http.Client{},
		apiURL: apiURL,
	}
}

// HandleMessages 处理 /v1/messages 请求
func (p *ProxyHandler) HandleMessages(c *gin.Context) {
	// 读取请求体
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		p.logger.Error("failed to read request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// 获取 API key
	apiKey := c.GetHeader("x-api-key")
	if apiKey == "" {
		p.logger.Error("missing API key")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing API key"})
		return
	}

	// 记录请求
	p.logger.Info("received request",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("api_key", MaskAPIKey(apiKey)),
		zap.String("body", string(bodyBytes)),
	)

	// 创建转发请求
	targetURL := p.apiURL + c.Request.URL.Path
	req, err := http.NewRequest(c.Request.Method, targetURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		p.logger.Error("failed to create request", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create request"})
		return
	}

	// 复制请求头
	for key, values := range c.Request.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// 发送请求
	resp, err := p.client.Do(req)
	if err != nil {
		p.logger.Error("failed to send request", zap.Error(err))
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to send request"})
		return
	}
	defer resp.Body.Close()

	// 检查是否为流式响应
	contentType := resp.Header.Get("Content-Type")
	isStream := strings.Contains(contentType, "text/event-stream")

	if isStream {
		p.handleStreamResponse(c, resp, apiKey)
	} else {
		p.handleNormalResponse(c, resp, apiKey)
	}
}

// handleStreamResponse 处理流式响应
func (p *ProxyHandler) handleStreamResponse(c *gin.Context, resp *http.Response, apiKey string) {
	// 设置响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Status(resp.StatusCode)

	// 复制其他响应头
	for key, values := range resp.Header {
		if key != "Content-Type" && key != "Cache-Control" && key != "Connection" {
			for _, value := range values {
				c.Header(key, value)
			}
		}
	}

	// 读取并转发流式数据
	var streamData strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		p.logger.Error("streaming not supported")
		return
	}

	for scanner.Scan() {
		line := scanner.Text()
		streamData.WriteString(line + "\n")

		// 写入响应
		c.Writer.Write([]byte(line + "\n"))
		flusher.Flush()
	}

	if err := scanner.Err(); err != nil {
		p.logger.Error("error reading stream", zap.Error(err))
		return
	}

	// 记录完整的流式响应
	p.logger.Info("stream response",
		zap.String("api_key", MaskAPIKey(apiKey)),
		zap.Int("status", resp.StatusCode),
		zap.String("data", streamData.String()),
	)
}

// handleNormalResponse 处理普通响应
func (p *ProxyHandler) handleNormalResponse(c *gin.Context, resp *http.Response, apiKey string) {
	// 读取响应体
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		p.logger.Error("failed to read response body", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read response"})
		return
	}

	// 记录响应
	p.logger.Info("response",
		zap.String("api_key", MaskAPIKey(apiKey)),
		zap.Int("status", resp.StatusCode),
		zap.String("body", string(bodyBytes)),
	)

	// 复制响应头
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// 返回响应
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), bodyBytes)
}
