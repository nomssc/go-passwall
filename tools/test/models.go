package test

import (
	"time"
)

const (
	StatusOK int = iota
	StatusFailure
)

type State struct {
	proxy string

	status int
	error  error

	delay time.Duration
	code  int
}

func (s State) Proxy() string {
	return s.proxy
}

func (s State) Status() int {
	return s.status
}

func (s State) Error() error {

	return s.error
}

func (s State) Delay() time.Duration {
	return s.delay
}

func (s State) Code() int {
	return s.code
}
