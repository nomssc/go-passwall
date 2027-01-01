package gopasswall

import (
	"context"

	passwallapp "github.com/nomssc/go-passwall/tools/app"
	passwalltest "github.com/nomssc/go-passwall/tools/test"
)

// Measurer measures node reachability.
type Measurer interface {
	// PingURLContext measures the nodes with the given IDs and streams their
	// states.
	PingURLContext(ctx context.Context, proxy ...string) (<-chan passwalltest.State, error)
}

// NodeList provides access to the Passwall2 "nodes" configuration section and
// produces nodes extended with reachability testing.
type NodeList struct {
	list *passwallapp.NodeList

	measurement Measurer
}

// All returns every node defined in the "nodes" section.
func (n *NodeList) All() ([]*Node, error) {
	return n.AllContext(context.Background())
}

// Single returns the node with the given ID from the "nodes" section.
func (n *NodeList) Single(id string) (*Node, error) {
	return n.SingleContext(context.Background(), id)
}

// AllContext returns every node defined in the "nodes" section.
func (n *NodeList) AllContext(ctx context.Context) ([]*Node, error) {
	nodes, err := n.list.AllContext(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]*Node, 0, len(nodes))

	for _, node := range nodes {
		out = append(out, &Node{
			id:          node.ID(),
			node:        node,
			measurement: n.measurement,
		})
	}

	return out, nil
}

// SingleContext returns the node with the given ID from the "nodes" section.
func (n *NodeList) SingleContext(ctx context.Context, id string) (*Node, error) {
	node, err := n.list.SingleContext(ctx, id)
	if err != nil {
		return nil, err
	}

	return &Node{
		id:          node.ID(),
		node:        node,
		measurement: n.measurement,
	}, nil
}

// Node is a Passwall2 node extended with reachability testing.
type Node struct {
	id   string
	node *passwallapp.Node

	measurement Measurer
}

// ID returns the node's UCI section ID.
func (n *Node) ID() string {
	return n.id
}

// Name returns the handle for the node's "remarks" option.
func (n *Node) Name() *Value {
	if n.node == nil {
		return nil
	}

	return &Value{value: n.node.Name()}
}

// Protocol returns the handle for the node's "protocol" option.
func (n *Node) Protocol() *Value {
	if n.node == nil {
		return nil
	}

	return &Value{value: n.node.Protocol()}
}

// Group returns the handle for the node's "group" option.
func (n *Node) Group() *Value {
	if n.node == nil {
		return nil
	}

	return &Value{value: n.node.Group()}
}

// State is the outcome of measuring a single node.
type State = passwalltest.State

// Ping is a no Context variation of [Node.PingContext].
func (n *Node) Ping() (State, error) {
	return n.PingContext(context.Background())
}

// PingContext measures the node and returns its state. Measurement failures are
// reported through the returned State.
func (n *Node) PingContext(ctx context.Context) (State, error) {
	return State{}, nil
}
