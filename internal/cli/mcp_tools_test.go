package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func mustTool(t *testing.T, name string) *mcpTool {
	t.Helper()
	tools, err := buildMCPTools(true, validWriteGroups)
	if err != nil {
		t.Fatalf("buildMCPTools: %v", err)
	}
	for _, tool := range tools {
		if tool.tool.Name == name {
			return tool
		}
	}
	t.Fatalf("tool %s not built", name)
	return nil
}

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	args, err := decodeMCPArgs(json.RawMessage(s))
	if err != nil {
		t.Fatalf("decode %s: %v", s, err)
	}
	return args
}

func TestBuildMCPToolsCoversAllowlist(t *testing.T) {
	tools, err := buildMCPTools(true, validWriteGroups)
	if err != nil {
		t.Fatalf("buildMCPTools: %v", err)
	}
	if len(tools) != len(mcpPolicies) {
		t.Errorf("built %d tools, allowlist has %d", len(tools), len(mcpPolicies))
	}
	for _, tool := range tools {
		// 스키마의 모든 파라미터는 위치 인자이거나 실제 플래그여야 한다
		pos := map[string]bool{}
		for _, a := range tool.positional {
			pos[a.name] = true
		}
		cmd, _, err := rootCmd.Find(tool.path)
		if err != nil {
			t.Fatalf("%s: path %v: %v", tool.tool.Name, tool.path, err)
		}
		for name := range tool.props {
			if pos[name] || name == confirmTokenParam {
				continue
			}
			if cmd.Flags().Lookup(name) == nil {
				t.Errorf("%s: parameter %q is neither positional nor a flag", tool.tool.Name, name)
			}
		}
	}
}

// cloneSchema 비교용 깊은 복사 (map, slice 를 새로 만든다)
func cloneSchema(s ToolSchema) ToolSchema {
	c := s
	c.Parameters.Properties = make(map[string]ToolSchemaProperty, len(s.Parameters.Properties))
	for k, v := range s.Parameters.Properties {
		c.Parameters.Properties[k] = v
	}
	c.Parameters.Required = append([]string(nil), s.Parameters.Required...)
	return c
}

// 변환에 넘긴 바로 그 스키마가 변환 전후로 같아야 한다 (tool-schema 출력과 맵을 공유하므로)
func TestNewMCPToolDoesNotMutateInput(t *testing.T) {
	cases := []struct {
		cmdName string
		schema  ToolSchema
		policy  mcpPolicy
	}{
		{"buy", buildSchema(buyCmd, ""), mcpPolicies["upbit_buy"]},
		{"deposit address", buildSchema(depositAddressCmd, "deposit"), mcpPolicies["upbit_deposit_address"]},
	}
	for _, tc := range cases {
		before := cloneSchema(tc.schema)
		tool, err := newMCPTool(tc.schema, tc.policy)
		if err != nil {
			t.Fatalf("%s: %v", tc.cmdName, err)
		}
		if !reflect.DeepEqual(tc.schema, before) {
			t.Errorf("%s: newMCPTool changed its input schema\nbefore: %+v\nafter:  %+v", tc.cmdName, before, tc.schema)
		}
		// 결과를 바꿔도 입력에 번지지 않아야 한다
		for k := range tool.props {
			delete(tool.props, k)
		}
		if len(tool.required) > 0 {
			tool.required[0] = "mutated"
		}
		if !reflect.DeepEqual(tc.schema, before) {
			t.Errorf("%s: tool shares maps or slices with its input schema", tc.cmdName)
		}
	}
	if _, ok := buildSchema(buyCmd, "").Parameters.Properties["force"]; !ok {
		t.Error("tool-schema for buy must still include force")
	}
}

func TestMCPToolPaths(t *testing.T) {
	cases := map[string][]string{
		"upbit_ticker":                 {"ticker"},
		"upbit_order_show":             {"order", "show"},
		"upbit_deposit_show":           {"deposit", "show"},
		"upbit_lending_show":           {"lending", "show"},
		"upbit_deposit_address":        {"deposit", "address"},
		"upbit_deposit_address_create": {"deposit", "address", "create"},
		"upbit_pocket_transfer_list":   {"pocket", "transfer", "list"},
	}
	for name, want := range cases {
		if got := mustTool(t, name).path; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: path %v, want %v", name, got, want)
		}
	}
}

func TestBuildArgv(t *testing.T) {
	cases := []struct {
		tool string
		args string
		want []string
	}{
		{"upbit_ticker", `{}`, []string{"ticker", "-o", "json", "--"}},
		{"upbit_ticker", `{"quote":"KRW"}`, []string{"ticker", "--quote=KRW", "-o", "json", "--"}},
		{"upbit_candle", `{"market":"KRW-BTC","interval":"1m","count":1000,"asc":false}`,
			[]string{"candle", "--asc=false", "--count=1000", "--interval=1m", "-o", "json", "--", "KRW-BTC"}},
		{"upbit_order_show", `{"uuid":["-abc"]}`, []string{"order", "show", "-o", "json", "--", "-abc"}},
		{"upbit_trades", `{"market":"KRW-BTC","count":5}`, []string{"trades", "--count=5", "-o", "json", "--", "KRW-BTC"}},
		{"upbit_deposit_address", `{"currency":"BTC","net-type":"-x"}`,
			[]string{"deposit", "address", "--net-type=-x", "-o", "json", "--", "BTC"}},
		{"upbit_pocket_transfer_send", `{"to":"p","currency":"KRW","amount":"1","confirm_token":"t"}`,
			[]string{"pocket", "transfer", "send", "-o", "json", "--", "p", "KRW", "1"}},
		{"upbit_tick-size", `{"market":["KRW-BTC","KRW-ETH"]}`, []string{"tick-size", "-o", "json", "--", "KRW-BTC", "KRW-ETH"}},
		{"upbit_ticker", `null`, []string{"ticker", "-o", "json", "--"}},
	}
	for _, tc := range cases {
		got, err := mustTool(t, tc.tool).buildArgv(decode(t, tc.args))
		if err != nil {
			t.Errorf("%s %s: %v", tc.tool, tc.args, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s %s\n got: %q\nwant: %q", tc.tool, tc.args, got, tc.want)
		}
	}
}

func TestBuildArgvRejects(t *testing.T) {
	cases := []struct {
		tool    string
		args    string
		wantErr string
	}{
		{"upbit_candle", `{"count":1001}`, "at most 1000"},
		{"upbit_candle", `{"count":1.5}`, "must be an integer"},
		{"upbit_candle", `{"count":"10"}`, "must be an integer"},
		{"upbit_candle", `{"asc":"yes"}`, "must be a boolean"},
		{"upbit_candle", `{"output":"table"}`, `unknown parameter "output"`},
		{"upbit_candle", `{"force":true}`, `unknown parameter "force"`},
		{"upbit_buy", `{"market":"KRW-BTC","test":true}`, `unknown parameter "test"`},
		{"upbit_ticker", `{"confirm_token":"x"}`, `unknown parameter "confirm_token"`},
		{"upbit_order_show", `{}`, `missing required parameter "uuid"`},
		{"upbit_order_show", `{"uuid":""}`, `missing required parameter "uuid"`},
		{"upbit_tick-size", `{"market":[]}`, `missing required parameter "market"`},
		{"upbit_ticker", `{"market":["KRW-BTC",1]}`, "array of non-empty strings"},
		{"upbit_ticker", `{"market":"KRW-BTC"}`, "must be an array"},
		{"upbit_trades", `{"market":7}`, "must be a string"},
		{"upbit_buy", `{"market":"KRW-BTC","confirm_token":{"a":1}}`, `parameter "confirm_token" must be a string`},
		{"upbit_order_cancel", `{"uuid":["u1"],"confirm_token":5}`, `parameter "confirm_token" must be a string`},
	}
	for _, tc := range cases {
		_, err := mustTool(t, tc.tool).buildArgv(decode(t, tc.args))
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s %s: err = %v, want containing %q", tc.tool, tc.args, err, tc.wantErr)
		}
	}
}

func TestDecodeMCPArgsRejectsNonObject(t *testing.T) {
	for _, raw := range []string{`[1]`, `"x"`, `{"a":1} {"b":2}`, `{`} {
		if _, err := decodeMCPArgs(json.RawMessage(raw)); err == nil {
			t.Errorf("%s: want error", raw)
		}
	}
}

func TestMCPToolEnabled(t *testing.T) {
	order := map[string]bool{"order": true}
	cases := []struct {
		p       mcpPolicy
		auth    bool
		groups  map[string]bool
		enabled bool
	}{
		{mcpPolicy{}, false, nil, true},
		{mcpPolicy{auth: true}, false, nil, false},
		{mcpPolicy{auth: true}, true, nil, true},
		{mcpPolicy{auth: true, group: "order"}, true, nil, false},
		{mcpPolicy{auth: true, group: "order"}, true, order, true},
		{mcpPolicy{auth: true, group: "order"}, false, order, false},
		{mcpPolicy{auth: true, group: "lending"}, true, order, false},
	}
	for i, tc := range cases {
		if got := mcpToolEnabled(tc.p, tc.auth, tc.groups); got != tc.enabled {
			t.Errorf("case %d %+v auth=%v groups=%v: got %v", i, tc.p, tc.auth, tc.groups, got)
		}
	}
}
