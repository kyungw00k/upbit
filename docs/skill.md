---
name: upbit
description: "Upbit exchange CLI — market data, trading, lending (borrow coins), deposits/withdrawals, pockets, real-time streams (ticker, orderbook, announcements, indicators). Trigger: crypto price, trading, Upbit, buy/sell, candle, orderbook, lending, pocket."
---

# Upbit CLI

AI-native CLI for Upbit cryptocurrency exchange. All commands output JSON in non-TTY mode.

> **Disclaimer**: This is an unofficial tool. Orders, withdrawals, transfers, and lending requests act on real assets and may be irreversible. Neither the authors nor this skill are responsible for investment losses or any other damage from its use. Always confirm amounts and targets with the user before running a write command.

## Authentication

```bash
export UPBIT_ACCESS_KEY=your_key
export UPBIT_SECRET_KEY=your_secret
```

Market data commands work without authentication.

- **The API key decides the pocket.** Commands act on the pocket the key was issued for (main pocket or one sub-pocket); there is no pocket flag.
- Permissions are per key: `lending` needs a main-pocket key with the lending permission; `pocket list/balance/apikeys/universal` need a main-pocket key with the pocket-management permission; `[out_of_scope]` means the key lacks the permission.
- `watch announcement` and `watch indicator` only need a valid key (no specific permission).
- Write commands (`buy`, `sell`, `order cancel/replace`, `withdraw request`, `pocket ... send`, `lending borrow/repay/add-collateral`) ask for confirmation; in non-TTY mode they do nothing unless `--force` is given.

## Commands

### Market Data (no auth)

#### `upbit ticker`
View current price

| Param | Type | Description |
|-------|------|-------------|
| `market` | array | Market code (e.g. KRW-BTC, KRW-ETH) |
| `quote` | string | View all prices by quote currency (e.g. KRW, BTC, USDT) |

Response: `acc_trade_price_24h`, `acc_trade_volume_24h`, `change`, `change_price`, `change_rate`, `high_price`...

#### `upbit candle`
View candles

| Param | Type | Description |
|-------|------|-------------|
| `asc` | boolean | Sort oldest first (default) |
| `count` | integer | Number of results |
| `desc` | boolean | Sort newest first |
| `force` | boolean | Skip confirmation prompt |
| `from` | string | Start time (e.g. 2025-01-01, 2025-01-01T09:00:00+09:00) |
| `interval` | string | Candle interval (1s, 1m, 3m, 5m, 10m, 15m, 30m, 60m, 240m, 1d, 1w, 1M, 1y) |
| `market` | string | Market code (e.g. KRW-BTC) |
| `no-cache` | boolean | Skip cache |

Response: `candle_acc_trade_price`, `candle_acc_trade_volume`, `candle_date_time_kst`, `candle_date_time_utc`, `high_price`, `low_price`...

#### `upbit market`
List markets

| Param | Type | Description |
|-------|------|-------------|
| `quote` | string | Quote currency filter (KRW, BTC, USDT) |

Response: `english_name`, `korean_name`, `market`

#### `upbit orderbook`
View orderbook

| Param | Type | Description |
|-------|------|-------------|
| `market` | array | Market code (e.g. KRW-BTC) |

Response: `market`, `orderbook_units`, `total_ask_size`, `total_bid_size`

#### `upbit trades`
View recent trades

| Param | Type | Description |
|-------|------|-------------|
| `count` | integer | Number of results |
| `market` | string | Market code (e.g. KRW-BTC) |

Response: `ask_bid`, `market`, `trade_price`, `trade_timestamp`, `trade_volume`

#### `upbit tick-size`
View tick size

| Param | Type | Description |
|-------|------|-------------|
| `market` | array | Market code (e.g. KRW-BTC, KRW-ETH) **(req)** |

Response: `market`, `quote_currency`, `tick_size`

#### `upbit orderbook-levels`
View orderbook level units

| Param | Type | Description |
|-------|------|-------------|
| `market` | array | Market code (e.g. KRW-BTC, KRW-ETH) **(req)** |

### Trading (auth required)

#### Order Types & Fees

| Flags | Order Type | Fee |
|-------|-----------|-----|
| `-p` + `-V` | Limit order | 0.05% |
| `-t` | Market buy (total amount) | 0.05% |
| `-V` (sell only) | Market sell | 0.05% |
| `--best` + `-V` | Best price limit order | 0.05% |
| `--watch` + `-p` + `-V` | Reserved limit order (triggers at watch price) | 0.139% |

#### Percentage Orders

Volume (`-V`) and total (`-t`) accept percentages (e.g. `50%`, `100%`).
- **Buy**: fee is auto-deducted. Formula: `available × ratio ÷ (1 + fee_rate)`
- **Sell**: uses holding balance directly. Formula: `holding × ratio`

#### Price Keywords

`--price` (`-p`) accepts keywords resolved via Ticker API:

| Keyword | Resolves to |
|---------|-------------|
| `now` | Current trade price |
| `open` | Today's opening price |
| `low` | Today's low price |
| `high` | Today's high price |

Keywords and percentages can be combined: `-p now -V 50%`

#### Time in Force (`--tif`)

| TIF | Description |
|-----|-------------|
| *(default)* | GTC — remains until filled or cancelled |
| `ioc` | Immediate or Cancel — fills available, cancels rest |
| `fok` | Fill or Kill — fills entirely or cancels entirely |
| `post_only` | Maker only — cancels if would take immediately |

TIF works with limit and best orders. Market and reserved orders use GTC only.

#### `upbit buy`
Place buy order

| Param | Type | Description |
|-------|------|-------------|
| `market` | string | Market code to buy (e.g. KRW-BTC) **(req)** |
| `price` | string | Order price (number or keyword: now/open/low/high) |
| `volume` | string | Order volume (supports percentage like 50%) |
| `total` | string | Order total for market buy (supports percentage like 50%) |
| `best` | boolean | Best price limit order |
| `watch` | string | Reserved order watch price (triggers when reached) |
| `tif` | string | Time in Force (ioc, fok, post_only) |
| `smp` | string | Self-trade prevention (cancel_maker, cancel_taker, reduce, none; defaults to cancel_maker) |
| `id` | string | Client-specified order identifier |
| `test` | boolean | Test order (no actual execution) |
| `force` | boolean | Skip confirmation prompt |

Response: `created_at`, `executed_volume`, `market`, `ord_type`, `price`, `remaining_volume`...

#### `upbit sell`
Place sell order

| Param | Type | Description |
|-------|------|-------------|
| `market` | string | Market code to sell (e.g. KRW-BTC) **(req)** |
| `price` | string | Order price (number or keyword: now/open/low/high) |
| `volume` | string | Order volume (supports percentage like 50%) |
| `best` | boolean | Best price limit order |
| `watch` | string | Reserved order watch price (triggers when reached) |
| `tif` | string | Time in Force (ioc, fok, post_only) |
| `smp` | string | Self-trade prevention (cancel_maker, cancel_taker, reduce, none; defaults to cancel_maker) |
| `id` | string | Client-specified order identifier |
| `test` | boolean | Test order (no actual execution) |
| `force` | boolean | Skip confirmation prompt |

Response: `created_at`, `executed_volume`, `market`, `ord_type`, `price`, `remaining_volume`...

#### `upbit balance`
View account balance

| Param | Type | Description |
|-------|------|-------------|
| `currency` | string | Currency code to query (e.g. KRW, BTC) |

Response: `avg_buy_price`, `balance`, `currency`, `eval_krw`, `locked`

#### `upbit order list`
List orders

| Param | Type | Description |
|-------|------|-------------|
| `closed` | boolean | Show closed orders |
| `count` | integer | Number of results |
| `market` | string | Market filter (e.g. KRW-BTC) |
| `page` | integer | Page number |

Response: `created_at`, `executed_volume`, `market`, `ord_type`, `price`, `remaining_volume`...

#### `upbit order show`
View order details

| Param | Type | Description |
|-------|------|-------------|
| `id` | boolean | Query by identifier (instead of UUID) |
| `uuid` | array | Order/deposit/withdrawal UUID **(req)** |

Response: `created_at`, `executed_volume`, `market`, `ord_type`, `price`, `remaining_volume`...

#### `upbit order cancel`
Cancel order

| Param | Type | Description |
|-------|------|-------------|
| `all` | boolean | Cancel all pending orders |
| `force` | boolean | Skip confirmation prompt |
| `market` | string | Market filter (use with --all) |
| `uuid` | string | UUID to cancel |

#### `upbit order replace`
Replace order (cancel and re-order)

| Param | Type | Description |
|-------|------|-------------|
| `force` | boolean | Skip confirmation prompt |
| `ord-type` | string | Order type (limit, best) |
| `price` | string | New order price |
| `uuid` | string | Order UUID to replace **(req)** |
| `volume` | string | New order volume |

#### `upbit order chance`
View order chance by market

| Param | Type | Description |
|-------|------|-------------|
| `market` | string | Market code for order chance (e.g. KRW-BTC) **(req)** |

### Lending (auth required: main-pocket key with the `lending` permission)

Borrow coins against collateral (KRW or supported assets). The account must have agreed to Upbit's lending terms (`[not_agreed_term]` otherwise).

- **Target**: `repay`, `add-collateral`, `show` take `target` = borrowed asset (`BTC`) or lending uuid; omit it when exactly one lending is ongoing.
- **borrow**: with `collateral` it is a NEW lending (a test request runs first for the estimated LTV); without `collateral` it borrows MORE on the ongoing lending for that asset (same collateral, expiry not extended). `test` only works with `collateral`.
- **repay**: exactly one of `amount` (partial), `full`, `with-collateral`. `full` settles the borrowing fee from collateral and returns the rest. `with-collateral` sells collateral on the market to repay in full — extra fee, irreversible.
- **add-collateral**: only assets used when the lending was created; once collateral is added, that lending can never borrow more.
- **Asynchronous**: write requests are accepted first, then processed. The command waits for `done`/`failed` by default (`no-wait` returns the acceptance response).
- **No response / timeout / 5xx**: do NOT rerun — it may duplicate the request. Check `upbit lending status --id <identifier>` first (the identifier is auto-generated and printed).
- **LTV**: values are ratios (`0.85` = 85%). Upbit sends no LTV alerts; collateral is liquidated when `current_ltv` reaches `liquidation_ltv`. Check `upbit lending list` regularly.

#### `upbit lending chance`
Borrowable assets, collateral rules, and account limits

#### `upbit lending borrow`
Borrow coins (new lending / borrow more on an existing one)

| Param | Type | Description |
|-------|------|-------------|
| `amount` | string | Amount (to borrow / to repay, up to 8 decimals) |
| `collateral` | array | Collateral CURRENCY:AMOUNT (repeat or comma-separate, e.g. KRW:1500000,ETH:0.2) |
| `currency` | string | Asset to borrow (e.g. BTC). When borrowing more, the uuid of the ongoing lending is also accepted **(req)** |
| `force` | boolean | Skip confirmation prompt |
| `id` | string | Request identifier (auto-generated if omitted); use it to look up the result if no response arrives |
| `no-wait` | boolean | Print the acceptance response without waiting for completion |
| `test` | boolean | Run the lending test only (estimated LTV, nothing is borrowed) |

#### `upbit lending repay`
Repay borrowed coins (partial / full / with collateral)

| Param | Type | Description |
|-------|------|-------------|
| `amount` | string | Amount (to borrow / to repay, up to 8 decimals) |
| `force` | boolean | Skip confirmation prompt |
| `full` | boolean | Repay the full remaining amount |
| `id` | string | Request identifier (auto-generated if omitted); use it to look up the result if no response arrives |
| `no-wait` | boolean | Print the acceptance response without waiting for completion |
| `target` | string | Target lending: borrowed asset (e.g. BTC) or uuid. Optional when exactly one lending is ongoing |
| `with-collateral` | boolean | Repay in full by selling collateral (fee applies, irreversible) |

#### `upbit lending add-collateral`
Add collateral to an ongoing position (lowers LTV)

| Param | Type | Description |
|-------|------|-------------|
| `collateral` | array | Collateral CURRENCY:AMOUNT (repeat or comma-separate, e.g. KRW:1500000,ETH:0.2) |
| `force` | boolean | Skip confirmation prompt |
| `id` | string | Request identifier (auto-generated if omitted); use it to look up the result if no response arrives |
| `no-wait` | boolean | Print the acceptance response without waiting for completion |
| `target` | string | Target lending: borrowed asset (e.g. BTC) or uuid. Optional when exactly one lending is ongoing |

#### `upbit lending list`
List lendings (default: ongoing, --closed: closed)

| Param | Type | Description |
|-------|------|-------------|
| `closed` | boolean | List closed lendings |
| `count` | integer | Number of results |
| `currency` | string | Filter by borrowed asset (e.g. BTC) |
| `cursor` | string | Next page cursor |
| `from` | string | Start time (ISO 8601 or ms, by creation time, --closed only) |
| `to` | string | End time (ISO 8601 or ms, by creation time, 30-day window max, --closed only) |

#### `upbit lending show`
Lending details (current LTV, fees) / transaction history

| Param | Type | Description |
|-------|------|-------------|
| `count` | integer | Number of results |
| `cursor` | string | Next page cursor |
| `entries` | boolean | Include transaction entries (with --history) |
| `history` | boolean | Show transaction history |
| `target` | string | Target lending: borrowed asset (e.g. BTC) or uuid. Optional when exactly one lending is ongoing |

#### `upbit lending status`
Result of a borrow/repay/etc. request

| Param | Type | Description |
|-------|------|-------------|
| `id` | string | Look up by the identifier given at request time instead of request_uuid |
| `request_uuid` | string | request_uuid from the acceptance response (either this or --id) |

### Deposits & Withdrawals (auth required)

#### `upbit wallet`
View wallet service status

#### `upbit deposit list`
List deposits

| Param | Type | Description |
|-------|------|-------------|
| `count` | integer | Number of results |
| `currency` | string | Currency code filter (e.g. BTC, KRW) |
| `page` | integer | Page number |
| `state` | string | Deposit state filter (PROCESSING, ACCEPTED, CANCELLED, REJECTED, TRAVEL_RULE_SUSPECTED, REFUNDING, REFUNDED; WAITING_DEPOSIT from 2027-01-14). Deposits whose `required_action` is `submit_travel_rule` need `travelrule verify-uuid` |

#### `upbit deposit show`
View deposit details

| Param | Type | Description |
|-------|------|-------------|
| `uuid` | string | Order/deposit/withdrawal UUID **(req)** |

#### `upbit deposit address create`
Request deposit address creation

| Param | Type | Description |
|-------|------|-------------|
| `currency` | string | Asset to create a deposit address for (e.g. BTC) **(req)** |
| `net-type` | string | Network type (default: same as currency) |

#### `upbit withdraw list`
List withdrawals

| Param | Type | Description |
|-------|------|-------------|
| `count` | integer | Number of results |
| `currency` | string | Currency code filter (e.g. BTC, KRW) |
| `page` | integer | Page number |
| `state` | string | Withdrawal state filter (WAITING, PROCESSING, DONE, FAILED, CANCELLED, REJECTED) |

#### `upbit withdraw show`
View withdrawal details

| Param | Type | Description |
|-------|------|-------------|
| `uuid` | string | Order/deposit/withdrawal UUID **(req)** |

#### `upbit withdraw request`
Request withdrawal

| Param | Type | Description |
|-------|------|-------------|
| `amount` | string | Withdrawal amount (required) |
| `currency` | string | Currency code to withdraw (e.g. BTC, KRW) **(req)** |
| `force` | boolean | Skip confirmation prompt |
| `net-type` | string | Network type (default: same as currency) |
| `secondary-address` | string | Secondary address (tag/memo) |
| `to` | string | Recipient address (required for digital assets) |
| `two-factor` | string | 2FA method (kakao, naver, hana) — KRW only |
| `tx-type` | string | Transaction type (default, internal) |

#### `upbit withdraw cancel`
Cancel withdrawal

| Param | Type | Description |
|-------|------|-------------|
| `force` | boolean | Skip confirmation prompt |
| `uuid` | string | UUID to cancel **(req)** |

#### `upbit travelrule vasps`
List travel rule supported exchanges

#### `upbit travelrule verify-txid`
Travel rule verification by TxID

| Param | Type | Description |
|-------|------|-------------|
| `currency` | string | Currency code (e.g. ETH) (required) |
| `net-type` | string | Network identifier (e.g. ETH) (required) |
| `txid` | string | Deposit transaction ID **(req)** |
| `vasp` | string | Counterparty exchange UUID (required) |

#### `upbit travelrule verify-uuid`
Travel rule verification by UUID

| Param | Type | Description |
|-------|------|-------------|
| `deposit-uuid` | string | Deposit UUID (see deposit list) **(req)** |
| `vasp` | string | Counterparty exchange UUID (required) |

### Pockets (auth required)

A pocket is a compartment inside one Upbit account: one main pocket plus up to 5 sub-pockets.
**The API key decides the pocket**: `buy`, `sell`, `balance`, `order`, etc. always act on the pocket the key was issued for — there is no pocket flag. To act on another pocket, use that pocket's key.
Pocket UUIDs are only needed by the commands below. `pocket list/balance/apikeys/universal` need a main-pocket key with the pocket-management permission; `pocket transfer` is for sub-pocket keys with the asset-transfer permission.

#### `upbit pocket list`
List pockets

#### `upbit pocket balance`
Show sub-pocket balance

| Param | Type | Description |
|-------|------|-------------|
| `uuid` | string | Pocket UUID (see pocket list) **(req)** |

#### `upbit pocket apikeys`
List API keys per pocket

| Param | Type | Description |
|-------|------|-------------|
| `include-expired` | boolean | include expired API keys |
| `uuid` | array | Pocket UUIDs (all pockets if omitted) |

#### `upbit pocket transfer send`
Send assets to another pocket

| Param | Type | Description |
|-------|------|-------------|
| `amount` | string | Amount to transfer **(req)** |
| `currency` | string | Asset to transfer (e.g. KRW, BTC) **(req)** |
| `force` | boolean | Skip confirmation prompt |
| `id` | string | transfer identifier |
| `to` | string | Destination pocket UUID **(req)** |

#### `upbit pocket transfer list`
List pocket transfer history

| Param | Type | Description |
|-------|------|-------------|
| `currency` | string | Currency code filter (e.g. BTC, KRW) |
| `direction` | string | transfer direction filter (`in` or `out`) |
| `limit` | integer | result limit |
| `states` | array | state filter (comma-separated, e.g. WAIT,OK) |

#### `upbit pocket universal send`
Send main-pocket assets

| Param | Type | Description |
|-------|------|-------------|
| `amount` | string | Amount to transfer **(req)** |
| `currency` | string | Asset to transfer (e.g. KRW, BTC) **(req)** |
| `force` | boolean | Skip confirmation prompt |
| `from` | string | Source pocket UUID **(req)** |
| `id` | string | transfer identifier |
| `to` | string | Destination pocket UUID **(req)** |

#### `upbit pocket universal list`
List main-pocket transfer history

| Param | Type | Description |
|-------|------|-------------|
| `currency` | string | Currency code filter (e.g. BTC, KRW) |
| `from` | string | sender pocket UUID or 'main' |
| `limit` | integer | result limit |
| `states` | array | state filter (comma-separated, e.g. WAIT,OK) |
| `to` | string | receiver pocket UUID or 'main' |

### Real-time WebSocket

#### `upbit watch ticker`
Real-time ticker stream

| Param | Type | Description |
|-------|------|-------------|
| `market` | array | Market code (e.g. KRW-BTC, KRW-ETH) **(req)** |

#### `upbit watch orderbook`
Real-time orderbook stream

| Param | Type | Description |
|-------|------|-------------|
| `market` | array | Market code (e.g. KRW-BTC) **(req)** |

#### `upbit watch trade`
Real-time trade stream

| Param | Type | Description |
|-------|------|-------------|
| `market` | array | Market code (e.g. KRW-BTC, KRW-ETH) **(req)** |

#### `upbit watch candle`
Real-time candle stream

| Param | Type | Description |
|-------|------|-------------|
| `interval` | string | Candle unit (1s, 1m, 3m, 5m, 10m, 15m, 30m, 60m, 240m) |
| `market` | array | Market code (e.g. KRW-BTC) **(req)** |

#### `upbit watch my-order`
Real-time my orders stream (auth required)

| Param | Type | Description |
|-------|------|-------------|
| `market` | array | Market code (e.g. KRW-BTC, KRW-ETH) |

#### `upbit watch my-asset`
Real-time my assets stream (auth required)

#### `upbit watch announcement`
Real-time announcement stream (auth required)

| Param | Type | Description |
|-------|------|-------------|
| `body` | boolean | Include announcement body (Markdown) |
| `category` | array | Announcement categories (notice, trade, wallet, maintenance, digital_asset, nft, service, event; default all) |

#### `upbit watch indicator`
Real-time technical indicator values and signal events (auth required)

| Param | Type | Description |
|-------|------|-------------|
| `indicator` | array | Indicator spec, repeatable (e.g. rsi:period=14, rsi:period=14@overbought:threshold=70) |
| `interval` | string | Candle unit for indicator calculation (5m, 15m, 60m, 240m, 1d) |
| `market` | array | Market code (e.g. KRW-BTC, KRW-ETH) **(req)** |

### Utilities

#### `upbit api-keys`
List API keys

| Param | Type | Description |
|-------|------|-------------|
| `all` | boolean | Show all including expired |

#### `upbit cache`
Cache management

| Param | Type | Description |
|-------|------|-------------|
| `clear` | boolean | Clear cache |
| `force` | boolean | Skip confirmation prompt |

#### `upbit update`
Check and install latest version

| Param | Type | Description |
|-------|------|-------------|
| `check` | boolean | Check only, don't download |

## Output

- Non-TTY: JSON (automatic)
- `-o json/csv/jsonl/table`
- `--json field1,field2` for field selection

## Examples

```bash
# Market data
upbit ticker KRW-BTC -o json              # BTC price
upbit candle KRW-BTC -i 1d --from 2025-01-01 -o csv  # historical candles

# Trading — basic
upbit buy KRW-BTC -p 100000000 -V 0.001 --force      # limit buy
upbit sell KRW-BTC -V 0.001                           # market sell

# Trading — percentage & keywords
upbit buy KRW-BTC -p now -V 50%           # limit buy at current price, 50% of balance
upbit buy KRW-BTC -t 100%                 # market buy with full KRW balance
upbit sell KRW-BTC -V 100%                # market sell entire holding
upbit sell KRW-BTC -p high -V 50%         # limit sell 50% at today's high

# Trading — best price & reserved
upbit buy KRW-BTC -V 0.001 --best --tif ioc           # best price IOC buy
upbit sell KRW-BTC --watch 55000000 -p 54500000 -V 0.001  # reserved sell

# Portfolio
upbit balance -o json                      # portfolio with KRW eval
upbit order list -o json                   # open orders

# Lending
upbit lending chance -o json                                   # borrowable assets, limits
upbit lending borrow BTC --amount 0.01 -C KRW:1500000 --test   # estimated LTV only, nothing borrowed
upbit lending list -o json                                     # ongoing lendings with current LTV
upbit lending repay --full --force                             # repay the only ongoing lending in full

# Pockets
upbit pocket list -o json                                      # pocket UUIDs
upbit pocket balance <pocket-uuid> -o json                     # sub-pocket balance (main-pocket key)

# Real-time (JSON Lines when piped)
upbit watch announcement -c trade,wallet
upbit watch indicator KRW-BTC -i 5m -I rsi:period=14 -I rsi:period=14@overbought:threshold=70
```

## MCP

When the client speaks MCP, run this CLI as the server instead of calling commands one by one:
`upbit mcp` registers the same tools under the same names (`upbit_ticker`, `upbit_buy`, ...) plus
task prompts (`market_brief`, `portfolio_review`, `split_order`, ...).

```bash
claude mcp add upbit -- upbit mcp
```

The server reads UPBIT_ACCESS_KEY and UPBIT_SECRET_KEY from its environment. Write tools stay
unregistered until `--allow-write` names a group (order, lending, pocket, deposit). Withdrawal
execution and cancellation are never exposed (run them from the CLI); withdrawal list and detail
lookups (`upbit_withdraw_list`, `upbit_withdraw_show`) are read-only tools available with a key.
The first write call only returns a preview plus a single-use `confirm_token` — see the Agent
rules below and the repository README for details.

## Agent rules

The MCP server (`upbit mcp`) builds its `instructions` from the blocks marked `<!-- mcp:... -->`
below, so CLI skill users and MCP clients follow the same rules. The `auth` block applies when
UPBIT_ACCESS_KEY and UPBIT_SECRET_KEY are set, `noauth` when either is missing, and `write` only
when a write tool group is enabled with a key.

<!-- mcp:base -->
Upbit exchange tools (unofficial). Reply in the user's language.
- Markets are QUOTE-BASE: KRW-BTC, BTC-ETH, USDT-XRP. "BTC" or "비트코인" alone means the KRW market.
  Map names with upbit_market (korean_name, english_name) when unsure.
- Price now: upbit_ticker. Depth: upbit_orderbook. History: upbit_candle (count <= 1000).
- Tool errors start with a tag: [auth] key missing, invalid or lacking permission (do not retry);
  [rate_limit] wait a few seconds then retry once; [invalid] fix the arguments; [error] report as is.
- "not executed" means nothing happened.
- Present data, not investment advice. Orders and transfers move real assets.
<!-- mcp:auth -->
- Profit: upbit_balance gives avg_buy_price; compare with upbit_ticker trade_price. Fees not included.
- Buying power and minimum order: upbit_order_chance.
- The API key decides the pocket. There is no pocket argument. [out_of_scope] means the key lacks
  that permission; tell the user which one.
<!-- mcp:noauth -->
- No API key is set, so only market data tools exist. For account tools the user must set
  UPBIT_ACCESS_KEY and UPBIT_SECRET_KEY in this server's env and restart it.
<!-- mcp:write -->
- Write tools run in two calls. Call 1 (no confirm_token) returns a PREVIEW and a token; nothing
  is executed. Show the preview, get an explicit yes from the user, then repeat the exact same
  call plus confirm_token. Never confirm on the user's behalf. Tokens last 5 min, single use.
- For several orders (split buys, cleanup), preview them all, show one table, ask once, then
  send each call with its own token.
- volume/total accept "50%"; price accepts now/open/low/high. The preview fixes the numbers
  that will run; quote them. Stop-loss/take-profit orders: buy/sell with watch (fee 0.139%).
- Lending writes are asynchronous. On timeout do NOT call again; check upbit_lending_status first.
