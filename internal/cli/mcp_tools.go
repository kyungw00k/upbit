package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MCP 쓰기 그룹 이름 (docs/mcp-design.md 5절 1항). withdraw 는 그룹이 없다.
const (
	writeGroupOrder   = "order"
	writeGroupLending = "lending"
	writeGroupPocket  = "pocket"
	writeGroupDeposit = "deposit"
)

var validWriteGroups = []string{writeGroupOrder, writeGroupLending, writeGroupPocket, writeGroupDeposit}

// mcpPolicy 도구 하나의 노출 규칙
type mcpPolicy struct {
	auth     bool   // API 키 필요
	group    string // 비면 읽기 도구, 있으면 해당 쓰기 그룹을 켰을 때만 등록
	fund     bool   // 자산 이동 또는 주문 (destructiveHint)
	maxCount int64  // count 파라미터 상한 (0 이면 없음)
}

// mcpPolicies MCP 허용 목록. 여기 없는 명령은 등록하지 않는다 (새 명령이 실수로 노출되지 않게).
var mcpPolicies = map[string]mcpPolicy{
	// 시세 (인증 불필요)
	"upbit_ticker":           {},
	"upbit_orderbook":        {},
	"upbit_orderbook-levels": {},
	"upbit_trades":           {},
	"upbit_candle":           {maxCount: 1000},
	"upbit_market":           {},
	"upbit_tick-size":        {},

	// 계정 조회 (인증 필요)
	"upbit_balance":               {auth: true},
	"upbit_api-keys":              {auth: true},
	"upbit_wallet":                {auth: true},
	"upbit_order_list":            {auth: true},
	"upbit_order_show":            {auth: true},
	"upbit_order_chance":          {auth: true},
	"upbit_deposit_list":          {auth: true},
	"upbit_deposit_show":          {auth: true},
	"upbit_deposit_address":       {auth: true},
	"upbit_withdraw_list":         {auth: true},
	"upbit_withdraw_show":         {auth: true},
	"upbit_travelrule_vasps":      {auth: true},
	"upbit_lending_chance":        {auth: true},
	"upbit_lending_list":          {auth: true},
	"upbit_lending_show":          {auth: true},
	"upbit_lending_status":        {auth: true},
	"upbit_pocket_list":           {auth: true},
	"upbit_pocket_balance":        {auth: true},
	"upbit_pocket_apikeys":        {auth: true},
	"upbit_pocket_transfer_list":  {auth: true},
	"upbit_pocket_universal_list": {auth: true},

	// 쓰기 (인증 필요, 그룹을 켰을 때만)
	"upbit_buy":                    {auth: true, group: writeGroupOrder, fund: true},
	"upbit_sell":                   {auth: true, group: writeGroupOrder, fund: true},
	"upbit_order_cancel":           {auth: true, group: writeGroupOrder},
	"upbit_order_replace":          {auth: true, group: writeGroupOrder, fund: true},
	"upbit_lending_borrow":         {auth: true, group: writeGroupLending, fund: true},
	"upbit_lending_repay":          {auth: true, group: writeGroupLending, fund: true},
	"upbit_lending_add-collateral": {auth: true, group: writeGroupLending, fund: true},
	"upbit_pocket_transfer_send":   {auth: true, group: writeGroupPocket, fund: true},
	"upbit_pocket_universal_send":  {auth: true, group: writeGroupPocket, fund: true},
	"upbit_deposit_address_create": {auth: true, group: writeGroupDeposit},
	"upbit_travelrule_verify-txid": {auth: true, group: writeGroupDeposit},
	"upbit_travelrule_verify-uuid": {auth: true, group: writeGroupDeposit},
}

// mcpHiddenParams MCP 입력 스키마에서 빼는 파라미터. 서버가 -o json 을 붙이고,
// --force 와 --test 는 확인 절차(t-004) 안에서만 서버가 붙인다.
var mcpHiddenParams = []string{"output", "json", "force", "test"}

// confirmTokenParam 쓰기 도구에 추가하는 확인 토큰 파라미터
const confirmTokenParam = "confirm_token"

// mcpTool MCP 에 등록할 도구 하나와 CLI 인자 변환 정보
type mcpTool struct {
	tool       *mcp.Tool
	path       []string // 루트 뒤 명령 경로 (예: order, cancel)
	positional []useArg
	props      map[string]ToolSchemaProperty
	required   []string
	policy     mcpPolicy
}

func (t *mcpTool) write() bool { return t.policy.group != "" }

// mcpToolEnabled 키 유무와 허용 그룹으로 등록 여부 판정
func mcpToolEnabled(p mcpPolicy, hasAuth bool, groups map[string]bool) bool {
	if p.auth && !hasAuth {
		return false
	}
	return p.group == "" || groups[p.group]
}

// buildMCPTools tool-schema 수집 결과를 허용 목록으로 걸러 MCP 도구로 변환 (이름순)
func buildMCPTools(hasAuth bool, writeGroups []string) ([]*mcpTool, error) {
	groups := make(map[string]bool, len(writeGroups))
	for _, g := range writeGroups {
		groups[g] = true
	}

	// deposit address 는 하위 명령(create)이 있어 collectSchemas 가 건너뛰므로 직접 추가
	schemas := append(collectSchemas(rootCmd, ""), buildSchema(depositAddressCmd, "deposit"))

	found := make(map[string]bool, len(mcpPolicies))
	var tools []*mcpTool
	for _, s := range schemas {
		p, ok := mcpPolicies[s.Name]
		if !ok {
			continue
		}
		found[s.Name] = true
		if !mcpToolEnabled(p, hasAuth, groups) {
			continue
		}
		t, err := newMCPTool(s, p)
		if err != nil {
			return nil, err
		}
		tools = append(tools, t)
	}

	for name := range mcpPolicies {
		if !found[name] {
			return nil, fmt.Errorf("mcp: allowlisted tool %s has no matching command", name)
		}
	}
	sort.Slice(tools, func(i, j int) bool { return tools[i].tool.Name < tools[j].tool.Name })
	return tools, nil
}

// newMCPTool ToolSchema 하나를 MCP 도구로 변환. 원본 스키마는 바꾸지 않는다.
func newMCPTool(s ToolSchema, p mcpPolicy) (*mcpTool, error) {
	props := make(map[string]ToolSchemaProperty, len(s.Parameters.Properties)+1)
	for k, v := range s.Parameters.Properties {
		props[k] = v
	}
	for _, h := range mcpHiddenParams {
		delete(props, h)
	}
	if p.group != "" {
		props[confirmTokenParam] = ToolSchemaProperty{
			Type:        "string",
			Description: "Token from the preview call. Omit on the first call.",
		}
	}
	required := append([]string(nil), s.Parameters.Required...)

	input := ToolSchemaParams{Type: "object", Properties: props, Required: required}
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("mcp: %s input schema: %w", s.Name, err)
	}

	tool := &mcp.Tool{
		Name:        s.Name,
		Description: s.Description,
		InputSchema: json.RawMessage(inputJSON),
		Annotations: mcpAnnotations(p),
	}
	// 구버전 클라이언트는 object 가 아닌 outputSchema 를 거부하므로 object 응답만 선언한다
	if s.Response != nil && s.Response.Type == "object" {
		out, err := json.Marshal(s.Response)
		if err != nil {
			return nil, fmt.Errorf("mcp: %s output schema: %w", s.Name, err)
		}
		tool.OutputSchema = json.RawMessage(out)
	}

	return &mcpTool{
		tool:       tool,
		path:       strings.Fields(s.cmd.CommandPath())[1:],
		positional: parseUseArgs(s.cmd.Use),
		props:      props,
		required:   required,
		policy:     p,
	}, nil
}

// mcpAnnotations 읽기는 readOnlyHint, 자금 도구는 destructiveHint. 모두 외부 API 를 부르므로 openWorldHint.
func mcpAnnotations(p mcpPolicy) *mcp.ToolAnnotations {
	openWorld := true
	destructive := p.fund
	return &mcp.ToolAnnotations{
		ReadOnlyHint:    p.group == "",
		DestructiveHint: &destructive,
		OpenWorldHint:   &openWorld,
	}
}

// decodeMCPArgs tools/call 인자를 객체로 해석. 없거나 null 이면 빈 객체.
func decodeMCPArgs(raw json.RawMessage) (map[string]any, error) {
	args := map[string]any{}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return args, nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&args); err != nil {
		return nil, fmt.Errorf("arguments must be a JSON object: %v", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("arguments must be a single JSON object")
	}
	return args, nil
}

// buildArgv 검증한 인자를 CLI 인자 배열로 변환.
// 플래그는 --name=value 로 붙여 '-' 로 시작하는 값도 값으로 넘기고, 위치 인자는 -- 뒤에 둔다.
func (t *mcpTool) buildArgv(args map[string]any) ([]string, error) {
	for _, r := range t.required {
		if v, ok := args[r]; !ok || isEmptyArg(v) {
			return nil, fmt.Errorf("missing required parameter %q", r)
		}
	}

	positional := make(map[string]bool, len(t.positional))
	for _, a := range t.positional {
		positional[a.name] = true
	}

	names := make([]string, 0, len(args))
	for k := range args {
		names = append(names, k)
	}
	sort.Strings(names)

	argv := append([]string(nil), t.path...)
	for _, name := range names {
		prop, ok := t.props[name]
		if !ok {
			return nil, fmt.Errorf("unknown parameter %q (allowed: %s)", name, strings.Join(t.paramNames(), ", "))
		}
		if name == confirmTokenParam {
			// 스키마대로 타입만 검사하고 CLI 로는 넘기지 않는다 (확인 절차가 쓴다)
			if _, err := argStrings(name, prop, args[name]); err != nil {
				return nil, err
			}
			continue
		}
		if positional[name] {
			continue
		}
		vals, err := argStrings(name, prop, args[name])
		if err != nil {
			return nil, err
		}
		if name == "count" && t.policy.maxCount > 0 {
			if n, _ := args[name].(json.Number).Int64(); n > t.policy.maxCount {
				return nil, fmt.Errorf("count must be at most %d, got %d", t.policy.maxCount, n)
			}
		}
		for _, v := range vals {
			argv = append(argv, "--"+name+"="+v)
		}
	}
	argv = append(argv, "-o", "json", "--")

	skipped := ""
	for _, a := range t.positional {
		v, ok := args[a.name]
		if !ok || isEmptyArg(v) {
			if skipped == "" {
				skipped = a.name
			}
			continue
		}
		if skipped != "" {
			return nil, fmt.Errorf("parameter %q requires %q", a.name, skipped)
		}
		vals, err := argStrings(a.name, t.props[a.name], v)
		if err != nil {
			return nil, err
		}
		argv = append(argv, vals...)
	}
	return argv, nil
}

func (t *mcpTool) paramNames() []string {
	names := make([]string, 0, len(t.props))
	for k := range t.props {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func isEmptyArg(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case []any:
		return len(x) == 0
	}
	return false
}

// argStrings 스키마 타입대로 값을 검사하고 CLI 문자열로 바꾼다 (스키마가 광고한 타입만 받는다)
func argStrings(name string, prop ToolSchemaProperty, v any) ([]string, error) {
	switch prop.Type {
	case "string":
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("parameter %q must be a string", name)
		}
		return []string{s}, nil
	case "boolean":
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("parameter %q must be a boolean", name)
		}
		return []string{fmt.Sprint(b)}, nil
	case "integer":
		n, ok := v.(json.Number)
		if !ok {
			return nil, fmt.Errorf("parameter %q must be an integer", name)
		}
		if _, err := n.Int64(); err != nil {
			return nil, fmt.Errorf("parameter %q must be an integer, got %s", name, n)
		}
		return []string{n.String()}, nil
	case "number":
		n, ok := v.(json.Number)
		if !ok {
			return nil, fmt.Errorf("parameter %q must be a number", name)
		}
		if f, err := n.Float64(); err != nil || math.IsInf(f, 0) {
			return nil, fmt.Errorf("parameter %q must be a number, got %s", name, n)
		}
		return []string{n.String()}, nil
	case "array":
		items, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("parameter %q must be an array of strings", name)
		}
		out := make([]string, 0, len(items))
		for _, it := range items {
			s, ok := it.(string)
			if !ok || s == "" {
				return nil, fmt.Errorf("parameter %q must be an array of non-empty strings", name)
			}
			out = append(out, s)
		}
		return out, nil
	}
	return nil, fmt.Errorf("parameter %q has unsupported type %q", name, prop.Type)
}
