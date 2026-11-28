package gopasswall

import (
	"context"
	"errors"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/tools/connection"
	"github.com/nomssc/go-passwall/tools/service"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"
)

var (
	ErrNotInitialized = errors.New("passwall: not initialized")

	ErrInvalidArgument       = errors.New("passwall: invalid argument")
	ErrMalformedNode         = errors.New("malformed node")
	ErrMalformedSubscription = errors.New("malformed subscription")
)

var (
	ErrOutOfMemory      = service.ErrOutOfMemory
	ErrBadSyntax        = service.ErrBadSyntax
	ErrPermissionDenied = service.ErrPermissionDenied
	ErrDamagedFile      = service.ErrDamagedFile
	ErrNotFound         = service.ErrNotFound
)

var (
	ErrTimedOut = test.ErrTimedOut
)

type Operator interface {
	LeadNodeContext(ctx context.Context) (service.Node, error)
	ChangeLeadNodeContext(ctx context.Context, next service.Node) (err error)
	AllNodesContext(ctx context.Context) (service.NodeList, error)
	AllSubscriptionsContext(ctx context.Context) (service.SubscriptionList, error)
	StartContext(ctx context.Context) error
	StopContext(ctx context.Context) error
	RestartContext(ctx context.Context) error
	EnableContext(ctx context.Context) error
	DisableContext(ctx context.Context) error
}

type Measurer interface {
	PingURLContext(ctx context.Context, proxy ...string) (<-chan test.State, error)
}

type Updater interface {
	RefreshContext(ctx context.Context, id ...string) (<-chan subscription.Result, error)
}

type Connector interface {
	Close() error
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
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

type Config struct {
	ConcurrencyLimit int
}

type Passwall struct {
	service      Operator
	test         Measurer
	subscription Updater

	connection Connector

	authentic bool
}

func Open(connection Connector, config ...Config) *Passwall {
	var c Config

	if len(config) > 0 {
		c = config[0]
	}

	return &Passwall{
		service:      service.Open(connection),
		test:         test.Open(connection, test.Config{ConcurrencyLimit: c.ConcurrencyLimit}),
		subscription: subscription.Open(connection, subscription.Config{ConcurrencyLimit: c.ConcurrencyLimit}),

		connection: connection,

		authentic: true,
	}
}

func (p *Passwall) Close() error {
	if !p.authentic {
		return ErrNotInitialized
	}

	return p.connection.Close()
}

func (p *Passwall) LeadNodeContext(ctx context.Context) (Node, error) {
	if !p.authentic {
		return Node{}, ErrNotInitialized
	}

	node, err := p.service.LeadNodeContext(ctx)
	if err != nil {
		return Node{}, err
	}

	switch node.ID() {
	case PresetNodeDirect.id:
		return PresetNodeDirect, nil
	default:
		return toNode(node), nil
	}
}

func (p *Passwall) ChangeLeadNodeContext(ctx context.Context, next Node) error {
	if !p.authentic {
		return ErrNotInitialized
	}

	if !next.authentic {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedNode)
	}

	err := p.service.ChangeLeadNodeContext(ctx, next.data)
	if err != nil {
		return err
	}

	return nil
}

func (p *Passwall) AllNodesContext(ctx context.Context) (NodeList, error) {
	if !p.authentic {
		return NodeList{}, ErrNotInitialized
	}

	nodes, err := p.service.AllNodesContext(ctx)
	if err != nil {
		return NodeList{}, err
	}

	return toNodeList(nodes), nil
}

func (p *Passwall) AllSubscriptionsContext(ctx context.Context) (SubscriptionList, error) {
	if !p.authentic {
		return SubscriptionList{}, ErrNotInitialized
	}

	subscriptions, err := p.service.AllSubscriptionsContext(ctx)
	if err != nil {
		return SubscriptionList{}, err
	}

	return toSubscriptionList(subscriptions), nil
}

func (p *Passwall) PingContext(ctx context.Context, node ...Node) (<-chan Node, error) {
	if !p.authentic {
		return nil, ErrNotInitialized
	}

	if len(node) == 0 {
		return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedNode)
	}

	ids := make([]string, 0, len(node))
	mem := make(map[string]Node, len(node))

	for _, n := range node {
		if !n.authentic {
			return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedNode)
		}

		id := n.ID()

		ids = append(ids, id)
		mem[id] = n
	}

	states, err := p.test.PingURLContext(ctx, ids...)
	if err != nil {
		return nil, err
	}
	if states == nil {
		return nil, fmt.Errorf("passwall: states channel is unusable")
	}

	out := make(chan Node, len(node))

	go func() {
		defer close(out)

		for {
			select {
			case <-ctx.Done():
				return
			case state, ok := <-states:
				if !ok {
					return
				}

				node, ok := mem[state.Proxy()]
				if !ok {
					continue
				}

				select {
				case out <- toState(node, state):
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return out, nil
}

func (p *Passwall) RefreshContext(ctx context.Context, subscription ...Subscription) (<-chan Subscription, error) {
	if !p.authentic {
		return nil, ErrNotInitialized
	}

	if len(subscription) == 0 {
		return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedSubscription)
	}

	ids := make([]string, 0, len(subscription))
	mem := make(map[string]Subscription, len(subscription))

	for _, s := range subscription {
		if !s.authentic {
			return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedSubscription)
		}

		id := s.ID()

		ids = append(ids, id)
		mem[id] = s
	}

	results, err := p.subscription.RefreshContext(ctx, ids...)
	if err != nil {
		return nil, err
	}
	if results == nil {
		return nil, fmt.Errorf("passwall: states channel is unusable")
	}

	out := make(chan Subscription, len(subscription))

	go func() {
		defer close(out)

		for {
			select {
			case <-ctx.Done():
				return
			case result, ok := <-results:
				if !ok {
					return
				}

				subscription, ok := mem[result.Subscription()]
				if !ok {
					continue
				}

				select {
				case out <- toResult(subscription, result):
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return out, nil
}

func (p *Passwall) ToggleRunOnStartupContext(ctx context.Context, on bool) error {
	if !p.authentic {
		return ErrNotInitialized
	}

	switch on {
	case true:
		err := p.service.EnableContext(ctx)
		if err != nil {
			return err
		}

		return nil
	default:
		err := p.service.DisableContext(ctx)
		if err != nil {
			return err
		}

		return nil
	}
}

func (p *Passwall) StartContext(ctx context.Context) error {
	if !p.authentic {
		return ErrNotInitialized
	}

	err := p.service.StartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (p *Passwall) StopContext(ctx context.Context) error {
	if !p.authentic {
		return ErrNotInitialized
	}

	err := p.service.StopContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (p *Passwall) RestartContext(ctx context.Context) error {
	if !p.authentic {
		return ErrNotInitialized
	}

	err := p.service.RestartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}
