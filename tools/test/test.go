//   __            __
//  / /_ ___  ___ / /_
// / __// -_)(_-</ __/
// \__/ \__//___/\__/
//

// Package test measures node latency and reachability by running PassWall2's
// url_test_node strategy script on the target host.
package test

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-passwall/tools/test/internal/invocation"
	"slices"
	"strings"
	"sync"

	"github.com/nomssc/go-openwrt/tools/connection"
)

var (
	// ErrNotInitialized is returned when a Test is used without having been
	// constructed by Open.
	ErrNotInitialized = errors.New("test: not initialized")

	// ErrInvalidArgument is returned when an argument is empty or otherwise
	// unusable.
	ErrInvalidArgument = errors.New("test: invalid argument")
	// ErrMalformedID is returned when a node ID is blank.
	ErrMalformedID = errors.New("malformed id")

	// ErrBrokenCommand is returned when the built command line is incomplete.
	ErrBrokenCommand = errors.New("test: broken command")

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

// Invoker runs a command on the target host and returns its standard output,
// its exit code, and any error.
type Invoker interface {
	ProcessContext(ctx context.Context, command string, arguments ...string) (string, int, error)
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

// Config configures a Test.
type Config struct {
	// ConcurrencyLimit is the maximum number of simultaneous measurements.
	// Values of zero or less leave the default of 5 in place.
	ConcurrencyLimit int
}

// Test measures node reachability on a host. The zero value is not usable;
// create one with Open.
type Test struct {
	limit int

	invocation Invoker

	connection Connector

	script    string
	authentic bool
}

// Open returns a Test that runs PassWall2's test script on the host reached
// through connection.
func Open(connection Connector, config ...Config) *Test {
	test := &Test{
		limit: 5,

		invocation: invocation.New(),

		connection: connection,

		script:    "/usr/share/passwall2/test.sh",
		authentic: true,
	}

	if len(config) > 0 {
		if config[0].ConcurrencyLimit > 0 {
			test.limit = config[0].ConcurrencyLimit
		}
	}

	return test
}

// Close releases the connection used by the Test. The Test must not be used
// afterwards.
func (t *Test) Close() error {
	if !t.authentic {
		return ErrNotInitialized
	}

	return t.connection.Close()
}

// PingURLContext measures the nodes with the given IDs and streams one State
// per node on the returned channel. The channel is closed once every
// measurement has been delivered or ctx is done. At most
// Config.ConcurrencyLimit measurements run at once. At least one ID is
// required.
func (t *Test) PingURLContext(ctx context.Context, id ...string) (<-chan State, error) {
	if !t.authentic {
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

	strategy := "url_test_node"

	switch len(id) {
	case 1:
		return t.pingSingleContext(ctx, strategy, id[0])
	default:
		return t.pingMultipleContext(ctx, strategy, id...)
	}
}

func (t *Test) pingSingleContext(ctx context.Context, strategy, id string) (<-chan State, error) {
	credentials := t.connection.Route()

	remote := t.connection.PrepareRemote([]string{
		t.script,
		strategy,
		id,
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return nil, ErrBrokenCommand
	}

	out := make(chan State, 1)

	go func() {
		defer close(out)

		out <- t.measureContext(ctx, command, id)
	}()

	return out, nil
}

func (t *Test) pingMultipleContext(ctx context.Context, strategy string, ids ...string) (<-chan State, error) {
	credentials := t.connection.Route()

	remote := t.connection.PrepareRemote([]string{
		t.script,
		strategy,
	})

	command := make([]string, 0, len(credentials)+len(remote)+1)
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return nil, ErrBrokenCommand
	}

	out := make(chan State, len(ids))

	go func() {
		defer close(out)

		var wg sync.WaitGroup

		rl := make(chan struct{}, t.limit)

		for _, id := range ids {
			wg.Add(1)

			go func() {
				defer wg.Done()

				command := slices.Clone(command)
				command = append(command, t.connection.PrepareRemote([]string{id})...)

				select {
				case <-ctx.Done():
					return
				case rl <- struct{}{}:
				}

				defer func() { <-rl }()

				out <- t.measureContext(ctx, command, id)
			}()
		}

		wg.Wait()
	}()

	return out, nil
}

func (t *Test) measureContext(ctx context.Context, command []string, id string) State {
	raw, code, err := t.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		state := State{
			proxy: id,

			status: StatusFailure,
		}

		switch code {
		case 127:
			state.error = ErrNotInstalled

			return state
		case 255:
			state.error = ErrConnectionUnavailable

			return state
		}

		state.error = fmt.Errorf("test: %w", err)

		return state
	}

	state, ok := toState(raw)
	if !ok {
		return State{
			proxy: id,

			status: StatusFailure,
			error:  ErrCantConvert,
		}
	}

	state.proxy = id

	switch state.code {
	case 200, 204:
		state.status = StatusOK
	default:
		state.status = StatusFailure
		state.error = ErrTimedOut
	}

	return state
}
