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
	module           = "passwall-test"
	concurrencyLimit = 3
	probeTimeout     = 30 * time.Second
)

// ErrArgumentsMalformed, ErrTimedOut, ErrUtilityNotInstalled and
// ErrContentsDamaged are sentinel errors returned by this package.
var (
	// ErrArgumentsMalformed is returned when an argument is empty or otherwise
	// unusable.
	ErrArgumentsMalformed = errors.New("arguments are malformed")
	// ErrTimedOut is returned when a node answers with an unexpected HTTP
	// status code.
	ErrTimedOut = errors.New("timed out")
	// ErrUtilityNotInstalled is returned when the test script or its runtime is
	// missing on the host.
	ErrUtilityNotInstalled = errors.New("utility is not installed")
	// ErrContentsDamaged is returned when the script output cannot be parsed.
	ErrContentsDamaged = errors.New("contents are damaged")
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

// Config configures probe execution for a [Test]. The zero value is usable
// and selects the default values.
type Config struct {
	// ConcurrencyLimit is the maximum number of probes running at once.
	// Non-positive values use the default.
	ConcurrencyLimit int
	// ProbeTimeout bounds how long a single probe may run before it is
	// canceled. Non-positive values use the default.
	ProbeTimeout time.Duration
}

func (c Config) concurrencyLimit() int {
	if c.ConcurrencyLimit <= 0 {
		return concurrencyLimit
	}

	return c.ConcurrencyLimit
}

func (c Config) probeTimeout() time.Duration {
	if c.ProbeTimeout <= 0 {
		return probeTimeout
	}

	return c.ProbeTimeout
}

// Test measures node reachability on a host. The zero value is not usable;
// create one with [New] or [NewWithConfig].
type Test struct {
	remote Caller

	config Config
}

// New returns a Test that runs Passwall2's test script on the host reached
// through the given caller using the default configuration. If no caller is
// provided, a default connection is used.
func New(remote ...Caller) *Test {
	return NewWithConfig(Config{}, remote...)
}

// NewWithConfig returns a Test configured with config that runs Passwall2's
// test script on the host reached through the given caller. If no caller is
// provided, a default connection is used.
func NewWithConfig(config Config, remote ...Caller) *Test {
	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	return &Test{
		remote: r,

		config: config,
	}
}

// Close releases the connection used by the Test. The Test must not be used
// afterwards.
func (t *Test) Close() error {
	return t.remote.Close()
}

// PingURL is a no Context variation of [Test.PingURLContext].
func (t *Test) PingURL(id ...string) (<-chan State, error) {
	return t.PingURLContext(context.Background(), id...)
}

// PingURLContext measures the nodes with the given IDs and streams one State
// per node on the returned channel. The channel is closed once every
// measurement has been delivered or ctx is done. At most
// [Config.ConcurrencyLimit] measurements run at once, and each probe is bounded
// by [Config.ProbeTimeout]. At least one ID is required.
func (t *Test) PingURLContext(ctx context.Context, id ...string) (<-chan State, error) {
	const (
		script   = "/usr/share/passwall2/test.sh"
		strategy = "url_test_node"
	)

	if len(id) == 0 {
		return nil, fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	for _, i := range id {
		if !validation.IsValidSection(i) {
			return nil, fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
		}
	}

	limit := t.config.concurrencyLimit()
	timeout := t.config.probeTimeout()

	out := make(chan State, len(id))

	go func() {
		defer close(out)

		var wg sync.WaitGroup

		rl := make(chan struct{}, limit)

		emit := func(state State) {
			select {
			case <-ctx.Done():
				return
			default:
			}

			select {
			case <-ctx.Done():
			case out <- state:
			}
		}

		for _, i := range id {
			wg.Add(1)

			go func(id string) {
				defer wg.Done()

				select {
				case <-ctx.Done():
					return
				case rl <- struct{}{}:
				}

				defer func() { <-rl }()

				probeCtx, cancel := context.WithTimeout(ctx, timeout)
				defer cancel()

				raw, err := t.remote.QueryContext(
					probeCtx,
					script,
					[]string{
						strategy,
						id,
					},
				)
				if err != nil {
					emit(State{
						proxy:  id,
						status: StatusFailure,
						error:  wrapError(err),
					})

					return
				}

				state, ok := toState(raw)
				if !ok {
					emit(State{
						proxy:  id,
						status: StatusFailure,
						error:  fmt.Errorf("%s: %w", module, ErrContentsDamaged),
					})

					return
				}

				state.proxy = id

				switch state.code {
				case 200, 204:
					state.status = StatusOK
				default:
					state.status = StatusFailure
					state.error = fmt.Errorf("%s: %w", module, ErrTimedOut)
				}

				emit(state)
			}(i)
		}

		wg.Wait()
	}()

	return out, nil
}

func wrapError(err error) error {
	switch {
	case errors.Is(err, rpc.ErrUtilityNotInstalled):
		return fmt.Errorf("%s: %w", module, ErrUtilityNotInstalled)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("%s: %w", module, ErrTimedOut)
	default:
		return err
	}
}
