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
	ErrInvalidInput      = errors.New("invalid input")
	ErrProcessingFailure = errors.New("processing failure")
	ErrEmptyResult       = errors.New("empty result")
)

type Connector interface {
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
	Delimit() string
}

type Definer interface {
	ShowContext(ctx context.Context, component service.ShowFunc) ([]uci.Section, error)
	GetContext(ctx context.Context, option service.GetFunc) ([]string, error)
	SetContext(ctx context.Context, value service.SetFunc) error
}

type Controller interface {
	StartContext(ctx context.Context) error
	StopContext(ctx context.Context) error
	RestartContext(ctx context.Context) error
	StartOnBootContext(ctx context.Context, value bool) error
}

type Service struct {
	configuration Definer
	lifecycle     Controller
}

type Passwall struct {
	service Service
}

func New(connection Connector) *Passwall {
	s := service.New("passwall2", connection)

	return &Passwall{
		service: Service{
			configuration: s,
			lifecycle:     s,
		},
	}
}

func (p *Passwall) StartContext(ctx context.Context) error {
	err := p.service.lifecycle.StartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (p *Passwall) StopContext(ctx context.Context) error {
	err := p.service.lifecycle.StopContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (p *Passwall) RestartContext(ctx context.Context) error {
	err := p.service.lifecycle.RestartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (p *Passwall) StartOnBootContext(ctx context.Context, value bool) error {
	err := p.service.lifecycle.StartOnBootContext(ctx, value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (p *Passwall) NodeContext(ctx context.Context, name ...string) ([]Node, error) {
	switch len(name) {
	case 0:
		if strings.TrimSpace(name[0]) == "" {
			return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
		}

		section, err := p.service.configuration.ShowContext(ctx, service.ShowNode(name[0]))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}
		if len(section) == 0 {
			return nil, fmt.Errorf("%w, no section received", ErrEmptyResult)
		}

		node := toNode(section[0])
		if node.Name() == "" {
			return nil, fmt.Errorf("%w, no node received", ErrEmptyResult)
		}

		return []Node{node}, nil
	case 1:
		sections, err := p.service.configuration.ShowContext(ctx, service.ShowNodeList)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		nodes := toNodes(sections)
		if len(nodes) == 0 {
			return nil, fmt.Errorf("%w, no nodes received", ErrEmptyResult)
		}

		return nodes, nil
	default:
		return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
	}
}

func (p *Passwall) SubscriptionContext(ctx context.Context, name ...string) ([]Subscription, error) {
	switch len(name) {
	case 0:
		if strings.TrimSpace(name[0]) == "" {
			return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
		}

		section, err := p.service.configuration.ShowContext(ctx, service.ShowSubscription(name[0]))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}
		if len(section) == 0 {
			return nil, fmt.Errorf("%w, no section received", ErrEmptyResult)
		}

		subscription := toSubscription(section[0])
		if subscription.Name() == "" {
			return nil, fmt.Errorf("%w, no subscription received", ErrEmptyResult)
		}

		return []Subscription{subscription}, nil
	case 1:
		sections, err := p.service.configuration.ShowContext(ctx, service.ShowNodeList)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		subscriptions := toSubscriptions(sections)
		if len(subscriptions) == 0 {
			return nil, fmt.Errorf("%w, no subscriptions received", ErrEmptyResult)
		}

		return subscriptions, nil
	default:
		return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
	}
}

type QueryType int

const (
	QueryGet QueryType = iota
	QuerySet
)

func (s *Service) ActiveNodeContext(ctx context.Context, query QueryType, name ...string) (string, error) {
	switch query {
	case QueryGet:
		name, err := s.configuration.GetContext(ctx, service.GetActiveNode)
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		return strings.Join(name, ""), nil
	case QuerySet:
		if len(name) == 0 || len(name) > 1 || strings.TrimSpace(name[0]) == "" {
			return "", fmt.Errorf("%w, unusable name", ErrInvalidInput)
		}

		err := s.configuration.SetContext(ctx, service.SetActiveNode(name[0]))
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		return "", nil
	default:
		return "", fmt.Errorf("%w, unusable query", ErrInvalidInput)
	}
}
