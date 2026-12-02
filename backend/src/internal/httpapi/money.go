package httpapi

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// parseRupees converts a positive decimal JSON number to paise without rounding.
func parseRupees(amount json.RawMessage) (int64, bool) {
	whole, fraction, _ := strings.Cut(string(amount), ".")
	if len(fraction) > 2 {
		return 0, false
	}
	digits := whole + fraction + strings.Repeat("0", 2-len(fraction))
	paise, err := strconv.ParseInt(digits, 10, 64)
	return paise, err == nil && paise > 0
}

// balanceInRupees formats a nonnegative balance stored in paise.
func balanceInRupees(paise int64) json.Number {
	return json.Number(fmt.Sprintf("%d.%02d", paise/100, paise%100))
}
