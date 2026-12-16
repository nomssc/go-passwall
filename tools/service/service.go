//                        _
//   ___ ___  ____ _  __ (_)____ ___
//  (_-</ -_)/ __/| |/ // // __// -_)
// /___/\__//_/   |___//_/ \__/ \__/

// Package service manages Passwall2 on an OpenWrt host. It reads and writes
// UCI configuration and controls the service through init.d.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nomssc/go-openwrt/initd"
	"github.com/nomssc/go-openwrt/tools/rpc"
	"github.com/nomssc/go-openwrt/uci"
	"golang.org/x/crypto/ssh"
)

const (
	target = "passwall2"
)

// ErrInvalidArgument, ErrMalformedID and ErrCantConvert are sentinel
// errors returned by this package.
var (
	// ErrInvalidArgument is returned when an argument is empty or otherwise
	// unusable.
	ErrInvalidArgument = errors.New("service: invalid argument")
	// ErrMalformedID is returned when a node ID is blank.
	ErrMalformedID = errors.New("malformed id")

	// ErrCantConvert is returned when UCI configuration cannot be mapped to a
	// Node or NodeList.
	ErrCantConvert = errors.New("service: can't convert")
)

// ErrOutOfMemory, ErrBadSyntax, ErrPermissionDenied, ErrDamagedFile and
// ErrNotFound are UCI errors re-exported by this package.
var (
	// ErrOutOfMemory is returned by UCI when the host is out of memory.
	ErrOutOfMemory = uci.ErrOutOfMemory
	// ErrBadSyntax is returned by UCI when the configuration has invalid
	// syntax.
	ErrBadSyntax = uci.ErrBadSyntax
	// ErrPermissionDenied is returned when a UCI operation is not permitted.
	ErrPermissionDenied = uci.ErrPermissionDenied
	// ErrDamagedFile is returned when a UCI configuration file is damaged.
	ErrDamagedFile = uci.ErrDamagedFile
	// ErrNotFound is returned when a UCI section or option does not exist.
	ErrNotFound = uci.ErrNotFound
)

// Configuerer is the subset of the UCI client used to read and modify
// Passwall2 configuration.
type Configuerer interface {
	// CommitContext persists pending changes below path.
	CommitContext(ctx context.Context, path ...string) error
	// RevertContext discards pending changes below path.
	RevertContext(ctx context.Context, path ...string) error
	// AddContext creates a new section of type tt and returns its ID.
	AddContext(ctx context.Context, tt string) (string, error)
	// DeleteContext removes the section or option at path.
	DeleteContext(ctx context.Context, path ...string) error
	// SetContext sets the option at path to value.
	SetContext(ctx context.Context, value string, path ...string) error
	// AddListContext appends value to the list option at path.
	AddListContext(ctx context.Context, value string, path ...string) error
	// DeleteListContext removes value from the list option at path.
	DeleteListContext(ctx context.Context, value string, path ...string) error
	// ShowContext returns the configuration below path.
	ShowContext(ctx context.Context, path ...string) (uci.Config, error)
	// GetContext returns the values of the option at path.
	GetContext(ctx context.Context, path ...string) ([]string, error)
}

// Controller is the subset of the init.d client used to control the Passwall2
// service.
type Controller interface {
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
		User: config.User,
		Host: config.Host,
		Port: config.Port,
		Auth: config.Auth,

		Callback: config.Callback,

		Timeout: config.Timeout,
	})
	if err != nil {
		return nil, err
	}

	return &SSH{SSH: r}, nil
}

// Service provides access to Passwall2 configuration and lifecycle on a host.
// The zero value is not usable; create one with [New].
type Service struct {
	config  Configuerer
	control Controller

	remote Caller
}

// New returns a Service that reads and writes Passwall2 configuration and
// controls the passwall2 init.d service on the host reached through the
// given caller. If no caller is provided, a default connection is used.
func New(remote ...Caller) *Service {
	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	return &Service{
		config:  uci.New(target, r),
		control: initd.New(target, r),

		remote: r,
	}
}

// Close releases the connection used by the Service. The Service must not be
// used afterwards.
func (s *Service) Close() error {
	err := s.remote.Close()
	if err != nil {
		return err
	}

	return nil
}

// LeadNode is a no Context variation of [Service.LeadNodeContext].
func (s *Service) LeadNode() (Node, error) {
	return s.LeadNodeContext(context.Background())
}

// LeadNodeContext returns the node currently selected as the lead node. When
// the lead node is set to direct connection, an empty Node is returned.
func (s *Service) LeadNodeContext(ctx context.Context) (Node, error) {
	path := []string{"@global[0]", "node"}

	list, err := s.config.GetContext(ctx, path...)
	if err != nil {
		return Node{}, err
	}

	id := strings.Join(list, "")

	switch id {
	case PresetDirect:
		return Node{}, nil
	default:
		config, err := s.config.ShowContext(ctx, id)
		if err != nil {
			return Node{}, err
		}

		sections := config.All()

		node, ok := toNode(sections)
		if !ok {
			return Node{}, ErrCantConvert
		}

		return node, nil
	}
}

// ChangeLeadNode is a no Context variation of [Service.ChangeLeadNodeContext].
func (s *Service) ChangeLeadNode(id string) error {
	return s.ChangeLeadNodeContext(context.Background(), id)
}

// ChangeLeadNodeContext makes the node with the given ID the lead node and
// restarts the service. Passing [PresetClose] clears the selection. If
// committing or restarting fails, the change is reverted and the service is
// restarted again. id must be a node ID produced by this package.
func (s *Service) ChangeLeadNodeContext(ctx context.Context, id string) (err error) {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedID)
	}

	path := []string{"@global[0]", "node"}

	switch id {
	case PresetClose:
		err := s.config.DeleteContext(ctx, path...)
		if err != nil {
			return err
		}
	case PresetDirect:
		fallthrough
	default:
		err := s.config.SetContext(ctx, id, path...)
		if err != nil {
			return err
		}
	}

	defer func() {
		if err != nil {
			e := s.revertChangesContext(context.WithoutCancel(ctx), path...)
			if e != nil {
				err = fmt.Errorf("%w ... revert stalled. %w", err, e)
			}
		}
	}()

	err = s.applyChangesContext(ctx, path...)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) applyChangesContext(ctx context.Context, path ...string) error {
	err := s.config.CommitContext(ctx, path...)
	if err != nil {
		return err
	}

	err = s.control.RestartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) revertChangesContext(ctx context.Context, path ...string) error {
	err := s.config.RevertContext(ctx, path...)
	if err != nil {
		return err
	}

	err = s.control.RestartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// AllNodes is a no Context variation of [Service.AllNodesContext].
func (s *Service) AllNodes() (NodeList, error) {
	return s.AllNodesContext(context.Background())
}

// AllNodesContext returns every node defined in the Passwall2 configuration.
// It returns [ErrCantConvert] when the configuration holds no nodes.
func (s *Service) AllNodesContext(ctx context.Context) (NodeList, error) {
	config, err := s.config.ShowContext(ctx)
	if err != nil {
		return NodeList{}, err
	}

	nodes, ok := toNodeList(config)
	if !ok {
		return NodeList{}, ErrCantConvert
	}

	return nodes, nil
}

// AllSubscriptions is a no Context variation of [Service.AllSubscriptionsContext].
func (s *Service) AllSubscriptions() (SubscriptionList, error) {
	return s.AllSubscriptionsContext(context.Background())
}

// AllSubscriptionsContext returns every subscription defined in the Passwall2
// configuration. It returns [ErrCantConvert] when the configuration holds no
// subscriptions.
func (s *Service) AllSubscriptionsContext(ctx context.Context) (SubscriptionList, error) {
	config, err := s.config.ShowContext(ctx)
	if err != nil {
		return SubscriptionList{}, err
	}

	subscriptions, ok := toSubscriptionList(config)
	if !ok {
		return SubscriptionList{}, ErrCantConvert
	}

	return subscriptions, nil
}

// Start is a no Context variation of [Service.StartContext].
func (s *Service) Start() error {
	return s.StartContext(context.Background())
}

// StartContext starts the Passwall2 service.
func (s *Service) StartContext(ctx context.Context) error {
	err := s.control.StartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Stop is a no Context variation of [Service.StopContext].
func (s *Service) Stop() error {
	return s.StopContext(context.Background())
}

// StopContext stops the Passwall2 service.
func (s *Service) StopContext(ctx context.Context) error {
	err := s.control.StopContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Restart is a no Context variation of [Service.RestartContext].
func (s *Service) Restart() error {
	return s.RestartContext(context.Background())
}

// RestartContext restarts the Passwall2 service.
func (s *Service) RestartContext(ctx context.Context) error {
	err := s.control.RestartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Enable is a no Context variation of [Service.EnableContext].
func (s *Service) Enable() error {
	return s.EnableContext(context.Background())
}

// EnableContext enables the Passwall2 service to run on startup.
func (s *Service) EnableContext(ctx context.Context) error {
	err := s.control.EnableContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// Disable is a no Context variation of [Service.DisableContext].
func (s *Service) Disable() error {
	return s.DisableContext(context.Background())
}

// DisableContext prevents the Passwall2 service from running on startup.
func (s *Service) DisableContext(ctx context.Context) error {
	err := s.control.DisableContext(ctx)
	if err != nil {
		return err
	}

	return nil
}
