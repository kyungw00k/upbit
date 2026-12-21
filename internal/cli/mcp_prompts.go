package cli

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// 프롬프트 인자 화이트리스트. 대본에 사용자 인자가 그대로 들어가므로 형식 밖 값은
// 전부 거절한다 (docs/mcp-design.md 7절 3항: 프롬프트 인자를 통한 지시문 주입 방지).
// market 정규식과 코인 이름 규칙은 설계 문구를 그대로 따른다.
var (
	rePromptMarket  = regexp.MustCompile(`^[A-Z]+-[A-Z0-9]+$`)
	rePromptName    = regexp.MustCompile(`^[가-힣A-Za-z0-9 ]+$`)
	rePromptQuote   = regexp.MustCompile(`^[A-Z]{2,10}$`)
	rePromptAmount  = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?%?$`)
	rePromptPrice   = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]+)?|now|open|low|high)$`)
	rePromptPercent = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?%$`)
	rePromptNumber  = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
	rePromptParts   = regexp.MustCompile(`^[0-9]+$`)
)

// mcpPromptDef 프롬프트 하나의 정의와 등록 조건
type mcpPromptDef struct {
	prompt   *mcp.Prompt
	auth     bool // 키가 있어야 등록 (9절 Q3)
	order    bool // order 쓰기 그룹이 켜져 있어야 등록. 쓰기 프롬프트는 auth 도 본다
	validate func(args map[string]string) error
	render   func(opts mcpOptions, args map[string]string) string
}

// registerPrompts 설계 7절 3항의 프롬프트를 등록 조건에 따라 붙인다.
// 키 없음 1개(market_brief), 키 있음 읽기 4개, order 그룹 포함 7개.
// lending, pocket, deposit 그룹은 프롬프트를 더하지 않는다.
func registerPrompts(server *mcp.Server, opts mcpOptions) {
	for _, def := range mcpPromptDefs {
		if def.auth && !opts.hasAuth {
			continue
		}
		if def.order && !slices.Contains(opts.writeGroups, writeGroupOrder) {
			continue
		}
		server.AddPrompt(def.prompt, mcpPromptHandler(def, opts))
	}
}

// mcpPromptHandler 필수 인자 누락은 SDK 가 -32602 로 이미 거절하므로(server.go getPrompt)
// 핸들러에서는 형식만 검사하고, 통과하면 user 메시지 1개를 돌려준다.
func mcpPromptHandler(def mcpPromptDef, opts mcpOptions) mcp.PromptHandler {
	return func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		if err := def.validate(req.Params.Arguments); err != nil {
			return nil, err
		}
		return &mcp.GetPromptResult{
			Description: def.prompt.Description,
			Messages: []*mcp.PromptMessage{{
				Role:    "user",
				Content: &mcp.TextContent{Text: def.render(opts, req.Params.Arguments)},
			}},
		}, nil
	}
}

// ── 인자 검사 도구 ──

// promptArgValue 인자 값을 양쪽 끝 여백을 버리고 돌려준다.
func promptArgValue(args map[string]string, name string) string {
	return strings.TrimSpace(args[name])
}

// splitPromptList 쉼표 목록을 항목별로 자른다. 빈 항목은 그대로 두어 검사에서 걸리게 한다.
func splitPromptList(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

// promptArgError 인자 이름과 형식을 밝힌다. 사용자가 넣은 원문은 되돌리지 않는다.
func promptArgError(prompt, name, want string) error {
	return fmt.Errorf("invalid argument %q for prompt %q: want %s", name, prompt, want)
}

// promptUnknownArgs 정의되지 않은 인자는 거절한다. 오타 낸 인자를 조용히 무시하면
// 호출자가 원한 대본과 다른 기본 동작이 실행된다.
func promptUnknownArgs(prompt string, args map[string]string, known ...string) error {
	for k := range args {
		if !slices.Contains(known, k) {
			return fmt.Errorf("unknown argument %q for prompt %q", k, prompt)
		}
	}
	return nil
}

// ── 개별 프롬프트 ──

var mcpPromptDefs = []mcpPromptDef{{
	prompt: &mcp.Prompt{
		Name:        "market_brief",
		Title:       "Market brief",
		Description: "Current price, 24h change, weekly trend and orderbook spread for chosen markets, or the top 5 by 24h trade value.",
		Arguments: []*mcp.PromptArgument{
			{Name: "markets", Description: "Markets or coin names, comma separated (e.g. KRW-BTC, 비트코인, ripple). Omit for the top 5 by 24h trade value."},
			{Name: "quote", Description: "Quote currency (KRW, BTC, USDT). Default KRW."},
		},
	},
	validate: validateMarketBrief,
	render:   renderMarketBrief,
}, {
	prompt: &mcp.Prompt{
		Name:        "portfolio_review",
		Title:       "Portfolio review",
		Description: "Holdings with valuation, profit/loss, weights, amounts locked in open orders, and available buying power.",
		Arguments: []*mcp.PromptArgument{
			{Name: "quote", Description: "Quote currency for valuation (KRW, BTC, USDT). Default KRW."},
		},
	},
	auth:     true,
	validate: validatePortfolioReview,
	render:   renderPortfolioReview,
}, {
	prompt: &mcp.Prompt{
		Name:        "exit_levels",
		Title:       "Exit levels",
		Description: "Stop-loss and take-profit prices from the average buy price, snapped to the tick size.",
		Arguments: []*mcp.PromptArgument{
			{Name: "market", Required: true, Description: "Market code (e.g. KRW-BTC)."},
			{Name: "stop", Description: "Stop level as a signed percent of the average buy price (e.g. -5%)."},
			{Name: "take", Description: "Take-profit level as a signed percent (e.g. 10%)."},
		},
	},
	auth:     true,
	validate: validateExitLevels,
	render:   renderExitLevels,
}, {
	prompt: &mcp.Prompt{
		Name:        "lending_check",
		Title:       "Lending check",
		Description: "Ongoing lendings ranked by distance to the liquidation LTV, with approximate liquidation prices.",
	},
	auth:     true,
	validate: validateLendingCheck,
	render:   renderLendingCheck,
}, {
	prompt: &mcp.Prompt{
		Name:        "order_prepare",
		Title:       "Order prepare",
		Description: "One order: check buying power, preview, then execute only after the user's explicit approval.",
		Arguments: []*mcp.PromptArgument{
			{Name: "market", Required: true, Description: "Market code (e.g. KRW-BTC)."},
			{Name: "side", Required: true, Description: "buy or sell."},
			{Name: "amount", Required: true, Description: "Quantity, quote-currency amount, or percent (e.g. 0.001, 50000, 50%)."},
			{Name: "price", Description: "Number or keyword (now/open/low/high). Omit for a market order."},
		},
	},
	auth:     true,
	order:    true,
	validate: validateOrderPrepare,
	render:   renderOrderPrepare,
}, {
	prompt: &mcp.Prompt{
		Name:        "split_order",
		Title:       "Split order",
		Description: "One order split into evenly spaced limit orders across a price range, approved as one batch.",
		Arguments: []*mcp.PromptArgument{
			{Name: "market", Required: true, Description: "Market code (e.g. KRW-BTC)."},
			{Name: "side", Required: true, Description: "buy or sell."},
			{Name: "amount", Required: true, Description: "Total quantity, quote-currency amount, or percent."},
			{Name: "parts", Description: "Slices across the range, 2 to 10. Default 3."},
			{Name: "from_price", Required: true, Description: "Range start price (number)."},
			{Name: "to_price", Required: true, Description: "Range end price (number)."},
		},
	},
	auth:     true,
	order:    true,
	validate: validateSplitOrder,
	render:   renderSplitOrder,
}, {
	prompt: &mcp.Prompt{
		Name:        "open_orders_cleanup",
		Title:       "Open orders cleanup",
		Description: "Open orders with distance from the current price; cancels only the orders the user picks.",
		Arguments: []*mcp.PromptArgument{
			{Name: "market", Description: "Limit the review to one market code."},
		},
	},
	auth:     true,
	order:    true,
	validate: validateOpenOrdersCleanup,
	render:   renderOpenOrdersCleanup,
}}

func validateMarketBrief(args map[string]string) error {
	if err := promptUnknownArgs("market_brief", args, "markets", "quote"); err != nil {
		return err
	}
	for _, e := range splitPromptList(args["markets"]) {
		if !rePromptMarket.MatchString(e) && !rePromptName.MatchString(e) {
			return promptArgError("market_brief", "markets", "market codes (KRW-BTC) or coin names, comma separated")
		}
	}
	if q := promptArgValue(args, "quote"); q != "" && !rePromptQuote.MatchString(q) {
		return promptArgError("market_brief", "quote", "an uppercase quote currency such as KRW, BTC or USDT")
	}
	return nil
}

func renderMarketBrief(_ mcpOptions, args map[string]string) string {
	quote := promptArgValue(args, "quote")
	if quote == "" {
		quote = "KRW"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Brief the market in quote %s.\n", quote)
	entries := splitPromptList(args["markets"])
	if len(entries) > 0 {
		fmt.Fprintf(&b, "Markets: %s.\n", strings.Join(entries, ", "))
		fmt.Fprintf(&b, "1. Resolve any entry that is not a market code with upbit_market (match korean_name or english_name) and use the %s-quoted code.\n", quote)
		fmt.Fprintf(&b, "2. Call upbit_ticker for the market codes; collect trade_price, signed_change_rate, acc_trade_price_24h.\n")
	} else {
		fmt.Fprintf(&b, "Markets: none given. Call upbit_ticker with quote=%s and pick the 5 markets with the largest acc_trade_price_24h.\n", quote)
	}
	b.WriteString("3. Call upbit_candle for each market (interval=1d, count=7); describe the weekly trend in one short sentence.\n")
	b.WriteString("4. Call upbit_orderbook for each market; report the best bid, the best ask and the spread.\n")
	b.WriteString("Present one markdown table: market, price, 24h change, 24h trade value, 7-day trend, spread.\n")
	b.WriteString("Facts only; do not add trade recommendations.")
	return b.String()
}

func validatePortfolioReview(args map[string]string) error {
	if err := promptUnknownArgs("portfolio_review", args, "quote"); err != nil {
		return err
	}
	if q := promptArgValue(args, "quote"); q != "" && !rePromptQuote.MatchString(q) {
		return promptArgError("portfolio_review", "quote", "an uppercase quote currency such as KRW, BTC or USDT")
	}
	return nil
}

func renderPortfolioReview(_ mcpOptions, args map[string]string) string {
	quote := promptArgValue(args, "quote")
	if quote == "" {
		quote = "KRW"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Review the user's portfolio (quote %s).\n", quote)
	b.WriteString("1. Call upbit_balance; list every asset with a non-zero balance or locked amount.\n")
	fmt.Fprintf(&b, "2. Call upbit_ticker for the non-quote currencies (market code %s-CURRENCY) to get current prices.\n", quote)
	b.WriteString("3. Call upbit_order_list for open orders; sum the quote amount locked per market.\n")
	b.WriteString("4. Call upbit_order_chance for the largest non-quote holding's market; report its bid account balance as the available buying power.\n")
	fmt.Fprintf(&b, "Present one markdown table: currency, balance, locked, avg_buy_price, current price, value in %s, profit/loss percent vs avg_buy_price, portfolio weight.\n", quote)
	b.WriteString("Under the table: total value, available buying power, quote amount locked in open orders.\n")
	b.WriteString("Facts only; do not add trade recommendations.")
	return b.String()
}

func validateExitLevels(args map[string]string) error {
	if err := promptUnknownArgs("exit_levels", args, "market", "stop", "take"); err != nil {
		return err
	}
	if m := promptArgValue(args, "market"); !rePromptMarket.MatchString(m) {
		return promptArgError("exit_levels", "market", "a market code such as KRW-BTC")
	}
	for _, name := range []string{"stop", "take"} {
		if v := promptArgValue(args, name); v != "" && !rePromptPercent.MatchString(v) {
			return promptArgError("exit_levels", name, "a signed percent such as -5% or 10%")
		}
	}
	return nil
}

func renderExitLevels(opts mcpOptions, args map[string]string) string {
	market := promptArgValue(args, "market")
	stop, take := promptArgValue(args, "stop"), promptArgValue(args, "take")
	base := strings.SplitN(market, "-", 2)[1]
	var b strings.Builder
	fmt.Fprintf(&b, "Compute exit levels for %s.\n", market)
	fmt.Fprintf(&b, "1. Call upbit_balance; find the %s holding and its avg_buy_price.\n", base)
	fmt.Fprintf(&b, "2. Call upbit_ticker for %s for the current trade_price.\n", market)
	fmt.Fprintf(&b, "3. Call upbit_tick-size for %s to snap prices to the tick size.\n", market)
	if stop != "" || take != "" {
		fmt.Fprintf(&b, "Levels: stop %s, take %s. Compute each price from the average buy price.\n", stop, take)
	} else {
		b.WriteString("Levels: none given; show -10%, -5%, +5%, +10% relative to the average buy price.\n")
	}
	b.WriteString("Present one markdown table: level, price, distance from the current price in percent.\n")
	b.WriteString("Label the prices approximate. If the user does not hold the base currency, say so and use the current price as the reference instead.\n")
	if slices.Contains(opts.writeGroups, writeGroupOrder) {
		b.WriteString("The user can hold a level with a reserved order (buy/sell with watch, fee 0.139%); if asked, follow the preview and confirm_token flow. Do not place one on your own initiative.")
	} else {
		b.WriteString("Do not place any order.")
	}
	return b.String()
}

func validateLendingCheck(args map[string]string) error {
	return promptUnknownArgs("lending_check", args)
}

func renderLendingCheck(_ mcpOptions, _ map[string]string) string {
	var b strings.Builder
	b.WriteString("Check the user's lending positions for liquidation risk.\n")
	b.WriteString("1. Call upbit_lending_list for ongoing lendings; if there are none, say so and stop.\n")
	b.WriteString("2. Call upbit_lending_chance for the account's borrowing limits and collateral rules.\n")
	b.WriteString("3. Call upbit_ticker for the borrowed currencies' markets to get current prices.\n")
	b.WriteString("Present one markdown table sorted by smallest safety margin first: borrowed currency, borrowed amount, collateral, current_ltv, liquidation_ltv, margin (liquidation_ltv minus current_ltv).\n")
	b.WriteString("Add an approximate liquidation price per position: current price scaled by current_ltv / liquidation_ltv; label it approximate.\n")
	b.WriteString("State that Upbit sends no LTV alerts; the user must re-run this check regularly.\n")
	b.WriteString("Facts only; do not add recommendations.")
	return b.String()
}

// promptOrderTool side 를 주문 도구 이름으로 바꾼다. validate 가 side 를 먼저 검사한다.
func promptOrderTool(side string) string {
	if side == "sell" {
		return "upbit_sell"
	}
	return "upbit_buy"
}

func validateOrderArgs(prompt string, args map[string]string, extra ...string) error {
	known := append([]string{"market", "side", "amount"}, extra...)
	if err := promptUnknownArgs(prompt, args, known...); err != nil {
		return err
	}
	if m := promptArgValue(args, "market"); !rePromptMarket.MatchString(m) {
		return promptArgError(prompt, "market", "a market code such as KRW-BTC")
	}
	if s := promptArgValue(args, "side"); s != "buy" && s != "sell" {
		return promptArgError(prompt, "side", "buy or sell")
	}
	if a := promptArgValue(args, "amount"); !rePromptAmount.MatchString(a) {
		return promptArgError(prompt, "amount", "a quantity, quote-currency amount, or percent such as 0.001, 50000, 50%")
	}
	return nil
}

func validateOrderPrepare(args map[string]string) error {
	if err := validateOrderArgs("order_prepare", args, "price"); err != nil {
		return err
	}
	if p := promptArgValue(args, "price"); p != "" && !rePromptPrice.MatchString(p) {
		return promptArgError("order_prepare", "price", "a number or one of now/open/low/high")
	}
	return nil
}

func validateSplitOrder(args map[string]string) error {
	if err := validateOrderArgs("split_order", args, "parts", "from_price", "to_price"); err != nil {
		return err
	}
	if p := promptArgValue(args, "parts"); p != "" {
		if !rePromptParts.MatchString(p) {
			return promptArgError("split_order", "parts", "an integer between 2 and 10")
		}
		if n, err := strconv.Atoi(p); err != nil || n < 2 || n > 10 {
			return promptArgError("split_order", "parts", "an integer between 2 and 10")
		}
	}
	for _, name := range []string{"from_price", "to_price"} {
		if v := promptArgValue(args, name); !rePromptNumber.MatchString(v) {
			return promptArgError("split_order", name, "a number")
		}
	}
	return nil
}

func renderOrderPrepare(_ mcpOptions, args map[string]string) string {
	market, side, amount := promptArgValue(args, "market"), promptArgValue(args, "side"), promptArgValue(args, "amount")
	price := promptArgValue(args, "price")
	tool := promptOrderTool(side)
	var b strings.Builder
	fmt.Fprintf(&b, "Prepare one %s order on %s. Preview first; execute only after the user approves.\n", side, market)
	if price != "" {
		fmt.Fprintf(&b, "Amount: %s. Price: %s (a keyword resolves in the preview).\n", amount, price)
	} else {
		fmt.Fprintf(&b, "Amount: %s. Price: none given; use a market order (total for buy, volume for sell).\n", amount)
	}
	fmt.Fprintf(&b, "1. Call upbit_order_chance for %s; check the available funds and the minimum order size.\n", market)
	fmt.Fprintf(&b, "2. Get a preview by calling %s WITHOUT confirm_token. Map the amount to volume for a quantity or a percent, and to total for a quote-currency amount.\n", tool)
	b.WriteString("3. Report the preview numbers and ask for an explicit yes. Never confirm on the user's behalf.\n")
	b.WriteString("4. Only after approval, repeat the same call with the preview's confirm_token to execute.\n")
	b.WriteString("If the amount is below the minimum order size, report that and stop. If the user changes any number, take a new preview first.")
	return b.String()
}

func renderSplitOrder(_ mcpOptions, args map[string]string) string {
	market, side, amount := promptArgValue(args, "market"), promptArgValue(args, "side"), promptArgValue(args, "amount")
	from, to := promptArgValue(args, "from_price"), promptArgValue(args, "to_price")
	parts := 3
	if p := promptArgValue(args, "parts"); p != "" {
		parts, _ = strconv.Atoi(p)
	}
	tool := promptOrderTool(side)
	var b strings.Builder
	fmt.Fprintf(&b, "Split one %s order on %s across a price range. Preview every part; execute the set only after the user approves it.\n", side, market)
	fmt.Fprintf(&b, "Total amount: %s. Price range: %s to %s. Parts: %d.\n", amount, from, to, parts)
	fmt.Fprintf(&b, "1. Call upbit_order_chance for %s; check the total available amount and the minimum order size per part.\n", market)
	fmt.Fprintf(&b, "2. Call upbit_tick-size for %s; snap the part prices to the tick size.\n", market)
	fmt.Fprintf(&b, "3. Place %d evenly spaced limit prices across the range and divide the amount evenly.\n", parts)
	fmt.Fprintf(&b, "4. Call %s for each part price WITHOUT confirm_token to preview every part.\n", tool)
	b.WriteString("5. Present one markdown table: part, price, amount, fee. Ask for one explicit approval of the whole set.\n")
	b.WriteString("6. After approval, execute each part by repeating its call with its own confirm_token.\n")
	b.WriteString("If any part is below the minimum order size, suggest fewer parts and wait for the user's answer. Never confirm on the user's behalf.")
	return b.String()
}

func validateOpenOrdersCleanup(args map[string]string) error {
	if err := promptUnknownArgs("open_orders_cleanup", args, "market"); err != nil {
		return err
	}
	if m := promptArgValue(args, "market"); m != "" && !rePromptMarket.MatchString(m) {
		return promptArgError("open_orders_cleanup", "market", "a market code such as KRW-BTC")
	}
	return nil
}

func renderOpenOrdersCleanup(_ mcpOptions, args map[string]string) string {
	market := promptArgValue(args, "market")
	var b strings.Builder
	b.WriteString("Help the user clean up open orders.\n")
	if market != "" {
		fmt.Fprintf(&b, "Market filter: %s.\n", market)
	} else {
		b.WriteString("Market filter: none; review all markets.\n")
	}
	b.WriteString("1. Call upbit_order_list for open orders; pass market when the filter is set.\n")
	b.WriteString("2. Call upbit_ticker for the markets in the list.\n")
	b.WriteString("3. Present one markdown table: market, side, price, remaining volume, distance from the current price in percent, order age.\n")
	b.WriteString("4. Ask the user which orders to cancel. Cancel only the chosen orders: preview each with upbit_order_cancel WITHOUT confirm_token, then, after one approval, execute each with its own confirm_token.\n")
	b.WriteString("Never cancel an order the user did not pick.")
	return b.String()
}
