package output

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/kyungw00k/upbit/internal/i18n"
)

// Confirm 사용자에게 확인 프롬프트를 표시하고 결과를 반환
//
// force=true: 즉시 true 반환
// non-tty:   즉시 false 반환 + stderr에 "--force 필요" 메시지
// tty:       stdin에서 Y/n 입력 대기 (빈 입력은 Yes)
func Confirm(message string, force bool) (bool, error) {
	return confirm(message, force, true)
}

// ConfirmDefaultNo 는 Confirm 과 같지만 빈 입력을 No 로 처리한다 ([y/N]).
// 되돌리기 어려운 동작(코인빌리기 신청·상환 등)에 사용.
func ConfirmDefaultNo(message string, force bool) (bool, error) {
	return confirm(message, force, false)
}

func confirm(message string, force, defaultYes bool) (bool, error) {
	if force {
		return true, nil
	}

	if !IsTTY() {
		fmt.Fprintln(os.Stderr, i18n.T(i18n.MsgConfirmNonTTY))
		return false, nil
	}

	hint := "[y/N]"
	if defaultYes {
		hint = "[Y/n]"
	}
	fmt.Fprintf(os.Stderr, "%s %s: ", message, hint)

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return false, fmt.Errorf("%s: %w", i18n.T(i18n.ErrInputRead), err)
	}

	switch strings.TrimSpace(strings.ToLower(input)) {
	case "y", "yes":
		return true, nil
	case "":
		return defaultYes, nil
	default:
		return false, nil
	}
}
