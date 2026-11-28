package gopasswall

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/nomssc/go-passwall/tools/service"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"
)

func Test_toNodeList_Empty_Unit(t *testing.T) {
	nodes := toNodeList(service.NodeList{})

	require.True(t, nodes.authentic)
	require.Equal(t, 0, nodes.Count())
	require.Empty(t, nodes.All())
	require.Equal(t, service.NodeList{}, nodes.data)
}

func Test_toNode_Empty_Unit(t *testing.T) {
	node := toNode(service.Node{})

	require.True(t, node.authentic)
	require.Equal(t, "", node.ID())
	require.Equal(t, service.Node{}, node.data)
}

func Test_toNode_Preset_Unit(t *testing.T) {
	node := toNode(service.PresetDirect)

	require.True(t, node.authentic)
	require.Equal(t, "_direct", node.ID())
	require.Equal(t, service.PresetDirect, node.data)
}

func Test_toSubscriptionList_Empty_Unit(t *testing.T) {
	subscriptions := toSubscriptionList(service.SubscriptionList{})

	require.True(t, subscriptions.authentic)
	require.Equal(t, 0, subscriptions.Count())
	require.Empty(t, subscriptions.All())
	require.Equal(t, service.SubscriptionList{}, subscriptions.data)
}

func Test_toState_Unit(t *testing.T) {
	node := toState(Node{id: "_direct", authentic: true}, test.State{})

	require.Equal(t, "_direct", node.ID())
	require.Equal(t, StatusOK, node.Status())
	require.Nil(t, node.Error())
	require.Zero(t, node.Delay())
	require.Zero(t, node.Code())
	require.Equal(t, service.Node{}, node.data)
}

func Test_toResult_Unit(t *testing.T) {
	sub := toResult(Subscription{id: "sub-1", name: "Sub One", authentic: true}, subscription.Result{})

	require.Equal(t, "sub-1", sub.ID())
	require.Equal(t, StatusOK, sub.Status())
	require.Nil(t, sub.Error())
}
