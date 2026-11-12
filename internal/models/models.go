package models

import (
	"passwallswitch/internal/pkg/go-openwrt/uci"
)

type Node struct {
	c *uci.Component
}

func (n *Node) SetComponent(c *uci.Component) error {
	n.c = c

	return nil
}

func (n *Node) ID() string {
	return n.c.Name()
}
