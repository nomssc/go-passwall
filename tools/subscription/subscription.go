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
	"time"

	"github.com/nomssc/go-openwrt/tools/rpc"
	"github.com/nomssc/go-openwrt/tools/validation"
	"golang.org/x/crypto/ssh"
)

const (
	module        = "passwall-subscription"
	restartSettle = 5 * time.Second
)

// Config configures refresh execution for a [Subscription]. The zero value is
// usable and selects the default values.
type Config struct {
	// RestartSettle is how long a refresh waits for the background Passwall2
	// restart triggered by subscribe.lua to settle before reporting success.
	// Non-positive values use the default.
	RestartSettle time.Duration
}

func (c Config) restartSettle() time.Duration {
	if c.RestartSettle <= 0 {
		return restartSettle
	}

	return c.RestartSettle
}

// lock serializes subscribe.lua invocations across all Subscription
// instances in the process because the script and Passwall2 use shared locks.
var lock = make(chan struct{}, 1)

var (
	// ErrArgumentsMalformed is returned when an argument is empty or otherwise
	// unusable.
	ErrArgumentsMalformed = errors.New("arguments are malformed")
	// ErrUtilityNotInstalled is returned when lua or the script is missing on
	// the host.
	ErrUtilityNotInstalled = errors.New("utility is not installed")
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

// Subscription refreshes Passwall2 subscription entries on a host. The zero
// value is not usable; create one with [New] or [NewWithConfig].
type Subscription struct {
	remote Caller
	config Config
}

// New returns a Subscription that runs Passwall2's subscribe.lua script on the
// host reached through the given caller using the default configuration. If no
// caller is provided, a default connection is used.
func New(remote ...Caller) *Subscription {
	return NewWithConfig(Config{}, remote...)
}

// NewWithConfig returns a Subscription configured with config that runs
// Passwall2's subscribe.lua script on the host reached through the given
// caller. If no caller is provided, a default connection is used.
func NewWithConfig(config Config, remote ...Caller) *Subscription {
	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	return &Subscription{
		remote: r,
		config: config,
	}
}

// Close releases the connection used by the Subscription. The Subscription
// must not be used afterwards.
func (s *Subscription) Close() error {
	return s.remote.Close()
}

// Refresh is a no Context variation of [Subscription.RefreshContext].
func (s *Subscription) Refresh(id ...string) (<-chan Result, error) {
	return s.RefreshContext(context.Background(), id...)
}

// RefreshContext updates the subscriptions with the given IDs and streams one
// Result per subscription on the returned channel. The channel is closed once
// every update has been delivered or ctx is done. Refreshes run one at a time
// because subscribe.lua shares a global lock and restarts Passwall2 in the
// background; a successful Result is delivered only after
// [Config.RestartSettle] elapses. At least one ID is required.
func (s *Subscription) RefreshContext(ctx context.Context, id ...string) (<-chan Result, error) {
	const (
		binary = "lua"
		script = "/usr/share/passwall2/subscribe.lua"
	)

	if len(id) == 0 {
		return nil, fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	for _, i := range id {
		if !validation.IsValidSection(i) {
			return nil, fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
		}
	}

	out := make(chan Result, len(id))

	go func() {
		defer close(out)

		select {
		case lock <- struct{}{}:
		case <-ctx.Done():
			return
		}
		defer func() { <-lock }()

		emit := func(result Result) {
			select {
			case <-ctx.Done():
				return
			default:
			}

			select {
			case out <- result:
			case <-ctx.Done():
			}
		}

		for _, i := range id {
			select {
			case <-ctx.Done():
				return
			default:
			}

			_, err := s.remote.QueryContext(
				ctx,
				binary,
				[]string{
					script,
					"start",
					i,
				})
			if err != nil {
				emit(Result{
					subscription: i,

					status: StatusFailure,
					error:  wrapError(err),
				})

				continue
			}

			timer := time.NewTimer(s.config.restartSettle())

			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}

			emit(Result{
				subscription: i,

				status: StatusOK,
				error:  nil,
			})
		}
	}()

	return out, nil
}

func wrapError(err error) error {
	switch {
	case errors.Is(err, rpc.ErrUtilityNotInstalled):
		return fmt.Errorf("%s: %w", module, ErrUtilityNotInstalled)
	default:
		return err
	}
}
