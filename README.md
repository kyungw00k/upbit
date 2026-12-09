# upbit — AI 친화적 Upbit 거래소 CLI

[English](README.en.md)

> 사람과 AI 에이전트 모두를 위해 설계된 유일한 Upbit CLI.

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev)
[![Go Reference](https://pkg.go.dev/badge/github.com/kyungw00k/upbit.svg)](https://pkg.go.dev/github.com/kyungw00k/upbit)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/kyungw00k/upbit)](https://github.com/kyungw00k/upbit/releases)

> [!WARNING]
> 비공식 도구입니다. 주문·출금·자산 이전·코인빌리기는 실제 자산에 대해 실행되며 되돌릴 수 없는 경우가 있습니다.
> 이 CLI를 사용해 발생한 투자 손실이나 그 밖의 손해에 대해 제작자는 책임지지 않습니다. 사용에 따른 판단과 책임은 사용자 본인에게 있습니다.

## 데모

![demo](docs/demo.ko.gif)

## 설치

```bash
curl -sSL https://kyungw00k.dev/upbit/install.sh | sh    # 빠른 설치
brew install kyungw00k/cli/upbit                          # Homebrew
```

## Go 모듈

Go 프로젝트에서 Upbit API 클라이언트를 직접 사용할 수 있습니다:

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

### 패키지

| 패키지 | Import 경로 | 설명 |
|--------|-------------|------|
| API 클라이언트 | `github.com/kyungw00k/upbit/api` | JWT 인증, Rate Limit, 자동 재시도 HTTP 클라이언트 |
| 시세 조회 | `github.com/kyungw00k/upbit/api/quotation` | 시세 데이터 (현재가, 캔들, 호가, 체결) |
| 거래 | `github.com/kyungw00k/upbit/api/exchange` | 거래 (잔고, 주문) |
| 코인빌리기 | `github.com/kyungw00k/upbit/api/lending` | 코인빌리기 (가능 정보, 신청, 상환, 내역) |
| 입출금 | `github.com/kyungw00k/upbit/api/wallet` | 입금, 출금, 트래블룰 검증 |
| 포켓 | `github.com/kyungw00k/upbit/api/pocket` | 포켓 목록·잔고·API 키, 포켓 간 자산 이전 |
| WebSocket | `github.com/kyungw00k/upbit/api/websocket` | 자동 재연결 실시간 스트리밍 |
| 타입 | `github.com/kyungw00k/upbit/types` | 데이터 모델 (Ticker, Candle, Order 등) |

## 빠른 시작

```bash
upbit ticker KRW-BTC                           # 현재가 조회
upbit candle KRW-BTC -i 1d --from 2025-01-01   # 과거 캔들 (캐시 지원)
upbit watch candle KRW-BTC -i 1m               # 실시간 캔들스틱 차트 (TUI)

export UPBIT_ACCESS_KEY=... UPBIT_SECRET_KEY=...
upbit buy KRW-BTC -p 100000000 -V 0.001        # 지정가 매수
upbit buy KRW-BTC -p now -V 50%                # 현재가로 잔고 50% 매수
upbit sell KRW-BTC -V 100%                     # 전량 시장가 매도
upbit balance                                   # 포트폴리오 (KRW 평가액)
```

## 주요 기능

**AI 퍼스트** — `upbit tool-schema`로 LLM/MCP 도구 호출용 JSON Schema 내보내기. Non-TTY 환경에서 자동 JSON 출력으로 AI 에이전트 파이프라인에 최적.

**실시간 TUI** — `watch ticker/orderbook/trade/candle`을 Bubble Tea 기반으로 제공. Tab 키로 복수 마켓 전환. ASCII 캔들스틱 차트와 거래량 패널.

**스마트 트레이딩** — 호가 단위 자동 보정, 퍼센트 주문(`-V 50%`, `-t 100%`), 가격 키워드(`-p now/open/low/high`), 최유리 지정가(`--best`), 예약 주문(`--watch`). [매수/매도 상세 가이드](docs/trading.ko.md)

**캔들 캐시** — SQLite 캐시와 `--from` 자동 페이지네이션으로 전체 이력 조회. `upbit cache`로 확인, `--clear`로 삭제.

**다국어** — `LANG=ko_KR` → 한국어, 기본값 → 영어. POSIX 로케일 표준 (LC_ALL > LC_MESSAGES > LANG).

**자체 업데이트** — `upbit update`로 GitHub Releases에서 최신 버전 다운로드 (SHA256 검증). `--check`로 미리보기.

## 명령어

전체 목록은 `upbit --help`를 참고하세요. 주요 명령어:

| 카테고리 | 명령어 |
|---------|--------|
| 시세 | `ticker`, `candle`, `orderbook`, `orderbook-levels`, `trades`, `market`, `tick-size` |
| 거래 | `buy`, `sell`, `balance`, `order list/show/cancel/replace/chance` |
| 코인빌리기 | `lending chance/borrow/repay/add-collateral/list/show/status` |
| 입출금 | `wallet`, `deposit list/show/address`, `deposit address create`, `withdraw list/show/request/cancel`, `travelrule vasps/verify-txid/verify-uuid` |
| 포켓 | `pocket list/balance/apikeys`, `pocket transfer send/list`, `pocket universal send/list` |
| 실시간 | `watch ticker/orderbook/trade/candle/my-order/my-asset/announcement/indicator` |
| 유틸리티 | `tool-schema`, `api-keys`, `cache`, `update` |

## 출력

```bash
upbit ticker KRW-BTC              # 테이블 (터미널)
upbit ticker KRW-BTC | jq .       # JSON (파이프, 자동)
upbit ticker KRW-BTC -o csv       # CSV
upbit ticker KRW-BTC --json price # 필드 선택
```

| 컨텍스트 | 기본값 | 변경 |
|---------|--------|------|
| 터미널 (TTY) | 정렬된 테이블 | `-o json`, `-o csv` |
| 파이프 (Non-TTY) | 압축 JSON | `-o table`, `-o jsonl` |

## 인증

API 키는 **환경변수에서만** 읽으며, 디스크에 저장하지 않습니다.

```bash
export UPBIT_ACCESS_KEY=your_access_key
export UPBIT_SECRET_KEY=your_secret_key
```

시세 조회 명령어는 인증 없이 사용할 수 있습니다.
거래, 코인빌리기, 입출금, 실시간 개인 스트림(`watch my-order`, `watch my-asset`, `watch announcement`, `watch indicator`)은 인증이 필요합니다.

- `watch announcement`, `watch indicator`는 키만 있으면 되고 별도 권한이 필요 없습니다.
- `lending`은 **메인포켓** API 키에 코인빌리기(`lending`) 권한이 있어야 하며, 업비트에서 코인빌리기 약관에 동의한 계정만 쓸 수 있습니다.

## 실시간 TUI

Watch 명령은 [Bubble Tea](https://github.com/charmbracelet/bubbletea) 기반 전체 화면 터미널 UI를 제공합니다:

- **watch ticker** — 실시간 가격 테이블 (상승=초록, 하락=빨강)
- **watch orderbook** — 스프레드 중심 매수/매도 호가 차트
- **watch trade** — 체결 스트림 스크롤
- **watch candle** — ASCII 캔들스틱 차트 + 거래량 바

복수 마켓: Tab 또는 ←/→로 전환

```bash
upbit watch ticker KRW-BTC KRW-ETH KRW-XRP
upbit watch orderbook KRW-BTC
upbit watch candle KRW-BTC -i 1m
```

### 공지·지표 스트림

`watch announcement`와 `watch indicator`는 TUI가 아니라 한 줄씩 출력합니다 (파이프에서는 JSON Lines).

```bash
upbit watch announcement -c trade,wallet            # 공지사항 (카테고리 필터, --body 로 본문 포함)
upbit watch indicator KRW-BTC -i 5m -I rsi:period=14 -I macd:fast=12,slow=26,signal_period=9
upbit watch indicator KRW-BTC -I rsi:period=14@overbought:threshold=70   # 조건 충족 시에만 이벤트
```

- 지표는 `-I type[:key=value,...][@trigger[:key=value,...]]` 형식으로 여러 번 지정합니다. `@trigger`가 없으면 캔들 마감마다 값을, 있으면 조건이 충족으로 바뀔 때만 이벤트를 받습니다.
- 지표 값은 캔들이 마감될 때 전송되므로 구독 직후에는 출력이 없습니다. KRW 마켓만 지원합니다.
- 인증이 필요한 스트림은 엔드포인트별로 포켓당 동시 연결 5개까지입니다.

## 코인빌리기

보유 자산을 담보로 코인을 빌리는 [업비트 코인빌리기](https://docs.upbit.com/kr/reference/lending-overview)를 CLI로 이용합니다.

```bash
upbit lending chance                                             # 빌릴 수 있는 자산·담보 조건·내 한도
upbit lending borrow BTC --amount 0.01 -C KRW:1500000 --test     # 예상 LTV만 확인 (신청 안 함)
upbit lending borrow BTC --amount 0.01 -C KRW:1500000 -C ETH:0.2 # 신규 신청
upbit lending borrow BTC --amount 0.005                          # 진행 중인 BTC 건에 추가 신청
upbit lending list                                               # 진행 중인 건 + 현재 LTV
upbit lending show --history                                     # 거래 내역
upbit lending add-collateral -C KRW:500000                       # 담보 추가 (LTV 낮추기)
upbit lending repay --amount 0.004                               # 일부 상환
upbit lending repay --full                                       # 전체 상환
upbit lending status --id <identifier>                           # 요청 처리 결과 확인
```

- **대상 지정**: `repay`, `add-collateral`, `show`는 빌린 자산(`BTC`) 또는 uuid로 대상을 지정하고, 진행 중인 건이 하나면 생략할 수 있습니다.
- **신규와 추가**: `borrow`에 담보(`-C`)를 주면 신규 신청, 없으면 진행 중인 건에 추가 신청입니다. 추가 신청은 만기가 연장되지 않습니다.
- **비동기 처리**: 신청·상환은 접수 후 처리됩니다. 기본으로 결과가 나올 때까지 기다리며 `--no-wait`로 접수 응답만 받을 수 있습니다.
- **응답을 못 받았을 때**: 다시 실행하면 중복될 수 있습니다. 출력된 identifier로 `lending status --id`를 먼저 확인하세요.
- **되돌릴 수 없는 동작**: 담보를 추가한 건은 이후 추가 신청을 할 수 없습니다. `repay --with-collateral`은 담보를 시장에서 처분해 전액 상환하며 별도 수수료가 붙습니다.
- **LTV 관리**: 업비트는 LTV 알림을 제공하지 않습니다. LTV가 강제상환 기준에 닿으면 담보가 처분되므로 `lending list`로 주기적으로 확인하세요.
- 쓰기 명령은 실행 전 확인을 받습니다(기본값: 아니오). 스크립트에서는 `--force`가 필요합니다.

## 포켓

포켓은 업비트 계정 하나 안에서 자산을 목적별로 나눠 담는 칸입니다. 메인포켓 1개가 기본으로 있고 서브포켓을 최대 5개까지 만들 수 있습니다.

**어느 포켓에서 실행되는지는 API 키가 정합니다.** `buy`, `sell`, `balance`, `order` 등은 그 키를 발급한 포켓에 대해 동작하며, 포켓을 고르는 옵션은 없습니다. 다른 포켓에서 거래하려면 그 포켓의 키로 바꿔 실행하세요.

```bash
upbit pocket list                                        # 포켓 목록과 UUID
upbit pocket balance <uuid>                              # 서브포켓 잔고
upbit pocket apikeys                                     # 포켓별 API 키
upbit pocket transfer send <to> KRW 100000               # 이 키의 포켓에서 다른 포켓으로 이전
upbit pocket universal send <from> <to> KRW 100000       # 메인포켓 키로 임의의 두 포켓 사이 이전
upbit pocket transfer list                               # 이전 내역
```

- `pocket list/balance/apikeys/universal`은 메인포켓 키에 포켓관리 권한이 있어야 합니다. `pocket transfer`는 서브포켓 키에서 씁니다.
- 요청 수 제한과 인증 웹소켓의 동시 연결 수 제한은 포켓 단위로 적용됩니다.
- 서브포켓은 외부 입출금을 할 수 없고, `lending`은 메인포켓 키로만 쓸 수 있습니다.

## 캔들 캐시

```bash
upbit candle KRW-BTC --from 2025-01-01   # 자동 페이지네이션 (SQLite 캐시)
upbit candle KRW-BTC --from 2025-01-01 --no-cache
upbit cache                               # 캐시 정보
upbit cache --clear                       # 캐시 삭제
```

## AI 에이전트 연동

AI 에이전트용 upbit 스킬 설치:

```bash
curl -sSL https://kyungw00k.dev/upbit/install-skill.sh | sh
```

`~/.agents/skills/upbit/` ([agentskills.io](https://agentskills.io))과 `.claude/skills/upbit/` (Claude Code) 양쪽에 설치됩니다.

### LLM 도구 호출용 스키마

```bash
upbit tool-schema          # 전체 명령 JSON Schema
upbit tool-schema buy      # 특정 명령 (응답 스키마 포함)
```

## 자체 업데이트

```bash
upbit update          # 최신 버전 다운로드 및 설치
upbit update --check  # 확인만 하고 다운로드하지 않음
```

단일 정적 바이너리, 런타임 의존성 없음. 크로스 플랫폼: Linux, macOS, Windows (amd64, arm64).

## Claude Code Skill

AI 에이전트가 upbit를 자동으로 활용할 수 있는 Claude Code 스킬이 제공됩니다.

```
/plugin marketplace add kyungw00k/skills
/plugin install cli-tools@kyungw00k-skills
```

## 감사의 글

- 캔들스틱 차트는 [cli-candlestick-chart](https://github.com/Julien-R44/cli-candlestick-chart)에서 영감을 받았습니다

## 라이선스

MIT
