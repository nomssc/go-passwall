package gopasswall

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/nomssc/go-passwall/tools/service"
	"github.com/nomssc/go-passwall/tools/subscription"
	"github.com/nomssc/go-passwall/tools/test"
)

type fakeOperator struct {
	leadNode    service.Node
	leadErr     error
	allNodes    service.NodeList
	allNodesErr error
	allSubs     service.SubscriptionList
	allSubsErr  error
	startErr    error
	stopErr     error
	restartErr  error
	enableErr   error
	disableErr  error
}

func (f *fakeOperator) LeadNodeContext(ctx context.Context) (service.Node, error) {
	return f.leadNode, f.leadErr
}

func (f *fakeOperator) ChangeLeadNodeContext(ctx context.Context, next service.Node) error {
	return nil
}

func (f *fakeOperator) AllNodesContext(ctx context.Context) (service.NodeList, error) {
	return f.allNodes, f.allNodesErr
}

func (f *fakeOperator) AllSubscriptionsContext(ctx context.Context) (service.SubscriptionList, error) {
	return f.allSubs, f.allSubsErr
}

func (f *fakeOperator) StartContext(ctx context.Context) error   { return f.startErr }
func (f *fakeOperator) StopContext(ctx context.Context) error    { return f.stopErr }
func (f *fakeOperator) RestartContext(ctx context.Context) error { return f.restartErr }
func (f *fakeOperator) EnableContext(ctx context.Context) error  { return f.enableErr }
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

type fakeConnector struct {
	closed   bool
	closeErr error
}

func (f *fakeConnector) Close() error                              { f.closed = true; return f.closeErr }
func (f *fakeConnector) Route() []string                           { return []string{"ssh"} }
func (f *fakeConnector) PrepareRemote(arguments []string) []string { return arguments }
func (f *fakeConnector) ClearSymbols(value string) string          { return "C:" + value }
func (f *fakeConnector) Delimit() string                           { return "D" }

func Test_Open_Unit(t *testing.T) {
	conn := &fakeConnector{}
	p := Open(conn)

	require.NotNil(t, p)
	require.True(t, p.authentic)
	require.NotNil(t, p.service)
	require.NotNil(t, p.test)
	require.NotNil(t, p.subscription)
	require.Equal(t, conn, p.connection)
}

func Test_Passwall_Close_Unit(t *testing.T) {
	conn := &fakeConnector{}
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		connection:   conn,
		authentic:    true,
	}

	err := p.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

func Test_Passwall_Close_Uninitialized_Unit(t *testing.T) {
	conn := &fakeConnector{}
	p := &Passwall{
		connection: conn,
		authentic:  false,
	}

	err := p.Close()

	require.ErrorIs(t, err, ErrNotInitialized)
	require.False(t, conn.closed)
}

func Test_Passwall_LeadNodeContext_Unit(t *testing.T) {
	p := &Passwall{
		service: &fakeOperator{
			leadNode: service.PresetDirect,
		},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	node, err := p.LeadNodeContext(context.Background())

	require.NoError(t, err)
	require.Equal(t, "_direct", node.ID())
}

func Test_Passwall_LeadNodeContext_Uninitialized_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    false,
	}

	node, err := p.LeadNodeContext(context.Background())

	require.ErrorIs(t, err, ErrNotInitialized)
	require.Equal(t, "", node.ID())
}

func Test_Passwall_ChangeLeadNodeContext_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	err := p.ChangeLeadNodeContext(context.Background(), PresetNodeClose)

	require.NoError(t, err)
}

func Test_Passwall_ChangeLeadNodeContext_Invalid_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	invalid := Node{id: "_bad", authentic: false}

	err := p.ChangeLeadNodeContext(context.Background(), invalid)

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedNode)
}

func Test_Passwall_AllNodesContext_Unit(t *testing.T) {
	p := &Passwall{
		service: &fakeOperator{
			allNodes: service.NodeList{},
		},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	nodes, err := p.AllNodesContext(context.Background())

	require.NoError(t, err)
	require.Equal(t, 0, nodes.Count())
}

func Test_Passwall_AllSubscriptionsContext_Unit(t *testing.T) {
	p := &Passwall{
		service: &fakeOperator{
			allSubs: service.SubscriptionList{},
		},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	subs, err := p.AllSubscriptionsContext(context.Background())

	require.NoError(t, err)
	require.Equal(t, 0, subs.Count())
}

func Test_Passwall_PingContext_Empty_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	nodes, err := p.PingContext(context.Background())

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedNode)
	require.Nil(t, nodes)
}

func Test_Passwall_PingContext_Unauthenticated_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    false,
	}

	nodes, err := p.PingContext(context.Background(), PresetNodeClose)

	require.ErrorIs(t, err, ErrNotInitialized)
	require.Nil(t, nodes)
}

func Test_Passwall_RefreshContext_Empty_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	subs, err := p.RefreshContext(context.Background())

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedSubscription)
	require.Nil(t, subs)
}

func Test_Passwall_RefreshContext_Unauthenticated_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    false,
	}

	subs, err := p.RefreshContext(context.Background())

	require.ErrorIs(t, err, ErrNotInitialized)
	require.Nil(t, subs)
}

func Test_Passwall_ToggleRunOnStartupContext_Enabled_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	err := p.ToggleRunOnStartupContext(context.Background(), true)

	require.NoError(t, err)
}

func Test_Passwall_ToggleRunOnStartupContext_Disabled_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	err := p.ToggleRunOnStartupContext(context.Background(), false)

	require.NoError(t, err)
}

func Test_Passwall_ToggleRunOnStartupContext_Uninitialized_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    false,
	}

	err := p.ToggleRunOnStartupContext(context.Background(), true)

	require.ErrorIs(t, err, ErrNotInitialized)
}

func Test_Passwall_StartContext_Unit(t *testing.T) {
	p := &Passwall{
		service:      &fakeOperator{},
		test:         &fakeMeasurer{},
		subscription: &fakeUpdater{},
		authentic:    true,
	}

	err := p.StartContext(context.Background())

	require.NoError(t, err)
}
