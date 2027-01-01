package ping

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

	if err := ctx.Err(); err != nil {
		return "", err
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

const defaultOut = "200:5"

func Test_Node_New_Unit(t *testing.T) {
	inv := &fakeCaller{}
	n := New(inv)

	require.NotNil(t, n)
	require.Equal(t, Config{}, n.config)
	require.Equal(t, Caller(inv), n.call)

	require.NoError(t, n.Close())
	require.True(t, inv.closed)

	def := New()
	require.NotNil(t, def)
	require.NoError(t, def.Close())
}

func Test_Node_NewWithConfig_NilCaller_Unit(t *testing.T) {
	n := NewWithConfig(Config{ProbeTimeout: time.Second})

	require.NotNil(t, n)
	require.Equal(t, time.Second, n.config.ProbeTimeout)
	require.NotNil(t, n.call)
	require.NoError(t, n.Close())
}

func Test_NewSSH_InvalidConfig_Unit(t *testing.T) {
	ssh, err := NewSSH(SSHConfig{Timeout: time.Millisecond})

	require.Error(t, err)
	require.Nil(t, ssh)
}

func Test_Node_Close_Unit(t *testing.T) {
	conn := &fakeCaller{}
	n := &Node{call: conn}

	err := n.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

func Test_Node_Close_RemoteError_Unit(t *testing.T) {
	conn := &fakeCaller{closeErr: errors.New("boom")}
	n := &Node{call: conn}

	err := n.Close()

	require.ErrorIs(t, err, conn.closeErr)
	require.True(t, conn.closed)
}

func Test_Node_Ping_BlankID_Unit(t *testing.T) {
	n := &Node{call: &fakeCaller{}}

	_, err := n.Ping("  ")

	require.ErrorIs(t, err, ErrArgumentsMalformed)
}

func Test_Node_Ping_Single_Unit(t *testing.T) {
	inv := &fakeCaller{out: defaultOut}
	n := &Node{call: inv}

	delay, err := n.Ping("node1")

	require.NoError(t, err)
	require.Equal(t, 5*time.Second, delay)

	require.Len(t, inv.queries, 1)
	require.Equal(t, "/usr/share/passwall2/test.sh", inv.queries[0].command)
	require.Equal(t, []string{"url_test_node", "node1"}, inv.queries[0].args)
}

func Test_Node_Ping_SuccessCodes_Unit(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want time.Duration
	}{
		{name: "200", out: "200:1.5", want: 1500 * time.Millisecond},
		{name: "204", out: "204:0", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := &fakeCaller{out: tt.out}
			n := &Node{call: inv}

			delay, err := n.Ping("node1")

			require.NoError(t, err)
			require.Equal(t, tt.want, delay)
		})
	}
}

func Test_Node_PingContext_QueryError_Unit(t *testing.T) {
	boom := errors.New("script failed")
	inv := &fakeCaller{err: boom}
	n := &Node{call: inv}

	_, err := n.PingContext(context.Background(), "node1")

	require.ErrorIs(t, err, boom)
	require.EqualError(t, err, "script failed")
}

func Test_Node_PingContext_UtilityNotInstalled_Unit(t *testing.T) {
	inv := &fakeCaller{err: fmt.Errorf("go-rpc: %w", rpc.ErrUtilityNotInstalled)}
	n := &Node{call: inv}

	_, err := n.PingContext(context.Background(), "node1")

	require.ErrorIs(t, err, ErrUtilityNotInstalled)
	require.EqualError(t, err, "passwall-ping: utility is not installed")
}

func Test_Node_PingContext_CantConvert_Unit(t *testing.T) {
	inv := &fakeCaller{out: "not-a-state"}
	n := &Node{call: inv}

	_, err := n.PingContext(context.Background(), "node1")

	require.ErrorIs(t, err, ErrContentsDamaged)
	require.EqualError(t, err, "passwall-ping: contents are damaged")
}

func Test_Node_PingContext_TimedOut_Unit(t *testing.T) {
	inv := &fakeCaller{out: "503:5"}
	n := &Node{call: inv}

	_, err := n.PingContext(context.Background(), "node1")

	require.ErrorIs(t, err, ErrNodeTimedOut)
	require.EqualError(t, err, "passwall-ping: node timed out")
}

func Test_Node_PingContext_ProbeTimeout_Unit(t *testing.T) {
	inv := &fakeCaller{
		onQueryContext: func(ctx context.Context, command string, arguments []string) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		},
	}

	n := NewWithConfig(Config{ProbeTimeout: 20 * time.Millisecond}, inv)

	start := time.Now()
	_, err := n.PingContext(context.Background(), "node1")

	require.ErrorIs(t, err, ErrNodeTimedOut)
	require.EqualError(t, err, "passwall-ping: node timed out")
	require.Less(t, time.Since(start), time.Second)
}

func Test_Node_PingContext_ContextCanceled_Unit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	n := New(&fakeCaller{})

	_, err := n.PingContext(ctx, "node1")

	require.ErrorIs(t, err, context.Canceled)
}

func Test_Config_Defaults_Unit(t *testing.T) {
	var zero Config

	require.Equal(t, probeTimeout, zero.probeTimeout())

	negative := Config{ProbeTimeout: -time.Second}
	require.Equal(t, probeTimeout, negative.probeTimeout())

	custom := Config{ProbeTimeout: time.Second}
	require.Equal(t, time.Second, custom.probeTimeout())
}
