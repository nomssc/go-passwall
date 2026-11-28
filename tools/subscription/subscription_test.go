package subscription

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeInvoker implements Invoker
type fakeInvoker struct {
	calls     int
	ctx       context.Context
	command   string
	arguments []string
	code      int
	err       error
}

func (m *fakeInvoker) ProcessContext(ctx context.Context, command string, arguments ...string) (int, error) {
	m.calls++
	m.ctx = ctx
	m.command = command
	m.arguments = append([]string(nil), arguments...)
	return m.code, m.err
}

// fakeConnector implements Connector
type fakeConnector struct {
	route      []string
	routeCalls int
	closed     bool
	closeErr   error
}

func (m *fakeConnector) Route() []string                           { m.routeCalls++; return m.route }
func (m *fakeConnector) Close() error                              { m.closed = true; return m.closeErr }
func (m *fakeConnector) PrepareRemote(arguments []string) []string { return arguments }

// Test_Subscription_Close_Unit tests closing a subscription.
func Test_Subscription_Close_Unit(t *testing.T) {
	conn := &fakeConnector{}
	s := &Subscription{
		limit:      5,
		invocation: &fakeInvoker{},
		connection: conn,
		authentic:  true,
	}

	err := s.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

// Test_Subscription_Close_Uninitialized_Unit tests closing an uninitialized subscription.
func Test_Subscription_Close_Uninitialized_Unit(t *testing.T) {
	conn := &fakeConnector{}
	s := &Subscription{
		connection: conn,
		authentic:  false,
	}

	err := s.Close()

	require.ErrorIs(t, err, ErrNotInitialized)
	require.False(t, conn.closed)
}

// Test_Subscription_RefreshContext_NoIDs_Unit tests that no IDs returns an error.
func Test_Subscription_RefreshContext_NoIDs_Unit(t *testing.T) {
	s := &Subscription{
		limit:      5,
		invocation: &fakeInvoker{},
		connection: &fakeConnector{},
		authentic:  true,
	}

	result, err := s.RefreshContext(context.Background())

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedID)
	require.Nil(t, result)
}

// Test_Subscription_RefreshContext_BlankID_Unit tests that a blank ID returns an error.
func Test_Subscription_RefreshContext_BlankID_Unit(t *testing.T) {
	s := &Subscription{
		limit:      5,
		invocation: &fakeInvoker{},
		connection: &fakeConnector{},
		authentic:  true,
	}

	result, err := s.RefreshContext(context.Background(), "  ")

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedID)
	require.Nil(t, result)
}

// Test_Subscription_RefreshContext_Single_Unit tests refreshing a single subscription.
func Test_Subscription_RefreshContext_Single_Unit(t *testing.T) {
	inv := &fakeInvoker{}
	s := &Subscription{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		authentic:  true,
	}

	result, err := s.RefreshContext(context.Background(), "my-sub")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "my-sub", r.Subscription())
	require.Equal(t, StatusOK, r.Status())
	require.Nil(t, r.Error())

	require.Equal(t, 1, inv.calls)
}

// Test_Subscription_RefreshContext_Multiple_Unit tests refreshing multiple subscriptions.
func Test_Subscription_RefreshContext_Multiple_Unit(t *testing.T) {
	inv := &fakeInvoker{}
	s := &Subscription{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		authentic:  true,
	}

	result, err := s.RefreshContext(context.Background(), "sub-a", "sub-b")

	require.NoError(t, err)
	require.NotNil(t, result)

	for i := 0; i < 2; i++ {
		r := <-result
		require.NotEmpty(t, r.Subscription())
	}

	require.Equal(t, 2, inv.calls)
}

// Test_Subscription_RefreshContext_Uninitialized_Unit tests refreshing when uninitialized.
func Test_Subscription_RefreshContext_Uninitialized_Unit(t *testing.T) {
	s := &Subscription{
		authentic: false,
	}

	result, err := s.RefreshContext(context.Background(), "my-sub")

	require.ErrorIs(t, err, ErrNotInitialized)
	require.Nil(t, result)
}

// Test_Subscription_StartContext_Success_Unit tests successful start context.
func Test_Subscription_StartContext_Success_Unit(t *testing.T) {
	inv := &fakeInvoker{
		code: 0,
	}
	s := &Subscription{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		authentic:  true,
	}

	result := s.startContext(context.Background(), []string{"lua", "/usr/share/passwall2/subscribe.lua", "start", "my-sub"}, "my-sub")

	require.Equal(t, "my-sub", result.Subscription())
	require.Equal(t, StatusOK, result.Status())
	require.Nil(t, result.Error())
}

// Test_Subscription_StartContext_NotInstalled_Unit tests failure when binary is missing.
func Test_Subscription_StartContext_NotInstalled_Unit(t *testing.T) {
	inv := &fakeInvoker{
		code: 127,
		err:  errors.New("exit status 127"),
	}
	s := &Subscription{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		authentic:  true,
	}

	result := s.startContext(context.Background(), []string{"lua", "/usr/share/passwall2/subscribe.lua", "start", "my-sub"}, "my-sub")

	require.Equal(t, "my-sub", result.Subscription())
	require.Equal(t, StatusFailure, result.Status())
	require.ErrorIs(t, result.Error(), ErrNotInstalled)
}

// Test_Subscription_StartContext_ConnectionUnavailable_Unit tests failure on connection error.
func Test_Subscription_StartContext_ConnectionUnavailable_Unit(t *testing.T) {
	inv := &fakeInvoker{
		code: 255,
		err:  errors.New("connection closed"),
	}
	s := &Subscription{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		authentic:  true,
	}

	result := s.startContext(context.Background(), []string{"lua", "/usr/share/passwall2/subscribe.lua", "start", "my-sub"}, "my-sub")

	require.Equal(t, "my-sub", result.Subscription())
	require.Equal(t, StatusFailure, result.Status())
	require.ErrorIs(t, result.Error(), ErrConnectionUnavailable)
}

// Test_Subscription_StartContext_Failure_Unit tests generic failure.
func Test_Subscription_StartContext_Failure_Unit(t *testing.T) {
	inv := &fakeInvoker{
		code: 1,
		err:  errors.New("some error"),
	}
	s := &Subscription{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		authentic:  true,
	}

	result := s.startContext(context.Background(), []string{"lua", "/usr/share/passwall2/subscribe.lua", "start", "my-sub"}, "my-sub")

	require.Equal(t, "my-sub", result.Subscription())
	require.Equal(t, StatusFailure, result.Status())
	require.Error(t, result.Error())
}
