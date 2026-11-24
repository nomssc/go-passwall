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

type Definer interface {
	CommitContext(ctx context.Context, path ...string) error
	RevertContext(ctx context.Context, path ...string) error
	AddContext(ctx context.Context, tt string) (string, error)
	DeleteContext(ctx context.Context, path ...string) error
	SetContext(ctx context.Context, value string, path ...string) error
	AddListContext(ctx context.Context, value string, path ...string) error
	DeleteListContext(ctx context.Context, value string, path ...string) error
	ShowContext(ctx context.Context, path ...string) (uci.Poly, error)
	GetContext(ctx context.Context, path ...string) ([]string, error)
}

type Operator interface {
	StartContext(ctx context.Context) error
	StopContext(ctx context.Context) error
	RestartContext(ctx context.Context) error
	EnableContext(ctx context.Context) error
	DisableContext(ctx context.Context) error
}

type Service struct {
	uci   Definer
	initd Operator

	connection Connector
}

func New(connection Connector) *Service {
	target := "passwall2"

	return &Service{
		uci:   uci.New(target, connection),
		initd: initd.New(target, connection),

		connection: connection,
	}
}

func (s *Service) CloseContext(ctx context.Context) error {
	return s.connection.CloseContext(ctx)
}

func (s *Service) StartContext(ctx context.Context) error {
	err := s.initd.StartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrControllingFailure, err)
	}

	return nil
}

func (s *Service) StopContext(ctx context.Context) error {
	err := s.initd.StopContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrControllingFailure, err)
	}

	return nil
}

func (s *Service) RestartContext(ctx context.Context) error {
	err := s.initd.RestartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrControllingFailure, err)
	}

	return nil
}

func (s *Service) EnableContext(ctx context.Context) error {
	err := s.initd.EnableContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrControllingFailure, err)
	}

	return nil
}

func (s *Service) DisableContext(ctx context.Context) error {
	err := s.initd.DisableContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrControllingFailure, err)
	}

	return nil
}

type ShowPreset func(ctx context.Context, service *Service) ([]uci.Section, error)

var (
	PresetNode = func(name string) ShowPreset {
		return func(ctx context.Context, service *Service) ([]uci.Section, error) {
			if strings.TrimSpace(name) == "" {
				return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
			}

			poly, err := service.uci.ShowContext(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			node, ok := poly.Section()
			if !ok {
				return nil, fmt.Errorf("%w, no entries received", ErrEmptyResult)
			}
			for _, n := range node {
				if n.Type() != "nodes" {
					return nil, fmt.Errorf("%w, not a node", ErrInvalidInput)
				}
			}

			return node, nil
		}
	}
	PresetSubscription = func(name string) ShowPreset {
		return func(ctx context.Context, service *Service) ([]uci.Section, error) {
			if strings.TrimSpace(name) == "" {
				return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
			}

			poly, err := service.uci.ShowContext(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			subscription, ok := poly.Section()
			if !ok {
				return nil, fmt.Errorf("%w, no entries received", ErrEmptyResult)
			}
			for _, s := range subscription {
				if s.Type() != "subscribe_list" {
					return nil, fmt.Errorf("%w, not a subscription", ErrInvalidInput)
				}
			}

			return subscription, nil
		}
	}
	PresetNodeList ShowPreset = func(ctx context.Context, service *Service) ([]uci.Section, error) {
		poly, err := service.uci.ShowContext(ctx)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
		}

		nodes, ok := poly.FilterByType("nodes")
		if !ok {
			return nil, fmt.Errorf("%w, no entries received", ErrEmptyResult)
		}

		return nodes, nil
	}
	PresetSubscriptionList ShowPreset = func(ctx context.Context, service *Service) ([]uci.Section, error) {
		poly, err := service.uci.ShowContext(ctx)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
		}

		subscriptions, ok := poly.FilterByType("subscribe_list")
		if !ok {
			return nil, fmt.Errorf("%w, no entries received", ErrEmptyResult)
		}

		return subscriptions, nil
	}
)

func (s *Service) ShowContext(ctx context.Context, preset ShowPreset) ([]Entry, error) {
	if preset == nil {
		return nil, fmt.Errorf("%w, unusable preset", ErrInvalidInput)
	}

	sections, err := preset(ctx, s)
	if err != nil {
		return nil, err
	}

	entries, ok := toEntries(sections)
	if !ok {
		return nil, fmt.Errorf("%w, no entries received", ErrEmptyResult)
	}

	return entries, nil
}

type GetPreset func(ctx context.Context, service *Service) ([]string, error)

var (
	PresetGetActiveNode GetPreset = func(ctx context.Context, service *Service) ([]string, error) {
		name, err := service.uci.GetContext(ctx, "@global[0]", "node")
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrDefiningFailure, err)
		}
		if len(name) == 0 {
			return nil, fmt.Errorf("%w, no active node received", ErrEmptyResult)
		}

		return name, nil
	}
)

func (s *Service) GetContext(ctx context.Context, preset GetPreset) ([]string, error) {
	if preset == nil {
		return nil, fmt.Errorf("%w, unusable preset", ErrInvalidInput)
	}

	return preset(ctx, s)
}

type SetPreset func(ctx context.Context, service *Service) (err error)

var (
	PresetSetActiveNode = func(name string) SetPreset {
		return func(ctx context.Context, service *Service) (err error) {
			if strings.TrimSpace(name) == "" {
				return fmt.Errorf("%w, unusable name", ErrInvalidInput)
			}

			tt, err := service.uci.GetContext(ctx, name)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}
			if strings.Join(tt, "") != "nodes" {
				return fmt.Errorf("%w, unusable name", ErrInvalidInput)
			}

			path := []string{"@global[0]", "node"}

			var previous string
			var had bool

			value, err := service.uci.GetContext(ctx, path...)
			switch {
			case err == nil:
				previous = strings.Join(value, "")
				had = previous != ""
			case errors.Is(err, uci.ErrEmptyResult):
				previous = ""
				had = false
			default:
				return fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			committed := false

			defer func() {
				if err == nil {
					return
				}

				if !committed {
					e := service.uci.RevertContext(ctx, path...)
					if e != nil {
						err = fmt.Errorf("%w after %w", e, err)
					}

					return
				}

				var e error

				if had {
					e = service.uci.SetContext(ctx, previous, path...)
				} else {
					e = service.uci.DeleteContext(ctx, path...)
				}
				if e != nil {
					err = fmt.Errorf("%w after %w", e, err)

					return
				}

				e = service.uci.CommitContext(ctx, path...)
				if e != nil {
					err = fmt.Errorf("%w after %w", e, err)

					return
				}

				e = service.initd.RestartContext(ctx)
				if e != nil {
					err = fmt.Errorf("%w after %w", e, err)
				}
			}()

			err = service.uci.SetContext(ctx, name, path...)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			err = service.uci.CommitContext(ctx, path...)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrDefiningFailure, err)
			}

			committed = true

			err = service.initd.RestartContext(ctx)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrControllingFailure, err)
			}

			return nil
		}
	}
)

func (s *Service) SetContext(ctx context.Context, preset SetPreset) error {
	if preset == nil {
		return fmt.Errorf("%w, unusable preset", ErrInvalidInput)
	}

	return preset(ctx, s)
}
