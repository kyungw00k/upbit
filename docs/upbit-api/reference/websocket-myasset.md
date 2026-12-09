---
updatedAt: 2026-12-02T02:33:30.000Z
agentTools:
  siteIndex: https://docs.upbit.com/llms.txt
  projectIndex: https://docs.upbit.com/kr/llms.txt
---

# 내 자산 (MyAsset)

내 자산 데이터를 WebSocket으로 수신하기 위한 요청 및 구독 데이터 예시를 제공합니다.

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
  ### **자산 변동이 없으면 데이터가 전송되지 않습니다.**

  내 자산 데이터는 **보유 자산에 변동이 발생한 경우에만** 실시간으로 전송됩니다. 따라서 WebSocket 연결 후 자산 변동이 없다면 데이터가 수신되지 않는 것이 정상입니다. 데이터가 없는 동안에도 연결이 유지될 수 있도록 [WebSocket 사용 안내의 연결 유지 항목](https://docs.upbit.com/kr/v1.6.3_add_announcement_websocket/reference/websocket-guide)을 참고해주세요.
</Callout>

<Callout icon="fad fa-clock" theme="warn">
  ### **최초 구독 시 데이터 수신이 지연될 수 있습니다.**

  내 자산 WebSocket을 처음 구독하는 경우에는 자산에 변동이 발생하더라도 **초기 수분 동안 데이터 수신이 지연될 수 있습니다.**

  **예시**

  - **00:00** → 최초 연결 및 자산 변동 발생
  - **00:05** → 실시간 스트림 데이터 전송 시작
  - **00:10** → 재연결 후에는 자산 변동 발생 시 실시간으로 데이터 수신

  최초 연결 후에는 재연결 등을 통해 **데이터가 정상적으로 수신되는지 확인한 뒤 사용해주세요.**
</Callout>

<br />

## Request 메시지 형식

내 자산 데이터 수신을 요청하기 위해서는 WebSocket 연결 이후 아래 구조의 JSON Object를 생성한 뒤 요청 메시지의 Data Type Object로 포함하여 전송해야 합니다. <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide#:~:text=%EB%93%A4%EC%9D%84%20%ED%8F%AC%ED%95%A8%ED%95%B4%EC%95%BC%20%ED%95%A9%EB%8B%88%EB%8B%A4.-,Ticket%20Object,-%EB%B0%B0%EC%97%B4%EC%9D%98%20%EC%B2%AB%EB%B2%88%EC%A7%B8%20%EC%9A%94%EC%86%8C%EB%A1%9C">Ticket</Anchor>, <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide#:~:text=%EC%82%AC%EC%9A%A9%ED%95%A0%20%EC%88%98%20%EC%9E%88%EC%8A%B5%EB%8B%88%EB%8B%A4.-,Format%20Object,-%EB%B0%B0%EC%97%B4%EC%9D%98%20%EB%A7%88%EC%A7%80%EB%A7%89%20%EC%9A%94%EC%86%8C%EB%A1%9C">Format 필드</Anchor>를 포함한 전체 WebSocket 데이터 요청 메시지 명세는 <Anchor target="_blank" href="ref:websocket-guide">WebSocket 사용 안내</Anchor> 문서를 참고해주세요.

<Callout icon="fad fa-triangle-exclamation" theme="error">
  ### **내 자산 타입 데이터 구독 요청은 페어 코드("codes") 파라미터를 지원하지 않습니다.**

  다른 데이터 항목 구독 요청과 달리 내 자산 타입 데이터 구독 요청에 페어 코드 파라미터를 포함하는 경우 "WRONG_FORMAT" 에러가 발생하오니 사용에 주의바랍니다.
</Callout>

| 필드명  | 타입     | 내용                                                         | 필수 여부    | 기본 값 |
| ---- | ------ | ---------------------------------------------------------- | -------- | ---- |
| type | String | 수신할 데이터 타입.<br />내 자산 데이터를 요청하는 경우 `myAsset`으로<br />지정합니다. | Required |      |

<br />

## 구독 데이터 명세

| 필드명              | 축약형    | 내용            | 타입              | 값                |
| ---------------- | ------ | ------------- | --------------- | ---------------- |
| type             | ty     | 타입            | String          | `myAsset`        |
| asset\_uuid      | astuid | 자산 고유 식별자     | String          |                  |
| assets           | ast    | 자산 목록         | List of Objects |                  |
| assets.currency  | ast.cu | 화폐 코드         | String          |                  |
| assets.balance   | ast.b  | 주문가능 수량       | Double          |                  |
| assets.locked    | ast.l  | 주문 중 묶여있는 수량  | Double          |                  |
| asset\_timestamp | asttms | 자산 타임스탬프 (ms) | Long            |                  |
| timestamp        | tms    | 타임스탬프 (ms)    | Long            |                  |
| stream\_type     | st     | 스트림 타입        | String          | `REALTIME` : 실시간 |

<br />

## 예시

#### 내 자산 변동 구독

> 내 자산의 잔액 또는 주문 가능 금액에 변동이 발생할 때 자산 정보를 실시간으로 수신하는 예시입니다.

##### 구독 요청 예제

```json
[
  {
    "ticket": "my-asset-monitor"
  },
  {
    "type": "myAsset"
  }
]
```

##### 수신 메시지 예제

```json
{
    "type": "myAsset",
    "asset_uuid": "e635f223-1609-4969-8fb6-4376937baad6",
    "assets": [
      {
        "currency": "KRW",
        "balance": 1386929.37231066771348207123,
        "locked": 10329.670127489597585685
      }
    ],
    "asset_timestamp": 1710146517259,
    "timestamp": 1710146517267,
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
* [내 주문 및 체결 (MyOrder)](https://docs.upbit.com/kr/reference/websocket-myorder.md)
* [공지사항 (Announcement)](https://docs.upbit.com/kr/reference/websocket-announcement.md)
* [기술적 지표](https://docs.upbit.com/kr/reference/websocket-indicator-and-indicator-signal.md)
* [구독 중인 스트림 목록 조회(Subscriptions)](https://docs.upbit.com/kr/reference/list-subscriptions.md)