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
	ErrMalformedResult   = errors.New("malformed result")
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
	StartContext(ctx context.Context) error
	StopContext(ctx context.Context) error
	RestartContext(ctx context.Context) error
	EnableContext(ctx context.Context) error
	DisableContext(ctx context.Context) error

	ShowContext(ctx context.Context, preset service.ShowPreset) ([]service.Entry, error)
	GetContext(ctx context.Context, preset service.GetPreset) ([]string, error)
	SetContext(ctx context.Context, preset service.SetPreset) error
}

type Measurer interface {
	MeasureLatencyContext(ctx context.Context, name ...string) ([]test.Result, error)
}

type Updater interface {
	StartContext(ctx context.Context, target ...string) error
}

type Config struct {
	ConcurrencyLimit uint
}

type Passwall struct {
	service      Provider
	test         Measurer
	subscription Updater

	connection Connector
}

func New(connection Connector, config ...Config) *Passwall {
	var limit uint

	limit = 5

	if len(config) == 1 {
		if config[0].ConcurrencyLimit != 0 {
			limit = config[0].ConcurrencyLimit
		}
	}

	return &Passwall{
		service:      service.New(connection),
		test:         test.New(connection, test.Config{ConcurrencyLimit: limit}),
		subscription: subscription.New(connection),

		connection: connection,
	}
}

func (p *Passwall) CloseContext(ctx context.Context) error {
	return p.connection.CloseContext(ctx)
}

type ManageAction int

const (
	ActionStart ManageAction = iota
	ActionStop
	ActionRestart
)

func (p *Passwall) ManageContext(ctx context.Context, action ManageAction) error {
	switch action {
	case ActionStart:
		err := p.service.StartContext(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		return nil
	case ActionStop:
		err := p.service.StopContext(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		return nil
	case ActionRestart:
		err := p.service.RestartContext(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}

		return nil
	default:
		return fmt.Errorf("%w, unusable action", ErrInvalidInput)
	}
}

func (p *Passwall) EnableStartOnBootContext(ctx context.Context, value bool) error {
	switch value {
	case true:
		err := p.service.EnableContext(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}
	case false:
		err := p.service.DisableContext(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
		}
	}

	return nil
}

type DataType string

var (
	typeNode         DataType = "nodes"
	typeSubscription DataType = "subscribe_list"
)

func (p *Passwall) FindActiveNodeContext(ctx context.Context) (string, error) {
	value, err := p.service.GetContext(ctx, service.PresetGetActiveNode)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	name := strings.Join(value, "")

	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("%w, no active node received", ErrEmptyResult)
	}

	return name, nil
}

type ViewPreset struct {
	MeasureLatency bool
	Resubscribe    bool

	tt    DataType
	value string
}

var (
	PresetNodes = func(name ...string) ViewPreset {
		var value string

		if len(name) > 0 {
			value = name[0]
		}

		return ViewPreset{
			tt:    typeNode,
			value: value,
		}
	}
	PresetSubscriptions = func(name ...string) ViewPreset {
		var value string

		if len(name) > 0 {
			value = name[0]
		}

		return ViewPreset{
			tt:    typeSubscription,
			value: value,
		}
	}
)

func (p *Passwall) ViewContext(ctx context.Context, preset ViewPreset) (any, error) {
	switch preset.tt {
	case typeNode:
		result, err := p.collectInfoContext(ctx, preset.tt, preset.value)
		if err != nil {
			return nil, err
		}

		nodes, ok := result.([]Node)
		if !ok {
			return nil, fmt.Errorf("%w, broken result structure", ErrMalformedResult)
		}

		if preset.MeasureLatency {
			nodes, err = p.measureLatencyContext(ctx, nodes...)
			if err != nil {
				return nil, err
			}
		}

		return nodes, nil
	case typeSubscription:
		result, err := p.collectInfoContext(ctx, preset.tt, preset.value)
		if err != nil {
			return nil, err
		}

		subscriptions, ok := result.([]Subscription)
		if !ok {
			return nil, fmt.Errorf("%w, broken result structure", ErrMalformedResult)
		}

		if preset.Resubscribe {
			err = p.resubscribeContext(ctx, subscriptions...)
			if err != nil {
				return nil, err
			}
		}

		return subscriptions, nil
	default:
		return nil, fmt.Errorf("%w, unusable preset", ErrInvalidInput)
	}
}

func (p *Passwall) collectInfoContext(ctx context.Context, tt DataType, name string) (any, error) {
	switch tt {
	case typeNode:
		switch strings.TrimSpace(name) {
		case "":
			entries, err := p.service.ShowContext(ctx, service.PresetNodeList)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
			}

			nodes, ok := toNodes(entries)
			if !ok {
				return nil, fmt.Errorf("%w, no nodes received", ErrEmptyResult)
			}

			return nodes, nil
		default:
			entries, err := p.service.ShowContext(ctx, service.PresetNode(name))
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
			}

			nodes, ok := toNodes(entries)
			if !ok {
				return nil, fmt.Errorf("%w, no nodes received", ErrEmptyResult)
			}

			return nodes, nil
		}
	case typeSubscription:
		switch strings.TrimSpace(name) {
		case "":
			entries, err := p.service.ShowContext(ctx, service.PresetSubscriptionList)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
			}

			subscriptions, ok := toSubscriptions(entries)
			if !ok {
				return nil, fmt.Errorf("%w, no subscriptions received", ErrEmptyResult)
			}

			return subscriptions, nil
		default:
			entries, err := p.service.ShowContext(ctx, service.PresetSubscription(name))
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
			}

			subscriptions, ok := toSubscriptions(entries)
			if !ok {
				return nil, fmt.Errorf("%w, no subscriptions received", ErrEmptyResult)
			}

			return subscriptions, nil
		}
	default:
		return nil, fmt.Errorf("%w, unusable type", ErrInvalidInput)
	}
}

func (p *Passwall) measureLatencyContext(ctx context.Context, node ...Node) ([]Node, error) {
	nodes := slices.Clone(node)
	if len(nodes) == 0 {
		return nil, fmt.Errorf("%w, unusable node", ErrInvalidInput)
	}

	seen := make(map[string]bool, len(nodes))
	index := make(map[string]int, len(nodes))

	names := make([]string, 0, len(nodes))

	for i, n := range nodes {
		name := n.Name()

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

func (p *Passwall) resubscribeContext(ctx context.Context, subscription ...Subscription) error {
	if len(subscription) == 0 {
		return fmt.Errorf("%w, unusable subscription", ErrInvalidInput)
	}

	names := make([]string, 0, len(subscription))

	for _, s := range subscription {
		names = append(names, s.Name())
	}

	err := p.subscription.StartContext(ctx, names...)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUpdatingFailure, err)
	}

	return nil
}

type ChangePreset struct {
	preset service.SetPreset
}

var (
	PresetActiveNode = func(name string) ChangePreset {
		return ChangePreset{service.PresetSetActiveNode(name)}
	}
)

func (p *Passwall) ChangeContext(ctx context.Context, preset ChangePreset) error {
	if preset.preset == nil {
		return fmt.Errorf("%w, unusable preset", ErrInvalidInput)
	}

	err := p.service.SetContext(ctx, preset.preset)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}
