//                        _
//   ___ ___  ____ _  __ (_)____ ___
//  (_-</ -_)/ __/| |/ // // __// -_)
// /___/\__//_/   |___//_/ \__/ \__/
//

package service

import (
	"context"
	"errors"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/initd"
	"passwallswitch/internal/pkg/go-openwrt/tools/connection"
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"strings"
)

var (
	ErrNotInitialized = errors.New("service: not initialized")

	ErrInvalidArgument = errors.New("service: invalid argument")
	ErrMalformedNode   = errors.New("malformed node")

	ErrCantConvert = errors.New("service: can't convert")
)

var (
	ErrOutOfMemory      = uci.ErrOutOfMemory
	ErrBadSyntax        = uci.ErrBadSyntax
	ErrPermissionDenied = uci.ErrPermissionDenied
	ErrDamagedFile      = uci.ErrDamagedFile
	ErrNotFound         = uci.ErrNotFound
)

type Configuerer interface {
	CommitContext(ctx context.Context, path ...string) error
	RevertContext(ctx context.Context, path ...string) error
	AddContext(ctx context.Context, tt string) (string, error)
	DeleteContext(ctx context.Context, path ...string) error
	SetContext(ctx context.Context, value string, path ...string) error
	AddListContext(ctx context.Context, value string, path ...string) error
	DeleteListContext(ctx context.Context, value string, path ...string) error
	ShowContext(ctx context.Context, path ...string) (uci.Config, error)
	GetContext(ctx context.Context, path ...string) ([]string, error)
}

type Controller interface {
	StartContext(ctx context.Context) error
	StopContext(ctx context.Context) error
	RestartContext(ctx context.Context) error
	EnableContext(ctx context.Context) error
	DisableContext(ctx context.Context) error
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

type Service struct {
	config  Configuerer
	control Controller

	connection Connector

	authentic bool
}

func Open(connection Connector) *Service {
	target := "passwall2"

	return &Service{
		config:  uci.Open(target, connection),
		control: initd.Open(target, connection),

		connection: connection,

		authentic: true,
	}
}

func (s *Service) Close() error {
	if !s.authentic {
		return ErrNotInitialized
	}

	return s.connection.Close()
}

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
