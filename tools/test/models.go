package test

import (
	"time"
)

// StatusOK and StatusFailure report whether measuring a single node succeeded
// or failed.
const (
	// StatusOK reports that the node answered successfully.
	StatusOK int = iota
	// StatusFailure reports that the node could not be measured.
	StatusFailure
)

// State is the result of measuring a single node.
type State struct {
	proxy string

	status int
	error  error

	delay time.Duration
	code  int
}

// Proxy returns the ID of the node that was measured.
func (s State) Proxy() string {
	return s.proxy
}

// Status returns StatusOK or StatusFailure.
func (s State) Status() int {
	return s.status
}

// Error describes why the measurement failed, or nil on success.
func (s State) Error() error {

	return s.error
}

// Delay returns the measured latency.
func (s State) Delay() time.Duration {
	return s.delay
}

// Code returns the HTTP status code reported by the test script.
func (s State) Code() int {
	return s.code
}
