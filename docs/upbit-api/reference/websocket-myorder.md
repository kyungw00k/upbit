---
updatedAt: 2026-12-02T02:32:15.000Z
agentTools:
  siteIndex: https://docs.upbit.com/llms.txt
  projectIndex: https://docs.upbit.com/kr/llms.txt
---

# 내 주문 및 체결 (MyOrder)

내 주문 및 체결 데이터를 WebSocket으로 수신하기 위한 요청 및 구독 데이터 예시를 제공합니다.

## **WebSocket Endpoint**

| 구분      | Endpoint                                   |
| ------- | ------------------------------------------ |
| Private | `wss://api.upbit.com/websocket/v1/private` |

<Callout icon="fad fa-triangle-exclamation" theme="error">
  ### **Private WebSocket 연결 관리 안내**

  * `/websocket/v1/private`**&#x20;Endpoint에는 포켓별 동시 연결 수 한도(최대 5개)가 적용됩니다.** 한도를 초과한 신규 연결은 HTTP 429 `too_many_connections` 오류로 거부됩니다.
  * 같은 포켓의 여러 API Key로 유지하는 연결은 합산되며, Endpoint별 한도는 별도로 적용됩니다. 사용하지 않는 연결은 종료해 주세요. 자세한 내용은 <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide#private-websocket-동시-연결-수-제한">WebSocket 사용 및 에러 안내</Anchor>를 참고해 주세요.
</Callout>

<Callout icon="fad fa-circle-info" theme="info">
  ### **주문 또는 체결이 없으면 데이터가 전송되지 않습니다.**

  내 주문 및 체결 데이터의 경우 실제 주문 또는 체결이 발생할 때만 해당 내용이 실시간 스트림으로 전송됩니다. 장시간 데이터가 수신되지 않는 경우에도 연결이 유지되도록 <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide">WebSocket 사용 안내</Anchor>의 연결 유지 항목을 참고해주세요.
</Callout>

<br />

## Request 메시지 형식

내 주문 및 체결 데이터 수신을 요청하기 위해서는 WebSocket 연결 이후 아래 구조의 JSON Object를 생성한 뒤 요청 메시지의 Data Type Object로 포함하여 전송해야 합니다. <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide#:~:text=%EB%93%A4%EC%9D%84%20%ED%8F%AC%ED%95%A8%ED%95%B4%EC%95%BC%20%ED%95%A9%EB%8B%88%EB%8B%A4.-,Ticket%20Object,-%EB%B0%B0%EC%97%B4%EC%9D%98%20%EC%B2%AB%EB%B2%88%EC%A7%B8%20%EC%9A%94%EC%86%8C%EB%A1%9C">Ticket</Anchor>, <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide#:~:text=%EC%82%AC%EC%9A%A9%ED%95%A0%20%EC%88%98%20%EC%9E%88%EC%8A%B5%EB%8B%88%EB%8B%A4.-,Format%20Object,-%EB%B0%B0%EC%97%B4%EC%9D%98%20%EB%A7%88%EC%A7%80%EB%A7%89%20%EC%9A%94%EC%86%8C%EB%A1%9C">Format 필드</Anchor>를 포함한 전체 WebSocket 데이터 요청 메시지 명세는 <Anchor target="_blank" href="ref:websocket-guide">WebSocket 사용 안내</Anchor> 문서를 참고해주세요.

| 필드명   | 타입          | 내용                                                        | 필수 여부    | 기본 값                                    |
| ----- | ----------- | --------------------------------------------------------- | -------- | --------------------------------------- |
| type  | String      | 수신할 데이터 타입.<br />내 주문 및 체결 데이터를 요청하는 경우 `myOrder`로 지정합니다. | Required |                                         |
| codes | List:String | 수신할 페어 코드 목록.<br />페어 코드는 대문자로 입력해야 합니다.                  | Optional | 생략하거나 빈 배열로 요청할 경우 모든 마켓에 대한 정보를 수신합니다. |

<br />

## 구독 데이터 명세

| 필드명               | 축약형  | 내용                                                                 | 타입      | 값                                                                                                                            |
| ----------------- | ---- | ------------------------------------------------------------------ | ------- | ---------------------------------------------------------------------------------------------------------------------------- |
| type              | ty   | 타입                                                                 | String  | `myOrder`                                                                                                                    |
| code              | cd   | 페어 코드<br />(예시: `KRW-BTC`)                                         | String  |                                                                                                                              |
| uuid              | uid  | 주문의 유일 식별자                                                         | String  |                                                                                                                              |
| ask\_bid          | ab   | 매수/매도 구분                                                           | String  | `ASK` : 매도<br />`BID` : 매수                                                                                                   |
| order\_type       | ot   | 주문 타입                                                              | String  | `limit`: 지정가 주문<br />`price`: 시장가 매수 주문 <br />`market`: 시장가 매도 주문 <br />`best`: 최유리 지정가 주문                                   |
| state             | s    | 주문 상태                                                              | String  | `wait`: 체결 대기<br />`watch`: 예약 주문 대기 <br />`trade`: 체결 발생<br />`done`: 전체 체결 완료<br />`cancel`: 주문 취소<br />`prevented`:체결 방지  |
| trade\_uuid       | tuid | 체결의 유일 식별자                                                         | String  |                                                                                                                              |
| price             | p    | 주문 가격 또는 체결 가격(state: trade 일 때)                                   | Double  |                                                                                                                              |
| avg\_price        | ap   | 평균 체결 가격                                                           | Double  |                                                                                                                              |
| volume            | v    | 주문량 또는 체결량 (state: trade 일 때)                                      | Double  |                                                                                                                              |
| remaining\_volume | rv   | 체결 후 주문 잔량                                                         | Double  |                                                                                                                              |
| executed\_volume  | ev   | 체결된 수량                                                             | Double  |                                                                                                                              |
| trades\_count     | tc   | 해당 주문에 걸린 체결 수                                                     | Integer |                                                                                                                              |
| reserved\_fee     | rsf  | 수수료로 예약된 비용                                                        | Double  |                                                                                                                              |
| remaining\_fee    | rmf  | 남은 수수료                                                             | Double  |                                                                                                                              |
| paid\_fee         | pf   | 사용된 수수료                                                            | Double  |                                                                                                                              |
| locked            | l    | 거래에 사용중인 비용                                                        | Double  |                                                                                                                              |
| executed\_funds   | ef   | 체결된 금액                                                             | Double  |                                                                                                                              |
| time\_in\_force   | tif  | IOC, FOK, POST ONLY 설정                                             | String  | `ioc`, `fok`, `post_only`                                                                                                    |
| trade\_fee        | tf   | 체결 시 발생한 수수료 (state:trade가 아닐 경우 null)                             | Double  |                                                                                                                              |
| is\_maker         | im   | 체결이 발생한 주문의 메이커/테이커 여부 (state:trade가 아닐 경우 null)                   | Boolean | `true` : 메이커 주문<br />`false` : 테이커 주문                                                                                        |
| identifier        | id   | 클라이언트 지정 주문 식별자                                                    | String  |                                                                                                                              |
| smp\_type         | smpt | 주문에 적용된 자전거래 체결 방지(SMP) 타입                                         | String  | `cancel_maker`: 메이커 주문 취소<br />`cancel_taker`: 테이커 주문 취소<br />`reduce`: 자전거래가 발생할 수량만큼 메이커·테이커 주문 수량 차감<br />`none`: SMP 미적용 |
| prevented\_volume | pv   | SMP로 인해 취소된 주문 수량                                                  | Double  |                                                                                                                              |
| prevented\_locked | pl   | SMP로 인해 취소된 주문 금액 또는 수량&#xD;<br />매수 주문은 수수료를 포함한 금액, 매도 주문은 주문 수량 | Double  |                                                                                                                              |
| trade\_timestamp  | ttms | 체결 타임스탬프 (ms)                                                      | Long    |                                                                                                                              |
| order\_timestamp  | otms | 주문 타임스탬프 (ms)                                                      | Long    |                                                                                                                              |
| timestamp         | tms  | 타임스탬프 (ms)                                                         | Long    |                                                                                                                              |
| stream\_type      | st   | 스트림 타입                                                             | String  | `REALTIME`: 실시간 스트림<br />`SNAPSHOT`: 스냅샷                                                                                     |

<br />

## 예시

#### 내 전체 주문 및 체결 구독

> 모든 마켓에서 발생하는 내 주문 및 체결 데이터를 실시간으로 수신하는 예시입니다. codes를 생략하거나 빈 배열로 지정하면 모든 마켓의 데이터를 수신할 수 있습니다. ticket은 요청을 식별하기 위한 값으로 원하는 문자열을 직접 지정할 수 있습니다.

##### 구독 요청 예제

```json
[
  {
    "ticket": "my-order-monitor"
  },
  {
    "type": "myOrder"
  }
]
```

```json
[
  {
    "ticket": "my-order-monitor"
  },
  {
    "type": "myOrder",
    "codes": []
  }
]
```

##### 수신 메시지 예제

```json
{
  "type": "myOrder",
  "code": "KRW-BTC",
  "uuid": "ac2dc2a3-fce9-40a2-a4f6-5987c25c438f",
  "ask_bid": "BID",
  "order_type": "limit",
  "state": "trade",
  "trade_uuid": "68315169-fba4-4175-ade3-aff14a616657",
  "price": 0.001453,
  "avg_price": 0.00145372,
  "volume": 30925891.29839369,
  "remaining_volume": 29968038.09235948,
  "executed_volume": 30925891.29839369,
  "trades_count": 1,
  "reserved_fee": 44.23943970238218,
  "remaining_fee": 21.77177967409916,
  "paid_fee": 22.467660028283017,
  "locked": 43565.33112787242,
  "executed_funds": 44935.32005656603,
  "time_in_force": null,
  "trade_fee": 22.467660028283017,
  "is_maker": true,
  "identifier": "test-1",
  "smp_type": "cancel_maker",
  "prevented_volume": 1.174291929,
  "prevented_locked": 0.001706246173,
  "trade_timestamp": 1710751590421,
  "order_timestamp": 1710751590000,
  "timestamp": 1710751597500,
  "stream_type": "REALTIME"
}
```

<br />

#### 특정 페어의 내 주문 및 체결 구독

> KRW-BTC에서 발생하는 내 주문 및 체결 데이터를 실시간으로 수신하는 예시입니다. codes에 페어를 지정하면 해당 페어의 주문 및 체결 데이터만 구독할 수 있습니다. ticket은 요청을 식별하기 위한 값으로 원하는 문자열을 직접 지정할 수 있습니다.

##### 구독 요청 예제

```json
[
  {
    "ticket": "my-order-monitor"
  },
  {
    "type": "myOrder",
    "codes": ["KRW-BTC"]
  }
]
```

##### 수신 데이터 예제

```json
{
  "type": "myOrder",
  "code": "KRW-BTC",
  "uuid": "ac2dc2a3-fce9-40a2-a4f6-5987c25c438f",
  "ask_bid": "BID",
  "order_type": "limit",
  "state": "trade",
  "trade_uuid": "68315169-fba4-4175-ade3-aff14a616657",
  "price": 0.001453,
  "avg_price": 0.00145372,
  "volume": 30925891.29839369,
  "remaining_volume": 29968038.09235948,
  "executed_volume": 30925891.29839369,
  "trades_count": 1,
  "reserved_fee": 44.23943970238218,
  "remaining_fee": 21.77177967409916,
  "paid_fee": 22.467660028283017,
  "locked": 43565.33112787242,
  "executed_funds": 44935.32005656603,
  "time_in_force": null,
  "trade_fee": 22.467660028283017,
  "is_maker": true,
  "identifier": "test-1",
  "smp_type": "cancel_maker",
  "prevented_volume": 1.174291929,
  "prevented_locked": 0.001706246173,
  "trade_timestamp": 1710751590421,
  "order_timestamp": 1710751590000,
  "timestamp": 1710751597500,
  "stream_type": "REALTIME"
}
```

<br />

## 에러 안내

WebSocket 연결 후 요청에 대한 에러 발생 시, 응답은 다음과 같은 JSON 형식으로 반환됩니다.

```json Error Response
{
  "error": {
    "name": "ERROR_NAME",
    "message": "ERROR_MESSAGE"
  }
}
```

반환될 수 있는 주요 `error.name` 목록은 아래와 같습니다.

| `error.name`       | 발생 이유                       | 권장 조치                                                                                                                                                             |
| ------------------ | --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `INVALID_AUTH`     | 인증 정보 누락 또는 인증 토큰 검증 실패     | Private WebSocket을 사용하는 경우 올바른 Endpoint에 연결했는지 확인하고, Authorization 헤더에 유효한 인증 토큰이 포함되어 있는지 확인해 주세요.                                                               |
| `WRONG_FORMAT`     | 요청 메시지 형식 오류                | 요청 메시지가 WebSocket 요청 형식에 맞게 작성되었는지 확인해 주세요. Object 구성과 각 필드의 타입 및 값을 함께 확인해 주세요.                                                                                  |
| `NO_TICKET`        | ticket 필드 누락                | 요청 메시지에 Ticket Object와 ticket 필드가 포함되어 있는지 확인해 주세요.                                                                                                               |
| `NO_TYPE`          | type 필드 누락                  | Data Type Object에 type 필드가 포함되어 있는지 확인하고, 구독할 데이터 타입을 지정해 주세요.                                                                                                    |
| `NO_CODES`         | codes 필드 누락                 | 구독하려는 데이터 타입에서 codes 필드가 필요한지 확인하고, 수신할 페어 코드 목록을 지정해 주세요.                                                                                                        |
| `INVALID_PARAM`    | 필수 요청 필드 누락 또는 지원하지 않는 값 요청 | 요청 메시지에 필요한 필드가 포함되어 있는지, 각 필드에 지원하는 값이 지정되었는지 확인해 주세요.                                                                                                           |
| `TOO_MANY_REQUEST` | 요청 한도 초과                    | 데이터 요청 메시지 한도를 초과했습니다. 한도와 초과 시 동작은 <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide">WebSocket 사용 및 에러 안내</Anchor> 문서를 참고해 주세요. |

<br />

## 요청 수 제한

초당 최대 허용 요청 수는 서비스 정책에 따라 공지 후 변경되거나, 서비스 상황에 따라 추가 제한이 발생할 수 있습니다. 자세한 설명은 <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/rate-limits">요청 수 제한(Rate Limits)</Anchor>를 참고해주세요

<Callout icon="fad fa-gauge" theme="warn">
  ### **WebSocket 요청 수 제한 관리**

  연결 이후 전송하는 데이터 요청 메시지의 잔여 요청 수는 제공되지 않으므로, 클라이언트에서 메시지 전송 횟수를 관리해 주세요.
</Callout>

# 같은 수준의 페이지

* [현재가 (Ticker)](https://docs.upbit.com/kr/reference/websocket-ticker.md)
* [체결 (Trade)](https://docs.upbit.com/kr/reference/websocket-trade.md)
* [호가 (Orderbook)](https://docs.upbit.com/kr/reference/websocket-orderbook.md)
* [캔들 (Candle)](https://docs.upbit.com/kr/reference/websocket-candle.md)
* [내 자산 (MyAsset)](https://docs.upbit.com/kr/reference/websocket-myasset.md)
* [공지사항 (Announcement)](https://docs.upbit.com/kr/reference/websocket-announcement.md)
* [기술적 지표](https://docs.upbit.com/kr/reference/websocket-indicator-and-indicator-signal.md)
* [구독 중인 스트림 목록 조회(Subscriptions)](https://docs.upbit.com/kr/reference/list-subscriptions.md)