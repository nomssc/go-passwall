package app

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Global_Node_Unit(t *testing.T) {
	fake := &fakeConfig{getValues: []string{"node1"}}
	u := &UCI{config: fake}

	value, err := u.Global().Node().Get()

	require.NoError(t, err)
	require.Equal(t, "node1", value)

	call := fake.lastCall()
	require.Equal(t, "GetContext", call.method)
	require.Equal(t, []string{"@global[0]", "node"}, call.path)
}
