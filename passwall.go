//                                  ____
//    ___  ___ ____ ____    _____ _/ / /
//   / _ \/ _ `(_-<(_-< |/|/ / _ `/ / /
//  / .__/\_,_/___/___/__,__/\_,_/_/_/
// /_/

// Package go-passwall provides a Go client for Passwall2, the proxy service for
// OpenWrt. A [Passwall] talks to a router remotely or runs commands locally, and
// exposes nodes, subscriptions, reachability measurements, and service
// lifecycle control.
package gopasswall

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nomssc/go-passwall/service/servicev1"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"
	"golang.org/x/crypto/ssh"

	"github.com/nomssc/go-openwrt/tools/rpc"
)

const module = "go-passwall"

// ErrArgumentsMalformed, ErrMemoryRanDry, ErrPermissionsMissed,
// ErrContentsDamaged, ErrPathNotFound and ErrUtilityNotInstalled are sentinel
// errors returned by this package.
var (
	// ErrArgumentsMalformed is returned when an argument is empty or otherwise
	// unusable.
	ErrArgumentsMalformed = servicev1.ErrArgumentsMalformed
	// ErrMemoryRanDry is returned when the host is out of memory.
	ErrMemoryRanDry = servicev1.ErrMemoryRanDry
	// ErrPermissionsMissed is returned when an operation is not permitted.
	ErrPermissionsMissed = servicev1.ErrPermissionsMissed
	// ErrContentsDamaged is returned when a Passwall2 configuration cannot be
	// read or parsed.
	ErrContentsDamaged = servicev1.ErrContentsDamaged
	// ErrPathNotFound is returned when a node, subscription, or option does not
	// exist.
	ErrPathNotFound = servicev1.ErrPathNotFound
	// ErrUtilityNotInstalled is returned when a required utility is missing.
	ErrUtilityNotInstalled = servicev1.ErrUtilityNotInstalled
)

var (
	// ErrTimedOut is returned when a node fails its reachability test.
	ErrTimedOut = test.ErrTimedOut
)

// Operator is the configuration and lifecycle backend used by Passwall.
type Operator interface {
	// LeadNode returns the currently selected lead node.
	LeadNode() (servicev1.Node, error)
	// LeadNodeContext returns the currently selected lead node.
	LeadNodeContext(ctx context.Context) (servicev1.Node, error)
	// ChangeLeadNode selects the node with the given ID as the lead node.
	ChangeLeadNode(id string) error
	// ChangeLeadNodeContext selects next as the lead node.
	ChangeLeadNodeContext(ctx context.Context, id string) (err error)
	// AllNodes returns every configured node.
	AllNodes() (servicev1.NodeList, error)
	// AllNodesContext returns every configured node.
	AllNodesContext(ctx context.Context) (servicev1.NodeList, error)
	// AllSubscriptions returns every configured subscription.
	AllSubscriptions() (servicev1.SubscriptionList, error)
	// AllSubscriptionsContext returns every configured subscription.
	AllSubscriptionsContext(ctx context.Context) (servicev1.SubscriptionList, error)
	// Start starts the servicev1.
	Start() error
	// StartContext starts the servicev1.
	StartContext(ctx context.Context) error
	// Stop stops the servicev1.
	Stop() error
	// StopContext stops the servicev1.
	StopContext(ctx context.Context) error
	// Restart restarts the servicev1.
	Restart() error
	// RestartContext restarts the servicev1.
	RestartContext(ctx context.Context) error
	// Enable enables the service to run on startup.
	Enable() error
	// EnableContext enables the service to run on startup.
	EnableContext(ctx context.Context) error
	// Disable prevents the service from running on startup.
	Disable() error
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

// Caller runs an external command and returns its trimmed standard output.
// QueryContext must stop the command and wrap [context.Context.Err] when ctx is
// done. Implementations must be safe for concurrent use.
type Caller interface {
	Query(command string, arguments []string) (string, error)
	QueryContext(ctx context.Context, command string, arguments []string) (string, error)
	Close() error
}

// SSHConfig configures an [SSH] caller.
type SSHConfig struct {
	// User is the remote login name.
	User string
	// Host is the remote host or IP address.
	Host string
	// Port is the remote TCP port.
	Port string
	// Auth lists the authentication methods offered to the server.
	Auth []ssh.AuthMethod
	// Callback verifies the server host key. It must not be nil.
	Callback ssh.HostKeyCallback
	// Timeout bounds the initial TCP dial.
	Timeout time.Duration
}

// SSH is a [Caller] that runs uci commands over an SSH connection. It is safe
// for concurrent use and must be closed with [rpc.SSH.Close] when no longer
// needed.
type SSH struct {
	*rpc.SSH
}

// NewSSH connects to an OpenWrt device over SSH and returns a caller bound to
// it. The caller must be closed when no longer needed.
func NewSSH(config SSHConfig) (*SSH, error) {
	r, err := rpc.NewSSH(rpc.SSHConfig{
		User:     config.User,
		Host:     config.Host,
		Port:     config.Port,
		Auth:     config.Auth,
		Callback: config.Callback,
		Timeout:  config.Timeout,
	})
	if err != nil {
		return nil, err
	}

	return &SSH{SSH: r}, nil
}

// Config configures [Passwall] components. The zero value is usable and
// selects the default values.
type Config struct {
	// Test configures node reachability measurements.
	Test test.Config
	// Subscription configures subscription refreshes.
	Subscription subscription.Config
}

// Passwall is a client for Passwall2 on an OpenWrt host. The zero value is not
// usable; create one with [New] or [NewWithConfig].
type Passwall struct {
	service      Operator
	test         Measurer
	subscription Updater

	remote Caller
}

// New returns a Passwall that manages Passwall2 on the host reached through
// the given caller using the default configuration. If no caller is provided,
// a default connection is used.
func New(remote ...Caller) *Passwall {
	return NewWithConfig(Config{}, remote...)
}

// NewWithConfig returns a Passwall configured with config that manages
// Passwall2 on the host reached through the given caller. If no caller is
// provided, a default connection is used.
func NewWithConfig(config Config, remote ...Caller) *Passwall {
	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	return &Passwall{
		service:      servicev1.New(r),
		test:         test.NewWithConfig(config.Test, r),
		subscription: subscription.NewWithConfig(config.Subscription, r),

		remote: r,
	}
}

// Close releases the connection used by the Passwall. The Passwall must not be
// used afterwards.
func (p *Passwall) Close() error {
	return p.remote.Close()
}

// LeadNode is a no Context variation of [Passwall.LeadNodeContext].
func (p *Passwall) LeadNode() (Node, error) {
	return p.LeadNodeContext(context.Background())
}

// ChangeLeadNode is a no Context variation of [Passwall.ChangeLeadNodeContext].
func (p *Passwall) ChangeLeadNode(id string) error {
	return p.ChangeLeadNodeContext(context.Background(), id)
}

// LeadNodeContext returns the node currently selected as the lead node. When
// the lead node is set to direct connection, an empty Node is returned.
func (p *Passwall) LeadNodeContext(ctx context.Context) (Node, error) {
	node, err := p.service.LeadNodeContext(ctx)
	if err != nil {
		return Node{}, err
	}

	switch node.ID() {
	case PresetNodeDirect:
		return Node{}, nil
	default:
		return toNode(node), nil
	}
}

// ChangeLeadNodeContext makes the node with the given ID the lead node. id
// must be a node ID produced by this package, such as a node from
// AllNodesContext or one of the presets.
func (p *Passwall) ChangeLeadNodeContext(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	err := p.service.ChangeLeadNodeContext(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

// AllNodes is a no Context variation of [Passwall.AllNodesContext].
func (p *Passwall) AllNodes() (NodeList, error) {
	return p.AllNodesContext(context.Background())
}

// AllNodesContext returns every node configured in Passwall2.
func (p *Passwall) AllNodesContext(ctx context.Context) (NodeList, error) {
	nodes, err := p.service.AllNodesContext(ctx)
	if err != nil {
		return NodeList{}, err
	}

	return toNodeList(nodes), nil
}

// AllSubscriptions is a no Context variation of [Passwall.AllSubscriptionsContext].
func (p *Passwall) AllSubscriptions() (SubscriptionList, error) {
	return p.AllSubscriptionsContext(context.Background())
}

// AllSubscriptionsContext returns every subscription configured in Passwall2.
func (p *Passwall) AllSubscriptionsContext(ctx context.Context) (SubscriptionList, error) {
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
	if len(node) == 0 {
		return nil, fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	ids := make([]string, 0, len(node))
	mem := make(map[string]Node, len(node))

	for _, n := range node {
		id := n.ID()

		ids = append(ids, id)
		mem[id] = n
	}

	states, err := p.test.PingURLContext(ctx, ids...)
	if err != nil {
		return nil, err
	}
	if states == nil {
		return nil, fmt.Errorf("%s: states channel is unusable", module)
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
	if len(subscription) == 0 {
		return nil, fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	ids := make([]string, 0, len(subscription))
	mem := make(map[string]Subscription, len(subscription))

	for _, s := range subscription {
		id := s.ID()

		ids = append(ids, id)
		mem[id] = s
	}

	results, err := p.subscription.RefreshContext(ctx, ids...)
	if err != nil {
		return nil, err
	}
	if results == nil {
		return nil, fmt.Errorf("%s: results channel is unusable", module)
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

// ToggleRunOnStartupContext enables or disables the Passwall2 service on
// startup.
func (p *Passwall) ToggleRunOnStartupContext(ctx context.Context, on bool) error {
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

// Start is a no Context variation of [Passwall.StartContext].
func (p *Passwall) Start() error {
	return p.StartContext(context.Background())
}

// StartContext starts the Passwall2 servicev1.
func (p *Passwall) StartContext(ctx context.Context) error {
	err := p.service.StartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Stop is a no Context variation of [Passwall.StopContext].
func (p *Passwall) Stop() error {
	return p.StopContext(context.Background())
}

// StopContext stops the Passwall2 servicev1.
func (p *Passwall) StopContext(ctx context.Context) error {
	err := p.service.StopContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Restart is a no Context variation of [Passwall.RestartContext].
func (p *Passwall) Restart() error {
	return p.RestartContext(context.Background())
}

// RestartContext restarts the Passwall2 servicev1.
func (p *Passwall) RestartContext(ctx context.Context) error {
	err := p.service.RestartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}
