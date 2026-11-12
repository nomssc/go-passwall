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
	"strings"
)

type Node struct {
	n *models.Node
}

func (n *Node) ID() string {
	return n.n.ID()
}

type Provider interface {
	NodesContext(ctx context.Context) ([]uci.Component, error)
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
}

type Passwall struct {
	service Provider

	conversion Converter
}

func New(conn Connector) *Passwall {
	if conn == nil {
		panic(ErrInvalidConnection)
	}

	switch c := conn.(type) {
	case *ConnectionDefault:
		if c == nil {
			panic(ErrInvalidConnection)
		}
	case *ConnectionSSH:
		if c == nil {
			panic(ErrInvalidConnection)
		}
	default:
		panic(ErrInvalidConnection)
	}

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

	models := make([]models.Node, 0, len(components))

	err = p.conversion.ToNodes(components, &models)
	if err != nil {
		return nil, ErrFailedConverting
	}

	nodes := make([]Node, 0, len(models))

	for _, model := range models {
		nodes = append(nodes, Node{n: &model})
	}

	return nodes, nil
}

// Implement reverting in defer

func (p *Passwall) ChangeNodeContext(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrForbidID
	}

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
