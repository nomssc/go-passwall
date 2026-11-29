//                        _
//   ___ ___  ____ _  __ (_)____ ___
//  (_-</ -_)/ __/| |/ // // __// -_)
// /___/\__//_/   |___//_/ \__/ \__/
//

// Package service manages PassWall2 on an OpenWrt host. It reads and writes
// PassWall2's UCI configuration and controls the passwall2 service through
// init.d.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nomssc/go-openwrt/initd"
	"github.com/nomssc/go-openwrt/tools/connection"
	"github.com/nomssc/go-openwrt/uci"
)

var (
	// ErrNotInitialized is returned when a Service is used without having
	// been constructed by Open.
	ErrNotInitialized = errors.New("service: not initialized")

	// ErrInvalidArgument is returned when an argument is empty or otherwise
	// unusable.
	ErrInvalidArgument = errors.New("service: invalid argument")
	// ErrMalformedNode is returned when a Node was not produced by this
	// package.
	ErrMalformedNode = errors.New("malformed node")

	// ErrCantConvert is returned when UCI configuration cannot be mapped to a
	// Node or NodeList.
	ErrCantConvert = errors.New("service: can't convert")
)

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
// PassWall2 configuration.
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

// Controller is the subset of the init.d client used to control the PassWall2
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

// Service provides access to PassWall2 configuration and lifecycle on a host.
// The zero value is not usable; create one with Open.
type Service struct {
	config  Configuerer
	control Controller

	connection Connector

	authentic bool
}

// Open returns a Service that reads and writes PassWall2 configuration and
// controls the passwall2 init.d service on the host reached through
// connection.
func Open(connection Connector) *Service {
	target := "passwall2"

	return &Service{
		config:  uci.Open(target, connection),
		control: initd.Open(target, connection),

		connection: connection,

		authentic: true,
	}
}

// Close releases the connection used by the Service. The Service must not be
// used afterwards.
func (s *Service) Close() error {
	if !s.authentic {
		return ErrNotInitialized
	}

	return s.connection.Close()
}

// LeadNodeContext returns the node currently selected as the lead node.
// Selecting PresetDirect is reported as PresetDirect.
func (s *Service) LeadNodeContext(ctx context.Context) (Node, error) {
	if !s.authentic {
		return Node{}, ErrNotInitialized
	}

	path := []string{"@global[0]", "node"}

	list, err := s.config.GetContext(ctx, path...)
	if err != nil {
		return Node{}, err
	}

	id := strings.Join(list, "")

	switch id {
	case PresetDirect.id:
		return PresetDirect, nil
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

// ChangeLeadNodeContext makes next the lead node and restarts the service.
// Passing PresetClose clears the selection. If committing or restarting
// fails, the change is reverted and the service is restarted again. next must
// be a Node produced by this package.
func (s *Service) ChangeLeadNodeContext(ctx context.Context, next Node) (err error) {
	if !s.authentic {
		return ErrNotInitialized
	}

	if !next.authentic {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedNode)
	}

	path := []string{"@global[0]", "node"}

	switch next {
	case PresetClose:
		err := s.config.DeleteContext(ctx, path...)
		if err != nil {
			return err
		}
	case PresetDirect:
		fallthrough
	default:
		err := s.config.SetContext(ctx, next.ID(), path...)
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

// AllNodesContext returns every node defined in the PassWall2 configuration.
// It returns ErrCantConvert when the configuration holds no nodes.
func (s *Service) AllNodesContext(ctx context.Context) (NodeList, error) {
	if !s.authentic {
		return NodeList{}, ErrNotInitialized
	}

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

// AllSubscriptionsContext returns every subscription defined in the PassWall2
// configuration. It returns ErrCantConvert when the configuration holds no
// subscriptions.
func (s *Service) AllSubscriptionsContext(ctx context.Context) (SubscriptionList, error) {
	if !s.authentic {
		return SubscriptionList{}, ErrNotInitialized
	}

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

// StartContext starts the PassWall2 service.
func (s *Service) StartContext(ctx context.Context) error {
	if !s.authentic {
		return ErrNotInitialized
	}

	err := s.control.StartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// StopContext stops the PassWall2 service.
func (s *Service) StopContext(ctx context.Context) error {
	if !s.authentic {
		return ErrNotInitialized
	}

	err := s.control.StopContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// RestartContext restarts the PassWall2 service.
func (s *Service) RestartContext(ctx context.Context) error {
	if !s.authentic {
		return ErrNotInitialized
	}

	err := s.control.RestartContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// EnableContext enables the PassWall2 service to run on startup.
func (s *Service) EnableContext(ctx context.Context) error {
	if !s.authentic {
		return ErrNotInitialized
	}

	err := s.control.EnableContext(ctx)
	if err != nil {
		return err
	}

	return nil
}

// DisableContext prevents the PassWall2 service from running on startup.
func (s *Service) DisableContext(ctx context.Context) error {
	if !s.authentic {
		return ErrNotInitialized
	}

	err := s.control.DisableContext(ctx)
	if err != nil {
		return err
	}

	return nil
}
