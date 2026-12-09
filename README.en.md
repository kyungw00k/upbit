# upbit — AI-native CLI for Upbit Exchange

[한국어](README.md)

> The only Upbit CLI designed for both humans and AI agents.

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev)
[![Go Reference](https://pkg.go.dev/badge/github.com/kyungw00k/upbit.svg)](https://pkg.go.dev/github.com/kyungw00k/upbit)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/kyungw00k/upbit)](https://github.com/kyungw00k/upbit/releases)

> [!WARNING]
> This is an unofficial tool. Orders, withdrawals, asset transfers, and lending act on real assets and may be irreversible.
> The authors are not responsible for investment losses or any other damage arising from the use of this CLI. You use it at your own judgment and risk.

## Demo

![demo](docs/demo.gif)

## Installation

```bash
curl -sSL https://kyungw00k.dev/upbit/install.sh | sh    # Quick install
brew install kyungw00k/cli/upbit                          # Homebrew
```

## Go Module

Use the Upbit API client directly in your Go project:

```bash
go get github.com/kyungw00k/upbit
```

```go
package main

import (
	"context"
	"fmt"

	"github.com/kyungw00k/upbit/api"
	"github.com/kyungw00k/upbit/api/quotation"
	"github.com/kyungw00k/upbit/api/exchange"
)

func main() {
	// Public API (no auth required)
	client := api.NewClient("", "")
	q := quotation.NewQuotationClient(client)

	tickers, _ := q.GetTickers(context.Background(), []string{"KRW-BTC", "KRW-ETH"})
	for _, t := range tickers {
		fmt.Printf("%s: %v\n", t.Market, t.TradePrice)
	}

	// Authenticated API
	authClient := api.NewClient("your-access-key", "your-secret-key")
	e := exchange.NewExchangeClient(authClient)

	accounts, _ := e.GetAccounts(context.Background())
	for _, a := range accounts {
		fmt.Printf("%s: %s\n", a.Currency, a.Balance)
	}
}
```

### Packages

| Package | Import Path | Description |
|---------|-------------|-------------|
| API Client | `github.com/kyungw00k/upbit/api` | HTTP client with JWT auth, rate limiting, auto-retry |
| Quotation | `github.com/kyungw00k/upbit/api/quotation` | Market data (ticker, candle, orderbook, trades) |
| Exchange | `github.com/kyungw00k/upbit/api/exchange` | Trading (accounts, orders) |
| Lending | `github.com/kyungw00k/upbit/api/lending` | Lending (availability, borrow, repay, history) |
| Wallet | `github.com/kyungw00k/upbit/api/wallet` | Deposits, withdrawals, travel rule verification |
| Pocket | `github.com/kyungw00k/upbit/api/pocket` | Pocket list, balances, API keys, transfers between pockets |
| WebSocket | `github.com/kyungw00k/upbit/api/websocket` | Real-time streaming with auto-reconnect |
| Types | `github.com/kyungw00k/upbit/types` | Data models (Ticker, Candle, Order, etc.) |

## Quick Start

```bash
upbit ticker KRW-BTC                           # Current price
upbit candle KRW-BTC -i 1d --from 2025-01-01   # Historical candles (cached)
upbit watch candle KRW-BTC -i 1m               # Live candlestick chart (TUI)

export UPBIT_ACCESS_KEY=... UPBIT_SECRET_KEY=...
upbit buy KRW-BTC -p 100000000 -V 0.001        # Limit buy
upbit buy KRW-BTC -p now -V 50%                # Buy at current price, 50% of balance
upbit sell KRW-BTC -V 100%                     # Market sell entire holding
upbit balance                                   # Portfolio with KRW evaluation
```

## Features

**AI-First** — `upbit tool-schema` exports JSON Schema for LLM/MCP tool calling. Non-TTY auto-outputs JSON for seamless AI agent pipelines.

**Real-time TUI** — `watch ticker/orderbook/trade/candle` powered by Bubble Tea. Multi-market Tab switching. ASCII candlestick chart with volume pane.

**Smart Trading** — Tick-size auto-correction, percentage orders (`-V 50%`, `-t 100%`), price keywords (`-p now/open/low/high`), best price limit (`--best`), reserved orders (`--watch`). [Trading Guide](docs/trading.md)

**Candle Cache** — SQLite cache with `--from` auto-pagination fetches full history. `upbit cache` to inspect or `--clear`.

**i18n** — `LANG=ko_KR` → Korean, default → English. POSIX locale standard (LC_ALL > LC_MESSAGES > LANG).

**Self-Update** — `upbit update` downloads latest from GitHub Releases with SHA256 verification. `--check` to preview.

## Commands

Run `upbit --help` for full list. Key commands:

| Category | Commands |
|----------|----------|
| Market Data | `ticker`, `candle`, `orderbook`, `orderbook-levels`, `trades`, `market`, `tick-size` |
| Trading | `buy`, `sell`, `balance`, `order list/show/cancel/replace/chance` |
| Lending | `lending chance/borrow/repay/add-collateral/list/show/status` |
| Wallet | `wallet`, `deposit list/show/address`, `deposit address create`, `withdraw list/show/request/cancel`, `travelrule vasps/verify-txid/verify-uuid` |
| Pockets | `pocket list/balance/apikeys`, `pocket transfer send/list`, `pocket universal send/list` |
| Real-time | `watch ticker/orderbook/trade/candle/my-order/my-asset/announcement/indicator` |
| Utilities | `tool-schema`, `api-keys`, `cache`, `update` |

## Output

```bash
upbit ticker KRW-BTC              # Table (terminal)
upbit ticker KRW-BTC | jq .       # JSON (pipe, auto)
upbit ticker KRW-BTC -o csv       # CSV
upbit ticker KRW-BTC --json price # Field selection
```

| Context | Default | Override |
|---------|---------|---------|
| Terminal (TTY) | Aligned table | `-o json`, `-o csv` |
| Pipe (non-TTY) | Compact JSON | `-o table`, `-o jsonl` |

## Authentication

API keys are read **only from environment variables** — never stored on disk.

```bash
export UPBIT_ACCESS_KEY=your_access_key
export UPBIT_SECRET_KEY=your_secret_key
```

Market data commands work without authentication.
Trading, lending, deposits/withdrawals, and personal WebSocket streams (`watch my-order`, `watch my-asset`, `watch announcement`, `watch indicator`) require authentication.

- `watch announcement` and `watch indicator` only need a key; no specific permission is required.
- `lending` requires a **main-pocket** API key with the `lending` permission, on an account that has agreed to Upbit's lending terms.

## Real-time TUI

Watch commands feature full-screen terminal UI powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea):

- **watch ticker** — Real-time price table with color (rise=green, fall=red)
- **watch orderbook** — Bid/ask depth chart centered on spread
- **watch trade** — Scrolling trade stream with color coding
- **watch candle** — ASCII candlestick chart with volume pane

Multi-market support: use Tab or ←/→ to switch between markets.

```bash
upbit watch ticker KRW-BTC KRW-ETH KRW-XRP
upbit watch orderbook KRW-BTC
upbit watch candle KRW-BTC -i 1m
```

### Announcement and indicator streams

`watch announcement` and `watch indicator` print one line per message instead of a TUI (JSON Lines when piped).

```bash
upbit watch announcement -c trade,wallet            # announcements (category filter, --body for the body)
upbit watch indicator KRW-BTC -i 5m -I rsi:period=14 -I macd:fast=12,slow=26,signal_period=9
upbit watch indicator KRW-BTC -I rsi:period=14@overbought:threshold=70   # event only when the condition is met
```

- Indicators are given with repeatable `-I type[:key=value,...][@trigger[:key=value,...]]`. Without `@trigger` you get values on every candle close; with it, an event only when the condition becomes true.
- Indicator values are sent when a candle closes, so nothing is printed right after subscribing. KRW markets only.
- Authenticated streams are limited to 5 concurrent connections per pocket, per endpoint.

## Lending

Borrow coins against your holdings with [Upbit Lending](https://docs.upbit.com/kr/reference/lending-overview).

```bash
upbit lending chance                                             # borrowable assets, collateral rules, limits
upbit lending borrow BTC --amount 0.01 -C KRW:1500000 --test     # estimated LTV only (nothing is borrowed)
upbit lending borrow BTC --amount 0.01 -C KRW:1500000 -C ETH:0.2 # new lending
upbit lending borrow BTC --amount 0.005                          # borrow more on the ongoing BTC lending
upbit lending list                                               # ongoing lendings with current LTV
upbit lending show --history                                     # transaction history
upbit lending add-collateral -C KRW:500000                       # add collateral (lowers LTV)
upbit lending repay --amount 0.004                               # partial repayment
upbit lending repay --full                                       # full repayment
upbit lending status --id <identifier>                           # result of a request
```

- **Target**: `repay`, `add-collateral`, and `show` take a borrowed asset (`BTC`) or a uuid; it can be omitted when exactly one lending is ongoing.
- **New vs. more**: `borrow` with collateral (`-C`) creates a new lending; without it, it borrows more on the ongoing one. Borrowing more does not extend the expiry.
- **Asynchronous**: borrow/repay requests are accepted first and processed afterwards. The command waits for the result by default; `--no-wait` returns the acceptance response.
- **No response?** Rerunning may duplicate the request. Check `lending status --id` with the printed identifier first.
- **Irreversible**: once collateral is added, that lending can never borrow more. `repay --with-collateral` sells collateral on the market to repay in full and charges an extra fee.
- **Watch your LTV**: Upbit sends no LTV alerts. Collateral is liquidated when LTV reaches the liquidation threshold, so check `lending list` regularly.
- Write commands ask for confirmation (default: no). Scripts need `--force`.

## Pockets

A pocket is a compartment inside one Upbit account for separating assets by purpose: one main pocket by default, plus up to 5 sub-pockets.

**The API key decides the pocket.** `buy`, `sell`, `balance`, `order`, etc. act on the pocket the key was issued for; there is no pocket option. To trade in another pocket, run with that pocket's key.

```bash
upbit pocket list                                        # pockets and their UUIDs
upbit pocket balance <uuid>                              # sub-pocket balance
upbit pocket apikeys                                     # API keys per pocket
upbit pocket transfer send <to> KRW 100000               # from this key's pocket to another pocket
upbit pocket universal send <from> <to> KRW 100000       # between any two pockets, with a main-pocket key
upbit pocket transfer list                               # transfer history
```

- `pocket list/balance/apikeys/universal` need a main-pocket key with the pocket-management permission. `pocket transfer` is used with a sub-pocket key.
- Rate limits and the concurrent-connection limit for authenticated WebSocket streams apply per pocket.
- Sub-pockets cannot deposit from or withdraw to external addresses, and `lending` only works with a main-pocket key.

## Candle Cache

```bash
upbit candle KRW-BTC --from 2025-01-01   # Auto-paginate (SQLite cached)
upbit candle KRW-BTC --from 2025-01-01 --no-cache
upbit cache                               # Cache info
upbit cache --clear                       # Clear cache
```

## AI Integration

```bash
# Export all command schemas for LLM function calling
upbit tool-schema

# AI agents get JSON automatically (non-TTY)
upbit ticker KRW-BTC | jq '.trade_price'

# Select specific fields
upbit ticker KRW-BTC --json market,trade_price,signed_change_rate
```

## AI Agent Integration

Install the upbit skill for your AI agent:

```bash
curl -sSL https://kyungw00k.dev/upbit/install-skill.sh | sh
```

This installs to both `~/.agents/skills/upbit/` ([agentskills.io](https://agentskills.io)) and `.claude/skills/upbit/` (Claude Code).

### Tool Schema for LLM Function Calling

```bash
upbit tool-schema          # All commands as JSON Schema
upbit tool-schema buy      # Specific command with response schema
```

## Self-Update

```bash
upbit update          # Download and install latest version
upbit update --check  # Check only, don't download
```

Single static binary, zero runtime dependencies. Cross-platform: Linux, macOS, Windows (amd64, arm64).

## Claude Code Skill

A Claude Code skill is available for AI agents to use upbit automatically.

```
/plugin marketplace add kyungw00k/skills
/plugin install cli-tools@kyungw00k-skills
```

## Acknowledgements

- Candlestick chart inspired by [cli-candlestick-chart](https://github.com/Julien-R44/cli-candlestick-chart)

## License

MIT
