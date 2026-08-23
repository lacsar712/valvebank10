package valve

import "fmt"

func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil && first == nil {
			first = e
		}
	}
	if first != nil {
		// 完成标记须与支路错误对齐：任一支路失败即视为批次未完成，
		// 否则 DCS 会误以为全线开度到位。
		return false, fmt.Errorf("%s fanout incomplete: %w", "valvebank", first)
	}
	return true, nil
}
