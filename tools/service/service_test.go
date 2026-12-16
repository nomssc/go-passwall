package service

import (
	"context"
	"errors"
	"testing"

	"github.com/nomssc/go-openwrt/uci"
	"github.com/stretchr/testify/require"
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

// fakeCaller implements Caller.
type fakeCaller struct {
	closed   bool
	closeErr error
}

func (m *fakeCaller) Query(command string, arguments []string) (string, error) {
	return "", nil
}
func (m *fakeCaller) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	return "", nil
}
func (m *fakeCaller) Close() error {
	m.closed = true
	return m.closeErr
}

// newService builds a Service with default mocks.
func newService() *Service {
	return &Service{
		config:  &fakeConfiguerer{},
		control: &fakeController{},
		remote:  &fakeCaller{},
	}
}

// --- Service tests ---

func Test_Service_Close_Unit(t *testing.T) {
	conn := &fakeCaller{}
	s := &Service{
		config:  &fakeConfiguerer{},
		control: &fakeController{},
		remote:  conn,
	}

	err := s.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

func Test_Service_Close_RemoteError_Unit(t *testing.T) {
	conn := &fakeCaller{closeErr: errors.New("boom")}
	s := &Service{
		config:  &fakeConfiguerer{},
		control: &fakeController{},
		remote:  conn,
	}

	err := s.Close()

	require.ErrorIs(t, err, conn.closeErr)
	require.True(t, conn.closed)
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
	require.Equal(t, "", node.ID())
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

func Test_Service_ChangeLeadNodeContext_BlankID_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.ChangeLeadNodeContext(context.Background(), "   ")

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedID)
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

// Test_Service_LeadNode_Unit tests LeadNode calls LeadNodeContext with
// context.Background.
func Test_Service_LeadNode_Unit(t *testing.T) {
	s := newService()

	s.config = &fakeConfiguerer{
		onGet: func(ctx context.Context, path ...string) ([]string, error) {
			return []string{"_direct"}, nil
		},
	}

	node, err := s.LeadNode()

	require.NoError(t, err)
	require.Equal(t, "", node.ID())
}

// Test_Service_ChangeLeadNode_Unit tests ChangeLeadNode calls
// ChangeLeadNodeContext with context.Background.
func Test_Service_ChangeLeadNode_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.ChangeLeadNode(PresetClose)

	require.NoError(t, err)
	require.Equal(t, 1, ctrl.calls)
}

// Test_Service_ChangeLeadNode_BlankID_Unit tests ChangeLeadNode rejects a
// blank ID.
func Test_Service_ChangeLeadNode_BlankID_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.ChangeLeadNode("   ")

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrMalformedID)
	require.Equal(t, 0, ctrl.calls)
}

// Test_Service_AllNodes_Unit tests AllNodes calls AllNodesContext with
// context.Background.
func Test_Service_AllNodes_Unit(t *testing.T) {
	s := newService()

	nodes, err := s.AllNodes()

	require.ErrorIs(t, err, ErrCantConvert)
	require.Equal(t, 0, nodes.Count())
}

// Test_Service_AllSubscriptions_Unit tests AllSubscriptions calls
// AllSubscriptionsContext with context.Background.
func Test_Service_AllSubscriptions_Unit(t *testing.T) {
	s := newService()

	subs, err := s.AllSubscriptions()

	require.ErrorIs(t, err, ErrCantConvert)
	require.Equal(t, 0, subs.Count())
}

// Test_Service_Start_Unit tests Start calls StartContext with
// context.Background.
func Test_Service_Start_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.Start()

	require.NoError(t, err)
	require.Equal(t, 1, ctrl.calls)
}

// Test_Service_Stop_Unit tests Stop calls StopContext with context.Background.
func Test_Service_Stop_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.Stop()

	require.NoError(t, err)
	require.Equal(t, 1, ctrl.calls)
}

// Test_Service_Restart_Unit tests Restart calls RestartContext with
// context.Background.
func Test_Service_Restart_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.Restart()

	require.NoError(t, err)
	require.Equal(t, 1, ctrl.calls)
}

// Test_Service_Enable_Unit tests Enable calls EnableContext with
// context.Background.
func Test_Service_Enable_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.Enable()

	require.NoError(t, err)
	require.Equal(t, 1, ctrl.calls)
}

// Test_Service_Disable_Unit tests Disable calls DisableContext with
// context.Background.
func Test_Service_Disable_Unit(t *testing.T) {
	s := newService()
	ctrl := &fakeController{}
	s.control = ctrl

	err := s.Disable()

	require.NoError(t, err)
	require.Equal(t, 1, ctrl.calls)
}
