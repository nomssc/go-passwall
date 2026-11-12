package gopasswall

import "errors"

var (
	ErrForbidID = errors.New("passwall: forbid id")
)

var (
	ErrFailedProviding  = errors.New("passwall: failed providing")
	ErrFailedConverting = errors.New("passwall: failed converting")
)

var (
	ErrInvalidConnection = errors.New("uci: passing invalid connection produced a panic")
)
