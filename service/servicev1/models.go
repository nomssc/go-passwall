package servicev1

import (
	"slices"
	"strings"
)

// A Node represents a single Passwall2 node.
type Node struct {
	id       string
	name     string
	protocol string
	group    string
}

// PresetClose and PresetDirect are preset node ID strings used as lead node
// targets.
var (
	// PresetClose is the node ID string that disables proxying.
	PresetClose = "_close"
	// PresetDirect is the node ID string that connects directly, without a
	// proxy.
	PresetDirect = "_direct"
)

// ID returns the node's UCI section ID, or the preset ID.
func (n Node) ID() string {
	return n.id
}

// Name returns the node's display name, taken from the UCI "remarks" option.
func (n Node) Name() string {
	return n.name
}

// Protocol returns the node's proxy protocol.
func (n Node) Protocol() string {
	return n.protocol
}

// Group returns the group the node belongs to.
func (n Node) Group() string {
	return n.group
}

// NodeList is an immutable list of nodes.
type NodeList struct {
	nodes []Node
}

// All returns a copy of the nodes in the list.
func (n NodeList) All() []Node {
	return slices.Clone(n.nodes)
}

// Find returns the node with the given ID. A blank ID never matches.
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

// Groups returns the nodes split into groups, ordered by group name.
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

// Count returns the number of nodes in the list.
func (n NodeList) Count() int {
	return len(n.nodes)
}

// Subscription is a Passwall2 subscription entry.
type Subscription struct {
	id   string
	name string
}

// ID returns the subscription's UCI section ID.
func (s Subscription) ID() string {
	return s.id
}

// Name returns the subscription's display name, taken from the UCI "remark"
// option.
func (s Subscription) Name() string {
	return s.name
}

// SubscriptionList is an immutable list of subscriptions.
type SubscriptionList struct {
	subscriptions []Subscription
}

// All returns a copy of the subscriptions in the list.
func (s SubscriptionList) All() []Subscription {
	return slices.Clone(s.subscriptions)
}

// Find returns the subscription with the given ID. A blank ID never matches.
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

// Count returns the number of subscriptions in the list.
func (s SubscriptionList) Count() int {
	return len(s.subscriptions)
}
