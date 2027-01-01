package gopasswall

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_UCI_Wrappers_Unit(t *testing.T) {
	const nodeOutput = "" +
		"passwall2.node1=nodes\n" +
		"passwall2.node1.remarks='First'\n" +
		"passwall2.node1.protocol='vless'\n" +
		"passwall2.node1.group='proxy'\n"

	const subscriptionOutput = "" +
		"passwall2.sub1=subscribe_list\n" +
		"passwall2.sub1.remark='Sub'\n"

	responses := map[string]string{
		strings.Join([]string{"-d", "\x1f", "get", "passwall2.@global[0].node"}, " "): "node1",
		strings.Join([]string{"-d", "\x1f", "show", "passwall2.node1"}, " "):          nodeOutput,
		strings.Join([]string{"-d", "\x1f", "get", "passwall2.node1.remarks"}, " "):   "First",
		strings.Join([]string{"-d", "\x1f", "show", "passwall2.sub1"}, " "):           subscriptionOutput,
		strings.Join([]string{"-d", "\x1f", "get", "passwall2.sub1.remark"}, " "):     "Sub",
	}

	conn := &fakeCaller{
		respond: func(_ context.Context, command string, args []string) (string, error) {
			if command != "uci" {
				return "", fmt.Errorf("unexpected command %q", command)
			}

			if out, ok := responses[strings.Join(args, " ")]; ok {
				return out, nil
			}

			return "", nil
		},
	}

	type ctxKey struct{}

	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")
	pw := New(conn)
	uci := pw.UCI()

	lead, err := uci.Global().Node().GetContext(ctx)
	require.NoError(t, err)
	require.Equal(t, "node1", lead)
	call := conn.lastCall()
	require.Equal(t, ctx, call.ctx)
	require.Equal(t, []string{"-d", "\x1f", "get", "passwall2.@global[0].node"}, call.args)

	node, err := uci.NodeList().SingleContext(ctx, "node1")
	require.NoError(t, err)
	require.Equal(t, "node1", node.ID())

	name, err := node.Name().GetContext(ctx)
	require.NoError(t, err)
	require.Equal(t, "First", name)

	require.NoError(t, node.Name().SetContext(ctx, "Updated"))
	call = conn.lastCall()
	require.Equal(t, ctx, call.ctx)
	require.Equal(t, []string{"set", "passwall2.node1.remarks=Updated"}, call.args)

	require.NoError(t, node.Name().DeleteContext(ctx))
	call = conn.lastCall()
	require.Equal(t, ctx, call.ctx)
	require.Equal(t, []string{"delete", "passwall2.node1.remarks"}, call.args)

	subscription, err := uci.SubscriptionList().SingleContext(ctx, "sub1")
	require.NoError(t, err)
	require.Equal(t, "sub1", subscription.ID())

	remark, err := subscription.Name().GetContext(ctx)
	require.NoError(t, err)
	require.Equal(t, "Sub", remark)

	require.NoError(t, uci.Commit("node"))
	call = conn.lastCall()
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"commit", "passwall2.node"}, call.args)

	require.NoError(t, uci.CommitContext(ctx, "@global[0]", "node"))
	call = conn.lastCall()
	require.Equal(t, ctx, call.ctx)
	require.Equal(t, []string{"commit", "passwall2.@global[0].node"}, call.args)

	require.NoError(t, uci.Revert())
	call = conn.lastCall()
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"revert", "passwall2"}, call.args)

	require.NoError(t, uci.RevertContext(ctx, "node"))
	call = conn.lastCall()
	require.Equal(t, ctx, call.ctx)
	require.Equal(t, []string{"revert", "passwall2.node"}, call.args)
}
