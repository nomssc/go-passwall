//              __                  _       __   _
//   ___ __ __ / /   ___ ____ ____ (_)___  / /_ (_)___   ___
//  (_-</ // // _ \ (_-</ __// __// // _ \/ __// // _ \ / _ \
// /___/\_,_//_.__//___/\__//_/  /_// .__/\__//_/ \___//_//_/
//                                 /_/

// Package subscription refreshes PassWall2 subscriptions by running the
// subscribe.lua script on the target host.
package subscription

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-passwall/tools/subscription/internal/invocation"
	"slices"
	"strings"
	"sync"

	"github.com/nomssc/go-openwrt/tools/connection"
)

var (
	// ErrNotInitialized is returned when a Subscription is used without
	// having been constructed by Open.
	ErrNotInitialized = errors.New("subscription: not initialized")

	// ErrInvalidArgument is returned when an argument is empty or otherwise
	// unusable.
	ErrInvalidArgument = errors.New("subscription: invalid argument")
	// ErrMalformedID is returned when a subscription ID is blank.
	ErrMalformedID = errors.New("malformed id")

	// ErrBrokenCommand is returned when the built command line is incomplete.
	ErrBrokenCommand = errors.New("subscription: broken command")

	// ErrNotInstalled is returned when lua or the script is missing on the
	// host.
	ErrNotInstalled = errors.New("subscription: not installed")
	// ErrConnectionUnavailable is returned when the host cannot be reached.
	ErrConnectionUnavailable = errors.New("subscription: connection unavailable")
)

// Invoker runs a command on the target host and returns its exit code and any
// error.
type Invoker interface {
	ProcessContext(ctx context.Context, command string, arguments ...string) (int, error)
}

// Connector is a transport to the OpenWrt host, such as a local shell or SSH.
type Connector interface {
	// Close releases the underlying transport.
	Close() error
	// Route returns the command prefix that selects the target host.
	Route() []string
	// PrepareRemote wraps arguments for execution on the target host.
	PrepareRemote(arguments []string) []string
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

// Config configures a Subscription.
type Config struct {
	// ConcurrencyLimit is the maximum number of simultaneous refreshes.
	// Values of zero or less leave the default of 5 in place.
	ConcurrencyLimit int
}

// Subscription refreshes PassWall2 subscription entries on a host. The zero
// value is not usable; create one with Open.
type Subscription struct {
	limit int

	invocation Invoker

	connection Connector

	binary    string
	script    string
	authentic bool
}

// Open returns a Subscription that runs PassWall2's subscribe.lua script on
// the host reached through connection.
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

// Close releases the connection used by the Subscription. The Subscription
// must not be used afterwards.
func (s *Subscription) Close() error {
	if !s.authentic {
		return ErrNotInitialized
	}

	return s.connection.Close()
}

// RefreshContext updates the subscriptions with the given IDs and streams one
// Result per subscription on the returned channel. The channel is closed once
// every update has been delivered or ctx is done. At most
// Config.ConcurrencyLimit updates run at once. At least one ID is required.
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
