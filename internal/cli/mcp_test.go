package cli

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kyungw00k/upbit/api"
)

var quotationTools = []string{
	"upbit_candle", "upbit_market", "upbit_orderbook", "upbit_orderbook-levels",
	"upbit_tick-size", "upbit_ticker", "upbit_trades",
}

var accountReadTools = []string{
	"upbit_api-keys", "upbit_balance", "upbit_deposit_address", "upbit_deposit_list", "upbit_deposit_show",
	"upbit_lending_chance", "upbit_lending_list", "upbit_lending_show", "upbit_lending_status",
	"upbit_order_chance", "upbit_order_list", "upbit_order_show",
	"upbit_pocket_apikeys", "upbit_pocket_balance", "upbit_pocket_list",
	"upbit_pocket_transfer_list", "upbit_pocket_universal_list",
	"upbit_travelrule_vasps", "upbit_wallet", "upbit_withdraw_list", "upbit_withdraw_show",
}

var writeToolsByGroup = map[string][]string{
	"order":   {"upbit_buy", "upbit_order_cancel", "upbit_order_replace", "upbit_sell"},
	"lending": {"upbit_lending_add-collateral", "upbit_lending_borrow", "upbit_lending_repay"},
	"pocket":  {"upbit_pocket_transfer_send", "upbit_pocket_universal_send"},
	"deposit": {"upbit_deposit_address_create", "upbit_travelrule_verify-txid", "upbit_travelrule_verify-uuid"},
}

// fakeExec 실행기 대역. 받은 인자 배열을 기록하고 정해 둔 결과를 돌려준다.
type fakeExec struct {
	mu     sync.Mutex
	calls  [][]string
	stdout string
	stderr string
	code   int
}

func (f *fakeExec) run(_ context.Context, argv []string) ([]byte, []byte, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, append([]string(nil), argv...))
	return []byte(f.stdout), []byte(f.stderr), f.code, nil
}

func connectMCP(t *testing.T, opts mcpOptions) *mcp.ClientSession {
	t.Helper()
	server, err := newMCPServer(opts)
	if err != nil {
		t.Fatalf("newMCPServer: %v", err)
	}
	st, ct := mcp.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() {
		cs.Close()
		ss.Wait()
	})
	return cs
}

func listTools(t *testing.T, cs *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	out := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		out[tool.Name] = tool
	}
	return out
}

func sortedNames(m map[string]*mcp.Tool) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func concat(lists ...[]string) []string {
	var out []string
	for _, l := range lists {
		out = append(out, l...)
	}
	sort.Strings(out)
	return out
}

func TestMCPToolsListByMode(t *testing.T) {
	w := writeToolsByGroup
	cases := []struct {
		name    string
		hasAuth bool
		groups  []string
		want    []string
	}{
		{"no key", false, nil, concat(quotationTools)},
		{"no key with allow-write", false, []string{"order", "lending"}, concat(quotationTools)},
		{"key read only", true, nil, concat(quotationTools, accountReadTools)},
		{"key allow-write (order)", true, []string{"order"}, concat(quotationTools, accountReadTools, w["order"])},
		{"key order,lending", true, []string{"order", "lending"}, concat(quotationTools, accountReadTools, w["order"], w["lending"])},
		{"key pocket only", true, []string{"pocket"}, concat(quotationTools, accountReadTools, w["pocket"])},
		{"key all groups", true, validWriteGroups, concat(quotationTools, accountReadTools, w["order"], w["lending"], w["pocket"], w["deposit"])},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cs := connectMCP(t, mcpOptions{hasAuth: tc.hasAuth, writeGroups: tc.groups, exec: (&fakeExec{}).run})
			got := sortedNames(listTools(t, cs))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("tools mismatch\n got: %v\nwant: %v", got, tc.want)
			}
			for _, banned := range []string{"upbit_withdraw_request", "upbit_withdraw_cancel", "upbit_watch_ticker", "upbit_update", "upbit_cache", "upbit_mcp", "upbit_tool-schema"} {
				for _, n := range got {
					if n == banned {
						t.Errorf("%s must never be exposed", banned)
					}
				}
			}
		})
	}
}

func TestMCPToolSchemasAndAnnotations(t *testing.T) {
	cs := connectMCP(t, mcpOptions{hasAuth: true, writeGroups: validWriteGroups, exec: (&fakeExec{}).run})
	tools := listTools(t, cs)

	for name, tool := range tools {
		schema, _ := tool.InputSchema.(map[string]any)
		if schema["type"] != "object" {
			t.Errorf("%s: input schema type = %v, want object", name, schema["type"])
		}
		props, _ := schema["properties"].(map[string]any)
		for _, hidden := range []string{"output", "json", "force", "test"} {
			if _, ok := props[hidden]; ok {
				t.Errorf("%s: parameter %q must be removed", name, hidden)
			}
		}
		_, hasToken := props["confirm_token"]
		isWrite := mcpPolicies[name].group != ""
		if hasToken != isWrite {
			t.Errorf("%s: confirm_token present=%v, want %v", name, hasToken, isWrite)
		}
		if tool.Annotations == nil || tool.Annotations.OpenWorldHint == nil || !*tool.Annotations.OpenWorldHint {
			t.Errorf("%s: openWorldHint must be true", name)
		}
		if tool.Annotations != nil && tool.Annotations.ReadOnlyHint == isWrite {
			t.Errorf("%s: readOnlyHint = %v, want %v", name, tool.Annotations.ReadOnlyHint, !isWrite)
		}
		if tool.OutputSchema != nil {
			if os, _ := tool.OutputSchema.(map[string]any); os["type"] != "object" {
				t.Errorf("%s: output schema must be an object schema, got %v", name, os["type"])
			}
		}
	}

	destructive := func(name string) bool {
		a := tools[name].Annotations
		return a != nil && a.DestructiveHint != nil && *a.DestructiveHint
	}
	for _, fund := range []string{"upbit_buy", "upbit_sell", "upbit_order_replace", "upbit_lending_borrow", "upbit_pocket_transfer_send"} {
		if !destructive(fund) {
			t.Errorf("%s: fund tool must have destructiveHint true", fund)
		}
	}
	for _, notFund := range []string{"upbit_order_cancel", "upbit_deposit_address_create", "upbit_ticker"} {
		if destructive(notFund) {
			t.Errorf("%s: destructiveHint must be false", notFund)
		}
	}

	props := tools["upbit_deposit_address"].InputSchema.(map[string]any)["properties"].(map[string]any)
	for _, p := range []string{"currency", "net-type"} {
		if _, ok := props[p]; !ok {
			t.Errorf("upbit_deposit_address: missing parameter %q", p)
		}
	}
}

func callText(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func TestMCPCallReadToolRunsExecutor(t *testing.T) {
	fe := &fakeExec{stdout: `[{"market":"KRW-BTC","trade_price":1}]`}
	cs := connectMCP(t, mcpOptions{exec: fe.run})

	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "upbit_ticker",
		Arguments: map[string]any{"market": []string{"KRW-BTC", "KRW-ETH"}},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected error result: %s", callText(res))
	}
	want := [][]string{{"ticker", "-o", "json", "--", "KRW-BTC", "KRW-ETH"}}
	if !reflect.DeepEqual(fe.calls, want) {
		t.Errorf("argv\n got: %q\nwant: %q", fe.calls, want)
	}
	if !strings.Contains(callText(res), `"trade_price":1`) {
		t.Errorf("stdout not returned: %s", callText(res))
	}
}

func TestMCPCallInvalidArgsSkipsExecutor(t *testing.T) {
	fe := &fakeExec{stdout: "[]"}
	cs := connectMCP(t, mcpOptions{exec: fe.run})
	cases := []map[string]any{
		{"market": "KRW-BTC"}, // 배열이어야 함
		{"force": true},       // 숨긴 파라미터
		{"bogus": "x"},
	}
	for _, args := range cases {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "upbit_ticker", Arguments: args})
		if err != nil {
			t.Fatalf("CallTool(%v): %v", args, err)
		}
		if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
			t.Errorf("%v: want [invalid] error, got %q", args, callText(res))
		}
	}
	if len(fe.calls) != 0 {
		t.Errorf("executor must not run on invalid input, got %q", fe.calls)
	}
}

// t-003 골격 계약의 t-004 판: 첫 호출은 미리보기만 돌려가고 실제 실행 argv 가
// 실행기에 절대 도달하지 않는다. 유효한 토큰 재호출에서만 --force 실행이 1회 도달한다.
func TestMCPCallWriteToolRequiresConfirmation(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var mu sync.Mutex
	var calls [][]string
	exec := func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, slices.Clone(argv))
		if strings.HasPrefix(strings.Join(argv, " "), "order list") {
			return []byte(`[{"uuid":"o-1","market":"KRW-BTC","side":"bid","price":1000,"remaining_volume":1,"state":"wait"}]`), nil, 0, nil
		}
		if argv[0] == "tick-size" {
			return []byte(`[{"market":"KRW-BTC","quote_currency":"KRW","tick_size":"1000"}]`), nil, 0, nil
		}
		return []byte(`{"ord_type":"limit","price":"1000","volume":"1"}`), nil, 0, nil
	}
	cs := connectMCP(t, mcpOptions{hasAuth: true, writeGroups: validWriteGroups, exec: exec, now: func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}})

	// 실제 실행 = --force 가 붙고 --test 가 없는 호출. 취소 대상 조회(order list)는 읽기다.
	realWrites := func() [][]string {
		mu.Lock()
		defer mu.Unlock()
		var real [][]string
		for _, argv := range calls {
			if slices.Contains(argv, "--force") && !slices.Contains(argv, "--test") {
				real = append(real, argv)
			}
		}
		return real
	}
	call := func(name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		before := len(realWrites())
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("CallTool(%s): %v", name, err)
		}
		if after := realWrites(); len(after) != before {
			t.Fatalf("%s: execution reached the executor without approval: %v", name, after[before:])
		}
		return res
	}
	buy := func(token string) map[string]any {
		args := map[string]any{"market": "KRW-BTC", "price": "now", "volume": "50%"}
		if token != "" {
			args[confirmTokenParam] = token
		}
		return args
	}

	// 1) 첫 호출은 미리보기. 실제 실행 argv 는 도달하지 않는다.
	preview := call("upbit_buy", buy(""))
	if preview.IsError || !strings.HasPrefix(callText(preview), "PREVIEW ") {
		t.Fatalf("expected preview, got %q", callText(preview))
	}
	token, _ := preview.StructuredContent.(map[string]any)["confirm_token"].(string)
	if token == "" {
		t.Fatal("preview issued no token")
	}

	// 2) 잘못된 토큰: 형식 오류, 미발급 토큰, 인자 변경. 모두 실행 없이 [invalid].
	// 서버가 발급한 적 없는 정형 128비트 토큰은 헥스 리터럴을 남기지 않게 실행 시점에 만든다.
	for _, args := range []map[string]any{
		buy("abc"),
		buy(hex.EncodeToString(make([]byte, 16))),
		func() map[string]any { a := buy(token); a["volume"] = "60%"; return a }(),
	} {
		res := call("upbit_buy", args)
		if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
			t.Fatalf("bad token accepted: %q", callText(res))
		}
	}

	// 3) 만료된 토큰은 실행 없이 거절된다.
	preview = call("upbit_buy", buy(""))
	expired, _ := preview.StructuredContent.(map[string]any)["confirm_token"].(string)
	mu.Lock()
	now = now.Add(6 * time.Minute)
	mu.Unlock()
	if res := call("upbit_buy", buy(expired)); !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
		t.Fatalf("expired token accepted: %q", callText(res))
	}
	mu.Lock()
	now = now.Add(-6 * time.Minute)
	mu.Unlock()

	// 4) 유효한 토큰 재호출에서만 --force 실행 argv 가 정확히 1회 도달한다.
	preview = call("upbit_buy", buy(""))
	valid, _ := preview.StructuredContent.(map[string]any)["confirm_token"].(string)
	before := len(realWrites())
	confirmed, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "upbit_buy", Arguments: buy(valid)})
	if err != nil {
		t.Fatalf("CallTool(upbit_buy): %v", err)
	}
	if confirmed.IsError {
		t.Fatalf("confirmed buy failed: %s", callText(confirmed))
	}
	real := realWrites()
	if len(real) != before+1 {
		t.Fatalf("confirmed call must execute exactly once, got %d", len(real)-before)
	}
	if !slices.Contains(real[len(real)-1], "--force") || slices.Contains(real[len(real)-1], "--test") {
		t.Fatalf("confirmed call must be a forced real execution: %v", real[len(real)-1])
	}
	// 키워드(now)와 퍼센트(50%)는 미리보기 값으로 고정되어 실행된다.
	if !slices.Contains(real[len(real)-1], "--price=1000") || !slices.Contains(real[len(real)-1], "--volume=1") {
		t.Fatalf("values not frozen to preview numbers: %v", real[len(real)-1])
	}

	// 5) 재사용 토큰은 실행 없이 거절된다.
	if res := call("upbit_buy", buy(valid)); !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
		t.Fatalf("reused token accepted: %q", callText(res))
	}

	// 6) 요약 미리보기 도구와 취소 대상 조회는 실행기를 늘리지 않는다.
	if res := call("upbit_lending_borrow", map[string]any{"currency": "BTC", "amount": "1"}); res.IsError || !strings.HasPrefix(callText(res), "PREVIEW ") {
		t.Fatalf("borrow preview: %q", callText(res))
	}
	if res := call("upbit_pocket_transfer_send", map[string]any{"to": "a", "currency": "KRW", "amount": "1"}); res.IsError || !strings.HasPrefix(callText(res), "PREVIEW ") {
		t.Fatalf("transfer preview: %q", callText(res))
	}
	if res := call("upbit_order_cancel", map[string]any{"all": true}); res.IsError || !strings.HasPrefix(callText(res), "PREVIEW ") {
		t.Fatalf("cancel preview: %q", callText(res))
	}
	mu.Lock()
	last := slices.Clone(calls[len(calls)-1])
	mu.Unlock()
	if strings.Join(last[:2], " ") != "order list" || slices.Contains(last, "--force") || slices.Contains(last, "--test") {
		t.Fatalf("cancel preview must be a read-only order list lookup: %v", last)
	}
	if res := call("upbit_order_cancel", map[string]any{"all": true, confirmTokenParam: "abc"}); !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
		t.Fatalf("cancel with malformed token accepted: %q", callText(res))
	}

	// 7) 예약 주문(watch) 첫 호출도 미리보기와 읽기 조회만 돌아간다. 감시가를 고정하기 전에
	// tick-size 로 호가 정렬을 확인하지만 이것도 읽기 조회다.
	res := call("upbit_buy", map[string]any{"market": "KRW-BTC", "price": "now", "volume": "50%", "watch": "49000000"})
	if res.IsError || !strings.HasPrefix(callText(res), "PREVIEW ") {
		t.Fatalf("reserved buy preview: %q", callText(res))
	}
	res = call("upbit_buy", map[string]any{"market": "KRW-BTC", "price": "now", "volume": "50%", "watch": "49000000", confirmTokenParam: "abc"})
	if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
		t.Fatalf("reserved buy with malformed token accepted: %q", callText(res))
	}
	mu.Lock()
	last = slices.Clone(calls[len(calls)-1])
	mu.Unlock()
	if last[0] != "tick-size" || slices.Contains(last, "--force") || slices.Contains(last, "--test") {
		t.Fatalf("reserved buy preview must end with a read-only tick-size lookup: %v", last)
	}

	if got := len(realWrites()); got != 1 {
		t.Fatalf("exactly one real execution expected across the session, got %d: %v", got, realWrites())
	}
}

func TestParseWriteGroups(t *testing.T) {
	cases := []struct {
		in      string
		want    []string
		wantErr string
	}{
		{"", nil, ""},
		{"  ", nil, ""},
		{"order", []string{"order"}, ""},
		{"order,lending", []string{"order", "lending"}, ""},
		{" pocket , deposit ", []string{"pocket", "deposit"}, ""},
		{"order,order", []string{"order"}, ""},
		{"bogus", nil, `unknown group "bogus"`},
		{"Order", nil, `unknown group "Order"`},
		{"withdraw", nil, "never exposed"},
		{"order,,lending", nil, "empty group name"},
		{"order,", nil, "empty group name"},
	}
	for _, tc := range cases {
		got, err := parseWriteGroups(tc.in)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("%q: err = %v, want containing %q", tc.in, err, tc.wantErr)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: got %v, %v; want %v", tc.in, got, err, tc.want)
		}
	}
}

func TestMCPCommandFlags(t *testing.T) {
	flag := mcpCmd.Flags().Lookup("allow-write")
	if flag == nil || flag.NoOptDefVal != "order" {
		t.Fatalf("--allow-write must default to order when given without a value")
	}
	if mcpCmd.GroupID != "util" {
		t.Errorf("mcp group = %q, want util", mcpCmd.GroupID)
	}
	reset := func() { flagAllowWrite = ""; flag.Changed = false }
	t.Cleanup(func() { reset(); rootCmd.SetArgs(nil) })

	cases := []struct {
		args []string
		want string
	}{
		{[]string{"mcp", "--allow-write=bogus"}, "valid: order, lending, pocket, deposit"},
		{[]string{"mcp", "order"}, "--allow-write=order,lending"},
		{[]string{"mcp", "--allow-write=withdraw"}, "never exposed"},
		{[]string{"mcp", "--bogus"}, "unknown flag: --bogus"},
	}
	for _, tc := range cases {
		reset()
		rootCmd.SetArgs(tc.args)
		err := rootCmd.Execute()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want containing %q", tc.args, err, tc.want)
		}
		// 사용법 오류는 종료 코드 4 (main 이 APIError.ExitCode 를 따른다), 서버 실행 실패는 1
		if apiErr, ok := api.AsAPIError(err); !ok || apiErr.ExitCode() != 4 {
			t.Errorf("%v: usage error must map to exit code 4, got %#v", tc.args, err)
		}
	}

	reset()
	if err := mcpCmd.Flags().Parse([]string{"--allow-write"}); err != nil {
		t.Fatal(err)
	}
	if flagAllowWrite != "order" {
		t.Errorf("--allow-write without value = %q, want order", flagAllowWrite)
	}
}

func TestToolSchemaOutputExcludesMCP(t *testing.T) {
	for _, s := range collectSchemas(rootCmd, "") {
		if s.Name == "upbit_mcp" {
			t.Fatal("tool-schema must not list the mcp command")
		}
		b, _ := json.Marshal(s)
		if strings.Contains(string(b), `"cmd"`) {
			t.Fatalf("%s: internal command reference leaked into JSON", s.Name)
		}
	}
}

// ── 바이너리 계층: 실제 빌드한 upbit 로 종료 코드, 로캘, tool-schema 출력을 확인 ──

var (
	upbitBinOnce sync.Once
	upbitBin     string
	upbitBinErr  error
)

// TestMain 바이너리 계층 테스트가 빌드한 임시 바이너리를 지운다
func TestMain(m *testing.M) {
	code := m.Run()
	if upbitBin != "" {
		os.RemoveAll(filepath.Dir(upbitBin))
	}
	os.Exit(code)
}

// buildUpbitBinary cmd/upbit 를 한 번만 빌드해 경로를 돌려준다 (네트워크 불필요)
func buildUpbitBinary(t *testing.T) string {
	t.Helper()
	upbitBinOnce.Do(func() {
		dir, err := os.MkdirTemp("", "upbit-mcp-test-")
		if err != nil {
			upbitBinErr = err
			return
		}
		upbitBin = filepath.Join(dir, "upbit")
		if runtime.GOOS == "windows" {
			upbitBin += ".exe"
		}
		goTool := filepath.Join(runtime.GOROOT(), "bin", "go")
		out, err := exec.Command(goTool, "build", "-o", upbitBin, "github.com/kyungw00k/upbit/cmd/upbit").CombinedOutput()
		if err != nil {
			upbitBinErr = fmt.Errorf("go build: %v\n%s", err, out)
		}
	})
	if upbitBinErr != nil {
		t.Fatal(upbitBinErr)
	}
	return upbitBin
}

// testEnv 키와 로캘 변수를 지운 현재 환경에 extra 를 더한다
func testEnv(extra []string) []string {
	var env []string
	for _, kv := range os.Environ() {
		switch strings.SplitN(kv, "=", 2)[0] {
		case "UPBIT_ACCESS_KEY", "UPBIT_SECRET_KEY", "LC_ALL", "LC_MESSAGES", "LANG":
			continue
		}
		env = append(env, kv)
	}
	return append(env, extra...)
}

// runUpbit 키와 로캘 변수를 지운 환경에 extraEnv 만 더해 실행한다
func runUpbit(t *testing.T, extraEnv []string, stdin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(buildUpbitBinary(t), args...)
	cmd.Env = testEnv(extraEnv)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exitErr *exec.ExitError
	switch {
	case errors.As(err, &exitErr):
		code = exitErr.ExitCode()
	case err != nil:
		t.Fatalf("run %v: %v", args, err)
	}
	return out.String(), errOut.String(), code
}

const (
	localeEN = "LC_ALL=C"
	localeKO = "LANG=ko_KR.UTF-8"
)

func TestMCPBinaryExitCodes(t *testing.T) {
	cases := []struct {
		name       string
		env        []string
		stdin      string
		args       []string
		wantCode   int
		wantStderr string
	}{
		{"stdin closed", []string{localeEN}, "", []string{"mcp"}, 0, ""},
		{"stdin closed ko", []string{localeKO}, "", []string{"mcp"}, 0, ""},
		{"help", []string{localeEN}, "", []string{"mcp", "--help"}, 0, ""},
		{"bad group starting with dash", []string{localeEN}, "", []string{"mcp", "--allow-write=-x"}, 4, `unknown group "-x"`},
		{"bad group ko", []string{localeKO}, "", []string{"mcp", "--allow-write=bogus"}, 4, `unknown group "bogus"`},
		{"withdraw group", []string{localeEN}, "", []string{"mcp", "--allow-write=withdraw"}, 4, "never exposed"},
		{"positional instead of =", []string{localeEN}, "", []string{"mcp", "order"}, 4, "--allow-write=order,lending"},
		{"unknown flag", []string{localeEN}, "", []string{"mcp", "--bogus"}, 4, "unknown flag: --bogus"},
		{"malformed protocol input", []string{localeEN}, "garbage\n", []string{"mcp"}, 1, "upbit mcp:"},
		{"malformed protocol input ko", []string{localeKO}, "garbage\n", []string{"mcp"}, 1, "upbit mcp:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := runUpbit(t, tc.env, tc.stdin, tc.args...)
			if code != tc.wantCode {
				t.Fatalf("exit code = %d, want %d (stderr: %s)", code, tc.wantCode, stderr)
			}
			if !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr = %q, want containing %q", stderr, tc.wantStderr)
			}
			if code != 0 && stdout != "" {
				t.Errorf("errors must not write to stdout, got %q", stdout)
			}
		})
	}
	if stdout, _, _ := runUpbit(t, []string{localeEN}, "", "mcp", "--help"); !strings.Contains(stdout, "--allow-write") || !strings.Contains(stdout, "Exit status") {
		t.Errorf("mcp --help must document --allow-write and exit status, got:\n%s", stdout)
	}
}

// mcpSessionInput initialize ➞ initialized ➞ tools/list 요청
var mcpSessionInput = []string{
	`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`,
	`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
	`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
}

// binaryToolsList 바이너리와 stdio 로 대화해 tools/list 원문 JSON, 도구 이름 목록, stderr 를 돌려준다.
// 서버는 stdin EOF 에서 처리 중인 요청을 버리므로 응답을 받은 뒤에 stdin 을 닫는다.
func binaryToolsList(t *testing.T, env []string, args ...string) (string, []string, string) {
	t.Helper()
	cmd := exec.Command(buildUpbitBinary(t), append([]string{"mcp"}, args...)...)
	cmd.Env = testEnv(env)
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()

	lines := bufio.NewScanner(stdoutPipe)
	lines.Buffer(nil, 4<<20)
	var listLine string
	for _, req := range mcpSessionInput {
		if _, err := io.WriteString(stdin, req+"\n"); err != nil {
			t.Fatalf("write %s: %v (stderr: %s)", req, err, errOut.String())
		}
		if !strings.Contains(req, `"id"`) {
			continue
		}
		if !lines.Scan() {
			t.Fatalf("no response to %s (stderr: %s)", req, errOut.String())
		}
		listLine = lines.Text()
	}
	stdin.Close()
	if rest, _ := io.ReadAll(stdoutPipe); len(bytes.TrimSpace(rest)) > 0 {
		t.Errorf("unexpected extra stdout: %q", rest)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("mcp %v: %v (stderr: %s)", args, err, errOut.String())
	}

	var msg struct {
		ID     int `json:"id"`
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(listLine), &msg); err != nil || msg.ID != 2 {
		t.Fatalf("stdout must carry the tools/list JSON-RPC response, got %q: %v", listLine, err)
	}
	names := make([]string, 0, len(msg.Result.Tools))
	for _, tool := range msg.Result.Tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	return listLine, names, errOut.String()
}

func containsHangul(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hangul, r) {
			return true
		}
	}
	return false
}

// 설계 9절 Q7: 도구 설명은 로캘과 무관하게 영어. 기존 CLI 의 로캘 동작은 그대로.
func TestMCPBinaryToolDescriptionsAreEnglish(t *testing.T) {
	keys := []string{"UPBIT_ACCESS_KEY=test-access", "UPBIT_SECRET_KEY=test-secret"}
	all := "--allow-write=order,lending,pocket,deposit"

	en, enNames, _ := binaryToolsList(t, append([]string{localeEN}, keys...), all)
	ko, _, _ := binaryToolsList(t, append([]string{localeKO}, keys...), all)
	if len(enNames) != len(mcpPolicies) {
		t.Fatalf("got %d tools, want all %d allowlisted tools", len(enNames), len(mcpPolicies))
	}
	if containsHangul(ko) {
		t.Errorf("tools/list under %s must be English, got Korean text", localeKO)
	}
	if en != ko {
		t.Errorf("tools/list must not depend on locale\nC:  %.300s\nko: %.300s", en, ko)
	}
	if !strings.Contains(ko, `"description":"View current price"`) {
		t.Errorf("upbit_ticker description must be the English one")
	}

	// 대조군: CLI 자체는 여전히 로캘을 따른다
	cliKO, _, _ := runUpbit(t, []string{localeKO}, "", "tool-schema")
	if !containsHangul(cliKO) {
		t.Error("tool-schema under ko locale must stay Korean (existing CLI behavior)")
	}
}

// 키 판정은 실제 환경변수로 한다 (9절 Q3: 두 키가 모두 있어야 인증·쓰기 도구 등록)
func TestMCPBinaryToolsByEnvKeys(t *testing.T) {
	cases := []struct {
		name        string
		env         []string
		want        []string
		wantWarning bool
	}{
		{"no keys", nil, quotationTools, true},
		{"access key only", []string{"UPBIT_ACCESS_KEY=test-access"}, quotationTools, true},
		{"secret key only", []string{"UPBIT_SECRET_KEY=test-secret"}, quotationTools, true},
		{"both keys", []string{"UPBIT_ACCESS_KEY=test-access", "UPBIT_SECRET_KEY=test-secret"},
			concat(quotationTools, accountReadTools, writeToolsByGroup["order"]), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, names, stderr := binaryToolsList(t, append([]string{localeEN}, tc.env...), "--allow-write")
			if !reflect.DeepEqual(names, tc.want) {
				t.Errorf("tools = %v\nwant %v", names, tc.want)
			}
			if got := strings.Contains(stderr, "--allow-write ignored"); got != tc.wantWarning {
				t.Errorf("warning on stderr = %v, want %v (stderr: %q)", got, tc.wantWarning, stderr)
			}
		})
	}
}

// tool-schema 출력은 MCP 추가 전(81805b7) 바이너리의 출력과 바이트 단위로 같아야 한다.
// 명령을 일부러 바꿨다면 새 출력의 sha256 으로 값을 갱신한다.
func TestToolSchemaOutputMatchesBaseline(t *testing.T) {
	baseline := map[string]string{
		localeEN: "4fd27797c69332e6cd1ec5982b7cd7bf4d711f0c220d6f40eb608a7908ea5bb2",
		localeKO: "99c6dacd363cd45618863279252cd125200879d9187608b0cf39848f69f211b2",
	}
	for env, want := range baseline {
		stdout, stderr, code := runUpbit(t, []string{env}, "", "tool-schema")
		if code != 0 {
			t.Fatalf("%s: tool-schema exit %d: %s", env, code, stderr)
		}
		sum := sha256.Sum256([]byte(stdout))
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("%s: tool-schema output changed: sha256 %s, want %s", env, got, want)
		}
	}
}
