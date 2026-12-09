---
updatedAt: 2026-12-02T02:34:29.000Z
agentTools:
  siteIndex: https://docs.upbit.com/llms.txt
  projectIndex: https://docs.upbit.com/kr/llms.txt
---

# 공지사항 (Announcement)

업비트 공지사항을 WebSocket으로 수신하기 위한 요청 및 구독 데이터 예시를 제공합니다.

## **WebSocket Endpoint**

| 구분      | Endpoint                                   |
| ------- | ------------------------------------------ |
| Private | `wss://api.upbit.com/websocket/v1/private` |

<Callout icon="fad fa-circle-info" theme="info">
  ### **공지사항 WebSocket은 Private WebSocket입니다.**

  연결 시 발급받은 API Key로 생성한 JWT를 Authorization 헤더에 포함해야 합니다. 다만 본 기능을 이용하기 위해 API Key에 별도의 권한(scope)을 설정할 필요는 없습니다. Private WebSocket에 대한 내용은 <Anchor target="_blank" href="https://docs.upbit.com/kr/docs/faq-api">FAQ 문서</Anchor>를 확인해 주세요.
</Callout>

<Callout icon="fad fa-triangle-exclamation" theme="error">
  ### **Private WebSocket 연결 관리 안내**

  * `/websocket/v1/private`**&#x20;Endpoint에는 포켓별 동시 연결 수 한도(최대 5개)가 적용됩니다.** 한도를 초과한 신규 연결은 HTTP 429 `too_many_connections` 오류로 거부됩니다.
  * 같은 포켓의 여러 API Key로 유지하는 연결은 합산되며, Endpoint별 한도는 별도로 적용됩니다. 사용하지 않는 연결은 종료해 주세요. 자세한 내용은 <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide#private-websocket-동시-연결-수-제한">WebSocket 사용 및 에러 안내</Anchor>를 참고해 주세요.
</Callout>

<Callout icon="fad fa-gauge" theme="warn">
  ### **데이터 전송 시점**

  * 공지사항 데이터&#xB294;**&#x20;신규 공지사항이 게시되거나 기존 공지사항이 갱신된 경우에만 실시간으로 전송됩니다.** 연결 후 신규 게시 또는 갱신이 없다면 데이터가 수신되지 않는 것이 정상이며, 실시간 스트림만 지원하므로 모든 응답의 `stream_type`은 `REALTIME`입니다.
  * **채널별 공지사항 수신 시점에 차이가 발생할 수 있습니다.&#x20;**&#xC11C;버에서 데이터가 정상적으로 전송되더라도 네트워크 상태나 사용자 환경에 따라 정상적으로 수신하지 못할 수 있습니다. 또한 WebSocket을 통한 수신 시점은 웹·앱 등 다른 채널의 공지 노출 시점과 다를 수 있으며, 채널별 전송 경로와 시스템 처리 상태, 보호 조치 등에 따라 차이가 발생할 수 있습니다.
</Callout>

## Request 메시지 형식

공지사항 데이터 수신을 요청하기 위해서는 WebSocket 연결 이후 아래 구조의 JSON Object를 생성한 뒤 요청 메시지의 Data Type Object로 포함하여 전송해야 합니다.

<Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide#:~:text=%EB%93%A4%EC%9D%84%20%ED%8F%AC%ED%95%A8%ED%95%B4%EC%95%BC%20%ED%95%A9%EB%8B%88%EB%8B%A4.-,Ticket%20Object,-%EB%B0%B0%EC%97%B4%EC%9D%98%20%EC%B2%AB%EB%B2%88%EC%A7%B8%20%EC%9A%94%EC%86%8C%EB%A1%9C">Ticket</Anchor>, <Anchor target="_blank" href="https://docs.upbit.com/kr/reference/websocket-guide#:~:text=%EC%82%AC%EC%9A%A9%ED%95%A0%20%EC%88%98%20%EC%9E%88%EC%8A%B5%EB%8B%88%EB%8B%A4.-,Format%20Object,-%EB%B0%B0%EC%97%B4%EC%9D%98%20%EB%A7%88%EC%A7%80%EB%A7%89%20%EC%9A%94%EC%86%8C%EB%A1%9C">Format 필드</Anchor>를 포함한 전체 WebSocket 데이터 요청 메시지 명세는 <Anchor target="_blank" href="ref:websocket-guide">WebSocket 사용 안내</Anchor> 문서를 참고해주세요.

| 필드명           | 타입          | 내용                                                                                                               | 필수 여부    | 기본 값    |
| ------------- | ----------- | ---------------------------------------------------------------------------------------------------------------- | -------- | ------- |
| type          | String      | 수신할 데이터 타입.<br />공지사항 데이터는 `announcement`로 지정합니다.                                                                | Required |         |
| categories    | List:String | 수신하고자 하는 공지사항 카테고리 목록.<br />생략할 경우 모든 카테고리의 공지사항을 수신합니다.<br />지원하지 않는 값을 포함하여 요청하는 경우 `INVALID_PARAM` 오류가 발생합니다. | Optional | 전체      |
| include\_body | Boolean     | 공지사항 본문 포함 여부. <br />true로 요청한 경우 구독 데이터에 body 필드가 포함됩니다.<br />본문 데이터의 용량이 큰 경우 null로 제공될 수 있습니다.                | Optional | `false` |

<br />

### 공지사항 카테고리 (categories)

categories를 지정하면 원하는 카테고리의 공지사항만 구독할 수 있습니다. 별도로 지정하지 않으면 모든 카테고리의 공지사항을 수신합니다.

| 한국어    | 영문            | `categories` 값  | 설명                                          |
| ------ | ------------- | --------------- | ------------------------------------------- |
| 안내     | Notice        | `notice`        | 신규 기능, 기능 개선 등 서비스 이용 관련 공지                 |
| 거래     | Trade         | `trade`         | 신규 거래지원, 마켓 추가, 거래 유의 촉구·지정 및 거래지원 종료 관련 공지 |
| 입출금    | D/W           | `wallet`        | 디지털 자산 입출금 지원, 중단 및 재개 관련 공지                |
| 점검     | Maintenance   | `maintenance`   | 시스템 및 서비스 점검 관련 공지                          |
| 디지털 자산 | Digital Asset | `digital_asset` | 에어드랍, 유통량 등 디지털 자산 관련 공지                    |
| NFT    | NFT           | `nft`           | NFT 드롭 관련 공지                                |
| 서비스+   | Service+      | `service`       | 업비트 서비스+ 관련 공지                              |
| 이벤트    | Event         | `event`         | 업비트 이벤트 관련 공지                               |

<br />

## 구독 데이터 명세

신규 공지사항이 게시되거나 기존 공지사항이 갱신되는 경우 실시간 스트림 데이터가 아래와 같이 반환됩니다.

| 필드명               | 축약형  | 내용                                                                  | 타입     | 값                                              |
| ----------------- | ---- | ------------------------------------------------------------------- | ------ | ---------------------------------------------- |
| type              | ty   | 데이터 타입                                                              | String | `announcement`                                 |
| event\_type       | et   | 공지사항 이벤트 유형                                                         | String | `CREATED` : 신규 공지 게시<br />`UPDATED` : 기존 공지 갱신 |
| uuid              | uid  | 공지사항의 고유 식별자                                                        | String |                                                |
| title             | tt   | 공지사항 제목                                                             | String |                                                |
| category          | cat  | 공지사항 카테고리.                                                          | String | 예: `trade`, `wallet`, `maintenance`, `service` |
| url               | url  | 공지사항 상세 페이지 URL                                                     | String |                                                |
| first\_listed\_at | flat | 최초 게시 시각 (KST)                                                      | String | ISO 8601                                       |
| listed\_at        | lat  | 최종 게시 시각 (KST)<br />공지사항이 갱신되는 경우 함께 갱신됩니다.                         | String | ISO 8601                                       |
| timestamp         | tms  | 타임스탬프 (ms)                                                          | Long   |                                                |
| stream\_type      | st   | 스트림 타입                                                              | String | `REALTIME` : 실시간 스트림                           |
| body              | bd   | 공지사항 본문(Markdown)<br />요청 시 `include_body`를 `true`로 지정한 경우에만 포함됩니다. | String |                                                |

<br />

## 예시

#### 모든 공지사항 구독

> 카테고리를 지정하지 않고 업비트의 모든 공지사항을 구독하는 예시입니다. 공지사항 본문은 제외하고 수신합니다. ticket은 요청을 식별하기 위한 값으로 원하는 문자열을 직접 지정할 수 있습니다.

##### 구독 요청 예제

```json
[
  {
    "ticket": "announcement-monitor"
  },
  {
    "type": "announcement",
    "include_body": false
  },
  {
    "format": "DEFAULT"
  }
]
```

##### 수신 메시지 예제

```json
{
  "type": "announcement",
  "event_type": "CREATED",
  "uuid": "562593104",
  "title": "[거래] 신규 거래 지원 안내 ...",
  "category": "trade",
  "url": "https://www.upbit.com/service_center/notice?id=562593104&view=share",
  "first_listed_at": "2026-07-14T16:36:34+09:00",
  "listed_at": "2026-07-14T16:36:34+09:00",
  "timestamp": 1752566400123,
  "stream_type": "REALTIME"
}
```

<br />

#### 특정 카테고리 공지사항 구독

> categories에 trade를 지정하여 거래 관련 공지사항만 구독하는 예시입니다. 공지사항 본문은 제외하고 수신합니다.

##### 구독 요청 예제

```json
[
  {
    "ticket": "trade-announcement-monitor"
  },
  {
    "type": "announcement",
    "categories": ["trade"],
    "include_body": false
  },
  {
    "format": "DEFAULT"
  }
]
```

##### 수신 메시지 예제

```json
{
  "type": "announcement",
  "event_type": "CREATED",
  "uuid": "562593104",
  "title": "[거래] 신규 거래 지원 안내 ...",
  "category": "trade",
  "url": "https://www.upbit.com/service_center/notice?id=562593104&view=share",
  "first_listed_at": "2026-07-14T16:36:34+09:00",
  "listed_at": "2026-07-14T16:36:34+09:00",
  "timestamp": 1752566400123,
  "stream_type": "REALTIME"
}
```

<br />

#### 공지사항 본문 포함 구독

> 카테고리 구분 없이 모든 공지사항을 구독하며, include\_body를 true로 설정하면 공지 본문까지 함께 수신합니다. ticket은 요청을 식별하기 위한 값으로 원하는 문자열을 직접 지정할 수 있습니다.

##### 구독 요청 예제

```json
[
  {
    "ticket": "announcement-subscription"
  },
  {
    "type": "announcement",
    "include_body": true
  },
  {
    "format": "DEFAULT"
  }
]
```

#####

##### 수신 메시지 예제 - 신규 공지 게시

```json
{
  "type": "announcement",
  "event_type": "CREATED",
  "uuid": "562593104",
  "title": "[거래] 신규 거래 지원 안내 ...",
  "category": "trade",
  "url": "https://www.upbit.com/service_center/notice?id=562593104&view=share",
  "first_listed_at": "2026-07-14T16:36:34+09:00",
  "listed_at": "2026-07-14T16:36:34+09:00",
  "timestamp": 1752566400123,
  "stream_type": "REALTIME",
  "body": "공지사항 본문 ..."
}
```

<br />

## 에러 안내

WebSocket 연결 후 요청 메시지를 처리하는 과정에서 오류가 발생하면 다음과 같은 JSON 형식의 오류 메시지가 반환됩니다.

**Error Response**

```json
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
| `INVALID_AUTH`     | 인증 정보 누락 또는 인증 토큰 검증 실패     | Private WebSocket Endpoint와 `Authorization` 헤더의 인증 토큰을 확인해 주세요.                                                                                                   |
| `WRONG_FORMAT`     | 요청 메시지 형식 오류                | 요청 메시지가 WebSocket 요청 형식에 맞게 작성되었는지 확인해 주세요. Object 구조와 각 필드의 타입 및 값을 확인해 주세요.                                                                                     |
| `NO_TICKET`        | `ticket` 필드 누락              | Ticket Object에 `ticket` 필드가 포함되어 있는지 확인해 주세요.                                                                                                                     |
| `NO_TYPE`          | `type` 필드 누락                | Data Type Object에 `type` 필드가 포함되어 있는지 확인하고, 구독할 데이터 타입을 지정해 주세요.                                                                                                  |
| `NO_CODES`         | `codes` 필드 누락               | 구독할 데이터 타입에 `codes` 필드가 필요한지 확인하고, 필요한 경우 페어 코드 목록을 지정해 주세요.                                                                                                      |
| `INVALID_PARAM`    | 필수 요청 필드 누락 또는 지원하지 않는 값 요청 | 필수 필드가 포함되어 있는지 확인하고, 각 필드에 지원하는 값을 지정해 주세요.                                                                                                                      |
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
* [내 자산 (MyAsset)](https://docs.upbit.com/kr/reference/websocket-myasset.md)
* [기술적 지표](https://docs.upbit.com/kr/reference/websocket-indicator-and-indicator-signal.md)
* [구독 중인 스트림 목록 조회(Subscriptions)](https://docs.upbit.com/kr/reference/list-subscriptions.md)