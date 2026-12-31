package gopasswall

import (
	"testing"

	"github.com/nomssc/go-passwall/service/servicev1"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"
	"github.com/stretchr/testify/require"
)

func Test_toNodeList_Empty_Unit(t *testing.T) {
	nodes := toNodeList(servicev1.NodeList{})

	require.Equal(t, 0, nodes.Count())
	require.Empty(t, nodes.All())
	require.Equal(t, servicev1.NodeList{}, nodes.data)
}

func Test_toNode_Empty_Unit(t *testing.T) {
	node := toNode(servicev1.Node{})

	require.Equal(t, "", node.ID())
	require.Equal(t, servicev1.Node{}, node.data)
}

func Test_toNode_Preset_Unit(t *testing.T) {
	node := toNode(servicev1.Node{})

	require.Equal(t, "", node.ID())
	require.Equal(t, servicev1.Node{}, node.data)
}

func Test_toSubscriptionList_Empty_Unit(t *testing.T) {
	subscriptions := toSubscriptionList(servicev1.SubscriptionList{})

	require.Equal(t, 0, subscriptions.Count())
	require.Empty(t, subscriptions.All())
	require.Equal(t, servicev1.SubscriptionList{}, subscriptions.data)
}

func Test_toState_Unit(t *testing.T) {
	node := toState(Node{id: "_direct"}, test.State{})

	require.Equal(t, "_direct", node.ID())
	require.Equal(t, StatusOK, node.Status())
	require.Nil(t, node.Error())
	require.Zero(t, node.Delay())
	require.Zero(t, node.Code())
	require.Equal(t, servicev1.Node{}, node.data)
}

func Test_toResult_Unit(t *testing.T) {
	sub := toResult(Subscription{id: "sub-1", name: "Sub One"}, subscription.Result{})

	require.Equal(t, "sub-1", sub.ID())
	require.Equal(t, StatusOK, sub.Status())
	require.Nil(t, sub.Error())
}
