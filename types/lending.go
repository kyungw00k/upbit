package types

// 코인빌리기(Lending) 모델.
// 수량·금액·비율은 정밀도(응답 최대 소수 20자리) 보존을 위해 문자열 그대로 둔다.
// LTV는 소수 비율이다 ("0.85" = 85%).

// LendingCollateral is a collateral asset and amount.
type LendingCollateral struct {
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
	Factor   string `json:"factor,omitempty"` // 담보 인정 비율 (조회 응답에만)
}

// LendingAmount is a currency/amount pair (fees, used collaterals).
type LendingAmount struct {
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
}

// LendingFailure is the failure reason of a lending request.
type LendingFailure struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

// LendingRequest is the state of an asynchronous lending request
// (borrow, borrow_more, add_collateral, repay, repay_with_collateral).
type LendingRequest struct {
	RequestUUID     string          `json:"request_uuid"`
	Identifier      string          `json:"identifier,omitempty"`
	EstimatedLTV    string          `json:"estimated_ltv,omitempty"` // 신청 테스트 응답에만
	Action          string          `json:"action"`
	State           string          `json:"state"` // processing, done, failed
	Failure         *LendingFailure `json:"failure,omitempty"`
	CreatedAt       string          `json:"created_at"`
	CompletedAt     string          `json:"completed_at,omitempty"`
	LendingUUID     string          `json:"lending_uuid,omitempty"`
	LendingState    string          `json:"lending_state,omitempty"`
	TransactionUUID string          `json:"transaction_uuid,omitempty"`
}

// Lending is a lending position. List endpoints return a subset of these fields.
type Lending struct {
	UUID                       string              `json:"uuid"`
	State                      string              `json:"state"` // active, suspended, liquidating, repaid, liquidated
	ClosureType                string              `json:"closure_type,omitempty"`
	LiquidationReason          string              `json:"liquidation_reason,omitempty"`
	CurrentLTV                 string              `json:"current_ltv,omitempty"` // 개별 조회, active 일 때만
	LiquidationLTV             string              `json:"liquidation_ltv"`
	BorrowedCurrency           string              `json:"borrowed_currency"`
	BorrowedAmount             string              `json:"borrowed_amount"`
	BorrowedPrice              string              `json:"borrowed_price,omitempty"`
	UnpaidAmount               string              `json:"unpaid_amount,omitempty"`
	Collaterals                []LendingCollateral `json:"collaterals"`
	LendingNumber              string              `json:"lending_number,omitempty"`
	EstimatedFee               *LendingAmount      `json:"estimated_fee,omitempty"`
	FinalFee                   *LendingAmount      `json:"final_fee,omitempty"`
	BorrowingFeeRate           string              `json:"borrowing_fee_rate,omitempty"`
	LiquidationFeeRate         string              `json:"liquidation_fee_rate,omitempty"`
	CollateralRepaymentFeeRate string              `json:"collateral_repayment_fee_rate,omitempty"`
	CreatedAt                  string              `json:"created_at"`
	ExpireAt                   string              `json:"expire_at"`
	UpdatedAt                  string              `json:"updated_at,omitempty"`
	ClosedAt                   string              `json:"closed_at,omitempty"`
}

// LendingList is a page of lending positions.
type LendingList struct {
	Lendings   []Lending `json:"lendings"`
	NextCursor string    `json:"next_cursor,omitempty"`
}

// LendingChance holds lending availability: borrowable assets, collateral rules, account limits.
type LendingChance struct {
	LendingAssets []struct {
		Currency                   string `json:"currency"`
		BorrowEnabled              bool   `json:"borrow_enabled"`
		BorrowMoreEnabled          bool   `json:"borrow_more_enabled"`
		MinLTV                     string `json:"min_ltv"`
		MaxLTV                     string `json:"max_ltv"`
		LiquidationLTV             string `json:"liquidation_ltv"`
		BorrowingFeeRate           string `json:"borrowing_fee_rate"` // 일 단위
		LiquidationFeeRate         string `json:"liquidation_fee_rate"`
		CollateralRepaymentFeeRate string `json:"collateral_repayment_fee_rate"`
		MinFiat                    string `json:"min_fiat"`
		MaxLendingCount            int    `json:"max_lending_count"`
		AvailableBudgetAmount      string `json:"available_budget_amount"`
		Term                       string `json:"term"`
	} `json:"lending_assets"`
	CollateralAssets []struct {
		Currency string `json:"currency"`
		MinFiat  string `json:"min_fiat"`
		Factor   string `json:"factor"`
	} `json:"collateral_assets"`
	AccountLimits struct {
		MaxLendingFiat       string          `json:"max_lending_fiat"`
		RemainingLendingFiat string          `json:"remaining_lending_fiat"`
		MaxLendingCount      int             `json:"max_lending_count"`
		OngoingLendingCount  int             `json:"ongoing_lending_count"`
		MaxCollateralFiat    string          `json:"max_collateral_fiat"`
		UsedCollaterals      []LendingAmount `json:"used_collaterals"`
	} `json:"account_limits"`
	MaxCollateralCount int `json:"max_collateral_count"`
}

// LendingTransaction is a completed transaction of a lending position.
type LendingTransaction struct {
	UUID      string                    `json:"uuid"`
	Type      string                    `json:"type"`
	CreatedAt string                    `json:"created_at"`
	UpdatedAt string                    `json:"updated_at,omitempty"`
	Entries   []LendingTransactionEntry `json:"entries,omitempty"`
}

// LendingTransactionEntry is one ledger entry of a transaction (include_entries=true).
type LendingTransactionEntry struct {
	UUID      string `json:"uuid"`
	Sequence  int    `json:"sequence"`
	Type      string `json:"type"`
	Source    string `json:"source,omitempty"`
	Currency  string `json:"currency"`
	Amount    string `json:"amount"`
	FiatValue string `json:"fiat_value"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at,omitempty"`
	Execution *struct {
		TradedAmount string `json:"traded_amount"`
		TradedFiat   string `json:"traded_fiat"`
		AveragePrice string `json:"average_price,omitempty"`
		PaidFee      string `json:"paid_fee"`
	} `json:"execution,omitempty"`
}

// LendingTransactionList is a page of lending transactions.
type LendingTransactionList struct {
	Transactions []LendingTransaction `json:"transactions"`
	NextCursor   string               `json:"next_cursor,omitempty"`
}
