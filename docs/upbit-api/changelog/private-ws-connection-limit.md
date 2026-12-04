---
agentTools:
  siteIndex: https://docs.upbit.com/llms.txt
  projectIndex: https://docs.upbit.com/kr/llms.txt
---

# [안내] Private WebSocket 동시 연결 수 제한 적용 안내

안녕하세요. 업비트 개발자센터입니다.

Private WebSocket 서비스의 안정적인 운영을 위해, 포켓별 동시 연결 수 제한이 적용될 예정입니다.

자세한 내용은 아래를 참고해 주세요.

## 1.적용 일시

* 적용예정일: 2026-12-07 (월)

## 2.변경 내용

Private WebSocket의 각 엔드포인트에서 **포켓별로 동시에 유지할 수 있는 커넥션(Connection) 수가**<br />**최대 5개**로 제한됩니다.

| Endpoint                                   | 적용 단위 | 최대 동시 연결 수 |
| ------------------------------------------ | ----- | ---------- |
| `wss://api.upbit.com/websocket/v1/private` | 포켓    | 5개         |
| `wss://api.upbit.com/websocket/v1/info`    | 포켓    | 5개         |

* **동시 연결 수 제한은 포켓 단위로 적용됩니다.** 같은 포켓에서 여러 API Key를 사용하더라도 연결 수를 합산하며, 서로 다른 포켓은 각각 독립된 한도를 가집니다.
* **각 엔드포인트의 동시 연결 수는 별도로 산정됩니다.&#x20;**&#xC608;를 들어 메인포켓에서 API Key A와 B를 사용하는 경우에도` /v1/private`와 `/v1/info`에서 각각 최대 5개의 커넥션을 유지할 수 있습니다.

## 3.연결 제한 초과 시 오류 응답

허용된 동시 연결 수를 초과하여 새로운 WebSocket 연결을 요청하는 경우, HTTP `429 Too Many Requests` 오류가 반환됩니다.

**HTTP 429 Too Many Requests**

```json Error Response
{
  "error": {
    "name": "too_many_connections",
    "message": "허용된 Private WebSocket 동시 연결 수를 초과했습니다."
  }
}
```

## 4. 유의사항

* 이번 제한은 동시에 유지할 수 있는 WebSocket 커넥션 수에 적용되며, 기존 WebSocket 연결 요청 및 데이터 요청에 대한 Rate Limit과는 별도로 적용됩니다.
* 적용 전에 사용 중인 WebSocket 클라이언트의 연결 상태를 점검하고, 포켓별·엔드포인트별 최대 동시 연결 수를 초과하지 않도록 관리해 주세요.
* 가능한 경우 하나의 커넥션에서 여러 데이터 타입을 함께 구독하고, 불필요한 연결은 종료해 주세요.
* `too_many_connections` 오류가 발생하는 경우, 사용 중인 커넥션 수를 줄인 후 다시 연결해 주세요.
* WebSocket 요청 수 제한에 관한 자세한 내용은 요청 수 제한(Rate Limits) 가이드를 참고해 주세요.

***

앞으로도 안정적인 Open API 이용 환경을 제공할 수 있도록 노력하겠습니다.

감사합니다.

업비트 개발자센터 드림