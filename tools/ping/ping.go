//    ___  _____  _______
//   / _ \/  _/ |/ / ___/
//  / ___// //    / (_ /
// /_/  /___/_/|_/\___/

// Package ping measures node latency and reachability by running Passwall2's
// url_test_node strategy script on the target host.
package ping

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
	module = "passwall-ping"

	probeTimeout = 30 * time.Second
)

// Config configures probe execution for a [Node]. The zero value is usable and
// selects the default values.
type Config struct {
	// ProbeTimeout bounds how long a single probe may run before it is
	// canceled. Non-positive values use the default.
	ProbeTimeout time.Duration
}

func (c Config) probeTimeout() time.Duration {
	if c.ProbeTimeout <= 0 {
		return probeTimeout
	}

	return c.ProbeTimeout
}

// ErrArgumentsMalformed, ErrNodeTimedOut, ErrUtilityNotInstalled and
// ErrContentsDamaged are sentinel errors returned by this package.
var (
	// ErrNodeTimedOut is returned when a node fails to answer in time.
	ErrNodeTimedOut = errors.New("node timed out")
)

var (
	// ErrArgumentsMalformed is returned when an argument is empty or otherwise
	// unusable.
	ErrArgumentsMalformed = openwrterrors.ErrArgumentsMalformed
	// ErrUtilityNotInstalled is returned when the test script or its runtime is
	// missing on the host.
	ErrUtilityNotInstalled = openwrterrors.ErrUtilityNotInstalled
	// ErrContentsDamaged is returned when the script output cannot be parsed.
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

// Node measures node reachability on a host. The zero value is not usable;
// create one with [New] or [NewWithConfig].
type Node struct {
	config Config

	call Caller
}

// New returns a Node that runs Passwall2's test script on the host reached
// through the given caller using the default configuration. If no caller is
// provided, a default connection is used.
func New(call ...Caller) *Node {
	return NewWithConfig(Config{}, call...)
}

// NewWithConfig returns a Node configured with config that runs Passwall2's
// test script on the host reached through the given caller. If no caller is
// provided, a default connection is used.
func NewWithConfig(config Config, call ...Caller) *Node {
	var c Caller

	if len(call) != 0 {
		c = call[0]
	}

	if c == nil {
		c = openwrtrpc.NewDefault()
	}

	return &Node{
		config: config,

		call: c,
	}
}

// Close releases the connection used by the Node. The Node must not be used
// afterwards.
func (n *Node) Close() error {
	return n.call.Close()
}

// Ping is a no Context variation of [Node.PingContext].
func (n *Node) Ping(id string) (time.Duration, error) {
	return n.PingContext(context.Background(), id)
}

// PingContext measures the node with the given ID and returns its latency. The
// probe is bounded by [Config.ProbeTimeout].
func (n *Node) PingContext(ctx context.Context, id string) (time.Duration, error) {
	const (
		script   = "/usr/share/passwall2/test.sh"
		strategy = "url_test_node"
	)

	if !openwrtvalidation.IsValidSection(id) {
		return 0, fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	probeCtx, cancel := context.WithTimeout(ctx, n.config.probeTimeout())
	defer cancel()

	raw, err := n.call.QueryContext(
		probeCtx,
		script,
		[]string{
			strategy,
			id,
		})
	if err != nil {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}

		return 0, wrapError(err)
	}

	code, delay, ok := parse(raw)
	if !ok {
		return 0, fmt.Errorf("%s: %w", module, ErrContentsDamaged)
	}

	switch code {
	case 200, 204:
		return delay, nil
	default:
		return 0, fmt.Errorf("%s: %w", module, ErrNodeTimedOut)
	}
}

func wrapError(err error) error {
	switch {
	case errors.Is(err, openwrtrpc.ErrUtilityNotInstalled):
		return fmt.Errorf("%s: %w", module, ErrUtilityNotInstalled)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("%s: %w", module, ErrNodeTimedOut)
	default:
		return err
	}
}
