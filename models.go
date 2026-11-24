package gopasswall

import (
	"github.com/nomssc/go-passwall/tools/service"
	"github.com/nomssc/go-passwall/tools/test"
	"time"
)

type Node struct {
	data    service.Entry
	latency test.Result
}

func (n Node) Name() string {
	return n.data.Name()
}

func (n Node) Latency() time.Duration {
	return n.latency.Latency()
}

func (n Node) Error() error {
	return n.latency.Error()
}

type Subscription struct {
	data service.Entry
}

func (s Subscription) Name() string {
	return s.data.Name()
}
