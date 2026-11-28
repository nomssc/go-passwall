package service

import (
	"passwallswitch/internal/pkg/go-openwrt/uci"
)

func toNodeList(config uci.Config) (NodeList, bool) {
	sections, ok := config.FilterByType("nodes")
	if !ok {
		return NodeList{}, false
	}

	nodes := NodeList{
		nodes: make([]Node, 0, len(sections)),

		authentic: true,
	}

	for _, section := range sections {
		node, ok := toNode([]uci.Section{section})
		if !ok {
			continue
		}

		nodes.nodes = append(nodes.nodes, node)
	}

	if len(nodes.nodes) == 0 {
		return NodeList{}, false
	}

	return nodes, true
}

func toNode(sections []uci.Section) (Node, bool) {
	if len(sections) == 0 {
		return Node{}, false
	}

	var section uci.Section

	for _, section = range sections {
	}

	remarks, _ := section.Option("remarks")
	protocol, _ := section.Option("protocol")
	group, _ := section.Option("group")

	return Node{
		id:       section.ID(),
		name:     remarks.Value(),
		protocol: protocol.Value(),
		group:    group.Value(),

		authentic: true,
	}, true
}

func toSubscriptionList(config uci.Config) (SubscriptionList, bool) {
	sections, ok := config.FilterByType("subscribe_list")
	if !ok {
		return SubscriptionList{}, false
	}

	subscriptions := SubscriptionList{
		subscriptions: make([]Subscription, 0, len(sections)),

		authentic: true,
	}

	for _, section := range sections {
		remark, _ := section.Option("remark")

		subscriptions.subscriptions = append(subscriptions.subscriptions, Subscription{
			id:   section.ID(),
			name: remark.Value(),

			authentic: true,
		})
	}

	if len(subscriptions.subscriptions) == 0 {
		return SubscriptionList{}, false
	}

	return subscriptions, true
}
