# MCP 代理服务器

一个透明的 MCP (Model Context Protocol) 协议代理服务器，用于拦截和记录 Claude Code 与 MCP Server 之间的所有通信。

## 功能特性

- 透明转发 JSON-RPC 2.0 消息
- 记录所有请求和响应的完整结构
- 结构化日志输出（JSON 格式）
- 不影响原有 MCP 通信
- 支持 stdio 通信协议

## 使用方法

### 基本用法

```bash
# 启动代理服务器，转发到目标 MCP Server
go run ./mcp-proxy -target <目标MCP服务器命令> [参数...]

# 示例：代理计算器 MCP Server
go run ./mcp-proxy -target go -log-dir ./logs run ./calculator-server
```

### 命令行参数

- `-target`: 目标 MCP Server 的命令（必需）
- `-log-dir`: 日志文件目录（默认: logs）

### 日志文件

日志文件自动保存到指定目录，文件名格式：
```
mcp_proxy_server_<timestamp>.log
```

例如：`mcp_proxy_server_20260304_215929.log`

## 日志格式

日志采用 JSON 格式，包含以下信息：

```json
{
  "timestamp": "2026-03-04T21:59:29.123Z",
  "level": "info",
  "message": "JSON-RPC Message",
  "direction": "client->server",
  "message": {
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {...}
  }
}
```

## 架构设计

```
Claude Code <--stdio--> MCP Proxy <--stdio--> Target MCP Server
                           |
                           v
                      Log File
```

代理服务器：
1. 从 Claude Code 读取请求（stdin）
2. 记录请求到日志文件
3. 转发请求到目标 MCP Server
4. 从目标 MCP Server 读取响应
5. 记录响应到日志文件
6. 转发响应到 Claude Code（stdout）

## 测试

运行单元测试：
```bash
go test -v -cover
```

运行特定测试：
```bash
go test -v -run TestNewLogger
```

查看覆盖率报告：
```bash
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## 项目结构

```
mcp-proxy/
├── main.go              # 主程序入口
├── proxy.go             # 代理逻辑实现
├── logger.go            # 日志记录器
├── proxy_test.go        # 单元测试
├── integration_test.go  # 集成测试
├── coverage_test.go     # 覆盖率测试
├── main_test.go         # main 相关测试
└── run_test.go          # Run 方法测试
```

## 依赖

- Go 1.22+
- go.uber.org/zap - 结构化日志库

## 注意事项

1. 代理服务器是透明的，不会修改任何消息内容
2. 所有日志都以 JSON 格式记录，便于后续分析
3. 代理服务器会自动处理进程信号（SIGINT, SIGTERM）
4. 日志文件会在程序退出时自动关闭和刷新

## 示例

### 启动代理服务器

```bash
# 编译
go build -o mcp-proxy.exe

# 运行
./mcp-proxy.exe -target go -log-dir ./logs run ./calculator-server
```

### 查看日志

```bash
# 查看最新的日志文件
tail -f logs/mcp_proxy_server_*.log

# 使用 jq 格式化 JSON 日志
cat logs/mcp_proxy_server_*.log | jq .
```

## 故障排除

### 问题：代理服务器无法启动

检查：
- 目标 MCP Server 命令是否正确
- 目标 MCP Server 是否可执行
- 日志目录是否有写入权限

### 问题：日志文件为空

检查：
- 是否有消息通过代理
- 日志目录路径是否正确
- 程序是否正常退出（日志需要在退出时刷新）

## 许可证

MIT
