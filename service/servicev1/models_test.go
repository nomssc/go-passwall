package servicev1

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Node_Unit(t *testing.T) {
	n := Node{id: "lan", name: "LAN", protocol: "dynamic", group: "lan"}

	require.Equal(t, "lan", n.ID())
	require.Equal(t, "LAN", n.Name())
	require.Equal(t, "dynamic", n.Protocol())
	require.Equal(t, "lan", n.Group())
}

func Test_NodeList_Unit(t *testing.T) {
	nl := NodeList{nodes: []Node{{id: "lan", name: "LAN", protocol: "dynamic", group: "lan"}}}

	require.Equal(t, 1, nl.Count())
	require.Equal(t, 1, len(nl.All()))
	_, ok := nl.Find("lan")
	require.True(t, ok)
	_, ok = nl.Find("wan")
	require.False(t, ok)
}

func Test_SubscriptionList_Unit(t *testing.T) {
	sl := SubscriptionList{subscriptions: []Subscription{{id: "sub1", name: "sub1"}}}

	require.Equal(t, 1, sl.Count())
	require.Equal(t, 1, len(sl.All()))
	_, ok := sl.Find("sub1")
	require.True(t, ok)
	_, ok = sl.Find("sub2")
	require.False(t, ok)
}
