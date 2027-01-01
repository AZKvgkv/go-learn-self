package mathutil

import (
	"errors"
	"fmt"
)

var ErrDivideByZero = errors.New("cannot divide by zero")

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divide %v by %v: %w", a, b, ErrDivideByZero)
	}
	return a / b, nil
}
