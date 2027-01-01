package update

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/nomssc/go-openwrt/tools/rpc"
	"github.com/stretchr/testify/require"
)

// fakeCaller implements Caller and records each QueryContext invocation.
type fakeCaller struct {
	mu      sync.Mutex
	queries []struct {
		command string
		args    []string
	}
	err      error
	closed   bool
	closeErr error
}

func (m *fakeCaller) Query(command string, arguments []string) (string, error) {
	return "", nil
}

func (m *fakeCaller) QueryContext(_ context.Context, command string, arguments []string) (string, error) {
	m.mu.Lock()
	m.queries = append(m.queries, struct {
		command string
		args    []string
	}{command, arguments})
	m.mu.Unlock()

	if m.err != nil {
		return "", m.err
	}

	return "ok", nil
}

func (m *fakeCaller) Close() error {
	m.closed = true
	return m.closeErr
}

func newSubscription(remote Caller) *Subscription {
	return NewWithConfig(Config{RestartSettle: time.Millisecond}, remote)
}

func Test_Subscription_Close_Unit(t *testing.T) {
	conn := &fakeCaller{}
	s := &Subscription{call: conn}

	err := s.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

func Test_Subscription_Close_RemoteError_Unit(t *testing.T) {
	conn := &fakeCaller{closeErr: errors.New("boom")}
	s := &Subscription{call: conn}

	err := s.Close()

	require.ErrorIs(t, err, conn.closeErr)
	require.True(t, conn.closed)
}

func Test_Subscription_Update_BlankID_Unit(t *testing.T) {
	s := &Subscription{call: &fakeCaller{}}

	err := s.Update("  ")

	require.ErrorIs(t, err, ErrArgumentsMalformed)
}

func Test_Subscription_Update_Single_Unit(t *testing.T) {
	inv := &fakeCaller{}
	s := newSubscription(inv)

	err := s.Update("mysub")

	require.NoError(t, err)

	require.Len(t, inv.queries, 1)
	require.Equal(t, "lua", inv.queries[0].command)
	require.Equal(t, []string{"/usr/share/passwall2/subscribe.lua", "start", "mysub"}, inv.queries[0].args)
}

func Test_Subscription_UpdateContext_QueryError_Unit(t *testing.T) {
	boom := errors.New("script failed")
	inv := &fakeCaller{err: boom}
	s := &Subscription{call: inv}

	err := s.UpdateContext(context.Background(), "mysub")

	require.ErrorIs(t, err, boom)
	require.EqualError(t, err, "script failed")
}

func Test_Subscription_UpdateContext_UtilityNotInstalled_Unit(t *testing.T) {
	inv := &fakeCaller{err: fmt.Errorf("go-rpc: %w", rpc.ErrUtilityNotInstalled)}
	s := &Subscription{call: inv}

	err := s.UpdateContext(context.Background(), "mysub")

	require.ErrorIs(t, err, ErrUtilityNotInstalled)
	require.EqualError(t, err, "passwall-update: utility is not installed")
}

func Test_Subscription_UpdateContext_RestartSettle_Unit(t *testing.T) {
	const settle = 50 * time.Millisecond

	inv := &fakeCaller{}
	s := NewWithConfig(Config{RestartSettle: settle}, inv)

	start := time.Now()
	err := s.UpdateContext(context.Background(), "mysub")

	require.NoError(t, err)
	require.GreaterOrEqual(t, time.Since(start), settle)
}

func Test_Subscription_UpdateContext_ContextCanceled_Unit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	s := newSubscription(&fakeCaller{})

	err := s.UpdateContext(ctx, "mysub")

	require.ErrorIs(t, err, context.Canceled)
}
