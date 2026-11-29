package gopasswall

import (
	"github.com/nomssc/go-passwall/tools/service"
	"slices"
	"strings"
	"time"
)

const (
	// StatusOK reports that the node answered successfully.
	StatusOK int = iota
	// StatusFailure reports that the node could not be measured.
	StatusFailure
)

// Node is a single PassWall2 node. The status, error, delay, and code fields
// are populated only by PingContext.
type Node struct {
	id       string
	name     string
	protocol string
	group    string

	status int
	error  error

	delay time.Duration
	code  int

	data service.Node

	authentic bool
}

var (
	// PresetNodeClose is the pseudo-node that disables proxying.
	PresetNodeClose = Node{
		id: service.PresetClose.ID(),

		data: service.PresetClose,

		authentic: true,
	}
	// PresetNodeDirect is the pseudo-node that connects directly, without a
	// proxy.
	PresetNodeDirect = Node{
		id: service.PresetDirect.ID(),

		data: service.PresetDirect,

		authentic: true,
	}
)

// ID returns the node's ID.
func (n Node) ID() string {
	return n.id
}

// Name returns the node's display name.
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

// Status returns StatusOK or StatusFailure from the last measurement.
func (n Node) Status() int {
	return n.status
}

// Error describes why the last measurement failed, or nil on success.
func (n Node) Error() error {

	return n.error
}

// Delay returns the latency from the last measurement.
func (n Node) Delay() time.Duration {
	return n.delay
}

// Code returns the HTTP status code from the last measurement.
func (n Node) Code() int {
	return n.code
}

// NodeList is an immutable list of nodes.
type NodeList struct {
	nodes []Node

	data service.NodeList

	authentic bool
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

// Subscription is a PassWall2 subscription. The status and error fields are
// populated only by RefreshContext.
type Subscription struct {
	id   string
	name string

	status int
	error  error

	data service.Subscription

	authentic bool
}

// ID returns the subscription's ID.
func (s Subscription) ID() string {
	return s.id
}

// Name returns the subscription's display name.
func (s Subscription) Name() string {
	return s.name
}

// Status returns StatusOK or StatusFailure from the last refresh.
func (s Subscription) Status() int {
	return s.status
}

// Error describes why the last refresh failed, or nil on success.
func (s Subscription) Error() error {
	return s.error
}

// SubscriptionList is an immutable list of subscriptions.
type SubscriptionList struct {
	subscriptions []Subscription

	data service.SubscriptionList

	authentic bool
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
