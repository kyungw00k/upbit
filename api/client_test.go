package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestJSONBodyToQueryString(t *testing.T) {
	cases := map[string]string{
		`{"market":"KRW-BTC","side":"bid","volume":"0.1"}`: `market=KRW-BTC&side=bid&volume=0.1`,
		`{"a":1,"b":true,"c":null,"d":1.5}`:                `a=1&b=true&d=1.5`,
		// 배열·객체는 공백 없는 JSON 문자열 (lending docs)
		`{"borrow_currency":"BTC","collaterals":[{"currency":"KRW","amount":"1500000"},{"currency":"ETH","amount":"0.20000000"}],"identifier":"x"}`: `borrow_currency=BTC&collaterals=[{"currency":"KRW","amount":"1500000"},{"currency":"ETH","amount":"0.20000000"}]&identifier=x`,
		`{"uuid":"u", "collaterals": [ {"currency": "KRW"} ]}`: `uuid=u&collaterals=[{"currency":"KRW"}]`,
	}
	for body, want := range cases {
		if got := jsonBodyToQueryString([]byte(body)); got != want {
			t.Errorf("body %s\n got  %s\n want %s", body, got, want)
		}
	}
}

func TestPOSTOnceDoesNotRetry(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":{"name":"service_unavailable","message":"x"}}`))
	}))
	defer srv.Close()

	c := NewClientWithURL(srv.URL, "ak", "sk")
	err := c.POSTOnce(context.Background(), "/lendings", map[string]string{"a": "b"}, nil)
	if apiErr, ok := AsAPIError(err); !ok || apiErr.Code != "service_unavailable" {
		t.Fatalf("want service_unavailable, got %v", err)
	}
	if n := atomic.LoadInt32(&hits); n != 1 {
		t.Fatalf("want exactly 1 request, got %d", n)
	}
}
