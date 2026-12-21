# upbit MCP 서버 설계안

- **상태 :** 설계 확정, 코드 미작성 (2026-12-20). 9절에 결정 사항 정리
- **1차 독자 :** 이 기능을 구현할 개발자
- **2차 독자 :** 쓰기 도구 허용 범위를 정할 저장소 소유자
- **설계 관점 :** Claude Code 같은 MCP 클라이언트에서 대화로 시세 확인, 포트폴리오 점검, 주문을 하는 업비트 개인 투자자

## 1. 요약

- `upbit mcp` 하위 명령으로 MCP(Model Context Protocol) stdio 서버를 띄움
- **도구 목록 :** 기존 `tool-schema` 의 cobra 트리 순회(`collectSchemas`, `buildSchema`)를 재사용해 자동 생성. 노출 여부와 쓰기 구분만 수작업 표(허용 목록)로 관리
- **실행 방식 :** 도구 호출마다 자기 바이너리를 자식 프로세스로 실행(`upbit <명령> ... -o json`)하고 stdout 을 결과로 돌려줌. 명령들이 `os.Stdout` 에 직접 쓰고 전역 플래그 변수를 공유해서 같은 프로세스 안에서 cobra 를 다시 실행하면 MCP 채널이 깨짐(2절 5항)
- **안전 :** 쓰기 도구는 기본 미등록. `upbit mcp --allow-write` 는 주문 그룹만 켜고, 코인빌리기, 포켓, 입금 그룹은 `--allow-write=order,lending` 처럼 이름을 적어야 켜짐. 출금은 MCP 에 노출하지 않음. 켠 도구도 첫 호출은 미리보기와 `confirm_token` 만 돌려주고, 사용자가 승인한 뒤 토큰을 넣은 재호출에서만 실행
- **제외 :** 출금 요청과 취소, `watch *` 스트림, `tool-schema`, `update`, `cache`
- **SDK :** 공식 `github.com/modelcontextprotocol/go-sdk`
- **사용 안내 :** 서버 시작 시 키 유무와 허용 그룹에 따라 instructions 를 조각 단위로 조합해 내려줌. 트레이더가 자주 하는 일을 묶은 prompts 7개 제공(쓰기 3개는 주문 그룹을 켰을 때만). 문안 정본은 `docs/skill.md` 의 표시 구간이고 `go:embed` 로 공유(7절)

```
MCP 클라이언트 (Claude Code 등)
   | JSON-RPC over stdio
upbit mcp  (go-sdk Server, tools/list = 허용 목록 x tool-schema)
   | exec: upbit <명령> <인자> -o json [--test] [--force]   (stdin 없음, non-TTY)
upbit 자식 프로세스  (기존 cobra 명령 그대로)
   | HTTPS + JWT
Upbit Open API
```

## 2. 현재 구조

### 1) 명령 트리

- **진입점 :** `cmd/upbit/main.go` 가 `cli.Execute()` 호출. `api.APIError` 면 `ExitCode()` 로 종료 코드 결정
- **루트 :** `internal/cli/root.go` 의 `rootCmd`. 그룹 5개(`quotation`, `trading`, `wallet`, `realtime`, `util`)
- **전역 플래그 :** `--output/-o` (기본값: `auto`), `--json` (필드 목록). `--force/-f` 는 확인이 있는 명령에만 `AddForceFlag` 로 로컬 등록
- **명령 파일 :** `internal/cli/*.go` 한 파일에 명령 하나. 상위 명령(`order`, `deposit`, `withdraw`, `watch`, `lending`, `pocket`, `travelrule`)은 `RunE` 가 도움말만 출력

### 2) tool-schema

- **위치 :** `internal/cli/tool_schema.go`
- **동작 :** `collectSchemas` 가 rootCmd 를 재귀 순회. 하위 명령이 있는 명령은 건너뛰고 말단만 수집. `help`, `completion`, `tool-schema`, Hidden 제외
- **이름 규칙 :** `upbit_` + 경로를 `_` 로 연결(예: `upbit_order_cancel`, `upbit_tick-size`)
- **파라미터 :** `Use` 의 `<arg>`(필수), `[arg]`(선택), `arg...`(배열)를 `addArgsToSchema` 가 속성으로 변환. 로컬 플래그는 `flagToProperty` 로 타입 매핑. 상속 플래그 중 `output`, `json`, `force` 포함
- **응답 스키마 :** `responseSchemas` 맵에 11개 명령만 수작업 정의(ticker, candle, balance, buy, sell, market, orderbook, trades, order list, order show, tick-size)
- **현재 결과 :** 51개 도구 출력(`go build -o /tmp/upbit ./cmd/upbit && /tmp/upbit tool-schema` 로 확인, 2026-12-20)
- **빠진 명령 :** `deposit address [currency]` 는 하위 명령 `create` 가 있어서 수집되지 않음. MCP 허용 목록에서 별도 처리 필요

### 3) API 클라이언트 계층

| 패키지 | 주요 함수 | 인증 |
|---|---|---|
| `api` | `NewClient`, `Request`, `GenerateToken`, `APIError.ExitCode` | JWT 생성 |
| `api/quotation` | `GetTickers`, `GetCandles`, `GetOrderbooks`, `GetRecentTrades`, `GetMarkets`, `GetTickSizes`, `GetOrderbookLevels` | 불필요 |
| `api/exchange` | `GetAccounts`, `GetAPIKeys`, `GetOrderChance`, `CreateOrder`, `TestOrder`, `CancelOrder`, `BatchCancelOrders`, `GetOrder` | 필요 |
| `api/wallet` | `ListDeposits`, `GetDeposit`, `ListDepositAddresses`, `GetServiceStatus`, `ListWithdrawals`, `GetWithdrawal`, `WithdrawCoin`, `VerifyTravelRuleByTxID`, `VerifyTravelRuleByUUID` | 필요 |
| `api/lending` | `GetChance`, `Test` 외 | 필요 |
| `api/pocket` | `ListPockets`, `SubPocketBalance`, `ListPocketAPIKeys` 외 | 필요 |
| `api/websocket` | `NewWSClient`, `Connect`, `Subscribe`, `ReadMessage` (메시지 구조체 `TickerStream`, `TradeStream`, `OrderbookStream`) | 일부 필요 |

- 요청 제한은 `ratelimit/` 의 `Limiter.Wait`, `UpdateFromHeader` 가 처리. 자식 프로세스 방식이면 호출마다 리미터가 새로 생김(6절 참고)

### 4) 인증과 설정

- **설정 로드 :** `internal/config/config.go` 의 `Load` 가 환경변수 `UPBIT_ACCESS_KEY`, `UPBIT_SECRET_KEY` 만 읽음. 설정 파일 없음
- **클라이언트 생성 :** `internal/cli/root.go` 의 `GetClient`(키 없으면 빈 키), `GetClientE(requireAuth)`(키 없으면 `ErrAuthRequired`)
- **포켓 :** 실행 포켓은 키가 결정. 포켓 선택 옵션 없음
- **권한 표 :** README.md 의 "인증과 권한" 절이 명령별 필요 권한의 정본. 이 문서 3절 표의 인증 열은 그 표를 따름

### 5) 출력과 확인 프롬프트

- **포매터 :** `internal/output/formatter.go` 의 `NewFormatterWithColumns`. `-o auto` 는 TTY 면 표, 아니면 JSON
- **stdout 직접 사용 :** `output/json.go:36`, `output/table.go:35`, `output/csv.go:21`, `cli/lending.go:148`, `cli/order_cancel.go:59`, `cli/orderbook.go:77` 등이 `os.Stdout` 에 바로 씀. stdio MCP 서버 안에서 이 코드를 직접 실행하면 JSON-RPC 스트림에 섞임
- **전역 상태 :** `flagOutput`, `flagJSONFields`, `flagForce` 가 패키지 전역 변수. cobra 플래그 값은 `Execute` 사이에 남아서 같은 프로세스에서 반복 실행하면 이전 호출 값이 새어 들어감
- **확인 :** `internal/output/confirm.go` 의 `Confirm`(빈 입력 Yes), `ConfirmDefaultNo`(빈 입력 No). `force=true` 면 즉시 통과, non-TTY 면 stderr 에 `--force` 필요 메시지 출력 후 false
- 주의: 확인이 거절되면 명령은 `MsgCancelled` 를 stderr 에 쓰고 **종료 코드 0** 으로 끝남(예: `cli/candle.go:124`). 따라서 어댑터는 "종료 코드 0, stdout 비어 있음" 을 미실행으로 판정해야 함
- 주의: `buy`, `sell` 은 `--test` 여도 확인 프롬프트를 먼저 거침(`cli/buy.go:148` 의 `Confirm` 다음에 `:158` 의 `TestOrder`). 미리보기 실행에도 `--force` 가 필요함
- **해석 결과 출력 :** 가격 키워드, 퍼센트, 호가 보정 결과는 stderr 에 한 줄씩 나옴(`MsgPriceKeywordResolved`, `MsgPercentResolved`, `MsgTickAdjusted`). 문구가 로캘에 따라 바뀌므로 서버는 파싱하지 않고 원문 그대로 전달
- **종료 코드 :** `api/errors.go:43` 기준 2(401, 403 인증), 3(429 요청 제한), 4(400, 422 입력 오류), 1(그 외)

## 3. 노출할 MCP 도구

- **이름 :** tool-schema 이름을 그대로 사용(`upbit_ticker` 등). 스킬 문서와 같은 이름이라 학습 비용 없음
- **공통 처리 :** `output`, `json`, `force` 파라미터는 MCP 스키마에서 제거. 서버가 `-o json` 을 항상 붙이고 `--force` 는 5절 확인 절차 안에서만 붙임. 쓰기 도구에는 `confirm_token`(선택, 문자열) 파라미터를 추가
- **구분 :** 읽기(상태 변경 없음), 쓰기(상태 변경, 자금 이동 없음), 자금(자산 이동 또는 주문)
- **키 없음 :** 2항, 3항 도구는 등록하지 않음(9절 Q3)

### 1) 시세 (인증 불필요, 읽기)

| 도구 | CLI 명령 | API 함수 | 입력 요지 |
|---|---|---|---|
| `upbit_ticker` | `ticker` | `quotation.GetTickers`, `GetAllTickers` | `market[]`, `quote` |
| `upbit_orderbook` | `orderbook` | `quotation.GetOrderbooks` | `market[]` |
| `upbit_orderbook-levels` | `orderbook-levels` | `quotation.GetOrderbookLevels` | `market` (필수) |
| `upbit_trades` | `trades` | `quotation.GetRecentTrades` | `market`, `count` |
| `upbit_candle` | `candle` | `quotation.GetCandles`, `GetCandlesAll` | `market`, `interval`, `count`, `from`, `asc/desc`, `no-cache` |
| `upbit_market` | `market` | `quotation.GetMarkets` | `quote` |
| `upbit_tick-size` | `tick-size` | `quotation.GetTickSizes` | `market` (필수) |

- `upbit_market` 결과에 `korean_name`, `english_name` 이 있어서 "비트코인", "리플" 같은 이름을 마켓 코드로 바꾸는 데 씀
- `upbit_candle` 의 `count` 는 1,000 이하만 받음(API 호출 5회). 넘으면 실행 없이 `[invalid]` 로 반환. `from` 은 허용하되 CLI 추정 호출 수가 10회 이상이면 CLI 가 확인을 요구하고(`cli/candle.go:117`) MCP 는 `force` 를 붙이지 않으므로 미실행으로 끝남. 이때 결과 문장에 기간이나 간격을 줄이라고 안내(9절 Q4)

### 2) 계정 조회 (인증 필요, 읽기)

| 도구 | CLI 명령 | 필요 권한 | 입력 요지 |
|---|---|---|---|
| `upbit_balance` | `balance` | 자산조회 | `currency` |
| `upbit_api-keys` | `api-keys` | 유효한 키 | `all` |
| `upbit_wallet` | `wallet` | 유효한 키 | 없음 |
| `upbit_order_list` | `order list` | 주문조회 | `market`, `closed`, `count`, `page` |
| `upbit_order_show` | `order show` | 주문조회 | `uuid` (필수), `id` |
| `upbit_order_chance` | `order chance` | 주문조회 | `market` (필수) |
| `upbit_deposit_list` | `deposit list` | 입금조회 | `currency`, `state`, `count`, `page` |
| `upbit_deposit_show` | `deposit show` | 입금조회 | `uuid` (필수) |
| `upbit_deposit_address` | `deposit address` | 입금조회 | `currency` (tool-schema 미수집, 수작업 추가) |
| `upbit_withdraw_list` | `withdraw list` | 출금조회 | `currency`, `state`, `count`, `page` |
| `upbit_withdraw_show` | `withdraw show` | 출금조회 | `uuid` (필수) |
| `upbit_travelrule_vasps` | `travelrule vasps` | 입금조회 | 없음 |
| `upbit_lending_chance` | `lending chance` | 코인빌리기 | 없음 |
| `upbit_lending_list` | `lending list` | 코인빌리기 | `closed`, `currency`, `from`, `to`, `count`, `cursor` |
| `upbit_lending_show` | `lending show` | 코인빌리기 | `target`, `history`, `entries` |
| `upbit_lending_status` | `lending status` | 코인빌리기 | `request_uuid`, `id` |
| `upbit_pocket_list` | `pocket list` | 포켓관리 | 없음 |
| `upbit_pocket_balance` | `pocket balance` | 포켓관리 | `uuid` (필수) |
| `upbit_pocket_apikeys` | `pocket apikeys` | 포켓관리 | `uuid[]`, `include-expired` |
| `upbit_pocket_transfer_list` | `pocket transfer list` | 자산이전 | `currency`, `direction`, `states`, `limit` |
| `upbit_pocket_universal_list` | `pocket universal list` | 포켓관리 | `from`, `to`, `currency`, `states`, `limit` |

- `upbit_order_chance` 가 매수 가능 금액(주문 가능 잔고), 수수료율, 최소 주문 금액을 한 번에 줌. "얼마까지 살 수 있어" 는 이 도구 하나로 답함

### 3) 쓰기 (인증 필요, 허용 그룹일 때만 등록)

| 그룹 | 도구 | CLI 명령 | 필요 권한 | 구분 | 미리보기 | 입력 요지 |
|---|---|---|---|---|---|---|
| `order` | `upbit_buy` | `buy` | 주문하기 | 자금 | `--test` | `market`, `price`, `volume`, `total`, `best`, `watch`, `tif`, `smp`, `id` |
| `order` | `upbit_sell` | `sell` | 주문하기 | 자금 | `--test` | `market`, `price`, `volume`, `best`, `watch`, `tif`, `smp`, `id` |
| `order` | `upbit_order_cancel` | `order cancel` | 주문하기 | 쓰기 | 대상 조회 | `uuid`, `all`, `market` |
| `order` | `upbit_order_replace` | `order replace` | 주문하기 | 자금 | 입력 요약 | `uuid`, `price`, `volume`, `ord-type` |
| `lending` | `upbit_lending_borrow` | `lending borrow` | 코인빌리기 | 자금 | `--test` | `currency`, `amount`, `collateral`, `no-wait` |
| `lending` | `upbit_lending_repay` | `lending repay` | 코인빌리기 | 자금 | 입력 요약 | `target`, `amount`, `full`, `with-collateral`, `no-wait` |
| `lending` | `upbit_lending_add-collateral` | `lending add-collateral` | 코인빌리기 | 자금 | 입력 요약 | `target`, `collateral`, `no-wait` |
| `pocket` | `upbit_pocket_transfer_send` | `pocket transfer send` | 자산이전 | 자금 | 입력 요약 | `to`, `currency`, `amount`, `id` |
| `pocket` | `upbit_pocket_universal_send` | `pocket universal send` | 포켓관리 | 자금 | 입력 요약 | `from`, `to`, `currency`, `amount`, `id` |
| `deposit` | `upbit_deposit_address_create` | `deposit address create` | 입금조회 | 쓰기 | 입력 요약 | `currency`, `net-type` |
| `deposit` | `upbit_travelrule_verify-txid` | `travelrule verify-txid` | 입금하기 | 쓰기 | 입력 요약 | `txid`, `vasp`, `currency`, `net-type` |
| `deposit` | `upbit_travelrule_verify-uuid` | `travelrule verify-uuid` | 입금하기 | 쓰기 | 입력 요약 | `deposit-uuid`, `vasp` |

- `test` 파라미터는 MCP 스키마에서 제거. 미리보기가 항상 `--test` 로 돌기 때문에 모델이 따로 쓸 일이 없음
- `buy`, `sell` 의 `volume`, `total` 은 `50%` 같은 퍼센트, `price` 는 `now/open/low/high` 키워드 허용(`cli/percent.go`, `cli/price_keyword.go`). 실제 값은 미리보기에서 정해지고 실행 때 그 값으로 고정됨(5절 2항)
- `upbit_order_cancel` 의 `uuid` 는 하나만 받음(`Use: "cancel [uuid]"`). 여러 건은 도구를 여러 번 부르거나 `all` 과 `market` 을 씀
- `watch` 로 감시가 주문(예약 지정가)을 걸 수 있어서 손절, 익절 주문을 미리 걸어 둘 수 있음. 수수료가 0.139% 로 일반 지정가(0.05%)보다 높다는 점을 미리보기에 표시(`docs/trading.md` 수수료 표)

## 4. 제외 대상

| 명령 | 이유 |
|---|---|
| `withdraw request`, `withdraw cancel` | 외부 주소로 자산이 나가면 되돌릴 수 없고, 주소 오입력이나 지시문 주입 피해가 가장 큼. 대화형 거래에서 출금이 필요한 경우는 드묾. CLI 로는 계속 가능(9절 Q2) |
| `watch ticker/orderbook/trade/candle` | TTY 면 bubbletea TUI, 아니면 종료 없는 JSONL 스트림(`cli/watch_streams.go:259`). 요청 한 번에 응답 한 번인 도구 호출과 맞지 않음. 같은 값은 `upbit_ticker`, `upbit_orderbook`, `upbit_trades`, `upbit_candle` 로 조회 가능 |
| `watch my-order/my-asset/announcement/indicator` | 위와 같은 스트림. 체결 확인은 `upbit_order_show`, `upbit_order_list` 로 대신함(9절 Q5) |
| `tool-schema` | MCP `tools/list` 가 같은 역할 |
| `update` | 실행 중인 바이너리 자체를 교체. 에이전트가 호출할 이유 없음 |
| `cache` | 로컬 캔들 캐시 삭제. 거래소 기능이 아니고 확인 프롬프트가 있음 |
| `completion`, `help` | CLI 보조 기능 |
| 확인 프롬프트의 stdin 입력 | MCP 서버의 stdin 은 JSON-RPC 채널. 자식 프로세스 stdin 은 비워서(non-TTY) `Confirm` 이 항상 false 를 반환하게 함. 확인은 5절의 MCP 절차로 대체 |

## 5. 안전 설계

### 1) 쓰기 도구 opt-in

- **기본 :** `upbit mcp` 는 읽기 도구만 `tools/list` 에 등록. 쓰기 도구는 목록에 없어서 모델이 호출 자체를 못 함
- **플래그 :** `--allow-write` 는 문자열 플래그. 값 없이 쓰면 `order`(cobra `NoOptDefVal`). 쉼표로 여러 그룹 지정
  - `upbit mcp --allow-write`: 매수, 매도, 취소, 정정
  - `upbit mcp --allow-write=order,lending`: 위에 코인빌리기 추가
  - 그룹 이름: `order`, `lending`, `pocket`, `deposit`. 알 수 없는 이름은 시작 시 오류로 종료. `withdraw` 는 그룹이 없음
- **키 없음 :** `--allow-write` 를 줘도 쓰기 도구를 등록하지 않고 stderr 에 경고 한 줄을 씀
- **표시 :** MCP `ToolAnnotations` 를 붙임. 읽기는 `readOnlyHint: true`, 자금 도구는 `destructiveHint: true`, `openWorldHint: true`. 클라이언트가 승인 UI 를 띄우는 근거가 됨

### 2) 확인 절차

쓰기 도구는 두 번 불려야 실행됨. 사용자 승인은 그 사이에 한 번. 분할 매수처럼 여러 건이면 미리보기를 모아 한 번에 승인받을 수 있음.

1. **입력 검증 :** 필수 인자 누락, 알 수 없는 파라미터, `confirm_token` 형식 오류는 실행 없이 `[invalid]` 로 반환
2. **미리보기 (토큰 없는 호출) :** 실제 실행은 하지 않음
   - `--test` 지원 도구(`buy`, `sell`, `lending borrow`)는 `--test --force` 로 자식 프로세스를 실행. `TestOrder` 와 `lending.Test` 는 검증만 하므로 자금이 움직이지 않음. `--force` 는 2절 5항의 확인 프롬프트를 넘기려는 것임
   - `order cancel` 은 `order list` 를 먼저 실행해 취소 대상(마켓, 가격, 남은 수량)을 보여 줌. `all` 이면 대상 건수도 표시
   - 나머지는 입력값으로 요약 문장을 만듦
3. **값 고정 :** `buy`, `sell` 은 미리보기 응답 JSON 의 `ord_type`, `price`, `volume` 을 실행 인자로 고정함. `price=now`, `volume=50%` 같은 입력은 미리보기 시점 숫자로 바뀌어 실행됨. 승인한 숫자와 실행되는 숫자가 다르지 않게 하려는 것임
4. **토큰 발급 :** 결과로 미리보기 문구, stderr 해석 줄, `confirm_token`, 만료 시각을 돌려줌. 토큰은 128비트 난수이고 서버 메모리에 `{도구, 원래 인자 해시, 고정 인자, 만료 시각}` 으로만 보관
   - 만료: 발급 후 5분. 사람이 미리보기를 읽고 답하는 시간을 감안함. 값이 3단계에서 고정되므로 길어져도 승인 내용은 바뀌지 않음
   - 1회용. 성공, 실패와 관계없이 사용하면 삭제
5. **실행 (토큰 있는 호출) :** 같은 도구, 같은 인자에 `confirm_token` 을 넣은 호출만 통과. 도구나 인자가 다르거나 만료, 재사용이면 실행 없이 `[invalid]` 로 반환하고 새 미리보기를 받으라고 안내. 통과하면 고정 인자에 `--force` 를 붙여 자식 프로세스 실행
6. **결과 반환 :** stdout JSON 을 `structuredContent` 와 text content 로, stderr 는 text content 로 함께 반환

**미리보기 문구 형식 :** 숫자는 천 단위 쉼표, 한 줄 요약 다음에 근거 줄. 모델이 그대로 보여 주거나 사용자 언어로 옮김.

```
PREVIEW upbit_buy: BUY KRW-BTC limit, price 50,000,000 KRW, volume 0.00099950, total 49,975 KRW, fee 24.99 KRW (0.05%)
resolved: price now = 50,000,000; volume 50% = 0.00099950; tick adjusted from 50,000,123
confirm_token issued, see structuredContent (expires 14:08:12 KST, single use)
```

- **안전 하한 :** 서버가 강제하는 것은 "첫 호출은 실행하지 않음" 과 "승인된 값만 실행" 두 가지. 사용자가 정말 승인했는지는 서버가 알 수 없으므로 instructions 가 "사용자 대신 확인하지 말 것" 을 지시하고, 자금 도구의 `destructiveHint` 로 클라이언트 승인 UI 를 한 겹 더 둠
- `--force` 와 `test` 를 MCP 입력 스키마에 노출하지 않음. 모델이 확인 절차를 건너뛸 수단을 주지 않으려는 것임
- **elicitation 미사용 (1차) :** 클라이언트 확인 창은 주문 한 건마다 떠서 분할 주문 5건이면 다섯 번 눌러야 함. 토큰 방식은 대화에서 미리보기를 모아 한 번에 승인할 수 있어 더 편함. SDK 의 multi round-trip API 도 아직 바뀌는 중이라 1차에서 제외(9절 Q6)

### 3) 비밀키 취급

- 키는 `upbit mcp` 프로세스 환경변수로만 받음. MCP 클라이언트 설정의 `env` 항목에 넣는 방식 안내
- 도구 입력 스키마에 키 파라미터를 만들지 않음. 자식 프로세스는 부모 환경을 그대로 상속해서 키가 인자나 로그에 나타나지 않음
- 서버 로그는 stderr 로만 씀(stdout 은 프로토콜 전용). 로그에 환경변수, JWT, 요청 헤더, `confirm_token` 을 쓰지 않음
- 키가 없으면 인증 도구와 인증 프롬프트를 등록하지 않음(9절 Q3)
- 포켓 이전 대상, 입금 주소는 사용자 자산 정보이므로 서버 로그에 남기지 않음

## 6. 구현 방식

### 1) SDK 비교

| 구분 | 공식 go-sdk (선택) | mark3labs/mcp-go | 직접 구현 |
|---|---|---|---|
| 관리 주체 | MCP 조직과 Google | 커뮤니티 | 없음 |
| 스펙 추종 | 새 프로토콜 버전(elicitation, multi round-trip)을 먼저 반영 | 반영 시점이 늦을 수 있음 | 직접 따라가야 함 |
| 원시 JSON 스키마 도구 등록 | `Server.AddTool` 에 `Tool.InputSchema` 를 그대로 넣음 | 가능 | 가능 |
| 의존성 추가 | `github.com/modelcontextprotocol/go-sdk` 1개(+ `jsonschema-go`) | 1개 | 없음 |

- **선택 근거 :** tool-schema 가 이미 JSON Schema 를 만들어서 제네릭 `mcp.AddTool[In, Out]` 대신 원시 스키마 등록(`Server.AddTool`)만 쓰면 됨. 2차에 elicitation 을 넣을 때도 공식 SDK 가 가장 먼저 지원
- 구현 시점에 최신 태그로 버전 고정. `go get` 으로 추가하고 API 는 `$(go env GOMODCACHE)` 의 실제 소스로 확인

### 2) ToolSchema 재사용

| 방식 | 장점 | 단점 |
|---|---|---|
| A. cobra 트리에서 자동 생성 + 허용 목록 (선택) | 플래그 추가 시 스키마 자동 반영. `tool-schema` 와 이름 일치 | `deposit address` 같은 누락은 수작업 보정 필요 |
| B. 도구마다 수작업 등록 | 입력 타입을 정확히 지정 | 50개 넘는 도구를 이중 관리. CLI 와 어긋나기 쉬움 |

- **재사용 범위 :** `collectSchemas`, `buildSchema` 로 `[]ToolSchema` 를 얻고 `Parameters` 를 `json.Marshal` 해서 MCP `InputSchema` 로, `Response` 는 있으면 `OutputSchema` 로 씀
- **필요한 손질 :** `findCommandByName` 은 첫 매칭만 반환해서 `show` 같은 이름이 겹침. MCP 에서는 도구 이름에서 명령 경로를 바로 얻도록 수집 시 `cmd.CommandPath()` 를 함께 보관
- **허용 목록 :** `mcpTools = map[string]mcpPolicy{"upbit_buy": {Group: "order", Preview: previewTest}, ...}` 형태. `Group` 이 비면 읽기 도구. 목록에 없는 도구는 등록하지 않아서 새 명령이 실수로 노출되지 않음

### 3) 실행: 자식 프로세스 vs 직접 호출

| 방식 | 장점 | 단점 |
|---|---|---|
| A. 자식 프로세스 (선택) | 기존 명령 코드 무수정. stdout 오염, 전역 플래그 잔존, 동시 호출 경합 없음. non-TTY 라 확인이 기본 거절 | 호출마다 프로세스 생성. 요청 제한 상태(`ratelimit`)가 호출 사이에 공유되지 않음 |
| B. 같은 프로세스에서 cobra 실행 | 프로세스 생성 없음 | `os.Stdout` 직접 쓰기 전부를 `io.Writer` 주입으로 바꿔야 함. 전역 플래그 초기화와 직렬화 필요 |
| C. `api/` 함수 직접 호출 | 가장 빠르고 타입 안전 | 퍼센트 주문, 가격 키워드, 호가 단위 보정 등 `internal/cli` 의 로직을 다시 구현 |

- A 의 요청 제한 문제는 Upbit 가 응답 헤더로 남은 횟수를 주고 429 는 종료 코드 3 으로 구분되므로 `[rate_limit]` 과 재시도 안내로 충분하다고 판단함. 실측 필요
- 실행기는 `func(ctx, argv []string) (stdout, stderr []byte, exitCode int, err error)` 형태의 주입 가능한 함수로 둠. 테스트는 가짜 실행기로 인자 배열과 결과 변환을 검증하고 실제 주문, 취소, 이전, 코인빌리기 경로는 어디서도 실행하지 않음

## 7. instructions 와 prompts

도구 목록만으로는 모델이 마켓 코드 형식, 미리보기 후 확인 순서, 포켓 결정 규칙을 알 수 없음. 서버가 두 가지 경로로 사용법을 내려줌.

- **instructions :** `initialize` 결과의 `instructions` 필드. 세션 전체에 항상 적용되는 짧은 규칙
- **prompts :** `prompts/list`, `prompts/get`. 사용자가 고르는 작업 단위 대본(시세 브리핑 등)

### 1) go-sdk API

| 용도 | API (`github.com/modelcontextprotocol/go-sdk/mcp`) |
|---|---|
| instructions 설정 | `mcp.NewServer(impl, &mcp.ServerOptions{Instructions: text})`. `ServerOptions.Instructions` 는 `string` |
| 프롬프트 등록 | `(*Server).AddPrompt(p *Prompt, h PromptHandler)`. 같은 이름이면 교체. 연결 전에 하나라도 등록하면 `prompts` capability 가 켜짐 |
| 프롬프트 정의 | `Prompt{Name, Title, Description, Arguments []*PromptArgument}`, `PromptArgument{Name, Description, Required}` |
| 핸들러 | `PromptHandler` = `func(context.Context, *GetPromptRequest) (*GetPromptResult, error)`. 인자는 `req.Params.Arguments` (`map[string]string`) |
| 결과 | `GetPromptResult{Description, Messages []*PromptMessage}`, `PromptMessage{Role: "user", Content: &TextContent{Text: ...}}` |

- `Required: true` 인 인자가 빠진 `prompts/get` 은 SDK 가 핸들러 호출 전에 invalid-params 로 거절함. 핸들러에서 같은 검사를 다시 하지 않음
- 프롬프트 인자는 문자열만 받음. `markets` 같은 목록은 쉼표 구분 문자열로 받고 핸들러가 나눔
- 출처: go-sdk `mcp/server.go`, `mcp/prompt.go`, `docs/server.md` (2026-12-20 main 브랜치 기준). 구현 시 고정한 태그로 다시 확인

### 2) instructions 조합

`instructions` 는 연결 시 한 번 전달되고 세션 중에 바뀌지 않음. 따라서 `upbit mcp` 시작 시 아래 조각을 골라 한 문자열로 이어 붙임.

| 조각 | 포함 조건 | 내용 |
|---|---|---|
| `base` | 항상 | 응답 언어, 코인 이름과 마켓 코드, 자주 쓰는 도구, 오류 해석, 면책 |
| `auth` | `UPBIT_ACCESS_KEY`, `UPBIT_SECRET_KEY` 가 모두 있음 | 수익률, 매수 가능 금액, 포켓 결정, 권한 부족 해석 |
| `noauth` | 키가 하나라도 없음 | 시세 도구만 있다는 안내, 키 설정 방법 |
| `write` | 쓰기 그룹이 하나 이상이고 키 있음 | 미리보기와 `confirm_token` 절차, 묶음 승인, 퍼센트와 가격 키워드, 코인빌리기 재시도 금지 |

- 조합 결과는 3가지(키 없음, 키 있음 읽기, 키 있음 쓰기). 키 없이 `--allow-write` 를 주면 키 없음과 같음(5절 1항)
- **길이 :** 클라이언트는 instructions 를 시스템 프롬프트에 그대로 넣음(Claude Code 는 세션 시작 시 "MCP Server Instructions" 절로 붙임). 매 요청 토큰을 쓰므로 4조각 합계 2,000자 이하를 목표로 함. Claude Code 는 긴 instructions 를 2KB 근처에서 자르는 것으로 알려져 있어(구현 시 재확인) 중요한 규칙을 앞에 둠
- 지원하지 않는 클라이언트는 instructions 를 무시함. 핵심 안전 장치(쓰기 도구 미등록, `confirm_token`)는 서버가 강제하므로 instructions 는 안내일 뿐 방어선이 아님
- 상세 설명(주문 유형, TIF, 수수료)은 넣지 않음. 각 도구 설명과 `docs/trading.md` 가 이미 다룸

**문안 초안 :** 도구 설명과 같이 영어로 고정하고 응답은 사용자 언어로 하라고 지시(9절 Q7). 조각 구분 줄(`<!-- mcp:base -->` 등)은 4항의 정본 표시이며 출력에는 포함하지 않음.

```markdown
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
```

- 위 초안은 표시 줄을 빼고 1,809자(`wc -m` 기준). 오류 태그(`[auth]`, `[rate_limit]`, `[invalid]`, `[error]`)는 결과 변환이 종료 코드 2, 3, 4, 1 에 붙이는 접두어로, 이 설계에서 새로 정함
- 쓰기 그룹이 없으면 `mcp:write` 조각이 빠지므로 모델은 `confirm_token` 개념 자체를 보지 않음
- **기존 초안 대비 변경 :** 응답 언어와 한국어 코인 이름(시세 확인이 가장 잦음), 수익률과 매수 가능 금액 도구(질문 하나에 도구 하나로 답하게), 묶음 승인(분할 주문 시 확인 횟수 줄임), 감시가 주문 안내(손절, 익절)를 추가. 호가 단위 사전 확인 줄은 뺌. 미리보기가 보정 결과를 보여 주므로 모델이 미리 부를 필요가 없음

### 3) prompts 목록

사용자가 클라이언트에서 고르는 작업 단위. Claude Code 에서는 `/mcp__upbit__<이름>` 슬래시 명령으로 보임. 각 프롬프트는 `user` 메시지 1개를 돌려주고, 메시지는 호출할 도구와 순서, 결과 정리 형식을 지시함. 결과는 표로 정리하고 추천 문장은 쓰지 않음.

| 이름 | 트레이더의 일 | 인자 | 조합하는 도구 | 메시지 요지 | 등록 조건 |
|---|---|---|---|---|---|
| `market_brief` | 이 코인 지금 얼마, 시장 분위기 | `markets` (선택, 쉼표 구분, 코인 이름 허용), `quote` (선택, 기본값 KRW) | `upbit_market`, `upbit_ticker`, `upbit_candle`, `upbit_orderbook` | 지정 마켓(없으면 거래대금 상위 5개)의 현재가, 24시간 변동률, 일봉 7개 추세, 호가 스프레드 | 항상 |
| `portfolio_review` | 내 수익률, 매수 가능 금액 | `quote` (선택, 기본값 KRW) | `upbit_balance`, `upbit_ticker`, `upbit_order_list`, `upbit_order_chance` | 보유 자산별 평가액, 평균 매수가 대비 손익률, 비중, 미체결 주문에 묶인 금액, 주문 가능 원화 | 키 있음 |
| `exit_levels` | 손절, 익절 가격 확인 | `market` (필수), `stop` (선택, 예 `-5%`), `take` (선택, 예 `10%`) | `upbit_balance`, `upbit_ticker`, `upbit_tick-size` | 평균 매수가 기준 손절가, 익절가를 호가 단위로 맞춰 계산. 인자가 없으면 -10, -5, +5, +10% 표. 쓰기가 켜져 있으면 감시가 주문으로 걸 수 있다고 안내만 함 | 키 있음 |
| `lending_check` | 빌린 코인 청산 위험 | 없음 | `upbit_lending_list`, `upbit_lending_chance`, `upbit_ticker` | 진행 중 대여의 `current_ltv` 와 `liquidation_ltv` 차이를 위험 순으로 나열. 청산 가격 근사치 표시. 알림이 없다는 점 명시 | 키 있음 |
| `order_prepare` | 한 건 주문 | `market` (필수), `side` (필수, buy 또는 sell), `amount` (필수, 수량, 원화 금액 또는 퍼센트), `price` (선택, 숫자 또는 키워드, 없으면 시장가) | `upbit_order_chance`, `upbit_buy` 또는 `upbit_sell` | 주문 가능 금액과 최소 주문 금액 확인, 미리보기 받기, 사용자 승인 후에만 토큰으로 재호출 | `order` 그룹 |
| `split_order` | 분할 매수, 분할 매도 | `market` (필수), `side` (필수), `amount` (필수, 전체 수량, 원화 금액 또는 퍼센트), `parts` (선택, 2~10, 기본값 3), `from_price`, `to_price` (필수, 숫자) | `upbit_order_chance`, `upbit_tick-size`, `upbit_buy` 또는 `upbit_sell` | 가격 구간을 `parts` 등분한 지정가 주문으로 나눔. 최소 주문 금액 미달이면 `parts` 를 줄이라고 안내. 전부 미리보기 후 표 하나로 한 번 승인, 건별 토큰으로 실행 | `order` 그룹 |
| `open_orders_cleanup` | 미체결 정리 | `market` (선택) | `upbit_order_list`, `upbit_ticker`, `upbit_order_cancel` | 미체결 주문을 마켓, 가격, 현재가와의 차이, 경과 시간과 함께 나열. 사용자가 고른 주문만 취소. 묶음 승인 가능 | `order` 그룹 |

- 등록 수는 조합별로 1개(키 없음), 4개(키 있음 읽기), 7개(`order` 그룹 포함). `lending`, `pocket`, `deposit` 그룹만 켜면 4개
- **기존 6개 대비 변경 :**
  - `transfer_status` 삭제. 출금을 노출하지 않아서 입출금 점검은 드문 일이 됐고, 필요하면 `upbit_deposit_list` 를 바로 부르면 됨
  - `exit_levels` 추가. 손절, 익절 가격 확인은 잦지만 평균 매수가, 현재가, 호가 단위 세 도구를 조합해야 해서 대본이 있으면 실수가 줄어듦
  - `split_order` 추가. 분할 주문은 건마다 확인하면 번거로움. 미리보기를 묶어 한 번에 승인하는 흐름을 대본으로 고정함
  - `portfolio_review` 에 주문 가능 원화 추가. "얼마 살 수 있어" 를 별도 프롬프트 없이 처리
  - `market_brief` 가 코인 이름을 받음. "비트코인 지금 얼마" 는 프롬프트 없이도 instructions 로 풀리고, 프롬프트는 여러 코인 브리핑용
- 쓰기 프롬프트도 직접 실행하지 않음. 메시지가 확인 절차를 따르라고 지시할 뿐이고 실제 차단은 5절 2항의 `confirm_token` 이 담당
- 메시지 본문에 사용자 인자를 넣을 때는 형식 검사를 먼저 함(`market` 은 `^[A-Z]+-[A-Z0-9]+$`, 코인 이름은 한글, 영문, 숫자, 공백만, `side` 는 buy, sell, 금액과 가격은 숫자, 퍼센트, 키워드). 프롬프트 인자를 통한 지시문 주입을 막음
- 프롬프트 메시지 문안은 Go 코드의 상수로 둠. skill.md 에 대응하는 내용이 없어서 4항의 정본 관리 대상이 아님

### 4) 정본 관리

instructions 문안이 `docs/skill.md` 와 따로 고쳐지면 CLI 사용자와 MCP 사용자가 다른 규칙을 보게 됨. 현재도 `docs/skill.md` 와 `.agents/skills/upbit/SKILL.md` 가 같은 내용의 별도 파일(심볼릭 링크 아님)로 이중 관리 중임(2026-12-20 기준 내용 동일).

| 방식 | 방법 | 장점 | 단점 |
|---|---|---|---|
| A. `go:embed` 공유 (선택) | skill.md 에 "Agent rules" 절을 새로 두고 2항의 `<!-- mcp:* -->` 표시로 조각을 나눔. `docs/embed.go` (`package docs`)가 `//go:embed skill.md` 로 읽고 `internal/cli` 가 이 패키지에서 조각을 잘라 씀 | 정본 하나. 스킬 사용자도 같은 요약 규칙을 얻음. 빌드 결과에 항상 최신 문안 | `docs/` 가 Go 패키지가 됨. skill.md 에 HTML 주석 표시가 생김 |
| B. 생성 스크립트 | `scripts/gen-mcp-instructions.sh` 가 skill.md 에서 구간을 잘라 `internal/cli/mcp_instructions.txt` 로 복사. `go:generate` 로 연결하고 테스트가 차이를 검사 | `docs/` 에 Go 파일 없음 | 복사본이 하나 더 생김. 생성을 잊으면 테스트가 실패해야 알 수 있음 |
| C. 수작업 | Go 상수로 직접 작성 | 가장 단순 | 어긋나도 알 방법이 없음 |

- **`go:embed` 제약 :** 패턴에 `..` 를 쓸 수 없고 지시문이 있는 Go 파일의 디렉터리와 그 하위만 읽음. 따라서 `internal/cli/` 에서 `../../docs/skill.md` 는 불가하고, 파일이 있는 `docs/` 에 Go 파일을 둬야 함. 심볼릭 링크 같은 일반 파일 아닌 항목도 거부되므로 `internal/cli/` 에 링크를 두는 우회도 안 됨
- **A 의 구현 :** `docs/embed.go` 는 `//go:embed skill.md` 와 `var Skill string` 만 둠. 조각 추출(`<!-- mcp:이름 -->` 부터 다음 표시까지)은 `internal/cli/mcp_instructions.go` 에 둠. 테스트가 4조각 존재, 각 조각 비어 있지 않음, 합계 2,000자 이하를 검사
- **`.agents/skills/upbit/SKILL.md` :** 같은 테스트에서 `docs/skill.md` 와 바이트 단위로 같은지 검사(9절 Q9)

## 8. 구현 계획

| 단계 | 작업 | 테스트 |
|---|---|---|
| 1 | `go get` 으로 go-sdk 추가, `internal/cli/mcp.go` 에 `mcp` 명령(그룹 `util`)과 `--allow-write` 문자열 플래그(`NoOptDefVal: "order"`, 그룹 이름 검증) 추가 | `internal/cli/mcp_test.go` 에서 `mcp.NewInMemoryTransports` 로 연결 후 `ListTools` 확인. 알 수 없는 그룹 이름은 오류 |
| 2 | tool-schema 수집 결과를 MCP 도구로 변환(`output`, `json`, `force`, `test` 제거, 쓰기 도구에 `confirm_token` 추가, 명령 경로 보관). 허용 목록(그룹, 미리보기 방식), `ToolAnnotations`, 키 없을 때 인증 도구 제외, `deposit address` 수작업 추가 | 키 없음, 키 있음 읽기, `--allow-write`, `--allow-write=order,lending` 조합별 도구 목록. 출금 요청, 취소는 어떤 조합에도 없음 |
| 3 | 자식 프로세스 실행기: 인자를 CLI 인자 배열로 변환(위치 인자, 불리언, 배열 플래그), `-o json` 부착, stdin 비움, 타임아웃. 실행 함수는 주입 가능하게 둠. `upbit_candle` 의 `count` 1,000 상한 | 가짜 실행기로 인자 배열 검증. 실제 실행은 `upbit_ticker KRW-BTC` 한 건만 |
| 4 | 결과 변환: 종료 코드 0 과 stdout JSON 은 성공, 비어 있으면 "not executed", 2/3/4/1 은 `isError` 와 `[auth]`, `[rate_limit]`, `[invalid]`, `[error]` 태그. `out_of_scope` 응답은 원문 유지 | 종료 코드별 표 기반 테스트 |
| 5 | 확인 절차: 미리보기(`--test --force`, 취소 대상 조회, 입력 요약), 값 고정, 토큰 발급과 검증(5분, 1회용), 미리보기 문구 형식 | 가짜 실행기로 토큰 없음, 인자 변경, 다른 도구, 만료, 재사용, 정상, 값 고정(`price=now` 가 숫자로 실행)을 단위 테스트. 첫 호출에서 실행기가 `--test` 없이 불리지 않음을 검사. 실제 주문, 취소, 이전, 코인빌리기는 실행하지 않음 |
| 6 | `docs/skill.md` 에 "Agent rules" 절과 `<!-- mcp:* -->` 표시 추가, `.agents/skills/upbit/SKILL.md` 동기화. `docs/embed.go` 추가 | `go build ./...`, 두 파일 동일 검사 테스트 |
| 7 | instructions 조합: 조각 추출 함수와 키 유무, 쓰기 그룹에 따른 선택. `ServerOptions.Instructions` 에 설정 | 3가지 조합별로 `InitializeResult.Instructions` 에 기대 조각 포함, `mcp:write` 는 쓰기 그룹이 있을 때만. 합계 2,000자 이하 |
| 8 | prompts 7개 등록(`AddPrompt`), 인자 형식 검사, 등록 조건 적용 | `ListPrompts` 결과가 조합별로 1개, 4개, 7개. `GetPrompt` 로 `order_prepare` 필수 인자 누락 거절, 잘못된 `market` 거절, `split_order` 의 `parts` 범위 밖 거절 |
| 9 | README "AI 에이전트 연동" 절과 `docs/skill.md` 에 MCP 등록 방법 추가 | 문서의 명령을 실제로 실행해 확인(쓰기 도구 호출은 제외) |
| 10 | Claude Code 수동 확인 | 읽기 모드로 등록해 `/mcp__upbit__market_brief` 실행. 키 있는 환경에서 `/mcp__upbit__portfolio_review`. 쓰기 모드에서는 미리보기까지만 확인하고 토큰 재호출은 하지 않음 |

- **등록 예 (9단계 문서용) :** `claude mcp add upbit -- upbit mcp`. 주문까지 쓰려면 마지막을 `upbit mcp --allow-write` 로 바꿈. 키는 클라이언트를 띄운 셸의 `UPBIT_ACCESS_KEY`, `UPBIT_SECRET_KEY` 환경변수를 서버가 물려받아 읽음(`internal/config/config.go`). `--env` 로 키를 넘기면 값이 클라이언트 설정 파일에 평문으로 남으므로 안내하지 않음
- **수동 확인 :** `npx @modelcontextprotocol/inspector upbit mcp` 로 `tools/list` 와 `upbit_ticker` 호출 확인. 같은 화면의 Prompts 탭에서 `prompts/list`, 연결 정보에서 instructions 확인
- 1~5단계가 서버 본체, 6~8단계가 사용 안내. 6~8단계는 1단계 이후 언제든 진행 가능

## 9. 결정

| 번호 | 질문 | 결정 | 트레이더 관점 근거 |
|---|---|---|---|
| Q1 | 쓰기 허용 단위 | `--allow-write` 한 플래그에 그룹 값. 값 없이 쓰면 `order`, 나머지는 `--allow-write=order,lending` 처럼 이름으로 켬 | 대부분은 매매만 쓰므로 플래그 하나로 끝남. 자산을 옮기는 코인빌리기, 포켓 이전은 원할 때만 명시적으로 켬 |
| Q2 | 출금 노출 | `withdraw request`, `withdraw cancel` 모두 미노출. 그룹도 없음 | 출금은 되돌릴 수 없고 대화형 매매에서 거의 쓰지 않음. 주소 오입력, 지시문 주입 피해가 가장 큼. 필요하면 CLI 사용 |
| Q3 | 키 없을 때 인증 도구 | 숨김. 인증 프롬프트도 숨김 | 시세만 보는 사용자에게 실패할 도구를 보여 주지 않음. 모델의 헛호출도 줄어듦 |
| Q4 | `upbit_candle` 장기 조회 | `count` 상한 1,000(초과는 `[invalid]`). `from` 은 허용하되 CLI 확인이 필요한 규모(호출 10회 이상)는 미실행으로 돌려주고 기간을 줄이라고 안내 | 대화 분석에는 일봉 수백 개면 충분하고, 큰 응답은 컨텍스트만 채움 |
| Q5 | `watch my-order`, `watch announcement` 도구화 | 1차 제외 | 체결 여부는 `upbit_order_show` 로 바로 확인 가능. "N 초 기다림" 도구는 대화를 멈춰 세워 오히려 불편 |
| Q6 | 확인 방식 | `confirm_token` 두 번 호출 방식만 구현. elicitation 은 1차 제외. 토큰은 5분, 1회용, 미리보기 값 고정 | 분할 주문을 표 하나로 한 번에 승인할 수 있어 확인 창이 건마다 뜨는 방식보다 덜 번거로움. 값 고정으로 승인한 숫자 그대로 체결 요청됨 |
| Q7 | 도구 설명, instructions 언어 | 영어 고정. 응답은 사용자 언어로 하라고 instructions 에 지시 | 로캘과 무관하게 같은 동작. 사용자는 한국어로 묻고 한국어로 답을 받음 |
| Q8 | instructions 정본 위치 | `docs/skill.md` 의 `<!-- mcp:* -->` 표시 구간, `go:embed` 공유(7절 4항 A). HTML 주석 표시는 허용 | CLI 스킬과 MCP 가 같은 규칙을 말함. HTML 주석은 렌더링에 보이지 않음 |
| Q9 | `.agents/skills/upbit/SKILL.md` 복사본 | 유지하고 테스트로 `docs/skill.md` 와 동일 여부 검사 | 저장소에서 바로 쓰는 스킬 사용자가 낡은 규칙을 보지 않게 함 |
| Q10 | prompts 범위 | 7개(읽기 4, 쓰기 3). `transfer_status` 삭제, `exit_levels`, `split_order` 추가 | 잦은 일(현재가, 수익률, 손절, 익절, 분할 주문, 미체결 정리, 매수 가능 금액)에 맞춤. 실행은 `confirm_token` 이 막으므로 쓰기 프롬프트가 위험을 늘리지 않음 |
| Q11 | 계산이 들어간 결과(청산 가격, 손절가) | 모델에 맡기고 근사치라고 표시. 호가 단위 맞춤은 `upbit_tick-size` 결과를 쓰라고 대본에 지시 | 서버 도구를 늘리지 않고도 표 하나로 답할 수 있음. 실제 주문 가격은 미리보기가 다시 보정함 |

- **남은 질문 :** 없음
- **2차 후보 :** elicitation 확인(클라이언트 지원이 넓어지고 SDK API 가 고정된 뒤), 출금 노출 재검토(사용자 요청이 있을 때)

## 10. 구현 작업 분할

| 작업 | 범위 | 8절 단계 |
|---|---|---|
| t-003 | 서버 골격(`upbit mcp`, `--allow-write` 그룹 파싱), tool-schema 변환과 허용 목록, 주입 가능한 자식 프로세스 실행기, 결과 변환과 오류 태그, `upbit_candle` 상한 | 1, 2, 3, 4 |
| t-004 | 쓰기 확인 절차: 미리보기 3종(`--test --force`, 취소 대상 조회, 입력 요약), 값 고정, `confirm_token` 발급과 검증, 미리보기 문구 형식. 가짜 실행기로만 검증 | 5 |
| t-005 | `docs/skill.md` 의 Agent rules 정본과 `docs/embed.go`, SKILL.md 동기화 테스트, instructions 조합, prompts 7개 | 6, 7, 8 |
| t-006 | README "AI 에이전트 연동" 절과 `docs/skill.md` 에 MCP 등록 방법(`claude mcp add`, `--allow-write` 그룹, 키는 셸 환경변수로 물려받고 `--env` 평문 저장은 피하는 법) 안내 | 9 |

- t-004 와 t-005 는 t-003 의 실행기와 도구 등록 위에서 진행. t-006 은 t-003 의 플래그 이름이 정해지면 시작 가능
- 10단계 수동 확인은 t-006 이후 lead 가 진행
