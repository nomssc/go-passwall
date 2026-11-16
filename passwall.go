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
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"github.com/nomssc/go-passwall/internal/service"
	"strings"
)

var (
	ErrForbidInput = errors.New("forbid input")

	ErrInvalidID = errors.New("invalid id")

	ErrFailedProviding  = errors.New("failed providing")
	ErrFailedConverting = errors.New("failed converting")
)

type Provider interface {
	NodesContext(ctx context.Context) ([]uci.Component, error)
	ChangeNodeContext(ctx context.Context, id string) error
	SaveContext(ctx context.Context) error
	UndoContext(ctx context.Context) error
	RunContext(ctx context.Context) error
	ShutdownContext(ctx context.Context) error
}

type Connector interface {
	Credentials() ([]string, error)
	BuildRemote(arguments ...string) ([]string, error)
	Sanitize(value string) (string, error)
	Delimit() string
}

type Passwall struct {
	service Provider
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

	nodes := make([]Node, 0, len(components))

	err = toNodes(components, &nodes)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedConverting, err)
	}

	return nodes, nil
}

func (p *Passwall) ChangeNodeContext(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: %w", ErrForbidInput, ErrInvalidID)
	}

	err := p.service.ChangeNodeContext(ctx, id)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedProviding, err)
	}

	return nil
}

func (p *Passwall) RunContext(ctx context.Context) error {
	err := p.service.RunContext(ctx)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedProviding, err)
	}

	return nil
}

func (p *Passwall) ShutdownContext(ctx context.Context) error {
	err := p.service.ShutdownContext(ctx)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedProviding, err)
	}

	return nil
}
