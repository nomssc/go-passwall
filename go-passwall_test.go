package gopasswall

import (
	"errors"
	"testing"

	openwrtrpc "github.com/nomssc/go-openwrt/tools/rpc"
	openwrterrors "github.com/nomssc/go-passwall/internal/errors"
	passwallapp "github.com/nomssc/go-passwall/tools/app"
	passwallping "github.com/nomssc/go-passwall/tools/ping"
	"github.com/stretchr/testify/require"
)

func Test_Passwall_New_Close_Unit(t *testing.T) {
	conn := &fakeCaller{}
	pw := New(conn)

	require.NotNil(t, pw)
	require.NotNil(t, pw.UCI())
	require.NotNil(t, pw.InitD())
	require.Same(t, pw.uci, pw.UCI())
	require.Same(t, pw.initd, pw.InitD())

	require.NoError(t, pw.Close())
	require.True(t, conn.closed)
}

func Test_Passwall_Close_RemoteError_Unit(t *testing.T) {
	boom := errors.New("boom")
	conn := &fakeCaller{closeErr: boom}
	pw := New(conn)

	err := pw.Close()

	require.ErrorIs(t, err, boom)
	require.True(t, conn.closed)
}

func Test_Passwall_New_Default_Unit(t *testing.T) {
	pw := New()

	require.NotNil(t, pw)
	require.NoError(t, pw.Close())
}

func Test_Passwall_Errors_Unit(t *testing.T) {
	require.ErrorIs(t, ErrArgumentsMalformed, openwrterrors.ErrArgumentsMalformed)
	require.ErrorIs(t, ErrUtilityNotInstalled, openwrtrpc.ErrUtilityNotInstalled)
	require.ErrorIs(t, ErrContentsDamaged, openwrterrors.ErrContentsDamaged)
	require.ErrorIs(t, ErrMemoryRanDry, passwallapp.ErrMemoryRanDry)
	require.ErrorIs(t, ErrPermissionsMissed, passwallapp.ErrPermissionsMissed)
	require.ErrorIs(t, ErrPathNotFound, passwallapp.ErrPathNotFound)
	require.ErrorIs(t, ErrNodeTimedOut, passwallping.ErrNodeTimedOut)
}
