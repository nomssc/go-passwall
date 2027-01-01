//                        _
//   ___ ___  ____ _  __ (_)____ ___
//  (_-</ -_)/ __/| |/ // // __// -_)
// /___/\__//_/   |___//_/ \__/ \__/

// Package app manages Passwall2 on an OpenWrt host. It reads and writes
// UCI configuration and controls the service through init.d.
package app

import (
	"context"

	goinitd "github.com/nomssc/go-openwrt/initd"
	openwrtrpc "github.com/nomssc/go-openwrt/tools/rpc"
	gouci "github.com/nomssc/go-openwrt/uci"
)

const module = "passwall-app"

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

// Service provides access to Passwall2 configuration and lifecycle on a host.
// The zero value is not usable; create one with [New].
type Service struct {
	uci   *UCI
	initd *InitD

	call Caller
}

// New returns a Service that reads and writes Passwall2 configuration and
// controls the passwall2 init.d service on the host reached through the
// given caller. If no caller is provided, a default connection is used.
func New(call ...Caller) *Service {
	const target = "passwall2"

	var c Caller

	if len(call) != 0 {
		c = call[0]
	}

	if c == nil {
		c = openwrtrpc.NewDefault()
	}

	return &Service{
		uci:   &UCI{config: gouci.New(target, c)},
		initd: &InitD{control: goinitd.New(target, c)},

		call: c,
	}
}

// Close releases the connection used by the Service. The Service must not be
// used afterwards.
func (s *Service) Close() error {
	return s.call.Close()
}
