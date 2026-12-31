//                        _
//   ___ ___  ____ _  __ (_)____ ___
//  (_-</ -_)/ __/| |/ // // __// -_)
// /___/\__//_/   |___//_/ \__/ \__/

// Package servicev2 manages Passwall2 on an OpenWrt host. It reads and writes
// UCI configuration and controls the service through init.d.
package servicev2

import (
	"context"
	"time"

	goinitd "github.com/nomssc/go-openwrt/initd"
	"github.com/nomssc/go-openwrt/tools/rpc"
	gouci "github.com/nomssc/go-openwrt/uci"

	"golang.org/x/crypto/ssh"
)

const module = "passwall-service.v2"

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

// Service provides access to Passwall2 configuration and lifecycle on a host.
// The zero value is not usable; create one with [New].
type Service struct {
	uci   *UCI
	initd *InitD

	remote Caller
}

// New returns a Service that reads and writes Passwall2 configuration and
// controls the passwall2 init.d service on the host reached through the
// given caller. If no caller is provided, a default connection is used.
func New(remote ...Caller) *Service {
	const target = "passwall2"

	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	return &Service{
		uci:   &UCI{gouci: gouci.New(target, r)},
		initd: &InitD{goinitd: goinitd.New(target, r)},

		remote: r,
	}
}

// Close releases the connection used by the Service. The Service must not be
// used afterwards.
func (s *Service) Close() error {
	return s.remote.Close()
}
