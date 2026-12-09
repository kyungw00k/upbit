package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"

	"github.com/kyungw00k/upbit/api"
	"github.com/kyungw00k/upbit/api/lending"
	"github.com/kyungw00k/upbit/internal/i18n"
	"github.com/kyungw00k/upbit/internal/output"
	"github.com/kyungw00k/upbit/types"
)

var lendingCmd = &cobra.Command{
	Use:     "lending",
	Short:   i18n.T(i18n.MsgLendingShort),
	GroupID: "trading",
	Example: `  upbit lending chance
  upbit lending borrow BTC --amount 0.01 -C KRW:1500000 --test
  upbit lending list
  upbit lending show
  upbit lending repay --full`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(lendingCmd)
}

// lendingPollInterval / lendingPollTimeout: 요청 상태 폴링 (default 그룹, 30/s).
const (
	lendingPollInterval = time.Second
	lendingPollTimeout  = 60 * time.Second
)

func newLendingClient() (*lending.LendingClient, error) {
	client, err := GetClientE(true)
	if err != nil {
		return nil, err
	}
	return lending.NewLendingClient(client), nil
}

// looksLikeUUID distinguishes a position uuid from a currency code (BTC).
func looksLikeUUID(s string) bool {
	return len(s) == 36 && strings.Count(s, "-") == 4
}

// parseCollaterals parses "CURRENCY:AMOUNT" items.
func parseCollaterals(items []string) ([]types.LendingCollateral, error) {
	out := make([]types.LendingCollateral, 0, len(items))
	for _, item := range items {
		cur, amt, ok := strings.Cut(item, ":")
		cur, amt = strings.ToUpper(strings.TrimSpace(cur)), strings.TrimSpace(amt)
		if !ok || cur == "" || amt == "" {
			return nil, fmt.Errorf("%s", i18n.Tf(i18n.ErrLendingCollateral, item))
		}
		out = append(out, types.LendingCollateral{Currency: cur, Amount: amt})
	}
	return out, nil
}

func joinCollaterals(cs []types.LendingCollateral) string {
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, c.Amount+" "+c.Currency)
	}
	return strings.Join(parts, ", ")
}

// findOngoing resolves a target ("" | currency | uuid) to a position uuid.
// Returns "" (no error) when a currency/empty target matches no ongoing position.
func findOngoing(ctx context.Context, lc *lending.LendingClient, target string) (string, error) {
	if looksLikeUUID(target) {
		return target, nil
	}
	list, err := lc.ListOngoing(ctx, lending.ListParams{BorrowedCurrency: strings.ToUpper(target), Limit: 100})
	if err != nil {
		return "", err
	}
	switch len(list.Lendings) {
	case 0:
		return "", nil
	case 1:
		return list.Lendings[0].UUID, nil
	}
	// 여러 건이면 자동으로 고르지 않는다 (--force 여도)
	var b strings.Builder
	for _, l := range list.Lendings {
		fmt.Fprintf(&b, "  %s  %s %s  %s\n", l.UUID, l.BorrowedAmount, l.BorrowedCurrency, l.State)
	}
	return "", fmt.Errorf("%s", i18n.Tf(i18n.ErrLendingMultiple, len(list.Lendings), b.String()))
}

// resolveLending resolves a target to the full position (current LTV, fees).
func resolveLending(ctx context.Context, lc *lending.LendingClient, target string) (*types.Lending, error) {
	id, err := findOngoing(ctx, lc, target)
	if err != nil {
		return nil, err
	}
	if id == "" {
		suffix := ""
		if target != "" {
			suffix = " (" + strings.ToUpper(target) + ")"
		}
		return nil, fmt.Errorf("%s", i18n.Tf(i18n.ErrLendingNone, suffix))
	}
	return lc.GetLending(ctx, id)
}

func optionalTarget(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

type kvRow struct{ label, value string }

// printKV prints label/value rows aligned by display width; empty values are skipped.
func printKV(rows []kvRow) {
	width := 0
	for _, r := range rows {
		if w := runewidth.StringWidth(r.label); r.value != "" && w > width {
			width = w
		}
	}
	for _, r := range rows {
		if r.value == "" {
			continue
		}
		fmt.Fprintf(os.Stdout, "%s%s  %s\n", r.label, strings.Repeat(" ", width-runewidth.StringWidth(r.label)), r.value)
	}
}

func amountOf(a *types.LendingAmount) string {
	if a == nil {
		return ""
	}
	return a.Amount + " " + a.Currency
}

func lendingRows(l *types.Lending) []kvRow {
	state := l.State
	if l.ClosureType != "" {
		state += " (" + l.ClosureType
		if l.LiquidationReason != "" {
			state += ": " + l.LiquidationReason
		}
		state += ")"
	}
	collaterals := make([]string, 0, len(l.Collaterals))
	for _, c := range l.Collaterals {
		collaterals = append(collaterals, fmt.Sprintf("%s %s (factor %s)", c.Amount, c.Currency, c.Factor))
	}
	rates := ""
	if l.BorrowingFeeRate != "" {
		rates = fmt.Sprintf("borrowing %s/day, liquidation %s, collateral repayment %s",
			l.BorrowingFeeRate, l.LiquidationFeeRate, l.CollateralRepaymentFeeRate)
	}
	unpaid := ""
	if l.UnpaidAmount != "" {
		unpaid = l.UnpaidAmount + " " + l.BorrowedCurrency
	}
	return []kvRow{
		{"UUID", l.UUID},
		{i18n.T(i18n.LblLendingNumber), l.LendingNumber},
		{i18n.T(i18n.LblLendingState), state},
		{i18n.T(i18n.LblLendingBorrowed), l.BorrowedAmount + " " + l.BorrowedCurrency},
		{i18n.T(i18n.LblLendingLTV), fmt.Sprintf("%s (liquidation %s)", dash(l.CurrentLTV), l.LiquidationLTV)},
		{i18n.T(i18n.LblLendingCollaterals), strings.Join(collaterals, ", ")},
		{i18n.T(i18n.LblLendingFeeEst), amountOf(l.EstimatedFee)},
		{i18n.T(i18n.LblLendingFeeFinal), amountOf(l.FinalFee)},
		{i18n.T(i18n.LblLendingFeeRates), rates},
		{i18n.T(i18n.LblLendingUnpaid), unpaid},
		{i18n.T(i18n.LblLendingCreated), l.CreatedAt},
		{i18n.T(i18n.LblLendingExpire), l.ExpireAt},
		{i18n.T(i18n.LblLendingClosed), l.ClosedAt},
	}
}

func requestRows(r *types.LendingRequest) []kvRow {
	failure := ""
	if r.Failure != nil {
		failure = fmt.Sprintf("[%s] %s", r.Failure.Name, r.Failure.Message)
	}
	position := r.LendingUUID
	if r.LendingState != "" {
		position += " (" + r.LendingState + ")"
	}
	return []kvRow{
		{i18n.T(i18n.LblLendingRequest), r.RequestUUID},
		{"identifier", r.Identifier},
		{i18n.T(i18n.LblLendingAction), r.Action},
		{i18n.T(i18n.LblLendingState), r.State},
		{i18n.T(i18n.LblLendingEstLTV), r.EstimatedLTV},
		{i18n.T(i18n.LblLendingFailure), failure},
		{i18n.T(i18n.LblLendingPosition), position},
		{i18n.T(i18n.LblLendingCreated), r.CreatedAt},
	}
}

func printRequest(r *types.LendingRequest) error {
	if !isTableOutput() {
		return GetFormatter().Format(r)
	}
	printKV(requestRows(r))
	return nil
}

// confirmLending asks [y/N]; returns false (after printing the abort notice) when declined.
func confirmLending(msg string) (bool, error) {
	ok, err := output.ConfirmDefaultNo(msg, GetForce())
	if err != nil {
		return false, err
	}
	if !ok {
		fmt.Fprintln(os.Stderr, i18n.T(i18n.MsgLendingAborted))
	}
	return ok, nil
}

// requestIdentifier returns --id or a generated one, so an unanswered request
// can always be looked up instead of being resent (which could duplicate it).
func requestIdentifier(cmd *cobra.Command) string {
	if id, _ := cmd.Flags().GetString("id"); id != "" {
		return id
	}
	return uuid.New().String()
}

// finishWrite handles the result of an asynchronous write request:
// waits for done/failed (unless --no-wait) and prints the outcome.
func finishWrite(cmd *cobra.Command, lc *lending.LendingClient, identifier string, req *types.LendingRequest, submitErr error) error {
	ctx := cmd.Context()
	if submitErr != nil {
		// 4xx 는 접수 자체가 거절된 것. 그 외(네트워크, 5xx)는 접수 여부를 알 수 없다.
		if apiErr, ok := api.AsAPIError(submitErr); !ok || apiErr.StatusCode >= 500 {
			fmt.Fprint(os.Stderr, i18n.Tf(i18n.MsgLendingUncertain, identifier))
		}
		return submitErr
	}

	if noWait, _ := cmd.Flags().GetBool("no-wait"); !noWait {
		deadline := time.Now().Add(lendingPollTimeout)
		for req.State == "processing" && time.Now().Before(deadline) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(lendingPollInterval):
			}
			latest, err := lc.GetRequest(ctx, req.RequestUUID, "")
			if err != nil {
				fmt.Fprint(os.Stderr, i18n.Tf(i18n.MsgLendingProcessing, req.RequestUUID))
				return err
			}
			req = latest
		}
	}

	switch req.State {
	case "failed":
		name, message := "", ""
		if req.Failure != nil {
			name, message = req.Failure.Name, req.Failure.Message
		}
		return fmt.Errorf("%s", i18n.Tf(i18n.ErrLendingFailed, name, message))
	case "done":
		if !isTableOutput() {
			return GetFormatter().Format(req)
		}
		fmt.Fprint(os.Stdout, i18n.Tf(i18n.MsgLendingDone, req.Action))
		// 확정 수량·LTV 를 보여 주기 위해 건 상세를 조회 (실패해도 요청 자체는 완료)
		if l, err := lc.GetLending(ctx, req.LendingUUID); err == nil {
			printKV(lendingRows(l))
			return nil
		}
		printKV(requestRows(req))
		return nil
	default: // processing: --no-wait 또는 대기 시간 초과
		fmt.Fprint(os.Stderr, i18n.Tf(i18n.MsgLendingProcessing, req.RequestUUID))
		return printRequest(req)
	}
}

func addWriteFlags(cmd *cobra.Command) {
	cmd.Flags().String("id", "", i18n.T(i18n.FlagLendingID))
	cmd.Flags().Bool("no-wait", false, i18n.T(i18n.FlagLendingNoWait))
	AddForceFlag(cmd)
}
