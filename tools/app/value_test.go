package app

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Value_Get_Unit(t *testing.T) {
	fake := &fakeConfig{getValues: []string{"hello", " ", "world"}}
	v := &Value{config: fake, path: []string{"node1", "remarks"}}

	got, err := v.Get()

	require.NoError(t, err)
	require.Equal(t, "hello world", got)

	call := fake.lastCall()
	require.Equal(t, "GetContext", call.method)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"node1", "remarks"}, call.path)
}

func Test_Value_Set_Delete_Unit(t *testing.T) {
	fake := &fakeConfig{}
	v := &Value{config: fake, path: []string{"node1", "remarks"}}

	require.NoError(t, v.Set("name"))
	call := fake.lastCall()
	require.Equal(t, "SetContext", call.method)
	require.Equal(t, "name", call.value)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"node1", "remarks"}, call.path)

	require.NoError(t, v.Delete())
	call = fake.lastCall()
	require.Equal(t, "DeleteContext", call.method)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"node1", "remarks"}, call.path)
}

func Test_Value_Context_Unit(t *testing.T) {
	type ctxKey struct{}

	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")
	fake := &fakeConfig{getValues: []string{"value"}}
	v := &Value{config: fake, path: []string{"node1", "remarks"}}

	got, err := v.GetContext(ctx)
	require.NoError(t, err)
	require.Equal(t, "value", got)
	require.Equal(t, ctx, fake.lastCall().ctx)

	require.NoError(t, v.SetContext(ctx, "new"))
	call := fake.lastCall()
	require.Equal(t, "SetContext", call.method)
	require.Equal(t, "new", call.value)
	require.Equal(t, ctx, call.ctx)

	require.NoError(t, v.DeleteContext(ctx))
	call = fake.lastCall()
	require.Equal(t, "DeleteContext", call.method)
	require.Equal(t, ctx, call.ctx)
}

func Test_Value_Error_Unit(t *testing.T) {
	boom := errors.New("boom")
	fake := &fakeConfig{getErr: boom, err: boom}
	v := &Value{config: fake, path: []string{"node1", "remarks"}}

	_, err := v.GetContext(context.Background())
	require.ErrorIs(t, err, boom)
	require.ErrorIs(t, v.SetContext(context.Background(), "x"), boom)
	require.ErrorIs(t, v.DeleteContext(context.Background()), boom)
}
