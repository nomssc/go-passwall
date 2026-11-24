package gopasswall

import (
	"github.com/nomssc/go-passwall/tools/service"
	"strings"
)

func toNodes(entries []service.Entry) ([]Node, bool) {
	if len(entries) == 0 {
		return nil, false
	}

	nodes := make([]Node, 0, len(entries))

	for _, entry := range entries {
		node, ok := toNode(entry)
		if !ok {
			continue
		}

		nodes = append(nodes, node)
	}

	if len(nodes) == 0 {
		return nil, false
	}

	return nodes, true
}

func toNode(entry service.Entry) (Node, bool) {
	if entry.Type() != "nodes" || strings.TrimSpace(entry.Name()) == "" {
		return Node{}, false
	}

	return Node{data: entry}, true
}

func toSubscriptions(entries []service.Entry) ([]Subscription, bool) {
	if len(entries) == 0 {
		return nil, false
	}

	subscriptions := make([]Subscription, 0, len(entries))

	for _, entry := range entries {
		subscription, ok := toSubscription(entry)
		if !ok {
			continue
		}

		subscriptions = append(subscriptions, subscription)
	}

	if len(subscriptions) == 0 {
		return nil, false
	}

	return subscriptions, true
}

func toSubscription(entry service.Entry) (Subscription, bool) {
	if entry.Type() != "subscribe_list" || strings.TrimSpace(entry.Name()) == "" {
		return Subscription{}, false
	}

	return Subscription{data: entry}, true
}
