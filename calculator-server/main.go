package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// run 是主要的应用逻辑，可以被测试
func run() error {
	// 设置日志输出到文件，避免干扰 stdio 通信
	logFile, err := os.OpenFile("calculator-server.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "[Calculator] ", log.LstdFlags|log.Lshortfile)

	// 创建并配置 server
	s := createServer()

	logger.Println("Starting Calculator MCP Server via stdio...")

	// 启动 stdio server
	if err := server.ServeStdio(s); err != nil {
		logger.Printf("Server error: %v\n", err)
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

// createServer 创建并配置 MCP Server
func createServer() *server.MCPServer {
	s := server.NewMCPServer(
		"Calculator Server",
		"1.0.0",
		server.WithLogging(),
	)

	// 注册 calculate 工具
	tool := mcp.NewTool("calculate",
		mcp.WithDescription("执行基本的算术运算（加、减、乘、除）"),
		mcp.WithNumber("a",
			mcp.Required(),
			mcp.Description("第一个操作数"),
		),
		mcp.WithNumber("b",
			mcp.Required(),
			mcp.Description("第二个操作数"),
		),
		mcp.WithString("operator",
			mcp.Required(),
			mcp.Description("运算符：+ (加法), - (减法), * (乘法), / (除法)"),
		),
	)

	s.AddTool(tool, calculateHandler)

	return s
}

// calculateHandler 处理 calculate 工具调用
func calculateHandler(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
	// 获取参数 a
	aVal, ok := arguments["a"]
	if !ok {
		return mcp.NewToolResultError("缺少参数 'a'"), nil
	}
	a, ok := aVal.(float64)
	if !ok {
		return mcp.NewToolResultError("参数 'a' 必须是数字"), nil
	}

	// 获取参数 b
	bVal, ok := arguments["b"]
	if !ok {
		return mcp.NewToolResultError("缺少参数 'b'"), nil
	}
	b, ok := bVal.(float64)
	if !ok {
		return mcp.NewToolResultError("参数 'b' 必须是数字"), nil
	}

	// 获取参数 operator
	operatorVal, ok := arguments["operator"]
	if !ok {
		return mcp.NewToolResultError("缺少参数 'operator'"), nil
	}
	operator, ok := operatorVal.(string)
	if !ok {
		return mcp.NewToolResultError("参数 'operator' 必须是字符串"), nil
	}

	// 执行计算
	result, err := Calculate(a, b, operator)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(result), nil
}
