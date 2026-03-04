package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Server 代理服务器
type Server struct {
	logger  *LoggerWithCloser
	handler *ProxyHandler
	engine  *gin.Engine
	port    int
}

// NewServer 创建服务器
func NewServer(logger *LoggerWithCloser, port int) *Server {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())

	handler := NewProxyHandler(logger.Logger)

	server := &Server{
		logger:  logger,
		handler: handler,
		engine:  engine,
		port:    port,
	}

	server.setupRoutes()
	return server
}

// setupRoutes 设置路由
func (s *Server) setupRoutes() {
	s.engine.POST("/v1/messages", s.handler.HandleMessages)
}

// Run 启动服务器
func (s *Server) Run() error {
	addr := fmt.Sprintf(":%d", s.port)
	s.logger.Info("starting server", zap.String("addr", addr))
	return s.engine.Run(addr)
}
