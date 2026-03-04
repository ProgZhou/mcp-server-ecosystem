package main

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name     string
		a        float64
		b        float64
		operator string
		want     string
		wantErr  bool
	}{
		{
			name:     "加法运算",
			a:        10.5,
			b:        2.3,
			operator: "+",
			want:     "10.50 + 2.30 = 12.80",
			wantErr:  false,
		},
		{
			name:     "减法运算",
			a:        10.5,
			b:        2.0,
			operator: "-",
			want:     "10.50 - 2.00 = 8.50",
			wantErr:  false,
		},
		{
			name:     "乘法运算",
			a:        5.0,
			b:        3.0,
			operator: "*",
			want:     "5.00 * 3.00 = 15.00",
			wantErr:  false,
		},
		{
			name:     "除法运算",
			a:        10.0,
			b:        2.0,
			operator: "/",
			want:     "10.00 / 2.00 = 5.00",
			wantErr:  false,
		},
		{
			name:     "除零错误",
			a:        10.0,
			b:        0.0,
			operator: "/",
			want:     "",
			wantErr:  true,
		},
		{
			name:     "无效操作符",
			a:        10.0,
			b:        2.0,
			operator: "%",
			want:     "",
			wantErr:  true,
		},
		{
			name:     "负数加法",
			a:        -5.5,
			b:        3.2,
			operator: "+",
			want:     "-5.50 + 3.20 = -2.30",
			wantErr:  false,
		},
		{
			name:     "负数乘法",
			a:        -4.0,
			b:        -2.0,
			operator: "*",
			want:     "-4.00 * -2.00 = 8.00",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.a, tt.b, tt.operator)
			if (err != nil) != tt.wantErr {
				t.Errorf("Calculate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Calculate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculateHandler(t *testing.T) {
	tests := []struct {
		name      string
		arguments map[string]interface{}
		wantText  string
		wantError bool
	}{
		{
			name: "正常加法",
			arguments: map[string]interface{}{
				"a":        10.0,
				"b":        5.0,
				"operator": "+",
			},
			wantText:  "10.00 + 5.00 = 15.00",
			wantError: false,
		},
		{
			name: "正常除法",
			arguments: map[string]interface{}{
				"a":        20.0,
				"b":        4.0,
				"operator": "/",
			},
			wantText:  "20.00 / 4.00 = 5.00",
			wantError: false,
		},
		{
			name: "除零错误",
			arguments: map[string]interface{}{
				"a":        10.0,
				"b":        0.0,
				"operator": "/",
			},
			wantText:  "",
			wantError: true,
		},
		{
			name: "缺少参数a",
			arguments: map[string]interface{}{
				"b":        5.0,
				"operator": "+",
			},
			wantText:  "",
			wantError: true,
		},
		{
			name: "缺少参数b",
			arguments: map[string]interface{}{
				"a":        10.0,
				"operator": "+",
			},
			wantText:  "",
			wantError: true,
		},
		{
			name: "缺少参数operator",
			arguments: map[string]interface{}{
				"a": 10.0,
				"b": 5.0,
			},
			wantText:  "",
			wantError: true,
		},
		{
			name: "参数a类型错误",
			arguments: map[string]interface{}{
				"a":        "not a number",
				"b":        5.0,
				"operator": "+",
			},
			wantText:  "",
			wantError: true,
		},
		{
			name: "参数b类型错误",
			arguments: map[string]interface{}{
				"a":        10.0,
				"b":        "not a number",
				"operator": "+",
			},
			wantText:  "",
			wantError: true,
		},
		{
			name: "参数operator类型错误",
			arguments: map[string]interface{}{
				"a":        10.0,
				"b":        5.0,
				"operator": 123,
			},
			wantText:  "",
			wantError: true,
		},
		{
			name: "无效操作符",
			arguments: map[string]interface{}{
				"a":        10.0,
				"b":        5.0,
				"operator": "%",
			},
			wantText:  "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calculateHandler(tt.arguments)
			if err != nil {
				t.Errorf("calculateHandler() unexpected error: %v", err)
				return
			}

			if tt.wantError {
				if !result.IsError {
					t.Errorf("calculateHandler() expected error result, got success")
				}
			} else {
				if result.IsError {
					t.Errorf("calculateHandler() unexpected error result: %v", result.Content)
				}
				// 检查文本内容
				if len(result.Content) > 0 {
					if textContent, ok := result.Content[0].(mcp.TextContent); ok {
						if textContent.Text != tt.wantText {
							t.Errorf("calculateHandler() text = %v, want %v", textContent.Text, tt.wantText)
						}
					} else {
						t.Errorf("calculateHandler() content is not TextContent")
					}
				}
			}
		})
	}
}

func TestCreateServer(t *testing.T) {
	s := createServer()
	if s == nil {
		t.Fatal("createServer() returned nil")
	}

	// 验证 server 已创建
	// 注意：由于 MCPServer 的内部结构不可访问，我们只能验证它不为 nil
	// 实际的工具注册会在集成测试中验证
}
