package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"passwallswitch/internal/pkg/go-openwrt/uci"
)

// Test_toNodeList_Empty_Unit tests converting an empty config.
func Test_toNodeList_Empty_Unit(t *testing.T) {
	nodes, ok := toNodeList(uci.Config{})

	require.False(t, ok)
	require.Equal(t, 0, nodes.Count())
}

// Test_toSubscriptionList_Empty_Unit tests converting an empty config.
func Test_toSubscriptionList_Empty_Unit(t *testing.T) {
	subs, ok := toSubscriptionList(uci.Config{})

	require.False(t, ok)
	require.Equal(t, 0, subs.Count())
}

// Test_toNode_Empty_Unit tests converting an empty section list.
func Test_toNode_Empty_Unit(t *testing.T) {
	node, ok := toNode([]uci.Section{})

	require.False(t, ok)
	require.Equal(t, "", node.ID())
}
