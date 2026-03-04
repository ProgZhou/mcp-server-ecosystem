# MCP 服务器生态系统

这是一个包含三个组件的 MCP 服务器生态系统：

## 组件

1. **calculator-server** - 计算器 MCP Server
2. **mcp-proxy** - MCP 代理服务器
3. **model-proxy** - 大模型代理服务器

## 快速启动

```bash
# 安装依赖
go mod download

# 运行计算器 MCP Server
go run ./calculator-server

# 运行 MCP 代理服务器
go run ./mcp-proxy

# 运行大模型代理服务器
go run ./model-proxy
```

## 项目结构

```
.
├── calculator-server/   # 计算器 MCP Server
├── mcp-proxy/          # MCP 代理服务器
├── model-proxy/        # 大模型代理服务器
├── logs/               # 日志输出目录
└── go.mod              # Go 模块定义
```
