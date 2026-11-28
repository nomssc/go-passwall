//              __                  _       __   _
//   ___ __ __ / /   ___ ____ ____ (_)___  / /_ (_)___   ___
//  (_-</ // // _ \ (_-</ __// __// // _ \/ __// // _ \ / _ \
// /___/\_,_//_.__//___/\__//_/  /_// .__/\__//_/ \___//_//_/
//                                 /_/

package subscription

import (
	"context"
	"errors"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/tools/connection"
	"github.com/nomssc/go-passwall/tools/subscription/internal/invocation"
	"slices"
	"strings"
	"sync"
)

var (
	ErrNotInitialized = errors.New("subscription: not initialized")

	ErrInvalidArgument = errors.New("subscription: invalid argument")
	ErrMalformedID     = errors.New("malformed id")

	ErrBrokenCommand = errors.New("subscription: broken command")

	ErrNotInstalled          = errors.New("subscription: not installed")
	ErrConnectionUnavailable = errors.New("subscription: connection unavailable")
)

type Invoker interface {
	ProcessContext(ctx context.Context, command string, arguments ...string) (int, error)
}

type Connector interface {
	Close() error
	Route() []string
	PrepareRemote(arguments []string) []string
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

type Subscription struct {
	limit int

	invocation Invoker

	connection Connector

	binary    string
	script    string
	authentic bool
}

func Open(connection Connector, config ...Config) *Subscription {
	subscription := &Subscription{
		limit: 5,

		invocation: invocation.New(),

		connection: connection,

		binary:    "lua",
		script:    "/usr/share/passwall2/subscribe.lua",
		authentic: true,
	}

	if len(config) > 0 {
		if config[0].ConcurrencyLimit > 0 {
			subscription.limit = config[0].ConcurrencyLimit
		}
	}

	return subscription
}

func (s *Subscription) Close() error {
	if !s.authentic {
		return ErrNotInitialized
	}

	return s.connection.Close()
}

func (s *Subscription) RefreshContext(ctx context.Context, id ...string) (<-chan Result, error) {
	if !s.authentic {
		return nil, ErrNotInitialized
	}

	if len(id) == 0 {
		return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedID)
	}

	for _, i := range id {
		if strings.TrimSpace(i) == "" {
			return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedID)
		}
	}

	switch len(id) {
	case 1:
		return s.refreshSingleContext(ctx, id[0])
	default:
		return s.refreshMultipleContext(ctx, id...)
	}
}

func (s *Subscription) refreshSingleContext(ctx context.Context, id string) (<-chan Result, error) {
	credentials := s.connection.Route()

	remote := s.connection.PrepareRemote([]string{
		s.binary,
		s.script,
		"start",
		id,
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return nil, ErrBrokenCommand
	}

	out := make(chan Result, 1)

	go func() {
		defer close(out)

		out <- s.startContext(ctx, command, id)
	}()

	return out, nil
}

func (s *Subscription) refreshMultipleContext(ctx context.Context, ids ...string) (<-chan Result, error) {
	credentials := s.connection.Route()

	remote := s.connection.PrepareRemote([]string{
		s.binary,
		s.script,
		"start",
	})

	command := make([]string, 0, len(credentials)+len(remote)+1)
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return nil, ErrBrokenCommand
	}

	out := make(chan Result, len(ids))

	go func() {
		defer close(out)

		var wg sync.WaitGroup

		rl := make(chan struct{}, s.limit)

		for _, i := range ids {
			wg.Add(1)

			go func() {
				defer wg.Done()

				command := slices.Clone(command)
				command = append(command, s.connection.PrepareRemote([]string{i})...)

				select {
				case <-ctx.Done():
					return
				case rl <- struct{}{}:
				}

				defer func() { <-rl }()

				out <- s.startContext(ctx, command, i)
			}()
		}

		wg.Wait()
	}()

	return out, nil
}

func (s *Subscription) startContext(ctx context.Context, command []string, id string) Result {
	code, err := s.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		result := Result{
			subscription: id,

			status: StatusFailure,
		}

		switch code {
		case 127:
			result.error = ErrNotInstalled

			return result
		case 255:
			result.error = ErrConnectionUnavailable

			return result
		}

		result.error = fmt.Errorf("subscription: %w", err)

		return result
	}

	return Result{
		subscription: id,

		status: StatusOK,
		error:  nil,
	}
}
