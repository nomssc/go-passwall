package gopasswall

import (
	"testing"
	"time"

	"github.com/nomssc/go-passwall/service/servicev1"
	"github.com/stretchr/testify/require"
)

func Test_Node_Unit(t *testing.T) {
	node := Node{
		id:       "node-1",
		name:     "My Node",
		protocol: "ssh",
		group:    "default",
		status:   StatusOK,
		delay:    5 * time.Second,
		code:     200,
		data:     servicev1.Node{},
	}

	require.Equal(t, "node-1", node.ID())
	require.Equal(t, "My Node", node.Name())
	require.Equal(t, "ssh", node.Protocol())
	require.Equal(t, "default", node.Group())
	require.Equal(t, StatusOK, node.Status())
	require.Nil(t, node.Error())
	require.Equal(t, 5*time.Second, node.Delay())
	require.Equal(t, 200, node.Code())
}

func Test_Presets_Unit(t *testing.T) {
	require.Equal(t, "_close", PresetNodeClose)
	require.Equal(t, servicev1.PresetClose, PresetNodeClose)

	require.Equal(t, "_direct", PresetNodeDirect)
	require.Equal(t, servicev1.PresetDirect, PresetNodeDirect)
}

func Test_NodeList_Unit(t *testing.T) {
	list := NodeList{
		nodes: []Node{
			{id: "node-1", group: "default"},
			{id: "node-2", group: "vpn"},
			{id: "node-3", group: "default"},
		},
	}

	all := list.All()
	require.Len(t, all, 3)
	require.Equal(t, "node-1", all[0].ID())

	found, ok := list.Find("node-2")
	require.True(t, ok)
	require.Equal(t, "node-2", found.ID())

	_, ok = list.Find("   ")
	require.False(t, ok)

	_, ok = list.Find("missing")
	require.False(t, ok)

	groups := list.Groups()
	require.Len(t, groups, 2)
	require.Len(t, groups[0], 2)
	require.Equal(t, "node-1", groups[0][0].ID())
	require.Equal(t, "node-3", groups[0][1].ID())
	require.Len(t, groups[1], 1)
	require.Equal(t, "node-2", groups[1][0].ID())

	empty := NodeList{}
	require.Zero(t, empty.Count())
	require.Empty(t, empty.All())
	_, ok = empty.Find("node-1")
	require.False(t, ok)
	require.Nil(t, empty.Groups())
}

func Test_Subscription_Unit(t *testing.T) {
	sub := Subscription{
		id:     "sub-1",
		name:   "My Sub",
		status: StatusOK,
		data:   servicev1.Subscription{},
	}

	require.Equal(t, "sub-1", sub.ID())
	require.Equal(t, "My Sub", sub.Name())
	require.Equal(t, StatusOK, sub.Status())
	require.Nil(t, sub.Error())
}

func Test_SubscriptionList_Unit(t *testing.T) {
	list := SubscriptionList{
		subscriptions: []Subscription{
			{id: "sub-1", name: "One", status: StatusOK, data: servicev1.Subscription{}},
			{id: "sub-2", name: "Two", status: StatusFailure, data: servicev1.Subscription{}},
		},
	}

	all := list.All()
	require.Len(t, all, 2)
	require.Equal(t, "sub-1", all[0].ID())

	found, ok := list.Find("sub-2")
	require.True(t, ok)
	require.Equal(t, "sub-2", found.ID())

	_, ok = list.Find("   ")
	require.False(t, ok)

	_, ok = list.Find("missing")
	require.False(t, ok)

	require.Equal(t, 2, list.Count())

	empty := SubscriptionList{}
	require.Zero(t, empty.Count())
	require.Empty(t, empty.All())
	_, ok = empty.Find("sub-1")
	require.False(t, ok)
}
