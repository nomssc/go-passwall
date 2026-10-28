package gopasswall

import (
	gouci "fastswitch/internal/pkg/go-uci"
)

type Node struct {
	Options []gouci.Option
}

func (n *Node) ID() string {
	if len(n.Options) != 0 && len(n.Options[0].Values) >= 1 {
		return n.Options[0].Path[1]
	}

	return ""
}

func (n *Node) Value(option string) []string {
	for _, o := range n.Options {
		if len(o.Path) >= 3 && o.Path[2] == option {
			return o.Values
		}
	}

	return nil
}
