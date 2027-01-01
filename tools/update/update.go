//              __                  _
//   ___ __ __ / /   ___ ____ ____ (_)__ _  __ __
//  (_-</ // // _ \ (_-</ __// __// // _ \/ // // _ \
// /___/\_,_//_.__//___/\__//_/  /_// .__/\_,_//_//_/

// Package update refreshes Passwall2 subscriptions by running the
// subscribe.lua script on the target host.
package update

import (
	"context"
	"errors"
	"fmt"
	"time"

	openwrtrpc "github.com/nomssc/go-openwrt/tools/rpc"
	openwrtvalidation "github.com/nomssc/go-openwrt/tools/validation"
	openwrterrors "github.com/nomssc/go-passwall/internal/errors"
)

const (
	module = "passwall-update"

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

var (
	// ErrArgumentsMalformed is returned when an argument is empty or otherwise
	// unusable.
	ErrArgumentsMalformed = openwrterrors.ErrArgumentsMalformed
	// ErrUtilityNotInstalled is returned when lua or the script is missing on
	// the host.
	ErrUtilityNotInstalled = openwrterrors.ErrUtilityNotInstalled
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
type SSHConfig = openwrtrpc.SSHConfig

// SSH is a [Caller] that runs uci commands over an SSH connection. It is safe
// for concurrent use and must be closed with [rpc.SSH.Close] when no longer
// needed.
type SSH = openwrtrpc.SSH

// NewSSH connects to an OpenWrt device over SSH and returns a caller bound to
// it. The caller must be closed when no longer needed.
func NewSSH(config SSHConfig) (*SSH, error) {
	return openwrtrpc.NewSSH(config)
}

// Subscription refreshes Passwall2 subscription entries on a host. The zero
// value is not usable; create one with [New] or [NewWithConfig].
type Subscription struct {
	config Config

	call Caller
}

// New returns a Subscription that runs Passwall2's subscribe.lua script on the
// host reached through the given caller using the default configuration. If no
// caller is provided, a default connection is used.
func New(call ...Caller) *Subscription {
	return NewWithConfig(Config{}, call...)
}

// NewWithConfig returns a Subscription configured with config that runs
// Passwall2's subscribe.lua script on the host reached through the given
// caller. If no caller is provided, a default connection is used.
func NewWithConfig(config Config, call ...Caller) *Subscription {
	var c Caller

	if len(call) != 0 {
		c = call[0]
	}

	if c == nil {
		c = openwrtrpc.NewDefault()
	}

	return &Subscription{
		config: config,

		call: c,
	}
}

// Close releases the connection used by the Subscription. The Subscription
// must not be used afterwards.
func (s *Subscription) Close() error {
	return s.call.Close()
}

// Update is a no Context variation of [Subscription.RefreshContext].
func (s *Subscription) Update(id string) error {
	return s.UpdateContext(context.Background(), id)
}

// RefreshContext updates the subscription with the given ID. It returns nil
// after [Config.RestartSettle] elapses on success.
func (s *Subscription) UpdateContext(ctx context.Context, id string) error {
	const (
		binary = "lua"
		script = "/usr/share/passwall2/subscribe.lua"
	)

	if !openwrtvalidation.IsValidSection(id) {
		return fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	_, err := s.call.QueryContext(
		ctx,
		binary,
		[]string{
			script,
			"start",
			id,
		})
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return wrapError(err)
	}

	timer := time.NewTimer(s.config.restartSettle())
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}

	return nil
}

func wrapError(err error) error {
	switch {
	case errors.Is(err, openwrtrpc.ErrUtilityNotInstalled):
		return fmt.Errorf("%s: %w", module, ErrUtilityNotInstalled)
	default:
		return err
	}
}
