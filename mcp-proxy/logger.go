package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger 封装 zap logger 提供结构化日志功能
type Logger struct {
	logger *zap.Logger
	sugar  *zap.SugaredLogger
	file   *os.File
}

// NewLogger 创建新的日志记录器
// logDir: 日志文件目录
// 返回: Logger 实例和错误
func NewLogger(logDir string) (*Logger, error) {
	// 确保日志目录存在
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// 生成日志文件名: mcp_proxy_server_<timestamp>.log
	timestamp := time.Now().Format("20060102_150405")
	logFile := filepath.Join(logDir, fmt.Sprintf("mcp_proxy_server_%s.log", timestamp))

	// 打开日志文件
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	// 配置编码器
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建核心
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(file),
		zapcore.InfoLevel,
	)

	// 创建 logger
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))

	return &Logger{
		logger: logger,
		sugar:  logger.Sugar(),
		file:   file,
	}, nil
}

// LogRequest 记录 MCP 请求
func (l *Logger) LogRequest(method string, params interface{}) {
	l.logger.Info("MCP Request",
		zap.String("direction", "client->server"),
		zap.String("method", method),
		zap.Any("params", params),
	)
}

// LogResponse 记录 MCP 响应
func (l *Logger) LogResponse(result interface{}, err error) {
	if err != nil {
		l.logger.Error("MCP Response",
			zap.String("direction", "server->client"),
			zap.Error(err),
		)
	} else {
		l.logger.Info("MCP Response",
			zap.String("direction", "server->client"),
			zap.Any("result", result),
		)
	}
}

// LogMessage 记录完整的 JSON-RPC 消息
func (l *Logger) LogMessage(direction string, message map[string]interface{}) {
	l.logger.Info("JSON-RPC Message",
		zap.String("direction", direction),
		zap.Any("message", message),
	)
}

// Close 关闭日志记录器
func (l *Logger) Close() error {
	if err := l.logger.Sync(); err != nil {
		return err
	}
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}
