package gopasswall

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fakeMeasurer implements Measurer and records the last invocation.
type fakeMeasurer struct {
	ctx   context.Context
	id    string
	delay time.Duration
	err   error
	calls int
}

func (f *fakeMeasurer) PingContext(ctx context.Context, id string) (time.Duration, error) {
	f.ctx = ctx
	f.id = id
	f.calls++

	return f.delay, f.err
}

func Test_Node_Ping_Unit(t *testing.T) {
	type ctxKey struct{}

	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")
	fake := &fakeMeasurer{delay: 1500 * time.Millisecond}
	n := &Node{id: "node1", measurement: fake}

	delay, err := n.PingContext(ctx)

	require.NoError(t, err)
	require.Equal(t, 1500*time.Millisecond, delay)
	require.Equal(t, ctx, fake.ctx)
	require.Equal(t, "node1", fake.id)

	delay, err = n.Ping()

	require.NoError(t, err)
	require.Equal(t, 1500*time.Millisecond, delay)
	require.NotNil(t, fake.ctx)
	require.Equal(t, 2, fake.calls)
}

func Test_Node_Ping_Error_Unit(t *testing.T) {
	boom := errors.New("boom")
	n := &Node{id: "node1", measurement: &fakeMeasurer{err: boom}}

	_, err := n.PingContext(context.Background())

	require.ErrorIs(t, err, boom)
}

func Test_Node_Ping_Guards_Unit(t *testing.T) {
	t.Run("missing measurer", func(t *testing.T) {
		n := &Node{id: "node1"}

		_, err := n.PingContext(context.Background())

		require.EqualError(t, err, "go-passwall: measurer is not configured")
	})

	t.Run("empty id", func(t *testing.T) {
		fake := &fakeMeasurer{}
		n := &Node{measurement: fake}

		_, err := n.PingContext(context.Background())

		require.ErrorIs(t, err, ErrArgumentsMalformed)
		require.Zero(t, fake.calls)
	})
}

func Test_Node_Values_Nil_Unit(t *testing.T) {
	n := &Node{id: "node1"}

	require.Equal(t, "node1", n.ID())
	require.Nil(t, n.Name())
	require.Nil(t, n.Protocol())
	require.Nil(t, n.Group())
}

func Test_NodeList_All_Integration_Unit(t *testing.T) {
	const nodesOutput = "" +
		"passwall2.node1=nodes\n" +
		"passwall2.node1.remarks='First'\n" +
		"passwall2.node2=nodes\n" +
		"passwall2.node2.remarks='Second'\n"

	responses := map[string]string{
		strings.Join([]string{"-d", "\x1f", "show", "passwall2"}, " "): nodesOutput,
		strings.Join([]string{"url_test_node", "node1"}, " "):          "200:1.5",
	}

	conn := &fakeCaller{
		respond: func(_ context.Context, command string, args []string) (string, error) {
			switch command {
			case "uci", "/usr/share/passwall2/test.sh":
				if out, ok := responses[strings.Join(args, " ")]; ok {
					return out, nil
				}
			}

			return "", fmt.Errorf("unexpected call %q %v", command, args)
		},
	}

	pw := New(conn)

	type ctxKey struct{}

	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")

	nodes, err := pw.UCI().NodeList().AllContext(ctx)
	require.NoError(t, err)
	require.Len(t, nodes, 2)
	require.Equal(t, "node1", nodes[0].ID())
	require.Equal(t, "node2", nodes[1].ID())

	delay, err := nodes[0].PingContext(ctx)
	require.NoError(t, err)
	require.Equal(t, 1500*time.Millisecond, delay)

	call := conn.lastCall()
	require.Equal(t, "/usr/share/passwall2/test.sh", call.command)
	require.Equal(t, []string{"url_test_node", "node1"}, call.args)
	require.Equal(t, "marker", call.ctx.Value(ctxKey{}))
	_, hasDeadline := call.ctx.Deadline()
	require.True(t, hasDeadline)
}
