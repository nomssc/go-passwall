package test

import "time"

type Result struct {
	name    string
	latency time.Duration
	err     error
}

func (r Result) Name() string {
	return r.name
}

func (r Result) Latency() time.Duration {
	return r.latency
}

func (r Result) Error() error {
	return r.err
}
