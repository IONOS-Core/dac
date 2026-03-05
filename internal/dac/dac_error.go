package dac

import "errors"

var (
	ErrInputNotFound  = errors.New("input not found")
	ErrOutputNotFound = errors.New("output not found")
)
