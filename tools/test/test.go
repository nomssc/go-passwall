//   __            __
//  / /_ ___  ___ / /_
// / __// -_)(_-</ __/
// \__/ \__//___/\__/
//

// Package test measures node latency and reachability by running Passwall2's
// url_test_node strategy script on the target host.
package test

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
	limit    = 10
	script   = "/usr/share/passwall2/test.sh"
	strategy = "url_test_node"
)

// ErrInvalidArgument, ErrMalformedID, ErrTimedOut, ErrNotInstalled,
// ErrConnectionUnavailable and ErrCantConvert are sentinel errors returned by
// this package.
var (
	// ErrInvalidArgument is returned when an argument is empty or otherwise
	// unusable.
	ErrInvalidArgument = errors.New("test: invalid argument")
	// ErrMalformedID is returned when a node ID is blank.
	ErrMalformedID = errors.New("malformed id")

	// ErrTimedOut is returned when a node answers with an unexpected HTTP
	// status code.
	ErrTimedOut = errors.New("test: timed out")

	// ErrNotInstalled is returned when the test script is missing on the host.
	ErrNotInstalled = errors.New("test: not installed")
	// ErrConnectionUnavailable is returned when the host cannot be reached.
	ErrConnectionUnavailable = errors.New("test: connection unavailable")

	// ErrCantConvert is returned when the script output cannot be parsed.
	ErrCantConvert = errors.New("test: can't convert")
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

// Test measures node reachability on a host. The zero value is not usable;
// create one with [New].
type Test struct {
	remote Caller
}

// New returns a Test that runs Passwall2's test script on the host reached
// through the given caller. If no caller is provided, a default connection is
// used.
func New(remote ...Caller) *Test {
	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	return &Test{
		remote: r,
	}
}

// Close releases the connection used by the Test. The Test must not be used
// afterwards.
func (t *Test) Close() error {
	err := t.remote.Close()
	if err != nil {
		return err
	}

	return nil
}

// PingURL is a no Context variation of [Test.PingURLContext].
func (t *Test) PingURL(id ...string) (<-chan State, error) {
	return t.PingURLContext(context.Background(), id...)
}

// PingURLContext measures the nodes with the given IDs and streams one State
// per node on the returned channel. The channel is closed once every
// measurement has been delivered or ctx is done. At most
// Config.ConcurrencyLimit measurements run at once. At least one ID is
// required.
func (t *Test) PingURLContext(ctx context.Context, id ...string) (<-chan State, error) {
	if len(id) == 0 {
		return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedID)
	}

	for _, i := range id {
		if !validation.IsValidSection(i) {
			return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedID)
		}
	}

	out := make(chan State, len(id))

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

				raw, err := t.remote.QueryContext(
					ctx,
					script,
					[]string{
						strategy,
						i,
					},
				)
				if err != nil {
					out <- State{
						proxy: i,

						status: StatusFailure,
						error:  fmt.Errorf("test: %w", err),
					}
				}

				state, ok := toState(raw)
				if !ok {
					out <- State{
						proxy: i,

						status: StatusFailure,
						error:  ErrCantConvert,
					}
				}

				state.proxy = i

				switch state.code {
				case 200, 204:
					state.status = StatusOK
				default:
					state.status = StatusFailure
					state.error = ErrTimedOut
				}

				out <- state
			}()
		}

		wg.Wait()
	}()

	return out, nil
}
