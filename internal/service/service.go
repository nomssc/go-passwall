package service

import (
	"context"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/initd"
	"passwallswitch/internal/pkg/go-openwrt/tools/connection"
	"passwallswitch/internal/pkg/go-openwrt/uci"
)

type Service struct {
	initd *initd.InitD
	uci   *uci.UCI
}

func New(target string, conn connection.Connector) *Service {
	return &Service{
		initd: initd.New(target, conn),
		uci:   uci.New(target, conn, uci.Config{}),
	}
}

func (s *Service) NodesContext(ctx context.Context) ([]uci.Component, error) {
	p, err := s.uci.ShowContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedAccessingConfig, err)
	}

	nodes, ok := p.OfKind("nodes")
	if !ok {
		return nil, fmt.Errorf("%w. kind group does not exists (or empty)", ErrFailedAccessingConfig)
	}

	return nodes, nil
}
