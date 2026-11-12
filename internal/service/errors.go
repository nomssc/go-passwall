package service

import "errors"

var (
	ErrForbidID = errors.New("service: forbid id")
)

var (
	ErrFailedAccessing = errors.New("service: failed accessing")
	ErrFailedManaging  = errors.New("service: failed managing")
)
