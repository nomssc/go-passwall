package gopasswall

import gouci "fastswitch/internal/pkg/go-uci"

type conv struct{}

func (c *conv) ToNodes(sections [][]gouci.Option) []Node {
	var nodes []Node

	if len(sections) == 0 {
		return nodes
	}

	for _, section := range sections {
		if len(section[0].Values) > 0 && section[0].Values[0] != "nodes" {
			continue
		}

		if len(section) >= 2 {
			nodes = append(nodes, Node{Options: section[1:]})
		}
	}

	return nodes
}
