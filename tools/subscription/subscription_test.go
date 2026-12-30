package subscription

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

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

func (m *fakeCaller) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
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

func newSubscription(remote ...Caller) *Subscription {
	return New(remote...)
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
	s := &Subscription{remote: inv}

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
	s := &Subscription{remote: inv}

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
	require.EqualError(t, r.Error(), "subscription: utility is not installed")
}
