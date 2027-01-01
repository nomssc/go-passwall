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

	onQueryContext func(ctx context.Context, command string, arguments []string) (string, error)
}

func (m *fakeCaller) Query(command string, arguments []string) (string, error) {
	return "", nil
}

func (m *fakeCaller) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	m.mu.Lock()
	m.queries = append(m.queries, struct {
		command string
		args    []string
	}{command, arguments})
	hook := m.onQueryContext
	m.mu.Unlock()

	if hook != nil {
		return hook(ctx, command, arguments)
	}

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

func Test_Subscription_New_Unit(t *testing.T) {
	inv := &fakeCaller{}
	s := New(inv)

	require.NotNil(t, s)
	require.Equal(t, Config{}, s.config)
	require.Equal(t, Caller(inv), s.call)

	require.NoError(t, s.Close())
	require.True(t, inv.closed)

	def := New()
	require.NotNil(t, def)
	require.NoError(t, def.Close())
}

func Test_Subscription_NewWithConfig_NilCaller_Unit(t *testing.T) {
	s := NewWithConfig(Config{RestartSettle: time.Millisecond})

	require.NotNil(t, s)
	require.NotNil(t, s.call)
	require.NoError(t, s.Close())
}

func Test_NewSSH_InvalidConfig_Unit(t *testing.T) {
	ssh, err := NewSSH(SSHConfig{Timeout: time.Millisecond})

	require.Error(t, err)
	require.Nil(t, ssh)
}

func Test_Config_Defaults_Unit(t *testing.T) {
	var zero Config

	require.Equal(t, restartSettle, zero.restartSettle())

	negative := Config{RestartSettle: -time.Second}
	require.Equal(t, restartSettle, negative.restartSettle())

	custom := Config{RestartSettle: time.Second}
	require.Equal(t, time.Second, custom.restartSettle())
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
	inv := &fakeCaller{}
	s := &Subscription{call: inv}

	err := s.Update("  ")

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.Empty(t, inv.queries)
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

func Test_Subscription_UpdateContext_QueryError_CanceledContext_Unit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	inv := &fakeCaller{
		onQueryContext: func(context.Context, string, []string) (string, error) {
			cancel()
			return "", errors.New("script failed")
		},
	}
	s := &Subscription{call: inv}

	err := s.UpdateContext(ctx, "mysub")

	require.ErrorIs(t, err, context.Canceled)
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

func Test_Subscription_UpdateContext_RestartSettleTimeout_Unit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	s := NewWithConfig(Config{RestartSettle: time.Second}, &fakeCaller{})

	start := time.Now()
	err := s.UpdateContext(ctx, "mysub")

	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Less(t, time.Since(start), time.Second)
}

func Test_Subscription_UpdateContext_ContextCanceled_Unit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	s := newSubscription(&fakeCaller{})

	err := s.UpdateContext(ctx, "mysub")

	require.ErrorIs(t, err, context.Canceled)
}
