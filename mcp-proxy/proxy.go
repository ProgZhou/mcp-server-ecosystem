package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// JSONRPCMessage 表示 JSON-RPC 2.0 消息
type JSONRPCMessage struct {
	JSONRPC string                 `json:"jsonrpc"`
	ID      interface{}            `json:"id,omitempty"`
	Method  string                 `json:"method,omitempty"`
	Params  interface{}            `json:"params,omitempty"`
	Result  interface{}            `json:"result,omitempty"`
	Error   *JSONRPCError          `json:"error,omitempty"`
	Raw     map[string]interface{} `json:"-"`
}

// JSONRPCError 表示 JSON-RPC 错误
type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Proxy MCP 代理服务器
type Proxy struct {
	logger       *Logger
	targetCmd    *exec.Cmd
	targetStdin  io.WriteCloser
	targetStdout io.ReadCloser
	targetStderr io.ReadCloser
}

// NewProxy 创建新的代理实例
func NewProxy(logger *Logger, targetCommand string, targetArgs []string) (*Proxy, error) {
	cmd := exec.Command(targetCommand, targetArgs...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start target command: %w", err)
	}

	return &Proxy{
		logger:       logger,
		targetCmd:    cmd,
		targetStdin:  stdin,
		targetStdout: stdout,
		targetStderr: stderr,
	}, nil
}

// Run 启动代理服务器
func (p *Proxy) Run() error {
	// 启动 goroutine 处理目标服务器的输出
	errChan := make(chan error, 2)

	// 从目标服务器读取响应并转发到 Claude Code
	go func() {
		scanner := bufio.NewScanner(p.targetStdout)
		for scanner.Scan() {
			line := scanner.Bytes()

			// 解析 JSON-RPC 消息
			var msg JSONRPCMessage
			if err := json.Unmarshal(line, &msg); err != nil {
				p.logger.sugar.Errorf("Failed to parse response: %v", err)
				continue
			}

			// 记录响应
			var rawMsg map[string]interface{}
			json.Unmarshal(line, &rawMsg)
			p.logger.LogMessage("server->client", rawMsg)

			// 转发到 Claude Code (stdout)
			fmt.Println(string(line))
		}

		if err := scanner.Err(); err != nil {
			errChan <- fmt.Errorf("error reading from target stdout: %w", err)
		}
	}()

	// 从 Claude Code 读取请求并转发到目标服务器
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			line := scanner.Bytes()

			// 解析 JSON-RPC 消息
			var msg JSONRPCMessage
			if err := json.Unmarshal(line, &msg); err != nil {
				p.logger.sugar.Errorf("Failed to parse request: %v", err)
				continue
			}

			// 记录请求
			var rawMsg map[string]interface{}
			json.Unmarshal(line, &rawMsg)
			p.logger.LogMessage("client->server", rawMsg)

			// 转发到目标服务器
			if _, err := p.targetStdin.Write(append(line, '\n')); err != nil {
				errChan <- fmt.Errorf("error writing to target stdin: %w", err)
				return
			}
		}

		if err := scanner.Err(); err != nil {
			errChan <- fmt.Errorf("error reading from stdin: %w", err)
		}
	}()

	// 等待错误或进程结束
	select {
	case err := <-errChan:
		return err
	}
}

// Close 关闭代理服务器
func (p *Proxy) Close() error {
	if p.targetStdin != nil {
		p.targetStdin.Close()
	}

	if p.targetCmd != nil && p.targetCmd.Process != nil {
		p.targetCmd.Process.Kill()
		p.targetCmd.Wait()
	}

	return nil
}
