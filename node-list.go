package gopasswall

import (
	"context"
	"fmt"
	"time"

	passwallapp "github.com/nomssc/go-passwall/tools/app"
)

// Measurer measures node reachability.
type Measurer interface {
	// PingContext measures the node with the given ID and returns its latency.
	PingContext(ctx context.Context, id string) (time.Duration, error)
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

// Ping is a no Context variation of [Node.PingContext].
func (n *Node) Ping() (time.Duration, error) {
	return n.PingContext(context.Background())
}

// PingContext measures the node and returns its latency.
func (n *Node) PingContext(ctx context.Context) (time.Duration, error) {
	if n.measurement == nil {
		return 0, fmt.Errorf("%s: measurer is not configured", module)
	}

	if n.id == "" {
		return 0, fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	return n.measurement.PingContext(ctx, n.id)
}
