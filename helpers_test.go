package gopasswall

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nomssc/go-passwall/tools/service"
)

func Test_toNode_Unit(t *testing.T) {
	entries := getServiceEntries(t, service.PresetNodeList,
		"passwall2.node_a=nodes",
		"passwall2.node_a.address='1.2.3.4'",
		"passwall2.sub_a=subscribe_list",
		"passwall2.sub_a.url='https://example.com/a'",
	)

	t.Run("nodes are kept", func(t *testing.T) {
		got, ok := toNodes(entries)

		require.True(t, ok)
		require.Len(t, got, 1)
		require.Equal(t, "node_a", got[0].Name())
	})

	t.Run("subscriptions are not nodes", func(t *testing.T) {
		got, ok := toNodes(entries)

		require.True(t, ok)
		require.Len(t, got, 1)
		require.Equal(t, "node_a", got[0].Name())
	})

	t.Run("no entries", func(t *testing.T) {
		got, ok := toNodes(nil)

		require.False(t, ok)
		require.Nil(t, got)
	})

	t.Run("empty entries", func(t *testing.T) {
		got, ok := toNodes([]service.Entry{})

		require.False(t, ok)
		require.Nil(t, got)
	})
}

func Test_toSubscriptions_Unit(t *testing.T) {
	entries := getServiceEntries(t, service.PresetSubscriptionList,
		"passwall2.node_a=nodes",
		"passwall2.node_a.address='1.2.3.4'",
		"passwall2.sub_a=subscribe_list",
		"passwall2.sub_a.url='https://example.com/a'",
	)

	t.Run("subscriptions are kept", func(t *testing.T) {
		got, ok := toSubscriptions(entries)

		require.True(t, ok)
		require.Len(t, got, 1)
		require.Equal(t, "sub_a", got[0].Name())
	})

	t.Run("nodes are not subscriptions", func(t *testing.T) {
		got, ok := toSubscriptions(entries)

		require.True(t, ok)
		require.Len(t, got, 1)
		require.Equal(t, "sub_a", got[0].Name())
	})

	t.Run("no entries", func(t *testing.T) {
		got, ok := toSubscriptions(nil)

		require.False(t, ok)
		require.Nil(t, got)
	})
}
