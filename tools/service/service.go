package service

import (
	"context"
	"errors"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/initd"
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"strings"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrDefiningFailure    = errors.New("defining failure")
	ErrControllingFailure = errors.New("controlling failure")
	ErrEmptyResult        = errors.New("empty result")
)

type Connector interface {
	CloseContext(ctx context.Context) error
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
	Delimit() string
}

type Pusher interface {
	CommitContext(ctx context.Context, path ...string) error
	RevertContext(ctx context.Context, path ...string) error
}

type Modifier interface {
	AddContext(ctx context.Context, stype string) (string, error)
	AddListContext(ctx context.Context, path []string, value string) error
	SetContext(ctx context.Context, path []string, value string) error
}

type Remover interface {
	DeleteContext(ctx context.Context, path []string) error
	DeleteListContext(ctx context.Context, path []string, value string) error
}

type Viewer interface {
	ShowContext(ctx context.Context, path ...string) (uci.Poly, error)
	GetContext(ctx context.Context, path []string) ([]string, error)
}

type Definition struct {
	stage  Pusher
	change Modifier
	delete Remover
	look   Viewer
}

type Operator interface {
	StartContext(ctx context.Context) error
	StopContext(ctx context.Context) error
	RestartContext(ctx context.Context) error
}

type Activator interface {
	EnableContext(ctx context.Context) error
	DisableContext(ctx context.Context) error
}

type Control struct {
	cycle Operator
	boot  Activator
}

type Service struct {
	definition Definition
	control    Control

	connection Connector
}

func New(connection Connector) *Service {
	target := "passwall2"

	uci := uci.New(target, connection)
	initd := initd.New(target, connection)

	return &Service{
		definition: Definition{
			stage:  uci,
			change: uci,
			delete: uci,
			look:   uci,
		},
		control: Control{
			cycle: initd,
			boot:  initd,
		},

		connection: connection,
	}
}

func (s *Service) CloseContext(ctx context.Context) error {
	return s.connection.CloseContext(ctx)
}

func (s *Service) StartContext(ctx context.Context) error {
	err := s.control.cycle.StartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrControllingFailure, err)
	}

	return nil
}

func (s *Service) StopContext(ctx context.Context) error {
	err := s.control.cycle.StopContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrControllingFailure, err)
	}

	return nil
}

func (s *Service) RestartContext(ctx context.Context) error {
	err := s.control.cycle.RestartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrControllingFailure, err)
	}

	return nil
}

func (s *Service) StartOnBootContext(ctx context.Context, value bool) error {
	switch value {
	case true:
		err := s.control.boot.EnableContext(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrControllingFailure, err)
		}
	case false:
		err := s.control.boot.DisableContext(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrControllingFailure, err)
		}
	}

	return nil
}

type ShowFunc func(ctx context.Context, service *Service) ([]uci.Section, error)

var (
	ShowNode = func(name string) ShowFunc {
		return func(ctx context.Context, service *Service) ([]uci.Section, error) {
			if strings.TrimSpace(name) == "" {
				return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
			}

			poly, err := service.definition.look.ShowContext(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			node := poly.Section()
			if len(node) == 0 {
				return nil, fmt.Errorf("%w, no node received", ErrEmptyResult)
			}
			if node[0].Type() != "nodes" {
				return nil, fmt.Errorf("%w, not a node", ErrInvalidInput)
			}

			return node, nil
		}
	}
	ShowNodeList ShowFunc = func(ctx context.Context, service *Service) ([]uci.Section, error) {
		poly, err := service.definition.look.ShowContext(ctx)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
		}

		nodes := poly.FilterByType("nodes")
		if len(nodes) == 0 {
			return nil, fmt.Errorf("%w, no nodes received", ErrEmptyResult)
		}

		return nodes, nil
	}
	ShowSubscription = func(name string) ShowFunc {
		return func(ctx context.Context, service *Service) ([]uci.Section, error) {
			if strings.TrimSpace(name) == "" {
				return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
			}

			poly, err := service.definition.look.ShowContext(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			subscription := poly.Section()
			if len(subscription) == 0 {
				return nil, fmt.Errorf("%w, no subscription received", ErrEmptyResult)
			}
			if subscription[0].Type() != "subscribe_list" {
				return nil, fmt.Errorf("%w, not a subscription", ErrInvalidInput)
			}

			return subscription, nil
		}
	}
	ShowSubscriptionList ShowFunc = func(ctx context.Context, service *Service) ([]uci.Section, error) {
		poly, err := service.definition.look.ShowContext(ctx)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
		}

		subscriptions := poly.FilterByType("subscribe_list")
		if len(subscriptions) == 0 {
			return nil, fmt.Errorf("%w, no subscriptions received", ErrEmptyResult)
		}

		return subscriptions, nil
	}
)

func (s *Service) ShowContext(ctx context.Context, option ShowFunc) ([]uci.Section, error) {
	if option == nil {
		return nil, fmt.Errorf("%w, unusable option", ErrInvalidInput)
	}

	return option(ctx, s)
}

type GetFunc func(ctx context.Context, service *Service) ([]string, error)

var (
	GetActiveNode GetFunc = func(ctx context.Context, service *Service) ([]string, error) {
		name, err := service.definition.look.GetContext(ctx, []string{"@global[0]", "node"})
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
		}
		if len(name) == 0 {
			return nil, fmt.Errorf("%w, no active node received", ErrEmptyResult)
		}

		return name, nil
	}
)

func (s *Service) GetContext(ctx context.Context, option GetFunc) ([]string, error) {
	if option == nil {
		return nil, fmt.Errorf("%w, unusable option", ErrInvalidInput)
	}

	return option(ctx, s)
}

type SetFunc func(ctx context.Context, service *Service) (err error)

var (
	SetActiveNode = func(name string) SetFunc {
		return func(ctx context.Context, service *Service) (err error) {
			if strings.TrimSpace(name) == "" {
				return fmt.Errorf("%w, unusable value", ErrInvalidInput)
			}

			stype, err := service.definition.look.GetContext(ctx, []string{name})
			if err != nil {
				return fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}
			if len(stype) == 0 {
				return fmt.Errorf("%w, no node type received", ErrEmptyResult)
			}
			if stype[0] != "nodes" {
				return fmt.Errorf("%w, unusable name", ErrInvalidInput)
			}

			activeNode := []string{"@global[0]", "node"}

			previous, err := service.definition.look.GetContext(ctx, activeNode)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}
			if len(previous) == 0 {
				return fmt.Errorf("%w, no active node received", ErrEmptyResult)
			}

			committed := false

			defer func() {
				if err == nil {
					return
				}

				if !committed {
					if e := service.definition.stage.RevertContext(ctx, activeNode...); e != nil {
						err = fmt.Errorf("%w after %w", e, err)
					}

					return
				}

				if e := service.definition.change.SetContext(ctx, activeNode, previous[0]); e != nil {
					err = fmt.Errorf("%w after %w", e, err)

					return
				}
				if e := service.definition.stage.CommitContext(ctx, activeNode...); e != nil {
					err = fmt.Errorf("%w after %w", e, err)

					return
				}
				if e := service.control.cycle.RestartContext(ctx); e != nil {
					err = fmt.Errorf("%w after %w", e, err)
				}
			}()

			err = service.definition.change.SetContext(ctx, activeNode, name)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			err = service.definition.stage.CommitContext(ctx, activeNode...)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			committed = true

			err = service.control.cycle.RestartContext(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrControllingFailure, err)
			}

			return nil
		}
	}
)

func (s *Service) SetContext(ctx context.Context, option SetFunc) error {
	if option == nil {
		return fmt.Errorf("%w, unusable option", ErrInvalidInput)
	}

	return option(ctx, s)
}
