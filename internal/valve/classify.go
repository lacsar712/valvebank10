package valve

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("valvebank retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	// 须把原始 err 一并串入错误链，否则只留 sentinel 而吞掉根因，
	// 下游 errors.Is 能命中 ErrRetryable 但取不到具体出站错误。
	return fmt.Errorf("%s: %w: %w", op, ErrRetryable, err)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
