package app

import (
	"context"
	"fmt"
)

// NodeList provides access to the Passwall2 "nodes" configuration section.
type NodeList struct {
	config Configuerer
}

// NodeList returns a handle for the Passwall2 "nodes" configuration section.
func (u *UCI) NodeList() *NodeList {
	return &NodeList{config: u.config}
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
	config, err := n.config.ShowContext(ctx)
	if err != nil {
		return nil, err
	}

	sections, ok := config.FilterByType("nodes")
	if !ok {
		return nil, fmt.Errorf("%s: %w", module, ErrContentsDamaged)
	}

	nodes := make([]*Node, 0, len(sections))
	for _, section := range sections {
		nodes = append(nodes, &Node{
			gouci: n.config,
			id:    section.ID(),
		})
	}

	return nodes, nil
}

// SingleContext returns the node with the given ID from the "nodes" section.
func (n *NodeList) SingleContext(ctx context.Context, id string) (*Node, error) {
	config, err := n.config.ShowContext(ctx, id)
	if err != nil {
		return nil, err
	}

	section, ok := config.Section(id)
	if !ok || section.Type() != "nodes" {
		return nil, fmt.Errorf("%s: %w", module, ErrContentsDamaged)
	}

	return &Node{
		gouci: n.config,

		id: section.ID(),
	}, nil
}

// Node represents a single entry in the Passwall2 "nodes" configuration
// section.
type Node struct {
	gouci Configuerer

	id string
}

// GetID returns the node's UCI section ID.
func (n *Node) ID() string {
	return n.id
}

// Name returns the handle for the node's "remarks" option.
func (n *Node) Name() *Value {
	return &Value{
		config: n.gouci,

		path: []string{n.id, "remarks"},
	}
}

// Protocol returns the handle for the node's "protocol" option.
func (n *Node) Protocol() *Value {
	return &Value{
		config: n.gouci,

		path: []string{n.id, "protocol"},
	}
}

// Group returns the handle for the node's "group" option.
func (n *Node) Group() *Value {
	return &Value{
		config: n.gouci,

		path: []string{n.id, "group"},
	}
}
