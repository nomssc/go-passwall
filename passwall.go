//                                               ____
//   ___ ____  _______  ___ ____ ____    _____ _/ / /
//  / _ `/ _ \/___/ _ \/ _ `(_-<(_-< |/|/ / _ `/ / /
//  \_, /\___/   / .__/\_,_/___/___/__,__/\_,_/_/_/
// /___/        /_/
//

package gopasswall

import (
	"context"
	gouci "fastswitch/internal/pkg/go-uci"
	"time"
)

type Passwall struct {
	s *skala
}

func New(proto Carrier) *Passwall {
	uci := gouci.New(proto)

	return &Passwall{
		s: &skala{
			proto: proto,
			exe:   &exe{},

			options: uci,
			changes: uci,

			test: &test{
				handler:  "/usr/share/passwall2/test.sh",
				strategy: "url_test_node",
				rate:     5,
			},

			name: "passwall2",
		},
	}
}

type Node struct {
	Options []gouci.Option
	Latency NodeLatency
}

type NodeLatency struct {
	Time      time.Duration
	Reachable bool
	Error     error
}

func (n *Node) ID() string {
	return n.Options[0].Path[1]
}

func (n *Node) Option(name string) (string, []string) {
	for _, option := range n.Options {
		if option.Path[2] == name {
			return option.Path[2], option.Values
		}
	}

	return "", nil
}

func (p *Passwall) NodesContext(ctx context.Context) ([]Node, error) {
	sections, err := p.s.AllNodesContext(ctx)
	if err != nil {
		return nil, err
	}

	nodes := p.toNodes(sections)

	if len(nodes) == 0 {
		return nil, ErrNoNodes
	}

	return nil, nil
}

func (p *Passwall) toNodes(sections [][]gouci.Option) []Node {
	var nodes []Node

	for _, section := range sections {
		if section[0].Values[0] != "nodes" {
			continue
		}

		if len(section) == 3 {
			nodes = append(nodes, Node{Options: section[1:]})
		}
	}

	return nodes
}
