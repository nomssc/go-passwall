package app

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

const nodesConfig = "" +
	"passwall2.node1=nodes\n" +
	"passwall2.node1.remarks='First'\n" +
	"passwall2.node1.protocol='vless'\n" +
	"passwall2.node1.group='proxy'\n" +
	"passwall2.node2=nodes\n" +
	"passwall2.node2.remarks='Second'\n"

func Test_NodeList_All_Unit(t *testing.T) {
	fake := &fakeConfig{showConfig: mustConfig(t, nodesConfig)}
	n := &NodeList{config: fake}

	nodes, err := n.All()

	require.NoError(t, err)
	require.Len(t, nodes, 2)
	require.Equal(t, "node1", nodes[0].ID())
	require.Equal(t, "node2", nodes[1].ID())

	call := fake.lastCall()
	require.Equal(t, "ShowContext", call.method)
	require.NotNil(t, call.ctx)
	require.Empty(t, call.path)
}

func Test_NodeList_AllContext_Error_Unit(t *testing.T) {
	boom := errors.New("boom")

	t.Run("show error", func(t *testing.T) {
		n := &NodeList{config: &fakeConfig{showErr: boom}}

		nodes, err := n.AllContext(context.Background())

		require.ErrorIs(t, err, boom)
		require.Nil(t, nodes)
	})

	t.Run("missing nodes section", func(t *testing.T) {
		config := mustConfig(t, "passwall2.sub1=subscribe_list\npasswall2.sub1.remark='Sub'\n")
		n := &NodeList{config: &fakeConfig{showConfig: config}}

		nodes, err := n.AllContext(context.Background())

		require.ErrorIs(t, err, ErrContentsDamaged)
		require.Nil(t, nodes)
	})
}

func Test_NodeList_Single_Unit(t *testing.T) {
	fake := &fakeConfig{showConfig: mustConfig(t, "passwall2.node1=nodes\npasswall2.node1.remarks='First'\n")}
	n := &NodeList{config: fake}

	node, err := n.Single("node1")

	require.NoError(t, err)
	require.Equal(t, "node1", node.ID())

	call := fake.lastCall()
	require.Equal(t, "ShowContext", call.method)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"node1"}, call.path)
}

func Test_NodeList_SingleContext_Error_Unit(t *testing.T) {
	boom := errors.New("boom")

	t.Run("show error", func(t *testing.T) {
		n := &NodeList{config: &fakeConfig{showErr: boom}}

		node, err := n.SingleContext(context.Background(), "node1")

		require.ErrorIs(t, err, boom)
		require.Nil(t, node)
	})

	t.Run("missing section", func(t *testing.T) {
		n := &NodeList{config: &fakeConfig{showConfig: mustConfig(t, nodesConfig)}}

		node, err := n.SingleContext(context.Background(), "missing")

		require.ErrorIs(t, err, ErrContentsDamaged)
		require.Nil(t, node)
	})

	t.Run("wrong section type", func(t *testing.T) {
		config := mustConfig(t, "passwall2.node1=subscribe_list\npasswall2.node1.remark='First'\n")
		n := &NodeList{config: &fakeConfig{showConfig: config}}

		node, err := n.SingleContext(context.Background(), "node1")

		require.ErrorIs(t, err, ErrContentsDamaged)
		require.Nil(t, node)
	})
}

func Test_Node_Values_Unit(t *testing.T) {
	fake := &fakeConfig{
		showConfig: mustConfig(t, "passwall2.node1=nodes\npasswall2.node1.remarks='First'\n"),
		getValues:  []string{"value"},
	}
	node, err := (&NodeList{config: fake}).Single("node1")
	require.NoError(t, err)

	require.Equal(t, "node1", node.ID())

	tests := []struct {
		name   string
		value  *Value
		option string
	}{
		{name: "name", value: node.Name(), option: "remarks"},
		{name: "protocol", value: node.Protocol(), option: "protocol"},
		{name: "group", value: node.Group(), option: "group"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotNil(t, tt.value)

			got, err := tt.value.Get()
			require.NoError(t, err)
			require.Equal(t, "value", got)

			call := fake.lastCall()
			require.Equal(t, "GetContext", call.method)
			require.Equal(t, []string{"node1", tt.option}, call.path)
		})
	}
}

func Test_UCI_NodeList_Unit(t *testing.T) {
	fake := &fakeConfig{showConfig: mustConfig(t, nodesConfig)}
	u := &UCI{config: fake}

	nodes, err := u.NodeList().All()

	require.NoError(t, err)
	require.Len(t, nodes, 2)
}
