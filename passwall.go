//                                               ____
//   ___ ____  _______  ___ ____ ____    _____ _/ / /
//  / _ `/ _ \/___/ _ \/ _ `(_-<(_-< |/|/ / _ `/ / /
//  \_, /\___/   / .__/\_,_/___/___/__,__/\_,_/_/_/
// /___/        /_/
//

package gopasswall

import (
	"context"
	"errors"
	gouci "fastswitch/internal/pkg/go-uci"
	"fmt"
)

const name = "passwall2"

var (
	ErrFaultyUCI = errors.New("quering uci resulted in failure")
)

type Resolver interface {
	Credentials() []string
}

type querier interface {
	QueryContext(ctx context.Context, command string, arguments []string) (string, error)
}

type fetcher interface {
	ShowContext(ctx context.Context, path []string) ([][]gouci.Option, error)
	GetContext(ctx context.Context, path []string) (string, error)
}

type pusher interface {
	CommitContext(ctx context.Context, path []string) error
	SetContext(ctx context.Context, path []string, value string) error
	RevertContext(ctx context.Context, path []string) error
}

type test struct {
	handler  string
	strategy string
	rate     int
}

type Passwall struct {
	conn Resolver
	run  querier

	options fetcher
	changes pusher

	t *test
}

func New(conn Resolver) *Passwall {
	uci := gouci.New(conn)

	return &Passwall{
		conn: conn,
		run:  &run{},

		options: uci,
		changes: uci,

		t: &test{
			handler:  fmt.Sprintf("/usr/share/%s/test.sh", name),
			strategy: "url_test_node",
			rate:     5,
		},
	}
}

func (p *Passwall) NodesContext(ctx context.Context) ([]Node, error) {
	sections, err := p.options.ShowContext(ctx, []string{name})
	if err != nil {
		return nil, fmt.Errorf("%s: %w. %w", name, ErrFaultyUCI, err)
	}

	nodes := p.toNodes(sections)

	return nodes, nil
}

func (p *Passwall) toNodes(sections [][]gouci.Option) []Node {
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
