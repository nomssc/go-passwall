package gopasswall

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nomssc/go-passwall/service/servicev1"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"
	"github.com/stretchr/testify/require"
)

type fakeOperator struct {
	leadNode    servicev1.Node
	leadErr     error
	allNodes    servicev1.NodeList
	allNodesErr error
	allSubs     servicev1.SubscriptionList
	allSubsErr  error
	startErr    error
	stopErr     error
	restartErr  error
	enableErr   error
	disableErr  error
	changeErr   error
}

func (f *fakeOperator) LeadNode() (servicev1.Node, error) {
	return f.LeadNodeContext(context.Background())
}
func (f *fakeOperator) LeadNodeContext(ctx context.Context) (servicev1.Node, error) {
	return f.leadNode, f.leadErr
}

func (f *fakeOperator) ChangeLeadNode(id string) error {
	return f.ChangeLeadNodeContext(context.Background(), id)
}
func (f *fakeOperator) ChangeLeadNodeContext(ctx context.Context, id string) error {
	return f.changeErr
}

func (f *fakeOperator) AllNodes() (servicev1.NodeList, error) {
	return f.AllNodesContext(context.Background())
}
func (f *fakeOperator) AllNodesContext(ctx context.Context) (servicev1.NodeList, error) {
	return f.allNodes, f.allNodesErr
}

func (f *fakeOperator) AllSubscriptions() (servicev1.SubscriptionList, error) {
	return f.AllSubscriptionsContext(context.Background())
}
func (f *fakeOperator) AllSubscriptionsContext(ctx context.Context) (servicev1.SubscriptionList, error) {
	return f.allSubs, f.allSubsErr
}

func (f *fakeOperator) Start() error                             { return f.StartContext(context.Background()) }
func (f *fakeOperator) StartContext(ctx context.Context) error   { return f.startErr }
func (f *fakeOperator) Stop() error                              { return f.StopContext(context.Background()) }
func (f *fakeOperator) StopContext(ctx context.Context) error    { return f.stopErr }
func (f *fakeOperator) Restart() error                           { return f.RestartContext(context.Background()) }
func (f *fakeOperator) RestartContext(ctx context.Context) error { return f.restartErr }
func (f *fakeOperator) Enable() error                            { return f.EnableContext(context.Background()) }
func (f *fakeOperator) EnableContext(ctx context.Context) error  { return f.enableErr }
func (f *fakeOperator) Disable() error                           { return f.DisableContext(context.Background()) }
func (f *fakeOperator) DisableContext(ctx context.Context) error { return f.disableErr }

type fakeMeasurer struct {
	pingStates <-chan test.State
	pingErr    error
}

func (f *fakeMeasurer) PingURLContext(ctx context.Context, proxy ...string) (<-chan test.State, error) {
	return f.pingStates, f.pingErr
}

type fakeUpdater struct {
	refreshStates <-chan subscription.Result
	refreshErr    error
}

func (f *fakeUpdater) RefreshContext(ctx context.Context, id ...string) (<-chan subscription.Result, error) {
	return f.refreshStates, f.refreshErr
}

type fakeCaller struct {
	closed   bool
	closeErr error

	onQueryContext func(ctx context.Context, command string, arguments []string) (string, error)
}

func (f *fakeCaller) Query(command string, arguments []string) (string, error) {
	return "", nil
}
func (f *fakeCaller) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	if f.onQueryContext != nil {
		return f.onQueryContext(ctx, command, arguments)
	}
	return "", nil
}
func (f *fakeCaller) Close() error {
	f.closed = true
	return f.closeErr
}

// Test_Passwall_NewWithConfig_TestConfig_Unit tests that the test config is
// passed to the measurer.
func Test_Passwall_NewWithConfig_TestConfig_Unit(t *testing.T) {
	caller := &fakeCaller{
		onQueryContext: func(ctx context.Context, command string, arguments []string) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		},
	}
	p := NewWithConfig(Config{
		Test: test.Config{ProbeTimeout: 20 * time.Millisecond},
	}, caller)
	defer func() { require.NoError(t, p.Close()) }()

	nodes, err := p.PingContext(context.Background(), Node{id: "node1"})
	require.NoError(t, err)

	select {
	case node, ok := <-nodes:
		require.True(t, ok)
		require.Equal(t, StatusFailure, node.Status())
		require.ErrorIs(t, node.Error(), ErrTimedOut)
	case <-time.After(time.Second):
		t.Fatal("probe timeout from config was not applied")
	}

	_, ok := <-nodes
	require.False(t, ok)
}

// Test_Passwall_NewWithConfig_SubscriptionConfig_Unit tests that the
// subscription config is passed to the updater.
func Test_Passwall_NewWithConfig_SubscriptionConfig_Unit(t *testing.T) {
	const settle = 20 * time.Millisecond

	p := NewWithConfig(Config{
		Subscription: subscription.Config{RestartSettle: settle},
	}, &fakeCaller{})
	defer func() { require.NoError(t, p.Close()) }()

	start := time.Now()
	subs, err := p.RefreshContext(context.Background(), Subscription{id: "sub1"})
	require.NoError(t, err)

	select {
	case sub, ok := <-subs:
		require.True(t, ok)
		require.Equal(t, StatusOK, sub.Status())
		require.Nil(t, sub.Error())
	case <-time.After(time.Second):
		t.Fatal("restart settle from config was not applied")
	}

	require.GreaterOrEqual(t, time.Since(start), settle)

	_, ok := <-subs
	require.False(t, ok)
}

// Test_Passwall_Close_Unit tests that Close releases the remote caller.
func Test_Passwall_Close_Unit(t *testing.T) {
	conn := &fakeCaller{}
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       conn,
	}

	err := p.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

// Test_Passwall_Close_RemoteError tests that Close propagates a remote close
// error and still marks the caller closed.
func Test_Passwall_Close_RemoteError_Unit(t *testing.T) {
	conn := &fakeCaller{closeErr: errors.New("boom")}
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       conn,
	}

	err := p.Close()

	require.ErrorIs(t, err, conn.closeErr)
	require.True(t, conn.closed)
}

// Test_Passwall_LeadNodeContext_Unit tests LeadNodeContext returns the lead
// node from the servicev1.
func Test_Passwall_LeadNodeContext_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{leadNode: servicev1.Node{}},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	node, err := p.LeadNodeContext(context.Background())

	require.NoError(t, err)
	require.Equal(t, "", node.ID())
}

// Test_Passwall_ChangeLeadNodeContext_Unit tests ChangeLeadNodeContext
// delegates to the servicev1.
func Test_Passwall_ChangeLeadNodeContext_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.ChangeLeadNodeContext(context.Background(), PresetNodeClose)

	require.NoError(t, err)
}

// Test_Passwall_ChangeLeadNodeContext_BlankID tests that a blank ID returns an
// error.
func Test_Passwall_ChangeLeadNodeContext_BlankID_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.ChangeLeadNodeContext(context.Background(), "   ")

	require.ErrorIs(t, err, ErrArgumentsMalformed)
}

// Test_Passwall_AllNodesContext_Unit tests AllNodesContext delegates to the
// servicev1.
func Test_Passwall_AllNodesContext_Unit(t *testing.T) {
	p := &Passwall{
		service: &fakeOperator{
			allNodes: servicev1.NodeList{},
		},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	nodes, err := p.AllNodesContext(context.Background())

	require.NoError(t, err)
	require.Equal(t, 0, nodes.Count())
}

// Test_Passwall_AllSubscriptionsContext_Unit tests AllSubscriptionsContext
// delegates to the servicev1.
func Test_Passwall_AllSubscriptionsContext_Unit(t *testing.T) {
	p := &Passwall{
		service: &fakeOperator{
			allSubs: servicev1.SubscriptionList{},
		},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	subs, err := p.AllSubscriptionsContext(context.Background())

	require.NoError(t, err)
	require.Equal(t, 0, subs.Count())
}

// Test_Passwall_PingContext_Empty tests that no nodes returns an error.
func Test_Passwall_PingContext_Empty_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	nodes, err := p.PingContext(context.Background())

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.Nil(t, nodes)
}

// Test_Passwall_PingContext_MeasurerError tests that a measurer error is
// propagated.
func Test_Passwall_PingContext_MeasurerError_Unit(t *testing.T) {
	boom := errors.New("measurement failed")
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{pingErr: boom},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	nodes, err := p.PingContext(context.Background(), Node{id: "node1"})

	require.ErrorIs(t, err, boom)
	require.Nil(t, nodes)
}

// Test_Passwall_RefreshContext_Empty tests that no subscriptions returns an
// error.
func Test_Passwall_RefreshContext_Empty_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	subs, err := p.RefreshContext(context.Background())

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.Nil(t, subs)
}

// Test_Passwall_RefreshContext_UpdaterError tests that an updater error is
// propagated.
func Test_Passwall_RefreshContext_UpdaterError_Unit(t *testing.T) {
	boom := errors.New("refresh failed")
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{refreshErr: boom},
		remote:       &fakeCaller{},
	}

	subs, err := p.RefreshContext(context.Background(), Subscription{id: "sub1"})

	require.ErrorIs(t, err, boom)
	require.Nil(t, subs)
}

// Test_Passwall_ToggleRunOnStartupContext_Enabled tests enabling startup.
func Test_Passwall_ToggleRunOnStartupContext_Enabled_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.ToggleRunOnStartupContext(context.Background(), true)

	require.NoError(t, err)
}

// Test_Passwall_ToggleRunOnStartupContext_Disabled tests disabling startup.
func Test_Passwall_ToggleRunOnStartupContext_Disabled_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.ToggleRunOnStartupContext(context.Background(), false)

	require.NoError(t, err)
}

// Test_Passwall_StartContext_Unit tests StartContext delegates to the servicev1.
func Test_Passwall_StartContext_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.StartContext(context.Background())

	require.NoError(t, err)
}

// Test_Passwall_StopContext_Unit tests StopContext delegates to the servicev1.
func Test_Passwall_StopContext_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.StopContext(context.Background())

	require.NoError(t, err)
}

// Test_Passwall_RestartContext_Unit tests RestartContext delegates to the
// servicev1.
func Test_Passwall_RestartContext_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.RestartContext(context.Background())

	require.NoError(t, err)
}

// Test_Passwall_LeadNode_Unit tests LeadNode delegates to LeadNodeContext.
func Test_Passwall_LeadNode_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{leadNode: servicev1.Node{}},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	node, err := p.LeadNode()

	require.NoError(t, err)
	require.Equal(t, "", node.ID())
}

// Test_Passwall_ChangeLeadNode_Unit tests ChangeLeadNode delegates to
// ChangeLeadNodeContext.
func Test_Passwall_ChangeLeadNode_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.ChangeLeadNode(PresetNodeClose)

	require.NoError(t, err)
}

// Test_Passwall_ChangeLeadNode_BlankID_Unit tests ChangeLeadNode rejects a
// blank ID.
func Test_Passwall_ChangeLeadNode_BlankID_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.ChangeLeadNode("   ")

	require.ErrorIs(t, err, ErrArgumentsMalformed)
}

// Test_Passwall_AllNodes_Unit tests AllNodes delegates to AllNodesContext.
func Test_Passwall_AllNodes_Unit(t *testing.T) {
	p := &Passwall{
		service: &fakeOperator{
			allNodes: servicev1.NodeList{},
		},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	nodes, err := p.AllNodes()

	require.NoError(t, err)
	require.Equal(t, 0, nodes.Count())
}

// Test_Passwall_AllSubscriptions_Unit tests AllSubscriptions delegates to
// AllSubscriptionsContext.
func Test_Passwall_AllSubscriptions_Unit(t *testing.T) {
	p := &Passwall{
		service: &fakeOperator{
			allSubs: servicev1.SubscriptionList{},
		},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	subs, err := p.AllSubscriptions()

	require.NoError(t, err)
	require.Equal(t, 0, subs.Count())
}

// Test_Passwall_Start_Unit tests Start delegates to StartContext.
func Test_Passwall_Start_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.Start()

	require.NoError(t, err)
}

// Test_Passwall_Stop_Unit tests Stop delegates to StopContext.
func Test_Passwall_Stop_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.Stop()

	require.NoError(t, err)
}

// Test_Passwall_Restart_Unit tests Restart delegates to RestartContext.
func Test_Passwall_Restart_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		remote:       &fakeCaller{},
	}

	err := p.Restart()

	require.NoError(t, err)
}
