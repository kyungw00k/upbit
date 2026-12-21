package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/kyungw00k/upbit/api"
	"github.com/kyungw00k/upbit/internal/config"
	"github.com/kyungw00k/upbit/internal/i18n"
)

// flagAllowWrite --allow-write 값 (쉼표로 구분한 쓰기 그룹)
var flagAllowWrite string

var mcpCmd = &cobra.Command{
	Use:     "mcp",
	Short:   "Run an MCP (Model Context Protocol) server over stdio",
	GroupID: "util",
	Long: `Run an MCP server on stdin/stdout for MCP clients such as Claude Code.

Read-only tools are always registered. Account tools need UPBIT_ACCESS_KEY and
UPBIT_SECRET_KEY in this process's environment; without them only market data
tools are registered.

Write tools are not registered unless --allow-write names their group:
  order    buy, sell, order cancel, order replace (default when no value is given)
  lending  lending borrow, repay, add-collateral
  pocket   pocket transfer send, pocket universal send
  deposit  deposit address create, travelrule verify-txid, verify-uuid
Withdrawals are never exposed. stdout carries the protocol only; warnings go to stderr.
Tool descriptions are always English, whatever the locale.

Exit status: 0 when the client closes stdin, 4 on usage errors (bad flag or
group name), 1 when the server fails (for example malformed protocol input).`,
	Example: `  upbit mcp                              # read-only tools
  upbit mcp --allow-write                # plus order tools
  upbit mcp --allow-write=order,lending  # plus order and lending tools
  claude mcp add upbit -- upbit mcp      # register with Claude Code`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			return mcpUsageError(fmt.Errorf("unexpected argument %q: pass write groups with '=', e.g. --allow-write=order,lending", args[0]))
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		groups, err := parseWriteGroups(flagAllowWrite)
		if err != nil {
			return mcpUsageError(err)
		}
		if i18n.IsKorean() {
			return runMCPInEnglish(cmd.Context(), os.Args[1:])
		}
		hasAuth := mcpHasAuth()
		if len(groups) > 0 && !hasAuth {
			fmt.Fprintln(cmd.ErrOrStderr(), "upbit mcp: warning: --allow-write ignored because UPBIT_ACCESS_KEY or UPBIT_SECRET_KEY is not set")
		}
		server, err := newMCPServer(mcpOptions{hasAuth: hasAuth, writeGroups: groups, exec: execSelf})
		if err != nil {
			return err
		}
		if err := server.Run(cmd.Context(), &mcp.StdioTransport{}); err != nil {
			return fmt.Errorf("upbit mcp: %w", err)
		}
		return nil
	},
}

// mcpUsageError 사용법 오류를 종료 코드 4(입력 오류)로 끝나게 한다. 서버 실행 실패는 1.
// main 은 api.APIError 의 ExitCode 만 따르므로 같은 경로를 쓴다 (Code 가 비어 메시지만 출력됨).
func mcpUsageError(err error) error {
	return &api.APIError{Message: "upbit mcp: " + err.Error(), StatusCode: 400}
}

// runMCPInEnglish 도구 설명은 init 때 로캘로 정해지므로(i18n) 한국어 로캘이면
// LC_ALL=C 로 자신을 다시 띄워 설명을 영어로 고정한다 (docs/mcp-design.md 9절 Q7).
func runMCPInEnglish(ctx context.Context, args []string) error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("upbit mcp: locate executable: %w", err)
	}
	c := exec.CommandContext(ctx, self, args...)
	c.Env = append(os.Environ(), "LC_ALL=C") // 중복 키는 마지막 값이 쓰인다
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("upbit mcp: server process: %w", err)
	}
	return nil
}

// mcpOptions 서버 구성. 시작 시 한 번 정해지고 세션 중에 바뀌지 않는다.
type mcpOptions struct {
	hasAuth     bool
	writeGroups []string
	exec        mcpExecFunc
	now         func() time.Time // 테스트가 확인 토큰 만료를 검사할 때 시계를 고정한다. nil 이면 time.Now
}

// parseWriteGroups --allow-write 값을 그룹 목록으로 해석. 알 수 없는 이름은 오류.
func parseWriteGroups(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	var groups []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(value, ",") {
		g := strings.TrimSpace(raw)
		switch {
		case g == "":
			return nil, fmt.Errorf("--allow-write: empty group name in %q (valid: %s)", value, strings.Join(validWriteGroups, ", "))
		case g == "withdraw":
			return nil, fmt.Errorf("--allow-write: withdrawals are never exposed over MCP; use the CLI directly")
		case !isValidWriteGroup(g):
			return nil, fmt.Errorf("--allow-write: unknown group %q (valid: %s)", g, strings.Join(validWriteGroups, ", "))
		}
		if !seen[g] {
			seen[g] = true
			groups = append(groups, g)
		}
	}
	return groups, nil
}

func isValidWriteGroup(g string) bool {
	for _, v := range validWriteGroups {
		if g == v {
			return true
		}
	}
	return false
}

// mcpHasAuth 두 키가 모두 있을 때만 인증 도구를 등록한다 (docs/mcp-design.md 9절 Q3)
func mcpHasAuth() bool {
	cfg, err := config.Load()
	return err == nil && cfg.AccessKey != "" && cfg.SecretKey != ""
}

// newMCPServer 도구, instructions, prompts 를 등록한 서버를 만든다 (트랜스포트 연결 전)
func newMCPServer(opts mcpOptions) (*mcp.Server, error) {
	// 그룹 목록의 사본을 서버가 소유한다. 핸들러 클로저에 담긴 opts 를 세션이 살아 있는
	// 동안 다시 읽으므로(renderExitLevels), 나중에 호출자가 원본 슬라이스를 바꿔도
	// instructions · 등록 목록 · 프롬프트 안내가 바뀌지 않는다.
	opts.writeGroups = slices.Clone(opts.writeGroups)
	tools, err := buildMCPTools(opts.hasAuth, opts.writeGroups)
	if err != nil {
		return nil, err
	}
	instructions, err := mcpInstructions(opts)
	if err != nil {
		return nil, err
	}
	server := mcp.NewServer(
		&mcp.Implementation{Name: "upbit", Version: Version},
		&mcp.ServerOptions{Instructions: instructions},
	)
	runner := &mcpRunner{exec: opts.exec, timeout: mcpCallTimeout, now: opts.now}
	for _, t := range tools {
		server.AddTool(t.tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return runner.call(ctx, t, req.Params.Arguments), nil
		})
	}
	registerPrompts(server, opts)
	return server, nil
}

func init() {
	mcpCmd.Flags().StringVar(&flagAllowWrite, "allow-write", "",
		"enable write tool groups, comma separated: order, lending, pocket, deposit (no value = order)")
	mcpCmd.Flags().Lookup("allow-write").NoOptDefVal = writeGroupOrder
	mcpCmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return mcpUsageError(err) })
	rootCmd.AddCommand(mcpCmd)
}
