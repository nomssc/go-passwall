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
	"github.com/nomssc/go-passwall/tools/service"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"
	"slices"
	"strings"
)

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrProcessingFailure = errors.New("processing failure")
	ErrMeasuringFailure  = errors.New("measuring failure")
	ErrUpdatingFailure   = errors.New("updating failure")
	ErrEmptyResult       = errors.New("empty result")
)

type Connector interface {
	CloseContext(ctx context.Context) error
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
	Delimit() string
}

type Provider interface {
	ShowContext(ctx context.Context, option service.ShowFunc) ([]uci.Section, error)
	GetContext(ctx context.Context, option service.GetFunc) ([]string, error)
	SetContext(ctx context.Context, option service.SetFunc) error
	StartContext(ctx context.Context) error
	StopContext(ctx context.Context) error
	RestartContext(ctx context.Context) error
	StartOnBootContext(ctx context.Context, value bool) error
}

type Measurer interface {
	MeasureLatencyContext(ctx context.Context, name ...string) ([]test.Result, error)
}

type Updater interface {
	StartContext(ctx context.Context, target ...string) error
}

type Passwall struct {
	service      Provider
	test         Measurer
	subscription Updater

	connection Connector
}

func New(connection Connector) *Passwall {
	return &Passwall{
		service:      service.New(connection),
		test:         test.New(connection),
		subscription: subscription.New(connection),

		connection: connection,
	}
}

func (p *Passwall) CloseContext(ctx context.Context) error {
	return p.connection.CloseContext(ctx)
}

func (p *Passwall) StartContext(ctx context.Context) error {
	err := p.service.StartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (p *Passwall) StopContext(ctx context.Context) error {
	err := p.service.StopContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (p *Passwall) RestartContext(ctx context.Context) error {
	err := p.service.RestartContext(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (p *Passwall) StartOnBootContext(ctx context.Context, value bool) error {
	err := p.service.StartOnBootContext(ctx, value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (p *Passwall) NodeContext(ctx context.Context, name ...string) ([]Node, error) {
	switch len(name) {
	case 0:
		sections, err := p.service.ShowContext(ctx, service.ShowNodeList)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		nodes := toNodes(sections)
		if len(nodes) == 0 {
			return nil, fmt.Errorf("%w, no nodes received", ErrEmptyResult)
		}

		return nodes, nil
	case 1:
		if strings.TrimSpace(name[0]) == "" {
			return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
		}

		section, err := p.service.ShowContext(ctx, service.ShowNode(name[0]))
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
	default:
		return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
	}
}

func (p *Passwall) SubscriptionContext(ctx context.Context, name ...string) ([]Subscription, error) {
	switch len(name) {
	case 0:
		sections, err := p.service.ShowContext(ctx, service.ShowSubscriptionList)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		subscriptions := toSubscriptions(sections)
		if len(subscriptions) == 0 {
			return nil, fmt.Errorf("%w, no subscriptions received", ErrEmptyResult)
		}

		return subscriptions, nil
	case 1:
		if strings.TrimSpace(name[0]) == "" {
			return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
		}

		section, err := p.service.ShowContext(ctx, service.ShowSubscription(name[0]))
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
	default:
		return nil, fmt.Errorf("%w, unusable name", ErrInvalidInput)
	}
}

type Method int

const (
	MethodGet Method = iota
	MethodSet
)

type Query struct {
	Method Method
	Name   string
}

func (p *Passwall) ActiveNodeContext(ctx context.Context, query Query) (string, error) {
	switch query.Method {
	case MethodGet:
		name, err := p.service.GetContext(ctx, service.GetActiveNode)
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		return strings.Join(name, ""), nil
	case MethodSet:
		if strings.TrimSpace(query.Name) == "" {
			return "", fmt.Errorf("%w, unusable name", ErrInvalidInput)
		}

		err := p.service.SetContext(ctx, service.SetActiveNode(query.Name))
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		return "", nil
	default:
		return "", fmt.Errorf("%w, unusable method", ErrInvalidInput)
	}
}

func (p *Passwall) MeasureLatencyContext(ctx context.Context, node ...Node) ([]Node, error) {
	nodes := slices.Clone(node)
	if len(nodes) == 0 {
		return nil, fmt.Errorf("%w, unusable node", ErrInvalidInput)
	}

	seen := make(map[string]bool, len(nodes))
	index := make(map[string]int, len(nodes))

	names := make([]string, 0, len(nodes))

	for i, nd := range nodes {
		name := nd.Name()

		if seen[name] {
			return nil, fmt.Errorf("%w, unusable node", ErrInvalidInput)
		}

		seen[name] = true
		index[name] = i

		names = append(names, name)
	}

	results, err := p.test.MeasureLatencyContext(ctx, names...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMeasuringFailure, err)
	}

	for _, result := range results {
		i, ok := index[result.Name()]
		if !ok {
			return nil, fmt.Errorf("%w, no measurements received", ErrEmptyResult)
		}

		nodes[i].latency = result
	}

	return nodes, nil
}

func (p *Passwall) SubscribeContext(ctx context.Context, name ...string) error {
	if len(name) == 0 {
		return fmt.Errorf("%w, unusable name", ErrInvalidInput)
	}

	err := p.subscription.StartContext(ctx, name...)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUpdatingFailure, err)
	}

	return nil
}
