package cli

import (
	"encoding/json"
	"testing"
)

func TestParseCollaterals(t *testing.T) {
	got, err := parseCollaterals([]string{"krw:1500000", " ETH : 0.2 "})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(got)
	if want := `[{"currency":"KRW","amount":"1500000"},{"currency":"ETH","amount":"0.2"}]`; string(b) != want {
		t.Errorf("got %s\nwant %s", b, want)
	}
	for _, bad := range []string{"KRW", "KRW:", ":100", ""} {
		if _, err := parseCollaterals([]string{bad}); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestLooksLikeUUID(t *testing.T) {
	if !looksLikeUUID("9f432943-54e0-40b7-825f-b6fec8b42b79") {
		t.Error("uuid not recognized")
	}
	for _, s := range []string{"BTC", "", "KRW-BTC"} {
		if looksLikeUUID(s) {
			t.Errorf("%q recognized as uuid", s)
		}
	}
}
