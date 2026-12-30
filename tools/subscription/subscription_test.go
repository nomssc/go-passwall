package subscription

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

// Test_Subscription_Close_Unit tests that Close releases the remote caller.
func Test_Subscription_Close_Unit(t *testing.T) {
	conn := &fakeCaller{}
	s := &Subscription{remote: conn}

	err := s.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

// Test_Subscription_Close_RemoteError tests that Close propagates a remote
// close error and still marks the caller closed.
func Test_Subscription_Close_RemoteError_Unit(t *testing.T) {
	conn := &fakeCaller{closeErr: errors.New("boom")}
	s := &Subscription{remote: conn}

	err := s.Close()

	require.ErrorIs(t, err, conn.closeErr)
	require.True(t, conn.closed)
}

// Test_Subscription_RefreshContext_NoIDs tests that no IDs returns an error.
func Test_Subscription_RefreshContext_NoIDs_Unit(t *testing.T) {
	s := &Subscription{remote: &fakeCaller{}}

	result, err := s.RefreshContext(context.Background())

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.Nil(t, result)
}

// Test_Subscription_RefreshContext_BlankID tests that a blank ID returns an
// error.
func Test_Subscription_RefreshContext_BlankID_Unit(t *testing.T) {
	s := &Subscription{remote: &fakeCaller{}}

	result, err := s.RefreshContext(context.Background(), "  ")

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.Nil(t, result)
}

// Test_Subscription_RefreshContext_Single tests refreshing a single
// subscription delivers one Result with StatusOK.
func Test_Subscription_RefreshContext_Single_Unit(t *testing.T) {
	inv := &fakeCaller{}
	s := newSubscription(inv)

	result, err := s.RefreshContext(context.Background(), "mysub")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "mysub", r.Subscription())
	require.Equal(t, StatusOK, r.Status())
	require.Nil(t, r.Error())

	require.Len(t, inv.queries, 1)
	require.Equal(t, "lua", inv.queries[0].command)
	require.Equal(t, []string{"/usr/share/passwall2/subscribe.lua", "start", "mysub"}, inv.queries[0].args)
}

// Test_Subscription_RefreshContext_Multiple tests refreshing multiple
// subscriptions delivers one Result per ID.
func Test_Subscription_RefreshContext_Multiple_Unit(t *testing.T) {
	inv := &fakeCaller{}
	s := newSubscription(inv)

	result, err := s.RefreshContext(context.Background(), "suba", "subb")

	require.NoError(t, err)
	require.NotNil(t, result)

	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		r := <-result
		require.NotEmpty(t, r.Subscription())
		seen[r.Subscription()] = true
		require.Equal(t, StatusOK, r.Status())
		require.Nil(t, r.Error())
	}
	require.True(t, seen["suba"])
	require.True(t, seen["subb"])
	require.Len(t, inv.queries, 2)
	require.Equal(t, "lua", inv.queries[0].command)
	require.Equal(t, []string{"/usr/share/passwall2/subscribe.lua", "start", "suba"}, inv.queries[0].args)
	require.Equal(t, "lua", inv.queries[1].command)
	require.Equal(t, []string{"/usr/share/passwall2/subscribe.lua", "start", "subb"}, inv.queries[1].args)
}

// Test_Subscription_RefreshContext_QueryError tests that a query failure
// delivers a Result with StatusFailure and the wrapped error.
func Test_Subscription_RefreshContext_QueryError_Unit(t *testing.T) {
	boom := errors.New("script failed")
	inv := &fakeCaller{err: boom}
	s := &Subscription{remote: inv}

	result, err := s.RefreshContext(context.Background(), "mysub")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "mysub", r.Subscription())
	require.Equal(t, StatusFailure, r.Status())
	require.ErrorIs(t, r.Error(), boom)
	require.EqualError(t, r.Error(), "script failed")

	_, ok := <-result
	require.False(t, ok, "failed refresh must emit exactly one result")
}

// Test_Subscription_RefreshContext_UtilityNotInstalled tests that a missing
// utility is classified as ErrUtilityNotInstalled.
func Test_Subscription_RefreshContext_UtilityNotInstalled_Unit(t *testing.T) {
	inv := &fakeCaller{err: fmt.Errorf("go-rpc: %w", rpc.ErrUtilityNotInstalled)}
	s := &Subscription{remote: inv}

	result, err := s.RefreshContext(context.Background(), "mysub")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "mysub", r.Subscription())
	require.Equal(t, StatusFailure, r.Status())
	require.ErrorIs(t, r.Error(), ErrUtilityNotInstalled)
	require.EqualError(t, r.Error(), "passwall-subscription: utility is not installed")
}

// Test_Subscription_RefreshContext_ConcurrentCalls tests that refreshes are
// serialized across Subscription instances.
func Test_Subscription_RefreshContext_ConcurrentCalls_Unit(t *testing.T) {
	var (
		mu         sync.Mutex
		active     int
		peak       int
		resetPeak  = make(chan struct{})
		firstStart = make(chan struct{}, 1)
	)

	inv := &fakeCaller{
		onQueryContext: func(ctx context.Context, command string, arguments []string) (string, error) {
			if command != "lua" {
				return "ok", nil
			}

			mu.Lock()
			active++
			if active > peak {
				peak = active
			}
			mu.Unlock()

			select {
			case firstStart <- struct{}{}:
			default:
			}

			<-resetPeak

			mu.Lock()
			active--
			mu.Unlock()

			return "ok", nil
		},
	}

	first := newSubscription(inv)
	second := newSubscription(inv)

	firstResult, err := first.RefreshContext(context.Background(), "suba")
	require.NoError(t, err)

	select {
	case <-firstStart:
	case <-time.After(time.Second):
		t.Fatal("first refresh did not start")
	}

	secondResult, err := second.RefreshContext(context.Background(), "subb")
	require.NoError(t, err)

	close(resetPeak)

	require.Equal(t, StatusOK, (<-firstResult).Status())
	require.Equal(t, StatusOK, (<-secondResult).Status())

	mu.Lock()
	require.Equal(t, 1, peak)
	mu.Unlock()
}

// Test_Subscription_RefreshContext_RestartSettle tests that a successful
// result is delivered only after the configured restart settle delay.
func Test_Subscription_RefreshContext_RestartSettle_Unit(t *testing.T) {
	const settle = 50 * time.Millisecond

	inv := &fakeCaller{}
	s := NewWithConfig(Config{RestartSettle: settle}, inv)

	start := time.Now()
	result, err := s.RefreshContext(context.Background(), "mysub")
	require.NoError(t, err)

	select {
	case r := <-result:
		t.Fatalf("result delivered before restart settle: %+v", r)
	default:
	}

	r := <-result
	require.GreaterOrEqual(t, time.Since(start), settle)
	require.Equal(t, "mysub", r.Subscription())
	require.Equal(t, StatusOK, r.Status())
	require.Nil(t, r.Error())

	_, ok := <-result
	require.False(t, ok)
}

// Test_Subscription_RefreshContext_RestartSettleCancellation tests that
// cancelling ctx during the settle delay closes the channel without a result.
func Test_Subscription_RefreshContext_RestartSettleCancellation_Unit(t *testing.T) {
	inv := &fakeCaller{}
	s := NewWithConfig(Config{RestartSettle: time.Hour}, inv)

	ctx, cancel := context.WithCancel(context.Background())
	result, err := s.RefreshContext(ctx, "mysub")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		inv.mu.Lock()
		defer inv.mu.Unlock()
		return len(inv.queries) == 1
	}, time.Second, time.Millisecond)

	cancel()

	select {
	case _, ok := <-result:
		require.False(t, ok, "cancelled refresh must not emit results")
	case <-time.After(time.Second):
		t.Fatal("channel was not closed after cancellation")
	}
}

// Test_Subscription_RefreshContext_Cancellation tests that cancelling ctx stops
// the refresh, closes the channel promptly, and drops undelivered results.
func Test_Subscription_RefreshContext_Cancellation_Unit(t *testing.T) {
	started := make(chan struct{}, 1)

	inv := &fakeCaller{
		onQueryContext: func(ctx context.Context, command string, arguments []string) (string, error) {
			if command != "lua" {
				return "ok", nil
			}

			select {
			case started <- struct{}{}:
			default:
			}

			<-ctx.Done()
			return "", ctx.Err()
		},
	}

	s := New(inv)
	ctx, cancel := context.WithCancel(context.Background())

	result, err := s.RefreshContext(ctx, "mysub")
	require.NoError(t, err)

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("refresh did not start")
	}

	cancel()

	select {
	case _, ok := <-result:
		require.False(t, ok, "cancelled refresh must not emit results")
	case <-time.After(time.Second):
		t.Fatal("channel was not closed after cancellation")
	}
}

// Test_Config_Defaults tests that the zero Config selects the default and
// explicit values are preserved.
func Test_Config_Defaults_Unit(t *testing.T) {
	var zero Config

	require.Equal(t, restartSettle, zero.restartSettle())

	custom := Config{RestartSettle: time.Second}

	require.Equal(t, time.Second, custom.restartSettle())
}
