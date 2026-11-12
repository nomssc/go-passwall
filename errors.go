package gopasswall

import "errors"

var (
	ErrFailedProviding  = errors.New("passwall: failed providing")
	ErrFailedConverting = errors.New("passwall: failed converting")
)
