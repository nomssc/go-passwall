package gopasswall

import "passwallswitch/internal/pkg/go-openwrt/uci"

type Node struct {
	data uci.Section
}

func (n Node) Name() string {
	return n.data.Name()
}

type Subscription struct {
	data uci.Section
}

func (s Subscription) Name() string {
	return s.data.Name()
}
