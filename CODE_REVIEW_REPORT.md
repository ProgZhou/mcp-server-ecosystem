# Go 代码审查报告

## 审查日期
2026-03-04

## 项目概览
- **calculator-server/** - 计算器 MCP Server (113 行)
- **mcp-proxy/** - MCP 代理服务器 (152 行核心代码)
- **model-proxy/** - 大模型代理服务器 (180 行核心代码)

---

## 🔴 CRITICAL 问题（必须立即修复）

### 1. Goroutine 泄漏 - mcp-proxy/proxy.go:72-138

**问题描述**:
```go
func (p *Proxy) Run() error {
    errChan := make(chan error, 2)

    // 启动两个 goroutine
    go func() { /* 从目标服务器读取 */ }()
    go func() { /* 从 stdin 读取 */ }()

    // 只等待第一个错误
    select {
    case err := <-errChan:
        return err
    }
}
```

**严重性**: CRITICAL

**影响**:
- 当一个 goroutine 出错返回时，另一个 goroutine 会继续运行
- 没有取消机制，导致 goroutine 泄漏
- 资源（文件句柄、管道）无法正确释放

**建议修复**:
```go
func (p *Proxy) Run() error {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    errChan := make(chan error, 2)

    go func() {
        // 使用 ctx 控制生命周期
        // 当 ctx.Done() 时退出
    }()

    go func() {
        // 同样使用 ctx 控制
    }()

    // 等待第一个错误，然后取消所有 goroutine
    err := <-errChan
    cancel() // 通知其他 goroutine 退出
    return err
}
```

---

### 2. 错误被忽略 - mcp-proxy/proxy.go:91, 118

**问题**:
```go
json.Unmarshal(line, &rawMsg)  // 错误被忽略
```

**严重性**: CRITICAL

**影响**: 如果 JSON 解析失败，会记录空的或错误的消息，导致日志不准确

**建议**: 检查错误并记录警告

---

### 3. 资源泄漏 - model-proxy/logger.go:21

**问题**:
```go
func (l *LoggerWithCloser) Close() error {
    l.Sync()  // 错误被忽略
    return l.file.Close()
}
```

**严重性**: CRITICAL

**影响**: `Sync()` 失败时数据可能丢失，但错误被忽略

**建议修复**:
```go
func (l *LoggerWithCloser) Close() error {
    if err := l.Sync(); err != nil {
        // 尝试关闭文件，但返回 Sync 错误
        l.file.Close()
        return fmt.Errorf("failed to sync logger: %w", err)
    }
    return l.file.Close()
}
```

---

### 4. 进程未正确等待 - mcp-proxy/proxy.go:147-148

**问题**:
```go
func (p *Proxy) Close() error {
    if p.targetCmd != nil && p.targetCmd.Process != nil {
        p.targetCmd.Process.Kill()
        p.targetCmd.Wait()  // 错误被忽略
    }
    return nil
}
```

**严重性**: HIGH

**影响**:
- `Wait()` 的错误被忽略
- 可能产生僵尸进程
- 没有超时机制，可能永久阻塞

**建议修复**:
```go
func (p *Proxy) Close() error {
    if p.targetStdin != nil {
        p.targetStdin.Close()
    }

    if p.targetCmd != nil && p.targetCmd.Process != nil {
        // 先尝试优雅关闭
        p.targetCmd.Process.Signal(syscall.SIGTERM)

        // 等待最多 5 秒
        done := make(chan error, 1)
        go func() {
            done <- p.targetCmd.Wait()
        }()

        select {
        case err := <-done:
            return err
        case <-time.After(5 * time.Second):
            // 超时后强制杀死
            p.targetCmd.Process.Kill()
            return fmt.Errorf("process killed after timeout")
        }
    }
    return nil
}
```

---

## 🟡 HIGH 问题（尽快修复）

### 5. HTTP 客户端未配置超时 - model-proxy/proxy.go:29

**问题**:
```go
client: &http.Client{},  // 没有超时配置
```

**严重性**: HIGH

**影响**: 请求可能永久挂起，导致 goroutine 泄漏

**建议修复**:
```go
client: &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
},
```

---

### 6. 并发测试不完善 - mcp-proxy/proxy_test.go:201-229

**问题**:
- 没有使用 `sync.WaitGroup`，代码不够惯用
- 没有检测数据竞争
- 测试覆盖不足

**建议**: 使用 `sync.WaitGroup` 和 `-race` 标志

---

## 🟠 MEDIUM 问题（建议修复）

### 7. 日志记录敏感信息 - model-proxy/proxy.go:67

**问题**: 请求体可能包含敏感信息（用户数据、提示词等）

**建议**: 添加配置选项控制是否记录请求体，或者只记录摘要

---

### 8. 缺少 Context 参数

Go 惯例是将 `context.Context` 作为第一个参数传递，但以下函数缺少：
- `Calculate(a, b float64, operator string)` - calculator-server/calculator.go:15
- `NewProxy(logger, targetCommand, targetArgs)` - mcp-proxy/proxy.go:40

**建议**: 添加 context 参数以支持取消和超时

---

### 9. 字符串拼接效率问题 - model-proxy/proxy.go:124-134

**问题**: `line + "\n"` 会创建临时字符串

**建议**:
```go
streamData.WriteString(line)
streamData.WriteString("\n")
```

---

### 10. 缺少输入验证 - calculator-server/calculator.go

虽然检查了除零，但没有检查：
- NaN 值
- Infinity 值
- 极大/极小值可能导致溢出

---

### 11. 日志文件未轮转

每次启动创建新日志文件，但没有：
- 文件大小限制
- 自动清理旧日志
- 日志轮转机制

---

## ✅ 优点

1. **良好的测试覆盖**: 所有组件都有完善的单元测试
2. **表驱动测试**: 使用了 Go 惯用的表驱动测试模式
3. **错误包装**: 大部分地方正确使用了 `fmt.Errorf` 和 `%w`
4. **结构化日志**: 使用 zap 进行结构化日志记录
5. **代码组织**: 文件大小合理，职责清晰
6. **错误消息**: 符合 Go 惯例（小写，无标点）

---

## 📊 问题统计

| 严重级别 | 数量 | 必须修复 |
|---------|------|---------|
| CRITICAL | 4 | ✓ |
| HIGH | 2 | ✓ |
| MEDIUM | 5 | 建议 |

---

## 🎯 优先修复建议

### 立即修复 (CRITICAL)
1. Goroutine 泄漏问题（添加 context 取消机制）
2. 被忽略的错误（json.Unmarshal, Sync）
3. 进程清理问题（添加超时和错误处理）
4. 资源泄漏（logger.Sync 错误处理）

### 尽快修复 (HIGH)
1. HTTP 客户端超时配置
2. 改进并发测试

### 计划修复 (MEDIUM)
1. 添加 context 参数
2. 优化字符串拼接
3. 添加日志轮转
4. 敏感信息处理
5. 输入验证增强

---

## 🔧 运行建议

```bash
# 启用 race detector 测试（需要 CGO）
CGO_ENABLED=1 go test -race ./...

# 使用 staticcheck 进行静态分析
go install honnef.co/go/tools/cmd/staticcheck@latest
staticcheck ./...

# 检查测试覆盖率
go test -cover ./...
```

---

## 结论

整体来说，代码质量不错，但存在一些关键的并发安全和资源管理问题需要立即修复。建议优先修复 CRITICAL 级别的问题，然后再处理 HIGH 和 MEDIUM 级别的问题。

修复这些问题后，代码将更加健壮和可靠，适合在生产环境中使用。
