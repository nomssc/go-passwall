package gopasswall

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nomssc/go-passwall/tools/service"
	"github.com/nomssc/go-passwall/tools/test"
)

func requireShell(t *testing.T) {
	t.Helper()

	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not available")
	}
}

type ctxKey struct{}

type mockConnector struct {
	closeCalls []context.Context
	closeErr   error
}

func (m *mockConnector) CloseContext(ctx context.Context) error {
	m.closeCalls = append(m.closeCalls, ctx)

	return m.closeErr
}

func (m *mockConnector) Route() []string {
	return nil
}

func (m *mockConnector) PrepareRemote(arguments []string) []string {
	return arguments
}

func (m *mockConnector) ClearSymbols(value string) string {
	return value
}

func (m *mockConnector) Delimit() string {
	return "' "
}

type mockProvider struct {
	entries   []service.Entry
	showErr   error
	showCalls int

	showFunc func(preset service.ShowPreset) ([]service.Entry, error)

	getErr    error
	getResult []string

	setErr error

	startCalls   int
	stopCalls    int
	restartCalls int
	enableCalls  int
	disableCalls int

	startErr   error
	stopErr    error
	restartErr error
	enableErr  error
	disableErr error
}

func (m *mockProvider) StartContext(ctx context.Context) error {
	m.startCalls++

	return m.startErr
}

func (m *mockProvider) StopContext(ctx context.Context) error {
	m.stopCalls++

	return m.stopErr
}

func (m *mockProvider) RestartContext(ctx context.Context) error {
	m.restartCalls++

	return m.restartErr
}

func (m *mockProvider) EnableContext(ctx context.Context) error {
	m.enableCalls++

	return m.enableErr
}

func (m *mockProvider) DisableContext(ctx context.Context) error {
	m.disableCalls++

	return m.disableErr
}

func (m *mockProvider) ShowContext(ctx context.Context, preset service.ShowPreset) ([]service.Entry, error) {
	m.showCalls++

	if m.showFunc != nil {
		return m.showFunc(preset)
	}

	return m.entries, m.showErr
}

func (m *mockProvider) GetContext(ctx context.Context, preset service.GetPreset) ([]string, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}

	return m.getResult, nil
}

func (m *mockProvider) SetContext(ctx context.Context, preset service.SetPreset) error {
	return m.setErr
}

type mockMeasurer struct {
	fn    func(ctx context.Context, name ...string) ([]test.Result, error)
	calls [][]string
}

func (m *mockMeasurer) MeasureLatencyContext(ctx context.Context, name ...string) ([]test.Result, error) {
	m.calls = append(m.calls, append([]string(nil), name...))

	if m.fn == nil {
		return nil, nil
	}

	return m.fn(ctx, name...)
}

type mockUpdater struct {
	err   error
	calls [][]string
}

func (m *mockUpdater) StartContext(ctx context.Context, target ...string) error {
	m.calls = append(m.calls, append([]string(nil), target...))

	return m.err
}

func newPasswall(mock *mockProvider, measurer *mockMeasurer, updater *mockUpdater) *Passwall {
	return &Passwall{
		service:      mock,
		test:         measurer,
		subscription: updater,

		connection: &mockConnector{},
	}
}

type shellConnector struct {
	out string
}

func (c *shellConnector) CloseContext(ctx context.Context) error {
	return nil
}

func (c *shellConnector) Route() []string {
	return []string{"sh", "-c", `printf '%s' "$0"`, c.out}
}

func (c *shellConnector) PrepareRemote(arguments []string) []string {
	return arguments
}

func (c *shellConnector) ClearSymbols(value string) string {
	return value
}

func (c *shellConnector) Delimit() string {
	return "' "
}

func getServiceEntries(t *testing.T, preset service.ShowPreset, lines ...string) []service.Entry {
	t.Helper()
	requireShell(t)

	client := service.New(&shellConnector{out: joinLines(lines)})

	entries, err := client.ShowContext(context.Background(), preset)
	require.NoError(t, err)

	return entries
}

func joinLines(lines []string) string {
	result := ""

	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}

		result += line
	}

	return result
}

func Test_New_Unit(t *testing.T) {
	got := New(&mockConnector{}, Config{ConcurrencyLimit: 3})

	require.NotNil(t, got)
	require.NotNil(t, got.service)
	require.NotNil(t, got.test)
	require.NotNil(t, got.subscription)
	require.NotNil(t, got.connection)

	got = New(&mockConnector{}, Config{ConcurrencyLimit: 0})

	require.NotNil(t, got)
}

func Test_Passwall_CloseContext_Unit(t *testing.T) {
	connection := &mockConnector{}
	instance := &Passwall{connection: connection}

	ctx := context.WithValue(context.Background(), ctxKey{}, "close")

	require.NoError(t, instance.CloseContext(ctx))
	require.Len(t, connection.closeCalls, 1)
	require.Same(t, ctx, connection.closeCalls[0])
}

func Test_Passwall_ManageContext_Unit(t *testing.T) {
	t.Run("start", func(t *testing.T) {
		mock := &mockProvider{}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		err := instance.ManageContext(context.Background(), ActionStart)

		require.NoError(t, err)
		require.Equal(t, 1, mock.startCalls)

		mock.startErr = errors.New("start failed")

		err = instance.ManageContext(context.Background(), ActionStart)

		require.ErrorIs(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, mock.startErr)
		require.Equal(t, 2, mock.startCalls)
	})

	t.Run("stop", func(t *testing.T) {
		mock := &mockProvider{}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		mock.stopErr = errors.New("stop failed")

		err := instance.ManageContext(context.Background(), ActionStop)

		require.ErrorIs(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, mock.stopErr)
		require.Equal(t, 1, mock.stopCalls)
	})

	t.Run("restart", func(t *testing.T) {
		mock := &mockProvider{}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		mock.restartErr = errors.New("restart failed")

		err := instance.ManageContext(context.Background(), ActionRestart)

		require.ErrorIs(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, mock.restartErr)
		require.Equal(t, 1, mock.restartCalls)
	})

	t.Run("unusable action", func(t *testing.T) {
		instance := newPasswall(&mockProvider{}, &mockMeasurer{}, &mockUpdater{})

		err := instance.ManageContext(context.Background(), ManageAction(42))

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable action")
	})
}

func Test_Passwall_EnableStartOnBootContext_Unit(t *testing.T) {
	t.Run("enable", func(t *testing.T) {
		mock := &mockProvider{}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		mock.enableErr = errors.New("enable failed")

		err := instance.EnableStartOnBootContext(context.Background(), true)

		require.ErrorIs(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, mock.enableErr)
		require.Equal(t, 1, mock.enableCalls)
	})

	t.Run("disable", func(t *testing.T) {
		mock := &mockProvider{}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		mock.disableErr = errors.New("disable failed")

		err := instance.EnableStartOnBootContext(context.Background(), false)

		require.ErrorIs(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, mock.disableErr)
		require.Equal(t, 1, mock.disableCalls)
	})
}

func Test_FindActiveNodeContext_Unit(t *testing.T) {
	t.Run("get fails", func(t *testing.T) {
		mock := &mockProvider{getErr: errors.New("get failed")}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		got, err := instance.FindActiveNodeContext(context.Background())

		require.ErrorIs(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, mock.getErr)
		require.Empty(t, got)
	})

	t.Run("no active node", func(t *testing.T) {
		mock := &mockProvider{getResult: []string{}}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		got, err := instance.FindActiveNodeContext(context.Background())

		require.ErrorIs(t, err, ErrEmptyResult)
		require.Contains(t, err.Error(), "no active node received")
		require.Empty(t, got)
	})

	t.Run("active node", func(t *testing.T) {
		mock := &mockProvider{getResult: []string{"node_a"}}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		got, err := instance.FindActiveNodeContext(context.Background())

		require.NoError(t, err)
		require.Equal(t, "node_a", got)
	})
}

func Test_Passwall_ChangeContext_Unit(t *testing.T) {
	t.Run("nil preset", func(t *testing.T) {
		instance := newPasswall(&mockProvider{}, &mockMeasurer{}, &mockUpdater{})

		err := instance.ChangeContext(context.Background(), ChangePreset{preset: nil})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable preset")
	})

	t.Run("preset fails", func(t *testing.T) {
		mock := &mockProvider{setErr: errors.New("set failed")}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		err := instance.ChangeContext(context.Background(), ChangePreset{preset: service.PresetSetActiveNode("node_a")})

		require.ErrorIs(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, mock.setErr)
	})
}

func Test_Passwall_ViewContext_Unit(t *testing.T) {
	ctx := context.Background()

	t.Run("unusable preset", func(t *testing.T) {
		mock := &mockProvider{}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		got, err := instance.ViewContext(ctx, ViewPreset{tt: DataType("unusable"), value: "node_a"})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable preset")
		require.Nil(t, got)
		require.Zero(t, mock.showCalls)
	})

	t.Run("nodes without measurement", func(t *testing.T) {
		entries := getServiceEntries(t, service.PresetNodeList,
			"passwall2.node_a=nodes",
			"passwall2.node_a.address='1.2.3.4'",
		)

		mock := &mockProvider{entries: entries}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		got, err := instance.ViewContext(ctx, ViewPreset{tt: typeNode})

		require.NoError(t, err)

		nodes, ok := got.([]Node)
		require.True(t, ok)
		require.Len(t, nodes, 1)
		require.Equal(t, "node_a", nodes[0].Name())
		require.Zero(t, nodes[0].Latency())
		require.NoError(t, nodes[0].Error())
	})

	t.Run("nodes with a failed measurement", func(t *testing.T) {
		entries := getServiceEntries(t, service.PresetNodeList,
			"passwall2.node_a=nodes",
			"passwall2.node_a.address='1.2.3.4'",
		)

		errMeasure := errors.New("measuring failed")

		mock := &mockProvider{entries: entries}
		instance := newPasswall(mock, &mockMeasurer{fn: func(ctx context.Context, name ...string) ([]test.Result, error) {
			return nil, errMeasure
		}}, &mockUpdater{})

		got, err := instance.ViewContext(ctx, ViewPreset{tt: typeNode, MeasureLatency: true})

		require.ErrorIs(t, err, ErrMeasuringFailure)
		require.ErrorIs(t, err, errMeasure)
		require.Nil(t, got)
	})

	t.Run("nodes with an unknown measurement", func(t *testing.T) {
		entries := getServiceEntries(t, service.PresetNodeList,
			"passwall2.node_a=nodes",
			"passwall2.node_a.address='1.2.3.4'",
		)

		mock := &mockProvider{entries: entries}
		instance := newPasswall(mock, &mockMeasurer{fn: func(ctx context.Context, name ...string) ([]test.Result, error) {
			return []test.Result{test.Result{}}, nil
		}}, &mockUpdater{})

		got, err := instance.ViewContext(ctx, ViewPreset{tt: typeNode, MeasureLatency: true})

		require.ErrorIs(t, err, ErrEmptyResult)
		require.Contains(t, err.Error(), "no measurements received")
		require.Nil(t, got)
	})

	t.Run("subscriptions are returned and resubscribed", func(t *testing.T) {
		subscriptions := getServiceEntries(t, service.PresetSubscriptionList,
			"passwall2.sub_a=subscribe_list",
			"passwall2.sub_a.url='https://example.com/a'",
		)

		updater := &mockUpdater{}
		mock := &mockProvider{entries: subscriptions}
		instance := newPasswall(mock, &mockMeasurer{}, updater)

		got, err := instance.ViewContext(ctx, ViewPreset{tt: typeSubscription, Resubscribe: true})

		require.NoError(t, err)

		result, ok := got.([]Subscription)
		require.True(t, ok)
		require.Len(t, result, 1)
		require.Equal(t, "sub_a", result[0].Name())
		require.Len(t, updater.calls, 1)
		require.Equal(t, []string{"sub_a"}, updater.calls[0])
	})

	t.Run("subscriptions without resubscribe", func(t *testing.T) {
		subscriptions := getServiceEntries(t, service.PresetSubscriptionList,
			"passwall2.sub_a=subscribe_list",
			"passwall2.sub_a.url='https://example.com/a'",
		)

		updater := &mockUpdater{}
		mock := &mockProvider{entries: subscriptions}
		instance := newPasswall(mock, &mockMeasurer{}, updater)

		got, err := instance.ViewContext(ctx, ViewPreset{tt: typeSubscription})

		require.NoError(t, err)

		result, ok := got.([]Subscription)
		require.True(t, ok)
		require.Len(t, result, 1)
		require.Equal(t, "sub_a", result[0].Name())
		require.Empty(t, updater.calls)
	})

	t.Run("subscriptions do not measure", func(t *testing.T) {
		subscriptions := getServiceEntries(t, service.PresetSubscriptionList,
			"passwall2.sub_a=subscribe_list",
			"passwall2.sub_a.url='https://example.com/a'",
		)

		updater := &mockUpdater{}
		mock := &mockProvider{entries: subscriptions}
		instance := newPasswall(mock, &mockMeasurer{}, updater)

		got, err := instance.ViewContext(ctx, ViewPreset{tt: typeSubscription, MeasureLatency: true})

		require.NoError(t, err)

		result, ok := got.([]Subscription)
		require.True(t, ok)
		require.Len(t, result, 1)
		require.Equal(t, "sub_a", result[0].Name())
		require.Empty(t, updater.calls)
	})

	t.Run("nodes can be viewed with a resubscribe flag", func(t *testing.T) {
		nodes := getServiceEntries(t, service.PresetNodeList,
			"passwall2.node_a=nodes",
			"passwall2.node_a.address='1.2.3.4'",
		)

		mock := &mockProvider{entries: nodes}
		instance := newPasswall(mock, &mockMeasurer{}, &mockUpdater{})

		got, err := instance.ViewContext(ctx, ViewPreset{tt: typeNode, Resubscribe: true})

		require.NoError(t, err)

		result, ok := got.([]Node)
		require.True(t, ok)
		require.Len(t, result, 1)
		require.Equal(t, "node_a", result[0].Name())
	})
}

func Test_Passwall_measureLatencyContext_Unit(t *testing.T) {
	ctx := context.Background()

	t.Run("unusable nodes", func(t *testing.T) {
		instance := newPasswall(&mockProvider{}, &mockMeasurer{}, &mockUpdater{})

		got, err := instance.measureLatencyContext(ctx)

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Nil(t, got)
	})

	t.Run("duplicate names", func(t *testing.T) {
		entries := getServiceEntries(t, service.PresetNodeList, "passwall2.node_a=nodes", "passwall2.node_a.address='1.2.3.4'")
		node := Node{data: entries[0]}

		instance := newPasswall(&mockProvider{}, &mockMeasurer{}, &mockUpdater{})

		_, err := instance.measureLatencyContext(ctx, node, node)

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable node")
	})

	t.Run("measurement is accepted", func(t *testing.T) {
		entries := getServiceEntries(t, service.PresetNodeList, "passwall2.node_a=nodes", "passwall2.node_a.address='1.2.3.4'")
		nodes, ok := toNodes(entries)
		require.True(t, ok)

		instance := newPasswall(&mockProvider{}, &mockMeasurer{}, &mockUpdater{})

		got, err := instance.measureLatencyContext(ctx, nodes...)

		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, "node_a", got[0].Name())
		require.NoError(t, got[0].Error())
	})
}
