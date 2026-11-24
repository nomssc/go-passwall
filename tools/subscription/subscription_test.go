package subscription

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type mockConnector struct {
	closeCalls []context.Context
	closeErr   error
}

func (m *mockConnector) CloseContext(ctx context.Context) error {
	m.closeCalls = append(m.closeCalls, ctx)

	return m.closeErr
}

func (m *mockConnector) Route() []string {
	return nil
}

func (m *mockConnector) PrepareRemote(arguments []string) []string {
	return arguments
}

type startCall struct {
	ctx     context.Context
	targets []string
}

type mockUpdater struct {
	err   error
	calls []startCall
}

func (m *mockUpdater) StartContext(ctx context.Context, target ...string) error {
	m.calls = append(m.calls, startCall{
		ctx:     ctx,
		targets: append([]string(nil), target...),
	})

	return m.err
}

var sentinels = []error{ErrInvalidInput, ErrUpdatingFailure, ErrEmptyResult}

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
	require.NotNil(t, got.utility)
}

func Test_Subscription_CloseContext_Unit(t *testing.T) {
	connection := &mockConnector{}
	instance := &Subscription{connection: connection}

	ctx := context.WithValue(context.Background(), ctxKey{}, "close")

	require.NoError(t, instance.CloseContext(ctx))
	require.Len(t, connection.closeCalls, 1)
	require.Same(t, ctx, connection.closeCalls[0])

	errClose := errors.New("close failed")
	connection.closeErr = errClose

	err := instance.CloseContext(context.Background())

	require.ErrorIs(t, err, errClose)
	require.Len(t, connection.closeCalls, 2)
}

type ctxKey struct{}

func Test_Subscription_StartContext_Unit(t *testing.T) {
	t.Run("no targets", func(t *testing.T) {
		updater := &mockUpdater{}
		instance := &Subscription{utility: updater, connection: &mockConnector{}}

		err := instance.StartContext(context.Background())

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable target")
		requireOnly(t, err, ErrInvalidInput)
		require.Empty(t, updater.calls)
	})

	t.Run("updater fails", func(t *testing.T) {
		errUpdate := errors.New("update failed")

		updater := &mockUpdater{err: errUpdate}
		instance := &Subscription{utility: updater, connection: &mockConnector{}}

		err := instance.StartContext(context.Background(), "sub_a")

		require.ErrorIs(t, err, ErrUpdatingFailure)
		require.ErrorIs(t, err, errUpdate)
		require.Contains(t, err.Error(), "update failed")
		requireOnly(t, err, ErrUpdatingFailure)
	})

	t.Run("single target", func(t *testing.T) {
		updater := &mockUpdater{}
		instance := &Subscription{utility: updater, connection: &mockConnector{}}

		ctx := context.WithValue(context.Background(), ctxKey{}, "start")

		require.NoError(t, instance.StartContext(ctx, "sub_a"))
		require.Len(t, updater.calls, 1)
		require.Same(t, ctx, updater.calls[0].ctx)
		require.Equal(t, []string{"sub_a"}, updater.calls[0].targets)
	})

	t.Run("several targets", func(t *testing.T) {
		updater := &mockUpdater{}
		instance := &Subscription{utility: updater, connection: &mockConnector{}}

		targets := []string{"sub_a", "sub_b", "sub_c"}
		want := append([]string(nil), targets...)

		require.NoError(t, instance.StartContext(context.Background(), targets...))
		require.Len(t, updater.calls, 1)
		require.Equal(t, targets, updater.calls[0].targets)
		require.Equal(t, want, targets, "the input must not be changed")
	})

	t.Run("blank target is passed to the utility", func(t *testing.T) {
		updater := &mockUpdater{}
		instance := &Subscription{utility: updater, connection: &mockConnector{}}

		require.NoError(t, instance.StartContext(context.Background(), " "))
		require.Len(t, updater.calls, 1)
		require.Equal(t, []string{" "}, updater.calls[0].targets)
	})
}
