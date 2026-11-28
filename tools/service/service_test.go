package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"passwallswitch/internal/pkg/go-openwrt/uci"
)

// fakeConfiguerer implements uci.Configuerer
type fakeConfiguerer struct {
	calls  int
	err    error
	onShow func(ctx context.Context, path ...string) (uci.Config, error)
	onGet  func(ctx context.Context, path ...string) ([]string, error)
}

func (m *fakeConfiguerer) CommitContext(ctx context.Context, path ...string) error {
	m.calls++
	return m.err
}
func (m *fakeConfiguerer) RevertContext(ctx context.Context, path ...string) error {
	m.calls++
	return m.err
}
func (m *fakeConfiguerer) AddContext(ctx context.Context, tt string) (string, error) {
	m.calls++
	return "cfg123", nil
}
func (m *fakeConfiguerer) DeleteContext(ctx context.Context, path ...string) error {
	m.calls++
	return nil
}
func (m *fakeConfiguerer) SetContext(ctx context.Context, value string, path ...string) error {
	m.calls++
	return nil
}
func (m *fakeConfiguerer) AddListContext(ctx context.Context, value string, path ...string) error {
	m.calls++
	return nil
}
func (m *fakeConfiguerer) DeleteListContext(ctx context.Context, value string, path ...string) error {
	m.calls++
	return nil
}
func (m *fakeConfiguerer) ShowContext(ctx context.Context, path ...string) (uci.Config, error) {
	m.calls++
	if m.onShow != nil {
		return m.onShow(ctx, path...)
	}
	return uci.Config{}, m.err
}
func (m *fakeConfiguerer) GetContext(ctx context.Context, path ...string) ([]string, error) {
	m.calls++
	if m.onGet != nil {
		return m.onGet(ctx, path...)
	}
	return []string{"interface"}, nil
}

// fakeController implements initd.Controller
type fakeController struct {
	calls int
	err   error
}

func (m *fakeController) StartContext(ctx context.Context) error   { m.calls++; return m.err }
func (m *fakeController) StopContext(ctx context.Context) error    { m.calls++; return m.err }
func (m *fakeController) RestartContext(ctx context.Context) error { m.calls++; return m.err }
func (m *fakeController) EnableContext(ctx context.Context) error  { m.calls++; return m.err }
func (m *fakeController) DisableContext(ctx context.Context) error { m.calls++; return m.err }

// fakeConnector implements connection.Connector
type fakeConnector struct {
	route      []string
	routeCalls int
	closed     bool
	closeErr   error
}

func (m *fakeConnector) Route() []string                           { m.routeCalls++; return m.route }
func (m *fakeConnector) Close() error                              { m.closed = true; return m.closeErr }
func (m *fakeConnector) PrepareRemote(arguments []string) []string { return nil }
func (m *fakeConnector) ClearSymbols(value string) string          { return "C:" + value }
func (m *fakeConnector) Delimit() string                           { return "D" }

// newService builds a Service with default mocks.
func newService() *Service {
	return &Service{
		config:     &fakeConfiguerer{},
		control:    &fakeController{},
		connection: &fakeConnector{},
		authentic:  true,
	}
}

// --- Service tests ---

func Test_Service_Close_Unit(t *testing.T) {
	conn := &fakeConnector{}
	s := &Service{
		config:     &fakeConfiguerer{},
		control:    &fakeController{},
		connection: conn,
		authentic:  true,
	}

	err := s.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

func Test_Service_Close_Uninitialized_Unit(t *testing.T) {
	conn := &fakeConnector{}
	s := &Service{
		connection: conn,
		authentic:  false,
	}

	err := s.Close()

	require.ErrorIs(t, err, ErrNotInitialized)
	require.False(t, conn.closed)
}

func Test_Service_LeadNodeContext_PresetDirect_Unit(t *testing.T) {
	s := newService()

	s.config = &fakeConfiguerer{
		onGet: func(ctx context.Context, path ...string) ([]string, error) {
			return []string{"_direct"}, nil
		},
	}

	node, err := s.LeadNodeContext(context.Background())

	require.NoError(t, err)
	require.Equal(t, "_direct", node.ID())
	require.Equal(t, "", node.Name())
	require.Equal(t, "", node.Protocol())
	require.Equal(t, "", node.Group())
}

func Test_Service_LeadNodeContext_CustomFails_Unit(t *testing.T) {
	s := newService()

	s.config = &fakeConfiguerer{
		onGet: func(ctx context.Context, path ...string) ([]string, error) {
			return []string{"unknown-node"}, nil
		},
	}

	node, err := s.LeadNodeContext(context.Background())

	require.ErrorIs(t, err, ErrCantConvert)
	require.Equal(t, "", node.ID())
}

func Test_Service_ChangeLeadNodeContext_PresetClose_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.ChangeLeadNodeContext(context.Background(), PresetClose)

	require.NoError(t, err)
}

func Test_Service_StartContext_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.StartContext(context.Background())

	require.NoError(t, err)
	require.Equal(t, 1, ctrl.calls)
}

func Test_Service_AllNodesContext_Error_Unit(t *testing.T) {
	s := newService()
	s.config = &fakeConfiguerer{
		err: errors.New("some error"),
	}

	nodes, err := s.AllNodesContext(context.Background())

	require.Error(t, err)
	require.Equal(t, len(nodes.All()), 0)
}
