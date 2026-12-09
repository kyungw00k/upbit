package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kyungw00k/upbit/api/lending"
	"github.com/kyungw00k/upbit/internal/i18n"
	"github.com/kyungw00k/upbit/internal/output"
	"github.com/kyungw00k/upbit/types"
)

// --- lending chance ---

var lendingChanceCmd = &cobra.Command{
	Use:     "chance",
	Short:   i18n.T(i18n.MsgLendingChanceShort),
	Args:    cobra.NoArgs,
	Example: `  upbit lending chance`,
	RunE: func(cmd *cobra.Command, args []string) error {
		lc, err := newLendingClient()
		if err != nil {
			return err
		}
		chance, err := lc.GetChance(cmd.Context())
		if err != nil {
			return err
		}
		if !isTableOutput() {
			return GetFormatter().Format(chance)
		}

		a := chance.AccountLimits
		fmt.Println("[" + i18n.T(i18n.LblLendingLimits) + "]")
		printKV([]kvRow{
			{i18n.T(i18n.LblLendingRemaining), fmt.Sprintf("%s / %s KRW", a.RemainingLendingFiat, a.MaxLendingFiat)},
			{i18n.T(i18n.LblLendingCount), fmt.Sprintf("%d / %d", a.OngoingLendingCount, a.MaxLendingCount)},
			{i18n.T(i18n.LblLendingMaxCol), a.MaxCollateralFiat + " KRW"},
			{i18n.T(i18n.LblLendingUsedCol), joinAmounts(a.UsedCollaterals)},
			{i18n.T(i18n.LblLendingMaxColCount), fmt.Sprintf("%d", chance.MaxCollateralCount)},
		})

		fmt.Println("\n[" + i18n.T(i18n.LblLendingAssets) + "]")
		if err := output.NewTableFormatterWithColumns([]output.TableColumn{
			{Header: i18n.T(i18n.HdrCurrency), Key: "currency"},
			{Header: "borrow", Key: "borrow_enabled"},
			{Header: "more", Key: "borrow_more_enabled"},
			{Header: "LTV min", Key: "min_ltv"},
			{Header: "LTV max", Key: "max_ltv"},
			{Header: "liquidation", Key: "liquidation_ltv"},
			{Header: "fee/day", Key: "borrowing_fee_rate"},
			{Header: "min KRW", Key: "min_fiat"},
			{Header: "available", Key: "available_budget_amount"},
			{Header: "term(d)", Key: "term"},
		}).Format(chance.LendingAssets); err != nil {
			return err
		}

		fmt.Println("\n[" + i18n.T(i18n.LblLendingColAssets) + "]")
		return output.NewTableFormatterWithColumns([]output.TableColumn{
			{Header: i18n.T(i18n.HdrCurrency), Key: "currency"},
			{Header: "min KRW", Key: "min_fiat"},
			{Header: "factor", Key: "factor"},
		}).Format(chance.CollateralAssets)
	},
}

func joinAmounts(as []types.LendingAmount) string {
	parts := make([]string, 0, len(as))
	for _, a := range as {
		parts = append(parts, a.Amount+" "+a.Currency)
	}
	return strings.Join(parts, ", ")
}

// --- lending list ---

var lendingListCmd = &cobra.Command{
	Use:   "list",
	Short: i18n.T(i18n.MsgLendingListShort),
	Args:  cobra.NoArgs,
	Example: `  upbit lending list                       # 진행 중 (현재 LTV 포함)
  upbit lending list --closed              # 최근 30일 내 신청해 종료된 건
  upbit lending list --closed --currency BTC --from 2026-11-01T00:00:00+09:00`,
	RunE: func(cmd *cobra.Command, args []string) error {
		lc, err := newLendingClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		closed, _ := cmd.Flags().GetBool("closed")
		currency, _ := cmd.Flags().GetString("currency")
		count, _ := cmd.Flags().GetInt("count")
		cursor, _ := cmd.Flags().GetString("cursor")
		params := lending.ListParams{BorrowedCurrency: strings.ToUpper(currency), Limit: count, Cursor: cursor}

		var list *types.LendingList
		emptyMsg := i18n.T(i18n.MsgLendingListEmpty)
		if closed {
			params.StartTime, _ = cmd.Flags().GetString("from")
			params.EndTime, _ = cmd.Flags().GetString("to")
			emptyMsg = i18n.T(i18n.MsgLendingClosedEmpty)
			list, err = lc.ListClosed(ctx, params)
		} else {
			list, err = lc.ListOngoing(ctx, params)
		}
		if err != nil {
			return err
		}
		if !closed {
			// 진행 중 목록에는 현재 LTV·수수료가 없어 건별 상세로 채운다.
			// shortcut: 건당 GET /lending 1회 (lending 그룹 10/s 공유). 동시 이용 한도가 커지면 재검토.
			for i, l := range list.Lendings {
				if detail, err := lc.GetLending(ctx, l.UUID); err == nil {
					list.Lendings[i] = *detail
				}
			}
		}
		if list.NextCursor != "" {
			fmt.Fprint(os.Stderr, i18n.Tf(i18n.MsgLendingNextCursor, list.NextCursor))
		}
		if emptyMessage(list.Lendings, emptyMsg) {
			return nil
		}
		if !isTableOutput() {
			return GetFormatter().Format(list.Lendings)
		}

		rows := make([]map[string]interface{}, 0, len(list.Lendings))
		for _, l := range list.Lendings {
			rows = append(rows, map[string]interface{}{
				"uuid":            l.UUID,
				"borrowed":        l.BorrowedAmount + " " + l.BorrowedCurrency,
				"state":           l.State,
				"closure_type":    l.ClosureType,
				"current_ltv":     dash(l.CurrentLTV),
				"liquidation_ltv": l.LiquidationLTV,
				"collaterals":     joinCollaterals(l.Collaterals),
				"expire_at":       l.ExpireAt,
				"closed_at":       l.ClosedAt,
			})
		}
		cols := []output.TableColumn{
			{Header: "UUID", Key: "uuid"},
			{Header: i18n.T(i18n.LblLendingBorrowed), Key: "borrowed"},
			{Header: i18n.T(i18n.LblLendingState), Key: "state"},
		}
		if closed {
			cols = append(cols,
				output.TableColumn{Header: "closure", Key: "closure_type"},
				output.TableColumn{Header: i18n.T(i18n.LblLendingCollaterals), Key: "collaterals"},
				output.TableColumn{Header: i18n.T(i18n.LblLendingClosed), Key: "closed_at", Format: "datetime"})
		} else {
			cols = append(cols,
				output.TableColumn{Header: "LTV", Key: "current_ltv"},
				output.TableColumn{Header: "liquidation", Key: "liquidation_ltv"},
				output.TableColumn{Header: i18n.T(i18n.LblLendingCollaterals), Key: "collaterals"},
				output.TableColumn{Header: i18n.T(i18n.LblLendingExpire), Key: "expire_at", Format: "datetime"})
		}
		return output.NewTableFormatterWithColumns(cols).Format(rows)
	},
}

// --- lending show ---

var lendingShowCmd = &cobra.Command{
	Use:   "show [currency|uuid]",
	Short: i18n.T(i18n.MsgLendingShowShort),
	Long:  i18n.T(i18n.MsgLendingShowShort) + "\n\n" + i18n.T(i18n.MsgLendingTargetHelp),
	Args:  cobra.MaximumNArgs(1),
	Example: `  upbit lending show                       # 진행 중인 건 상세
  upbit lending show BTC --history         # BTC 건 거래 내역
  upbit lending show 9f432943-54e0-40b7-825f-b6fec8b42b79 --history --entries`,
	RunE: func(cmd *cobra.Command, args []string) error {
		lc, err := newLendingClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		history, _ := cmd.Flags().GetBool("history")
		entries, _ := cmd.Flags().GetBool("entries")
		target := optionalTarget(args)

		if !history && !entries {
			l, err := resolveLending(ctx, lc, target)
			if err != nil {
				return err
			}
			if !isTableOutput() {
				return GetFormatter().Format(l)
			}
			printKV(lendingRows(l))
			return nil
		}

		id, err := findOngoing(ctx, lc, target)
		if err != nil {
			return err
		}
		if id == "" {
			return fmt.Errorf("%s", i18n.Tf(i18n.ErrLendingNone, ""))
		}
		count, _ := cmd.Flags().GetInt("count")
		cursor, _ := cmd.Flags().GetString("cursor")
		txs, err := lc.ListTransactions(ctx, id, entries, count, cursor)
		if err != nil {
			return err
		}
		if txs.NextCursor != "" {
			fmt.Fprint(os.Stderr, i18n.Tf(i18n.MsgLendingNextCursor, txs.NextCursor))
		}
		if emptyMessage(txs.Transactions, i18n.T(i18n.MsgLendingHistEmpty)) {
			return nil
		}
		if !isTableOutput() {
			return GetFormatter().Format(txs.Transactions)
		}
		if !entries {
			return output.NewTableFormatterWithColumns([]output.TableColumn{
				{Header: "UUID", Key: "uuid"},
				{Header: "type", Key: "type"},
				{Header: i18n.T(i18n.HdrCreatedAt), Key: "created_at", Format: "datetime"},
			}).Format(txs.Transactions)
		}
		// 세부 항목: 거래별로 한 줄씩 펼친다 (처리 순서는 sequence)
		rows := []map[string]interface{}{}
		for _, tx := range txs.Transactions {
			for _, e := range tx.Entries {
				rows = append(rows, map[string]interface{}{
					"tx": tx.Type, "seq": e.Sequence, "entry": e.Type, "source": e.Source,
					"amount": e.Amount + " " + e.Currency, "fiat_value": e.FiatValue, "created_at": e.CreatedAt,
				})
			}
		}
		return output.NewTableFormatterWithColumns([]output.TableColumn{
			{Header: "tx", Key: "tx"},
			{Header: "seq", Key: "seq"},
			{Header: "entry", Key: "entry"},
			{Header: "source", Key: "source"},
			{Header: "amount", Key: "amount"},
			{Header: "KRW", Key: "fiat_value"},
			{Header: i18n.T(i18n.HdrCreatedAt), Key: "created_at", Format: "datetime"},
		}).Format(rows)
	},
}

// --- lending status ---

var lendingStatusCmd = &cobra.Command{
	Use:   "status [request_uuid]",
	Short: i18n.T(i18n.MsgLendingStatusShort),
	Args:  cobra.MaximumNArgs(1),
	Example: `  upbit lending status 1f0c2f4e-...            # 접수 응답의 request_uuid 로 조회
  upbit lending status --id borrow_btc_001     # 요청 시 지정한 identifier 로 조회`,
	RunE: func(cmd *cobra.Command, args []string) error {
		identifier, _ := cmd.Flags().GetString("id")
		requestUUID := optionalTarget(args)
		if (requestUUID == "") == (identifier == "") {
			return fmt.Errorf("%s", i18n.T(i18n.ErrLendingStatusArg))
		}
		lc, err := newLendingClient()
		if err != nil {
			return err
		}
		req, err := lc.GetRequest(cmd.Context(), requestUUID, identifier)
		if err != nil {
			return err
		}
		return printRequest(req)
	},
}

func init() {
	f := lendingListCmd.Flags()
	f.Bool("closed", false, i18n.T(i18n.FlagLendingClosed))
	f.String("currency", "", i18n.T(i18n.FlagLendingCurrency))
	f.String("from", "", i18n.T(i18n.FlagLendingFrom))
	f.String("to", "", i18n.T(i18n.FlagLendingTo))
	f.IntP("count", "c", 20, i18n.T(i18n.FlagCountUsage))
	f.String("cursor", "", i18n.T(i18n.FlagLendingCursor))

	f = lendingShowCmd.Flags()
	f.Bool("history", false, i18n.T(i18n.FlagLendingHistory))
	f.Bool("entries", false, i18n.T(i18n.FlagLendingEntries))
	f.IntP("count", "c", 20, i18n.T(i18n.FlagCountUsage))
	f.String("cursor", "", i18n.T(i18n.FlagLendingCursor))

	lendingStatusCmd.Flags().String("id", "", i18n.T(i18n.FlagLendingStatusID))

	lendingCmd.AddCommand(lendingChanceCmd, lendingListCmd, lendingShowCmd, lendingStatusCmd)
}
