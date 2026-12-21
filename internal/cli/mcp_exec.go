package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpExecFunc CLI 인자 배열로 upbit 명령을 실행한다. 테스트는 가짜를 주입한다.
// err 는 실행 자체가 실패했을 때(시작 실패, 타임아웃)만 채운다. 0 이 아닌 종료 코드는 err 가 아니다.
type mcpExecFunc func(ctx context.Context, argv []string) (stdout, stderr []byte, exitCode int, err error)

// mcpCallTimeout 도구 호출 하나의 자식 프로세스 제한 시간
const mcpCallTimeout = 60 * time.Second

// execSelf 자기 바이너리를 자식 프로세스로 실행 (stdin 은 비워 확인 프롬프트가 항상 거절되게 한다)
func execSelf(ctx context.Context, argv []string) ([]byte, []byte, int, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, nil, -1, fmt.Errorf("locate upbit binary: %w", err)
	}
	return runCommand(ctx, self, argv)
}

// runCommand name 을 argv 로 실행해 stdout, stderr, 종료 코드를 모은다. 환경변수(키)는 그대로 상속한다.
func runCommand(ctx context.Context, name string, argv []string) ([]byte, []byte, int, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, argv...)
	cmd.Stdin = nil // /dev/null
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.WaitDelay = 2 * time.Second

	err := cmd.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		if errors.Is(ctxErr, context.DeadlineExceeded) {
			return stdout.Bytes(), stderr.Bytes(), -1, fmt.Errorf("command timed out")
		}
		return stdout.Bytes(), stderr.Bytes(), -1, fmt.Errorf("command canceled: %w", ctxErr)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.Bytes(), stderr.Bytes(), exitErr.ExitCode(), nil
	}
	if err != nil {
		return stdout.Bytes(), stderr.Bytes(), -1, fmt.Errorf("run command: %w", err)
	}
	return stdout.Bytes(), stderr.Bytes(), 0, nil
}

// mcpRunner 도구 호출을 검증하고 실행기로 넘긴다
type mcpRunner struct {
	exec          mcpExecFunc
	timeout       time.Duration
	confirmMu     sync.Mutex
	confirmations map[string]mcpConfirmation
	now           func() time.Time
}

// call tools/call 하나 처리. 오류는 모두 도구 결과(isError)로 돌려준다.
func (r *mcpRunner) call(ctx context.Context, t *mcpTool, raw json.RawMessage) *mcp.CallToolResult {
	args, err := decodeMCPArgs(raw)
	if err != nil {
		return mcpErrorResult("[invalid]", err.Error())
	}
	argv, err := t.buildArgv(args)
	if err != nil {
		return mcpErrorResult("[invalid]", err.Error())
	}
	if t.write() {
		return r.handleWriteCall(ctx, t, args, argv)
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	stdout, stderr, code, err := r.exec(ctx, argv)
	return mcpExecResult(t.tool.Name, stdout, stderr, code, err)
}

// mcpExitTags 종료 코드(api/errors.go ExitCode) → 오류 태그
var mcpExitTags = map[int]string{
	2: "[auth]",
	3: "[rate_limit]",
	4: "[invalid]",
}

// mcpExecResult 자식 프로세스 결과를 도구 결과로 변환
func mcpExecResult(toolName string, stdout, stderr []byte, code int, runErr error) *mcp.CallToolResult {
	out := strings.TrimSpace(string(stdout))
	errText := strings.TrimSpace(string(stderr))

	if runErr != nil {
		return mcpErrorResult("[error]", joinNonEmpty(runErr.Error(), errText))
	}
	if code != 0 {
		tag, ok := mcpExitTags[code]
		if !ok {
			tag = "[error]"
		}
		msg := joinNonEmpty(errText, out)
		if msg == "" {
			msg = fmt.Sprintf("exit code %d", code)
		}
		return mcpErrorResult(tag, msg)
	}

	// 확인이 거절된 명령은 stdout 없이 종료 코드 0 으로 끝난다 (docs/mcp-design.md 2절 5항)
	if out == "" {
		text := "not executed"
		if errText != "" {
			text += ": " + errText
		}
		if toolName == "upbit_candle" {
			text += "\nThe request is too large. Shorten the from range or use a larger interval."
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
	}

	res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: out}}}
	var parsed any
	if json.Unmarshal([]byte(out), &parsed) == nil {
		// 구버전 클라이언트 호환: structuredContent 는 object 일 때만 넣는다
		if obj, ok := parsed.(map[string]any); ok {
			res.StructuredContent = obj
		}
	}
	if errText != "" {
		res.Content = append(res.Content, &mcp.TextContent{Text: "stderr: " + errText})
	}
	return res
}

func mcpErrorResult(tag, msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: tag + " " + msg}},
	}
}

func joinNonEmpty(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, "\n")
}
