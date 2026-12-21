package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const mcpConfirmationTTL = 5 * time.Minute

type mcpConfirmation struct {
	tool, original string
	argv           []string
	expires        time.Time
}

func (r *mcpRunner) confirmNow() time.Time {
	if r.now != nil {
		return r.now()
	}
	return time.Now()
}

// Flags must precede the positional separator inserted by buildArgv.
func mcpAddFlags(argv []string, flags ...string) []string {
	out := make([]string, 0, len(argv)+len(flags))
	for i, s := range argv {
		if s == "--" {
			out = append(out, argv[:i]...)
			out = append(out, flags...)
			return append(out, argv[i:]...)
		}
	}
	out = append(out, argv...)
	return append(out, flags...)
}

// runChild 자식 프로세스를 도구 호출 하나의 제한 시간 안에 실행한다. 호출자가 넘긴 argv 를 복사해 쓴다.
func (r *mcpRunner) runChild(ctx context.Context, argv []string) ([]byte, []byte, int, error) {
	timeout := r.timeout
	if timeout <= 0 {
		timeout = mcpCallTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return r.exec(ctx, append([]string(nil), argv...))
}

func (r *mcpRunner) executeConfirmed(ctx context.Context, t *mcpTool, argv []string) *mcp.CallToolResult {
	out, stderr, code, err := r.runChild(ctx, argv)
	return mcpExecResult(t.tool.Name, out, stderr, code, err)
}

func (r *mcpRunner) handleWriteCall(ctx context.Context, t *mcpTool, args map[string]any, argv []string) *mcp.CallToolResult {
	original := make(map[string]any, len(args))
	for k, v := range args {
		if k != confirmTokenParam {
			original[k] = v
		}
	}
	canonical, err := json.Marshal(original)
	if err != nil {
		return mcpErrorResult("[invalid]", err.Error())
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(canonical))
	if value, present := args[confirmTokenParam]; present {
		token, ok := value.(string)
		decoded, e := hex.DecodeString(token)
		if !ok || e != nil || len(decoded) != 16 {
			return mcpErrorResult("[invalid]", "invalid confirm_token; request a new preview")
		}
		r.confirmMu.Lock()
		entry, found := r.confirmations[token]
		delete(r.confirmations, token)
		r.confirmMu.Unlock()
		if !found || !r.confirmNow().Before(entry.expires) || entry.tool != t.tool.Name || entry.original != digest {
			return mcpErrorResult("[invalid]", "confirm_token expired, used, or arguments changed; request a new preview")
		}
		return r.executeConfirmed(ctx, t, mcpAddFlags(entry.argv, "--force"))
	}
	fixed := append([]string(nil), argv...)
	preview := "PREVIEW " + t.tool.Name + ": " + string(canonical)
	switch t.tool.Name {
	case "upbit_buy", "upbit_sell", "upbit_lending_borrow":
		// Additional borrowing has no CLI test mode: summarize rather than risking a write.
		_, hasCollateral := args["collateral"]
		if t.tool.Name == "upbit_lending_borrow" && !hasCollateral {
			break
		}
		result := r.executeConfirmed(ctx, t, mcpAddFlags(argv, "--test", "--force"))
		if result.IsError {
			return result
		}
		if result.StructuredContent == nil {
			return mcpErrorResult("[invalid]", "preview returned no order data; nothing executed")
		}
		if t.tool.Name != "upbit_lending_borrow" {
			fixed, err = r.mcpFreezeOrder(ctx, t, original, result.StructuredContent)
			if err != nil {
				return mcpErrorResult("[invalid]", err.Error())
			}
			preview = "PREVIEW " + t.tool.Name + ": " + mcpOrderSummary(t.tool.Name, original, result.StructuredContent.(map[string]any))
		}
		preview += "\n" + mcpPreviewText(result)
	case "upbit_order_cancel":
		uuid, _ := args["uuid"].(string)
		all, _ := args["all"].(bool)
		if uuid == "" && !all {
			return mcpErrorResult("[invalid]", "order cancel requires uuid or all")
		}
		if uuid != "" && all {
			// 실제 CLI 는 all 을 우선해 uuid 를 무시하고 전체 주문을 취소한다(order_cancel.go).
			// 미리보기가 단건만 보여 주는 채 실행이 전체를 취소하는 어긋남은 허용하지 않는다.
			return mcpErrorResult("[invalid]", "order cancel accepts uuid or all, not both; pass exactly one target")
		}
		// 조회 폭을 API 상한(100)까지 넓혀 단건 대상을 놓칠 가능성을 줄인다 (docs/mcp-design.md 5절 2항).
		list := []string{"order", "list", "-o", "json", "--count=100"}
		if market, _ := args["market"].(string); market != "" {
			list = append(list, "--market="+market)
		}
		list = append(list, "--")
		result := r.executeConfirmed(ctx, t, list)
		if result.IsError {
			return result
		}
		stdout := mcpStdoutText(result)
		if strings.HasPrefix(stdout, "not executed") {
			return mcpErrorResult("[invalid]", "cancellation preview returned no target data; request a new preview")
		}
		// 대시보드가 아니라 취소 대상 목록이어야 한다. JSON null 은 Go 의 slice 역직렬화에서
		// 오류가 아니므로(any 에는 nil 로 온다) 배열 여부를 직접 확인한다. 파싱이 실패하면
		// 확인 가능한 상태가 없으므로 토큰을 발급하지 않는다.
		var parsed any
		if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
			return mcpErrorResult("[invalid]", "cancellation preview: order list did not return valid JSON; request a new preview")
		}
		rawList, isArray := parsed.([]any)
		if !isArray {
			return mcpErrorResult("[invalid]", "cancellation preview: order list did not return a JSON array of orders; request a new preview")
		}
		orders := make([]map[string]any, 0, len(rawList))
		for _, item := range rawList {
			o, isObject := item.(map[string]any)
			if !isObject {
				return mcpErrorResult("[invalid]", "cancellation preview: order list entries must be JSON objects; request a new preview")
			}
			orders = append(orders, o)
		}
		if uuid != "" {
			var target map[string]any
			for _, o := range orders {
				if id, _ := o["uuid"].(string); id == uuid {
					target = o
					break
				}
			}
			if target == nil {
				return mcpErrorResult("[invalid]", fmt.Sprintf("cancel target %s is not among the %d open orders fetched (first page); it may be already closed, a reserved (watch) order, or paginated - check it with upbit_order_show first", uuid, len(orders)))
			}
			if missing := mcpCancelTargetMissing(target); missing != "" {
				return mcpErrorResult("[invalid]", fmt.Sprintf("cancel target %s is missing %s in the order list; request a new preview", uuid, missing))
			}
			preview += "\nCancellation target: " + mcpCancelTarget(target)
		} else {
			// 대상이 0건이면 확인할 내용이 없다. 조회 응답이 불완전한 항목을 담으면
			// 미리보기가 거짓을 보여 줄 수 있으므로 토큰을 발급하지 않는다.
			if len(orders) == 0 {
				return mcpErrorResult("[invalid]", "no open orders to cancel")
			}
			for _, o := range orders {
				if missing := mcpCancelTargetMissing(o); missing != "" {
					return mcpErrorResult("[invalid]", "an order list entry is missing "+missing+"; request a new preview")
				}
			}
			preview += fmt.Sprintf("\nCancellation targets (%d returned; list may be paginated): %s", len(orders), stdout)
		}
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return mcpErrorResult("[error]", "cannot issue confirmation token")
	}
	token := hex.EncodeToString(random[:])
	expires := r.confirmNow().Add(mcpConfirmationTTL)
	r.confirmMu.Lock()
	if r.confirmations == nil {
		r.confirmations = make(map[string]mcpConfirmation)
	}
	for k, v := range r.confirmations {
		if !r.confirmNow().Before(v.expires) {
			delete(r.confirmations, k)
		}
	}
	r.confirmations[token] = mcpConfirmation{t.tool.Name, digest, append([]string(nil), fixed...), expires}
	r.confirmMu.Unlock()
	return &mcp.CallToolResult{StructuredContent: map[string]any{"preview": preview, "confirm_token": token, "expires_at": expires.Format(time.RFC3339)}, Content: []mcp.Content{&mcp.TextContent{Text: preview + "\nAsk the user for explicit approval before repeating the same arguments with confirm_token. Token expires in 5 minutes and is single use."}}}
}

func mcpPreviewText(result *mcp.CallToolResult) string {
	var parts []string
	for _, c := range result.Content {
		if text, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, text.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// mcpStdoutText 자식 프로세스 stdout 에 해당하는 첫 text content. stderr 줄은 뺀다.
func mcpStdoutText(result *mcp.CallToolResult) string {
	for _, c := range result.Content {
		if text, ok := c.(*mcp.TextContent); ok {
			return text.Text
		}
	}
	return ""
}

// mcpAmountString 미리보기 JSON 의 금액·수량을 십진수 문자열로 정규화한다.
// CLI 는 API 의 십진수 문자열을 types.Float64 로 역직렬화한 뒤 JSON 숫자로 다시 내보낸다.
// 작은 수량은 1.2e-07 같은 지수 표기로 직렬화되므로 'f' 포맷으로 되돌린다.
func mcpAmountString(v any) (string, bool) {
	switch n := v.(type) {
	case string:
		return n, n != ""
	case float64:
		return strconv.FormatFloat(n, 'f', -1, 64), true
	}
	return "", false
}

// mcpCancelTargetMissing 확인 문구에 필요한 필드(uuid, market, side, state, 남은 수량, 가격)이
// 빠졌거나 남은 수량·가격이 유효한 십진수가 아니면 그 이름을 돌려준다. 조회 응답을 확인할 수 없으면
// 토큰을 발급하지 않을 때 쓴다.
func mcpCancelTargetMissing(o map[string]any) string {
	for _, k := range []string{"uuid", "market", "side", "state"} {
		if s, _ := o[k].(string); s == "" {
			return k
		}
	}
	// 남은 수량은 실제 십진수여야 한다. 0 은 그대로 문구에 보이므로 허용하고,
	// 음수·지수·공백·숫자가 아닌 문자열은 확인할 수 없는 조회 응답이므로 거절한다.
	if volume, ok := mcpAmountString(o["remaining_volume"]); !ok || !mcpDecimal(volume) {
		return "remaining_volume"
	}
	// 가격은 문구에 그대로 보이므로 양의 십진수여야 한다. 시장가 매도(market)와
	// 최유리(best)는 가격을 쓰지 않는 유형이라 없음(누락·null)뿐 아니라 실제 CLI 가
	// types.Order 를 그대로 직렬화할 때 null 가격이 숫자 0 으로 나오는 형태도 정상이다.
	// 나머지 유형은 누락·null·객체·숫자 아님·0 이하를 모두 거절한다. 쓰레기값·음수는
	// 어느 유형이든 거절한다(mcpDecimal 이 부호·지수·소수점 이상 형태를 거절).
	// shortcut: ord_type 은 Upbit 의 limit/price/market/best 기준, 새 유형이 생기면 여기서 추가.
	raw, present := o["price"]
	ordType, _ := o["ord_type"].(string)
	priceless := ordType == "market" || ordType == "best"
	if raw == nil || !present {
		if priceless {
			return ""
		}
		return "price"
	}
	price, ok := mcpAmountString(raw)
	if !ok || !mcpDecimal(price) {
		return "price"
	}
	if !priceless && strings.Trim(strings.ReplaceAll(price, ".", ""), "0") == "" {
		return "price"
	}
	return ""
}

// mcpCancelTarget 취소 대상 주문 한 줄 요약 (docs/mcp-design.md 5절 2항: 마켓, 가격, 남은 수량).
func mcpCancelTarget(o map[string]any) string {
	amount := func(key string) string { s, _ := mcpAmountString(o[key]); return s }
	side, _ := o["side"].(string)
	state, _ := o["state"].(string)
	uuid, _ := o["uuid"].(string)
	parts := []string{amount("market") + " " + side}
	// 가격 0 은 시장가 매도·최유리의 비사용 필드가 직렬화된 형태라 문구에 보이지 않는다.
	if price := amount("price"); price != "" && strings.Trim(strings.ReplaceAll(price, ".", ""), "0") != "" {
		parts = append(parts, "price "+mcpDisplayDecimal(price))
	}
	parts = append(parts, "remaining volume "+mcpDisplayDecimal(amount("remaining_volume")))
	parts = append(parts, "state "+state, "uuid "+uuid)
	return strings.Join(parts, ", ")
}

// mcpFreezeOrder 미리보기 응답(JSON)과 입력 인자로 실행 인자를 고정한다.
// 실제 CLI 의 --test 출력은 types.Order 직렬화라 watch_price 가 없다. 예약 주문의
// 감시가는 승인 문구에 보이는 입력값 그대로 고정하는데, CLI 가 호가 단위로 보정하는
// 값이면 승인값과 실행값이 달라지므로 실제 tick-size 조회로 정렬을 확인한다.
// 정렬된 값만 CLI 가 그대로 주문에 쓰므로(adjustPrice) 승인한 감시가가 그대로 발동한다.
func (r *mcpRunner) mcpFreezeOrder(ctx context.Context, t *mcpTool, args map[string]any, data any) ([]string, error) {
	obj, ok := data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid order preview")
	}
	value := func(key string) string { s, _ := mcpAmountString(obj[key]); return s }
	fixed := make(map[string]any, len(args))
	for k, v := range args {
		fixed[k] = v
	}
	for _, k := range []string{"price", "volume", "total", "best"} {
		delete(fixed, k)
	}
	price, volume := value("price"), value("volume")
	positive := func(number string) bool {
		n, ok := new(big.Rat).SetString(number)
		return ok && n.Sign() > 0 && mcpDecimal(number)
	}
	if requested, _ := args["watch"].(string); requested != "" {
		if !positive(requested) {
			return nil, fmt.Errorf("watch price must be a positive decimal amount")
		}
		market, _ := args["market"].(string)
		aligned, tick, err := r.watchPriceTickAligned(ctx, market, requested)
		if err != nil {
			return nil, fmt.Errorf("cannot confirm watch price against the %s tick size: %w", market, err)
		}
		if !aligned {
			return nil, fmt.Errorf("watch price %s is not aligned to the %s tick size %s; pass a tick-aligned price so the approved trigger runs as shown", requested, market, tick)
		}
		fixed["watch"] = requested
	}
	// ord_type 이 쓰는 필드만 양수를 요구한다. 실제 CLI 는 types.Order 를 그대로 직렬화하는데
	// price/volume 에 omitempty 가 없어 시장가 매수의 volume, 시장가 매도·최유리 주문의 price
	// 처럼 쓰지 않는 필드가 null → 0 숫자로 직렬화되어 온다(types.Float64). 비사용 0 필드를
	// 거절 사유로 삼지 않는다.
	switch value("ord_type") {
	case "limit":
		if !positive(price) || !positive(volume) {
			return nil, fmt.Errorf("incomplete limit preview")
		}
		fixed["price"], fixed["volume"] = price, volume
	case "price":
		if t.tool.Name != "upbit_buy" || !positive(price) {
			return nil, fmt.Errorf("invalid market buy preview")
		}
		fixed["total"] = price
	case "market":
		if t.tool.Name != "upbit_sell" || !positive(volume) {
			return nil, fmt.Errorf("invalid market sell preview")
		}
		fixed["volume"] = volume
	case "best":
		if !positive(volume) {
			return nil, fmt.Errorf("incomplete best preview")
		}
		fixed["best"], fixed["volume"] = true, volume

	default:
		return nil, fmt.Errorf("unsupported order type in preview")
	}
	return t.buildArgv(fixed)
}

// watchPriceTickAligned 실제 CLI 의 tick-size 조회(api/quotation) 결과로 감시가가 호가
// 단위에 정렬됐는지 확인한다. adjustPrice 는 나머지가 0 이면 입력을 그대로 주문에
// 쓰므로, 정렬된 감시가를 고정하면 미리보기에 승인한 값이 그대로 실행된다. 조회
// 실패·불완전 응답은 정렬을 확인할 수 없어 오류를 돌려준다(토큰 없이 거절).
func (r *mcpRunner) watchPriceTickAligned(ctx context.Context, market, price string) (bool, string, error) {
	stdout, _, code, err := r.runChild(ctx, []string{"tick-size", "-o", "json", "--", market})
	if err != nil {
		return false, "", err
	}
	if code != 0 {
		return false, "", fmt.Errorf("tick-size lookup exited with code %d", code)
	}
	var parsed any
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(stdout))), &parsed); err != nil {
		return false, "", fmt.Errorf("tick-size lookup did not return JSON")
	}
	rawList, ok := parsed.([]any)
	if !ok {
		return false, "", fmt.Errorf("tick-size lookup did not return a JSON array")
	}
	for _, item := range rawList {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if m, _ := entry["market"].(string); m != market {
			continue
		}
		tick, ok := mcpAmountString(entry["tick_size"])
		if !ok || !mcpDecimal(tick) {
			return false, "", fmt.Errorf("tick-size entry for %s has an invalid tick_size", market)
		}
		priceVal, priceErr := strconv.ParseFloat(price, 64)
		tickVal, tickErr := strconv.ParseFloat(tick, 64)
		if priceErr != nil || tickErr != nil || tickVal == 0 {
			return false, "", fmt.Errorf("tick-size entry for %s has an unusable value", market)
		}
		// adjustPrice 와 같은 판정: 나머지가 0 이면 CLI 는 입력을 그대로 쓴다.
		return math.Mod(priceVal, tickVal) == 0, tick, nil
	}
	return false, "", fmt.Errorf("tick-size lookup returned no entry for %s", market)
}

// Accept only CLI decimal amounts, not fractions, exponents, or signed values.
func mcpDecimal(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, digit := range part {
			if digit < '0' || digit > '9' {
				return false
			}
		}
	}
	return true
}

func mcpDisplayDecimal(s string) string {
	if !mcpDecimal(s) {
		return s
	}
	parts := strings.SplitN(s, ".", 2)
	integer := parts[0]
	var b strings.Builder
	for i := range integer {
		if i > 0 && (len(integer)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(integer[i])
	}
	if len(parts) == 2 {
		b.WriteByte('.')
		b.WriteString(parts[1])
	}
	return b.String()
}

func mcpOrderSummary(name string, args, data map[string]any) string {
	market, _ := args["market"].(string)
	ordType, _ := data["ord_type"].(string)
	parts := []string{strings.ToUpper(strings.TrimPrefix(name, "upbit_")) + " " + market + " " + ordType}
	for _, key := range []string{"price", "volume", "reserved_fee"} {
		if s, ok := mcpAmountString(data[key]); ok {
			parts = append(parts, key+" "+mcpDisplayDecimal(s))
		}
	}
	// 감시가는 응답(types.Order)에 없고 입력값으로 고정되므로 승인 문구도 입력값을 보인다.
	if watch, _ := args["watch"].(string); watch != "" {
		parts = append(parts, "watch "+mcpDisplayDecimal(watch))
		parts = append(parts, "reserved order fee rate 0.139%")
	}
	return strings.Join(parts, ", ")
}
