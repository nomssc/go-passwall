//                                               ____
//   ___ ____  _______  ___ ____ ____    _____ _/ / /
//  / _ `/ _ \/___/ _ \/ _ `(_-<(_-< |/|/ / _ `/ / /
//  \_, /\___/   / .__/\_,_/___/___/__,__/\_,_/_/_/
// /___/        /_/
//

package gopasswall

import (
	"context"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/tools/connection"
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"github.com/nomssc/go-passwall/internal/models"
	"github.com/nomssc/go-passwall/internal/service"
)

type Node struct {
	n *models.Node
}

func (n *Node) ID() string {
	return n.n.ID()
}

type Provider interface {
	NodesContext(ctx context.Context) (*[]uci.Component, error)
	NodeContext(ctx context.Context, id string) (*uci.Component, error)
	ChangeNodeContext(ctx context.Context, id string) error
	SaveContext(ctx context.Context) error
}

type Connector interface {
	Credentials() ([]string, error)
	BuildRemote(arguments ...string) ([]string, error)
	Sanitize(value string) (string, error)
	Delimit() string
}

type ConnectionDefault struct {
	*connection.ConnectionDefault
}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{connection.NewConnectionDefault()}
}

type ConnectionSSH struct {
	*connection.ConnectionSSH
}

func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{connection.NewConnectionSSH(user, address, port, key)}
}

type Converter interface {
	ToNodes(components []uci.Component, to *[]models.Node) error
	ToNode(component uci.Component, to *models.Node) error
}

type Passwall struct {
	service Provider

	conversion Converter
}

func New(conn Connector) *Passwall {
	binary := "passwall2"

	return &Passwall{
		service: service.New(binary, conn),
	}
}

func (p *Passwall) NodesContext(ctx context.Context) ([]Node, error) {
	components, err := p.service.NodesContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedProviding, err)
	}

	models := make([]models.Node, 0, len(*components))

	err = p.conversion.ToNodes(*components, &models)
	if err != nil {
		return nil, ErrFailedConverting
	}

	nodes := make([]Node, 0, len(models))

	for _, model := range models {
		nodes = append(nodes, Node{n: &model})
	}

	return nodes, nil
}

func (p *Passwall) NodeContext(ctx context.Context, id string) (Node, error) {
	component, err := p.service.NodeContext(ctx, id)
	if err != nil {
		return Node{}, fmt.Errorf("%w. %w", ErrFailedProviding, err)
	}

	var model models.Node

	err = p.conversion.ToNode(*component, &model)
	if err != nil {
		return Node{}, ErrFailedConverting
	}

	return Node{n: &model}, nil
}

// Implement reverting in defer

func (p *Passwall) ChangeNodeContext(ctx context.Context, id string) error {
	err := p.service.ChangeNodeContext(ctx, id)
	if err != nil {
		return ErrFailedProviding
	}

	err = p.service.SaveContext(ctx)
	if err != nil {
		return ErrFailedProviding
	}

	return nil
}
