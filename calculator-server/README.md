# Calculator MCP Server

一个使用 Golang 和 mcp-go SDK 实现的计算器 MCP Server。

## 功能

- 支持基本算术运算：加法 (+)、减法 (-)、乘法 (*)、除法 (/)
- 处理除零错误
- 处理无效操作符
- 返回格式化的计算结果

## 构建

```bash
go build -o calculator-server.exe
```

## 运行

```bash
go run .
```

或直接运行编译后的可执行文件：

```bash
./calculator-server.exe
```

## 测试

运行所有测试：

```bash
go test -v
```

查看测试覆盖率：

```bash
go test -v -cover
```

生成覆盖率报告：

```bash
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## MCP 工具

### calculate

执行基本的算术运算。

**参数：**
- `a` (number, required): 第一个操作数
- `b` (number, required): 第二个操作数
- `operator` (string, required): 运算符 (+, -, *, /)

**返回：**
格式化的计算结果字符串，例如：`"10.00 + 5.00 = 15.00"`

**错误处理：**
- 除零错误：当 operator 为 "/" 且 b 为 0 时返回错误
- 无效操作符：当 operator 不是 +, -, *, / 之一时返回错误

## 测试覆盖率

- 核心业务逻辑覆盖率：100%
  - Calculate 函数：100%
  - calculateHandler 函数：100%
  - createServer 函数：100%
- 总体覆盖率：72%
  - 未覆盖部分为启动代码（main 和 run 函数）

## 项目结构

```
calculator-server/
├── calculator.go          # 计算器核心逻辑
├── calculator_test.go     # 单元测试
├── main.go               # MCP Server 主程序
├── README.md             # 本文件
└── calculator-server.exe # 编译后的可执行文件
```
