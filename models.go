package gopasswall

import (
	"slices"
	"strings"
	"time"

	"github.com/nomssc/go-passwall/service/servicev1"
)

// StatusOK and StatusFailure report whether measuring a single node succeeded
// or failed.
const (
	// StatusOK reports that the node answered successfully.
	StatusOK int = iota
	// StatusFailure reports that the node could not be measured.
	StatusFailure
)

// Node is a single Passwall2 node. The status, error, delay, and code fields
// are populated only by PingContext.
type Node struct {
	id       string
	name     string
	protocol string
	group    string
	status   int
	error    error
	delay    time.Duration
	code     int

	data servicev1.Node
}

var (
	// PresetNodeClose is the node ID string that disables proxying.
	PresetNodeClose = servicev1.PresetClose
	// PresetNodeDirect is the node ID string that connects directly, without a
	// proxy.
	PresetNodeDirect = servicev1.PresetDirect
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

	data servicev1.NodeList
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

// Subscription is a Passwall2 subscription. The status and error fields are
// populated only by RefreshContext.
type Subscription struct {
	id     string
	name   string
	status int
	error  error

	data servicev1.Subscription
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

	data servicev1.SubscriptionList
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
