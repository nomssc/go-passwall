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

type ctxKey struct{}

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
	require.Equal(t, "/usr/share/passwall2/test.sh", got.binary)
}

func Test_Utility_LatencyURLContext_Unit(t *testing.T) {
	t.Run("command is assembled from the connection", func(t *testing.T) {
		connection := &mockConnector{route: []string{"ssh", "-T"}}
		executor := &mockExecutor{out: "200:1.5"}

		u := New(connection)
		u.execution = executor

		ctx := context.WithValue(context.Background(), ctxKey{}, "latency")

		got, err := u.LatencyURLContext(ctx, "node_a")

		require.NoError(t, err)
		require.Equal(t, "200:1.5", got)

		require.Equal(t, 1, connection.routeCalls)
		require.Len(t, connection.prepareCalls, 1)
		require.Equal(t, []string{"/usr/share/passwall2/test.sh", "url_test_node", "node_a"}, connection.prepareCalls[0])

		require.Len(t, executor.calls, 1)
		require.Equal(t, "ssh", executor.calls[0].command)
		require.Equal(t, []string{"-T", "/usr/share/passwall2/test.sh", "url_test_node", "node_a"}, executor.calls[0].arguments)
		require.Same(t, ctx, executor.calls[0].ctx)
	})

	t.Run("remote arguments come from the connection", func(t *testing.T) {
		connection := &mockConnector{
			route:      []string{"ssh"},
			prepareOut: []string{"'remote'", "'node_a'"},
		}

		executor := &mockExecutor{out: "ok"}

		u := New(connection)
		u.execution = executor

		got, err := u.LatencyURLContext(context.Background(), "node_a")

		require.NoError(t, err)
		require.Equal(t, "ok", got)
		require.Len(t, executor.calls, 1)
		require.Equal(t, "ssh", executor.calls[0].command)
		require.Equal(t, []string{"'remote'", "'node_a'"}, executor.calls[0].arguments)
	})

	t.Run("no credentials", func(t *testing.T) {
		connection := &mockConnector{}
		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		got, err := u.LatencyURLContext(context.Background(), "node_a")

		require.NoError(t, err)
		require.Equal(t, "", got)
		require.Len(t, executor.calls, 1)
		require.Equal(t, "/usr/share/passwall2/test.sh", executor.calls[0].command)
	})

	invalidTargets := []string{"", " ", "   ", "\t", "\n", "node-a", "node a", "node.a", "node/a", "über", "-node"}

	for _, target := range invalidTargets {
		t.Run(fmt.Sprintf("invalid target %q", target), func(t *testing.T) {
			connection := &mockConnector{}
			executor := &mockExecutor{}

			u := New(connection)
			u.execution = executor

			got, err := u.LatencyURLContext(context.Background(), target)

			require.ErrorIs(t, err, ErrInvalidInput)
			require.Contains(t, err.Error(), "unusable target")
			requireOnly(t, err, ErrInvalidInput)
			require.Equal(t, "", got)

			require.Zero(t, connection.routeCalls)
			require.Empty(t, connection.prepareCalls)
			require.Empty(t, executor.calls)
		})
	}

	validTargets := []string{"node", "node_a", "NODE1", "@rule[0]", "@rule[-1]"}

	for _, target := range validTargets {
		t.Run(fmt.Sprintf("valid target %q", target), func(t *testing.T) {
			connection := &mockConnector{}
			executor := &mockExecutor{}

			u := New(connection)
			u.execution = executor

			_, err := u.LatencyURLContext(context.Background(), target)

			require.NoError(t, err)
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

		got, err := u.LatencyURLContext(context.Background(), "node_a")

		require.ErrorIs(t, err, ErrWrongQuery)
		require.Contains(t, err.Error(), "some parts are missing")
		requireOnly(t, err, ErrWrongQuery)
		require.Equal(t, "", got)
		require.Empty(t, executor.calls)
	})

	t.Run("executor fails", func(t *testing.T) {
		connection := &mockConnector{}
		executor := &mockExecutor{err: errors.New("execution failed")}

		u := New(connection)
		u.execution = executor

		got, err := u.LatencyURLContext(context.Background(), "node_a")

		require.ErrorIs(t, err, ErrExecutionFailure)
		require.Contains(t, err.Error(), "execution failed")
		requireOnly(t, err, ErrExecutionFailure)
		require.Equal(t, "", got)
	})

	t.Run("errors of the execution are kept", func(t *testing.T) {
		for _, want := range []error{execution.ErrInvalidInput, execution.ErrConnectionImpossible} {
			connection := &mockConnector{}
			executor := &mockExecutor{err: want}

			u := New(connection)
			u.execution = executor

			got, err := u.LatencyURLContext(context.Background(), "node_a")

			require.ErrorIs(t, err, want)
			requireOnly(t, err)
			require.Equal(t, "", got)
		}
	})

	t.Run("wrapped errors of the execution are kept", func(t *testing.T) {
		errConnection := fmt.Errorf("wrapper: %w", execution.ErrConnectionImpossible)

		connection := &mockConnector{}
		executor := &mockExecutor{err: errConnection}

		u := New(connection)
		u.execution = executor

		_, err := u.LatencyURLContext(context.Background(), "node_a")

		require.ErrorIs(t, err, execution.ErrConnectionImpossible)
		requireOnly(t, err)
	})

	t.Run("route is not changed", func(t *testing.T) {
		route := []string{"ssh", "-T"}
		connection := &mockConnector{route: route}
		executor := &mockExecutor{}

		u := New(connection)
		u.execution = executor

		_, err := u.LatencyURLContext(context.Background(), "node_a")

		require.NoError(t, err)
		require.Equal(t, []string{"ssh", "-T"}, route)
	})
}
