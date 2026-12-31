package gopasswall

import (
	"github.com/nomssc/go-passwall/service/servicev1"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"
)

func toNodeList(nodes servicev1.NodeList) NodeList {
	list := NodeList{
		nodes: make([]Node, 0, nodes.Count()),

		data: nodes,
	}

	for _, node := range nodes.All() {
		list.nodes = append(list.nodes, toNode(node))
	}

	return list
}

func toNode(node servicev1.Node) Node {
	return Node{
		id:       node.ID(),
		name:     node.Name(),
		protocol: node.Protocol(),
		group:    node.Group(),

		data: node,
	}
}

func toSubscriptionList(subscriptions servicev1.SubscriptionList) SubscriptionList {
	list := SubscriptionList{
		subscriptions: make([]Subscription, 0, subscriptions.Count()),

		data: subscriptions,
	}

	for _, subscription := range subscriptions.All() {
		list.subscriptions = append(list.subscriptions, Subscription{
			id:   subscription.ID(),
			name: subscription.Name(),

			data: subscription,
		})
	}

	return list
}

func toState(node Node, state test.State) Node {
	node.status = state.Status()
	node.error = state.Error()
	node.delay = state.Delay()
	node.code = state.Code()

	return node
}

func toResult(subscription Subscription, result subscription.Result) Subscription {
	subscription.status = result.Status()
	subscription.error = result.Error()

	return subscription
}
