package cli

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kyungw00k/upbit/api/quotation"
	"github.com/kyungw00k/upbit/types"
)

func confirmationTool(t *testing.T, name string) *mcpTool {
	t.Helper()
	tools, err := buildMCPTools(true, []string{"order", "pocket", "lending", "deposit"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools {
		if tool.tool.Name == name {
			return tool
		}
	}
	t.Fatalf("missing %s", name)
	return nil
}
func TestMCPConfirmationLifecycle(t *testing.T) {
	// upbit_buy 로 검증한다: 같은 인자가 upbit_sell 에도 유효해야 도구 바인딩
	// (같은 인자, 다른 도구) 검사가 인자 해시 검사와 따로 판별된다.
	for _, scenario := range []string{"normal", "changed", "expired", "reused", "failure consumes", "different tool", "malformed", "just before expiry"} {
		t.Run(scenario, func(t *testing.T) {
			now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			realCalls := 0 // --test 미리보기를 제외한 실제 실행 횟수
			r := &mcpRunner{now: func() time.Time { return now }, exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				if !slices.Contains(argv, "--force") {
					t.Error("execution missing force")
				}
				if !slices.Contains(argv, "--test") {
					realCalls++
					if scenario == "failure consumes" {
						return nil, nil, -1, errors.New("fake failure")
					}
				}
				return []byte(`{"ord_type":"limit","price":"1000","volume":"1"}`), nil, 0, nil
			}}
			tool := confirmationTool(t, "upbit_buy")
			args := map[string]any{"market": "KRW-BTC", "price": "1000", "volume": "1"}
			call := func() *structResult {
				raw, _ := json.Marshal(args)
				res := r.call(context.Background(), tool, raw)
				return &structResult{res.IsError, res.StructuredContent, callText(res)}
			}
			preview := call()
			if preview.bad || realCalls != 0 {
				t.Fatalf("preview executed write: %+v calls=%d", preview, realCalls)
			}
			token := preview.data.(map[string]any)["confirm_token"].(string)
			args[confirmTokenParam] = token
			switch scenario {
			case "changed":
				args["price"] = "2000"
			case "expired":
				now = now.Add(5 * time.Minute)
			case "just before expiry":
				now = now.Add(5*time.Minute - time.Nanosecond)
			case "different tool":
				tool = confirmationTool(t, "upbit_sell")
			case "malformed":
				args[confirmTokenParam] = "bad"
			}
			result := call()
			valid := scenario == "normal" || scenario == "reused" || scenario == "failure consumes" || scenario == "just before expiry"
			wantCalls := 0
			if valid {
				wantCalls = 1
			}
			if realCalls != wantCalls {
				t.Fatalf("realCalls=%d want %d", realCalls, wantCalls)
			}
			if result.bad != (!valid || scenario == "failure consumes") {
				t.Fatalf("unexpected result %+v", result)
			}
			if scenario == "reused" || scenario == "failure consumes" || scenario == "changed" {
				again := call()
				if !again.bad || realCalls != wantCalls {
					t.Fatal("used token accepted")
				}
			}
		})
	}
}

type structResult struct {
	bad  bool
	data any
	text string
}

func TestMCPConfirmationTestPreviewFreezesValues(t *testing.T) {
	// 실제 CLI 의 --test 출력은 types.Float64 재직렬화로 금액·수량이 JSON 숫자가 되고,
	// 작은 수량은 지수 표기로 직렬화된다. 키워드·퍼센트 주문도 이 형태로 와야 값이 고정된다.
	cases := []struct {
		name       string
		stdout     string
		wantPrice  string
		wantVolume string
	}{
		{"real numeric shape", `{"market":"KRW-BTC","uuid":"","side":"bid","ord_type":"limit","price":50000000,"state":"wait","created_at":"2026-12-21T00:00:00+09:00","volume":0.001,"remaining_volume":0.001,"executed_volume":0,"reserved_fee":24.99,"remaining_fee":24.99,"paid_fee":0,"locked":0,"prevented_locked":0,"trades_count":0,"trades":null}`, "--price=50000000", "--volume=0.001"},
		{"exponent form volume", `{"ord_type":"limit","price":1320,"volume":1.2e-07}`, "--price=1320", "--volume=0.00000012"},
		{"string shape", `{"ord_type":"limit","price":"50000000","volume":"0.001"}`, "--price=50000000", "--volume=0.001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tool := confirmationTool(t, "upbit_buy")
			var calls [][]string
			r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				calls = append(calls, slices.Clone(argv))
				return []byte(tc.stdout), []byte("resolved price"), 0, nil
			}}
			raw := json.RawMessage(`{"market":"KRW-BTC","price":"now","volume":"50%"}`)
			preview := r.call(context.Background(), tool, raw)
			if preview.IsError || len(calls) != 1 || !slices.Contains(calls[0], "--test") || !slices.Contains(calls[0], "--force") {
				t.Fatalf("unsafe test preview: %s %v", callText(preview), calls)
			}
			if !strings.Contains(callText(preview), "resolved price") {
				t.Fatal("missing resolution evidence")
			}
			args, _ := decodeMCPArgs(raw)
			args[confirmTokenParam] = preview.StructuredContent.(map[string]any)["confirm_token"]
			confirmed, _ := json.Marshal(args)
			result := r.call(context.Background(), tool, confirmed)
			if result.IsError || len(calls) != 2 {
				t.Fatal(callText(result))
			}
			argv := calls[1]
			if !slices.Contains(argv, tc.wantPrice) || !slices.Contains(argv, tc.wantVolume) || slices.Contains(argv, "--test") || !slices.Contains(argv, "--force") {
				t.Fatalf("values not fixed: %v", argv)
			}
			if slices.Index(argv, "--force") > slices.Index(argv, "--") {
				t.Fatal("force is positional")
			}
		})
	}
}
func TestMCPConfirmationPreviewFailure(t *testing.T) {
	for _, out := range []string{"", `{}`, `{"ord_type":"limit"}`} {
		t.Run(out, func(t *testing.T) {
			r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) { return []byte(out), nil, 0, nil }}
			result := r.call(context.Background(), confirmationTool(t, "upbit_sell"), json.RawMessage(`{"market":"KRW-BTC","volume":"1"}`))
			if !result.IsError || len(r.confirmations) != 0 {
				t.Fatal("bad preview issued token")
			}
		})
	}
}

func TestMCPConfirmationPreviewKinds(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		calls     int
		test      bool
	}{
		{"upbit_lending_borrow", `{"currency":"BTC","amount":"1","collateral":["KRW:1000"]}`, 1, true},
		{"upbit_lending_borrow", `{"currency":"BTC","amount":"1"}`, 0, false},
		{"upbit_order_cancel", `{"uuid":"order-1"}`, 1, false},
		{"upbit_pocket_transfer_send", `{"to":"pocket","currency":"KRW","amount":"1"}`, 0, false},
	} {
		t.Run(tc.name+tc.raw, func(t *testing.T) {
			var calls [][]string
			r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				calls = append(calls, slices.Clone(argv))
				if tc.name == "upbit_order_cancel" {
					return []byte(`[{"uuid":"order-1","market":"KRW-BTC","side":"bid","price":1000,"remaining_volume":2,"state":"wait"}]`), nil, 0, nil
				}
				return []byte(`{"ok":true}`), nil, 0, nil
			}}
			res := r.call(context.Background(), confirmationTool(t, tc.name), json.RawMessage(tc.raw))
			if res.IsError || len(calls) != tc.calls {
				t.Fatalf("preview=%s calls=%v", callText(res), calls)
			}
			if tc.calls > 0 {
				if tc.test != slices.Contains(calls[0], "--test") {
					t.Fatalf("wrong preview mode: %v", calls)
				}
				if !tc.test && strings.Join(calls[0][:2], " ") != "order list" {
					t.Fatal("cancel preview must only read")
				}
			}
			if tc.name == "upbit_order_cancel" && !strings.Contains(callText(res), "Cancellation target: KRW-BTC bid") {
				t.Fatalf("cancel preview must show the target order: %s", callText(res))
			}
		})
	}
}

func TestMCPConfirmationRejectsInvalidInput(t *testing.T) {
	for _, raw := range []string{`{}`, `{"uuid":"x","force":true}`, `{"uuid":"x","test":true}`, `{"uuid":"x","confirm_token":null}`, `{"uuid":"x","confirm_token":""}`} {
		r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
			t.Fatal("invalid input executed")
			return nil, nil, 0, nil
		}}
		res := r.call(context.Background(), confirmationTool(t, "upbit_order_replace"), json.RawMessage(raw))
		if !res.IsError {
			t.Fatalf("accepted %s", raw)
		}
	}
}

// 감아 반려 회귀: 실제 CLI 의 --test 출력은 types.Order 직렬화라 watch_price 가 오지
// 않는다(예약 매수·매도 모두). 예약 주문도 정상 미리보기되어야 하고 승인 문구에 보인
// 감시가가 그대로 확인 실행 argv 에 고정되어야 한다 (docs/mcp-design.md:149,183-185).
// CLI 가 감시가를 호가 보정으로 바꾸면 승인값 ≠ 실행값이므로 정렬된 값만 고정한다.
func TestMCPConfirmationFreezeReservedOrders(t *testing.T) {
	marshalOrFatal := func(v any) []byte {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// 실제 응답 타입을 직렬화한 가짜 실행기: 주문은 types.Order, 호가 단위는 quotation.TickSizeInfo.
	reservedOrder := func(side string) []byte {
		return marshalOrFatal(types.Order{
			Market: "KRW-BTC", UUID: "reserved-1", Side: side, OrdType: "limit",
			Price: 49500000, State: "watch", CreatedAt: "2026-12-21T09:00:00+09:00",
			Volume: 0.001, RemainingVolume: 0.001, ExecutedVolume: 0,
			ReservedFee: 68.805, RemainingFee: 68.805, TradesCount: 0,
		})
	}
	ticks := marshalOrFatal([]quotation.TickSizeInfo{{Market: "KRW-BTC", QuoteCurrency: "KRW", TickSize: "1000"}})
	realWrites := func(calls [][]string) [][]string {
		var real [][]string
		for _, argv := range calls {
			if slices.Contains(argv, "--force") && !slices.Contains(argv, "--test") {
				real = append(real, argv)
			}
		}
		return real
	}
	for _, tc := range []struct{ tool, side string }{
		{"upbit_buy", "bid"},
		{"upbit_sell", "ask"},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			order := reservedOrder(tc.side)
			var calls [][]string
			r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				calls = append(calls, slices.Clone(argv))
				if argv[0] == "tick-size" {
					return ticks, nil, 0, nil
				}
				return order, nil, 0, nil
			}}
			tool := confirmationTool(t, tc.tool)
			raw := json.RawMessage(`{"market":"KRW-BTC","price":"now","volume":"50%","watch":"49000000"}`)
			preview := r.call(context.Background(), tool, raw)
			if preview.IsError || len(realWrites(calls)) != 0 {
				t.Fatalf("reserved preview rejected: %s", callText(preview))
			}
			for _, want := range []string{
				strings.ToUpper(strings.TrimPrefix(tc.tool, "upbit_")) + " KRW-BTC limit",
				"price 49,500,000", "volume 0.001", "watch 49,000,000", "reserved order fee rate 0.139%",
			} {
				if !strings.Contains(callText(preview), want) {
					t.Errorf("missing %q in %s", want, callText(preview))
				}
			}
			token, _ := preview.StructuredContent.(map[string]any)["confirm_token"].(string)
			if token == "" {
				t.Fatal("reserved preview issued no token")
			}
			// 미리보기 아이는 키워드·퍼센트·감시가 입력값 그대로 --test 로 검증만 한다.
			previewArgv := calls[0]
			for _, want := range []string{"--test", "--force", "--price=now", "--volume=50%", "--watch=49000000"} {
				if !slices.Contains(previewArgv, want) {
					t.Fatalf("preview must run the raw input in test mode: %v", previewArgv)
				}
			}
			// 감시가 고정 전의 호가 단위 확인은 읽기 조회다.
			if len(calls) != 2 || calls[1][0] != "tick-size" ||
				slices.Contains(calls[1], "--force") || slices.Contains(calls[1], "--test") {
				t.Fatalf("tick alignment must be a read-only lookup: %v", calls)
			}
			args, _ := decodeMCPArgs(raw)
			args[confirmTokenParam] = token
			confirmed, err := json.Marshal(args)
			if err != nil {
				t.Fatal(err)
			}
			result := r.call(context.Background(), tool, confirmed)
			if result.IsError || len(realWrites(calls)) != 1 {
				t.Fatalf("confirmed reserved order failed: %s", callText(result))
			}
			// 승인 문구에 보인 값이 그대로 고정된다: price=now → 49,500,000,
			// volume=50% → 0.001, watch → 49,000,000. 키워드·퍼센트 입력은 남지 않는다.
			argv := realWrites(calls)[0]
			if !slices.Contains(argv, "--force") || slices.Contains(argv, "--test") {
				t.Fatalf("confirmed call must be a forced real execution: %v", argv)
			}
			for _, want := range []string{"--price=49500000", "--volume=0.001", "--watch=49000000"} {
				if !slices.Contains(argv, want) {
					t.Fatalf("missing frozen %q in %v", want, argv)
				}
			}
			if slices.Contains(argv, "--price=now") || slices.Contains(argv, "--volume=50%") {
				t.Fatalf("keyword/percent inputs leaked into execution: %v", argv)
			}
		})
	}

	// CLI 가 감시가를 호가 보정으로 바꾸는 값은 승인값 ≠ 실행값이 되므로 토큰 없이 거절한다.
	t.Run("unaligned watch price is rejected", func(t *testing.T) {
		var calls [][]string
		r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
			calls = append(calls, slices.Clone(argv))
			if argv[0] == "tick-size" {
				return ticks, nil, 0, nil
			}
			return reservedOrder("bid"), nil, 0, nil
		}}
		res := r.call(context.Background(), confirmationTool(t, "upbit_buy"), json.RawMessage(`{"market":"KRW-BTC","price":"now","volume":"50%","watch":"49000001"}`))
		if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
			t.Fatalf("unaligned watch accepted: %s", callText(res))
		}
		// 거절 문구가 감시가와 호가 단위를 알려 준다 (tests/failure-readable).
		for _, want := range []string{"49000001", "KRW-BTC", "1000"} {
			if !strings.Contains(callText(res), want) {
				t.Errorf("rejection must mention %q: %s", want, callText(res))
			}
		}
		if len(r.confirmations) != 0 || len(realWrites(calls)) != 0 {
			t.Fatalf("unaligned watch issued a token or executed: %v", calls)
		}
	})

	// 호가 단위를 확인할 수 없으면(조회 실패·응답 불완전) 토큰 없이 거절한다.
	t.Run("unverifiable tick size is rejected", func(t *testing.T) {
		for name, stdout := range map[string]string{
			"garbage stdout":    "garbage",
			"object not array":  `{"market":"KRW-BTC"}`,
			"other market":      `[{"market":"KRW-ETH","tick_size":"1"}]`,
			"missing tick_size": `[{"market":"KRW-BTC"}]`,
			"garbage tick_size": `[{"market":"KRW-BTC","tick_size":"nope"}]`,
			"zero tick_size":    `[{"market":"KRW-BTC","tick_size":"0"}]`,
			"number entry":      `[1000]`,
			"null stdout":       `null`,
		} {
			r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				if argv[0] == "tick-size" {
					return []byte(stdout), nil, 0, nil
				}
				return reservedOrder("bid"), nil, 0, nil
			}}
			res := r.call(context.Background(), confirmationTool(t, "upbit_buy"), json.RawMessage(`{"market":"KRW-BTC","price":"now","volume":"50%","watch":"49000000"}`))
			if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
				t.Errorf("%s: unverifiable watch accepted: %s", name, callText(res))
			}
			if len(r.confirmations) != 0 {
				t.Errorf("%s: token issued", name)
			}
		}
		for _, failure := range []struct {
			name   string
			stderr string
			code   int
			err    error
		}{
			{"tick-size nonzero exit", "rate limited", 4, nil},
			{"tick-size run error", "boom", 0, errors.New("fake failure")},
		} {
			r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				if argv[0] == "tick-size" {
					return nil, []byte(failure.stderr), failure.code, failure.err
				}
				return reservedOrder("bid"), nil, 0, nil
			}}
			res := r.call(context.Background(), confirmationTool(t, "upbit_buy"), json.RawMessage(`{"market":"KRW-BTC","price":"now","volume":"50%","watch":"49000000"}`))
			if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
				t.Errorf("%s: unverifiable watch accepted: %s", failure.name, callText(res))
			}
			if len(r.confirmations) != 0 {
				t.Errorf("%s: token issued", failure.name)
			}
		}
	})

	// 감시가 입력 자체가 십진수 양수가 아니면 실제 CLI 도 그 값을 쓸 수 없다.
	t.Run("nondecimal watch price is rejected", func(t *testing.T) {
		for _, watch := range []string{"garbage", "0", "-1", "1e5", "50%", "1/2"} {
			raw, err := json.Marshal(map[string]any{"market": "KRW-BTC", "price": "now", "volume": "50%", "watch": watch})
			if err != nil {
				t.Fatal(err)
			}
			r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				if argv[0] == "tick-size" {
					t.Fatal("nondecimal watch must be rejected before the tick-size lookup")
				}
				return reservedOrder("bid"), nil, 0, nil
			}}
			res := r.call(context.Background(), confirmationTool(t, "upbit_buy"), raw)
			if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
				t.Errorf("watch %q accepted", watch)
			}
			if len(r.confirmations) != 0 {
				t.Errorf("watch %q issued a token", watch)
			}
		}
	})

	// 고정이 호출자가 넘긴 인자를 바꾸지 않는다 (code/input-ownership).
	t.Run("caller arguments are not mutated", func(t *testing.T) {
		order := map[string]any{"ord_type": "limit", "price": float64(49500000), "volume": float64(0.001)}
		input := map[string]any{"market": "KRW-BTC", "price": "now", "volume": "50%", "watch": "49000000"}
		r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
			return ticks, nil, 0, nil
		}}
		argv, err := r.mcpFreezeOrder(context.Background(), confirmationTool(t, "upbit_buy"), input, order)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(argv, "--watch=49000000") || !slices.Contains(argv, "--price=49500000") {
			t.Fatalf("input watch price not frozen: %v", argv)
		}
		if input["watch"] != "49000000" || input["price"] != "now" {
			t.Fatal("caller arguments mutated")
		}
	})
}

func TestMCPConfirmationEmptyCancellationPreview(t *testing.T) {
	r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
		return nil, nil, 0, nil
	}}
	result := r.call(context.Background(), confirmationTool(t, "upbit_order_cancel"), json.RawMessage(`{"all":true}`))
	if !result.IsError || len(r.confirmations) != 0 {
		t.Fatalf("empty cancellation preview issued token: %s", callText(result))
	}
}

func TestMCPConfirmationServerRoundTrip(t *testing.T) {
	var calls [][]string
	cs := connectMCP(t, mcpOptions{hasAuth: true, writeGroups: []string{"pocket"}, exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
		calls = append(calls, slices.Clone(argv))
		return []byte(`{"ok":true}`), nil, 0, nil
	}})
	args := map[string]any{"to": "destination", "currency": "KRW", "amount": "1"}
	params := &mcp.CallToolParams{Name: "upbit_pocket_transfer_send", Arguments: args}
	preview, err := cs.CallTool(context.Background(), params)
	if err != nil || preview.IsError || len(calls) != 0 {
		t.Fatalf("preview executed transfer: result=%v err=%v calls=%v", preview, err, calls)
	}
	args[confirmTokenParam] = preview.StructuredContent.(map[string]any)["confirm_token"]
	result, err := cs.CallTool(context.Background(), params)
	if err != nil || result.IsError || len(calls) != 1 || !slices.Contains(calls[0], "--force") {
		t.Fatalf("confirmed transfer: result=%v err=%v calls=%v", result, err, calls)
	}
	result, err = cs.CallTool(context.Background(), params)
	if err != nil || !result.IsError || len(calls) != 1 {
		t.Fatalf("reused transfer: result=%v err=%v calls=%v", result, err, calls)
	}
}

func TestMCPConfirmationDecimalAmounts(t *testing.T) {
	tool := confirmationTool(t, "upbit_buy")
	// 십진수 검사는 자식 프로세스를 더 돌리지 않는다(감시가가 없으면 tick-size 조회도 없다).
	r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
		t.Fatal("decimal check must not run a subprocess")
		return nil, nil, 0, nil
	}}
	for _, price := range []string{"1/2", "+1000", "1e3", ".5", "1.", "0", "-1"} {
		data := map[string]any{"ord_type": "limit", "price": price, "volume": "1"}
		_, err := r.mcpFreezeOrder(context.Background(), tool, map[string]any{"market": "KRW-BTC"}, data)
		if err == nil {
			t.Errorf("accepted nonpositive or nondecimal price %q", price)
		}
	}
}

func TestMCPConfirmationReadableOrderPreview(t *testing.T) {
	// 실제 CLI 의 --test 출력(types.Order 직렬화, watch_price 없음)과 tick-size
	// 조회(quotation.TickSizeInfo)로 사람이 읽는 요약이 만들어져야 한다.
	order, err := json.Marshal(types.Order{
		Market: "KRW-BTC", UUID: "u1", Side: "bid", OrdType: "limit",
		Price: 50000000, State: "watch", Volume: 0.0009995,
		RemainingVolume: 0.0009995, ReservedFee: 24.99, TradesCount: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	ticks, err := json.Marshal([]quotation.TickSizeInfo{{Market: "KRW-BTC", QuoteCurrency: "KRW", TickSize: "1000"}})
	if err != nil {
		t.Fatal(err)
	}
	r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
		if argv[0] == "tick-size" {
			return ticks, nil, 0, nil
		}
		return order, nil, 0, nil
	}}
	result := r.call(context.Background(), confirmationTool(t, "upbit_buy"), json.RawMessage(`{"market":"KRW-BTC","price":"now","volume":"50%","watch":"49000000"}`))
	if result.IsError {
		t.Fatal(callText(result))
	}
	for _, want := range []string{"BUY KRW-BTC limit", "price 50,000,000", "volume 0.0009995", "watch 49,000,000", "reserved_fee 24.99", "reserved order fee rate 0.139%"} {
		if !strings.Contains(callText(result), want) {
			t.Errorf("missing %q in %s", want, callText(result))
		}
	}
}

func TestMCPConfirmationTokenBoundToServer(t *testing.T) {
	tool := confirmationTool(t, "upbit_order_replace")
	makeRunner := func() *mcpRunner {
		return &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
			t.Fatal("token from previous server executed")
			return nil, nil, 0, nil
		}}
	}
	first := makeRunner()
	preview := first.call(context.Background(), tool, json.RawMessage(`{"uuid":"order-1","price":"1000"}`))
	args := map[string]any{"uuid": "order-1", "price": "1000", confirmTokenParam: preview.StructuredContent.(map[string]any)[confirmTokenParam]}
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	result := makeRunner().call(context.Background(), tool, raw)
	if !result.IsError {
		t.Fatal("new server accepted previous server token")
	}
}

func TestMCPConfirmationConcurrentUse(t *testing.T) {
	tool := confirmationTool(t, "upbit_order_replace")
	var calls atomic.Int32
	r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
		calls.Add(1)
		return []byte(`{"ok":true}`), nil, 0, nil
	}}
	preview := r.call(context.Background(), tool, json.RawMessage(`{"uuid":"one","price":"1000"}`))
	if preview.IsError {
		t.Fatal(callText(preview))
	}
	raw, err := json.Marshal(map[string]any{"uuid": "one", "price": "1000", confirmTokenParam: preview.StructuredContent.(map[string]any)[confirmTokenParam]})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var successes atomic.Int32
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !r.call(context.Background(), tool, raw).IsError {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 || successes.Load() != 1 {
		t.Fatalf("single use violated: calls=%d successes=%d", calls.Load(), successes.Load())
	}
}

func TestMCPConfirmationUnknownToken(t *testing.T) {
	r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
		t.Fatal("unknown token executed")
		return nil, nil, 0, nil
	}}
	// 서버가 발급한 적 없는 정형 128비트 토큰. 헥스 리터럴을 소스에 남기면
	// 비밀값 스캐너가 걸리므로 실행 시점에 만든다.
	raw, err := json.Marshal(map[string]any{"uuid": "one", confirmTokenParam: hex.EncodeToString(make([]byte, 16))})
	if err != nil {
		t.Fatal(err)
	}
	res := r.call(context.Background(), confirmationTool(t, "upbit_order_replace"), raw)
	if !res.IsError {
		t.Fatal("unknown token accepted")
	}
}

func TestMCPConfirmationCancellationCount(t *testing.T) {
	// 조회 응답의 각 항목은 확인 문구에 필요한 정보를 갖춘 형태여야 한다.
	r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
		return []byte(`[{"uuid":"one","market":"KRW-BTC","side":"bid","price":1000,"remaining_volume":1,"state":"wait"},` +
			`{"uuid":"two","market":"KRW-ETH","side":"ask","price":2000,"remaining_volume":2,"state":"wait"}]`), nil, 0, nil
	}}
	res := r.call(context.Background(), confirmationTool(t, "upbit_order_cancel"), json.RawMessage(`{"all":true}`))
	if res.IsError || !strings.Contains(callText(res), "2 returned; list may be paginated") {
		t.Fatalf("missing target count: %s", callText(res))
	}
}

// 감사 반려 회귀: uuid 단건 취소는 해당 주문만 대상으로 표시하고, 조회가 대상을
// 확인해 주지 못하면 토큰을 발급하지 않는다 (docs/mcp-design.md 5절 2항).
func TestMCPConfirmationCancelPreviewTargets(t *testing.T) {
	orders := `[{"uuid":"a1","market":"KRW-BTC","side":"bid","price":50000000,"remaining_volume":0.001,"state":"wait"},` +
		`{"uuid":"b2","market":"KRW-ETH","side":"ask","price":2000000,"remaining_volume":3,"state":"wait"}]`

	t.Run("single uuid shows only that order", func(t *testing.T) {
		var calls [][]string
		r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
			calls = append(calls, slices.Clone(argv))
			return []byte(orders), nil, 0, nil
		}}
		tool := confirmationTool(t, "upbit_order_cancel")
		raw := json.RawMessage(`{"uuid":"b2"}`)
		res := r.call(context.Background(), tool, raw)
		if res.IsError {
			t.Fatal(callText(res))
		}
		text := callText(res)
		for _, want := range []string{"Cancellation target: KRW-ETH ask", "price 2,000,000", "remaining volume 3", "state wait", "uuid b2"} {
			if !strings.Contains(text, want) {
				t.Errorf("missing %q in %s", want, text)
			}
		}
		// 조회된 다른 주문은 취소 대상이 아니다.
		if strings.Contains(text, "a1") || strings.Contains(text, "KRW-BTC") {
			t.Fatalf("other orders shown as targets: %s", text)
		}
		if strings.Join(calls[0][:2], " ") != "order list" || slices.Contains(calls[0], "--force") || slices.Contains(calls[0], "--test") {
			t.Fatalf("cancel preview must be a read-only lookup: %v", calls[0])
		}
		args, _ := decodeMCPArgs(raw)
		args[confirmTokenParam] = res.StructuredContent.(map[string]any)["confirm_token"]
		confirmed, _ := json.Marshal(args)
		out := r.call(context.Background(), tool, confirmed)
		if out.IsError || len(calls) != 2 {
			t.Fatal(callText(out))
		}
		if !slices.Contains(calls[1], "--force") || !slices.Contains(calls[1], "b2") || slices.Contains(calls[1], "--test") || slices.Contains(calls[1], "--all=true") {
			t.Fatalf("confirmed cancel must run exactly the target: %v", calls[1])
		}
	})

	// 감사 반려 회귀: uuid 와 all 을 함께 받으면 실제 CLI 는 all 을 우선해 전체 주문을
	// 취소한다(order_cancel.go). 미리보기가 단건만 보여 줄 수 있으므로 조회보다 먼저 거절한다.
	t.Run("uuid and all together are rejected before lookup", func(t *testing.T) {
		r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
			t.Fatal("ambiguous target must be rejected before any subprocess run")
			return nil, nil, 0, nil
		}}
		res := r.call(context.Background(), confirmationTool(t, "upbit_order_cancel"), json.RawMessage(`{"uuid":"b2","all":true}`))
		if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") || len(r.confirmations) != 0 {
			t.Fatalf("uuid+all must be rejected without a token: %s", callText(res))
		}
	})

	// 기본 조회는 한 페이지라 대상 uuid 가 응답에 없을 수 있다. 그럴 땐 토큰 없이 거절.
	for name, tc := range map[string]struct {
		stdout string
		raw    string
	}{
		"other uuids only": {`[{"uuid":"zzz","market":"KRW-BTC"}]`, `{"uuid":"b2"}`},
		"empty list":       {`[]`, `{"uuid":"b2"}`},
		"object not array": {`{"ok":true}`, `{"uuid":"b2"}`},
		"garbage stdout":   {`garbage`, `{"uuid":"b2"}`},
		"garbage all":      {`not executed: cancelled`, `{"all":true}`},
		// JSON null 은 Go slice 역직렬화에서 오류가 아니라 구별해 거절한다.
		"null stdout all": {`null`, `{"all":true}`},
		// 대상 필수 정보가 빠진 조회 응답에는 토큰을 발급하지 않는다.
		"incomplete target":      {`[{"uuid":"b2"}]`, `{"uuid":"b2"}`},
		"incomplete entry all":   {`[{"uuid":"one"}]`, `{"all":true}`},
		"null volume target":     {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","remaining_volume":null}]`, `{"uuid":"b2"}`},
		"garbage volume target":  {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","remaining_volume":"garbage"}]`, `{"uuid":"b2"}`},
		"space volume target":    {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","remaining_volume":" 1"}]`, `{"uuid":"b2"}`},
		"negative volume target": {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","remaining_volume":"-1"}]`, `{"uuid":"b2"}`},
		"exponent volume target": {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","remaining_volume":"1e3"}]`, `{"uuid":"b2"}`},
		"garbage volume all":     {`[{"uuid":"one","market":"KRW-BTC","side":"bid","state":"wait","remaining_volume":"garbage"}]`, `{"all":true}`},
		"negative number all":    {`[{"uuid":"one","market":"KRW-BTC","side":"bid","state":"wait","remaining_volume":-1}]`, `{"all":true}`},
		"entry not object all":   {`["one"]`, `{"all":true}`},
		"number not array all":   {`5`, `{"all":true}`},
		"no open orders":         {`[]`, `{"all":true}`},
		// 감사 반려 회귀: 지정가 취소 대상의 가격이 누락·null·객체·숫자 아님·0 이하이면 거절.
		"missing price limit target":   {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1}]`, `{"uuid":"b2"}`},
		"null price limit target":      {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":null}]`, `{"uuid":"b2"}`},
		"object price limit target":    {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":{"v":1}}]`, `{"uuid":"b2"}`},
		"garbage price limit target":   {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":"garbage"}]`, `{"uuid":"b2"}`},
		"negative price limit target":  {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":-1000}]`, `{"uuid":"b2"}`},
		"zero price limit target":      {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":"0.0"}]`, `{"uuid":"b2"}`},
		"missing price no type target": {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","remaining_volume":1}]`, `{"uuid":"b2"}`},
		"garbage price market target":  {`[{"uuid":"b2","market":"KRW-BTC","side":"ask","state":"wait","ord_type":"market","remaining_volume":1,"price":"garbage"}]`, `{"uuid":"b2"}`},
		"missing price limit all":      {`[{"uuid":"ok","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":1000},{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1}]`, `{"all":true}`},
		"null price limit all":         {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":null}]`, `{"all":true}`},
		"object price limit all":       {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":{"v":1}}]`, `{"all":true}`},
		"garbage price limit all":      {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":"garbage"}]`, `{"all":true}`},
		"negative price limit all":     {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":"-1000"}]`, `{"all":true}`},
		"zero price limit all":         {`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","ord_type":"limit","remaining_volume":1,"price":0}]`, `{"all":true}`},
	} {
		t.Run(name, func(t *testing.T) {
			r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
				return []byte(tc.stdout), nil, 0, nil
			}}
			res := r.call(context.Background(), confirmationTool(t, "upbit_order_cancel"), json.RawMessage(tc.raw))
			if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
				t.Fatalf("unverifiable preview must be rejected: %s", callText(res))
			}
			if len(r.confirmations) != 0 {
				t.Fatal("unverifiable preview issued a token")
			}
		})
	}

	// 0 남은 수량은 그대로 문구에 보이고 토큰도 발급된다(과잉 거절 방지).
	t.Run("zero remaining volume still previews", func(t *testing.T) {
		r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
			return []byte(`[{"uuid":"b2","market":"KRW-BTC","side":"bid","state":"wait","price":1000,"remaining_volume":0}]`), nil, 0, nil
		}}
		res := r.call(context.Background(), confirmationTool(t, "upbit_order_cancel"), json.RawMessage(`{"uuid":"b2"}`))
		if res.IsError {
			t.Fatal(callText(res))
		}
		if !strings.Contains(callText(res), "remaining volume 0") {
			t.Fatalf("zero volume must show in the preview: %s", callText(res))
		}
		if len(r.confirmations) != 1 {
			t.Fatal("zero volume must still issue exactly one token")
		}
	})

	// 시장가 매도·최유리는 가격 없이 조회되는 것이 정상이라 거절하지 않는다(과잉 거절 방지).
	for name, tc := range map[string]struct{ stdout, raw string }{
		"market no price target": {`[{"uuid":"b2","market":"KRW-BTC","side":"ask","state":"wait","ord_type":"market","remaining_volume":1}]`, `{"uuid":"b2"}`},
		"best null price target": {`[{"uuid":"b2","market":"KRW-BTC","side":"ask","state":"wait","ord_type":"best","remaining_volume":1,"price":null}]`, `{"uuid":"b2"}`},
		"market no price all":    {`[{"uuid":"b2","market":"KRW-BTC","side":"ask","state":"wait","ord_type":"market","remaining_volume":1}]`, `{"all":true}`},
	} {
		t.Run(name+" previews", func(t *testing.T) {
			r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
				return []byte(tc.stdout), nil, 0, nil
			}}
			res := r.call(context.Background(), confirmationTool(t, "upbit_order_cancel"), json.RawMessage(tc.raw))
			if res.IsError || len(r.confirmations) != 1 {
				t.Fatalf("priceless market order must preview with one token: %s", callText(res))
			}
			if strings.Contains(callText(res), "price ") && !strings.Contains(callText(res), "Cancellation targets") {
				t.Fatalf("priceless order must not show a price: %s", callText(res))
			}
		})
	}

	t.Run("requires uuid or all", func(t *testing.T) {
		r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
			t.Fatal("invalid input executed")
			return nil, nil, 0, nil
		}}
		res := r.call(context.Background(), confirmationTool(t, "upbit_order_cancel"), json.RawMessage(`{}`))
		if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
			t.Fatalf("accepted input without a target: %s", callText(res))
		}
	})

	t.Run("all lists every entry", func(t *testing.T) {
		r := &mcpRunner{exec: func(context.Context, []string) ([]byte, []byte, int, error) {
			return []byte(orders), nil, 0, nil
		}}
		res := r.call(context.Background(), confirmationTool(t, "upbit_order_cancel"), json.RawMessage(`{"all":true}`))
		if res.IsError {
			t.Fatal(callText(res))
		}
		text := callText(res)
		if !strings.Contains(text, "2 returned") || !strings.Contains(text, "a1") || !strings.Contains(text, "b2") {
			t.Fatalf("all preview must list every entry: %s", text)
		}
	})
}

// 감사 반려 회귀: 실제 CLI 는 types.Order 를 그대로 JSON 직렬화한다. price/volume 에
// omitempty 가 없고 types.Float64 는 null 을 0 으로 읽어 숫자로 내보내므로, 시장가 매수
// 응답의 volume=0, 시장가 매도·최유리 주문 응답의 price=0 이 정상 미리보기를 막아서는
// 안 된다. ord_type 이 쓰는 필드만 고정해 실행 argv 를 검증한다.
func TestMCPConfirmationFreezeMarketOrders(t *testing.T) {
	marshaled := func(t *testing.T, o types.Order) string {
		t.Helper()
		b, err := json.Marshal(o)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	hasPrefix := func(argv []string, prefix string) bool {
		for _, a := range argv {
			if strings.HasPrefix(a, prefix) {
				return true
			}
		}
		return false
	}
	cases := []struct {
		name   string
		tool   string
		args   string
		order  types.Order
		want   []string // 확인 실행 argv 에 포함된 고정 인자
		banned []string // 실행 argv 에 남아 있으면 안 되는 인자 접두사
	}{
		{
			name: "market buy freezes total", tool: "upbit_buy",
			args:   `{"market":"KRW-BTC","total":"100000"}`,
			order:  types.Order{Market: "KRW-BTC", UUID: "u1", Side: "bid", OrdType: "price", Price: 100000, State: "wait", Volume: 0, RemainingVolume: 0},
			want:   []string{"--total=100000"},
			banned: []string{"--volume=", "--price="},
		},
		{
			name: "market sell freezes volume", tool: "upbit_sell",
			args:   `{"market":"KRW-BTC","volume":"0.5"}`,
			order:  types.Order{Market: "KRW-BTC", UUID: "u2", Side: "ask", OrdType: "market", Price: 0, State: "wait", Volume: 0.5, RemainingVolume: 0.5},
			want:   []string{"--volume=0.5"},
			banned: []string{"--price=", "--total="},
		},
		{
			name: "best order freezes volume", tool: "upbit_buy",
			args:   `{"market":"KRW-BTC","volume":"0.001","best":true}`,
			order:  types.Order{Market: "KRW-BTC", UUID: "u3", Side: "bid", OrdType: "best", Price: 0, State: "wait", Volume: 0.001, RemainingVolume: 0.001},
			want:   []string{"--best=true", "--volume=0.001"},
			banned: []string{"--price=", "--total="},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout := marshaled(t, tc.order)
			var calls [][]string
			r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				calls = append(calls, slices.Clone(argv))
				return []byte(stdout), nil, 0, nil
			}}
			tool := confirmationTool(t, tc.tool)
			raw := json.RawMessage(tc.args)
			preview := r.call(context.Background(), tool, raw)
			if preview.IsError || len(calls) != 1 || !slices.Contains(calls[0], "--test") {
				t.Fatalf("normal %s preview rejected: %s calls=%v", tc.order.OrdType, callText(preview), calls)
			}
			args, _ := decodeMCPArgs(raw)
			args[confirmTokenParam] = preview.StructuredContent.(map[string]any)["confirm_token"]
			confirmed, err := json.Marshal(args)
			if err != nil {
				t.Fatal(err)
			}
			result := r.call(context.Background(), tool, confirmed)
			if result.IsError || len(calls) != 2 {
				t.Fatalf("confirmed execution failed: %s calls=%v", callText(result), calls)
			}
			argv := calls[1]
			if !slices.Contains(argv, "--force") || slices.Contains(argv, "--test") {
				t.Fatalf("confirmed call must be a forced real execution: %v", argv)
			}
			for _, want := range tc.want {
				if !slices.Contains(argv, want) {
					t.Fatalf("missing frozen %q in %v", want, argv)
				}
			}
			for _, prefix := range tc.banned {
				if hasPrefix(argv, prefix) {
					t.Fatalf("unused %s* leaked into %v", prefix, argv)
				}
			}
		})
	}
}

// 사용자 결정 회귀: 실제 CLI 의 order list -o json 은 []types.Order 를 그대로 직렬화한다.
// types.Order.Price 에 omitempty 가 없고 types.Float64 는 null 을 0 으로 읽어 숫자로
// 내보내므로, 가격을 쓰지 않는 시장가 매도(market)·최유리 매도(best) 주문은 price 가
// JSON 숫자 0 으로 조회된다. 이 실측 형태가 단건·all 취소 미리보기를 막아서는 안 되고
// (토큰 발급·확인 실행까지), 지정가(limit)의 누락·null·0 이하는 계속 토큰 없이 거절한다.
func TestMCPConfirmationCancelPreviewSerializedOrderShapes(t *testing.T) {
	limit := types.Order{Market: "KRW-BTC", UUID: "lb1", Side: "bid", OrdType: "limit", Price: 50000000, State: "wait", Volume: 0.001, RemainingVolume: 0.001}
	marketAsk := types.Order{Market: "KRW-BTC", UUID: "ms1", Side: "ask", OrdType: "market", Price: 0, State: "wait", Volume: 0.5, RemainingVolume: 0.5}
	bestAsk := types.Order{Market: "KRW-BTC", UUID: "bs1", Side: "ask", OrdType: "best", Price: 0, State: "wait", Volume: 0.25, RemainingVolume: 0.25}
	zeroLimit := types.Order{Market: "KRW-BTC", UUID: "zl1", Side: "bid", OrdType: "limit", Price: 0, State: "wait", Volume: 1, RemainingVolume: 1}
	for _, tc := range []struct {
		name     string
		orders   []types.Order
		raw      string
		accepted bool
		wantText string // 미리보기 문구에 꼭 있어야 하는 내용
		notText  string // 미리보기 문구에 있으면 안 되는 내용
	}{
		{"market ask zero price single", []types.Order{marketAsk}, `{"uuid":"ms1"}`, true, "Cancellation target: KRW-BTC ask", "price 0"},
		{"best ask zero price single", []types.Order{bestAsk}, `{"uuid":"bs1"}`, true, "Cancellation target: KRW-BTC ask", "price 0"},
		{"market ask zero price all", []types.Order{marketAsk}, `{"all":true}`, true, "1 returned", "price 0"},
		{"market ask and limit all", []types.Order{marketAsk, limit}, `{"all":true}`, true, "2 returned", "price 0"},
		{"best ask and limit all", []types.Order{bestAsk, limit}, `{"all":true}`, true, "2 returned", "price 0"},
		{"limit positive price single", []types.Order{limit}, `{"uuid":"lb1"}`, true, "price 50,000,000", ""},
		{"limit zero price single", []types.Order{zeroLimit}, `{"uuid":"zl1"}`, false, "", ""},
		{"limit zero price among all", []types.Order{limit, zeroLimit}, `{"all":true}`, false, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout, err := json.Marshal(tc.orders)
			if err != nil {
				t.Fatal(err)
			}
			var calls [][]string
			r := &mcpRunner{exec: func(_ context.Context, argv []string) ([]byte, []byte, int, error) {
				calls = append(calls, slices.Clone(argv))
				return stdout, nil, 0, nil
			}}
			tool := confirmationTool(t, "upbit_order_cancel")
			raw := json.RawMessage(tc.raw)
			res := r.call(context.Background(), tool, raw)
			if !tc.accepted {
				if !res.IsError || !strings.HasPrefix(callText(res), "[invalid]") {
					t.Fatalf("serialized shape must be rejected: %s", callText(res))
				}
				if len(r.confirmations) != 0 || len(calls) != 1 {
					t.Fatalf("rejected preview issued a token or executed: %v", calls)
				}
				return
			}
			if res.IsError {
				t.Fatal(callText(res))
			}
			token, _ := res.StructuredContent.(map[string]any)["confirm_token"].(string)
			if token == "" || len(r.confirmations) != 1 {
				t.Fatalf("normal serialized preview issued no token: %s", callText(res))
			}
			if tc.wantText != "" && !strings.Contains(callText(res), tc.wantText) {
				t.Fatalf("missing %q in %s", tc.wantText, callText(res))
			}
			if tc.notText != "" && strings.Contains(callText(res), tc.notText) {
				t.Fatalf("unused %q must not be shown: %s", tc.notText, callText(res))
			}
			args, _ := decodeMCPArgs(raw)
			args[confirmTokenParam] = token
			confirmed, err := json.Marshal(args)
			if err != nil {
				t.Fatal(err)
			}
			out := r.call(context.Background(), tool, confirmed)
			if out.IsError || len(calls) != 2 {
				t.Fatalf("confirmed cancel failed: %s calls=%v", callText(out), calls)
			}
			argv := calls[1]
			if !slices.Contains(argv, "--force") || slices.Contains(argv, "--test") {
				t.Fatalf("confirmed cancel must be a forced real execution: %v", argv)
			}
		})
	}
}
