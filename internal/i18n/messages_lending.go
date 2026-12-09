package i18n

// ── Lending (코인빌리기) ──

const (
	MsgLendingShort        Key = "MsgLendingShort"
	MsgLendingChanceShort  Key = "MsgLendingChanceShort"
	MsgLendingBorrowShort  Key = "MsgLendingBorrowShort"
	MsgLendingBorrowLong   Key = "MsgLendingBorrowLong"
	MsgLendingRepayShort   Key = "MsgLendingRepayShort"
	MsgLendingAddColShort  Key = "MsgLendingAddColShort"
	MsgLendingListShort    Key = "MsgLendingListShort"
	MsgLendingShowShort    Key = "MsgLendingShowShort"
	MsgLendingStatusShort  Key = "MsgLendingStatusShort"
	MsgLendingTargetHelp   Key = "MsgLendingTargetHelp"
	FlagLendingAmount      Key = "FlagLendingAmount"
	FlagLendingCollateral  Key = "FlagLendingCollateral"
	FlagLendingTest        Key = "FlagLendingTest"
	FlagLendingID          Key = "FlagLendingID"
	FlagLendingNoWait      Key = "FlagLendingNoWait"
	FlagLendingFull        Key = "FlagLendingFull"
	FlagLendingWithCol     Key = "FlagLendingWithCol"
	FlagLendingClosed      Key = "FlagLendingClosed"
	FlagLendingCurrency    Key = "FlagLendingCurrency"
	FlagLendingFrom        Key = "FlagLendingFrom"
	FlagLendingTo          Key = "FlagLendingTo"
	FlagLendingCursor      Key = "FlagLendingCursor"
	FlagLendingHistory     Key = "FlagLendingHistory"
	FlagLendingEntries     Key = "FlagLendingEntries"
	FlagLendingStatusID    Key = "FlagLendingStatusID"
	ErrLendingCurrencyArg  Key = "ErrLendingCurrencyArg"
	ErrLendingAmount       Key = "ErrLendingAmount"
	ErrLendingCollateral   Key = "ErrLendingCollateral"
	ErrLendingNone         Key = "ErrLendingNone"
	ErrLendingNoneBorrow   Key = "ErrLendingNoneBorrow"
	ErrLendingMultiple     Key = "ErrLendingMultiple"
	ErrLendingNewNeedsCur  Key = "ErrLendingNewNeedsCur"
	ErrLendingTestMore     Key = "ErrLendingTestMore"
	ErrLendingRepayMode    Key = "ErrLendingRepayMode"
	ErrLendingStatusArg    Key = "ErrLendingStatusArg"
	ErrLendingFailed       Key = "ErrLendingFailed"
	MsgLendingAborted      Key = "MsgLendingAborted"
	MsgLendingUncertain    Key = "MsgLendingUncertain"
	MsgLendingProcessing   Key = "MsgLendingProcessing"
	MsgLendingDone         Key = "MsgLendingDone"
	MsgLendingNextCursor   Key = "MsgLendingNextCursor"
	MsgLendingListEmpty    Key = "MsgLendingListEmpty"
	MsgLendingClosedEmpty  Key = "MsgLendingClosedEmpty"
	MsgLendingHistEmpty    Key = "MsgLendingHistEmpty"
	MsgLendingConfirmNew   Key = "MsgLendingConfirmNew"
	MsgLendingConfirmMore  Key = "MsgLendingConfirmMore"
	MsgLendingConfirmRepay Key = "MsgLendingConfirmRepay"
	MsgLendingConfirmFull  Key = "MsgLendingConfirmFull"
	MsgLendingConfirmWCol  Key = "MsgLendingConfirmWCol"
	MsgLendingConfirmAdd   Key = "MsgLendingConfirmAdd"
	LblLendingLimits       Key = "LblLendingLimits"
	LblLendingAssets       Key = "LblLendingAssets"
	LblLendingColAssets    Key = "LblLendingColAssets"
	LblLendingRemaining    Key = "LblLendingRemaining"
	LblLendingCount        Key = "LblLendingCount"
	LblLendingMaxCol       Key = "LblLendingMaxCol"
	LblLendingUsedCol      Key = "LblLendingUsedCol"
	LblLendingMaxColCount  Key = "LblLendingMaxColCount"
	LblLendingNumber       Key = "LblLendingNumber"
	LblLendingState        Key = "LblLendingState"
	LblLendingBorrowed     Key = "LblLendingBorrowed"
	LblLendingLTV          Key = "LblLendingLTV"
	LblLendingCollaterals  Key = "LblLendingCollaterals"
	LblLendingFeeEst       Key = "LblLendingFeeEst"
	LblLendingFeeFinal     Key = "LblLendingFeeFinal"
	LblLendingFeeRates     Key = "LblLendingFeeRates"
	LblLendingUnpaid       Key = "LblLendingUnpaid"
	LblLendingCreated      Key = "LblLendingCreated"
	LblLendingExpire       Key = "LblLendingExpire"
	LblLendingClosed       Key = "LblLendingClosed"
	LblLendingRequest      Key = "LblLendingRequest"
	LblLendingAction       Key = "LblLendingAction"
	LblLendingEstLTV       Key = "LblLendingEstLTV"
	LblLendingFailure      Key = "LblLendingFailure"
	LblLendingPosition     Key = "LblLendingPosition"
)

func init() {
	for k, v := range lendingKo {
		ko[k] = v
	}
	for k, v := range lendingEn {
		en[k] = v
	}
}

var lendingKo = map[Key]string{
	MsgLendingShort:       "코인빌리기 (Lending) — 메인포켓 API Key + lending 권한 필요",
	MsgLendingChanceShort: "빌릴 수 있는 자산·담보 조건·내 한도 조회",
	MsgLendingBorrowShort: "코인 빌리기 (신규 신청 / 기존 건에 추가 신청)",
	MsgLendingBorrowLong: `코인을 빌립니다.

  -C 로 담보를 지정하면 신규 신청입니다. 먼저 신청 테스트로 예상 LTV를 확인한 뒤 신청합니다.
  -C 가 없으면 진행 중인 해당 자산 건에 추가 신청합니다 (담보 그대로, 만기 연장 없음).

요청은 비동기로 접수되며, 기본으로 처리 결과가 나올 때까지 기다립니다.
응답을 받지 못했다면 다시 실행하지 말고 'upbit lending status --id <identifier>' 로 먼저 확인하세요.`,
	MsgLendingRepayShort:  "빌린 코인 상환 (일부 / 전체 / 담보로 상환)",
	MsgLendingAddColShort: "진행 중인 건에 담보 추가 (LTV 낮추기)",
	MsgLendingListShort:   "코인빌리기 목록 (기본: 진행 중, --closed: 종료)",
	MsgLendingShowShort:   "코인빌리기 건 상세 (현재 LTV·수수료) / 거래 내역",
	MsgLendingStatusShort: "신청·상환 등 요청의 처리 결과 조회",
	MsgLendingTargetHelp:  "대상은 빌린 자산(BTC) 또는 uuid 로 지정합니다. 진행 중인 건이 하나면 생략할 수 있습니다.",

	FlagLendingAmount:     "수량 (빌릴 수량 / 상환 수량, 소수 8자리까지)",
	FlagLendingCollateral: "담보 CURRENCY:AMOUNT (반복 또는 쉼표 구분, 예: KRW:1500000,ETH:0.2)",
	FlagLendingTest:       "신청 테스트만 실행 (예상 LTV 확인, 실제 신청 안 함)",
	FlagLendingID:         "요청 식별자 (생략 시 자동 생성). 응답을 못 받았을 때 결과 조회에 사용",
	FlagLendingNoWait:     "처리 완료를 기다리지 않고 접수 응답만 출력",
	FlagLendingFull:       "남은 수량 전체 상환",
	FlagLendingWithCol:    "담보를 처분해 전액 상환 (담보상환수수료 발생, 되돌릴 수 없음)",
	FlagLendingClosed:     "종료된 건 조회",
	FlagLendingCurrency:   "빌린 자산으로 필터 (예: BTC)",
	FlagLendingFrom:       "조회 시작 시각 (ISO 8601 또는 ms, 신청일 기준, --closed 전용)",
	FlagLendingTo:         "조회 종료 시각 (ISO 8601 또는 ms, 신청일 기준, 최대 30일 범위, --closed 전용)",
	FlagLendingCursor:     "다음 페이지 커서",
	FlagLendingHistory:    "거래 내역 조회",
	FlagLendingEntries:    "거래 내역의 세부 항목 포함 (--history 와 함께)",
	FlagLendingStatusID:   "request_uuid 대신 요청 시 지정한 identifier 로 조회",

	ErrLendingCurrencyArg: "빌릴 자산을 지정하세요 (예: upbit lending borrow BTC --amount 0.01 -C KRW:1500000)",
	ErrLendingAmount:      "--amount 로 수량을 지정하세요",
	ErrLendingCollateral:  "담보 형식이 올바르지 않습니다: %q (형식: CURRENCY:AMOUNT, 예: KRW:1500000)",
	ErrLendingNone:        "진행 중인 코인빌리기 건이 없습니다%s",
	ErrLendingNoneBorrow:  "진행 중인 %s 건이 없습니다. 신규 신청은 -C 로 담보를 지정하세요 (예: -C KRW:1500000)",
	ErrLendingMultiple:    "진행 중인 건이 %d개입니다. 대상 uuid 를 지정하세요:\n%s",
	ErrLendingNewNeedsCur: "신규 신청(-C)에는 uuid 가 아니라 빌릴 자산을 지정하세요 (예: BTC)",
	ErrLendingTestMore:    "--test 는 신규 신청(-C 지정)에서만 지원됩니다. 추가 신청용 테스트 API는 없습니다",
	ErrLendingRepayMode:   "--amount, --full, --with-collateral 중 정확히 하나를 지정하세요",
	ErrLendingStatusArg:   "request_uuid 또는 --id <identifier> 중 하나만 지정하세요",
	ErrLendingFailed:      "요청이 실패했습니다: [%s] %s",

	MsgLendingAborted:     "취소되었습니다.",
	MsgLendingUncertain:   "요청 결과를 확인하지 못했습니다. 다시 실행하면 중복될 수 있으니 먼저 확인하세요:\n  upbit lending status --id %s\n",
	MsgLendingProcessing:  "아직 처리 중입니다. 결과 확인: upbit lending status %s\n",
	MsgLendingDone:        "처리 완료 (%s)\n",
	MsgLendingNextCursor:  "다음 페이지: --cursor %s\n",
	MsgLendingListEmpty:   "진행 중인 코인빌리기 건이 없습니다.",
	MsgLendingClosedEmpty: "해당 기간에 종료된 코인빌리기 건이 없습니다.",
	MsgLendingHistEmpty:   "거래 내역이 없습니다.",

	MsgLendingConfirmNew:   "코인빌리기 신규 신청\n  빌릴 자산    %s %s\n  담보         %s\n  예상 LTV     %s\n  identifier   %s\n담보는 전체 상환 전까지 출금할 수 없습니다. 확정 수량은 요청보다 적을 수 있습니다.\n신청할까요?",
	MsgLendingConfirmMore:  "기존 건에 추가 신청 (%s, %s)\n  빌린 수량    %s %s  +  %s\n  현재 LTV     %s (강제상환 기준 %s)\n  만기         %s (연장되지 않음)\n담보는 그대로이고 LTV가 올라갑니다.\n추가 신청할까요?",
	MsgLendingConfirmRepay: "일부 상환 (%s, %s)\n  상환 수량    %s %s (남은 수량 %s)\n  현재 LTV     %s (강제상환 기준 %s)\n상환할까요?",
	MsgLendingConfirmFull:  "전체 상환 (%s, %s)\n  상환 수량    남은 %s %s 전액\n이용수수료가 담보에서 정산되고 남은 담보가 반환됩니다.\n전체 상환할까요?",
	MsgLendingConfirmWCol:  "담보로 상환 (%s, %s)\n  상환 대상    남은 %s %s 전액\n  담보         %s\n  수수료       담보상환수수료율 %s + 이용수수료, 매매 시 거래수수료 별도\n담보를 시장에서 처분해 상환합니다. 되돌릴 수 없습니다.\n담보로 상환할까요?",
	MsgLendingConfirmAdd:   "담보 추가 (%s, %s)\n  추가 담보    %s\n  현재 LTV     %s (강제상환 기준 %s)\n주의: 담보를 추가한 건은 이후 추가 신청을 할 수 없습니다.\n추가한 담보는 전체 상환 전까지 출금할 수 없습니다.\n담보를 추가할까요?",

	LblLendingLimits:      "내 한도",
	LblLendingAssets:      "빌릴 수 있는 자산",
	LblLendingColAssets:   "담보 가능 자산",
	LblLendingRemaining:   "남은 대여한도",
	LblLendingCount:       "이용 건수",
	LblLendingMaxCol:      "담보 한도",
	LblLendingUsedCol:     "사용 중인 담보",
	LblLendingMaxColCount: "건당 담보 종류",
	LblLendingNumber:      "신청번호",
	LblLendingState:       "상태",
	LblLendingBorrowed:    "빌린 자산",
	LblLendingLTV:         "현재 LTV",
	LblLendingCollaterals: "담보",
	LblLendingFeeEst:      "예상 수수료",
	LblLendingFeeFinal:    "최종 수수료",
	LblLendingFeeRates:    "수수료율",
	LblLendingUnpaid:      "미수금",
	LblLendingCreated:     "신청일",
	LblLendingExpire:      "만기",
	LblLendingClosed:      "종료일",
	LblLendingRequest:     "요청",
	LblLendingAction:      "동작",
	LblLendingEstLTV:      "예상 LTV",
	LblLendingFailure:     "실패 사유",
	LblLendingPosition:    "대상 건",
}

var lendingEn = map[Key]string{
	MsgLendingShort:       "Lending (borrow coins) — requires a main-pocket API key with the lending permission",
	MsgLendingChanceShort: "Borrowable assets, collateral rules, and account limits",
	MsgLendingBorrowShort: "Borrow coins (new lending / borrow more on an existing one)",
	MsgLendingBorrowLong: `Borrow coins.

  With -C (collateral) this is a new lending. A test request runs first to show the estimated LTV.
  Without -C it borrows more on the ongoing position for that asset (same collateral, expiry not extended).

Requests are accepted asynchronously; by default the command waits for the result.
If you get no response, do not rerun — check 'upbit lending status --id <identifier>' first.`,
	MsgLendingRepayShort:  "Repay borrowed coins (partial / full / with collateral)",
	MsgLendingAddColShort: "Add collateral to an ongoing position (lowers LTV)",
	MsgLendingListShort:   "List lendings (default: ongoing, --closed: closed)",
	MsgLendingShowShort:   "Lending details (current LTV, fees) / transaction history",
	MsgLendingStatusShort: "Result of a borrow/repay/etc. request",
	MsgLendingTargetHelp:  "The target is a borrowed asset (BTC) or a uuid. It may be omitted when there is exactly one ongoing position.",

	FlagLendingAmount:     "Amount (to borrow / to repay, up to 8 decimals)",
	FlagLendingCollateral: "Collateral CURRENCY:AMOUNT (repeat or comma-separate, e.g. KRW:1500000,ETH:0.2)",
	FlagLendingTest:       "Run the lending test only (estimated LTV, nothing is borrowed)",
	FlagLendingID:         "Request identifier (auto-generated if omitted); use it to look up the result if no response arrives",
	FlagLendingNoWait:     "Print the acceptance response without waiting for completion",
	FlagLendingFull:       "Repay the full remaining amount",
	FlagLendingWithCol:    "Repay in full by selling collateral (fee applies, irreversible)",
	FlagLendingClosed:     "List closed lendings",
	FlagLendingCurrency:   "Filter by borrowed asset (e.g. BTC)",
	FlagLendingFrom:       "Start time (ISO 8601 or ms, by creation time, --closed only)",
	FlagLendingTo:         "End time (ISO 8601 or ms, by creation time, 30-day window max, --closed only)",
	FlagLendingCursor:     "Next page cursor",
	FlagLendingHistory:    "Show transaction history",
	FlagLendingEntries:    "Include transaction entries (with --history)",
	FlagLendingStatusID:   "Look up by the identifier given at request time instead of request_uuid",

	ErrLendingCurrencyArg: "Specify the asset to borrow (e.g. upbit lending borrow BTC --amount 0.01 -C KRW:1500000)",
	ErrLendingAmount:      "Specify the amount with --amount",
	ErrLendingCollateral:  "Invalid collateral: %q (format: CURRENCY:AMOUNT, e.g. KRW:1500000)",
	ErrLendingNone:        "No ongoing lending%s",
	ErrLendingNoneBorrow:  "No ongoing %s lending. For a new lending, specify collateral with -C (e.g. -C KRW:1500000)",
	ErrLendingMultiple:    "%d ongoing lendings. Specify the target uuid:\n%s",
	ErrLendingNewNeedsCur: "A new lending (-C) takes the asset to borrow, not a uuid (e.g. BTC)",
	ErrLendingTestMore:    "--test is only supported for a new lending (with -C); there is no test API for borrowing more",
	ErrLendingRepayMode:   "Specify exactly one of --amount, --full, --with-collateral",
	ErrLendingStatusArg:   "Specify exactly one of request_uuid or --id <identifier>",
	ErrLendingFailed:      "Request failed: [%s] %s",

	MsgLendingAborted:     "Aborted.",
	MsgLendingUncertain:   "Could not confirm the request result. Rerunning may duplicate it; check first:\n  upbit lending status --id %s\n",
	MsgLendingProcessing:  "Still processing. Check the result: upbit lending status %s\n",
	MsgLendingDone:        "Done (%s)\n",
	MsgLendingNextCursor:  "Next page: --cursor %s\n",
	MsgLendingListEmpty:   "No ongoing lendings.",
	MsgLendingClosedEmpty: "No closed lendings in the period.",
	MsgLendingHistEmpty:   "No transactions.",

	MsgLendingConfirmNew:   "New lending\n  Borrow       %s %s\n  Collateral   %s\n  Est. LTV     %s\n  identifier   %s\nCollateral cannot be withdrawn until full repayment. The confirmed amount may be lower than requested.\nSubmit?",
	MsgLendingConfirmMore:  "Borrow more on existing lending (%s, %s)\n  Borrowed     %s %s  +  %s\n  Current LTV  %s (liquidation at %s)\n  Expires      %s (not extended)\nCollateral stays the same and LTV goes up.\nBorrow more?",
	MsgLendingConfirmRepay: "Partial repayment (%s, %s)\n  Repay        %s %s (remaining %s)\n  Current LTV  %s (liquidation at %s)\nRepay?",
	MsgLendingConfirmFull:  "Full repayment (%s, %s)\n  Repay        all remaining %s %s\nThe borrowing fee is settled from collateral and the rest is returned.\nRepay in full?",
	MsgLendingConfirmWCol:  "Repay with collateral (%s, %s)\n  Repay        all remaining %s %s\n  Collateral   %s\n  Fees         collateral repayment fee rate %s + borrowing fee, plus trading fees\nCollateral is sold on the market to repay. This cannot be undone.\nRepay with collateral?",
	MsgLendingConfirmAdd:   "Add collateral (%s, %s)\n  Add          %s\n  Current LTV  %s (liquidation at %s)\nWarning: once collateral is added, this lending can never borrow more.\nAdded collateral cannot be withdrawn until full repayment.\nAdd collateral?",

	LblLendingLimits:      "Account limits",
	LblLendingAssets:      "Borrowable assets",
	LblLendingColAssets:   "Collateral assets",
	LblLendingRemaining:   "Remaining limit",
	LblLendingCount:       "Lendings",
	LblLendingMaxCol:      "Collateral limit",
	LblLendingUsedCol:     "Collateral in use",
	LblLendingMaxColCount: "Collateral kinds per lending",
	LblLendingNumber:      "Lending no.",
	LblLendingState:       "State",
	LblLendingBorrowed:    "Borrowed",
	LblLendingLTV:         "Current LTV",
	LblLendingCollaterals: "Collateral",
	LblLendingFeeEst:      "Est. fee",
	LblLendingFeeFinal:    "Final fee",
	LblLendingFeeRates:    "Fee rates",
	LblLendingUnpaid:      "Unpaid",
	LblLendingCreated:     "Created",
	LblLendingExpire:      "Expires",
	LblLendingClosed:      "Closed",
	LblLendingRequest:     "Request",
	LblLendingAction:      "Action",
	LblLendingEstLTV:      "Est. LTV",
	LblLendingFailure:     "Failure",
	LblLendingPosition:    "Lending",
}
