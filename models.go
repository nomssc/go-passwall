package gopasswall

import (
	"github.com/nomssc/go-passwall/tools/service"
	"slices"
	"strings"
	"time"
)

const (
	StatusOK int = iota
	StatusFailure
)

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
	PresetNodeClose = Node{
		id: service.PresetClose.ID(),

		data: service.PresetClose,

		authentic: true,
	}
	PresetNodeDirect = Node{
		id: service.PresetDirect.ID(),

		data: service.PresetDirect,

		authentic: true,
	}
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

func (n Node) Status() int {
	return n.status
}

func (n Node) Error() error {

	return n.error
}

func (n Node) Delay() time.Duration {
	return n.delay
}

func (n Node) Code() int {
	return n.code
}

type NodeList struct {
	nodes []Node

	data service.NodeList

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

	status int
	error  error

	data service.Subscription

	authentic bool
}

func (s Subscription) ID() string {
	return s.id
}

func (s Subscription) Name() string {
	return s.name
}

func (s Subscription) Status() int {
	return s.status
}

func (s Subscription) Error() error {
	return s.error
}

type SubscriptionList struct {
	subscriptions []Subscription

	data service.SubscriptionList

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
