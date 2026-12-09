// Package lending provides access to Upbit's 코인빌리기(Lending) API.
// Main-pocket API keys with the `lending` permission only.
// See docs/upbit-api/reference/lending-overview.md.
package lending

import (
	"context"
	"strconv"

	"github.com/kyungw00k/upbit/api"
	"github.com/kyungw00k/upbit/types"
)

// LendingClient is the client for the Lending API.
type LendingClient struct {
	client *api.Client
}

// NewLendingClient creates a new LendingClient.
func NewLendingClient(client *api.Client) *LendingClient {
	return &LendingClient{client: client}
}

// BorrowRequest holds parameters for a new lending (and its test).
type BorrowRequest struct {
	BorrowCurrency string                    `json:"borrow_currency"`
	BorrowAmount   string                    `json:"borrow_amount"`
	Collaterals    []types.LendingCollateral `json:"collaterals"`
	Identifier     string                    `json:"identifier,omitempty"`
}

// BorrowMoreRequest holds parameters for borrowing more on an existing position.
type BorrowMoreRequest struct {
	UUID         string `json:"uuid"`
	BorrowAmount string `json:"borrow_amount"`
	Identifier   string `json:"identifier,omitempty"`
}

// AddCollateralRequest holds parameters for adding collateral.
type AddCollateralRequest struct {
	UUID        string                    `json:"uuid"`
	Type        string                    `json:"type"` // "add" (the only supported value)
	Collaterals []types.LendingCollateral `json:"collaterals"`
	Identifier  string                    `json:"identifier,omitempty"`
}

// RepayRequest holds parameters for a repayment.
// Either RepaymentAmount (mode "amount") or RepaymentMode "full", not both.
type RepayRequest struct {
	UUID            string `json:"uuid"`
	RepaymentAmount string `json:"repayment_amount,omitempty"`
	RepaymentMode   string `json:"repayment_mode,omitempty"`
	Identifier      string `json:"identifier,omitempty"`
}

// RepayWithCollateralRequest holds parameters for full repayment by selling collateral.
type RepayWithCollateralRequest struct {
	UUID       string `json:"uuid"`
	Identifier string `json:"identifier,omitempty"`
}

// post sends a write request exactly once: a blind resend could duplicate the
// borrow/repay, so callers must check the request state by identifier instead.
func (c *LendingClient) post(ctx context.Context, path string, body interface{}) (*types.LendingRequest, error) {
	var r types.LendingRequest
	if err := c.client.POSTOnce(ctx, path, body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// GetChance returns borrowable assets, collateral rules, and account limits.
// API: GET /lendings/chance
func (c *LendingClient) GetChance(ctx context.Context) (*types.LendingChance, error) {
	var r types.LendingChance
	if err := c.client.GET(ctx, "/lendings/chance", nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Test validates a new lending without creating it and returns the estimated LTV.
// API: POST /lendings/test
func (c *LendingClient) Test(ctx context.Context, req *BorrowRequest) (*types.LendingRequest, error) {
	return c.post(ctx, "/lendings/test", req)
}

// Borrow submits a new lending (asynchronous, 202).
// API: POST /lendings
func (c *LendingClient) Borrow(ctx context.Context, req *BorrowRequest) (*types.LendingRequest, error) {
	return c.post(ctx, "/lendings", req)
}

// BorrowMore borrows more on an existing position (asynchronous, 202).
// API: POST /lendings/borrow_more
func (c *LendingClient) BorrowMore(ctx context.Context, req *BorrowMoreRequest) (*types.LendingRequest, error) {
	return c.post(ctx, "/lendings/borrow_more", req)
}

// AddCollateral adds collateral to an existing position (asynchronous, 202).
// API: POST /lendings/adjust_collateral
func (c *LendingClient) AddCollateral(ctx context.Context, req *AddCollateralRequest) (*types.LendingRequest, error) {
	req.Type = "add"
	return c.post(ctx, "/lendings/adjust_collateral", req)
}

// Repay repays a position partially or fully with the borrowed asset (asynchronous, 202).
// API: POST /lendings/repay
func (c *LendingClient) Repay(ctx context.Context, req *RepayRequest) (*types.LendingRequest, error) {
	return c.post(ctx, "/lendings/repay", req)
}

// RepayWithCollateral fully repays a position by selling its collateral (asynchronous, 202).
// API: POST /lendings/repay_with_collateral
func (c *LendingClient) RepayWithCollateral(ctx context.Context, req *RepayWithCollateralRequest) (*types.LendingRequest, error) {
	return c.post(ctx, "/lendings/repay_with_collateral", req)
}

// GetRequest returns the state of a lending request. Exactly one of requestUUID / identifier.
// API: GET /lendings/request
func (c *LendingClient) GetRequest(ctx context.Context, requestUUID, identifier string) (*types.LendingRequest, error) {
	query := map[string]string{}
	if requestUUID != "" {
		query["request_uuid"] = requestUUID
	}
	if identifier != "" {
		query["identifier"] = identifier
	}
	var r types.LendingRequest
	if err := c.client.GET(ctx, "/lendings/request", query, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// GetLending returns a single position including current LTV and fees.
// Shares the `lending` rate limit group with borrow/repay.
// API: GET /lending
func (c *LendingClient) GetLending(ctx context.Context, uuid string) (*types.Lending, error) {
	var r types.Lending
	if err := c.client.GET(ctx, "/lending", map[string]string{"uuid": uuid}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// ListParams holds filters for the list endpoints. Zero values are omitted.
type ListParams struct {
	BorrowedCurrency string
	StartTime        string // closed only; filters on created_at, 30-day window max
	EndTime          string // closed only
	Limit            int
	Cursor           string
}

func (p ListParams) query() map[string]string {
	q := map[string]string{}
	if p.BorrowedCurrency != "" {
		q["borrowed_currency"] = p.BorrowedCurrency
	}
	if p.StartTime != "" {
		q["start_time"] = p.StartTime
	}
	if p.EndTime != "" {
		q["end_time"] = p.EndTime
	}
	if p.Limit > 0 {
		q["limit"] = strconv.Itoa(p.Limit)
	}
	if p.Cursor != "" {
		q["cursor"] = p.Cursor
	}
	return q
}

// ListOngoing returns ongoing positions (active, suspended, liquidating).
// API: GET /lendings/ongoing
func (c *LendingClient) ListOngoing(ctx context.Context, p ListParams) (*types.LendingList, error) {
	var r types.LendingList
	if err := c.client.GET(ctx, "/lendings/ongoing", p.query(), &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// ListClosed returns closed positions (repaid, liquidated).
// API: GET /lendings/closed
func (c *LendingClient) ListClosed(ctx context.Context, p ListParams) (*types.LendingList, error) {
	var r types.LendingList
	if err := c.client.GET(ctx, "/lendings/closed", p.query(), &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// ListTransactions returns completed transactions of a position.
// API: GET /lendings/transactions
func (c *LendingClient) ListTransactions(ctx context.Context, lendingUUID string, includeEntries bool, limit int, cursor string) (*types.LendingTransactionList, error) {
	q := map[string]string{"lending_uuid": lendingUUID}
	if includeEntries {
		q["include_entries"] = "true"
	}
	if limit > 0 {
		q["limit"] = strconv.Itoa(limit)
	}
	if cursor != "" {
		q["cursor"] = cursor
	}
	var r types.LendingTransactionList
	if err := c.client.GET(ctx, "/lendings/transactions", q, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
