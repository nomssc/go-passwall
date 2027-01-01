package app

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_List_Get_Unit(t *testing.T) {
	fake := &fakeConfig{getValues: []string{"a", "b"}}
	l := &List{config: fake, path: []string{"node1", "dns"}}

	got, err := l.Get()

	require.NoError(t, err)
	require.Equal(t, []string{"a", "b"}, got)

	call := fake.lastCall()
	require.Equal(t, "GetContext", call.method)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"node1", "dns"}, call.path)
}

func Test_List_Modify_Unit(t *testing.T) {
	fake := &fakeConfig{}
	l := &List{config: fake, path: []string{"node1", "dns"}}

	require.NoError(t, l.AddList("1.1.1.1"))
	call := fake.lastCall()
	require.Equal(t, "AddListContext", call.method)
	require.Equal(t, "1.1.1.1", call.value)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"node1", "dns"}, call.path)

	require.NoError(t, l.DeleteList("1.1.1.1"))
	call = fake.lastCall()
	require.Equal(t, "DeleteListContext", call.method)
	require.Equal(t, "1.1.1.1", call.value)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"node1", "dns"}, call.path)

	require.NoError(t, l.Delete())
	call = fake.lastCall()
	require.Equal(t, "DeleteContext", call.method)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"node1", "dns"}, call.path)
}

func Test_List_Context_Unit(t *testing.T) {
	type ctxKey struct{}

	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")
	fake := &fakeConfig{getValues: []string{"a"}}
	l := &List{config: fake, path: []string{"node1", "dns"}}

	got, err := l.GetContext(ctx)
	require.NoError(t, err)
	require.Equal(t, []string{"a"}, got)
	require.Equal(t, ctx, fake.lastCall().ctx)

	require.NoError(t, l.AddListContext(ctx, "b"))
	call := fake.lastCall()
	require.Equal(t, "AddListContext", call.method)
	require.Equal(t, "b", call.value)
	require.Equal(t, ctx, call.ctx)

	require.NoError(t, l.DeleteListContext(ctx, "a"))
	call = fake.lastCall()
	require.Equal(t, "DeleteListContext", call.method)
	require.Equal(t, "a", call.value)
	require.Equal(t, ctx, call.ctx)

	require.NoError(t, l.DeleteContext(ctx))
	call = fake.lastCall()
	require.Equal(t, "DeleteContext", call.method)
	require.Equal(t, ctx, call.ctx)
}

func Test_List_Error_Unit(t *testing.T) {
	boom := errors.New("boom")
	fake := &fakeConfig{getErr: boom, err: boom}
	l := &List{config: fake, path: []string{"node1", "dns"}}

	_, err := l.GetContext(context.Background())
	require.ErrorIs(t, err, boom)
	require.ErrorIs(t, l.AddListContext(context.Background(), "x"), boom)
	require.ErrorIs(t, l.DeleteListContext(context.Background(), "x"), boom)
	require.ErrorIs(t, l.DeleteContext(context.Background()), boom)
}
