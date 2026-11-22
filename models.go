package gopasswall

import (
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"github.com/nomssc/go-passwall/tools/test"
	"time"
)

type Node struct {
	data    uci.Section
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
	data uci.Section
}

func (s Subscription) Name() string {
	return s.data.Name()
}
