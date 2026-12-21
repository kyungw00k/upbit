package cli

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMCPExecResultByExitCode(t *testing.T) {
	cases := []struct {
		name       string
		tool       string
		stdout     string
		stderr     string
		code       int
		runErr     error
		isError    bool
		textPrefix string
		contains   string
		structured bool
	}{
		{name: "object json", tool: "upbit_order_show", stdout: `{"uuid":"u1"}`, textPrefix: `{"uuid":"u1"}`, structured: true},
		{name: "array json", tool: "upbit_ticker", stdout: "[{\"market\":\"KRW-BTC\"}]\n", textPrefix: `[{"market":"KRW-BTC"}]`},
		{name: "stderr kept on success", tool: "upbit_ticker", stdout: "[]", stderr: "price resolved", textPrefix: "[]", contains: "stderr: price resolved"},
		{name: "non json stdout", tool: "upbit_ticker", stdout: "plain text", textPrefix: "plain text"},
		{name: "empty stdout is not executed", tool: "upbit_ticker", stderr: "Cancelled.", textPrefix: "not executed: Cancelled."},
		{name: "candle not executed hint", tool: "upbit_candle", stderr: "use --force", textPrefix: "not executed", contains: "from range"},
		{name: "exit 2 auth", tool: "upbit_balance", stderr: "out_of_scope: no permission", code: 2, isError: true, textPrefix: "[auth] out_of_scope: no permission"},
		{name: "exit 3 rate limit", tool: "upbit_ticker", stderr: "too many requests", code: 3, isError: true, textPrefix: "[rate_limit] too many requests"},
		{name: "exit 4 invalid", tool: "upbit_ticker", stderr: "invalid market", code: 4, isError: true, textPrefix: "[invalid] invalid market"},
		{name: "exit 1 error", tool: "upbit_ticker", stderr: "boom", code: 1, isError: true, textPrefix: "[error] boom"},
		{name: "unknown exit code", tool: "upbit_ticker", stderr: "weird", code: 7, isError: true, textPrefix: "[error] weird"},
		{name: "fallback to stdout", tool: "upbit_ticker", stdout: `{"error":"x"}`, code: 4, isError: true, textPrefix: `[invalid] {"error":"x"}`},
		{name: "no output at all", tool: "upbit_ticker", code: 1, isError: true, textPrefix: "[error] exit code 1"},
		{name: "run error", tool: "upbit_ticker", runErr: errors.New("command timed out"), code: -1, isError: true, textPrefix: "[error] command timed out"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := mcpExecResult(tc.tool, []byte(tc.stdout), []byte(tc.stderr), tc.code, tc.runErr)
			text := callText(res)
			if res.IsError != tc.isError {
				t.Errorf("isError = %v, want %v (text %q)", res.IsError, tc.isError, text)
			}
			if !strings.HasPrefix(text, tc.textPrefix) {
				t.Errorf("text = %q, want prefix %q", text, tc.textPrefix)
			}
			if tc.contains != "" && !strings.Contains(text, tc.contains) {
				t.Errorf("text = %q, want containing %q", text, tc.contains)
			}
			if (res.StructuredContent != nil) != tc.structured {
				t.Errorf("structuredContent = %v, want present=%v", res.StructuredContent, tc.structured)
			}
		})
	}
}

func TestRunCommandCapturesExitCodeAndStreams(t *testing.T) {
	stdout, stderr, code, err := runCommand(context.Background(), "sh", []string{"-c", "echo out; echo err >&2; exit 3"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if code != 3 || strings.TrimSpace(string(stdout)) != "out" || strings.TrimSpace(string(stderr)) != "err" {
		t.Errorf("got code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestRunCommandStdinIsEmpty(t *testing.T) {
	// 부모 stdin 에 sentinel 을 넣어 둔다. 자식이 부모 stdin 을 물려받으면 cat 이 sentinel 을 그대로 출력한다.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	const sentinel = "PARENT-STDIN-SENTINEL"
	if _, err := w.WriteString(sentinel); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}
	w.Close()
	orig := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = orig; r.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stdout, _, code, err := runCommand(ctx, "cat", nil)
	if err != nil || code != 0 {
		t.Fatalf("cat failed: code=%d err=%v", code, err)
	}
	if len(stdout) != 0 {
		t.Errorf("child read parent stdin: stdout=%q, want empty", stdout)
	}
}

func TestRunCommandTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _, code, err := runCommand(ctx, "sleep", []string{"5"})
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("err = %v, want timeout", err)
	}
	if code != -1 {
		t.Errorf("code = %d, want -1", code)
	}
	if time.Since(start) > 4*time.Second {
		t.Errorf("timeout did not stop the process promptly")
	}
}

func TestRunCommandStartFailure(t *testing.T) {
	_, _, _, err := runCommand(context.Background(), "/nonexistent/upbit-binary", nil)
	if err == nil {
		t.Error("want error for missing binary")
	}
}

func TestMCPRunnerAppliesTimeout(t *testing.T) {
	var deadlineSet bool
	r := &mcpRunner{timeout: time.Second, exec: func(ctx context.Context, argv []string) ([]byte, []byte, int, error) {
		_, deadlineSet = ctx.Deadline()
		return []byte("[]"), nil, 0, nil
	}}
	res := r.call(context.Background(), mustTool(t, "upbit_ticker"), nil)
	if res.IsError || !deadlineSet {
		t.Errorf("isError=%v deadlineSet=%v", res.IsError, deadlineSet)
	}
}
