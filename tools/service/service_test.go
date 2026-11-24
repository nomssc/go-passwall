package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"passwallswitch/internal/pkg/go-openwrt/uci"
)

// Sentinels are all the errors that the package answers with itself. A case
// names the ones it expects, and every other one must be absent.
var sentinels = []error{ErrInvalidInput, ErrDefiningFailure, ErrControllingFailure, ErrEmptyResult}

func requireOnly(t *testing.T, err error, want ...error) {
	t.Helper()

	for _, s := range sentinels {
		var wanted bool

		for _, w := range want {
			if errors.Is(w, s) {
				wanted = true
			}
		}

		if wanted {
			require.ErrorIs(t, err, s)
		} else {
			require.NotErrorIs(t, err, s)
		}
	}
}

func cloneStrings(value []string) []string {
	return append([]string(nil), value...)
}

// errAt answers with the error of the same call, or nil when there is none.
func errAt(errs []error, i int) error {
	if i < 0 || i >= len(errs) {
		return nil
	}

	return errs[i]
}

type getResponse struct {
	out []string
	err error
}

type setCall struct {
	value string
	path  []string
}

type valueCall struct {
	value string
	path  []string
}

type mockDefiner struct {
	showPoly uci.Poly
	showErr  error
	showCall [][]string

	getResponse []getResponse
	getCall     [][]string

	setErrs []error
	setCall []setCall

	commitErrs []error
	commitCall [][]string

	revertErrs []error
	revertCall [][]string

	deleteErrs []error
	deleteCall [][]string

	addOut  string
	addErr  error
	addCall []string

	addListErrs []error
	addListCall []valueCall

	deleteListErrs []error
	deleteListCall []valueCall
}

func (m *mockDefiner) ShowContext(ctx context.Context, path ...string) (uci.Poly, error) {
	m.showCall = append(m.showCall, cloneStrings(path))

	return m.showPoly, m.showErr
}

func (m *mockDefiner) GetContext(ctx context.Context, path ...string) ([]string, error) {
	m.getCall = append(m.getCall, cloneStrings(path))

	if len(m.getResponse) == 0 {
		return nil, nil
	}

	response := m.getResponse[0]
	m.getResponse = m.getResponse[1:]

	return cloneStrings(response.out), response.err
}

func (m *mockDefiner) SetContext(ctx context.Context, value string, path ...string) error {
	m.setCall = append(m.setCall, setCall{value: value, path: cloneStrings(path)})

	return errAt(m.setErrs, len(m.setCall)-1)
}

func (m *mockDefiner) CommitContext(ctx context.Context, path ...string) error {
	m.commitCall = append(m.commitCall, cloneStrings(path))

	return errAt(m.commitErrs, len(m.commitCall)-1)
}

func (m *mockDefiner) RevertContext(ctx context.Context, path ...string) error {
	m.revertCall = append(m.revertCall, cloneStrings(path))

	return errAt(m.revertErrs, len(m.revertCall)-1)
}

func (m *mockDefiner) DeleteContext(ctx context.Context, path ...string) error {
	m.deleteCall = append(m.deleteCall, cloneStrings(path))

	return errAt(m.deleteErrs, len(m.deleteCall)-1)
}

func (m *mockDefiner) AddContext(ctx context.Context, tt string) (string, error) {
	m.addCall = append(m.addCall, tt)

	return m.addOut, m.addErr
}

func (m *mockDefiner) AddListContext(ctx context.Context, value string, path ...string) error {
	m.addListCall = append(m.addListCall, valueCall{value: value, path: cloneStrings(path)})

	return errAt(m.addListErrs, len(m.addListCall)-1)
}

func (m *mockDefiner) DeleteListContext(ctx context.Context, value string, path ...string) error {
	m.deleteListCall = append(m.deleteListCall, valueCall{value: value, path: cloneStrings(path)})

	return errAt(m.deleteListErrs, len(m.deleteListCall)-1)
}

type mockOperator struct {
	startCalls   int
	stopCalls    int
	restartCalls int
	enableCalls  int
	disableCalls int

	startErrs   []error
	stopErrs    []error
	restartErrs []error
	enableErrs  []error
	disableErrs []error
}

func (m *mockOperator) StartContext(ctx context.Context) error {
	m.startCalls++

	return errAt(m.startErrs, m.startCalls-1)
}

func (m *mockOperator) StopContext(ctx context.Context) error {
	m.stopCalls++

	return errAt(m.stopErrs, m.stopCalls-1)
}

func (m *mockOperator) RestartContext(ctx context.Context) error {
	m.restartCalls++

	return errAt(m.restartErrs, m.restartCalls-1)
}

func (m *mockOperator) EnableContext(ctx context.Context) error {
	m.enableCalls++

	return errAt(m.enableErrs, m.enableCalls-1)
}

func (m *mockOperator) DisableContext(ctx context.Context) error {
	m.disableCalls++

	return errAt(m.disableErrs, m.disableCalls-1)
}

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
	return "' '"
}

type controlCase struct {
	name string

	call  func(*Service, context.Context) error
	count func(*mockOperator) int
	fail  func(*mockOperator, error)
}

func Test_Service_Control_Unit(t *testing.T) {
	tests := []controlCase{
		{
			name: "start",
			call: (*Service).StartContext,
			count: func(o *mockOperator) int {
				return o.startCalls
			},
			fail: func(o *mockOperator, err error) {
				o.startErrs = []error{err}
			},
		},
		{
			name: "stop",
			call: (*Service).StopContext,
			count: func(o *mockOperator) int {
				return o.stopCalls
			},
			fail: func(o *mockOperator, err error) {
				o.stopErrs = []error{err}
			},
		},
		{
			name: "restart",
			call: (*Service).RestartContext,
			count: func(o *mockOperator) int {
				return o.restartCalls
			},
			fail: func(o *mockOperator, err error) {
				o.restartErrs = []error{err}
			},
		},
		{
			name: "enable",
			call: (*Service).EnableContext,
			count: func(o *mockOperator) int {
				return o.enableCalls
			},
			fail: func(o *mockOperator, err error) {
				o.enableErrs = []error{err}
			},
		},
		{
			name: "disable",
			call: (*Service).DisableContext,
			count: func(o *mockOperator) int {
				return o.disableCalls
			},
			fail: func(o *mockOperator, err error) {
				o.disableErrs = []error{err}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			t.Run("success", func(t *testing.T) {
				operator := &mockOperator{}
				instance := &Service{initd: operator}

				require.NoError(t, tt.call(instance, ctx))
				require.Equal(t, 1, tt.count(operator))
			})

			t.Run("operator fails", func(t *testing.T) {
				errOperator := errors.New(tt.name + " failed")

				operator := &mockOperator{}
				tt.fail(operator, errOperator)

				instance := &Service{initd: operator}

				err := tt.call(instance, ctx)

				require.ErrorIs(t, err, ErrControllingFailure)
				require.ErrorIs(t, err, errOperator)
				require.Contains(t, err.Error(), errOperator.Error())
				requireOnly(t, err, ErrControllingFailure)
				require.Equal(t, 1, tt.count(operator))
			})
		})
	}
}

func Test_Service_CloseContext_Unit(t *testing.T) {
	connection := &mockConnector{}
	instance := &Service{connection: connection}

	ctx := context.WithValue(context.Background(), ctxKey{}, "close")

	require.NoError(t, instance.CloseContext(ctx))
	require.Len(t, connection.closeCalls, 1)
	require.Same(t, ctx, connection.closeCalls[0])

	errClose := errors.New("close failed")
	connection.closeErr = errClose

	err := instance.CloseContext(context.Background())

	require.ErrorIs(t, err, errClose)
	require.Len(t, connection.closeCalls, 2)
}

type ctxKey struct{}

func Test_New_Unit(t *testing.T) {
	connection := &mockConnector{}

	got := New(connection)

	require.NotNil(t, got)
	require.Same(t, connection, got.connection)
	require.NotNil(t, got.uci)
	require.NotNil(t, got.initd)
}

func Test_Service_ShowContext_Unit(t *testing.T) {
	t.Run("nil preset", func(t *testing.T) {
		instance := &Service{}

		got, err := instance.ShowContext(context.Background(), nil)

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable preset")
		requireOnly(t, err, ErrInvalidInput)
		require.Nil(t, got)
	})

	t.Run("preset fails", func(t *testing.T) {
		errPreset := errors.New("preset failed")

		instance := &Service{}
		preset := func(ctx context.Context, service *Service) ([]uci.Section, error) {
			return nil, errPreset
		}

		got, err := instance.ShowContext(context.Background(), preset)

		require.ErrorIs(t, err, errPreset)
		requireOnly(t, err)
		require.Nil(t, got)
	})

	t.Run("preset answers with nothing", func(t *testing.T) {
		instance := &Service{}
		preset := func(ctx context.Context, service *Service) ([]uci.Section, error) {
			return nil, nil
		}

		got, err := instance.ShowContext(context.Background(), preset)

		require.ErrorIs(t, err, ErrEmptyResult)
		require.Contains(t, err.Error(), "no entries received")
		requireOnly(t, err, ErrEmptyResult)
		require.Nil(t, got)
	})

	t.Run("preset answers with sections", func(t *testing.T) {
		sections := testSections(t,
			"passwall2.node_a=nodes",
			"passwall2.node_a.address='1.2.3.4'",
			"passwall2.node_b=nodes",
			"passwall2.node_b.address='5.6.7.8'",
		)

		instance := &Service{}
		preset := func(ctx context.Context, service *Service) ([]uci.Section, error) {
			return sections, nil
		}

		got, err := instance.ShowContext(context.Background(), preset)

		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Equal(t, "node_a", got[0].Name())
		require.Equal(t, "nodes", got[0].Type())
		require.Equal(t, "node_b", got[1].Name())
		require.Equal(t, "nodes", got[1].Type())
	})
}

func Test_Service_GetContext_Unit(t *testing.T) {
	t.Run("nil preset", func(t *testing.T) {
		instance := &Service{}

		got, err := instance.GetContext(context.Background(), nil)

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable preset")
		requireOnly(t, err, ErrInvalidInput)
		require.Nil(t, got)
	})

	t.Run("preset answers", func(t *testing.T) {
		instance := &Service{}
		preset := func(ctx context.Context, service *Service) ([]string, error) {
			return []string{"node_a"}, nil
		}

		got, err := instance.GetContext(context.Background(), preset)

		require.NoError(t, err)
		require.Equal(t, []string{"node_a"}, got)
	})

	t.Run("preset fails", func(t *testing.T) {
		errPreset := errors.New("preset failed")

		instance := &Service{}
		preset := func(ctx context.Context, service *Service) ([]string, error) {
			return nil, errPreset
		}

		got, err := instance.GetContext(context.Background(), preset)

		require.ErrorIs(t, err, errPreset)
		require.Nil(t, got)
	})
}

func Test_Service_SetContext_Unit(t *testing.T) {
	t.Run("nil preset", func(t *testing.T) {
		instance := &Service{}

		err := instance.SetContext(context.Background(), nil)

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable preset")
		requireOnly(t, err, ErrInvalidInput)
	})

	t.Run("preset runs", func(t *testing.T) {
		called := false

		instance := &Service{}
		preset := func(ctx context.Context, service *Service) error {
			called = true

			return nil
		}

		require.NoError(t, instance.SetContext(context.Background(), preset))
		require.True(t, called)
	})

	t.Run("preset fails", func(t *testing.T) {
		errPreset := errors.New("preset failed")

		instance := &Service{}
		preset := func(ctx context.Context, service *Service) error {
			return errPreset
		}

		err := instance.SetContext(context.Background(), preset)

		require.ErrorIs(t, err, errPreset)
	})
}

// A Service that was not made by New has no uci and no initd. The presets are
// checked before either of them is used, so a zero value still answers.
func Test_Service_Zero_Unit(t *testing.T) {
	var instance Service

	t.Run("show", func(t *testing.T) {
		require.NotPanics(t, func() {
			_, err := instance.ShowContext(context.Background(), nil)

			require.ErrorIs(t, err, ErrInvalidInput)
		})
	})

	t.Run("get", func(t *testing.T) {
		require.NotPanics(t, func() {
			_, err := instance.GetContext(context.Background(), nil)

			require.ErrorIs(t, err, ErrInvalidInput)
		})
	})

	t.Run("set", func(t *testing.T) {
		require.NotPanics(t, func() {
			err := instance.SetContext(context.Background(), nil)

			require.ErrorIs(t, err, ErrInvalidInput)
		})
	})
}

var (
	errShow      = errors.New("show failed")
	errGet       = errors.New("get failed")
	errSet       = errors.New("set failed")
	errCommit    = errors.New("commit failed")
	errRevert    = errors.New("revert failed")
	errDelete    = errors.New("delete failed")
	errRestart   = errors.New("restart failed")
	errRestart2  = errors.New("restart rollback failed")
	globalPath   = []string{"@global[0]", "node"}
	nodesTypeGet = getResponse{out: []string{"nodes"}}
	previousGet  = getResponse{out: []string{"old_node"}}
)

type presetFixtures struct {
	nodes uci.Poly
	mixed uci.Poly
	subs  uci.Poly
	node  uci.Poly
	sub   uci.Poly
}

func makePresetFixtures(t *testing.T) presetFixtures {
	t.Helper()

	return presetFixtures{
		nodes: testPoly(t,
			"passwall2.node_a=nodes",
			"passwall2.node_a.address='1.2.3.4'",
			"passwall2.node_b=nodes",
			"passwall2.node_b.address='5.6.7.8'",
		),
		mixed: testPoly(t,
			"passwall2.node_a=nodes",
			"passwall2.node_a.address='1.2.3.4'",
			"passwall2.sub_a=subscribe_list",
			"passwall2.sub_a.url='https://example.com/a'",
		),
		subs: testPoly(t,
			"passwall2.sub_a=subscribe_list",
			"passwall2.sub_a.url='https://example.com/a'",
			"passwall2.sub_b=subscribe_list",
			"passwall2.sub_b.url='https://example.com/b'",
		),
		node: testPoly(t,
			"passwall2.node_a=nodes",
			"passwall2.node_a.address='1.2.3.4'",
		),
		sub: testPoly(t,
			"passwall2.sub_a=subscribe_list",
			"passwall2.sub_a.url='https://example.com/a'",
		),
	}
}

func runShowPreset(t *testing.T, preset ShowPreset, definer *mockDefiner) ([]uci.Section, error) {
	t.Helper()

	instance := &Service{uci: definer}

	var (
		got []uci.Section
		err error
	)

	require.NotPanics(t, func() { got, err = preset(context.Background(), instance) })

	return got, err
}

func Test_PresetNode_Unit(t *testing.T) {
	fixtures := makePresetFixtures(t)

	wantNode, ok := fixtures.node.Section()
	require.True(t, ok)

	t.Run("blank name", func(t *testing.T) {
		for _, name := range []string{"", " ", "\t\n"} {
			definer := &mockDefiner{showPoly: fixtures.nodes}

			got, err := runShowPreset(t, PresetNode(name), definer)

			require.ErrorIs(t, err, ErrInvalidInput, "name %q", name)
			require.Contains(t, err.Error(), "unusable name")
			requireOnly(t, err, ErrInvalidInput)
			require.Nil(t, got)
			require.Empty(t, definer.showCall)
		}
	})

	t.Run("node is returned", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.node}

		got, err := runShowPreset(t, PresetNode("node_a"), definer)

		require.NoError(t, err)
		require.Equal(t, wantNode, got)
		require.Equal(t, [][]string{{"node_a"}}, definer.showCall)
	})

	t.Run("missing section", func(t *testing.T) {
		definer := &mockDefiner{showErr: uci.ErrEmptyResult}

		got, err := runShowPreset(t, PresetNode("missing"), definer)

		require.ErrorIs(t, err, ErrDefiningFailure)
		require.ErrorIs(t, err, uci.ErrEmptyResult)
		requireOnly(t, err, ErrDefiningFailure)
		require.Nil(t, got)
	})

	t.Run("section is not a node", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.mixed}

		got, err := runShowPreset(t, PresetNode("sub_a"), definer)

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "not a node")
		requireOnly(t, err, ErrInvalidInput)
		require.Nil(t, got)
	})

	t.Run("show fails", func(t *testing.T) {
		definer := &mockDefiner{showErr: errShow}

		got, err := runShowPreset(t, PresetNode("node_a"), definer)

		require.ErrorIs(t, err, ErrDefiningFailure)
		require.ErrorIs(t, err, errShow)
		requireOnly(t, err, ErrDefiningFailure)
		require.Nil(t, got)
	})
}

func Test_PresetSubscription_Unit(t *testing.T) {
	fixtures := makePresetFixtures(t)

	wantSubscription, ok := fixtures.sub.Section()
	require.True(t, ok)

	t.Run("blank name", func(t *testing.T) {
		for _, name := range []string{"", " ", "\t\n"} {
			definer := &mockDefiner{showPoly: fixtures.subs}

			got, err := runShowPreset(t, PresetSubscription(name), definer)

			require.ErrorIs(t, err, ErrInvalidInput, "name %q", name)
			require.Contains(t, err.Error(), "unusable name")
			requireOnly(t, err, ErrInvalidInput)
			require.Nil(t, got)
			require.Empty(t, definer.showCall)
		}
	})

	t.Run("subscription is returned", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.sub}

		got, err := runShowPreset(t, PresetSubscription("sub_a"), definer)

		require.NoError(t, err)
		require.Equal(t, wantSubscription, got)
		require.Equal(t, [][]string{{"sub_a"}}, definer.showCall)
	})

	t.Run("missing section", func(t *testing.T) {
		definer := &mockDefiner{showErr: uci.ErrEmptyResult}

		got, err := runShowPreset(t, PresetSubscription("missing"), definer)

		require.ErrorIs(t, err, ErrDefiningFailure)
		require.ErrorIs(t, err, uci.ErrEmptyResult)
		requireOnly(t, err, ErrDefiningFailure)
		require.Nil(t, got)
	})

	t.Run("section is not a subscription", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.mixed}

		got, err := runShowPreset(t, PresetSubscription("node_a"), definer)

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "not a subscription")
		requireOnly(t, err, ErrInvalidInput)
		require.Nil(t, got)
	})

	t.Run("show fails", func(t *testing.T) {
		definer := &mockDefiner{showErr: errShow}

		got, err := runShowPreset(t, PresetSubscription("sub_a"), definer)

		require.ErrorIs(t, err, ErrDefiningFailure)
		require.ErrorIs(t, err, errShow)
		requireOnly(t, err, ErrDefiningFailure)
		require.Nil(t, got)
	})
}

func Test_PresetNodeList_Unit(t *testing.T) {
	fixtures := makePresetFixtures(t)

	want, ok := fixtures.nodes.FilterByType("nodes")
	require.True(t, ok)

	t.Run("nodes are returned", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.nodes}

		got, err := runShowPreset(t, PresetNodeList, definer)

		require.NoError(t, err)
		require.Equal(t, want, got)
		require.Len(t, definer.showCall, 1)
		require.Empty(t, definer.showCall[0])
	})

	t.Run("only nodes are kept", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.mixed}

		got, err := runShowPreset(t, PresetNodeList, definer)

		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, "node_a", got[0].Name())
	})

	t.Run("there are no nodes", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.subs}

		got, err := runShowPreset(t, PresetNodeList, definer)

		require.ErrorIs(t, err, ErrEmptyResult)
		require.Contains(t, err.Error(), "no entries received")
		requireOnly(t, err, ErrEmptyResult)
		require.Nil(t, got)
	})

	t.Run("show fails", func(t *testing.T) {
		definer := &mockDefiner{showErr: errShow}

		got, err := runShowPreset(t, PresetNodeList, definer)

		require.ErrorIs(t, err, ErrDefiningFailure)
		require.ErrorIs(t, err, errShow)
		requireOnly(t, err, ErrDefiningFailure)
		require.Nil(t, got)
	})
}

func Test_PresetSubscriptionList_Unit(t *testing.T) {
	fixtures := makePresetFixtures(t)

	want, ok := fixtures.subs.FilterByType("subscribe_list")
	require.True(t, ok)

	t.Run("subscriptions are returned", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.subs}

		got, err := runShowPreset(t, PresetSubscriptionList, definer)

		require.NoError(t, err)
		require.Equal(t, want, got)
		require.Len(t, definer.showCall, 1)
		require.Empty(t, definer.showCall[0])
	})

	t.Run("only subscriptions are kept", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.mixed}

		got, err := runShowPreset(t, PresetSubscriptionList, definer)

		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, "sub_a", got[0].Name())
	})

	t.Run("there are no subscriptions", func(t *testing.T) {
		definer := &mockDefiner{showPoly: fixtures.nodes}

		got, err := runShowPreset(t, PresetSubscriptionList, definer)

		require.ErrorIs(t, err, ErrEmptyResult)
		require.Contains(t, err.Error(), "no entries received")
		requireOnly(t, err, ErrEmptyResult)
		require.Nil(t, got)
	})

	t.Run("show fails", func(t *testing.T) {
		definer := &mockDefiner{showErr: errShow}

		got, err := runShowPreset(t, PresetSubscriptionList, definer)

		require.ErrorIs(t, err, ErrDefiningFailure)
		require.ErrorIs(t, err, errShow)
		requireOnly(t, err, ErrDefiningFailure)
		require.Nil(t, got)
	})
}

func Test_PresetGetActiveNode_Unit(t *testing.T) {
	t.Run("active node is returned", func(t *testing.T) {
		definer := &mockDefiner{getResponse: []getResponse{{out: []string{"node_a"}}}}

		got, err := (&Service{uci: definer}).GetContext(context.Background(), PresetGetActiveNode)

		require.NoError(t, err)
		require.Equal(t, []string{"node_a"}, got)
		require.Equal(t, [][]string{{"@global[0]", "node"}}, definer.getCall)
	})

	t.Run("no active node", func(t *testing.T) {
		for _, response := range []getResponse{{out: nil}, {out: []string{}}} {
			definer := &mockDefiner{getResponse: []getResponse{response}}

			got, err := (&Service{uci: definer}).GetContext(context.Background(), PresetGetActiveNode)

			require.ErrorIs(t, err, ErrEmptyResult)
			require.Contains(t, err.Error(), "no active node received")
			requireOnly(t, err, ErrEmptyResult)
			require.Nil(t, got)
		}
	})

	t.Run("get fails", func(t *testing.T) {
		definer := &mockDefiner{getResponse: []getResponse{{err: errGet}}}

		got, err := (&Service{uci: definer}).GetContext(context.Background(), PresetGetActiveNode)

		require.ErrorIs(t, err, ErrDefiningFailure)
		require.ErrorIs(t, err, errGet)
		requireOnly(t, err, ErrDefiningFailure)
		require.Nil(t, got)
	})
}

type setPresetCase struct {
	name string
	node string

	gets     []getResponse
	sets     []error
	commits  []error
	reverts  []error
	deletes  []error
	restarts []error

	wantErrs []error
	wantIs   []error
	wantSub  string

	wantGets     int
	wantSets     []string
	wantCommits  int
	wantReverts  int
	wantDeletes  int
	wantRestarts int
}

func Test_PresetSetActiveNode_Unit(t *testing.T) {
	tests := []setPresetCase{
		// Early failures
		{
			name:     "blank name",
			node:     "  ",
			wantErrs: []error{ErrInvalidInput},
			wantSub:  "unusable name",
		},
		{
			name:     "type cannot be read",
			node:     "node_a",
			gets:     []getResponse{{err: errGet}},
			wantErrs: []error{ErrDefiningFailure},
			wantIs:   []error{errGet},
			wantGets: 1,
		},
		{
			name:     "section is not a node",
			node:     "node_a",
			gets:     []getResponse{{out: []string{"subscribe_list"}}},
			wantErrs: []error{ErrInvalidInput},
			wantSub:  "unusable name",
			wantGets: 1,
		},
		{
			name:     "previous node cannot be read",
			node:     "node_a",
			gets:     []getResponse{nodesTypeGet, {err: errGet}},
			wantErrs: []error{ErrDefiningFailure},
			wantIs:   []error{errGet},
			wantGets: 2,
		},

		// Success, with and without a previous node
		{
			name:         "first active node is empty",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, {out: []string{}}},
			wantGets:     2,
			wantSets:     []string{"node_a"},
			wantCommits:  1,
			wantRestarts: 1,
		},
		{
			name:         "first active node is missing",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, {err: uci.ErrEmptyResult}},
			wantGets:     2,
			wantSets:     []string{"node_a"},
			wantCommits:  1,
			wantRestarts: 1,
		},
		{
			name:         "active node is replaced",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, previousGet},
			wantGets:     2,
			wantSets:     []string{"node_a"},
			wantCommits:  1,
			wantRestarts: 1,
		},

		// Failures before the commit
		{
			name:        "set fails",
			node:        "node_a",
			gets:        []getResponse{nodesTypeGet, previousGet},
			sets:        []error{errSet},
			wantErrs:    []error{ErrDefiningFailure},
			wantIs:      []error{errSet},
			wantGets:    2,
			wantSets:    []string{"node_a"},
			wantReverts: 1,
		},
		{
			name:        "set and revert fail",
			node:        "node_a",
			gets:        []getResponse{nodesTypeGet, previousGet},
			sets:        []error{errSet},
			reverts:     []error{errRevert},
			wantErrs:    []error{ErrDefiningFailure},
			wantIs:      []error{errSet, errRevert},
			wantGets:    2,
			wantSets:    []string{"node_a"},
			wantReverts: 1,
		},
		{
			name:        "commit fails",
			node:        "node_a",
			gets:        []getResponse{nodesTypeGet, previousGet},
			commits:     []error{errCommit},
			wantErrs:    []error{ErrDefiningFailure},
			wantIs:      []error{errCommit},
			wantGets:    2,
			wantSets:    []string{"node_a"},
			wantCommits: 1,
			wantReverts: 1,
		},
		{
			name:        "commit and revert fail",
			node:        "node_a",
			gets:        []getResponse{nodesTypeGet, previousGet},
			commits:     []error{errCommit},
			reverts:     []error{errRevert},
			wantErrs:    []error{ErrDefiningFailure},
			wantIs:      []error{errCommit, errRevert},
			wantGets:    2,
			wantSets:    []string{"node_a"},
			wantCommits: 1,
			wantReverts: 1,
		},

		// Failures after the commit roll the previous state back
		{
			name:         "restart fails with a previous node",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, previousGet},
			restarts:     []error{errRestart},
			wantErrs:     []error{ErrControllingFailure},
			wantIs:       []error{errRestart},
			wantGets:     2,
			wantSets:     []string{"node_a", "old_node"},
			wantCommits:  2,
			wantRestarts: 2,
		},
		{
			name:         "restart fails without a previous node and an empty value",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, {out: []string{}}},
			restarts:     []error{errRestart},
			wantErrs:     []error{ErrControllingFailure},
			wantIs:       []error{errRestart},
			wantGets:     2,
			wantSets:     []string{"node_a"},
			wantCommits:  2,
			wantDeletes:  1,
			wantRestarts: 2,
		},
		{
			name:         "restart fails without a previous node and a missing value",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, {err: uci.ErrEmptyResult}},
			restarts:     []error{errRestart},
			wantErrs:     []error{ErrControllingFailure},
			wantIs:       []error{errRestart},
			wantGets:     2,
			wantSets:     []string{"node_a"},
			wantCommits:  2,
			wantDeletes:  1,
			wantRestarts: 2,
		},

		// Failures of the rollback itself
		{
			name:         "rollback set fails",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, previousGet},
			sets:         []error{nil, errSet},
			restarts:     []error{errRestart},
			wantErrs:     []error{ErrControllingFailure},
			wantIs:       []error{errRestart, errSet},
			wantGets:     2,
			wantSets:     []string{"node_a", "old_node"},
			wantCommits:  1,
			wantRestarts: 1,
		},
		{
			name:         "rollback delete fails",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, {out: []string{}}},
			deletes:      []error{errDelete},
			restarts:     []error{errRestart},
			wantErrs:     []error{ErrControllingFailure},
			wantIs:       []error{errRestart, errDelete},
			wantGets:     2,
			wantSets:     []string{"node_a"},
			wantCommits:  1,
			wantDeletes:  1,
			wantRestarts: 1,
		},
		{
			name:         "rollback commit fails",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, previousGet},
			commits:      []error{nil, errCommit},
			restarts:     []error{errRestart},
			wantErrs:     []error{ErrControllingFailure},
			wantIs:       []error{errRestart, errCommit},
			wantGets:     2,
			wantSets:     []string{"node_a", "old_node"},
			wantCommits:  2,
			wantRestarts: 1,
		},
		{
			name:         "rollback restart fails",
			node:         "node_a",
			gets:         []getResponse{nodesTypeGet, previousGet},
			restarts:     []error{errRestart, errRestart2},
			wantErrs:     []error{ErrControllingFailure},
			wantIs:       []error{errRestart, errRestart2},
			wantGets:     2,
			wantSets:     []string{"node_a", "old_node"},
			wantCommits:  2,
			wantRestarts: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			definer := &mockDefiner{
				getResponse: tt.gets,
				setErrs:     tt.sets,
				commitErrs:  tt.commits,
				revertErrs:  tt.reverts,
				deleteErrs:  tt.deletes,
			}

			operator := &mockOperator{restartErrs: tt.restarts}
			instance := &Service{uci: definer, initd: operator}

			var err error

			require.NotPanics(t, func() {
				err = instance.SetContext(context.Background(), PresetSetActiveNode(tt.node))
			})

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				requireOnly(t, err, tt.wantErrs...)
			}

			for _, want := range tt.wantIs {
				require.ErrorIs(t, err, want)
			}

			if tt.wantSub != "" {
				require.Contains(t, err.Error(), tt.wantSub)
			}

			require.Len(t, definer.getCall, tt.wantGets)

			if tt.wantGets > 0 {
				require.Equal(t, []string{tt.node}, definer.getCall[0])
			}
			if tt.wantGets > 1 {
				require.Equal(t, globalPath, definer.getCall[1])
			}

			var gotSets []string

			for _, call := range definer.setCall {
				require.Equal(t, globalPath, call.path)
				gotSets = append(gotSets, call.value)
			}

			require.Equal(t, tt.wantSets, gotSets)

			for _, call := range definer.commitCall {
				require.Equal(t, globalPath, call)
			}
			for _, call := range definer.revertCall {
				require.Equal(t, globalPath, call)
			}
			for _, call := range definer.deleteCall {
				require.Equal(t, globalPath, call)
			}

			require.Len(t, definer.commitCall, tt.wantCommits)
			require.Len(t, definer.revertCall, tt.wantReverts)
			require.Len(t, definer.deleteCall, tt.wantDeletes)
			require.Equal(t, tt.wantRestarts, operator.restartCalls)

			require.Zero(t, operator.startCalls)
			require.Zero(t, operator.stopCalls)
			require.Zero(t, operator.enableCalls)
			require.Zero(t, operator.disableCalls)
		})
	}
}
