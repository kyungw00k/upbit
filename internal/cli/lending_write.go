package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kyungw00k/upbit/api/lending"
	"github.com/kyungw00k/upbit/internal/i18n"
)

// --- lending borrow ---

var lendingBorrowCmd = &cobra.Command{
	Use:   "borrow <currency|uuid>",
	Short: i18n.T(i18n.MsgLendingBorrowShort),
	Long:  i18n.T(i18n.MsgLendingBorrowLong),
	Args:  RequireArgs(1, i18n.T(i18n.ErrLendingCurrencyArg)),
	Example: `  upbit lending borrow BTC --amount 0.01 -C KRW:1500000 --test       # 예상 LTV만 확인
  upbit lending borrow BTC --amount 0.01 -C KRW:1500000 -C ETH:0.2   # 신규 신청
  upbit lending borrow BTC --amount 0.005                            # 진행 중인 BTC 건에 추가 신청`,
	RunE: func(cmd *cobra.Command, args []string) error {
		lc, err := newLendingClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		target := args[0]
		amount, _ := cmd.Flags().GetString("amount")
		collateralFlags, _ := cmd.Flags().GetStringSlice("collateral")
		test, _ := cmd.Flags().GetBool("test")
		if amount == "" {
			return fmt.Errorf("%s", i18n.T(i18n.ErrLendingAmount))
		}
		identifier := requestIdentifier(cmd)

		// 담보(-C)가 있으면 신규 신청, 없으면 진행 중인 건에 추가 신청
		if len(collateralFlags) > 0 {
			if looksLikeUUID(target) {
				return fmt.Errorf("%s", i18n.T(i18n.ErrLendingNewNeedsCur))
			}
			collaterals, err := parseCollaterals(collateralFlags)
			if err != nil {
				return err
			}
			req := &lending.BorrowRequest{
				BorrowCurrency: strings.ToUpper(target),
				BorrowAmount:   amount,
				Collaterals:    collaterals,
				Identifier:     identifier,
			}
			// 신청 테스트로 조건 검증 + 예상 LTV 확인 (identifier 는 사용 처리되지 않아 실제 신청에 재사용 가능)
			tested, err := lc.Test(ctx, req)
			if err != nil {
				return err
			}
			if test {
				return printRequest(tested)
			}
			ok, err := confirmLending(i18n.Tf(i18n.MsgLendingConfirmNew,
				amount, req.BorrowCurrency, joinCollaterals(collaterals), tested.EstimatedLTV, identifier))
			if err != nil || !ok {
				return err
			}
			res, err := lc.Borrow(ctx, req)
			return finishWrite(cmd, lc, identifier, res, err)
		}

		if test {
			return fmt.Errorf("%s", i18n.T(i18n.ErrLendingTestMore))
		}
		id, err := findOngoing(ctx, lc, target)
		if err != nil {
			return err
		}
		if id == "" {
			return fmt.Errorf("%s", i18n.Tf(i18n.ErrLendingNoneBorrow, strings.ToUpper(target)))
		}
		l, err := lc.GetLending(ctx, id)
		if err != nil {
			return err
		}
		ok, err := confirmLending(i18n.Tf(i18n.MsgLendingConfirmMore,
			l.BorrowedCurrency, l.UUID, l.BorrowedAmount, l.BorrowedCurrency, amount,
			dash(l.CurrentLTV), l.LiquidationLTV, l.ExpireAt))
		if err != nil || !ok {
			return err
		}
		res, err := lc.BorrowMore(ctx, &lending.BorrowMoreRequest{UUID: l.UUID, BorrowAmount: amount, Identifier: identifier})
		return finishWrite(cmd, lc, identifier, res, err)
	},
}

// --- lending repay ---

var lendingRepayCmd = &cobra.Command{
	Use:   "repay [currency|uuid]",
	Short: i18n.T(i18n.MsgLendingRepayShort),
	Long:  i18n.T(i18n.MsgLendingRepayShort) + "\n\n" + i18n.T(i18n.MsgLendingTargetHelp),
	Args:  cobra.MaximumNArgs(1),
	Example: `  upbit lending repay --amount 0.004        # 일부 상환 (진행 중인 건이 하나일 때)
  upbit lending repay BTC --full            # BTC 건 전체 상환
  upbit lending repay BTC --with-collateral # 담보를 처분해 전액 상환`,
	RunE: func(cmd *cobra.Command, args []string) error {
		amount, _ := cmd.Flags().GetString("amount")
		full, _ := cmd.Flags().GetBool("full")
		withCollateral, _ := cmd.Flags().GetBool("with-collateral")
		modes := 0
		for _, set := range []bool{amount != "", full, withCollateral} {
			if set {
				modes++
			}
		}
		if modes != 1 {
			return fmt.Errorf("%s", i18n.T(i18n.ErrLendingRepayMode))
		}

		lc, err := newLendingClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		l, err := resolveLending(ctx, lc, optionalTarget(args))
		if err != nil {
			return err
		}
		identifier := requestIdentifier(cmd)

		if withCollateral {
			ok, err := confirmLending(i18n.Tf(i18n.MsgLendingConfirmWCol,
				l.BorrowedCurrency, l.UUID, l.BorrowedAmount, l.BorrowedCurrency,
				joinCollaterals(l.Collaterals), l.CollateralRepaymentFeeRate))
			if err != nil || !ok {
				return err
			}
			res, err := lc.RepayWithCollateral(ctx, &lending.RepayWithCollateralRequest{UUID: l.UUID, Identifier: identifier})
			return finishWrite(cmd, lc, identifier, res, err)
		}

		req := &lending.RepayRequest{UUID: l.UUID, Identifier: identifier}
		var msg string
		if full {
			req.RepaymentMode = "full"
			msg = i18n.Tf(i18n.MsgLendingConfirmFull, l.BorrowedCurrency, l.UUID, l.BorrowedAmount, l.BorrowedCurrency)
		} else {
			req.RepaymentAmount = amount
			msg = i18n.Tf(i18n.MsgLendingConfirmRepay, l.BorrowedCurrency, l.UUID,
				amount, l.BorrowedCurrency, l.BorrowedAmount, dash(l.CurrentLTV), l.LiquidationLTV)
		}
		ok, err := confirmLending(msg)
		if err != nil || !ok {
			return err
		}
		res, err := lc.Repay(ctx, req)
		return finishWrite(cmd, lc, identifier, res, err)
	},
}

// --- lending add-collateral ---

var lendingAddCollateralCmd = &cobra.Command{
	Use:   "add-collateral [currency|uuid]",
	Short: i18n.T(i18n.MsgLendingAddColShort),
	Long:  i18n.T(i18n.MsgLendingAddColShort) + "\n\n" + i18n.T(i18n.MsgLendingTargetHelp),
	Args:  cobra.MaximumNArgs(1),
	Example: `  upbit lending add-collateral -C KRW:500000
  upbit lending add-collateral BTC -C KRW:500000 -C ETH:0.1`,
	RunE: func(cmd *cobra.Command, args []string) error {
		collateralFlags, _ := cmd.Flags().GetStringSlice("collateral")
		collaterals, err := parseCollaterals(collateralFlags)
		if err != nil {
			return err
		}
		lc, err := newLendingClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		l, err := resolveLending(ctx, lc, optionalTarget(args))
		if err != nil {
			return err
		}
		identifier := requestIdentifier(cmd)
		ok, err := confirmLending(i18n.Tf(i18n.MsgLendingConfirmAdd,
			l.BorrowedCurrency, l.UUID, joinCollaterals(collaterals), dash(l.CurrentLTV), l.LiquidationLTV))
		if err != nil || !ok {
			return err
		}
		res, err := lc.AddCollateral(ctx, &lending.AddCollateralRequest{UUID: l.UUID, Collaterals: collaterals, Identifier: identifier})
		return finishWrite(cmd, lc, identifier, res, err)
	},
}

func init() {
	f := lendingBorrowCmd.Flags()
	f.StringP("amount", "a", "", i18n.T(i18n.FlagLendingAmount))
	f.StringSliceP("collateral", "C", nil, i18n.T(i18n.FlagLendingCollateral))
	f.Bool("test", false, i18n.T(i18n.FlagLendingTest))
	addWriteFlags(lendingBorrowCmd)

	f = lendingRepayCmd.Flags()
	f.StringP("amount", "a", "", i18n.T(i18n.FlagLendingAmount))
	f.Bool("full", false, i18n.T(i18n.FlagLendingFull))
	f.Bool("with-collateral", false, i18n.T(i18n.FlagLendingWithCol))
	addWriteFlags(lendingRepayCmd)

	lendingAddCollateralCmd.Flags().StringSliceP("collateral", "C", nil, i18n.T(i18n.FlagLendingCollateral))
	_ = lendingAddCollateralCmd.MarkFlagRequired("collateral")
	addWriteFlags(lendingAddCollateralCmd)

	lendingCmd.AddCommand(lendingBorrowCmd, lendingRepayCmd, lendingAddCollateralCmd)
}
