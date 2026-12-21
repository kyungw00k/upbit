<div align="center">

# upbit

사람과 AI 에이전트가 함께 쓰는 Upbit 거래소 CLI

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev)
[![Go Reference](https://pkg.go.dev/badge/github.com/kyungw00k/upbit.svg)](https://pkg.go.dev/github.com/kyungw00k/upbit)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/kyungw00k/upbit)](https://github.com/kyungw00k/upbit/releases)

[설치](#설치) | [빠른 시작](#빠른-시작) | [명령어](#명령어) | [인증과 권한](#인증과-권한) | [코인빌리기](#코인빌리기) | [포켓](#포켓) | [AI 에이전트 연동](#ai-에이전트-연동) | [Go 모듈](#go-모듈) | [English](README.en.md)

</div>

## 소개

터미널에서는 표, 파이프에서는 JSON으로 답하는 단일 바이너리 Upbit 클라이언트

- 시세, 주문, 입출금, 코인빌리기, 포켓까지 Upbit Open API 대부분을 명령으로 제공
- 파이프(Non-TTY)에서 자동 JSON 출력, `tool-schema`로 LLM 도구 호출용 JSON Schema 제공, `upbit mcp`로 MCP 서버 구동
- 실시간 스트림: 현재가, 호가, 체결, 캔들 TUI와 공지, 기술적 지표 구독
- 주문 보조: 호가 단위 자동 보정, 퍼센트 주문, 가격 키워드, 예약 주문
- 같은 API 클라이언트를 Go 모듈로 사용 가능

> [!WARNING]
> 비공식 도구. 주문, 출금, 자산 이전, 코인빌리기는 실제 자산에 대해 실행되며 되돌릴 수 없는 경우가 있음
> 이 CLI 사용으로 발생한 투자 손실과 그 밖의 손해에 대해 제작자는 책임지지 않음. 사용에 따른 판단과 책임은 사용자 본인에게 있음

> [!IMPORTANT]
> API 키는 환경변수로만 전달. 설정 파일, 저장소, 셸 히스토리에 남기지 않기
> 쓰기 명령(주문, 출금, 이전, 코인빌리기)은 실행 전 확인을 받으며, 파이프 환경에서는 `--force` 없이는 실행되지 않음

![demo](docs/demo.ko.gif)

## 설치

```bash
curl -sSL https://kyungw00k.dev/upbit/install.sh | sh    # 설치 스크립트
brew install kyungw00k/tap/upbit                          # Homebrew
```

- 단일 정적 바이너리, 런타임 의존성 없음
- 지원 플랫폼: Linux, macOS, Windows (amd64, arm64)
- 업데이트: `upbit update` (SHA256 검증), 확인만 하려면 `upbit update --check`

## 빠른 시작

```bash
upbit ticker KRW-BTC                           # 현재가
upbit candle KRW-BTC -i 1d --from 2025-01-01   # 과거 캔들 (캐시)
upbit watch candle KRW-BTC -i 1m               # 실시간 캔들 차트 (TUI)

export UPBIT_ACCESS_KEY=... UPBIT_SECRET_KEY=...
upbit balance                                  # 보유 자산과 KRW 평가액
upbit buy KRW-BTC -p 100000000 -V 0.001        # 지정가 매수
upbit buy KRW-BTC -p now -V 50%                # 현재가로 잔고 50% 매수
upbit sell KRW-BTC -V 100%                     # 전량 시장가 매도
```

매수, 매도 옵션 전체: [매매 가이드](docs/trading.ko.md)

## 명령어

전체 목록과 옵션: `upbit --help`, `upbit <명령> --help`

| 분류 | 명령 | 인증 |
|------|------|------|
| 시세 | `ticker`, `candle`, `orderbook`, `orderbook-levels`, `trades`, `market`, `tick-size` | 불필요 |
| 거래 | `buy`, `sell`, `balance`, `order list/show/cancel/replace/chance` | 필요 |
| 코인빌리기 | `lending chance/borrow/repay/add-collateral/list/show/status` | 필요 |
| 입출금 | `wallet`, `deposit list/show/address`, `deposit address create`, `withdraw list/show/request/cancel` | 필요 |
| 트래블룰 | `travelrule vasps/verify-txid/verify-uuid` | 필요 |
| 포켓 | `pocket list/balance/apikeys`, `pocket transfer send/list`, `pocket universal send/list` | 필요 |
| 실시간 | `watch ticker/orderbook/trade/candle` | 불필요 |
| 실시간 (개인) | `watch my-order/my-asset/announcement/indicator` | 필요 |
| 유틸리티 | `tool-schema`, `api-keys`, `mcp`, `cache`, `update` | `api-keys`만 필요 |

### 출력

```bash
upbit ticker KRW-BTC                     # 표 (터미널)
upbit ticker KRW-BTC | jq .              # JSON (파이프, 자동)
upbit ticker KRW-BTC -o csv              # CSV
upbit ticker KRW-BTC --json trade_price  # 필드 선택
```

| 환경 | 기본값 | 변경 |
|------|--------|------|
| 터미널 (TTY) | 정렬된 표 | `-o json`, `-o csv` |
| 파이프 (Non-TTY) | 압축 JSON | `-o table`, `-o jsonl` |

표시 언어: `LANG=ko_KR.UTF-8`이면 한국어, 그 외 영어 (우선순위 `LC_ALL` > `LC_MESSAGES` > `LANG`)

## 인증과 권한

```bash
export UPBIT_ACCESS_KEY=your_access_key
export UPBIT_SECRET_KEY=your_secret_key
```

- 키는 환경변수에서만 읽음. 디스크에 저장하지 않음
- 어느 포켓에서 실행되는지는 키가 결정. 포켓을 고르는 옵션 없음 ([포켓](#포켓) 참고)
- 권한이 없는 키로 실행하면 `[out_of_scope]` 오류

| 명령 | 필요한 API 키 권한 |
|------|-------------------|
| `balance`, `watch my-asset` | 자산조회 |
| `order list/show/chance`, `watch my-order` | 주문조회 |
| `buy`, `sell`, `order cancel/replace` | 주문하기 |
| `deposit list/show/address`, `deposit address create`, `travelrule vasps` | 입금조회 |
| `travelrule verify-txid/verify-uuid` | 입금하기 |
| `withdraw list/show` | 출금조회 |
| `withdraw request/cancel` | 출금하기 |
| `lending` | 코인빌리기 (메인포켓 키, 코인빌리기 약관 동의 필요) |
| `pocket list/balance/apikeys`, `pocket universal` | 포켓관리 (메인포켓 키) |
| `pocket transfer` | 자산이전 (서브포켓 키) |
| `wallet`, `api-keys`, `watch announcement`, `watch indicator` | 유효한 키 (별도 권한 없음) |

권한 구분 출처: [Upbit 인증 문서](https://docs.upbit.com/kr/reference/auth)

## 실시간

### TUI

[Bubble Tea](https://github.com/charmbracelet/bubbletea) 기반 전체 화면. 여러 마켓은 Tab 또는 ←/→로 전환

| 명령 | 화면 |
|------|------|
| `watch ticker` | 실시간 가격 표 (상승 초록, 하락 빨강) |
| `watch orderbook` | 스프레드 중심 매수, 매도 호가 |
| `watch trade` | 체결 스트림 |
| `watch candle` | ASCII 캔들 차트와 거래량 |

```bash
upbit watch ticker KRW-BTC KRW-ETH KRW-XRP
upbit watch orderbook KRW-BTC
upbit watch candle KRW-BTC -i 1m
```

### 공지와 지표 스트림

한 줄씩 출력, 파이프에서는 JSON Lines

```bash
upbit watch announcement -c trade,wallet     # 공지 (카테고리 필터, --body 로 본문 포함)
upbit watch indicator KRW-BTC -i 5m -I rsi:period=14 -I macd:fast=12,slow=26,signal_period=9
upbit watch indicator KRW-BTC -I rsi:period=14@overbought:threshold=70   # 조건 충족 시에만 이벤트
```

- 지표 형식: `-I type[:key=value,...][@trigger[:key=value,...]]`, 여러 번 지정 가능
- `@trigger` 없음: 캔들 마감마다 지표 값 수신
- `@trigger` 있음: 조건이 충족으로 바뀌는 시점에만 이벤트 수신
- 지표: `volume`, `rsi`, `moving_average`, `ma_crossover`, `bollinger_bands`, `macd` (지원 값은 [Upbit 문서](https://docs.upbit.com/kr/reference/websocket-indicator))
- 캔들 단위(`-i`): `5m`, `15m`, `60m`, `240m`, `1d`. KRW 마켓만 지원

> [!NOTE]
> 지표 값은 캔들이 마감될 때 전송되므로 구독 직후에는 출력 없음
> 인증이 필요한 스트림은 엔드포인트별로 포켓당 동시 연결 5개까지

## 코인빌리기

보유 자산을 담보로 코인을 빌리는 [Upbit 코인빌리기](https://docs.upbit.com/kr/reference/lending-overview)

```bash
upbit lending chance                                             # 빌릴 수 있는 자산, 담보 조건, 내 한도
upbit lending borrow BTC --amount 0.01 -C KRW:1500000 --test     # 예상 LTV만 확인 (신청 안 함)
upbit lending borrow BTC --amount 0.01 -C KRW:1500000 -C ETH:0.2 # 신규 신청
upbit lending borrow BTC --amount 0.005                          # 진행 중인 BTC 건에 추가 신청
upbit lending list                                               # 진행 중인 건과 현재 LTV
upbit lending show --history                                     # 거래 내역
upbit lending add-collateral -C KRW:500000                       # 담보 추가 (LTV 낮추기)
upbit lending repay --amount 0.004                               # 일부 상환
upbit lending repay --full                                       # 전체 상환
upbit lending status --id <identifier>                           # 요청 처리 결과
```

| 항목 | 동작 |
|------|------|
| 대상 지정 | `repay`, `add-collateral`, `show`는 빌린 자산(`BTC`) 또는 uuid. 진행 중인 건이 하나면 생략 |
| 신규와 추가 | `borrow`에 담보(`-C`)가 있으면 신규 신청, 없으면 진행 중인 건에 추가 신청 (만기 연장 없음) |
| 처리 방식 | 접수 후 비동기 처리. 기본으로 결과까지 대기, `--no-wait`로 접수 응답만 |
| 확인 | 쓰기 명령은 실행 전 확인 (기본값 아니오) |
| 상환 | `--amount` 일부, `--full` 전체, `--with-collateral` 담보 처분으로 전액 |

> [!WARNING]
> 응답을 받지 못했을 때 다시 실행하면 신청이나 상환이 중복될 수 있음. 출력된 identifier로 `lending status --id`부터 확인
> 담보를 추가한 건은 이후 추가 신청 불가. `repay --with-collateral`은 담보를 시장에서 처분하며 별도 수수료 발생, 되돌릴 수 없음
> Upbit는 LTV 알림을 제공하지 않음. LTV가 강제상환 기준에 닿으면 담보가 처분되므로 `lending list`로 주기적 확인 필요

## 포켓

Upbit 계정 하나 안에서 자산을 목적별로 나눠 담는 칸. 메인포켓 1개가 기본, 서브포켓은 최대 5개

```bash
upbit pocket list                                        # 포켓 목록과 UUID
upbit pocket balance <uuid>                              # 서브포켓 잔고
upbit pocket apikeys                                     # 포켓별 API 키
upbit pocket transfer send <to> KRW 100000               # 이 키의 포켓에서 다른 포켓으로 이전
upbit pocket universal send <from> <to> KRW 100000       # 메인포켓 키로 임의의 두 포켓 사이 이전
upbit pocket transfer list                               # 이전 내역
```

- `buy`, `sell`, `balance`, `order` 등은 키를 발급한 포켓에 대해 동작. 다른 포켓에서 거래하려면 그 포켓의 키로 실행
- 요청 수 제한과 인증 웹소켓 동시 연결 수 제한은 포켓 단위
- 서브포켓은 외부 입출금 불가, `lending`은 메인포켓 키 전용

## 캔들 캐시

```bash
upbit candle KRW-BTC --from 2025-01-01             # 자동 페이지네이션, SQLite 캐시
upbit candle KRW-BTC --from 2025-01-01 --no-cache  # 캐시 없이 조회
upbit cache                                        # 캐시 위치와 크기
upbit cache --clear                                # 캐시 삭제
```

캐시 위치: `$XDG_CONFIG_HOME/upbit/cache` → `~/.config/upbit/cache` (디렉터리가 있을 때) → `~/.upbit/cache`

## AI 에이전트 연동

```bash
curl -sSL https://kyungw00k.dev/upbit/install-skill.sh | sh   # 에이전트 스킬 설치
upbit tool-schema                                              # 전체 명령 JSON Schema
upbit tool-schema buy                                          # 특정 명령 (응답 스키마 포함)
```

- 스킬 설치 위치: `~/.agents/skills/upbit/` ([agentskills.io](https://agentskills.io)), Claude Code가 있으면 `.claude/skills/upbit/`
- 스킬 원문: [docs/skill.md](docs/skill.md)
- Claude Code 플러그인

```
/plugin marketplace add kyungw00k/skills
/plugin install cli-tools@kyungw00k-skills
```

### MCP 서버

`upbit mcp`로 같은 명령을 MCP stdio 서버로 노출. 도구 이름은 CLI 명령과 동일(`upbit_ticker`, `upbit_buy`)

```bash
claude mcp add upbit -- upbit mcp                                # 읽기 전용 등록 (Claude Code)
claude mcp add upbit -- upbit mcp --allow-write                  # 주문 도구 포함
claude mcp add upbit -- upbit mcp --allow-write=order,lending    # 코인빌리기까지
claude mcp add upbit -- "$(command -v upbit)" mcp                # 클라이언트 PATH가 셸과 다를 때
claude mcp add upbit -- ~/.local/bin/upbit mcp                   # 셸 PATH에도 없을 때: 설치 경로 지정
npx @modelcontextprotocol/inspector upbit mcp                    # 도구, 프롬프트 직접 확인
```

- 키는 서버 프로세스 환경변수로만 전달: 클라이언트를 띄운 셸에서 `export UPBIT_ACCESS_KEY=... UPBIT_SECRET_KEY=...`. 키가 클라이언트 설정 파일에 남는 등록 방식은 쓰지 않기
- MCP 클라이언트는 셸과 다른 PATH로 서버를 띄울 수 있어 절대 경로가 필요할 수 있음. 설치 위치: 설치 스크립트·`make install` → `~/.local/bin/upbit`, Homebrew → `/opt/homebrew/bin/upbit`(Intel은 `/usr/local/bin/upbit`)
- 키가 없으면 시세 도구 7개만 등록, 키가 있으면 계정 조회 도구 추가
- 쓰기 도구는 기본 미등록. `--allow-write`로 그룹 지정: `order`(값 생략 시 기본), `lending`, `pocket`, `deposit`
- 출금 실행·취소는 MCP에 노출하지 않음, CLI로만 실행. 출금 내역·상세 조회(`upbit_withdraw_list`, `upbit_withdraw_show`)는 키가 있으면 등록
- 쓰기 도구는 두 번 호출로 실행. 첫 호출은 미리보기와 `confirm_token`만 돌려주고 아무 것도 실행하지 않음. 사용자 승인 뒤 같은 인자에 토큰을 넣어 재호출해야 실행. 토큰은 5분 유효, 1회용이며 주문 가격과 수량은 미리보기 시점 값으로 고정

프롬프트(Claude Code에서 `/mcp__upbit__market_brief` 형태로 호출):

| 프롬프트 | 하는 일 | 등록 조건 |
|---|---|---|
| `market_brief` | 관심 마켓 시세, 추세, 스프레드 브리핑 | 항상 |
| `portfolio_review` | 보유 자산 평가, 손익, 매수 가능 금액 | 키 있음 |
| `exit_levels` | 평균 매수가 기준 손절가, 익절가 | 키 있음 |
| `lending_check` | 코인빌리기 청산 위험 점검 | 키 있음 |
| `order_prepare` | 주문 1건 확인, 미리보기, 승인 후 실행 | order 그룹 |
| `split_order` | 가격 구간 분할 지정가 주문 | order 그룹 |
| `open_orders_cleanup` | 미체결 주문 조회, 선택 취소 | order 그룹 |

> [!IMPORTANT]
> 미리보기 승인은 사용자 몫. 에이전트가 사용자를 대신해 승인하지 않게 하기

상세 설계: [docs/mcp-design.md](docs/mcp-design.md), 서버가 내려주는 사용 규칙: [docs/skill.md](docs/skill.md) Agent rules 절

## Go 모듈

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
	// 공개 API (인증 불필요)
	client := api.NewClient("", "")
	q := quotation.NewQuotationClient(client)

	tickers, _ := q.GetTickers(context.Background(), []string{"KRW-BTC", "KRW-ETH"})
	for _, t := range tickers {
		fmt.Printf("%s: %v\n", t.Market, t.TradePrice)
	}

	// 인증 API
	authClient := api.NewClient("your-access-key", "your-secret-key")
	e := exchange.NewExchangeClient(authClient)

	accounts, _ := e.GetAccounts(context.Background())
	for _, a := range accounts {
		fmt.Printf("%s: %s\n", a.Currency, a.Balance)
	}
}
```

| 패키지 | Import 경로 | 내용 |
|--------|-------------|------|
| API 클라이언트 | `github.com/kyungw00k/upbit/api` | JWT 인증, rate limit, 자동 재시도 HTTP 클라이언트 |
| 시세 | `github.com/kyungw00k/upbit/api/quotation` | 현재가, 캔들, 호가, 체결, 마켓 |
| 거래 | `github.com/kyungw00k/upbit/api/exchange` | 잔고, 주문 |
| 코인빌리기 | `github.com/kyungw00k/upbit/api/lending` | 가능 정보, 신청, 상환, 내역 |
| 입출금 | `github.com/kyungw00k/upbit/api/wallet` | 입금, 출금, 트래블룰 검증 |
| 포켓 | `github.com/kyungw00k/upbit/api/pocket` | 포켓 목록, 잔고, API 키, 포켓 간 이전 |
| WebSocket | `github.com/kyungw00k/upbit/api/websocket` | 자동 재연결 실시간 스트림 |
| 타입 | `github.com/kyungw00k/upbit/types` | 데이터 모델 (Ticker, Candle, Order, Lending 등) |
| Rate limit | `github.com/kyungw00k/upbit/ratelimit` | 그룹별 토큰 버킷 |
| 재시도 | `github.com/kyungw00k/upbit/retry` | 지수 백오프 재시도 정책 |

## 구조

```
cmd/upbit
   └─ internal/cli (cobra 명령)
        ├─ api/{quotation,exchange,lending,wallet,pocket}
        │     └─ api.Client (JWT, ratelimit, retry) ──→ Upbit REST API
        ├─ api/websocket ──→ Upbit WebSocket (public, private, info)
        ├─ internal/output (table, json, jsonl, csv)
        ├─ internal/tui (Bubble Tea 화면)
        └─ internal/cache (SQLite 캔들 캐시, 마켓 목록 캐시)
```

| 경로 | 내용 |
|------|------|
| `cmd/upbit` | 진입점 |
| `internal/cli` | 명령 정의, 인자 처리, `tool-schema` |
| `api` | HTTP 클라이언트와 API별 하위 패키지 |
| `types` | 요청, 응답 모델 |
| `ratelimit`, `retry` | 요청 수 제한, 재시도 정책 |
| `internal/i18n` | 한국어, 영어 문구 |
| `docs` | 스킬 원문, 매매 가이드, 랜딩 페이지, Upbit 문서 사본(`docs/upbit-api`) |
| `scripts` | 문서 동기화, 데모 녹화 |

## 빌드와 배포

```bash
make build     # bin/upbit
make install   # ~/.local/bin/upbit
make test      # go test ./... -v
make lint      # go vet ./...
```

- 필요한 것: Go 1.25 이상
- 릴리스: `main`에 push → go-semantic-release가 커밋 메시지로 버전 결정 → goreleaser가 바이너리와 Homebrew 포뮬러 배포
- 버전 규칙: `feat:` minor, `fix:` patch, `docs:` 등은 릴리스 없음
- 문서 동기화: 매일 KST 09:00에 Upbit 문서 변경을 확인해 PR 생성 (`sync-upbit-docs` 워크플로)
- 랜딩 페이지와 스킬 원문: `docs/**` 변경 시 GitHub Pages 배포

| 환경변수 | 용도 | 비밀 |
|----------|------|------|
| `UPBIT_ACCESS_KEY` | API Access Key | 예 |
| `UPBIT_SECRET_KEY` | API Secret Key | 예 |
| `LC_ALL`, `LC_MESSAGES`, `LANG` | 표시 언어 (`ko`로 시작하면 한국어) | 아니오 |
| `XDG_CONFIG_HOME` | 캐시 디렉터리 기준 경로 | 아니오 |

## 문서

- [매매 가이드](docs/trading.ko.md): 주문 유형, 퍼센트 주문, 가격 키워드, 예약 주문
- [에이전트 스킬](docs/skill.md): 명령별 인자 표와 예시
- [Upbit 개발자 센터](https://docs.upbit.com/kr): API 원문
- [릴리스](https://github.com/kyungw00k/upbit/releases): 버전별 변경 내역
- 캔들 차트는 [cli-candlestick-chart](https://github.com/Julien-R44/cli-candlestick-chart)에서 착안
