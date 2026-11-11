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
	"github.com/nomssc/go-passwall/internal/service"
)

type Provider interface {
	NodesContext(ctx context.Context) ([]uci.Component, error)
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

type Passwall struct {
	service Provider
}

func New() *Passwall {
	return &Passwall{
		service: service.New("passwall2", &ConnectionDefault{}),
	}
}

func (p *Passwall) NodesContext(ctx context.Context) error {
	_, err := p.service.NodesContext(ctx)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedProviding, err)
	}

	return nil
}
