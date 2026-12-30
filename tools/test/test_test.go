package test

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
	out      string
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
	return m.out, nil
}

func (m *fakeCaller) Close() error {
	m.closed = true
	return m.closeErr
}

// defaultOut is the script output returned by fakeCaller on success.
const defaultOut = "200:5"

// Test_Test_Close_Unit tests that Close releases the remote caller.
func Test_Test_Close_Unit(t *testing.T) {
	conn := &fakeCaller{}
	s := &Test{remote: conn}

	err := s.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

// Test_Test_Close_RemoteError tests that Close propagates a remote close
// error and still marks the caller closed.
func Test_Test_Close_RemoteError_Unit(t *testing.T) {
	conn := &fakeCaller{closeErr: errors.New("boom")}
	s := &Test{remote: conn}

	err := s.Close()

	require.ErrorIs(t, err, conn.closeErr)
	require.True(t, conn.closed)
}

// Test_Test_PingURLContext_NoIDs tests that no IDs returns an error.
func Test_Test_PingURLContext_NoIDs_Unit(t *testing.T) {
	s := &Test{remote: &fakeCaller{}}

	result, err := s.PingURLContext(context.Background())

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.Nil(t, result)
}

// Test_Test_PingURLContext_BlankID tests that an invalid ID returns an
// error.
func Test_Test_PingURLContext_BlankID_Unit(t *testing.T) {
	s := &Test{remote: &fakeCaller{}}

	result, err := s.PingURLContext(context.Background(), "  ")

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.Nil(t, result)
}

// Test_Test_PingURLContext_Single tests measuring a single node delivers one
// State with StatusOK.
func Test_Test_PingURLContext_Single_Unit(t *testing.T) {
	inv := &fakeCaller{out: defaultOut}
	s := &Test{remote: inv}

	result, err := s.PingURLContext(context.Background(), "node1")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "node1", r.Proxy())
	require.Equal(t, StatusOK, r.Status())
	require.Nil(t, r.Error())

	require.Len(t, inv.queries, 1)
	require.Equal(t, "/usr/share/passwall2/test.sh", inv.queries[0].command)
	require.Equal(t, []string{"url_test_node", "node1"}, inv.queries[0].args)
}

// Test_Test_PingURLContext_Multiple tests measuring multiple nodes delivers
// one State per ID.
func Test_Test_PingURLContext_Multiple_Unit(t *testing.T) {
	inv := &fakeCaller{out: defaultOut}
	s := &Test{remote: inv}

	result, err := s.PingURLContext(context.Background(), "node1", "node2")

	require.NoError(t, err)
	require.NotNil(t, result)

	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		r := <-result
		require.NotEmpty(t, r.Proxy())
		seen[r.Proxy()] = true
		require.Equal(t, StatusOK, r.Status())
		require.Nil(t, r.Error())
	}
	require.True(t, seen["node1"])
	require.True(t, seen["node2"])
	require.Len(t, inv.queries, 2)
}

// Test_Test_PingURLContext_QueryError tests that a query failure delivers a
// State with StatusFailure and the wrapped error.
func Test_Test_PingURLContext_QueryError_Unit(t *testing.T) {
	boom := errors.New("script failed")
	inv := &fakeCaller{err: boom}
	s := &Test{remote: inv}

	result, err := s.PingURLContext(context.Background(), "node1")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "node1", r.Proxy())
	require.Equal(t, StatusFailure, r.Status())
	require.ErrorIs(t, r.Error(), boom)
	require.EqualError(t, r.Error(), "script failed")

	_, ok := <-result
	require.False(t, ok, "failed probe must emit exactly one state")
}

// Test_Test_PingURLContext_UtilityNotInstalled tests that a missing utility is
// classified as ErrUtilityNotInstalled.
func Test_Test_PingURLContext_UtilityNotInstalled_Unit(t *testing.T) {
	inv := &fakeCaller{err: fmt.Errorf("go-rpc: %w", rpc.ErrUtilityNotInstalled)}
	s := &Test{remote: inv}

	result, err := s.PingURLContext(context.Background(), "node1")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "node1", r.Proxy())
	require.Equal(t, StatusFailure, r.Status())
	require.ErrorIs(t, r.Error(), ErrUtilityNotInstalled)
	require.EqualError(t, r.Error(), "passwall-test: utility is not installed")
}

// Test_Test_PingURLContext_CantConvert tests that unparseable script output
// delivers a State with StatusFailure and ErrContentsDamaged.
func Test_Test_PingURLContext_CantConvert_Unit(t *testing.T) {
	inv := &fakeCaller{out: "not-a-state"}
	s := &Test{remote: inv}

	result, err := s.PingURLContext(context.Background(), "node1")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "node1", r.Proxy())
	require.Equal(t, StatusFailure, r.Status())
	require.ErrorIs(t, r.Error(), ErrContentsDamaged)
	require.EqualError(t, r.Error(), "passwall-test: contents are damaged")
}

// Test_Test_PingURLContext_TimedOut tests that an unexpected HTTP status
// delivers a State with StatusFailure and ErrTimedOut.
func Test_Test_PingURLContext_TimedOut_Unit(t *testing.T) {
	inv := &fakeCaller{out: "503:5"}
	s := &Test{remote: inv}

	result, err := s.PingURLContext(context.Background(), "node1")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "node1", r.Proxy())
	require.Equal(t, StatusFailure, r.Status())
	require.ErrorIs(t, r.Error(), ErrTimedOut)
	require.EqualError(t, r.Error(), "passwall-test: timed out")
}

// Test_Test_PingURLContext_ConcurrencyLimit tests that at most the configured
// number of probes run at once.
func Test_Test_PingURLContext_ConcurrencyLimit_Unit(t *testing.T) {
	const limit = 2

	var (
		mu     sync.Mutex
		active int
		peak   int
	)

	release := make(chan struct{})

	inv := &fakeCaller{
		onQueryContext: func(ctx context.Context, command string, arguments []string) (string, error) {
			mu.Lock()
			active++
			if active > peak {
				peak = active
			}
			mu.Unlock()

			defer func() {
				mu.Lock()
				active--
				mu.Unlock()
			}()

			select {
			case <-release:
				return defaultOut, nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		},
	}

	s := NewWithConfig(Config{ConcurrencyLimit: limit}, inv)

	result, err := s.PingURLContext(context.Background(), "n1", "n2", "n3", "n4", "n5")
	require.NoError(t, err)
	require.NotNil(t, result)

	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return active == limit
	}, time.Second, time.Millisecond)

	time.Sleep(20 * time.Millisecond)

	mu.Lock()
	require.Equal(t, limit, active)
	require.Equal(t, limit, peak)
	mu.Unlock()

	close(release)

	count := 0
	for r := range result {
		require.Equal(t, StatusOK, r.Status())
		count++
	}
	require.Equal(t, 5, count)

	mu.Lock()
	require.Equal(t, limit, peak)
	mu.Unlock()
}

// Test_Test_PingURLContext_Cancellation tests that cancelling ctx stops probes,
// closes the channel promptly, and drops undelivered states.
func Test_Test_PingURLContext_Cancellation_Unit(t *testing.T) {
	started := make(chan struct{}, 2)

	inv := &fakeCaller{
		onQueryContext: func(ctx context.Context, command string, arguments []string) (string, error) {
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

	result, err := s.PingURLContext(ctx, "node1", "node2")
	require.NoError(t, err)
	require.NotNil(t, result)

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("probe did not start")
	}

	cancel()

	select {
	case _, ok := <-result:
		require.False(t, ok, "cancelled probes must not emit states")
	case <-time.After(time.Second):
		t.Fatal("channel was not closed after cancellation")
	}
}

// Test_Test_PingURLContext_ProbeTimeout tests that a probe is bounded by
// Config.ProbeTimeout and reports ErrTimedOut.
func Test_Test_PingURLContext_ProbeTimeout_Unit(t *testing.T) {
	inv := &fakeCaller{
		onQueryContext: func(ctx context.Context, command string, arguments []string) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		},
	}

	s := NewWithConfig(Config{ProbeTimeout: 20 * time.Millisecond}, inv)

	start := time.Now()
	result, err := s.PingURLContext(context.Background(), "node1")
	require.NoError(t, err)
	require.NotNil(t, result)

	select {
	case r, ok := <-result:
		require.True(t, ok)
		require.Equal(t, "node1", r.Proxy())
		require.Equal(t, StatusFailure, r.Status())
		require.ErrorIs(t, r.Error(), ErrTimedOut)
		require.EqualError(t, r.Error(), "passwall-test: timed out")
	case <-time.After(time.Second):
		t.Fatal("probe was not bounded by its timeout")
	}

	require.Less(t, time.Since(start), time.Second)

	_, ok := <-result
	require.False(t, ok)
}

// Test_Config_Defaults tests that the zero Config selects the defaults and
// explicit values are preserved.
func Test_Config_Defaults_Unit(t *testing.T) {
	var zero Config

	require.Equal(t, concurrencyLimit, zero.concurrencyLimit())
	require.Equal(t, probeTimeout, zero.probeTimeout())

	custom := Config{ConcurrencyLimit: 1, ProbeTimeout: time.Second}

	require.Equal(t, 1, custom.concurrencyLimit())
	require.Equal(t, time.Second, custom.probeTimeout())
}
