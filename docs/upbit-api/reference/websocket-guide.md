---
updatedAt: 2026-12-02T02:23:58.000Z
agentTools:
  siteIndex: https://docs.upbit.com/llms.txt
  projectIndex: https://docs.upbit.com/kr/llms.txt
---

# WebSocket 사용 및 에러 안내

업비트 WebSocket 연결 및 데이터 수신을 위한 사용 안내입니다.

## Endpoint

업비트 WebSocket Endpoint는 조회할 데이터에 따라 다음과 같이 구분됩니다.

| 구분      | Endpoint                                   | 지원 데이터 타입                                |
| ------- | ------------------------------------------ | ---------------------------------------- |
| Public  | `wss://api.upbit.com/websocket/v1`         | `ticker`, `trade`, `orderbook`, `candle` |
| Private | `wss://api.upbit.com/websocket/v1/private` | `myOrder`, `myAsset`, `announcement`     |
| Private | `wss://api.upbit.com/websocket/v1/info`    | `indicator`, `indicator_signal`          |

<br />

## TLS

TLS 1.2 이상만 지원합니다(TLS 1.3 권장).

<br />

## 인증

Private WebSocket에 연결하려면 인증이 필요합니다. [인증](https://docs.upbit.com/kr/reference/auth) 가이드를 참고하여 생성한 JWT 토큰을 `Authorization` 헤더에 반드시 Bearer 형식으로 포함하여 요청해야 합니다. 인증 정보가 없거나 검증에 실패하면 연결 단계(Handshake)에서 HTTP `401 Unauthorized`로 거부됩니다. 응답 예시는 [연결 단계 에러](#연결-단계-에러)를 참고해 주세요.

> Authorization: Bearer eyJhb...d8sTw

<Callout icon="❗️" theme="error">
  ### **WebSocket 클라이언트 사용 시 헤더 설정을 지원하지 않을 수 있습니다.**

  일부 WebSocket 클라이언트는 인증에 필요한 커스텀 헤더 설정을 지원하지 않을 수 있습니다. Private WebSocket 연결 시 사용 중인 클라이언트의 `Authorization` 헤더 설정 지원 여부를 확인해 주세요.
</Callout>

<br />

## 데이터 항목

업비트 WebSocket을 통해 조회 및 구독할 수 있는 데이터 항목은 다음과 같습니다.

| 데이터 항목(`type`)     | 설명           | 지원 형식        |
| ------------------ | ------------ | ------------ |
| `ticker`           | 현재가 데이터 수신   | 스냅샷, 실시간 스트림 |
| `trade`            | 체결 데이터 수신    | 스냅샷, 실시간 스트림 |
| `orderbook`        | 호가 데이터 수신    | 스냅샷, 실시간 스트림 |
| `candle.{unit}`    | 캔들 데이터 수신    | 스냅샷, 실시간 스트림 |
| `myAsset`          | 내 자산 데이터 수신  | 실시간 스트림      |
| `myOrder`          | 내 주문 데이터 수신  | 실시간 스트림      |
| `announcement`     | 공지사항 데이터 수신  | 실시간 스트림      |
| `indicator`        | 지표 값 데이터 수신  | 실시간 스트림      |
| `indicator_signal` | 지표 조건 이벤트 수신 | 이벤트 스트림      |

<br />

## 데이터 유형

WebSocket으로 수신하는 데이터 유형은 다음과 같습니다.

* **스냅샷** 데이터란, 요청 시점의 정보를 1회 수신하는 방식입니다.
* **실시간 스트림**은 WebSocket 연결이 유지되는 동안 지속적으로 정보가 수신되는 방식으로, 데이터 항목에 따라 일정한 갱신 주기마다 또는 이벤트가 발생하는 시점에 정보를 수신할 수 있습니다.
* **이벤트 스트림**은 `indicator_signal`에서 사용하는 방식으로, 구독 이후 지표 조건이 충족되는 시점에만 정보를 수신합니다. 스냅샷은 제공되지 않습니다.

<br />

## 요청 메시지의 구조와 형식

데이터 전송 요청 메시지는 JSON 배열(Array) 형식이며, 아래의 Object들로 구성됩니다.

```text 요청 메시지 구조
[
  {"ticket": "UNIQUE_TICKET"},                         // Ticket Object
  {"type": "ticker", "codes": ["KRW-BTC", "KRW-ETH"]}, // Data Type Object
  {"type": "orderbook", "codes": ["KRW-BTC"]},         // Data Type Object
  {"format": "DEFAULT"}                                // Format Object (선택)
]
```

<br />

### Ticket Object

배열의 첫 번째 요소로 Ticket Object를 입력합니다.

| 필드명      | 형식     | 필수 여부    | 설명                                          |
| -------- | ------ | -------- | ------------------------------------------- |
| `ticket` | String | Required | 요청 티켓의 고유 식별자. UUID 등 고유성을 보장하는 문자열을 사용합니다. |

### Data Type Object

배열의 두 번째 요소 부터 조회하고자 하는 데이터 요청 Object를 입력합니다. 2개 이상의 Object를 입력하여 동시에 여러 데이터를 요청 및 수신할 수 있습니다. 데이터 구독 요청의 공통 필드인 `type` 필드를 제외한 **항목별 요청 Object 명세와 응답 명세는 항목별 Reference 문서를 참고해 주시기 바랍니다.**

| 필드명                | 형식            | 필수 여부       | 설명                                                                                                                                                                                                                                                                                                                          |
| ------------------ | ------------- | ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `type`             | String        | Required    | 수신하고자 하는 데이터 항목을 지정합니다. 자세한 내용은 아래 `type` 목록을 참고해 주세요.                                                                                                                                                                                                                                                                      |
| `codes`            | List\[String] | Conditional | 조회 또는 구독할 페어 코드 목록입니다. 데이터 타입에 따라 필수 여부가 다릅니다.                                                                                                                                                                                                                                                                              |
| `level`            | String        | Optional    | 호가 모아보기 단위입니다.<br />[호가(Orderbook)](https://docs.upbit.com/kr/reference/websocket-orderbook)에서 사용할 수 있습니다.                                                                                                                                                                                                                  |
| `categories`       | List\[String] | Optional    | 수신할 공지사항 카테고리 목록입니다.<br />[공지사항(Announcement)](https://docs.upbit.com/kr/reference/websocket-announcement)에서 사용할 수 있습니다.                                                                                                                                                                                                    |
| `include_body`     | Boolean       | Optional    | 공지사항 본문 포함 여부입니다.<br />[공지사항(Announcement)](https://docs.upbit.com/kr/reference/websocket-announcement)에서 사용할 수 있습니다.                                                                                                                                                                                                       |
| `timeframe`        | String        | Conditional | 지표 계산에 사용할 캔들 단위입니다.<br />[지표 값(Indicator)](https://docs.upbit.com/kr/reference/websocket-indicator), [지표 조건 이벤트(Indicator Signal)](https://docs.upbit.com/kr/reference/websocket-indicator-signal)에서 사용할 수 있습니다.                                                                                                           |
| `indicators`       | List\[Object] | Conditional | 구독할 지표 또는 지표 조건 목록입니다. [지표 값(Indicator)](https://docs.upbit.com/kr/reference/websocket-indicator), [지표 조건 이벤트(Indicator Signal)](https://docs.upbit.com/kr/reference/websocket-indicator-signal)에서 사용할 수 있습니다.                                                                                                              |
| `is_only_snapshot` | Boolean       | Optional    | 스냅샷 데이터만 요청할지 여부입니다.<br />[현재가(Ticker)](https://docs.upbit.com/kr/reference/websocket-ticker), [체결(Trade)](https://docs.upbit.com/kr/reference/websocket-trade), [호가(Orderbook)](https://docs.upbit.com/kr/reference/websocket-orderbook), [캔들(Candle)](https://docs.upbit.com/kr/reference/websocket-candle)에서 사용할 수 있습니다. |
| `is_only_realtime` | Boolean       | Optional    | 실시간 스트림 데이터만 요청할지 여부입니다. [현재가(Ticker)](https://docs.upbit.com/kr/reference/websocket-ticker), [체결(Trade)](https://docs.upbit.com/kr/reference/websocket-trade), [호가(Orderbook)](https://docs.upbit.com/kr/reference/websocket-orderbook), [캔들(Candle)](https://docs.upbit.com/kr/reference/websocket-candle)에서 사용할 수 있습니다.  |

### type별 Reference

| `type`             | Reference                                                                                     |
| ------------------ | --------------------------------------------------------------------------------------------- |
| `ticker`           | [현재가(Ticker)](https://docs.upbit.com/kr/reference/websocket-ticker)                           |
| `trade`            | [체결(Trade)](https://docs.upbit.com/kr/reference/websocket-trade)                              |
| `orderbook`        | [호가(Orderbook)](https://docs.upbit.com/kr/reference/websocket-orderbook)                      |
| `candle.{unit}`    | [캔들(Candle)](https://docs.upbit.com/kr/reference/websocket-candle)                            |
| `myAsset`          | [내 자산(MyAsset)](https://docs.upbit.com/kr/reference/websocket-myasset)                        |
| `myOrder`          | [내 주문 및 체결(MyOrder)](https://docs.upbit.com/kr/reference/websocket-myorder)                   |
| `announcement`     | [공지사항(Announcement)](https://docs.upbit.com/kr/reference/websocket-announcement)              |
| `indicator`        | [지표 값(Indicator)](https://docs.upbit.com/kr/reference/websocket-indicator)                    |
| `indicator_signal` | [지표 조건 이벤트(Indicator Signal)](https://docs.upbit.com/kr/reference/websocket-indicator-signal) |

### Format Object

배열의 마지막 요소로 Format Object를 선택적으로 입력합니다. SIMPLE 포맷은 필드 이름을 축약해 반환하므로(예: `code`는 `cd`) 수신 데이터 크기를 줄일 때 유용합니다.

| 필드명    | 형식     | 필수 여부    | 설명                                                                                                                                                                                                                                    |
| ------ | ------ | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| format | String | Optional | 수신하고자 하는 데이터 포맷입니다. `DEFAULT`,`SIMPLE`,`JSON_LIST`,`SIMPLE_LIST` 중 하나를 입력할 수 있습니다.<br /><br />· `DEFAULT` : 기본 포맷.<br />· `SIMPLE` : 간략한 포맷. 각 필드가 축약어 형태로 반환됩니다.<br />· `JSON_LIST` : 리스트 포맷.<br />· `SIMPLE_LIST` : 축약어 형태의 리스트 포맷. |

<br />

## 연결 및 요청 테스트

### 클라이언트 준비 및 연결

wscat 또는 telsocket 클라이언트로 업비트 WebSocket 연결을 간단히 테스트할 수 있습니다.

```shell Shell - wscat 사용 예제
$ npm install -g wscat
$ wscat -c wss://api.upbit.com/websocket/v1
connected (press CTRL+C to quit)
```

```shell Shell - telsocket 사용 예제
$ telsocket -url wss://api.upbit.com/websocket/v1
Connected!
```

<br />

### 첫 요청 보내기

아래와 같이 요청 메시지를 전송하면 KRW-BTC 페어의 현재가 실시간 스트림을 구독할 수 있습니다.

```shell
$ telsocket -url wss://api.upbit.com/websocket/v1
Connected!
[{"ticket":"test"},{"type":"ticker","codes":["KRW-BTC"]}]
{"type":"ticker","code":"KRW-BTC","opening_price":109165000.0,"high_price":110117000.0,"low_price":108958000.0,"trade_price":109868000.0,"prev_closing_price":109165000.0,"acc_trade_price":59726546304.62442,"change":"RISE","change_price":703000.0,"signed_change_price":703000.0,"change_rate":0.006439793,"signed_change_rate":0.006439793,"ask_bid":"BID","trade_volume":9.101e-05,"acc_trade_volume":544.24861805,"trade_date":"20260826","trade_time":"072400","trade_timestamp":1787729040682,"acc_ask_volume":271.9810004,"acc_bid_volume":272.26761765,"highest_52_week_price":179869000.0,"highest_52_week_date":"2025-10-09","lowest_52_week_price":88342000.0,"lowest_52_week_date":"2026-08-14","market_state":"ACTIVE","is_trading_suspended":false,"delisting_date":null,"market_warning":"NONE","timestamp":1787729042606,"acc_trade_price_24h":198189163442.74924,"acc_trade_volume_24h":1807.38027625,"stream_type":"SNAPSHOT"}
...
```

`is_only_snapshot`, `is_only_realtime`을 지정하지 않으면 스냅샷을 먼저 수신한 뒤 실시간 스트림을 계속 수신합니다.

### 포맷별 요청 및 응답 예시

아래 응답은 설명을 위해 일부 필드와 항목을 생략한 예시입니다.

원화-비트코인(KRW-BTC) 페어와 원화-이더리움(KRW-ETH) 페어의 체결 정보를 간소화된 포맷(SIMPLE)으로 수신하고 싶은 경우 다음과 같이 요청할 수 있습니다.

```text SIMPLE
$ telsocket -url wss://api.upbit.com/websocket/v1
Connected!

[{"ticket":"test"},{"type":"trade","codes":["KRW-BTC","KRW-ETH"]},{"format":"SIMPLE"}]
{"ty":"trade","cd":"KRW-BTC","tms":1787728554853,"td":"2026-08-26","ttm":"07:15:54","ttms":1787728554797,"tp":109847000.0,"tv":0.00509799,"ab":"ASK","pcp":109165000.0,"c":"RISE","cp":682000.0,"sid":17877285547970000,"bap":109867000,"bas":0.0099545,"bbp":109847000,"bbs":0.1583673,"st":"SNAPSHOT"}
...
```

```text JSON_LIST
$ telsocket -url wss://api.upbit.com/websocket/v1
Connected!

[{"ticket":"test"},{"type":"orderbook","codes":["KRW-BTC","KRW-ETH","KRW-XRP"]},{"format":"JSON_LIST"}]

[
  {
    "type": "orderbook",
    "code": "KRW-BTC",
    "timestamp": 1751854223422,
    "total_ask_size": 5.62766605,
    "total_bid_size": 2.05887046,
    "orderbook_units": [
      {
        "ask_price": 148961000.0,
        "bid_price": 148960000.0,
        "ask_size": 0.07029618,
        "bid_size": 0.03754714
      }
    ],
    "stream_type": "SNAPSHOT",
    "level": 0
  }
]
```

```text SIMPLE_LIST
$ telsocket -url wss://api.upbit.com/websocket/v1
Connected!

[{"ticket":"test"},{"type":"orderbook","codes":["KRW-BTC","KRW-ETH","KRW-XRP"]},{"format":"SIMPLE_LIST"}]

[
  {
    "ty": "orderbook",
    "cd": "KRW-BTC",
    "tms": 1751854413122,
    "tas": 6.24428096,
    "tbs": 1.87774193,
    "obu": [
      {
        "ap": 149061000,
        "bp": 149054000,
        "as": 0.02035833,
        "bs": 0.03354488
      }
    ],
    "lv": 0
  }
]
```

<Accordion title="그 외 요청 예시" icon="fa-info-circle">
  - KRW-BTC, BTC-XRP 페어의 실시간 체결 스트림 구독<br />\[{"ticket":"UNIQUE_TICKET"},{"type":"trade","codes":["KRW-BTC","BTC-XRP"]}]

  - KRW-BTC, BTC-XRP 페어의 실시간 호가 스트림 구독<br />\[{"ticket":"UNIQUE_TICKET"},{"type":"orderbook","codes":["KRW-BTC","BTC-XRP"]}]

  - KRW-BTC 페어의 1\~3호가, BTC-XRP 페어의 실시간 1\~5호가 스트림 구독<br />\[{"ticket":"UNIQUE_TICKET"},{"type":"orderbook","codes":["KRW-BTC.3","BTC-XRP.5"]}]

  - KRW-BTC 페어의 체결 정보, KRW-ETH 페어의 실시간 호가 스트림 구독<br />\[{"ticket":"UNIQUE_TICKET"},{"type":"trade","codes":["KRW-BTC"]},{"type":"orderbook","codes":["KRW-ETH"]}]

  - KRW-BTC 페어의 체결, KRW-ETH 페어의 호가, KRW-XRP 페어의 현재가 스트림 구독<br />\[{"ticket":"UNIQUE_TICKET"},{"type":"trade","codes":["KRW-BTC"]},{"type":"orderbook","codes":["KRW-ETH"]},{"type":"ticker", "codes":["KRW-XRP"]}]

  - 공지사항 실시간 스트림 구독<br />\[{"ticket":"UNIQUE_TICKET"},{"type":"announcement"}]

  - trade, wallet 카테고리의 공지사항을 본문 포함하여 실시간 스트림 구독<br />\[{"ticket":"UNIQUE_TICKET"},{"type":"announcement","categories":["trade","wallet"],"include_body":true}]
</Accordion>

<br />

## 연결 관리

### 연결 유지

업비트 WebSocket 서버는 안정적인 연결 관리와 유지를 위한 [PING/PONG Frame](https://tools.ietf.org/html/rfc6455#section-5.5.2)을 지원합니다.

* WebSocket 서버는 기본적으로 아무런 데이터도 송수신되지 않은 채 120초가 경과하면 Idle Timeout으로 WebSocket 연결을 종료합니다.
* 클라이언트는 서버로 주기적으로 PING Frame을 보내 자동 연결 종료를 방지하고 연결 상태를 확인할 수 있습니다.
* PING Frame 요청을 보내는 별도의 구현이 어려운 경우, `PING` 메시지를 송신하여 연결을 유지할 수 있습니다. 연결이 정상적으로 유지되고 있는 경우, 아래와 같이 서버는 클라이언트에게 10초 간격으로  `UP` 상태 메시지를 전송합니다.

```shell
$ telsocket -url wss://api.upbit.com/websocket/v1
Connected!
PING
{"status":"UP"}
{"status":"UP"}
{"status":"UP"}
...
```

### Private WebSocket 동시 연결 수 제한

Private WebSocket에는 요청 수 제한과 별도로 **포켓별 동시 연결 수 제한**이 적용됩니다. Public WebSocket(`wss://api.upbit.com/websocket/v1`)은 적용 대상이 아닙니다.

| Endpoint                                   | 포켓별 최대 동시 연결 수 |
| ------------------------------------------ | -------------- |
| `wss://api.upbit.com/websocket/v1/private` | 5개             |
| `wss://api.upbit.com/websocket/v1/info`    | 5개             |

* 동시 연결 수는 연결에 사용한 API Key가 속한 포켓을 기준으로 산정하며, 서로 다른 포켓은 각각 독립된 한도를 가집니다.
* 사용하지 않는 연결은 종료하고, 같은 Endpoint가 지원하는 여러 데이터 타입은 하나의 연결에서 함께 구독해 주세요.
* 한도를 초과한 신규 연결 요청은 HTTP `429 Too Many Requests`와 `too_many_connections` 오류로 거부됩니다. 응답 예시는 <Anchor target="_blank" href="#연결-단계-에러">연결 단계 에러</Anchor>를 참고해 주세요.
* 동시 연결 수 한도는 서비스 상황에 따라 변경되거나 추가 제한이 적용될 수 있습니다.

<br />

## 압축

업비트 WebSocket 서버는 더 빠르고 효율적인 데이터 전송을 위해 [압축(Compression)](https://tools.ietf.org/html/rfc7692)  기능을 제공합니다.

* 사용 중인 WebSocket 클라이언트 또는 라이브러리에서 압축 옵션을 지원하는 경우, 해당 옵션을 활성화하여 압축 형식으로 데이터를 주고받을 수 있습니다.
* 압축 해제는 클라이언트 또는 라이브러리가 처리하므로 별도로 구현할 필요가 없습니다.

<br />

## 요청 수 제한

WebSocket 요청 수 제한 정책은 [요청 수 제한(Rate Limits)](https://docs.upbit.com/kr/reference/rate-limits) 문서를 참고해 주세요.

<br />

## 에러 안내

WebSocket 에러는 발생 시점에 따라 구분됩니다.

* **연결 단계(Handshake) 에러:** 연결이 수립되기 전에 HTTP 응답으로 반환됩니다. [연결 단계 에러](#연결-단계-에러)를 참고해 주세요.
* **연결 이후 에러:** 연결 수립 후 요청 메시지를 처리하는 과정에서 아래 JSON 형식으로 반환됩니다.

WebSocket 연결 후 요청에 대한 에러 발생 시, 응답은 다음과 같은 JSON 형식으로 반환됩니다.

```json Error Response
{
  "error": {
    "name": "ERROR_NAME",
    "message": "ERROR_MESSAGE"
  }
}
```

```json Example - WRONG_FORMAT
{
  "error": {
    "name": "WRONG_FORMAT",
    "message": "Format이 맞지 않습니다."
  }
}
```

반환될 수 있는 주요 `error.name` 목록은 아래와 같습니다.

| `error.name`       | 발생 이유                         |
| ------------------ | ----------------------------- |
| `INVALID_AUTH`     | 인증 정보 누락 또는 인증 토큰 검증 실패       |
| `WRONG_FORMAT`     | 요청 형식 위반                      |
| `NO_TICKET`        | 티켓 필드 누락                      |
| `NO_TYPE`          | 타입 필드 누락                      |
| `NO_CODES`         | 코드 필드 누락                      |
| `INVALID_PARAM`    | 필수 요청 파라미터 누락 또는 지원하지 않는 값 요청 |
| `TOO_MANY_REQUEST` | 데이터 요청 메시지 한도 초과              |

에러 응답의 `message` 값은 변경될 수 있으므로, 오류 처리 시에는 `error.name` 값을 기준으로 판단해 주세요. 요청 검증에 실패하거나 요청 한도를 초과하면 서버는 에러 응답을 전송한 뒤 WebSocket 연결을 종료합니다.

### 연결 단계 에러

아래 에러는 WebSocket 연결 요청 시 HTTP 응답으로 반환되며, 이 경우 연결이 수립되지 않습니다. 클라이언트 또는 라이브러리에 따라 연결 실패로만 표시될 수 있으므로, HTTP 상태 코드와 응답 본문을 확인해 주세요.

| HTTP Status Code        | `error.name`             | 발생 이유                                                                                             |
| ----------------------- | ------------------------ | ------------------------------------------------------------------------------------------------- |
| `401 Unauthorized`      | `no_authorization_token` | Private WebSocket 연결 요청에 `Authorization` 헤더가 없음 (헤더 설정 미지원 클라이언트 포함)                              |
| `401 Unauthorized`      | `invalid_jwt`            | `Authorization` 헤더 값이 유효한 Bearer JWT 형식이 아님                                                       |
| `401 Unauthorized`      | `invalid_access_key`     | JWT 서명이 맞지 않거나 `access_key`·`nonce` 클레임이 없음                                                       |
| `429 Too Many Requests` | —                        | WebSocket 연결 요청 수 제한(초당 5회) 초과. [요청 수 제한](#요청-수-제한) 참고                                            |
| `429 Too Many Requests` | `too_many_connections`   | Private WebSocket 동시 연결 수 제한 초과. [Private WebSocket 동시 연결 수 제한](#private-websocket-동시-연결-수-제한) 참고 |

```json Example - too_many_connections
{
  "error": {
    "name": "too_many_connections",
    "message": "허용된 Private WebSocket 동시 연결 수를 초과했습니다."
  }
}
```

# 같은 수준의 페이지

* [개요](https://docs.upbit.com/kr/reference/api-overview.md)
* [인증](https://docs.upbit.com/kr/reference/auth.md)
* [요청 수 제한(Rate Limits)](https://docs.upbit.com/kr/reference/rate-limits.md)
* [REST API 사용 및 에러 안내](https://docs.upbit.com/kr/reference/rest-api-guide.md)