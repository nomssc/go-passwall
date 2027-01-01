package app

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_UCI_Commit_Revert_Unit(t *testing.T) {
	fake := &fakeConfig{}
	u := &UCI{config: fake}

	require.NoError(t, u.Commit("passwall2", "node"))
	call := fake.lastCall()
	require.Equal(t, "CommitContext", call.method)
	require.Equal(t, []string{"passwall2", "node"}, call.path)
	require.NotNil(t, call.ctx)

	require.NoError(t, u.Revert("passwall2"))
	call = fake.lastCall()
	require.Equal(t, "RevertContext", call.method)
	require.Equal(t, []string{"passwall2"}, call.path)
	require.NotNil(t, call.ctx)
}

func Test_UCI_CommitContext_RevertContext_Unit(t *testing.T) {
	type ctxKey struct{}

	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")

	fake := &fakeConfig{}
	u := &UCI{config: fake}

	require.NoError(t, u.CommitContext(ctx, "passwall2", "node"))
	call := fake.lastCall()
	require.Equal(t, "CommitContext", call.method)
	require.Equal(t, ctx, call.ctx)
	require.Equal(t, []string{"passwall2", "node"}, call.path)

	require.NoError(t, u.RevertContext(ctx, "passwall2"))
	call = fake.lastCall()
	require.Equal(t, "RevertContext", call.method)
	require.Equal(t, ctx, call.ctx)
	require.Equal(t, []string{"passwall2"}, call.path)
}

func Test_UCI_ContextError_Unit(t *testing.T) {
	boom := errors.New("boom")

	fake := &fakeConfig{err: boom}
	u := &UCI{config: fake}

	require.ErrorIs(t, u.CommitContext(context.Background()), boom)
	require.ErrorIs(t, u.RevertContext(context.Background()), boom)
}
