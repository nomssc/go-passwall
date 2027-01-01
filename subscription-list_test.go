package gopasswall

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeUpdater implements Updater and records the last invocation.
type fakeUpdater struct {
	ctx   context.Context
	id    string
	err   error
	calls int
}

func (f *fakeUpdater) UpdateContext(ctx context.Context, id string) error {
	f.ctx = ctx
	f.id = id
	f.calls++

	return f.err
}

func Test_Subscription_Update_Unit(t *testing.T) {
	type ctxKey struct{}

	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")
	fake := &fakeUpdater{}
	s := &Subscription{id: "sub1", update: fake}

	require.NoError(t, s.UpdateContext(ctx))
	require.Equal(t, ctx, fake.ctx)
	require.Equal(t, "sub1", fake.id)

	require.NoError(t, s.Update())
	require.NotNil(t, fake.ctx)
	require.Equal(t, 2, fake.calls)
}

func Test_Subscription_Update_Error_Unit(t *testing.T) {
	boom := errors.New("boom")
	s := &Subscription{id: "sub1", update: &fakeUpdater{err: boom}}

	err := s.UpdateContext(context.Background())

	require.ErrorIs(t, err, boom)
}

func Test_Subscription_Update_Guards_Unit(t *testing.T) {
	t.Run("missing updater", func(t *testing.T) {
		s := &Subscription{id: "sub1"}

		err := s.UpdateContext(context.Background())

		require.EqualError(t, err, "go-passwall: updater is not configured")
	})

	t.Run("empty id", func(t *testing.T) {
		fake := &fakeUpdater{}
		s := &Subscription{update: fake}

		err := s.UpdateContext(context.Background())

		require.ErrorIs(t, err, ErrArgumentsMalformed)
		require.Zero(t, fake.calls)
	})
}

func Test_Subscription_Values_Nil_Unit(t *testing.T) {
	s := &Subscription{id: "sub1"}

	require.Equal(t, "sub1", s.ID())
	require.Nil(t, s.Name())
}

func Test_SubscriptionList_All_Integration_Unit(t *testing.T) {
	const subscriptionsOutput = "" +
		"passwall2.sub1=subscribe_list\n" +
		"passwall2.sub1.remark='First'\n" +
		"passwall2.sub2=subscribe_list\n" +
		"passwall2.sub2.remark='Second'\n"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	conn := &fakeCaller{
		respond: func(_ context.Context, command string, args []string) (string, error) {
			switch command {
			case "uci":
				if strings.Join(args, " ") == strings.Join([]string{"-d", "\x1f", "show", "passwall2"}, " ") {
					return subscriptionsOutput, nil
				}
			case "lua":
				if strings.Join(args, " ") == "/usr/share/passwall2/subscribe.lua start sub1" {
					return "ok", nil
				}
			}

			return "", fmt.Errorf("unexpected call %q %v", command, args)
		},
	}

	pw := New(conn)

	subscriptions, err := pw.UCI().SubscriptionList().AllContext(context.Background())
	require.NoError(t, err)
	require.Len(t, subscriptions, 2)
	require.Equal(t, "sub1", subscriptions[0].ID())
	require.Equal(t, "sub2", subscriptions[1].ID())

	err = subscriptions[0].UpdateContext(ctx)
	require.ErrorIs(t, err, context.Canceled)

	call := conn.lastCall()
	require.Equal(t, "lua", call.command)
	require.Equal(t, []string{"/usr/share/passwall2/subscribe.lua", "start", "sub1"}, call.args)
	require.Equal(t, ctx, call.ctx)
}
