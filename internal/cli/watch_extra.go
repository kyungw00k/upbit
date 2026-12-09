package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	ws "github.com/kyungw00k/upbit/api/websocket"
	"github.com/kyungw00k/upbit/internal/i18n"
	"github.com/kyungw00k/upbit/types"
)

// --- watch announcement ---

var watchAnnouncementCmd = &cobra.Command{
	Use:   "announcement",
	Short: i18n.T(i18n.MsgWatchAnnouncementShort),
	Args:  cobra.NoArgs,
	Example: `  upbit watch announcement
  upbit watch announcement -c trade,wallet
  upbit watch announcement --body`,
	RunE: func(cmd *cobra.Command, args []string) error {
		categories, _ := cmd.Flags().GetStringSlice("category")
		body, _ := cmd.Flags().GetBool("body")
		sub := []ws.SubscriptionType{{Type: "announcement", Categories: categories, IncludeBody: body}}
		return runPrivateStream(cmd, sub, func(data []byte) string { return formatAnnouncement(data, body) }, nil)
	},
}

// --- watch indicator ---

var watchIndicatorCmd = &cobra.Command{
	Use:   "indicator <market...>",
	Short: i18n.T(i18n.MsgWatchIndicatorShort),
	Long:  i18n.T(i18n.MsgWatchIndicatorLong),
	Args:  RequireMinArgs(1, i18n.T(i18n.ErrCandleMarketRequired)),
	Example: `  upbit watch indicator KRW-BTC -I rsi:period=14
  upbit watch indicator KRW-BTC KRW-ETH -i 15m -I moving_average:type=SMA,period=20 -I macd:fast=12,slow=26,signal_period=9
  upbit watch indicator KRW-BTC -I rsi:period=14@overbought:threshold=70
  upbit watch indicator KRW-BTC -I ma_crossover:type=SMA,short_period=5,long_period=20@golden_cross`,
	RunE: func(cmd *cobra.Command, args []string) error {
		timeframe, _ := cmd.Flags().GetString("interval")
		specs, _ := cmd.Flags().GetStringArray("indicator")
		codes := upperCodes(args)

		// 조건(@trigger)이 붙은 항목은 indicator_signal, 나머지는 indicator 로 나눠 한 연결에서 함께 구독
		var values, signals []ws.Indicator
		for _, spec := range specs {
			ind, err := parseIndicatorSpec(spec)
			if err != nil {
				return err
			}
			if ind.Trigger != "" {
				signals = append(signals, ind)
			} else {
				values = append(values, ind)
			}
		}
		var subs []ws.SubscriptionType
		if len(values) > 0 {
			subs = append(subs, ws.SubscriptionType{Type: "indicator", Codes: codes, Timeframe: timeframe, Indicators: values})
		}
		if len(signals) > 0 {
			subs = append(subs, ws.SubscriptionType{Type: "indicator_signal", Codes: codes, Timeframe: timeframe, Indicators: signals})
		}
		if err := validateMarkets(cmd.Context(), subs); err != nil {
			return err
		}
		return runAuthStream(cmd, ws.InfoURL, subs, formatIndicator, nil)
	},
}

func init() {
	watchAnnouncementCmd.Flags().StringSliceP("category", "c", nil, i18n.T(i18n.FlagWatchCategoryUsage))
	watchAnnouncementCmd.Flags().Bool("body", false, i18n.T(i18n.FlagWatchBodyUsage))

	watchIndicatorCmd.Flags().StringP("interval", "i", "5m", i18n.T(i18n.FlagWatchTimeframeUsage))
	watchIndicatorCmd.Flags().StringArrayP("indicator", "I", nil, i18n.T(i18n.FlagWatchIndicatorUsage))
	_ = watchIndicatorCmd.MarkFlagRequired("indicator")

	watchCmd.AddCommand(watchAnnouncementCmd)
	watchCmd.AddCommand(watchIndicatorCmd)
}

// parseIndicatorSpec parses "type[:k=v,...][@trigger[:k=v,...]]".
// 지원 값 검증은 서버에 맡긴다 (지표·파라미터 조합이 문서 기준으로 바뀔 수 있음).
func parseIndicatorSpec(spec string) (ws.Indicator, error) {
	bad := func() (ws.Indicator, error) {
		return ws.Indicator{}, fmt.Errorf("%s", i18n.Tf(i18n.ErrIndicatorSpec, spec))
	}
	valuePart, signalPart, hasSignal := strings.Cut(spec, "@")

	name, params, ok := parseNameParams(valuePart)
	if !ok {
		return bad()
	}
	ind := ws.Indicator{Type: name, Params: params}
	if hasSignal {
		trigger, eventParams, ok := parseNameParams(signalPart)
		if !ok {
			return bad()
		}
		ind.Trigger = trigger
		if len(eventParams) > 0 {
			ind.EventParams = eventParams
		}
	}
	return ind, nil
}

// parseNameParams parses "name[:k=v,...]". Numeric values become JSON numbers
// (서버는 숫자 파라미터를 문자열로 받지 않는다).
func parseNameParams(s string) (string, map[string]interface{}, bool) {
	name, kvs, _ := strings.Cut(s, ":")
	name = strings.TrimSpace(name)
	params := map[string]interface{}{}
	if name == "" {
		return "", nil, false
	}
	if kvs == "" {
		return name, params, true
	}
	for _, kv := range strings.Split(kvs, ",") {
		k, v, ok := strings.Cut(kv, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || k == "" || v == "" {
			return "", nil, false
		}
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			params[k] = n
		} else if f, err := strconv.ParseFloat(v, 64); err == nil {
			params[k] = f
		} else {
			params[k] = v
		}
	}
	return name, params, true
}

// formatAnnouncement renders one announcement line. wantBody: --body 로 본문을 요청했는지.
func formatAnnouncement(data []byte, wantBody bool) string {
	var a ws.AnnouncementStream
	if err := json.Unmarshal(data, &a); err != nil {
		return ""
	}
	// 게시 시각(listed_at, 갱신 시 함께 갱신됨)을 표시. 파싱 실패 시 원문 그대로.
	listed := a.ListedAt
	if t, err := time.Parse(time.RFC3339, a.ListedAt); err == nil {
		listed = t.In(types.KSTLoc).Format("01-02 15:04")
	}
	line := fmt.Sprintf("[%s] %-7s  %-13s  %s  %s", listed, a.EventType, a.Category, a.Title, a.URL)
	switch {
	case a.Body != "":
		line += "\n" + a.Body
	case wantBody:
		// 본문 용량이 크면 서버가 body 를 null 로 보낸다 (websocket-announcement 문서)
		line += "\n" + i18n.T(i18n.MsgWatchBodyOmitted)
	}
	return line
}

func formatIndicator(data []byte) string {
	var s ws.IndicatorStream
	if err := json.Unmarshal(data, &s); err != nil {
		return ""
	}
	name := s.Indicator
	if p := joinParams(s.Params); p != "" {
		name += "(" + p + ")"
	}
	keys := make([]string, 0, len(s.Value))
	for k := range s.Value {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	vals := make([]string, 0, len(keys))
	for _, k := range keys {
		vals = append(vals, fmt.Sprintf("%s: %s", k, strconv.FormatFloat(s.Value[k], 'f', -1, 64)))
	}
	line := fmt.Sprintf("%-12s  %-4s  %s  %s", s.Code, s.Timeframe, name, strings.Join(vals, "  "))
	if s.Trigger != "" {
		line += "  ⚑ " + s.Trigger
		if p := joinParams(s.EventParams); p != "" {
			line += "(" + p + ")"
		}
	}
	// 기준 캔들 시작 시각(UTC) → KST 표시
	if t, err := time.Parse("2006-01-02T15:04:05", s.CandleDateTimeUTC); err == nil {
		line += "  " + t.In(types.KSTLoc).Format("01-02 15:04")
	}
	return line
}

// joinParams renders a params object as "k=v,k=v" in stable key order.
func joinParams(m map[string]interface{}) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, m[k]))
	}
	return strings.Join(parts, ",")
}
