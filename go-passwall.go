//   _________      ___  ___   _________      _____   __   __
//  / ___/ __ \____/ _ \/ _ | / __/ __/ | /| / / _ | / /  / /
// / (_ / /_/ /___/ ___/ __ |_\ \_\ \ | |/ |/ / __ |/ /__/ /__
// \___/\____/   /_/  /_/ |_/___/___/ |__/|__/_/ |_/____/____/

// Package gopasswall extends Passwall2 service components with capabilities
// such as node reachability testing and subscription refreshing.
package gopasswall

import (
	"context"

	openwrtrpc "github.com/nomssc/go-openwrt/tools/rpc"
	openwrterrors "github.com/nomssc/go-passwall/internal/errors"
	passwallapp "github.com/nomssc/go-passwall/tools/app"
	passwallping "github.com/nomssc/go-passwall/tools/ping"
	passwallupdate "github.com/nomssc/go-passwall/tools/update"
)

const module = "go-passwall"

// ErrArgumentsMalformed, ErrMemoryRanDry, ErrPermissionsMissed,
// ErrContentsDamaged, ErrPathNotFound, ErrUtilityNotInstalled and
// ErrNodeTimedOut are sentinel errors returned by this package.
var (
	// ErrMemoryRanDry is returned when the host is out of memory.
	ErrMemoryRanDry = passwallapp.ErrMemoryRanDry
	// ErrPermissionsMissed is returned when an operation is not permitted.
	ErrPermissionsMissed = passwallapp.ErrPermissionsMissed
	// ErrPathNotFound is returned when a node, subscription, or option does not
	// exist.
	ErrPathNotFound = passwallapp.ErrPathNotFound
)

var (
	// ErrNodeTimedOut is returned when a node fails to answer in time.
	ErrNodeTimedOut = passwallping.ErrNodeTimedOut
)

var (
	// ErrArgumentsMalformed is returned when an argument is empty or otherwise
	// unusable.
	ErrArgumentsMalformed = openwrterrors.ErrArgumentsMalformed
	// ErrUtilityNotInstalled is returned when a required utility is missing.
	ErrUtilityNotInstalled = openwrterrors.ErrUtilityNotInstalled
	// ErrContentsDamaged is returned when a Passwall2 configuration or node probe
	// output cannot be read or parsed.
	ErrContentsDamaged = openwrterrors.ErrContentsDamaged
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

// Passwall aggregates Passwall2 components that share a single connection.
type Passwall struct {
	uci   *UCI
	initd *InitD

	call Caller
}

// New returns a Passwall bound to the host reached through the given caller.
// If no caller is provided, a default connection is used.
func New(call ...Caller) *Passwall {
	var c Caller

	if len(call) != 0 {
		c = call[0]
	}

	if c == nil {
		c = openwrtrpc.NewDefault()
	}

	app := passwallapp.New(c)

	return &Passwall{
		uci: &UCI{
			config:      app.UCI(),
			measurement: passwallping.New(c),
			update:      passwallupdate.New(c),
		},
		initd: &InitD{
			control: app.InitD(),
		},

		call: c,
	}
}

// Close releases the connection used by the Passwall. The Passwall must not be
// used afterwards.
func (p *Passwall) Close() error {
	return p.call.Close()
}
