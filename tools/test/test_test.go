package test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeInvoker implements the test Invoker.
type fakeInvoker struct {
	calls     int
	ctx       context.Context
	command   string
	arguments []string
	out       string
	code      int
	err       error
}

func (m *fakeInvoker) ProcessContext(ctx context.Context, command string, arguments ...string) (string, int, error) {
	m.calls++
	m.ctx = ctx
	m.command = command
	m.arguments = append([]string(nil), arguments...)
	return m.out, m.code, m.err
}

// fakeConnector implements the test Connector.
type fakeConnector struct {
	route      []string
	routeCalls int
	closed     bool
	closeErr   error
}

func (m *fakeConnector) Route() []string                           { m.routeCalls++; return m.route }
func (m *fakeConnector) Close() error                              { m.closed = true; return m.closeErr }
func (m *fakeConnector) PrepareRemote(arguments []string) []string { return arguments }

// Test_Test_Close_Unit tests closing the test runner.
func Test_Test_Close_Unit(t *testing.T) {
	conn := &fakeConnector{}
	s := &Test{
		limit:      5,
		invocation: &fakeInvoker{},
		connection: conn,
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	err := s.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

// Test_Test_Close_Uninitialized_Unit tests closing an uninitialized test runner.
func Test_Test_Close_Uninitialized_Unit(t *testing.T) {
	conn := &fakeConnector{}
	s := &Test{
		connection: conn,
		authentic:  false,
	}

	err := s.Close()

	require.ErrorIs(t, err, ErrNotInitialized)
	require.False(t, conn.closed)
}

// Test_Test_PingURLContext_NoIDs_Unit tests no IDs.
func Test_Test_PingURLContext_NoIDs_Unit(t *testing.T) {
	s := &Test{
		limit:      5,
		invocation: &fakeInvoker{},
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	result, err := s.PingURLContext(context.Background())

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedID)
	require.Nil(t, result)
}

// Test_Test_PingURLContext_BlankID_Unit tests a blank ID.
func Test_Test_PingURLContext_BlankID_Unit(t *testing.T) {
	s := &Test{
		limit:      5,
		invocation: &fakeInvoker{},
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	result, err := s.PingURLContext(context.Background(), "  ")

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedID)
	require.Nil(t, result)
}

// Test_Test_PingURLContext_Single_Unit tests a single ping.
func Test_Test_PingURLContext_Single_Unit(t *testing.T) {
	inv := &fakeInvoker{
		out: "200:5",
	}
	s := &Test{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	result, err := s.PingURLContext(context.Background(), "node-1")

	require.NoError(t, err)
	require.NotNil(t, result)

	r := <-result
	require.Equal(t, "node-1", r.Proxy())
	require.Equal(t, StatusOK, r.Status())
	require.Nil(t, r.Error())
}

// Test_Test_PingURLContext_Multiple_Unit tests multiple pings.
func Test_Test_PingURLContext_Multiple_Unit(t *testing.T) {
	inv := &fakeInvoker{
		out: "200:5",
	}
	s := &Test{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	result, err := s.PingURLContext(context.Background(), "node-1", "node-2")

	require.NoError(t, err)
	require.NotNil(t, result)

	for i := 0; i < 2; i++ {
		r := <-result
		require.NotEmpty(t, r.Proxy())
	}
}

// Test_Test_PingURLContext_Uninitialized_Unit tests uninitialized.
func Test_Test_PingURLContext_Uninitialized_Unit(t *testing.T) {
	s := &Test{
		authentic: false,
	}

	result, err := s.PingURLContext(context.Background(), "node-1")

	require.ErrorIs(t, err, ErrNotInitialized)
	require.Nil(t, result)
}

// Test_Test_MeasureContext_Success_Unit tests measuring a successful response.
func Test_Test_MeasureContext_Success_Unit(t *testing.T) {
	inv := &fakeInvoker{
		out: "200:5",
	}
	s := &Test{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	state := s.measureContext(context.Background(), []string{"sh", "-c", "echo 200:5"}, "node-1")

	require.Equal(t, "node-1", state.Proxy())
	require.Equal(t, StatusOK, state.Status())
	require.Nil(t, state.Error())
}

// Test_Test_MeasureContext_TimedOut_Unit tests a timed-out response.
func Test_Test_MeasureContext_TimedOut_Unit(t *testing.T) {
	inv := &fakeInvoker{
		out: "500:5",
	}
	s := &Test{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	state := s.measureContext(context.Background(), []string{"sh", "-c", "echo 500:5"}, "node-1")

	require.Equal(t, "node-1", state.Proxy())
	require.Equal(t, StatusFailure, state.Status())
	require.ErrorIs(t, state.Error(), ErrTimedOut)
}

// Test_Test_MeasureContext_CantConvert_Unit tests an unparseable response.
func Test_Test_MeasureContext_CantConvert_Unit(t *testing.T) {
	inv := &fakeInvoker{
		out: "not-a-state",
	}
	s := &Test{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	state := s.measureContext(context.Background(), []string{"sh", "-c", "echo not-a-state"}, "node-1")

	require.Equal(t, "node-1", state.Proxy())
	require.Equal(t, StatusFailure, state.Status())
	require.ErrorIs(t, state.Error(), ErrCantConvert)
}

// Test_Test_MeasureContext_NotInstalled_Unit tests invocation failure with code 127.
func Test_Test_MeasureContext_NotInstalled_Unit(t *testing.T) {
	inv := &fakeInvoker{
		code: 127,
		err:  errors.New("exit status 127"),
	}
	s := &Test{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	state := s.measureContext(context.Background(), []string{"sh", "-c", "exit 127"}, "node-1")

	require.Equal(t, "node-1", state.Proxy())
	require.Equal(t, StatusFailure, state.Status())
	require.ErrorIs(t, state.Error(), ErrNotInstalled)
}

// Test_Test_MeasureContext_ConnectionUnavailable_Unit tests invocation failure with code 255.
func Test_Test_MeasureContext_ConnectionUnavailable_Unit(t *testing.T) {
	inv := &fakeInvoker{
		code: 255,
		err:  errors.New("connection closed"),
	}
	s := &Test{
		limit:      5,
		invocation: inv,
		connection: &fakeConnector{},
		script:     "/usr/share/passwall2/test.sh",
		authentic:  true,
	}

	state := s.measureContext(context.Background(), []string{"sh", "-c", "exit 255"}, "node-1")

	require.Equal(t, "node-1", state.Proxy())
	require.Equal(t, StatusFailure, state.Status())
	require.ErrorIs(t, state.Error(), ErrConnectionUnavailable)
}
