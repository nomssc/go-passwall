// Package gopasswall provides a Go client for PassWall2, the proxy service for
// OpenWrt. A Passwall talks to a router over SSH or runs commands locally, and
// exposes nodes, subscriptions, reachability measurements, and service
// lifecycle control.
package gopasswall

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-passwall/tools/service"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"

	"github.com/nomssc/go-openwrt/tools/connection"
)

var (
	// ErrNotInitialized is returned when a Passwall is used without having
	// been constructed by Open.
	ErrNotInitialized = errors.New("passwall: not initialized")

	// ErrInvalidArgument is returned when an argument is empty or otherwise
	// unusable.
	ErrInvalidArgument = errors.New("passwall: invalid argument")
	// ErrMalformedNode is returned when a Node was not produced by this
	// package.
	ErrMalformedNode = errors.New("malformed node")
	// ErrMalformedSubscription is returned when a Subscription was not
	// produced by this package.
	ErrMalformedSubscription = errors.New("malformed subscription")
)

var (
	// ErrOutOfMemory is returned when the host is out of memory.
	ErrOutOfMemory = service.ErrOutOfMemory
	// ErrBadSyntax is returned when the PassWall2 configuration has invalid
	// syntax.
	ErrBadSyntax = service.ErrBadSyntax
	// ErrPermissionDenied is returned when an operation is not permitted.
	ErrPermissionDenied = service.ErrPermissionDenied
	// ErrDamagedFile is returned when a PassWall2 configuration file is
	// damaged.
	ErrDamagedFile = service.ErrDamagedFile
	// ErrNotFound is returned when a node, subscription, or option does not
	// exist.
	ErrNotFound = service.ErrNotFound
)

var (
	// ErrTimedOut is returned when a node fails its reachability test.
	ErrTimedOut = test.ErrTimedOut
)

// Operator is the configuration and lifecycle backend used by Passwall.
type Operator interface {
	// LeadNodeContext returns the currently selected lead node.
	LeadNodeContext(ctx context.Context) (service.Node, error)
	// ChangeLeadNodeContext selects next as the lead node.
	ChangeLeadNodeContext(ctx context.Context, next service.Node) (err error)
	// AllNodesContext returns every configured node.
	AllNodesContext(ctx context.Context) (service.NodeList, error)
	// AllSubscriptionsContext returns every configured subscription.
	AllSubscriptionsContext(ctx context.Context) (service.SubscriptionList, error)
	// StartContext starts the service.
	StartContext(ctx context.Context) error
	// StopContext stops the service.
	StopContext(ctx context.Context) error
	// RestartContext restarts the service.
	RestartContext(ctx context.Context) error
	// EnableContext enables the service to run on startup.
	EnableContext(ctx context.Context) error
	// DisableContext prevents the service from running on startup.
	DisableContext(ctx context.Context) error
}

// Measurer measures node reachability.
type Measurer interface {
	// PingURLContext measures the nodes with the given IDs and streams their
	// states.
	PingURLContext(ctx context.Context, proxy ...string) (<-chan test.State, error)
}

// Updater refreshes subscriptions.
type Updater interface {
	// RefreshContext refreshes the subscriptions with the given IDs and
	// streams their results.
	RefreshContext(ctx context.Context, id ...string) (<-chan subscription.Result, error)
}

// Connector is a transport to the OpenWrt host, such as a local shell or SSH.
type Connector interface {
	// Close releases the underlying transport.
	Close() error
	// Route returns the command prefix that selects the target host.
	Route() []string
	// PrepareRemote wraps arguments for execution on the target host.
	PrepareRemote(arguments []string) []string
	// ClearSymbols escapes value for safe use in a remote command.
	ClearSymbols(value string) string
	// Delimit returns the delimiter used when joining remote arguments.
	Delimit() string
}

// ConnectionDefault is a Connector that runs commands on the local host.
type ConnectionDefault struct {
	*connection.ConnectionDefault
}

// NewConnectionDefault returns a Connector that runs commands locally.
func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{connection.NewConnectionDefault()}
}

// ConnectionSSH is a Connector that runs commands on a host over SSH.
type ConnectionSSH struct {
	*connection.ConnectionSSH
}

// NewConnectionSSH returns an SSH Connector for user@address:port that
// authenticates with key.
func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{connection.NewConnectionSSH(user, address, port, key)}
}

// Config configures a Passwall.
type Config struct {
	// ConcurrencyLimit is the maximum number of simultaneous measurements or
	// subscription refreshes. Values of zero or less leave the default of 5
	// in place.
	ConcurrencyLimit int
}

// Passwall is a client for PassWall2 on an OpenWrt host. The zero value is not
// usable; create one with Open.
type Passwall struct {
	service      Operator
	test         Measurer
	subscription Updater

	connection Connector

	authentic bool
}

// Open returns a Passwall that manages PassWall2 on the host reached through
// connection.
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

// Close releases the connection used by the Passwall. The Passwall must not be
// used afterwards.
func (p *Passwall) Close() error {
	if !p.authentic {
		return ErrNotInitialized
	}

	return p.connection.Close()
}

// LeadNodeContext returns the node currently selected as the lead node.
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

// ChangeLeadNodeContext makes next the lead node. next must be a Node produced
// by this package, such as a node from AllNodesContext or one of the presets.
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

// AllNodesContext returns every node configured in PassWall2.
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

// AllSubscriptionsContext returns every subscription configured in PassWall2.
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

// PingContext measures the given nodes and streams one Node per measurement on
// the returned channel. Each delivered Node carries the measured status, delay,
// and HTTP code, and matches the identity of one of the nodes passed in. The
// channel is closed once every measurement has been delivered or ctx is done.
// At least one node is required, and every node must have been produced by this
// package.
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

// RefreshContext refreshes the given subscriptions and streams one Subscription
// per update on the returned channel. Each delivered Subscription carries the
// refresh status and error, and matches the identity of one of the
// subscriptions passed in. The channel is closed once every update has been
// delivered or ctx is done. At least one subscription is required, and every
// subscription must have been produced by this package.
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

// ToggleRunOnStartupContext enables or disables the PassWall2 service on
// startup.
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

// StartContext starts the PassWall2 service.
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

// StopContext stops the PassWall2 service.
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

// RestartContext restarts the PassWall2 service.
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
