package service

import (
	"context"
	"errors"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/initd"
	"passwallswitch/internal/pkg/go-openwrt/tools/connection"
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"strings"
)

var (
	ErrForbidInput = errors.New("forbid input")

	ErrInvalidID              = errors.New("invalid id")
	ErrInvalidEmptyGroup      = errors.New("invalid empty group")
	ErrInvalidNotExistingNode = errors.New("invalid not existing node")

	ErrFailedAccessing   = errors.New("failed accessing")
	ErrFailedManaging    = errors.New("failed managing")
	ErrFailedProccessing = errors.New("failed processing")
)

type Accesser interface {
	CommitContext(ctx context.Context) error
	RevertContext(ctx context.Context) error
	AddContext(ctx context.Context, ctype string) (string, error)
	AddListContext(ctx context.Context, component, option string, value string) error
	DeleteListContext(ctx context.Context, component, option string, value string) error
	ShowContext(ctx context.Context) (uci.Poly, error)
	GetContext(ctx context.Context, component, option string) ([]string, error)
	SetContext(ctx context.Context, component, option string, value string) error
	DeleteContext(ctx context.Context, component, option string) error
}

type Manager interface {
	StartContext(ctx context.Context) error
	StopContext(ctx context.Context) error
	RestartContext(ctx context.Context) error
	EnableContext(ctx context.Context) error
	DisableContext(ctx context.Context) error
}

type Service struct {
	initd Manager
	uci   Accesser
}

func New(target string, conn connection.Connector) *Service {
	return &Service{
		initd: initd.New(target, conn),
		uci:   uci.New(target, conn),
	}
}

func (s *Service) NodesContext(ctx context.Context) ([]uci.Component, error) {
	p, err := s.uci.ShowContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedAccessing, err)
	}

	components, ok := p.OfKind("nodes")
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrFailedProccessing, ErrInvalidEmptyGroup)
	}

	filtered := make([]uci.Component, 0, len(components))

	for _, component := range components {
		option, ok := component.Option("protocol")
		if !ok {
			continue
		}
		protocol, ok := option.Value(0)
		if !ok {
			continue
		}
		if protocol == "_shunt" {
			continue
		}

		filtered = append(filtered, component)
	}

	if len(filtered) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrFailedProccessing, ErrInvalidEmptyGroup)
	}

	return filtered, nil
}

func (s *Service) ChangeNodeContext(ctx context.Context, id string) (err error) {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: %s", ErrForbidInput, ErrInvalidID)
	}

	defer func() {
		e := s.UndoContext(ctx)
		if e != nil {
			err = errors.Join(err, e)
		}
	}()

	var found bool

	components, err := s.NodesContext(ctx)
	if err != nil {
		return err
	}
	for _, component := range components {
		if component.Name() == id {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("%w: %s", ErrFailedProccessing, ErrInvalidNotExistingNode)
	}

	err = s.uci.SetContext(ctx, "@global[0]", "node", id)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedAccessing, err)
	}

	err = s.SaveContext(ctx)
	if err != nil {
		return err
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

func (s *Service) UndoContext(ctx context.Context) error {
	err := s.uci.RevertContext(ctx)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedAccessing, err)
	}

	return nil
}

func (s *Service) RunContext(ctx context.Context) error {
	err := s.initd.StartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedManaging, err)
	}

	return nil
}

func (s *Service) ShutdownContext(ctx context.Context) error {
	err := s.initd.StopContext(ctx)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedManaging, err)
	}

	return nil
}
