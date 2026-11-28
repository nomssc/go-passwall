//   __            __
//  / /_ ___  ___ / /_
// / __// -_)(_-</ __/
// \__/ \__//___/\__/
//

package test

import (
	"context"
	"errors"
	"fmt"
	"passwallswitch/internal/pkg/go-openwrt/tools/connection"
	"github.com/nomssc/go-passwall/tools/test/internal/invocation"
	"slices"
	"strings"
	"sync"
)

var (
	ErrNotInitialized = errors.New("test: not initialized")

	ErrInvalidArgument = errors.New("test: invalid argument")
	ErrMalformedID     = errors.New("malformed id")

	ErrBrokenCommand = errors.New("test: broken command")

	ErrTimedOut = errors.New("test: timed out")

	ErrNotInstalled          = errors.New("test: not installed")
	ErrConnectionUnavailable = errors.New("test: connection unavailable")

	ErrCantConvert = errors.New("test: can't convert")
)

type Invoker interface {
	ProcessContext(ctx context.Context, command string, arguments ...string) (string, int, error)
}

type Connector interface {
	Close() error
	Route() []string
	PrepareRemote(arguments []string) []string
}

type ConnectionDefault struct {
	*connection.ConnectionDefault
}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{connection.NewConnectionDefault()}
}

type ConnectionSSH struct {
	*connection.ConnectionSSH
}

func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{connection.NewConnectionSSH(user, address, port, key)}
}

type Config struct {
	ConcurrencyLimit int
}

type Test struct {
	limit int

	invocation Invoker

	connection Connector

	script    string
	authentic bool
}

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

func (t *Test) Close() error {
	if !t.authentic {
		return ErrNotInitialized
	}

	return t.connection.Close()
}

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
