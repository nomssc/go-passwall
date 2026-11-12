package service

import (
	"context"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/initd"
	"passwallswitch/internal/pkg/go-openwrt/tools/connection"
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"github.com/nomssc/go-passwall/internal/validation"
	"strings"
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
		return nil, fmt.Errorf("%w. %w", ErrFailedAccessing, err)
	}

	nodes, ok := p.OfKind("nodes")
	if !ok {
		return nil, fmt.Errorf("%w. kind group does not exists (or empty)", ErrFailedAccessing)
	}

	return nodes, nil
}

func (s *Service) ChangeNodeContext(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" || !validation.IsAlphanumericWord(id) {
		return ErrForbidID
	}

	err := s.uci.SetContext(ctx, "@global[0]", "node", id)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedAccessing, err)
	}

	return nil
}

func (s *Service) SaveContext(ctx context.Context) error {
	err := s.uci.CommitContext(ctx)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedAccessing, err)
	}

	err = s.initd.RestartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedManaging, err)
	}

	return nil
}
