package gopasswall

import (
	"passwallswitch/internal/pkg/go-openwrt/uci"
	"strings"
)

func toNode(section uci.Section) Node {
	if section.Type() != "nodes" || strings.TrimSpace(section.Name()) == "" {
		return Node{}
	}

	return Node{data: section}
}

func toNodes(sections []uci.Section) []Node {
	if len(sections) == 0 {
		return nil
	}

	nodes := make([]Node, 0, len(sections))

	for _, section := range sections {
		node := toNode(section)
		if node.Name() == "" {
			continue
		}

		nodes = append(nodes, node)
	}

	if len(nodes) == 0 {
		return nil
	}

	return nodes
}

func toSubscription(section uci.Section) Subscription {
	if section.Type() != "subscribe_list" || strings.TrimSpace(section.Name()) == "" {
		return Subscription{}
	}

	return Subscription{data: section}
}

func toSubscriptions(sections []uci.Section) []Subscription {
	if len(sections) == 0 {
		return nil
	}

	subscriptions := make([]Subscription, 0, len(sections))

	for _, section := range sections {
		subscription := toSubscription(section)
		if subscription.Name() == "" {
			continue
		}

		subscriptions = append(subscriptions, subscription)
	}

	if len(subscriptions) == 0 {
		return nil
	}

	return subscriptions
}
