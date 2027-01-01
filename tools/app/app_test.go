package app

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Service_New_Close_Unit(t *testing.T) {
	conn := &fakeRPC{}
	s := New(conn)

	require.NotNil(t, s.UCI())
	require.NotNil(t, s.InitD())
	require.Same(t, s.uci, s.UCI())
	require.Same(t, s.initd, s.InitD())

	err := s.Close()

	require.NoError(t, err)
	require.True(t, conn.closed)
}

func Test_Service_Close_RemoteError_Unit(t *testing.T) {
	boom := errors.New("boom")
	conn := &fakeRPC{closeErr: boom}
	s := New(conn)

	err := s.Close()

	require.ErrorIs(t, err, boom)
	require.True(t, conn.closed)
}
