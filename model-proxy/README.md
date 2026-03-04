# Model Proxy Server

大模型代理服务器，用于拦截和记录 Claude Code 到 Anthropic API 的所有请求。

## 功能特性

- 代理 `/v1/messages` 端点
- 支持流式响应（SSE - Server-Sent Events）
- 支持非流式响应
- 记录完整的请求和响应内容
- API key 脱敏（只显示前 8 位）
- 结构化日志（JSON 格式）

## 构建

```bash
go build -o model-proxy.exe
```

## 运行

```bash
# 使用默认配置（端口 8081，日志目录 logs）
./model-proxy.exe

# 自定义端口和日志目录
./model-proxy.exe -port 8082 -log-dir /path/to/logs
```

## 配置 Claude Code

修改 Claude Code 的配置，将 API 端点指向代理服务器：

```
API Base URL: http://localhost:8081
```

## 日志

日志文件保存在 `logs/` 目录下，文件名格式：

```
model_proxy_server_<timestamp>.log
```

日志内容包括：
- 请求方法、路径、API key（脱敏）
- 请求体
- 响应状态码
- 响应体（流式或非流式）

## 测试

```bash
# 运行所有测试
go test -v

# 运行测试并生成覆盖率报告
go test -v -coverprofile=coverage.out

# 查看覆盖率详情
go tool cover -func=coverage.out

# 生成 HTML 覆盖率报告
go tool cover -html=coverage.out -o coverage.html
```

## 架构

- `main.go` - 主程序入口
- `server.go` - HTTP 服务器
- `proxy.go` - 代理逻辑（处理请求转发和响应）
- `logger.go` - 日志记录器
- `server_test.go` - 单元测试和集成测试

## API

### POST /v1/messages

代理 Anthropic API 的 `/v1/messages` 端点。

**请求头：**
- `x-api-key`: Anthropic API key（必需）
- `Content-Type`: application/json

**请求体：**
```json
{
  "model": "claude-3-opus-20240229",
  "messages": [
    {
      "role": "user",
      "content": "Hello"
    }
  ],
  "stream": false
}
```

**响应：**
- 非流式：返回 JSON 响应
- 流式：返回 SSE 流

## 安全注意事项

- API key 在日志中会被脱敏（只显示前 8 位）
- 日志文件包含完整的请求和响应内容，请妥善保管
- 不要将日志文件提交到版本控制系统
