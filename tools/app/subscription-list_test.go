package app

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

const subscriptionsConfig = "" +
	"passwall2.sub1=subscribe_list\n" +
	"passwall2.sub1.remark='First'\n" +
	"passwall2.sub2=subscribe_list\n" +
	"passwall2.sub2.remark='Second'\n"

func Test_SubscriptionList_All_Unit(t *testing.T) {
	fake := &fakeConfig{showConfig: mustConfig(t, subscriptionsConfig)}
	s := &SubscriptionList{config: fake}

	subscriptions, err := s.All()

	require.NoError(t, err)
	require.Len(t, subscriptions, 2)
	require.Equal(t, "sub1", subscriptions[0].ID())
	require.Equal(t, "sub2", subscriptions[1].ID())

	call := fake.lastCall()
	require.Equal(t, "ShowContext", call.method)
	require.NotNil(t, call.ctx)
	require.Empty(t, call.path)
}

func Test_SubscriptionList_AllContext_Error_Unit(t *testing.T) {
	boom := errors.New("boom")

	t.Run("show error", func(t *testing.T) {
		s := &SubscriptionList{config: &fakeConfig{showErr: boom}}

		subscriptions, err := s.AllContext(context.Background())

		require.ErrorIs(t, err, boom)
		require.Nil(t, subscriptions)
	})

	t.Run("missing subscribe_list section", func(t *testing.T) {
		s := &SubscriptionList{config: &fakeConfig{showConfig: mustConfig(t, nodesConfig)}}

		subscriptions, err := s.AllContext(context.Background())

		require.ErrorIs(t, err, ErrContentsDamaged)
		require.Nil(t, subscriptions)
	})
}

func Test_SubscriptionList_Single_Unit(t *testing.T) {
	fake := &fakeConfig{showConfig: mustConfig(t, "passwall2.sub1=subscribe_list\npasswall2.sub1.remark='First'\n")}
	s := &SubscriptionList{config: fake}

	subscription, err := s.Single("sub1")

	require.NoError(t, err)
	require.Equal(t, "sub1", subscription.ID())

	call := fake.lastCall()
	require.Equal(t, "ShowContext", call.method)
	require.NotNil(t, call.ctx)
	require.Equal(t, []string{"sub1"}, call.path)
}

func Test_SubscriptionList_SingleContext_Error_Unit(t *testing.T) {
	boom := errors.New("boom")

	t.Run("show error", func(t *testing.T) {
		s := &SubscriptionList{config: &fakeConfig{showErr: boom}}

		subscription, err := s.SingleContext(context.Background(), "sub1")

		require.ErrorIs(t, err, boom)
		require.Nil(t, subscription)
	})

	t.Run("missing section", func(t *testing.T) {
		s := &SubscriptionList{config: &fakeConfig{showConfig: mustConfig(t, subscriptionsConfig)}}

		subscription, err := s.SingleContext(context.Background(), "missing")

		require.ErrorIs(t, err, ErrContentsDamaged)
		require.Nil(t, subscription)
	})
}

func Test_Subscription_Values_Unit(t *testing.T) {
	fake := &fakeConfig{
		showConfig: mustConfig(t, "passwall2.sub1=subscribe_list\npasswall2.sub1.remark='First'\n"),
		getValues:  []string{"First"},
	}

	subscription, err := (&SubscriptionList{config: fake}).Single("sub1")
	require.NoError(t, err)
	require.Equal(t, "sub1", subscription.ID())

	got, err := subscription.Name().Get()
	require.NoError(t, err)
	require.Equal(t, "First", got)

	call := fake.lastCall()
	require.Equal(t, "GetContext", call.method)
	require.Equal(t, []string{"sub1", "remark"}, call.path)
}

func Test_UCI_SubscriptionList_Unit(t *testing.T) {
	fake := &fakeConfig{showConfig: mustConfig(t, subscriptionsConfig)}
	u := &UCI{config: fake}

	subscriptions, err := u.SubscriptionList().All()

	require.NoError(t, err)
	require.Len(t, subscriptions, 2)
}
