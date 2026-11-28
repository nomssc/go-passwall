package service

import (
	"slices"
	"strings"
)

type Node struct {
	id       string
	name     string
	protocol string
	group    string

	authentic bool
}

var (
	PresetClose  = Node{id: "_close", authentic: true}
	PresetDirect = Node{id: "_direct", authentic: true}
)

func (n Node) ID() string {
	return n.id
}

func (n Node) Name() string {
	return n.name
}

func (n Node) Protocol() string {
	return n.protocol
}

func (n Node) Group() string {
	return n.group
}

type NodeList struct {
	nodes []Node

	authentic bool
}

func (n NodeList) All() []Node {
	return slices.Clone(n.nodes)
}

func (n NodeList) Find(id string) (Node, bool) {
	if strings.TrimSpace(id) == "" {
		return Node{}, false
	}

	for _, node := range n.nodes {
		if node.id == id {
			return node, true
		}
	}

	return Node{}, false
}

func (n NodeList) Groups() [][]Node {
	nodes := slices.Clone(n.nodes)

	if len(nodes) == 0 {
		return nil
	}

	slices.SortFunc(nodes, func(a, b Node) int {
		return strings.Compare(a.group, b.group)
	})

	var groups [][]Node

	group := nodes[0].group
	node := nodes[0]

	var start, end int

	for end, node = range nodes {
		if node.group != group {
			groups = append(groups, nodes[start:end])
			group = node.group
			start = end
		}
	}

	groups = append(groups, nodes[start:])

	return groups
}

func (n NodeList) Count() int {
	return len(n.nodes)
}

type Subscription struct {
	id   string
	name string

	authentic bool
}

func (s Subscription) ID() string {
	return s.id
}

func (s Subscription) Name() string {
	return s.name
}

type SubscriptionList struct {
	subscriptions []Subscription

	authentic bool
}

func (s SubscriptionList) All() []Subscription {
	return slices.Clone(s.subscriptions)
}

func (s SubscriptionList) Find(id string) (Subscription, bool) {
	if strings.TrimSpace(id) == "" {
		return Subscription{}, false
	}

	for _, subscription := range s.subscriptions {
		if subscription.id == id {
			return subscription, true
		}
	}

	return Subscription{}, false
}

func (s SubscriptionList) Count() int {
	return len(s.subscriptions)
}
