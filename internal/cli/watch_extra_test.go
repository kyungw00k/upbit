package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseIndicatorSpec(t *testing.T) {
	cases := map[string]string{
		"rsi:period=14": `{"type":"rsi","params":{"period":14}}`,
		"moving_average:type=SMA,period=20@price_cross_above": `{"type":"moving_average","params":{"period":20,"type":"SMA"},"trigger":"price_cross_above"}`,
		"volume:period=20@volume_spike:multiplier=2.5":        `{"type":"volume","params":{"period":20},"trigger":"volume_spike","event_params":{"multiplier":2.5}}`,
	}
	for spec, want := range cases {
		ind, err := parseIndicatorSpec(spec)
		if err != nil {
			t.Fatalf("%s: %v", spec, err)
		}
		got, _ := json.Marshal(ind)
		if string(got) != want {
			t.Errorf("%s:\n got  %s\n want %s", spec, got, want)
		}
	}
	for _, spec := range []string{"", ":period=14", "rsi:period", "rsi:=14", "rsi:period=14@"} {
		if _, err := parseIndicatorSpec(spec); err == nil {
			t.Errorf("%q: want error", spec)
		}
	}
}

func TestFormatIndicator(t *testing.T) {
	got := formatIndicator([]byte(`{"type":"indicator_signal","code":"KRW-BTC","timeframe":"5m","indicator":"rsi",
		"params":{"period":14},"trigger":"overbought","event_params":{"threshold":70},
		"candle_date_time_utc":"2026-09-03T04:50:00","value":{"rsi":71.5},"timestamp":1788411301095,"stream_type":"REALTIME"}`))
	want := "KRW-BTC       5m    rsi(period=14)  rsi: 71.5  ⚑ overbought(threshold=70)  09-03 13:50"
	if got != want {
		t.Errorf("\n got  %q\n want %q", got, want)
	}
}

func TestFormatAnnouncement(t *testing.T) {
	msg := []byte(`{"type":"announcement","event_type":"UPDATED","uuid":"1","title":"T","category":"trade",
		"url":"https://u","first_listed_at":"2026-07-14T16:36:34+09:00","listed_at":"2026-07-15T09:00:00+09:00",
		"timestamp":1752566400123,"stream_type":"REALTIME","body":null}`)
	want := "[07-15 09:00] UPDATED  trade          T  https://u"
	if got := formatAnnouncement(msg, false); got != want {
		t.Errorf("\n got  %q\n want %q", got, want)
	}
	// --body 요청했는데 서버가 body 를 null 로 준 경우 안내 줄이 붙는다
	if got := formatAnnouncement(msg, true); !strings.HasPrefix(got, want+"\n") {
		t.Errorf("want omitted-body notice, got %q", got)
	}
}
