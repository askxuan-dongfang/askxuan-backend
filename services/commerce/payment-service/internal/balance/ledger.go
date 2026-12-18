// Package balance validates integer-cent order prices.
package balance

import (
	"github.com/askxuan/common"

	"math"
	"strconv"
	"strings"
)

var ErrConflict = common.NewBizError(40902, "订单状态或金额已变化，请刷新后重试")
var ErrUnavailable = common.NewBizError(40903, "该支付渠道暂未开通")

const MaxCents int64 = 100000000 // bounded arithmetic; single payment <= RMB 1m

// Cents rejects fractional cents instead of silently changing the authorized price.
func Cents(yuan float64) (int64, error) {
	if math.IsNaN(yuan) || math.IsInf(yuan, 0) || yuan <= 0 || yuan > float64(MaxCents)/100 {
		return 0, common.ErrParam
	}
	x := math.Round(yuan * 100)
	if math.Abs(yuan*100-x) > 0.000001 {
		return 0, common.ErrParam
	}
	return int64(x), nil
}
func ParseCents(s string) (int64, error) {
	parts := strings.Split(s, ".")
	if len(parts) > 2 || len(parts[0]) == 0 {
		return 0, common.ErrParam
	}
	for _, c := range s {
		if c != '.' && (c < '0' || c > '9') {
			return 0, common.ErrParam
		}
	}
	fraction := "00"
	if len(parts) == 2 {
		if len(parts[1]) < 1 || len(parts[1]) > 2 {
			return 0, common.ErrParam
		}
		fraction = (parts[1] + "0")[:2]
	}
	whole, e := strconv.ParseInt(parts[0], 10, 64)
	if e != nil || whole > MaxCents/100 {
		return 0, common.ErrParam
	}
	f, _ := strconv.ParseInt(fraction, 10, 64)
	n := whole*100 + f
	if n <= 0 || n > MaxCents {
		return 0, common.ErrParam
	}
	return n, nil
}
