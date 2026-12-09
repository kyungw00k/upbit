package websocket

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kyungw00k/upbit/api"
)

func TestConnectTooManyConnectionsFailsFast(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"name":"too_many_connections","message":"limit"}}`))
	}))
	defer srv.Close()

	c := NewWSClient("ws" + strings.TrimPrefix(srv.URL, "http"))
	err := c.Connect(context.Background())

	apiErr, ok := api.AsAPIError(err)
	if !ok || apiErr.Code != "too_many_connections" || apiErr.StatusCode != 429 {
		t.Fatalf("want too_many_connections APIError, got %v", err)
	}
	if n := atomic.LoadInt32(&hits); n != 1 {
		t.Fatalf("want 1 dial attempt (no retry), got %d", n)
	}
}

func TestBuildSubscribeMessageIndicatorAndAnnouncement(t *testing.T) {
	msg, err := BuildSubscribeMessageWithTicket("t", []SubscriptionType{
		{Type: "announcement", Categories: []string{"trade"}, IncludeBody: true},
		{Type: "indicator_signal", Codes: []string{"KRW-BTC"}, Timeframe: "5m", Indicators: []Indicator{{
			Type:        "rsi",
			Params:      map[string]interface{}{"period": 14},
			Trigger:     "overbought",
			EventParams: map[string]interface{}{"threshold": 70},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got, want interface{}
	_ = json.Unmarshal(msg, &got)
	_ = json.Unmarshal([]byte(`[
		{"ticket":"t"},
		{"type":"announcement","categories":["trade"],"include_body":true},
		{"type":"indicator_signal","codes":["KRW-BTC"],"timeframe":"5m","indicators":[
			{"type":"rsi","params":{"period":14},"trigger":"overbought","event_params":{"threshold":70}}]},
		{"format":"DEFAULT"}]`), &want)
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Fatalf("got  %s\nwant %s", g, w)
	}
}
