package service

import "errors"

var (
	ErrFailedAccessingConfig = errors.New("service: failed accessing config")
)
