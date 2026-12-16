//              __                  _       __   _
//   ___ __ __ / /   ___ ____ ____ (_)___  / /_ (_)___   ___
//  (_-</ // // _ \ (_-</ __// __// // _ \/ __// // _ \ / _ \
// /___/\_,_//_.__//___/\__//_/  /_// .__/\__//_/ \___//_//_/

// Package subscription refreshes Passwall2 subscriptions by running the
// subscribe.lua script on the target host.
package subscription

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/nomssc/go-openwrt/tools/rpc"
	"github.com/nomssc/go-openwrt/tools/validation"
	"golang.org/x/crypto/ssh"
)

const (
	limit  = 10
	binary = "lua"
	script = "/usr/share/passwall2/subscribe.lua"
)

var (
	// ErrInvalidArgument is returned when an argument is empty or otherwise
	// unusable.
	ErrInvalidArgument = errors.New("subscription: invalid argument")
	// ErrMalformedID is returned when a subscription ID is blank.
	ErrMalformedID = errors.New("malformed id")

	// ErrNotInstalled is returned when lua or the script is missing on the
	// host.
	ErrNotInstalled = errors.New("subscription: not installed")
	// ErrConnectionUnavailable is returned when the host cannot be reached.
	ErrConnectionUnavailable = errors.New("subscription: connection unavailable")
)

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

// Subscription refreshes Passwall2 subscription entries on a host. The zero
// value is not usable; create one with [New].
type Subscription struct {
	remote Caller
}

// New returns a Subscription that runs Passwall2's subscribe.lua script on
// the host reached through the given caller. If no caller is provided, a
// default connection is used.
func New(remote ...Caller) *Subscription {
	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	return &Subscription{
		remote: r,
	}
}

// Close releases the connection used by the Subscription. The Subscription
// must not be used afterwards.
func (s *Subscription) Close() error {
	err := s.remote.Close()
	if err != nil {
		return err
	}

	return nil
}

// Refresh is a no Context variation of [Subscription.RefreshContext].
func (s *Subscription) Refresh(id ...string) (<-chan Result, error) {
	return s.RefreshContext(context.Background(), id...)
}

// RefreshContext updates the subscriptions with the given IDs and streams one
// Result per subscription on the returned channel. The channel is closed once
// every update has been delivered or ctx is done. At least one ID is required.
func (s *Subscription) RefreshContext(ctx context.Context, id ...string) (<-chan Result, error) {
	if len(id) == 0 {
		return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedID)
	}

	for _, i := range id {
		if !validation.IsValidSection(i) {
			return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedID)
		}
	}

	out := make(chan Result, len(id))

	go func() {
		defer close(out)

		var wg sync.WaitGroup

		rl := make(chan struct{}, limit)

		for _, i := range id {
			wg.Add(1)

			go func() {
				defer wg.Done()

				select {
				case <-ctx.Done():
					return
				case rl <- struct{}{}:
				}

				defer func() { <-rl }()

				_, err := s.remote.QueryContext(
					ctx,
					binary,
					[]string{
						script,
						"start",
						i,
					})
				if err != nil {
					out <- Result{
						subscription: i,

						status: StatusFailure,
						error:  fmt.Errorf("subscription: %w", err),
					}
				}

				out <- Result{
					subscription: i,

					status: StatusOK,
					error:  nil,
				}
			}()
		}

		wg.Wait()
	}()

	return out, nil
}
