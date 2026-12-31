package servicev1

import (
	"context"
	"errors"
	"fmt"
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

// leadNodeConfigFake models pending and committed UCI state for lead node
// changes while recording operations in order.
type leadNodeConfigFake struct {
	*fakeConfiguerer

	ops *[]string

	committedValue  string
	committedExists bool
	pendingValue    string
	pendingExists   bool

	getErr    error
	onSet     func(value string) error
	deleteErr error
	commitErr error
	revertErr error
}

func newLeadNodeConfigFake(ops *[]string, value string, exists bool) *leadNodeConfigFake {
	return &leadNodeConfigFake{
		fakeConfiguerer: &fakeConfiguerer{},
		ops:             ops,
		committedValue:  value,
		committedExists: exists,
		pendingValue:    value,
		pendingExists:   exists,
	}
}

func (m *leadNodeConfigFake) record(op string) {
	*m.ops = append(*m.ops, op)
}

func (m *leadNodeConfigFake) GetContext(ctx context.Context, path ...string) ([]string, error) {
	m.record("get")

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if m.getErr != nil {
		return nil, m.getErr
	}

	if !m.pendingExists {
		return nil, fmt.Errorf("%s: %w", module, ErrPathNotFound)
	}

	return []string{m.pendingValue}, nil
}

func (m *leadNodeConfigFake) SetContext(ctx context.Context, value string, path ...string) error {
	m.record("set:" + value)

	if err := ctx.Err(); err != nil {
		return err
	}

	if m.onSet != nil {
		if err := m.onSet(value); err != nil {
			return err
		}
	}

	m.pendingValue = value
	m.pendingExists = true

	return nil
}

func (m *leadNodeConfigFake) DeleteContext(ctx context.Context, path ...string) error {
	m.record("delete")

	if err := ctx.Err(); err != nil {
		return err
	}

	if m.deleteErr != nil {
		return m.deleteErr
	}

	m.pendingValue = ""
	m.pendingExists = false

	return nil
}

func (m *leadNodeConfigFake) CommitContext(ctx context.Context, path ...string) error {
	m.record("commit")

	if err := ctx.Err(); err != nil {
		return err
	}

	if m.commitErr != nil {
		return m.commitErr
	}

	m.committedValue = m.pendingValue
	m.committedExists = m.pendingExists

	return nil
}

func (m *leadNodeConfigFake) RevertContext(ctx context.Context, path ...string) error {
	m.record("revert")

	if err := ctx.Err(); err != nil {
		return err
	}

	if m.revertErr != nil {
		return m.revertErr
	}

	m.pendingValue = m.committedValue
	m.pendingExists = m.committedExists

	return nil
}

// leadNodeControllerFake records restarts and can fail selected attempts.
type leadNodeControllerFake struct {
	*fakeController

	ops      *[]string
	restarts int

	restart        func(ctx context.Context, attempt int) error
	restartCtxErrs []error
}

func (m *leadNodeControllerFake) RestartContext(ctx context.Context) error {
	m.restarts++
	*m.ops = append(*m.ops, "restart")
	m.restartCtxErrs = append(m.restartCtxErrs, ctx.Err())

	if m.restart != nil {
		return m.restart(ctx, m.restarts)
	}

	return nil
}

func newLeadNodeService(ops *[]string, value string, exists bool) (
	*Service,
	*leadNodeConfigFake,
	*leadNodeControllerFake,
) {
	config := newLeadNodeConfigFake(ops, value, exists)
	control := &leadNodeControllerFake{
		fakeController: &fakeController{},
		ops:            ops,
	}

	return &Service{
		config:  config,
		control: control,
		remote:  &fakeCaller{},
	}, config, control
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

	require.ErrorIs(t, err, ErrContentsDamaged)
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

	require.ErrorIs(t, err, ErrArgumentsMalformed)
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

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.Equal(t, 0, ctrl.calls)
}

// Test_Service_AllNodes_Unit tests AllNodes calls AllNodesContext with
// context.Background.
func Test_Service_AllNodes_Unit(t *testing.T) {
	s := newService()

	nodes, err := s.AllNodes()

	require.ErrorIs(t, err, ErrContentsDamaged)
	require.Equal(t, 0, nodes.Count())
}

// Test_Service_AllSubscriptions_Unit tests AllSubscriptions calls
// AllSubscriptionsContext with context.Background.
func Test_Service_AllSubscriptions_Unit(t *testing.T) {
	s := newService()

	subs, err := s.AllSubscriptions()

	require.ErrorIs(t, err, ErrContentsDamaged)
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

// Test_Service_ChangeLeadNodeContext_GetError_Unit tests that failing to read
// the current selection aborts before changing it.
func Test_Service_ChangeLeadNodeContext_GetError_Unit(t *testing.T) {
	ops := []string{}
	s, config, control := newLeadNodeService(&ops, "old", true)

	boom := errors.New("get failed")
	config.getErr = boom

	err := s.ChangeLeadNodeContext(context.Background(), "new")

	require.ErrorIs(t, err, boom)
	require.Equal(t, []string{"get"}, ops)
	require.Equal(t, 0, control.restarts)
	require.Equal(t, "old", config.committedValue)
	require.True(t, config.committedExists)
}

// Test_Service_ChangeLeadNodeContext_CommitFailure_Unit tests that a failed
// commit reverts pending changes without restarting the service.
func Test_Service_ChangeLeadNodeContext_CommitFailure_Unit(t *testing.T) {
	ops := []string{}
	s, config, control := newLeadNodeService(&ops, "old", true)

	boom := errors.New("commit failed")
	config.commitErr = boom

	err := s.ChangeLeadNodeContext(context.Background(), "new")

	require.ErrorIs(t, err, boom)
	require.Equal(t, []string{"get", "set:new", "commit", "revert"}, ops)
	require.Equal(t, 0, control.restarts)
	require.Equal(t, "old", config.committedValue)
	require.True(t, config.committedExists)
	require.Equal(t, "old", config.pendingValue)
	require.True(t, config.pendingExists)
}

// Test_Service_ChangeLeadNodeContext_CommitRevertFailure_Unit tests that a
// failed revert is joined with the commit error.
func Test_Service_ChangeLeadNodeContext_CommitRevertFailure_Unit(t *testing.T) {
	ops := []string{}
	s, config, control := newLeadNodeService(&ops, "old", true)

	commitErr := errors.New("commit failed")
	revertErr := errors.New("revert failed")
	config.commitErr = commitErr
	config.revertErr = revertErr

	err := s.ChangeLeadNodeContext(context.Background(), "new")

	require.ErrorIs(t, err, commitErr)
	require.ErrorIs(t, err, revertErr)
	require.Equal(t, []string{"get", "set:new", "commit", "revert"}, ops)
	require.Equal(t, 0, control.restarts)
}

// Test_Service_ChangeLeadNodeContext_RestartFailure_Rollback_Unit tests that a
// failed restart restores and commits the previous selection before restarting
// again.
func Test_Service_ChangeLeadNodeContext_RestartFailure_Rollback_Unit(t *testing.T) {
	ops := []string{}
	s, config, control := newLeadNodeService(&ops, "old", true)

	restartErr := errors.New("restart failed")
	control.restart = func(ctx context.Context, attempt int) error {
		if attempt == 1 {
			return restartErr
		}

		return nil
	}

	err := s.ChangeLeadNodeContext(context.Background(), "new")

	require.ErrorIs(t, err, restartErr)
	require.Equal(t, []string{
		"get",
		"set:new",
		"commit",
		"restart",
		"set:old",
		"commit",
		"restart",
	}, ops)
	require.Equal(t, 2, control.restarts)
	require.Equal(t, "old", config.committedValue)
	require.True(t, config.committedExists)
	require.Equal(t, "old", config.pendingValue)
	require.True(t, config.pendingExists)
}

// Test_Service_ChangeLeadNodeContext_PresetCloseRollback_Unit tests that
// PresetClose restores a previously committed node when the restart fails.
func Test_Service_ChangeLeadNodeContext_PresetCloseRollback_Unit(t *testing.T) {
	ops := []string{}
	s, config, control := newLeadNodeService(&ops, "old", true)

	restartErr := errors.New("restart failed")
	control.restart = func(ctx context.Context, attempt int) error {
		if attempt == 1 {
			return restartErr
		}

		return nil
	}

	err := s.ChangeLeadNodeContext(context.Background(), PresetClose)

	require.ErrorIs(t, err, restartErr)
	require.Equal(t, []string{
		"get",
		"delete",
		"commit",
		"restart",
		"set:old",
		"commit",
		"restart",
	}, ops)
	require.Equal(t, 2, control.restarts)
	require.Equal(t, "old", config.committedValue)
	require.True(t, config.committedExists)
}

// Test_Service_ChangeLeadNodeContext_RollbackToMissingOption_Unit tests that a
// rollback deletes the option when no selection existed before the change.
func Test_Service_ChangeLeadNodeContext_RollbackToMissingOption_Unit(t *testing.T) {
	ops := []string{}
	s, config, control := newLeadNodeService(&ops, "", false)

	restartErr := errors.New("restart failed")
	control.restart = func(ctx context.Context, attempt int) error {
		if attempt == 1 {
			return restartErr
		}

		return nil
	}

	err := s.ChangeLeadNodeContext(context.Background(), "new")

	require.ErrorIs(t, err, restartErr)
	require.Equal(t, []string{
		"get",
		"set:new",
		"commit",
		"restart",
		"delete",
		"commit",
		"restart",
	}, ops)
	require.Equal(t, 2, control.restarts)
	require.Equal(t, "", config.committedValue)
	require.False(t, config.committedExists)
	require.Equal(t, "", config.pendingValue)
	require.False(t, config.pendingExists)
}

// Test_Service_ChangeLeadNodeContext_CancelledRestartRollback_Unit tests that
// rollback uses a context without cancellation when the caller context is
// cancelled during the restart.
func Test_Service_ChangeLeadNodeContext_CancelledRestartRollback_Unit(t *testing.T) {
	ops := []string{}
	s, config, control := newLeadNodeService(&ops, "old", true)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	control.restart = func(ctx context.Context, attempt int) error {
		if attempt == 1 {
			cancel()
			return ctx.Err()
		}

		return nil
	}

	err := s.ChangeLeadNodeContext(ctx, "new")

	require.EqualError(t, err, context.Canceled.Error())
	require.Equal(t, []string{
		"get",
		"set:new",
		"commit",
		"restart",
		"set:old",
		"commit",
		"restart",
	}, ops)
	require.Equal(t, []error{nil, nil}, control.restartCtxErrs)
	require.Equal(t, "old", config.committedValue)
	require.True(t, config.committedExists)
}

// Test_Service_ChangeLeadNodeContext_RollbackError_Unit tests that a rollback
// failure is joined with the restart error.
func Test_Service_ChangeLeadNodeContext_RollbackError_Unit(t *testing.T) {
	ops := []string{}
	s, config, control := newLeadNodeService(&ops, "old", true)

	restartErr := errors.New("restart failed")
	rollbackErr := errors.New("restore failed")
	control.restart = func(ctx context.Context, attempt int) error {
		if attempt == 1 {
			return restartErr
		}

		return nil
	}
	config.onSet = func(value string) error {
		if value == "old" {
			return rollbackErr
		}

		return nil
	}

	err := s.ChangeLeadNodeContext(context.Background(), "new")

	require.ErrorIs(t, err, restartErr)
	require.ErrorIs(t, err, rollbackErr)
	require.Equal(t, []string{
		"get",
		"set:new",
		"commit",
		"restart",
		"set:old",
	}, ops)
	require.Equal(t, 1, control.restarts)
	require.Equal(t, "new", config.committedValue)
	require.True(t, config.committedExists)
}
