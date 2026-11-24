package utility

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"passwallswitch/internal/pkg/go-openwrt/tools/execution"
)

type execCall struct {
	ctx       context.Context
	command   string
	arguments []string
}

type mockConnector struct {
	route []string

	routeCalls int

	prepareOut   []string
	prepareFn    func([]string) []string
	prepareCalls [][]string
}

func (m *mockConnector) Route() []string {
	m.routeCalls++

	return m.route
}

func (m *mockConnector) PrepareRemote(arguments []string) []string {
	m.prepareCalls = append(m.prepareCalls, append([]string(nil), arguments...))

	if m.prepareFn != nil {
		return m.prepareFn(arguments)
	}
	if m.prepareOut != nil {
		return m.prepareOut
	}

	return append([]string(nil), arguments...)
}

type mockExecutor struct {
	out   string
	err   error
	calls []execCall
}

func (m *mockExecutor) RunContext(ctx context.Context, command string, arguments ...string) (string, error) {
	m.calls = append(m.calls, execCall{
		ctx:       ctx,
		command:   command,
		arguments: append([]string(nil), arguments...),
	})

	return m.out, m.err
}

var sentinels = []error{ErrInvalidInput, ErrWrongQuery, ErrExecutionFailure}

func requireOnly(t *testing.T, err error, want ...error) {
	t.Helper()

	for _, s := range sentinels {
		var wanted bool

		for _, w := range want {
			if errors.Is(w, s) {
				wanted = true
			}
		}

		if wanted {
			require.ErrorIs(t, err, s)
		} else {
			require.NotErrorIs(t, err, s)
		}
	}
}

func Test_New_Unit(t *testing.T) {
	connection := &mockConnector{}

	got := New(connection)

	require.NotNil(t, got)
	require.Same(t, connection, got.connection)
	require.NotNil(t, got.execution)
	require.Equal(t, "lua", got.agent)
	require.Equal(t, "/usr/share/passwall2/subscribe.lua", got.binary)
}

func Test_Utility_StartContext_Unit(t *testing.T) {
	t.Run("command is assembled from the connection", func(t *testing.T) {
		connection := &mockConnector{route: []string{"ssh", "-T"}}
		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		ctx := context.WithValue(context.Background(), ctxKey{}, "start")

		err := u.StartContext(ctx, "sub_a")

		require.NoError(t, err)

		require.Equal(t, 1, connection.routeCalls)
		require.Len(t, connection.prepareCalls, 1)
		require.Equal(t, []string{"lua", "/usr/share/passwall2/subscribe.lua", "start", "sub_a"}, connection.prepareCalls[0])

		require.Len(t, executor.calls, 1)
		require.Equal(t, "ssh", executor.calls[0].command)
		require.Equal(t, []string{"-T", "lua", "/usr/share/passwall2/subscribe.lua", "start", "sub_a"}, executor.calls[0].arguments)
		require.Same(t, ctx, executor.calls[0].ctx)
	})

	t.Run("several targets are joined", func(t *testing.T) {
		connection := &mockConnector{}
		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		err := u.StartContext(context.Background(), "sub_a", "sub_b", "sub_c")

		require.NoError(t, err)
		require.Len(t, connection.prepareCalls, 1)
		require.Equal(t, []string{"lua", "/usr/share/passwall2/subscribe.lua", "start", "sub_a,sub_b,sub_c"}, connection.prepareCalls[0])
	})

	t.Run("remote arguments come from the connection", func(t *testing.T) {
		connection := &mockConnector{
			route:      []string{"ssh"},
			prepareOut: []string{"'lua'", "'start'", "'sub_a'"},
		}

		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		err := u.StartContext(context.Background(), "sub_a")

		require.NoError(t, err)
		require.Len(t, executor.calls, 1)
		require.Equal(t, "ssh", executor.calls[0].command)
		require.Equal(t, []string{"'lua'", "'start'", "'sub_a'"}, executor.calls[0].arguments)
	})

	t.Run("no targets", func(t *testing.T) {
		connection := &mockConnector{}
		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		err := u.StartContext(context.Background())

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable target")
		requireOnly(t, err, ErrInvalidInput)

		require.Zero(t, connection.routeCalls)
		require.Empty(t, connection.prepareCalls)
		require.Empty(t, executor.calls)
	})

	invalidTargets := []string{"", " ", "   ", "\t", "\n", "sub-a", "sub a", "sub.a", "sub/a", "über", "-sub"}

	for _, target := range invalidTargets {
		t.Run(fmt.Sprintf("invalid target %q", target), func(t *testing.T) {
			connection := &mockConnector{}
			executor := &mockExecutor{}

			u := New(connection)
			u.execution = executor

			err := u.StartContext(context.Background(), target)

			require.ErrorIs(t, err, ErrInvalidInput)
			require.Contains(t, err.Error(), "unusable target")
			requireOnly(t, err, ErrInvalidInput)

			require.Zero(t, connection.routeCalls)
			require.Empty(t, connection.prepareCalls)
			require.Empty(t, executor.calls)
		})
	}

	t.Run("one invalid target refuses the whole list", func(t *testing.T) {
		connection := &mockConnector{}
		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		err := u.StartContext(context.Background(), "sub_a", "sub-b", "sub_c")

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Zero(t, connection.routeCalls)
		require.Empty(t, executor.calls)
	})

	validTargets := []string{"sub", "sub_a", "SUB1", "@sub[0]", "@sub[-1]"}

	for _, target := range validTargets {
		t.Run(fmt.Sprintf("valid target %q", target), func(t *testing.T) {
			connection := &mockConnector{}
			executor := &mockExecutor{}

			u := New(connection)
			u.execution = executor

			require.NoError(t, u.StartContext(context.Background(), target))
			require.Len(t, executor.calls, 1)
		})
	}

	t.Run("command is too short", func(t *testing.T) {
		connection := &mockConnector{
			prepareFn: func([]string) []string { return nil },
		}

		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		err := u.StartContext(context.Background(), "sub_a")

		require.ErrorIs(t, err, ErrWrongQuery)
		require.Contains(t, err.Error(), "some parts are missing")
		requireOnly(t, err, ErrWrongQuery)
		require.Empty(t, executor.calls)
	})

	t.Run("executor fails", func(t *testing.T) {
		connection := &mockConnector{}
		executor := &mockExecutor{err: errors.New("execution failed")}

		u := New(connection)
		u.execution = executor

		err := u.StartContext(context.Background(), "sub_a")

		require.ErrorIs(t, err, ErrExecutionFailure)
		require.Contains(t, err.Error(), "execution failed")
		requireOnly(t, err, ErrExecutionFailure)
	})

	t.Run("errors of the execution are kept", func(t *testing.T) {
		for _, want := range []error{execution.ErrInvalidInput, execution.ErrConnectionImpossible} {
			connection := &mockConnector{}
			executor := &mockExecutor{err: want}

			u := New(connection)
			u.execution = executor

			err := u.StartContext(context.Background(), "sub_a")

			require.ErrorIs(t, err, want)
			requireOnly(t, err)
		}
	})

	t.Run("wrapped errors of the execution are kept", func(t *testing.T) {
		errConnection := fmt.Errorf("wrapper: %w", execution.ErrConnectionImpossible)

		connection := &mockConnector{}
		executor := &mockExecutor{err: errConnection}

		u := New(connection)
		u.execution = executor

		err := u.StartContext(context.Background(), "sub_a")

		require.ErrorIs(t, err, execution.ErrConnectionImpossible)
		requireOnly(t, err)
	})

	t.Run("targets are not changed", func(t *testing.T) {
		connection := &mockConnector{}
		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		targets := []string{"sub_a", "sub_b"}
		want := append([]string(nil), targets...)

		require.NoError(t, u.StartContext(context.Background(), targets...))
		require.Equal(t, want, targets)
	})

	t.Run("route is not changed", func(t *testing.T) {
		route := []string{"ssh", "-T"}
		connection := &mockConnector{route: route}
		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		require.NoError(t, u.StartContext(context.Background(), "sub_a"))
		require.Equal(t, []string{"ssh", "-T"}, route)
	})
}

type ctxKey struct{}
