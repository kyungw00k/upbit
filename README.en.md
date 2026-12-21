<div align="center">

# upbit

Upbit exchange CLI for humans and AI agents

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev)
[![Go Reference](https://pkg.go.dev/badge/github.com/kyungw00k/upbit.svg)](https://pkg.go.dev/github.com/kyungw00k/upbit)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/kyungw00k/upbit)](https://github.com/kyungw00k/upbit/releases)

[Install](#install) | [Quick start](#quick-start) | [Commands](#commands) | [Authentication and permissions](#authentication-and-permissions) | [Lending](#lending) | [Pockets](#pockets) | [AI agent integration](#ai-agent-integration) | [Go module](#go-module) | [한국어](README.md)

</div>

## Overview

A single-binary Upbit client: tables in a terminal, JSON in a pipe

- Commands for most of the Upbit Open API: market data, orders, deposits/withdrawals, lending, pockets
- Automatic JSON output when piped (non-TTY), `tool-schema` for LLM tool-calling JSON Schema, and a built-in MCP server (`upbit mcp`)
- Real-time streams: ticker, orderbook, trade, candle TUIs plus announcement and technical-indicator subscriptions
- Order helpers: tick-size correction, percentage orders, price keywords, reserved orders
- The same API client is usable as a Go module

> [!WARNING]
> Unofficial tool. Orders, withdrawals, asset transfers, and lending act on real assets and may be irreversible
> The authors are not responsible for investment losses or any other damage arising from the use of this CLI. You use it at your own judgment and risk

> [!IMPORTANT]
> Pass API keys through environment variables only. Keep them out of config files, repositories, and shell history
> Write commands (orders, withdrawals, transfers, lending) ask for confirmation, and do nothing in a pipe without `--force`

![demo](docs/demo.gif)

## Install

```bash
curl -sSL https://kyungw00k.dev/upbit/install.sh | sh    # install script
brew install kyungw00k/tap/upbit                          # Homebrew
```

- Single static binary, no runtime dependencies
- Platforms: Linux, macOS, Windows (amd64, arm64)
- Update: `upbit update` (SHA256 verified), `upbit update --check` to check only

## Quick start

```bash
upbit ticker KRW-BTC                           # current price
upbit candle KRW-BTC -i 1d --from 2025-01-01   # historical candles (cached)
upbit watch candle KRW-BTC -i 1m               # real-time candlestick chart (TUI)

export UPBIT_ACCESS_KEY=... UPBIT_SECRET_KEY=...
upbit balance                                  # holdings with KRW valuation
upbit buy KRW-BTC -p 100000000 -V 0.001        # limit buy
upbit buy KRW-BTC -p now -V 50%                # buy at current price with 50% of balance
upbit sell KRW-BTC -V 100%                     # market sell everything
```

All buy/sell options: [Trading guide](docs/trading.md)

## Commands

Full list and options: `upbit --help`, `upbit <command> --help`

| Category | Commands | Auth |
|----------|----------|------|
| Market data | `ticker`, `candle`, `orderbook`, `orderbook-levels`, `trades`, `market`, `tick-size` | No |
| Trading | `buy`, `sell`, `balance`, `order list/show/cancel/replace/chance` | Yes |
| Lending | `lending chance/borrow/repay/add-collateral/list/show/status` | Yes |
| Wallet | `wallet`, `deposit list/show/address`, `deposit address create`, `withdraw list/show/request/cancel` | Yes |
| Travel rule | `travelrule vasps/verify-txid/verify-uuid` | Yes |
| Pockets | `pocket list/balance/apikeys`, `pocket transfer send/list`, `pocket universal send/list` | Yes |
| Real-time | `watch ticker/orderbook/trade/candle` | No |
| Real-time (personal) | `watch my-order/my-asset/announcement/indicator` | Yes |
| Utilities | `tool-schema`, `api-keys`, `mcp`, `cache`, `update` | `api-keys` only |

### Output

```bash
upbit ticker KRW-BTC                     # table (terminal)
upbit ticker KRW-BTC | jq .              # JSON (pipe, automatic)
upbit ticker KRW-BTC -o csv              # CSV
upbit ticker KRW-BTC --json trade_price  # field selection
```

| Context | Default | Override |
|---------|---------|----------|
| Terminal (TTY) | Aligned table | `-o json`, `-o csv` |
| Pipe (non-TTY) | Compact JSON | `-o table`, `-o jsonl` |

Display language: Korean when `LANG=ko_KR.UTF-8`, English otherwise (priority `LC_ALL` > `LC_MESSAGES` > `LANG`)

## Authentication and permissions

```bash
export UPBIT_ACCESS_KEY=your_access_key
export UPBIT_SECRET_KEY=your_secret_key
```

- Keys are read from environment variables only and never written to disk
- The key decides which pocket a command acts on; there is no pocket option (see [Pockets](#pockets))
- A key without the required permission gets `[out_of_scope]`

| Commands | Required API key permission |
|----------|-----------------------------|
| `balance`, `watch my-asset` | View assets (자산조회) |
| `order list/show/chance`, `watch my-order` | View orders (주문조회) |
| `buy`, `sell`, `order cancel/replace` | Place orders (주문하기) |
| `deposit list/show/address`, `deposit address create`, `travelrule vasps` | View deposits (입금조회) |
| `travelrule verify-txid/verify-uuid` | Deposit (입금하기) |
| `withdraw list/show` | View withdrawals (출금조회) |
| `withdraw request/cancel` | Withdraw (출금하기) |
| `lending` | Lending (코인빌리기), main-pocket key, lending terms agreed |
| `pocket list/balance/apikeys`, `pocket universal` | Pocket management (포켓관리), main-pocket key |
| `pocket transfer` | Asset transfer (자산이전), sub-pocket key |
| `wallet`, `api-keys`, `watch announcement`, `watch indicator` | Any valid key (no specific permission) |

Source for the permission groups: [Upbit authentication docs](https://docs.upbit.com/kr/reference/auth)

## Real-time

### TUI

Full-screen UI built on [Bubble Tea](https://github.com/charmbracelet/bubbletea). Switch between markets with Tab or ←/→

| Command | Screen |
|---------|--------|
| `watch ticker` | Live price table (rise green, fall red) |
| `watch orderbook` | Bid/ask depth centered on the spread |
| `watch trade` | Trade stream |
| `watch candle` | ASCII candlestick chart with volume |

```bash
upbit watch ticker KRW-BTC KRW-ETH KRW-XRP
upbit watch orderbook KRW-BTC
upbit watch candle KRW-BTC -i 1m
```

### Announcement and indicator streams

One line per message, JSON Lines when piped

```bash
upbit watch announcement -c trade,wallet     # announcements (category filter, --body for the body)
upbit watch indicator KRW-BTC -i 5m -I rsi:period=14 -I macd:fast=12,slow=26,signal_period=9
upbit watch indicator KRW-BTC -I rsi:period=14@overbought:threshold=70   # event only when the condition is met
```

- Indicator spec: `-I type[:key=value,...][@trigger[:key=value,...]]`, repeatable
- Without `@trigger`: indicator values on every candle close
- With `@trigger`: an event only when the condition becomes true
- Indicators: `volume`, `rsi`, `moving_average`, `ma_crossover`, `bollinger_bands`, `macd` (supported values in the [Upbit docs](https://docs.upbit.com/kr/reference/websocket-indicator))
- Candle units (`-i`): `5m`, `15m`, `60m`, `240m`, `1d`. KRW markets only

> [!NOTE]
> Indicator values are sent when a candle closes, so nothing is printed right after subscribing
> Authenticated streams allow 5 concurrent connections per pocket, per endpoint

## Lending

Borrow coins against your holdings with [Upbit Lending](https://docs.upbit.com/kr/reference/lending-overview)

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

| Topic | Behavior |
|-------|----------|
| Target | `repay`, `add-collateral`, `show` take a borrowed asset (`BTC`) or a uuid; omit it when exactly one lending is ongoing |
| New vs. more | `borrow` with collateral (`-C`) is a new lending; without it, it borrows more on the ongoing one (expiry not extended) |
| Processing | Accepted first, processed asynchronously. Waits for the result by default; `--no-wait` returns the acceptance response |
| Confirmation | Write commands ask before running (default: no) |
| Repayment | `--amount` partial, `--full` everything, `--with-collateral` in full by selling collateral |

> [!WARNING]
> If no response arrives, rerunning may duplicate the borrow or repayment. Check `lending status --id` with the printed identifier first
> Once collateral is added, that lending can never borrow more. `repay --with-collateral` sells collateral on the market, charges an extra fee, and cannot be undone
> Upbit sends no LTV alerts. Collateral is liquidated when LTV reaches the liquidation threshold, so check `lending list` regularly

## Pockets

Compartments inside one Upbit account for separating assets by purpose: one main pocket by default, up to 5 sub-pockets

```bash
upbit pocket list                                        # pockets and their UUIDs
upbit pocket balance <uuid>                              # sub-pocket balance
upbit pocket apikeys                                     # API keys per pocket
upbit pocket transfer send <to> KRW 100000               # from this key's pocket to another pocket
upbit pocket universal send <from> <to> KRW 100000       # between any two pockets, with a main-pocket key
upbit pocket transfer list                               # transfer history
```

- `buy`, `sell`, `balance`, `order`, etc. act on the pocket the key was issued for; to trade in another pocket, run with that pocket's key
- Rate limits and the authenticated WebSocket connection limit apply per pocket
- Sub-pockets cannot deposit from or withdraw to external addresses; `lending` is main-pocket only

## Candle cache

```bash
upbit candle KRW-BTC --from 2025-01-01             # auto-pagination, SQLite cache
upbit candle KRW-BTC --from 2025-01-01 --no-cache  # bypass the cache
upbit cache                                        # cache location and size
upbit cache --clear                                # clear the cache
```

Cache location: `$XDG_CONFIG_HOME/upbit/cache` → `~/.config/upbit/cache` (when the directory exists) → `~/.upbit/cache`

## AI agent integration

```bash
curl -sSL https://kyungw00k.dev/upbit/install-skill.sh | sh   # install the agent skill
upbit tool-schema                                              # JSON Schema for all commands
upbit tool-schema buy                                          # one command (with response schema)
```

- Skill install paths: `~/.agents/skills/upbit/` ([agentskills.io](https://agentskills.io)), plus `.claude/skills/upbit/` when Claude Code is present
- Skill source: [docs/skill.md](docs/skill.md)
- Claude Code plugin

```
/plugin marketplace add kyungw00k/skills
/plugin install cli-tools@kyungw00k-skills
```

### MCP server

`upbit mcp` serves the same commands over MCP stdio. Tool names match the CLI (`upbit_ticker`, `upbit_buy`)

```bash
claude mcp add upbit -- upbit mcp                                # register read-only (Claude Code)
claude mcp add upbit -- upbit mcp --allow-write                  # plus order tools
claude mcp add upbit -- upbit mcp --allow-write=order,lending    # plus lending tools
claude mcp add upbit -- "$(command -v upbit)" mcp                # when the client PATH differs from the shell
claude mcp add upbit -- ~/.local/bin/upbit mcp                   # not on the shell PATH either: use the install path
npx @modelcontextprotocol/inspector upbit mcp                    # inspect tools and prompts
```

- Keys pass only through the server process environment: `export UPBIT_ACCESS_KEY=... UPBIT_SECRET_KEY=...` in the shell that launches the client. Avoid registration styles that leave keys in the client config file
- The MCP client may launch the server with a different PATH than the shell, so an absolute path may be needed. Install locations: install script and `make install` → `~/.local/bin/upbit`, Homebrew → `/opt/homebrew/bin/upbit` (`/usr/local/bin/upbit` on Intel)
- Without keys only the seven market data tools are registered; with keys, account tools are added
- Write tools are not registered by default. `--allow-write` enables a group: `order` (default when the value is omitted), `lending`, `pocket`, `deposit`
- Withdrawal execution and cancellation are never exposed over MCP; run them from the CLI. Withdrawal list and detail lookups (`upbit_withdraw_list`, `upbit_withdraw_show`) are registered with a key
- A write tool executes on the second call. The first returns a preview and a `confirm_token` without executing anything; after the user approves, repeat the same call with the token. Tokens last 5 minutes, are single use, and order prices and volumes are fixed to the values shown in the preview

Prompts (Claude Code exposes them as `/mcp__upbit__market_brief`):

| Prompt | Task | Registered |
|---|---|---|
| `market_brief` | Price, trend, spread briefing for chosen markets | always |
| `portfolio_review` | Holdings valuation, profit/loss, buying power | key set |
| `exit_levels` | Stop-loss and take-profit from the average buy price | key set |
| `lending_check` | Lending positions ranked by liquidation risk | key set |
| `order_prepare` | One order: check, preview, execute after approval | order group |
| `split_order` | Evenly spaced limit orders across a price range | order group |
| `open_orders_cleanup` | List open orders, cancel the chosen ones | order group |

> [!IMPORTANT]
> The preview approval belongs to the user. Never let the agent confirm on the user's behalf

Design details: [docs/mcp-design.md](docs/mcp-design.md); server-provided rules: the Agent rules section of [docs/skill.md](docs/skill.md)

## Go module

```bash
go get github.com/kyungw00k/upbit
```

```go
package main

import (
	"context"
	"fmt"

	"github.com/kyungw00k/upbit/api"
	"github.com/kyungw00k/upbit/api/exchange"
	"github.com/kyungw00k/upbit/api/quotation"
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

| Package | Import path | Contents |
|---------|-------------|----------|
| API client | `github.com/kyungw00k/upbit/api` | HTTP client with JWT auth, rate limiting, auto-retry |
| Quotation | `github.com/kyungw00k/upbit/api/quotation` | Ticker, candle, orderbook, trades, markets |
| Exchange | `github.com/kyungw00k/upbit/api/exchange` | Accounts, orders |
| Lending | `github.com/kyungw00k/upbit/api/lending` | Availability, borrow, repay, history |
| Wallet | `github.com/kyungw00k/upbit/api/wallet` | Deposits, withdrawals, travel rule verification |
| Pocket | `github.com/kyungw00k/upbit/api/pocket` | Pocket list, balances, API keys, transfers between pockets |
| WebSocket | `github.com/kyungw00k/upbit/api/websocket` | Real-time streams with auto-reconnect |
| Types | `github.com/kyungw00k/upbit/types` | Data models (Ticker, Candle, Order, Lending, ...) |
| Rate limit | `github.com/kyungw00k/upbit/ratelimit` | Per-group token buckets |
| Retry | `github.com/kyungw00k/upbit/retry` | Exponential backoff retry policy |

## Structure

```
cmd/upbit
   └─ internal/cli (cobra commands)
        ├─ api/{quotation,exchange,lending,wallet,pocket}
        │     └─ api.Client (JWT, ratelimit, retry) ──→ Upbit REST API
        ├─ api/websocket ──→ Upbit WebSocket (public, private, info)
        ├─ internal/output (table, json, jsonl, csv)
        ├─ internal/tui (Bubble Tea screens)
        └─ internal/cache (SQLite candle cache, market list cache)
```

| Path | Contents |
|------|----------|
| `cmd/upbit` | Entry point |
| `internal/cli` | Command definitions, argument handling, `tool-schema` |
| `api` | HTTP client and per-API subpackages |
| `types` | Request and response models |
| `ratelimit`, `retry` | Rate limiting, retry policy |
| `internal/i18n` | Korean and English messages |
| `docs` | Skill source, trading guide, landing pages, mirrored Upbit docs (`docs/upbit-api`) |
| `scripts` | Docs sync, demo recording |

## Build and release

```bash
make build     # bin/upbit
make install   # ~/.local/bin/upbit
make test      # go test ./... -v
make lint      # go vet ./...
```

- Requires Go 1.25 or later
- Release: push to `main` → go-semantic-release picks the version from commit messages → goreleaser publishes binaries and the Homebrew formula
- Versioning: `feat:` minor, `fix:` patch, `docs:` and the like produce no release
- Docs sync: a daily job (00:00 UTC) checks the Upbit docs for changes and opens a PR (`sync-upbit-docs` workflow)
- Landing pages and the skill source: deployed to GitHub Pages when `docs/**` changes

| Environment variable | Purpose | Secret |
|----------------------|---------|--------|
| `UPBIT_ACCESS_KEY` | API access key | Yes |
| `UPBIT_SECRET_KEY` | API secret key | Yes |
| `LC_ALL`, `LC_MESSAGES`, `LANG` | Display language (Korean when it starts with `ko`) | No |
| `XDG_CONFIG_HOME` | Base path for the cache directory | No |

## Docs

- [Trading guide](docs/trading.md): order types, percentage orders, price keywords, reserved orders
- [Agent skill](docs/skill.md): per-command parameter tables and examples
- [Upbit Developer Center](https://docs.upbit.com/kr): the API reference
- [Releases](https://github.com/kyungw00k/upbit/releases): changes per version
- Candlestick chart inspired by [cli-candlestick-chart](https://github.com/Julien-R44/cli-candlestick-chart)
