package gopasswall

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nomssc/go-passwall/tools/service"
)

func Test_Node_Unit(t *testing.T) {
	entries := getServiceEntries(t, service.PresetNodeList,
		"passwall2.node_a=nodes",
		"passwall2.node_a.address='1.2.3.4'",
	)

	nodes, ok := toNodes(entries)
	require.True(t, ok)
	require.Len(t, nodes, 1)

	node := nodes[0]

	t.Run("name", func(t *testing.T) {
		require.Equal(t, "node_a", node.Name())
	})

	t.Run("latency is zero without a measurement", func(t *testing.T) {
		require.Zero(t, node.Latency())
		require.NoError(t, node.Error())
	})
}

func Test_Subscription_Unit(t *testing.T) {
	entries := getServiceEntries(t, service.PresetSubscriptionList,
		"passwall2.sub_a=subscribe_list",
		"passwall2.sub_a.url='https://example.com/a'",
	)

	subscriptions, ok := toSubscriptions(entries)
	require.True(t, ok)
	require.Len(t, subscriptions, 1)

	subscription := subscriptions[0]

	t.Run("name", func(t *testing.T) {
		require.Equal(t, "sub_a", subscription.Name())
	})
}
