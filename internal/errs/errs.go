package errs

import (
	"errors"
	"fmt"
)

const (
	errorColor = 31
)

var (
	ErrInvalidLineNumber        = errors.New("Invalid line number.")
	ErrGivenNumberIsOutOfBounds = errors.New("Given line number is bigger than total entries.")
	ErrInvalidPath              = errors.New("Invalid path.")
)

func Format(err error) string {
	return fmt.Sprintf("\033[%dmERROR!\033[0m %s\n", errorColor, err.Error())
}
