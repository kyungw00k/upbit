---
agentTools:
  siteIndex: https://docs.upbit.com/llms.txt
  projectIndex: https://docs.upbit.com/kr/llms.txt
---

# [사전 안내] 입금 조회 API 개선 안내(12/21 순차 적용)

안녕하세요. 업비트 개발자센터입니다.

입금이 대기 중인 경우, 대기 사유와 입금 반영에 필요한 조치를 API 응답을 통해 보다 쉽게 확인하실 수 있도록 입금 조회 API가 개선될 예정입니다.

이번 개선 사항&#xC740;**&#x20;2026년 12월 21일(월)**&#xACFC; **2027년 1월 14일(목)**, 두 차례에 걸쳐 적용됩니다.

입금 조회 및 트래블룰 계정주 검증 기능을 이용하고 계신 경우, 아래 변경 사항과 적용 일정을 확인해주시기 바랍니다.

<Callout icon="fad fa-bullhorn" theme="error">
  ### **신규 입금 상태 추가에 따른 API 연동 변경 안내**

  2027-01-14 (목)부터 입금 상태(`state`)에 `SCREENING`, `WAITING_REFUND`가 추가되며, 트래블룰 확인이 필요한 신규 입금의 상태가 변경됩니다.

  **계정주 검증 요청 대상 판단 기준**

  - 변경 전: `state`가 `TRAVEL_RULE_SUSPECTED`인 입금 건
  - 변경 후: `required_action`이 `submit_travel_rule`인 입금 건

  `required_action`은 2026-12-21 (월)부터 제공됩니다. 2027-01-14 (목)전까지 해당 필드를 활용해 API 연동을 수정해 주시기 바랍니다.

  <span style="color: #831A2A;">기존 연동 방식을 유지할 경우, `SCREENING`으로 조회되는 트래블룰 확인 대상 입금을 감지하지 못해 입금 반영이 지연될 수 있습니다.</span>
</Callout>

<br />

## 1. 적용 일정

| 적용 예정일         | 변경 내용                                                                                | 문서 버전                                                                                                  |
| -------------- | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| 2026-12-21 (월) | 응답 필드 추가<br />・ 대기 사유(`state_reason`)<br />・ 필요한 조치(`required_action`)               | <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.1/reference/api-overview">v1.7.1</Anchor> |
| 2027-01-14 (목) | 입금 상태(`state`) 값 추가<br />・ `SCREENING`, `WAITING_REFUND`<br /><br />입금 대기 건 조회 조건 추가 | <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.2/reference/api-overview">v1.7.2</Anchor> |

* **대상 API 및 문서**
  * 2026-12-21 (월) 적용: <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.1/reference/get-deposit">개별 입금 조회</Anchor> ㅣ <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.1/reference/list-deposits">입금 목록 조회</Anchor> ㅣ <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.1/reference/travelrule-guide">트래블룰 검증</Anchor>
  * 2027-01-14 (목) 적용: <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.2/reference/get-deposit">개별 입금 조회</Anchor> ㅣ <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.2/reference/list-deposits">입금 목록 조회</Anchor> ㅣ <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.2/reference/travelrule-guide">트래블룰 검증</Anchor> ㅣ <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.2/reference/verify-travelrule-by-uuid">입금 UUID로 계정주 검증 요청</Anchor> ㅣ <Anchor target="_blank" href="https://docs.upbit.com/kr/v1.7.2/reference/verify-travelrule-by-txid">입금 TxID로 계정주 검증 요청</Anchor>
* 코인 입금 API를 이용하시는 경우, 2026-12-21 (월)부터 `required_action`의 값이 `submit_travel_rule`인 입금 건에 대해 계정주 검증 요청 API를 호출하도록 연동해 주세요.
* <span style="color: #D92D20;">기존에 `TRAVEL_RULE_SUSPECTED` 상태를 기준으로 계정주 검증 요청 API를 호출하고 계신 경우, **2027-01-14 (목) 적용 이전까지&#x20;**`required_action`**을 기준으로 연동을 변경해 주시기 바랍니다.**</span> 자세한 변경 방법은 **4. 이용자 조치 사항**을 참고해 주세요.

※ 2027-01-14 (목) 적용 예정인 변경 사항은 적용에 앞서 추가 안내드릴 예정입니다.

※ 상기 일정은 운영 상황에 따라 변경될 수 있으며, 변경 시 개발자센터 공지를 통해 안내드립니다.

## 2. 2026-12-21 (월) 적용: 응답 필드 추가

| 필드                | 타입                | 설명                       |
| ----------------- | ----------------- | ------------------------ |
| `state_reason`    | string (nullable) | 입금이 대기 중인 사유입니다.         |
| `required_action` | string (nullable) | 입금 반영을 위해 이용자가 하실 조치입니다. |

예를 들어 트래블룰 확인이 필요한 입금은 다음과 같이 조회됩니다.

```json
{
  "...": "(기존 응답 필드는 모두 동일)",
  "state": "TRAVEL_RULE_SUSPECTED",
  "state_reason": "travel_rule",
  "required_action": "submit_travel_rule"
}
```

* `state_reason`이 `travel_rule`이면 트래블룰 확인이 필요해 대기 중인 입금입니다.
* `required_action`이 `submit_travel_rule`이면 계정주 검증 요청 API를 호출해 주세요. 요청 후 입금 반영 여부는 입금 조회 API의 `state`로 확인하실 수 있습니다.
* `required_action`이 `null`이면 API로 하실 조치가 없습니다.

※ 2026-12-21 (월)에는 위 예시의 값이 제공되며, 사유와 조치 값은 이후 추가될 수 있습니다.
※ 입금 직후 1분 동안은 `required_action`이 `null`로 제공될 수 있습니다.
※ 기존 응답 필드와 값, 조회 조건, 계정주 검증 요청 API는 바뀌지 않습니다.

## 3. 2027-01-14 (목) 적용: 입금 상태 추가

입금 대기 건을 더 명확하게 구분하실 수 있도록 입금 상태(`state`) 두 가지가 추가됩니다.<br />대기 사유는 `state_reason`으로 함께 제공됩니다.

| `state`          | 의미                       |
| ---------------- | ------------------------ |
| `SCREENING`      | 입금 반영 전 확인이 필요해 대기 중인 입금 |
| `WAITING_REFUND` | 입금을 반영할 수 없어 반환을 기다리는 입금 |

2027-01-14 (목) 이후 발생하는 트래블룰 확인 대상 입금은 기존의 `TRAVEL_RULE_SUSPECTED` 대신 `SCREENING`으로 조회되며, `state_reason`은 `travel_rule`로 제공됩니다. 적용일 이전에 발생한 건은 기존 `TRAVEL_RULE_SUSPECTED` 상태를 유지합니다.

계정주 검증 요청 API는 기존과 동일한 방식으로 이용하실 수 있습니다. 다만, 해당 API 응답의 `deposit_state`에도 새로 추가되는 상태 값이 제공되므로, 연동 시 함께 확인해 주세요.

```text
GET /v1/deposits?state=WAITING_DEPOSIT&limit=10
```

```json
[
  {
...
    "uuid": "9f432943-54e0-40b7-825f-b6fec8b42b79",
    "currency": "BTC",
    "state": "SCREENING",
    "state_reason": "travel_rule",
    "required_action": "submit_travel_rule"
...
  },
  {
...
    "uuid": "7b2c5c1e-3f0a-4f6b-9a11-52c8e5d1f4aa",
    "currency": "USDT",
    "state": "TRAVEL_RULE_SUSPECTED",
    "state_reason": "travel_rule",
    "required_action": "submit_travel_rule"

...
  }
]
```

| 예시                                                                                    | 의미                                         | 하실 일                                                                         |
| ------------------------------------------------------------------------------------- | ------------------------------------------ | ---------------------------------------------------------------------------- |
| 첫 번째 <br />(`state`가 `SCREENING`, `required_action`이 `submit_travel_rule`)            | 2027-01-14 (목) **이후** 발생한 트래블룰 확인이 필요한 입금  | 해당 `uuid`로 계정주 검증 요청 API를 호출한 뒤, 입금 조회 API로 `state`가 `ACCEPTED`로 바뀌는지 확인합니다. |
| 두 번째<br />(`state`가 `TRAVEL_RULE_SUSPECTED`, `required_action`이 `submit_travel_rule`) | 2027-01-14 (목) **이전**에 발생한 트래블룰 확인이 필요한 입금 | 첫 번째와 같습니다.                                                                  |

위 예시의 두 입금은 상태 값은 다르지만, 모두 `required_action`이 `submit_travel_rule`로 제공됩니다. 따라서 **각 입금의 uuid로 계정주 검증 요청 API를 호출**하신 후, 입금 조회 API에서 `state`가 `ACCEPTED`로 변경되는지 확인해 주세요.

## 4. 이용자 조치사항

입금 대기 건 조회 조건은 2027-01-14 (목)부터 제공될 예정이며, 적용에 앞서 추가 안내드리겠습니다. 원활한 서비스 이용을 위해 현재 연동 방식에 따라 아래 내용을 미리 확인해 주시기 바랍니다.

| 현재 연동 방식                                                  | 변경할 내용                                                                                                                        |
| --------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| 계정주 검증 요청 API를 연동하지 않음                                    | **2026-12-21 (월)부터**  `required_action` 필드가 추가됩니다. `required_action`이 `submit_travel_rule`인 입금에 계정주 검증 요청 API를 호출하도록 추가해 주세요. |
| `state`가 `TRAVEL_RULE_SUSPECTED`이면 계정주 검증 요청 API를 호출하는 경우 | **2026-12-21 (월)부터**  `required_action` 필드가 추가됩니다. `required_action` 필드가  `submit_travel_rule`이면 호출하도록 변경해 주세요.               |
| `state=TRAVEL_RULE_SUSPECTED` 조건으로 입금 대기 건을 조회하는 경우       | **2027-01-14 (목)부터** `state=WAITING_DEPOSIT` 조건으로 조회해 주세요. 적용일 이전에 발생한 건이 남아 있는 경우, 해당 건은 기존 조건으로도 조회하실 수 있습니다.               |
| API 응답 구조, 데이터 타입 또는 허용 값을 엄격하게 검증하는 경우                   | 신규 응답 필드, 추가되는 `state`, `state_reason`, `required_action` 값으로 인해 응답 처리 오류가 발생하지 않도록 연동 로직을 확인해 주세요.                           |

***

감사합니다.
업비트 개발자센터 드림