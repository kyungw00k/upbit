package lending

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kyungw00k/upbit/api"
	"github.com/kyungw00k/upbit/types"
)

type captured struct {
	method, path, rawQuery, body, queryHash string
}

// newMock returns a client against a server that records the request and replies with status/response.
func newMock(t *testing.T, status int, response string) (*LendingClient, *captured, *int) {
	t.Helper()
	got := &captured{}
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		b, _ := io.ReadAll(r.Body)
		got.method, got.path, got.rawQuery, got.body = r.Method, r.URL.Path, r.URL.RawQuery, string(b)
		// JWT payload → query_hash
		parts := strings.Split(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), ".")
		if len(parts) == 3 {
			payload, _ := base64.RawURLEncoding.DecodeString(parts[1])
			var claims struct {
				QueryHash string `json:"query_hash"`
			}
			_ = json.Unmarshal(payload, &claims)
			got.queryHash = claims.QueryHash
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(srv.Close)
	return NewLendingClient(api.NewClientWithURL(srv.URL, "ak", "sk")), got, &hits
}

func sha512hex(s string) string {
	h := sha512.Sum512([]byte(s))
	return hex.EncodeToString(h[:])
}

const accepted = `{"request_uuid":"r1","identifier":"id1","action":"borrow","state":"processing","failure":null,
	"created_at":"2026-08-08T10:00:00+09:00","completed_at":null,"lending_uuid":null,"lending_state":null,"transaction_uuid":null}`

func TestBorrowBodyAndQueryHash(t *testing.T) {
	lc, got, _ := newMock(t, http.StatusAccepted, accepted)
	res, err := lc.Borrow(context.Background(), &BorrowRequest{
		BorrowCurrency: "BTC",
		BorrowAmount:   "0.01000000",
		Collaterals: []types.LendingCollateral{
			{Currency: "KRW", Amount: "1500000"},
			{Currency: "ETH", Amount: "0.20000000"},
		},
		Identifier: "id1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.RequestUUID != "r1" || res.State != "processing" || res.LendingUUID != "" {
		t.Errorf("unexpected response: %+v", res)
	}
	if got.method != http.MethodPost || got.path != "/lendings" {
		t.Errorf("got %s %s", got.method, got.path)
	}
	wantBody := `{"borrow_currency":"BTC","borrow_amount":"0.01000000","collaterals":[{"currency":"KRW","amount":"1500000"},{"currency":"ETH","amount":"0.20000000"}],"identifier":"id1"}`
	if got.body != wantBody {
		t.Errorf("body\n got  %s\n want %s", got.body, wantBody)
	}
	// 문서의 직렬화 예시와 같은 형태: 배열은 공백 없는 JSON 문자열
	wantQuery := `borrow_currency=BTC&borrow_amount=0.01000000&collaterals=[{"currency":"KRW","amount":"1500000"},{"currency":"ETH","amount":"0.20000000"}]&identifier=id1`
	if got.queryHash != sha512hex(wantQuery) {
		t.Errorf("query_hash does not match sha512(%s)", wantQuery)
	}
}

func TestWriteRequests(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		call     func(*LendingClient) error
		wantPath string
		wantBody string
	}{
		{"test", func(c *LendingClient) error {
			_, err := c.Test(ctx, &BorrowRequest{BorrowCurrency: "BTC", BorrowAmount: "1", Collaterals: []types.LendingCollateral{{Currency: "KRW", Amount: "1"}}})
			return err
		}, "/lendings/test", `{"borrow_currency":"BTC","borrow_amount":"1","collaterals":[{"currency":"KRW","amount":"1"}]}`},
		{"borrow_more", func(c *LendingClient) error {
			_, err := c.BorrowMore(ctx, &BorrowMoreRequest{UUID: "u", BorrowAmount: "0.5", Identifier: "i"})
			return err
		}, "/lendings/borrow_more", `{"uuid":"u","borrow_amount":"0.5","identifier":"i"}`},
		{"add_collateral", func(c *LendingClient) error {
			_, err := c.AddCollateral(ctx, &AddCollateralRequest{UUID: "u", Collaterals: []types.LendingCollateral{{Currency: "KRW", Amount: "500000"}}})
			return err
		}, "/lendings/adjust_collateral", `{"uuid":"u","type":"add","collaterals":[{"currency":"KRW","amount":"500000"}]}`},
		{"repay_amount", func(c *LendingClient) error {
			_, err := c.Repay(ctx, &RepayRequest{UUID: "u", RepaymentAmount: "0.004"})
			return err
		}, "/lendings/repay", `{"uuid":"u","repayment_amount":"0.004"}`},
		{"repay_full", func(c *LendingClient) error {
			_, err := c.Repay(ctx, &RepayRequest{UUID: "u", RepaymentMode: "full"})
			return err
		}, "/lendings/repay", `{"uuid":"u","repayment_mode":"full"}`},
		{"repay_with_collateral", func(c *LendingClient) error {
			_, err := c.RepayWithCollateral(ctx, &RepayWithCollateralRequest{UUID: "u"})
			return err
		}, "/lendings/repay_with_collateral", `{"uuid":"u"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lc, got, _ := newMock(t, http.StatusAccepted, accepted)
			if err := tc.call(lc); err != nil {
				t.Fatal(err)
			}
			if got.method != http.MethodPost || got.path != tc.wantPath || got.body != tc.wantBody {
				t.Errorf("got %s %s %s\nwant POST %s %s", got.method, got.path, got.body, tc.wantPath, tc.wantBody)
			}
		})
	}
}

func TestWriteIsNotRetriedOnServerError(t *testing.T) {
	lc, _, hits := newMock(t, http.StatusServiceUnavailable, `{"error":{"name":"service_unavailable","message":"x"}}`)
	_, err := lc.Repay(context.Background(), &RepayRequest{UUID: "u", RepaymentMode: "full"})
	if apiErr, ok := api.AsAPIError(err); !ok || apiErr.Code != "service_unavailable" {
		t.Fatalf("want service_unavailable, got %v", err)
	}
	if *hits != 1 {
		t.Fatalf("write must be sent exactly once, got %d", *hits)
	}
}

func TestReads(t *testing.T) {
	ctx := context.Background()

	lc, got, _ := newMock(t, 200, `{"request_uuid":"r1","action":"repay","state":"failed","failure":{"name":"exceed_lending_repay_amount","message":"m"},"created_at":"t","lending_uuid":"l1","lending_state":"active"}`)
	req, err := lc.GetRequest(ctx, "", "id1")
	if err != nil || got.path != "/lendings/request" || got.rawQuery != "identifier=id1" {
		t.Fatalf("GetRequest: %v %s?%s", err, got.path, got.rawQuery)
	}
	if req.Failure == nil || req.Failure.Name != "exceed_lending_repay_amount" || req.LendingState != "active" {
		t.Errorf("unexpected request: %+v", req)
	}

	lc, got, _ = newMock(t, 200, `{"uuid":"l1","state":"active","closure_type":null,"current_ltv":"0.52","liquidation_ltv":"0.9500",
		"borrowed_currency":"BTC","borrowed_amount":"0.01","unpaid_amount":null,
		"collaterals":[{"currency":"KRW","amount":"1500000","factor":"1.0000"}],
		"estimated_fee":{"currency":"BTC","amount":"0.00001"},"final_fee":null,"created_at":"c","expire_at":"e","closed_at":null}`)
	l, err := lc.GetLending(ctx, "l1")
	if err != nil || got.path != "/lending" || got.rawQuery != "uuid=l1" {
		t.Fatalf("GetLending: %v %s?%s", err, got.path, got.rawQuery)
	}
	if l.CurrentLTV != "0.52" || l.ClosureType != "" || l.FinalFee != nil || l.EstimatedFee.Amount != "0.00001" || l.Collaterals[0].Factor != "1.0000" {
		t.Errorf("unexpected lending: %+v", l)
	}

	lc, got, _ = newMock(t, 200, `{"lendings":[{"uuid":"l1","state":"repaid","closure_type":"repay"}],"next_cursor":"l1"}`)
	list, err := lc.ListClosed(ctx, ListParams{BorrowedCurrency: "BTC", StartTime: "2026-11-01T00:00:00+09:00", Limit: 5})
	if err != nil || got.path != "/lendings/closed" || len(list.Lendings) != 1 || list.NextCursor != "l1" {
		t.Fatalf("ListClosed: %v %s %+v", err, got.path, list)
	}
	for _, want := range []string{"borrowed_currency=BTC", "limit=5", "start_time=2026-11-01T00%3A00%3A00%2B09%3A00"} {
		if !strings.Contains(got.rawQuery, want) {
			t.Errorf("query %q missing %q", got.rawQuery, want)
		}
	}

	lc, got, _ = newMock(t, 200, `{"transactions":[{"uuid":"t1","type":"borrow","created_at":"c","entries":[{"uuid":"e1","sequence":1,"type":"collateral_deposit","source":"collateral","currency":"KRW","amount":"1500000","fiat_value":"1500000.00000000","created_at":"c","execution":null}]}],"next_cursor":null}`)
	txs, err := lc.ListTransactions(ctx, "l1", true, 0, "")
	if err != nil || got.path != "/lendings/transactions" || !strings.Contains(got.rawQuery, "include_entries=true") {
		t.Fatalf("ListTransactions: %v %s?%s", err, got.path, got.rawQuery)
	}
	if txs.Transactions[0].Entries[0].Type != "collateral_deposit" || txs.NextCursor != "" {
		t.Errorf("unexpected transactions: %+v", txs)
	}
}
