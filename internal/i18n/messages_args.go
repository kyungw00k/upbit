package i18n

// 위치 인자 설명 (tool-schema 용) — lending, pocket, travelrule, deposit

const (
	ArgLendingCurrency    Key = "ArgLendingCurrency"
	ArgLendingTarget      Key = "ArgLendingTarget"
	ArgLendingRequestUUID Key = "ArgLendingRequestUUID"
	ArgPocketUUID         Key = "ArgPocketUUID"
	ArgPocketUUIDs        Key = "ArgPocketUUIDs"
	ArgPocketTo           Key = "ArgPocketTo"
	ArgPocketFrom         Key = "ArgPocketFrom"
	ArgTransferCurrency   Key = "ArgTransferCurrency"
	ArgTransferAmount     Key = "ArgTransferAmount"
	ArgTravelTxID         Key = "ArgTravelTxID"
	ArgTravelDepositUUID  Key = "ArgTravelDepositUUID"
	ArgCreateCurrency     Key = "ArgCreateCurrency"
)

func init() {
	for k, v := range argsKo {
		ko[k] = v
	}
	for k, v := range argsEn {
		en[k] = v
	}
}

var argsKo = map[Key]string{
	ArgLendingCurrency:    "빌릴 자산 (예: BTC). 추가 신청 시에는 진행 중인 건의 uuid 도 가능",
	ArgLendingTarget:      "대상 건: 빌린 자산(예: BTC) 또는 uuid. 진행 중인 건이 하나면 생략 가능",
	ArgLendingRequestUUID: "접수 응답의 request_uuid (--id 와 둘 중 하나)",
	ArgPocketUUID:         "포켓 UUID (pocket list 로 확인)",
	ArgPocketUUIDs:        "포켓 UUID 목록 (생략 시 전체)",
	ArgPocketTo:           "받는 포켓 UUID",
	ArgPocketFrom:         "보내는 포켓 UUID",
	ArgTransferCurrency:   "이전할 자산 (예: KRW, BTC)",
	ArgTransferAmount:     "이전할 수량",
	ArgTravelTxID:         "입금 트랜잭션 ID",
	ArgTravelDepositUUID:  "입금 UUID (deposit list 로 확인)",
	ArgCreateCurrency:     "입금 주소를 생성할 자산 (예: BTC)",
}

var argsEn = map[Key]string{
	ArgLendingCurrency:    "Asset to borrow (e.g. BTC). When borrowing more, the uuid of the ongoing lending is also accepted",
	ArgLendingTarget:      "Target lending: borrowed asset (e.g. BTC) or uuid. Optional when exactly one lending is ongoing",
	ArgLendingRequestUUID: "request_uuid from the acceptance response (either this or --id)",
	ArgPocketUUID:         "Pocket UUID (see pocket list)",
	ArgPocketUUIDs:        "Pocket UUIDs (all pockets if omitted)",
	ArgPocketTo:           "Destination pocket UUID",
	ArgPocketFrom:         "Source pocket UUID",
	ArgTransferCurrency:   "Asset to transfer (e.g. KRW, BTC)",
	ArgTransferAmount:     "Amount to transfer",
	ArgTravelTxID:         "Deposit transaction ID",
	ArgTravelDepositUUID:  "Deposit UUID (see deposit list)",
	ArgCreateCurrency:     "Asset to create a deposit address for (e.g. BTC)",
}
